# Documentação de implementação

Este documento descreve **como** o `brocados-extensao` (extensão local do Brocados Lanches) funciona.

## 1. Objetivo

Receber webhooks HTTP do Brocados Lanches (projeto principal) e executar integrações locais. O projeto foi estruturado para receber novas integrações (ex.: impressão) sem acoplar essas regras ao projeto principal.

Integrações atuais:
- **WhatsApp**: recebe número do cliente, número da loja e texto, e envia a mensagem pelo WhatsApp usando `whatsmeow`.
- **Impressão**: recebe conteúdo de texto e envia para a impressora configurada.

## 2. Estrutura

| Arquivo/pacote | Responsabilidade |
| --- | --- |
| `main.go` | CLI, composição, sinais OS, graceful shutdown |
| `printer_cli.go` | Comandos CLI de impressora |
| `internal/config` | Flags, `.env`, variáveis de ambiente, validação |
| `internal/webhook` | Rotas HTTP, autenticação, handlers WhatsApp/impressão |
| `internal/whatsapp` | Sessão WhatsApp, QR, conexão, envio |
| `internal/phone` | Normalização de telefone |
| `internal/printing` | Configuração, persistência, providers e serviço de impressão |
| `internal/tunnel` | Túnel ngrok opcional (SDK Go) para expor o servidor local |

## 3. Webhook WhatsApp (`POST /send`)

Payload JSON:

```json
{
  "number": "+55 (85) 99999-1234",
  "storeNumber": "+55 (85) 9235-8708",
  "message": "Olá!"
}
```

- `number`/`phone`/`to`: destinatário.
- `storeNumber`/`store_phone`: loja (opcional).
- `message`/`text`: texto.
- Aceita JSON e `application/x-www-form-urlencoded`.
- Números normalizados para dígitos com DDI.
- Sem idempotência: retries após `502/504` podem duplicar.

## 4. Webhook de impressão (`POST /print`)

Payload JSON:

```json
{
  "content": "Pedido #123\nCliente: João Silva\nTotal: R$ 59,90"
}
```

Fluxo:
1. Valida autenticação (quando token configurado).
2. Valida JSON e conteúdo.
3. Carrega `printer.json` (ou defaults).
4. Formata conteúdo (largura, margens, alinhamento, espaçamento).
5. Codifica o texto no charset da impressora (padrão `cp860`; configurável) e aplica comando ESC/POS de fonte (`small` = Font B, `normal` = Font A, `large` = dupla) no modo raw (CUPS/USB).
6. Resolve impressora configurada.
7. Envia para o provider do SO.
7. Registra logs e retorna resultado.

Resposta:

```json
{"ok":true,"printer":"EPSON_TM_T20","copies":1,"bytes":64,"at":"..."}
```

## 5. Providers de impressão

| Provider | Plataforma | Mecanismo |
| --- | --- | --- |
| `CUPSPrinter` | Linux/macOS | `lp -d <nome> -o raw` |
| `WindowsPrinter` | Windows | PowerShell `Out-Printer` com arquivo temporário |
| `USBPrinter` | Linux | escrita direta em `/dev/usb/lp*` (suporte no código) |
| `VirtualPrinter` | todas | registra em memória/log (teste/dev) |

Seleção:
- `printerName` configurado: usa provider do SO para esse nome.
- sem nome: tenta impressora padrão do sistema (`lpstat -d` / `Get-Printer`).
- fallback Linux USB: `/dev/usb/lp0`.
- fallback final: `virtual`.

## 6. Configuração de impressão

Arquivo JSON (`printer.json` por padrão):

```json
{
  "printerName": "EPSON_TM_T20",
  "paperWidth": 48,
  "marginLeft": 0,
  "marginRight": 0,
  "marginTop": 0,
  "marginBottom": 0,
  "alignment": "left",
  "fontSize": "normal",
  "lineSpacing": 0,
  "copies": 1,
  "encoding": "cp860"
}
```

Validações: largura 10-200, margens não negativas e menores que largura útil, alinhamento/fontSize válidos, cópias 1-20, encoding suportado (`utf-8`, `cp850`, `cp860`, `cp437`, `windows-1252`, `iso-8859-1`).

`encoding` define o code page usado na saída raw (CUPS/USB). O padrão `cp860` (português) preserva acentos como `ã/õ/ç` em impressoras térmicas/POS configuradas para português. Se os acentos ainda saírem errados, teste `cp850` ou `windows-1252` conforme o code page da impressora. Use `utf-8` apenas se a impressora/driver esperar UTF-8. Configurações antigas sem `encoding` assumem `cp860`.

## 7. CLI

- `brocados-extensao serve` — sobe servidor.
- `brocados-extensao printer list` — lista impressoras.
- `brocados-extensao printer show` — mostra config.
- `brocados-extensao printer select <nome>` — define impressora.
- `brocados-extensao printer config [flags]` — altera formato.
- `brocados-extensao printer validate` — verifica acessibilidade.
- `brocados-extensao printer test` — imprime teste.
- `brocados-extensao printer reset` — restaura padrão.

## 8. Segurança

- Bind padrão loopback.
- Fora de loopback exige token.
- Token comparado com `crypto/subtle.ConstantTimeCompare`.
- Corpo HTTP limitado a 1 MiB.
- `session.db` e `printer.json` são locais; `session.db` é sensível.

## 9. Observabilidade

- Logs estruturados com `slog`.
- Impressão registra início, sucesso e falha (printer, bytes, copies, erro).
- Sem logar token; evitar payload completo quando sensível.

## 10. Testes

- `internal/config`: defaults/env/`.env`/flags/validação.
- `internal/phone`: normalização.
- `internal/webhook`: handlers WhatsApp e impressão com fakes.
- `internal/printing`: config, formatação, store e serviço com printer fake.

Execução: `make test` (`go test ./... -race`).

## 11. Túnel ngrok (opcional)

Quando `BROCADOS_EXTENSAO_NGROK_URL` está configurado, o `main` inicia um túnel com o SDK Go do ngrok (`golang.ngrok.com/ngrok/v2`) após subir o servidor HTTP local.

- O túnel encaminha para o `Addr` local (`http://host:port`).
- `BROCADOS_EXTENSAO_NGROK_AUTHTOKEN` (ou `NGROK_AUTHTOKEN`) é obrigatório.
- `BROCADOS_EXTENSAO_TOKEN` é obrigatório quando o ngrok está habilitado (endpoint público).
- O túnel é encerrado no shutdown do processo.
- Falha ao iniciar o túnel aborta o startup (fail fast), com cleanup do servidor HTTP.
