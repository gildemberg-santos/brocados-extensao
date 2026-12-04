# brocados-extensao

Extensão local do **Brocados Lanches** (`brocados-lanches`). É um serviço em Go que recebe webhooks do projeto principal e executa integrações locais.

> Nome do projeto: **brocados-extensao**.

## Integrações

| Integração | Status | Rota padrão | Descrição |
| --- | --- | --- | --- |
| WhatsApp | ativa | `POST /send` | Recebe payload do Brocados Lanches e envia mensagem pelo WhatsApp (whatsmeow). |
| Impressão | planejada | a definir | Webhook para controlar impressões (próxima feature). |

O projeto é propositalmente uma extensão separada do projeto principal: o Brocados Lanches continua dono das regras de negócio; esta extensão cuida das integrações locais conectadas por webhook.

## Como conecta com o Brocados Lanches

```
Brocados Lanches (projeto principal)
        │  webhook HTTP
        ▼
brocados-extensao
        ├─ WhatsApp (POST /send) -> WhatsApp do cliente/loja
        └─ Impressão (próxima)   -> impressora local
```

### WhatsApp (atual)

1. Suba o `brocados-extensao` e pareie o WhatsApp.
2. No painel do Brocados Lanches (`/admin/integracoes/webhook`), configure a URL do webhook para:

   ```text
   http://127.0.0.1:8080/send
   ```

Payload esperado (compatível com D-042/D-046 do Brocados Lanches):

```json
{
  "number": "5585999999999",
  "storeNumber": "558592358708",
  "message": "*Novo pedido Brocados Lanches* ..."
}
```

- `number`: telefone do cliente.
- `storeNumber`: telefone da loja (opcional; recebe a mesma mensagem).
- `message`: texto pronto, já formatado pelo projeto principal.

## Requisitos

- Go 1.26+ (validado com Go 1.27.1).
- Para a integração WhatsApp: um número para parear como aparelho conectado.

> **Aviso:** a integração WhatsApp usa o protocolo do WhatsApp Web (whatsmeow), não a API oficial. Use com moderação.

## Build e primeira execução

```bash
cd brocados-extensao
go mod tidy
make build          # ou: go build -o brocados-extensao .
./brocados-extensao
```

Na primeira execução do WhatsApp aparece um QR code no terminal (WhatsApp > Aparelhos conectados). A sessão fica em `./session.db` (SQLite puro-Go, sem CGO).

## Teste manual (WhatsApp)

```bash
curl -X POST http://localhost:8080/send \
  -H 'Content-Type: application/json' \
  -d '{"number":"+55 (85) 99999-1234","storeNumber":"+55 (85) 9235-8708","message":"Pedido #123 confirmado!"}'
```

Health check:

```bash
curl http://localhost:8080/health
# {"status":"ok","connected":true,"logged_in":true}
```

## Autenticação

Por padrão escuta em `127.0.0.1:8080`. Para expor fora do loopback é **obrigatório** definir token (`-token` / `BROCADOS_EXTENSAO_TOKEN`).

Headers aceitos: `Authorization: Bearer <token>` ou `X-API-Key: <token>`.

## Opções

Prefixo preferido: `BROCADOS_EXTENSAO_*` (também aceita `BROCADOS_WHATSAPP_*` e `WHATSAPP_WEBHOOK_*` por compatibilidade).

| Flag | Env | Padrão | Descrição |
| --- | --- | --- | --- |
| `-addr` | `BROCADOS_EXTENSAO_ADDR` | `127.0.0.1:8080` | Endereço/porta de escuta |
| `-db` | `BROCADOS_EXTENSAO_DB` | `./session.db` | Arquivo da sessão SQLite |
| `-path` | `BROCADOS_EXTENSAO_PATH` | `/send` | Rota do webhook WhatsApp |
| `-token` | `BROCADOS_EXTENSAO_TOKEN` | vazio | Token opcional |
| `-log-level` | `BROCADOS_EXTENSAO_LOG` | `info` | `debug`, `info`, `warn`, `error` |
| `-send-timeout` | `BROCADOS_EXTENSAO_SEND_TIMEOUT` | `20s` | Timeout de confirmação do envio |

## Estrutura

```text
brocados-extensao/
├── main.go
├── internal/
│   ├── config/      # flags/env
│   ├── webhook/     # servidor HTTP / handlers de webhook
│   ├── whatsapp/    # integração WhatsApp (whatsmeow)
│   └── phone/       # normalização de telefone
├── docs/
├── examples/
└── scripts/
```

Novas integrações (ex.: impressão) devem entrar como novos pacotes em `internal/` e novas rotas/handlers no servidor HTTP, mantendo o projeto principal desacoplado.

## Scripts

- `examples/enviar.sh` — envia mensagem de teste.
- `scripts/rodar-com-ngrok.sh` — serviço + túnel ngrok.

## Desenvolvimento

```bash
make test
make build
```

## Limitações atuais (WhatsApp)

- Sessão WhatsApp Web (não API oficial).
- Uma instância = um número pareado.
- Sem fila persistente e sem idempotência: `503/504/502` exigem retry controlado.

## Documentação

- [docs/USO.md](docs/USO.md)
- [docs/IMPLEMENTACAO.md](docs/IMPLEMENTACAO.md)
