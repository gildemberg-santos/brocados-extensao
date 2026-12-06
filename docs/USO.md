# Guia de uso do brocados-extensao

Extensão local do **Brocados Lanches**. Recebe webhooks do projeto principal e executa integrações locais.

Integrações atuais:
- **WhatsApp** (`POST /send`)
- **Impressão** (`POST /print`)

## 1. Subir o servidor

```bash
cd brocados-extensao
make build
./brocados-extensao serve
```

Ao iniciar, a CLI exibe o banner:

```text
  ╭──────────────────────────────────────────╮
  │  Brocados Extensão                       │
  │  WhatsApp · Impressão · v0.1.0           │
  ╰──────────────────────────────────────────╯
```

Em seguida, o painel de status mostra o estado das integrações, o token de autenticação e as URLs dos webhooks (local e ngrok):

```text
  ╭──────────────────────────────────────────────────────────────────╮
  │  WhatsApp     ● conectado                                        │
  │  Impressão    ● virtual                                          │
  │  ngrok        ● https://seu-dominio.ngrok-free.dev               │
  │  Local        http://127.0.0.1:18177                             │
  │  Token        seu-token-aqui                                     │
  │                                                                  │
  │  Webhooks                                                        │
  │  POST /send   https://seu-dominio.ngrok-free.dev/send            │
  │  POST /print  https://seu-dominio.ngrok-free.dev/print           │
  ╰──────────────────────────────────────────────────────────────────╯
```

A primeira execução do WhatsApp mostra um QR code no terminal. Escaneie em **WhatsApp > Aparelhos conectados**.

Health check:

```bash
curl http://127.0.0.1:8080/health
```

### Configuração via `.env`

A extensão carrega automaticamente o arquivo `.env` do diretório atual ao iniciar (incluindo os comandos `printer`). Use o `.env.example` como modelo:

```bash
cp .env.example .env
```

Variáveis já exportadas no shell têm precedência sobre o `.env`; flags de linha de comando têm precedência sobre ambas. Se o arquivo não existir, nada acontece.

## 2. Webhook de WhatsApp

```bash
curl -X POST http://127.0.0.1:8080/send \
  -H 'Content-Type: application/json' \
  -d '{"number":"+55 85 99999-1234","storeNumber":"+55 85 9235-8708","message":"Pedido #123 confirmado!"}'
```

Campos: `number` (obrigatório), `storeNumber` (opcional), `message` (obrigatório). Aliases: `phone/to`, `store_phone`, `text`.

## 3. Configurar impressora (CLI)

Listar impressoras detectadas pelo sistema:

```bash
./brocados-extensao printer list
```

Selecionar impressora padrão:

```bash
./brocados-extensao printer select "NOME_DA_IMPRESSORA"
```

Ver configuração:

```bash
./brocados-extensao printer show
```

Ajustar formato:

```bash
./brocados-extensao printer config --paper-width 48 --align left --copies 1
./brocados-extensao printer config --margin-left 2 --margin-right 2
./brocados-extensao printer config --font-size normal --line-spacing 0
./brocados-extensao printer config --encoding cp860
```

> Se acentos saírem errados na impressora térmica, ajuste `--encoding`. O padrão é `cp860` (português). Se `ã/õ` saírem errados, teste `cp850`; se o conjunto todo estiver errado, teste `windows-1252`.

Validar acesso:

```bash
./brocados-extensao printer validate
```

Imprimir teste:

```bash
./brocados-extensao printer test
```

Restaurar padrão:

```bash
./brocados-extensao printer reset
```

A configuração é salva em `./printer.json` (ou no caminho de `--config` / `BROCADOS_EXTENSAO_PRINTER_CONFIG`).

## 4. Webhook de impressão

```bash
curl -X POST http://127.0.0.1:8080/print \
  -H 'Content-Type: application/json' \
  -d '{"content":"Pedido #123\nCliente: João Silva\nTotal: R$ 59,90"}'
```

## 5. ngrok (opcional)

Para expor os webhooks pela internet com túnel automático (SDK do ngrok embutido):

```bash
# .env já é carregado automaticamente pelo binário
BROCADOS_EXTENSAO_NGROK_URL=https://seu-dominio.ngrok-free.dev \
BROCADOS_EXTENSAO_NGROK_AUTHTOKEN=seu_token_ngrok \
make run
```

Regras:
- defina `BROCADOS_EXTENSAO_TOKEN` (obrigatório quando o ngrok está habilitado);
- o authtoken também pode vir de `NGROK_AUTHTOKEN`;
- o túnel encaminha para o `BROCADOS_EXTENSAO_ADDR` local e é encerrado junto com o processo.

Resposta de sucesso:

```json
{"ok":true,"printer":"EPSON_TM_T20","copies":1,"bytes":64,"at":"2026-12-04T19:00:00Z"}
```

Se a impressora falhar, a API retorna erro (`502`/`504`) e registra log com o detalhe.

## 5. Autenticação

Para expor fora de `127.0.0.1`, defina token:

```bash
./brocados-extensao serve -addr 0.0.0.0:8080 -token "segredo"
```

Envie `Authorization: Bearer <token>` ou `X-API-Key: <token>`.

## 6. Conectar com o Brocados Lanches

- WhatsApp: configurar URL do webhook do Brocados Lanches para `http://<host>:8080/send`.
- Impressão: apontar a integração externa para `http://<host>:8080/print`.

O payload de impressão é simples (`content`), para permitir uso por automações e por futuras integrações do projeto principal.

## 7. Solução de problemas

- **`503` no /send**: WhatsApp não conectado/pareado. Verifique `/health`.
- **`503` no /print**: serviço de impressão não configurado no servidor.
- **Impressora não encontrada**: rode `printer list` e depois `printer select <nome>`.
- **Sem CUPS no Linux**: instale/configure CUPS (`lpstat`/`lp`).
- **Windows**: o envio usa PowerShell `Out-Printer`; valide o nome em `Get-Printer`.
- **Ambiente sem impressora**: `printer select virtual` (apenas registro em log/memória).
