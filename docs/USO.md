# Guia de uso do brocados-extensao

Extensão local do **Brocados Lanches**. Recebe webhooks do projeto principal e executa integrações locais.

Integração atual: **WhatsApp** (`POST /send` com `number`, `storeNumber`, `message`).

Guia prático para colocar o serviço em funcionamento e enviar mensagens a partir da aplicação interna. Para detalhes de implementação, veja [IMPLEMENTACAO.md](IMPLEMENTACAO.md); para referência de configuração, veja o [README.md](../README.md).

## 1. Colocar no ar

### 1.1 Build

```bash
cd ~/Documentos/brocados-extensao
make build          # gera o binário ./brocados-extensao
```

### 1.2 Primeira execução (parear o WhatsApp)

Execute **no terminal**, interativamente:

```bash
./brocados-extensao
```

Na primeira vez aparece um QR code. No celular: **WhatsApp > ✓✓ / três pontos > Aparelhos conectados > Conectar aparelho** e escaneie.

Depois do pareamento você verá:

```
INFO WhatsApp conectado id=5511999999999.1234567890
INFO servidor HTTP pronto addr=127.0.0.1:8080 rota=POST /send
```

O QR aparece **uma vez**. A sessão fica em `./session.db`; nas próximas execuções ela é reaproveitada automaticamente.

> Nesta máquina a porta 8080 já estava ocupada. Se aparecer `address already in use`, use outra porta:
> `./brocados-extensao -addr 127.0.0.1:18177`

### 1.3 Confirmar que está pronto

```bash
curl http://127.0.0.1:8080/health
# {"status":"ok","connected":true,"logged_in":true}
```

Enquanto `logged_in` for `false`, os envios retornam `503` — aguarde o pareamento.

## 2. Enviar uma mensagem

### 2.1 curl (teste rápido)

```bash
curl -X POST http://127.0.0.1:8080/send \
  -H 'Content-Type: application/json' \
  -d '{
        "number": "+55 (11) 99999-1234",
        "storeNumber": "+55 (11) 88888-8888",
        "message": "Olá! Seu pedido #123 foi confirmado."
      }'
```

Resposta:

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

O número pode vir com `+`, parênteses, espaços ou hífen: tudo é normalizado para dígitos. Use **DDI + DDD + número** (`5511999991234`).

### 2.1.1 Envio para a loja (`storeNumber`)

`storeNumber` é opcional e aceita o alias `store_phone`. Quando presente, a **mesma mensagem** é enviada também para esse número, e o resultado vem no objeto `store` da resposta. Regras:

- Número inválido em `storeNumber` → `400`, e nenhum envio é feito.
- `storeNumber` igual a `number` → uma única entrega; `store.message_id` repete o `message_id` principal.
- Se a loja falhar depois de o destinatário ter recebido, a resposta retorna o status da falha mas mantém `to`/`message_id`/`timestamp` do destinatário e inclui `store_number` com o erro. Como não há idempotência, avalie antes de reenviar.
- Em formulário, o campo se chama `storeNumber` (ou `store_phone`).

### 2.2 Com token de autenticação

Se você iniciou com `-token` (ou `BROCADOS_EXTENSAO_TOKEN`), envie o header:

```bash
curl -X POST http://127.0.0.1:8080/send \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer um-token-longo-e-aleatorio' \
  -d '{"number":"5511999991234","message":"Teste"}'
```

`X-API-Key: um-token-longo-e-aleatorio` também funciona no lugar do `Authorization`.

### 2.3 Formulário (se a aplicação não enviar JSON)

```bash
curl -X POST http://127.0.0.1:8080/send \
  -d 'number=5511999991234&message=Teste'
```

## 3. Integrar na aplicação interna

A aplicação só precisa fazer um `POST` com dois campos. A URL base deve ser configurável por variável de ambiente.

### Python (`requests`)

```python
import os
import requests

BASE_URL = os.getenv("BROCADOS_EXTENSAO_URL", "http://127.0.0.1:8080")
TOKEN = os.getenv("BROCADOS_EXTENSAO_TOKEN")

def enviar_whatsapp(numero: str, mensagem: str, numero_loja: str | None = None) -> str:
    resp = requests.post(
        f"{BASE_URL}/send",
        json={"number": numero, "storeNumber": numero_loja, "message": mensagem},
        headers={"Authorization": f"Bearer {TOKEN}"} if TOKEN else {},
        timeout=30,  # maior que o -send-timeout do serviço
    )
    resp.raise_for_status()
    return resp.json()["message_id"]

msg_id = enviar_whatsapp("+55 11 99999-1234", "Pedido #123 confirmado!", "+55 11 88888-8888")
print("enviada:", msg_id)
```

### Node.js 18+ (`fetch` nativo)

```js
const BASE_URL = process.env.BROCADOS_EXTENSAO_URL ?? 'http://127.0.0.1:8080';
const TOKEN = process.env.BROCADOS_EXTENSAO_TOKEN;

async function enviarWhatsApp(number, message, storeNumber) {
  const resp = await fetch(`${BASE_URL}/send`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(TOKEN ? { Authorization: `Bearer ${TOKEN}` } : {}),
    },
    body: JSON.stringify({ number, storeNumber, message }),
    signal: AbortSignal.timeout(30_000),
  });

  if (!resp.ok) {
    throw new Error(`brocados-extensao ${resp.status}: ${await resp.text()}`);
  }
  return (await resp.json()).message_id;
}

console.log('enviada:', await enviarWhatsApp('+55 11 99999-1234', 'Pedido #123 confirmado!', '+55 11 88888-8888'));
```

### PHP (cURL)

```php
<?php
$base = getenv('BROCADOS_EXTENSAO_URL') ?: 'http://127.0.0.1:8080';
$token = getenv('BROCADOS_EXTENSAO_TOKEN');

$payload = json_encode([
    'number'      => '+55 11 99999-1234',
    'storeNumber' => '+55 11 88888-8888',
    'message'     => 'Pedido #123 confirmado!',
], JSON_UNESCAPED_UNICODE);

$ch = curl_init("$base/send");
curl_setopt_array($ch, [
    CURLOPT_POST => true,
    CURLOPT_POSTFIELDS => $payload,
    CURLOPT_HTTPHEADER => array_filter([
        'Content-Type: application/json',
        $token ? "Authorization: Bearer $token" : null,
    ]),
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_TIMEOUT => 30,
]);

$body = curl_exec($ch);
$status = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

if ($status !== 200) {
    throw new RuntimeException("brocados-extensao $status: $body");
}
echo 'enviada: ' . json_decode($body, true)['message_id'] . PHP_EOL;
```

### Shell (script pronto)

Use `examples/enviar.sh`:

```bash
BROCADOS_EXTENSAO_URL=http://127.0.0.1:8080 \
BROCADOS_EXTENSAO_TOKEN=segredo \
./examples/enviar.sh "+55 11 99999-1234" "Mensagem de teste" "+55 11 88888-8888"
```

## 4. Interpretar respostas e erros

| HTTP | Significado | O que fazer na aplicação |
| --- | --- | --- |
| `200` | Mensagem confirmada pelo WhatsApp | Guarde o `message_id` se precisar de rastreio |
| `400` | Número/mensagem inválidos ou payload malformado | Corrija os dados; **não tente novamente** |
| `401` | Token ausente/incorreto | Confira a configuração da aplicação; **não tente novamente** |
| `404` / `405` | URL ou método errado | Confira `-path` e use `POST` |
| `503` | WhatsApp desconectado/sem sessão | Aguarde e reenvie com backoff |
| `504` | Timeout na confirmação | Reenvie com cuidado (pode duplicar) |
| `502` | Falha no envio | Reenvie com cuidado (pode duplicar) |

**Importante:** o serviço não tem chave de idempotência. Um `504`/`502` não garante que a mensagem **não** foi entregue — retries podem duplicar a mensagem. Se a aplicação já tem um ID de negócio, registre esse ID no próprio texto ou mantenha seu controle de reenvio.

Exemplo de retry simples em Python:

```python
import time, requests

def enviar_com_retry(numero, mensagem, tentativas=3):
    for tentativa in range(1, tentativas + 1):
        try:
            return enviar_whatsapp(numero, mensagem)
        except requests.HTTPError as e:
            if e.response.status_code not in (503, 504, 502) or tentativa == tentativas:
                raise
            time.sleep(2 ** tentativa)
```

## 5. Rodar continuamente

Para testes, deixe o terminal aberto. Para uso real, configure o systemd (modelo no [README.md](../README.md#rodando-como-serviço-systemd)). Sequência recomendada:

1. Rode manualmente uma vez e escanee o QR.
2. Encerre com `Ctrl+C`.
3. Instale o serviço com `WHATSAPP_WEBHOOK_ADDR` e `BROCADOS_EXTENSAO_TOKEN` preenchidos.
4. `sudo systemctl enable --now whats-webhook`
5. `curl http://127.0.0.1:8080/health` até retornar `200`.
6. `journalctl -u whats-webhook -f` para acompanhar.

## 6. Expor para a aplicação interna via ngrok

Se a aplicação estiver fora desta máquina, use o script que sobe o serviço e o túnel juntos:

```bash
cd ~/Documentos/brocados-extensao
BROCADOS_EXTENSAO_TOKEN='segredo-longo' make tunnel
```

Equivalente a executar, em conjunto:

```bash
WHATSAPP_WEBHOOK_ADDR=127.0.0.1:18177 \
BROCADOS_EXTENSAO_TOKEN='segredo-longo' \
./brocados-extensao &

ngrok http 18177 --url https://overhelpful-readily-lynell.ngrok-free.dev &
```

O script usa `127.0.0.1:18177` (o ngrok encaminha para essa mesma porta), espera o `/health` responder, mostra a URL pública e encerra os dois processos com `Ctrl+C`. Se um dos processos morrer, o outro é encerrado.

Chamada pela aplicação interna:

```bash
curl -X POST https://overhelpful-readily-lynell.ngrok-free.dev/send \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer segredo-longo' \
  -d '{"number":"+55 11 99999-1234","message":"Pedido #123 confirmado!"}'
```

Personalizações:

```bash
WHATSAPP_WEBHOOK_PORT=18178 \
WHATSAPP_WEBHOOK_DB=./outro-numero.db \
NGROK_URL=https://outro-dominio.ngrok-free.dev \
BROCADOS_EXTENSAO_TOKEN='segredo-longo' \
make tunnel
```

O token é obrigatório no script porque a URL pública não tem outra camada de proteção.

## 7. Operação do dia a dia

- **Trocar de número:** pare o processo, apague `session.db`, execute no terminal e escanee o QR com a nova conta.
- **Vários números:** rode uma instância por número, cada uma com `-db` próprio, `-addr`/`-path` diferentes. Ex.: `:8081` com `-db n1.db` e `:8082` com `-db n2.db`.
- **Mudar a rota:** `-path /webhook/whatsapp` (ou `BROCADOS_EXTENSAO_PATH`); as URLs de integração devem acompanhar.
- **Aumentar prazo de envio:** `-send-timeout 40s` (o timeout do cliente da aplicação deve ser maior).
- **Expor para outra máquina:** obrigatório definir token, ex.: `./brocados-extensao -addr 0.0.0.0:8080 -token "segredo-longo"`; prefira reverse proxy com HTTPS.

## 8. Checklist rápido

- [ ] `./brocados-extensao` rodou e o QR foi escaneado
- [ ] `GET /health` retorna `200` e `logged_in: true`
- [ ] `POST /send` de teste retornou `200` com `message_id`
- [ ] Aplicação interna usa a URL, o token e `timeout > 20s`
- [ ] Aplicação trata `503`/`504`/`502` com retry controlado
- [ ] `session.db` está protegido e fora do versionamento
