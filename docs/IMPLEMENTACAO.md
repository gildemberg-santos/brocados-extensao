# Documentação de implementação

Este documento descreve **como** o `brocados-extensao` (extensão local do Brocados Lanches) funciona, por que cada decisão foi tomada e qual é o contrato exposto. Para instruções de uso rápido, veja o [README.md](../README.md).

## 1. Objetivo

Receber webhooks HTTP do Brocados Lanches (projeto principal) e executar integrações locais. A integração atual recebe número do cliente, número da loja e texto, e envia a mensagem pelo WhatsApp usando `whatsmeow`. O projeto foi estruturado para receber novas integrações (ex.: impressão) sem acoplar essas regras ao projeto principal.

```
Brocados Lanches
     │ POST /send  { number, message }
     ▼
net/http (internal/webhook)
     │ valida → autoriza → normaliza → checa status
     ▼
Client.Send (internal/whatsapp)
     │ types.NewJID(number, s.whatsapp.net)
     ▼
whatsmeow → servidores WhatsApp → destinatário
```

## 2. Estrutura de arquivos

| Arquivo | Responsabilidade |
| --- | --- |
| `main.go` | Configura logger, sinais OS, monta dependências, `run() error`, graceful shutdown |
| `internal/config/config.go` | Flags, variáveis de ambiente, validação (inclusive regra de segurança do bind) |
| `internal/whatsapp/client.go` | Abertura do SQLite, upgrades do schema, pareamento por QR, eventos de conexão, `Send`, `Status`, `Close` |
| `internal/webhook/server.go` | Rotas HTTP, autenticação, decodificação JSON/form, validação, mapeamento de erros, respostas |
| `internal/phone/phone.go` | Normalização do número para dígitos com DDI |
| `internal/*/*_test.go` | Testes unitários dos handlers, validações e configuração |

## 3. Decisões de implementação

### 3.1 SQLite com driver puro-Go

A sessão é gravada em `session.db`. Foi usado `modernc.org/sqlite` (registrado como driver `sqlite`) em vez de `github.com/mattn/go-sqlite3` para o binário funcionar sem CGO/gcc na máquina do usuário.

O whatsmeow espera o dialeto `sqlite3`, mas chama `sql.Open(dialect, ...)`. Como o driver modernc se registra como `sqlite`, a inicialização usa:

```go
db, _ := sql.Open("sqlite", "file:session.db?_foreign_keys=on")
db.SetMaxOpenConns(1)
store := sqlstore.NewWithDB(db, "sqlite3", dbLog)
store.Upgrade(ctx)
```

`SetMaxOpenConns(1)` evita contenção/escrita concorrente no SQLite. `_foreign_keys=on` é exigência do schema do whatsmeow.

### 3.2 QR code apenas quando não há sessão

`GetQRChannel(ctx)` **precisa** ser chamado antes de `Connect()`. Quando já existe ID de dispositivo no store, ele retorna `whatsmeow.ErrQRStoreContainsID` — esse erro é ignorado e nenhum QR é impresso. Caso contrário, uma goroutine lê o canal e imprime o QR via `qrterminal.GenerateHalfBlock` no stdout; o canal também entrega `success`, `timeout` e `error`, que são logados.

Eventos monitorados: `events.Connected`, `events.Disconnected`, `events.LoggedOut` e `events.ConnectFailure`. A reconexão após queda é feita pelo próprio whatsmeow; o programa apenas registra os eventos.

### 3.3 Envio síncrono com timeout

O handler chama `SendMessage` e aguarda a confirmação do servidor antes de responder, usando `context.WithTimeout(r.Context(), cfg.SendTimeout)` (padrão 20s). Isso dá ao chamador uma resposta confiável (`message_id` + `timestamp`) em vez de um "aceito, talvez enviado". Não há fila: o whatsmeow lida com envios concorrentes e o volume esperado é interno/baixo.

### 3.4 Segurança por padrão

- Bind padrão: `127.0.0.1:8080`.
- Se `-addr` apontar para todas as interfaces (`:8080`, `0.0.0.0:8080`) e `-token` estiver vazio, a aplicação **falha na inicialização** (`internal/config/config.go:69`).
- Token é comparado com `crypto/subtle.ConstantTimeCompare`; aceito em `Authorization: Bearer <token>` ou `X-API-Key: <token>`.
- Corpo limitado a 1 MiB tanto para JSON quanto para formulário.

### 3.5 Normalização e validação

`phone.Normalize` removes tudo que não é dígito e exige 8–15 dígitos, sem zero inicial. O chamador deve enviar em formato internacional (`+55 11 99999-1234` → `5511999991234`). A mensagem é trimada, não pode ser vazia e é limitada a 4096 caracteres (contados como runes).

O corpo aceita `number`/`phone`/`to` para o destinatário, `storeNumber`/`store_phone` para a loja e `message`/`text` para o conteúdo, em JSON ou `application/x-www-form-urlencoded`. Ambos os números passam pela mesma normalização. JSON com mais de um objeto é rejeitado.

Quando `storeNumber` é informado, a mesma mensagem é enviada aos dois números de forma sequencial, compartilhando o contexto de timeout. Se forem iguais, apenas um envio é feito. O mapeamento de erros é centralizado em `sendErrorStatus` (`internal/webhook/server.go`), usado pelas duas etapas.

## 4. Contrato da API

### `POST /send` (rota configurável via `-path`)

Headers:
- `Content-Type: application/json` (padrão) ou `application/x-www-form-urlencoded`
- `Authorization: Bearer <token>` **ou** `X-API-Key: <token>` (somente se `-token` foi definido)

Corpo JSON:

```json
{
  "number": "+55 (11) 99999-1234",
  "storeNumber": "+55 (11) 88888-8888",
  "message": "Olá!"
}
```

Corpo formulário:

```
number=5511999991234&storeNumber=5511888888888&message=Ol%C3%A1%21
```

Resposta de sucesso (`200`) — os campos do topo permanecem para compatibilidade com clientes antigos:

```json
{
  "ok": true,
  "to": "5511999991234",
  "message_id": "3EB0A1B2C3D4",
  "timestamp": "2026-11-26T20:00:00Z",
  "store": {
    "to": "5511888888888",
    "message_id": "3EB0A1B2C3E5",
    "timestamp": "2026-11-26T20:00:01Z"
  }
}
```

Sem `storeNumber`, o campo `store` é omitido. Com `storeNumber` inválido, nada é enviado (`400`). Se o envio da loja falhar após o destinatário ter recebido a mensagem, a resposta usa o status da falha, mantém `to`/`message_id`/`timestamp` do destinatário e inclui `store_number` e `detail`.

### `GET /health`

```json
{ "status": "ok", "connected": true, "logged_in": true }
```

`status` é `indisponível` e HTTP `503` se `connected` **ou** `logged_in` forem falsos. Durante o pareamento é normal ver `connected:true, logged_in:false`.

### Mapeamento de falhas

| HTTP | Quando |
| --- | --- |
| `400` | JSON inválido/body vazio/objetos extras, número inválido, mensagem vazia ou longa demais |
| `401` | Token ausente ou incorreto (com `WWW-Authenticate: Bearer`) |
| `404` | Rota inexistente |
| `405` | Método incorreto na rota existente |
| `503` | `ErrNotReady`, `whatsmeow.ErrNotConnected`, `whatsmeow.ErrNotLoggedIn` ou status pré-envio indisponível |
| `504` | `whatsmeow.ErrMessageTimedOut` ou deadline do contexto do request |
| `502` | Qualquer outra falha de envio |

O detalhe técnico do erro é devolvido no campo `detail` e também logado com `slog`.

## 5. Ciclo de vida

1. **Configuração** — flags sobrepõem variáveis de ambiente, que sobrepõem os defaults; validação inclui a regra de bind seguro.
2. **Sessão** — SQLite aberto, schema atualizado (`Upgrade`), primeiro dispositivo carregado (ou criado).
3. **Conexão** — `GetQRChannel` + `Connect`. QR é exibido se necessário.
4. **Servidor HTTP** — iniciado em goroutine; `serveErr` canaliza falha de `ListenAndServe`.
5. **Espera** — `select` entre sinal (`SIGINT`/`SIGTERM`) e erro do servidor.
6. ** shutdown** — `http.Server.Shutdown` com até 5s, `client.Disconnect()` e fechamento do DB via `defer` em `run()`.

Como toda a lógica está em `run() error`, falhas de startup não usam `os.Exit` antes dos `defer`s — a sessão é fechada corretamente mesmo quando a conexão falha.

## 6. Configuração

Precedência: **flag > variável de ambiente > default**.

| Flag | Env | Default |
| --- | --- | --- |
| `-addr` | `BROCADOS_EXTENSAO_ADDR` | `127.0.0.1:8080` |
| `-db` | `BROCADOS_EXTENSAO_DB` | `./session.db` |
| `-path` | `BROCADOS_EXTENSAO_PATH` | `/send` |
| `-token` | `BROCADOS_EXTENSAO_TOKEN` | vazio |
| `-log-level` | `BROCADOS_EXTENSAO_LOG` | `info` |
| `-send-timeout` | `BROCADOS_EXTENSAO_SEND_TIMEOUT` | `20s` |

Valores inválidos de duração via env caem para o default (20s) em vez de derrubar o programa; valores inválidos via flag geram erro do `flag` package.

`session.db` contém credenciais da sessão — está no `.gitignore` e **nunca** deve ser compartilhada ou commitada.

Nomes legados `WHATSAPP_WEBHOOK_*` também são aceitos por compatibilidade.

## 7. Testes

- `internal/phone`: formatos aceitos e rejeitados de número.
- `internal/config`: defaults, env, precedência de flags, regra de bind seguro, duração inválida.
- `internal/webhook`: envio bem-sucedido (JSON e form), aliases, validações, autenticação Bearer/X-API-Key, `405`/`404`, health, mapeamento dos erros do whatsmeow, rejeição de JSON extra, envio duplo com `storeNumber`, `storeNumber` inválido, falha na loja com resposta parcial, deduplicação de números iguais e `storeNumber` via formulário.

Os testes usam um `fakeSender` que implementa a interface `Sender`, então não abrem conexão com o WhatsApp. Execução: `make test` (`go test ./... -race`).

## 8. Limitações

- É uma sessão WhatsApp Web (não API oficial); o número pode ser limitado se usado para disparos em massa.
- Uma instância = um número pareado. Para múltiplos números, rode processos separados com `-db` diferentes e portas/rotas distintas.
- O QR code precisa ser escaneado interativamente na primeira vez; um serviço systemd só assume depois disso.
- Não há fila persistente nem retry automático de mensagens; se o WhatsApp estiver fora no momento do request, o chamador recebe `503` e deve reenviar.
- Com `storeNumber`, se a loja falhar depois de o destinatário ter recebido a mensagem, um retry pode duplicar a entrega ao destinatário — não há idempotência.
- Números precisam ser informados em formato internacional com DDI.
