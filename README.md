# brocados-extensao

Extensão local do **Brocados Lanches** (`brocados-lanches`). É um serviço em Go que recebe webhooks do projeto principal e executa integrações locais.

> Nome do projeto: **brocados-extensao**.

## Integrações

| Integração | Status | Rota padrão | Descrição |
| --- | --- | --- | --- |
| WhatsApp | ativa | `POST /send` | Recebe payload do Brocados Lanches e envia mensagem pelo WhatsApp (whatsmeow). |
| Impressão | ativa | `POST /print` | Recebe conteúdo de texto e envia para a impressora configurada. |

O projeto é propositalmente uma extensão separada do projeto principal: o Brocados Lanches continua dono das regras de negócio; esta extensão cuida das integrações locais conectadas por webhook.

## Como conecta com o Brocados Lanches

```text
Brocados Lanches (projeto principal)
        │  webhook HTTP
        ▼
brocados-extensao
        ├─ WhatsApp (POST /send)  -> WhatsApp do cliente/loja
        └─ Impressão (POST /print) -> impressora local
```

## Requisitos

- Go 1.26+ (validado com Go 1.27.1).
- WhatsApp: um número para parear como aparelho conectado.
- Impressão: uma impressora disponível no sistema (CUPS no Linux/macOS, impressora Windows, ou modo `virtual`).

## Build

```bash
cd brocados-extensao
go mod tidy
make build          # ou: go build -o brocados-extensao .
make build-arm64    # binário estático para Linux ARM64 em dist/
make build-windows  # binário para Windows x64 em dist/
```

O alvo `build-arm64` gera `dist/brocados-extensao-linux-arm64` com `CGO_ENABLED=0` (SQLite puro-Go, sem dependência de libc), pronto para copiar para um servidor ARM64.

O alvo `build-windows` gera `dist/brocados-extensao-windows-x64.exe` via cross-compile, também com `CGO_ENABLED=0`. No Windows, a impressão usa PowerShell (`Out-Printer`) e a sessão SQLite continua puro-Go. O `GOARCH=amd64` é apenas o nome interno do Go para a arquitetura x86-64/x64 do Windows — serve tanto em CPUs Intel quanto AMD de 64 bits.

> **Android/Termux:** use o binário do `build-arm64`. O Termux é Linux (userspace) sobre o kernel Android, então `GOOS=linux` é o alvo correto. `GOOS=android` gera binário para componentes Android nativos (NDK/gomobile), não para a CLI no Termux.

## Servidor

```bash
./brocados-extensao serve
# compatível também com:
./brocados-extensao
```

A CLI abre com o banner de identificação e, após subir, exibe um painel com status (WhatsApp, impressão, ngrok, token de autenticação) e as URLs dos webhooks (local e ngrok). Cores automáticas; `NO_COLOR=1` desativa.

No primeiro uso do WhatsApp aparece um QR code no terminal (WhatsApp > Aparelhos conectados). A sessão fica em `./session.db` (SQLite puro-Go, sem CGO).

## Webhooks

### WhatsApp — `POST /send`

```bash
curl -X POST http://localhost:8080/send \
  -H 'Content-Type: application/json' \
  -d '{"number":"+55 (85) 99999-1234","storeNumber":"+55 (85) 9235-8708","message":"Pedido #123 confirmado!"}'
```

Payload:

| Campo | Aliases | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `number` | `phone`, `to` | sim | Telefone do cliente |
| `storeNumber` | `store_phone` | não | Telefone da loja (recebe a mesma mensagem) |
| `message` | `text` | sim | Texto pronto |

Resposta (`200`): `ok`, `to`, `message_id`, `timestamp` e `store` (quando houver).

### Impressão — `POST /print`

```bash
curl -X POST http://localhost:8080/print \
  -H 'Content-Type: application/json' \
  -d '{"content":"Pedido #123\nCliente: João Silva\nTotal: R$ 59,90"}'
```

Payload:

```json
{
  "content": "Pedido #123\nCliente: João Silva\nTotal: R$ 59,90"
}
```

Também aceita `text` como alias de `content`.

Resposta (`200`):

```json
{
  "ok": true,
  "printer": "EPSON_TM_T20",
  "copies": 1,
  "bytes": 64,
  "at": "2026-12-04T19:00:00Z"
}
```

Erros comuns:

| HTTP | Quando |
| --- | --- |
| `400` | JSON inválido ou `content` vazio |
| `401` | Token ausente/inválido (quando configurado) |
| `502` | Falha ao enviar para a impressora |
| `503` | Serviço de impressão não configurado |
| `504` | Timeout na impressão |

### Health check

```bash
curl http://localhost:8080/health
# {"status":"ok","connected":true,"logged_in":true}
```

## CLI de impressora

A CLI gerencia a impressora local e a configuração de impressão (persistida em `printer.json` por padrão).

```bash
# Listar impressoras disponíveis
./brocados-extensao printer list

# Mostrar configuração atual
./brocados-extensao printer show

# Selecionar impressora padrão
./brocados-extensao printer select "EPSON_TM_T20"

# Validar se a impressora está acessível
./brocados-extensao printer validate

# Imprimir teste
./brocados-extensao printer test

# Ajustar configurações
./brocados-extensao printer config --paper-width 48 --align left --copies 1
./brocados-extensao printer config --margin-left 2 --margin-right 2 --margin-top 1 --margin-bottom 1
./brocados-extensao printer config --font-size normal --line-spacing 0
./brocados-extensao printer config --encoding cp860

# Restaurar padrão
./brocados-extensao printer reset
```

Opções de `printer config`:

| Flag | Descrição |
| --- | --- |
| `--config` | Caminho do arquivo JSON (padrão `./printer.json` ou `BROCADOS_EXTENSAO_PRINTER_CONFIG`) |
| `--name` | Nome da impressora |
| `--paper-width` | Largura em colunas (10-200) |
| `--margin-left/right/top/bottom` | Margens |
| `--align` | `left`, `center`, `right` |
| `--font-size` | `small`, `normal`, `large` |
| `--line-spacing` | Linhas extras entre linhas (0-10) |
| `--copies` | Cópias (1-20) |
| `--encoding` | Charset da impressora: `utf-8`, `cp850`, `cp860`, `cp437`, `windows-1252`, `iso-8859-1` (padrão `cp860`) |

## Autenticação

Por padrão escuta em `127.0.0.1:8080`. Para expor fora do loopback é **obrigatório** definir token (`-token` / `BROCADOS_EXTENSAO_TOKEN`).

Headers aceitos: `Authorization: Bearer <token>` ou `X-API-Key: <token>`.

## ngrok (opcional)

A extensão pode abrir o túnel ngrok automaticamente (SDK Go) ao iniciar.

```bash
BROCADOS_EXTENSAO_NGROK_URL=https://seu-dominio.ngrok-free.dev \
BROCADOS_EXTENSAO_NGROK_AUTHTOKEN=seu_token_ngrok \
BROCADOS_EXTENSAO_TOKEN=seu_token_webhook \
BROCADOS_EXTENSAO_ADDR=127.0.0.1:18177 \
./brocados-extensao
```

Quando `-ngrok-url` está definido, o `-token` do webhook também é obrigatório (o endpoint fica público). O authtoken também pode vir de `NGROK_AUTHTOKEN`.

## Opções do servidor

O arquivo `.env` do diretório atual é carregado automaticamente na inicialização, quando existir (use `.env.example` como modelo: `cp .env.example .env`). A precedência é: **flags > variáveis já definidas no ambiente > `.env` > padrões**.

Prefixo preferido: `BROCADOS_EXTENSAO_*` (também aceita `BROCADOS_WHATSAPP_*` e `WHATSAPP_WEBHOOK_*` por compatibilidade).

| Flag | Env | Padrão | Descrição |
| --- | --- | --- | --- |
| `-addr` | `BROCADOS_EXTENSAO_ADDR` | `127.0.0.1:8080` | Endereço/porta de escuta |
| `-db` | `BROCADOS_EXTENSAO_DB` | `./session.db` | Arquivo da sessão SQLite |
| `-path` | `BROCADOS_EXTENSAO_PATH` | `/send` | Rota do webhook WhatsApp |
| `-print-path` | `BROCADOS_EXTENSAO_PRINT_PATH` | `/print` | Rota do webhook de impressão |
| `-printer-config` | `BROCADOS_EXTENSAO_PRINTER_CONFIG` | `./printer.json` | Configuração da impressora |
| `-token` | `BROCADOS_EXTENSAO_TOKEN` | vazio | Token opcional |
| `-log-level` | `BROCADOS_EXTENSAO_LOG` | `info` | `debug`, `info`, `warn`, `error` |
| `-send-timeout` | `BROCADOS_EXTENSAO_SEND_TIMEOUT` | `20s` | Timeout de confirmação |
| `-ngrok-url` | `BROCADOS_EXTENSAO_NGROK_URL` | vazio | URL/domínio reservado do ngrok (habilita túnel) |
| `-ngrok-authtoken` | `BROCADOS_EXTENSAO_NGROK_AUTHTOKEN` / `NGROK_AUTHTOKEN` | vazio | Token do ngrok (obrigatório quando ngrok habilitado) |

## Estrutura

```text
brocados-extensao/
├── main.go                  # CLI/servidor (composição)
├── printer_cli.go           # comandos de impressora
├── internal/
│   ├── config/              # flags/env/validação
│   ├── webhook/             # servidor HTTP e handlers
│   ├── whatsapp/            # integração WhatsApp (whatsmeow)
│   ├── phone/               # normalização de telefone
│   └── printing/            # impressão: config, store, providers, service
├── docs/
├── examples/
└── scripts/
```

Novas integrações devem entrar como pacotes em `internal/` e novas rotas/handlers no servidor HTTP, mantendo o projeto principal desacoplado.

## Desenvolvimento

```bash
make test
make lint
make check
make build
```

## Limitações atuais

- WhatsApp usa WhatsApp Web (não API oficial).
- Uma instância = um número WhatsApp pareado.
- Sem fila persistente e sem idempotência: `503/504/502` exigem retry controlado.
- Impressão: depende de driver/comando do SO (CUPS/`lp` no Linux/macOS, PowerShell no Windows). Em ambientes sem impressora, use `printer select virtual`.

## Documentação

- [docs/USO.md](docs/USO.md)
- [docs/IMPLEMENTACAO.md](docs/IMPLEMENTACAO.md)
- [docs/adr/README.md](docs/adr/README.md)
