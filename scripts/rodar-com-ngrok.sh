#!/usr/bin/env bash
# Sobe o brocados-extensao e o túnel ngrok juntos.
#
# Uso:
#   BROCADOS_EXTENSAO_TOKEN='segredo-longo' ./scripts/rodar-com-ngrok.sh
#
# Variáveis opcionais (aceita também BROCADOS_WHATSAPP_* e WHATSAPP_WEBHOOK_*):
#   BROCADOS_EXTENSAO_PORT  (padrão 18177)
#   BROCADOS_EXTENSAO_DB    (padrão ./session.db)
#   NGROK_URL               (padrão https://overhelpful-readily-lynell.ngrok-free.dev)

set -euo pipefail

cd "$(dirname "$0")/.."

PORT="${BROCADOS_EXTENSAO_PORT:-${BROCADOS_WHATSAPP_PORT:-${WHATSAPP_WEBHOOK_PORT:-18177}}}"
DB="${BROCADOS_EXTENSAO_DB:-${BROCADOS_WHATSAPP_DB:-${WHATSAPP_WEBHOOK_DB:-./session.db}}}"
NGROK_URL="${NGROK_URL:-https://overhelpful-readily-lynell.ngrok-free.dev}"
TOKEN="${BROCADOS_EXTENSAO_TOKEN:-${BROCADOS_WHATSAPP_TOKEN:-${WHATSAPP_WEBHOOK_TOKEN:-}}}"

if [[ -z "$TOKEN" ]]; then
  echo "ERRO: defina WHATSAPP_WEBHOOK_TOKEN antes de expor o serviço pelo ngrok." >&2
  echo "Exemplo: WHATSAPP_WEBHOOK_TOKEN='segredo-longo' $0" >&2
  exit 2
fi

if ! command -v ngrok >/dev/null 2>&1; then
  echo "ERRO: ngrok não encontrado no PATH." >&2
  exit 1
fi

if [[ ! -x ./brocados-extensao ]]; then
  echo "Compilando binário..."
  go build -o brocados-whatsapp .
fi

echo "==> Serviço:  http://127.0.0.1:${PORT}/send (db: ${DB})"
echo "==> Público:   ${NGROK_URL}/send"
echo "==> Auth:      Authorization: Bearer <token> ou X-API-Key: <token>"
echo "==> Ctrl+C encerra os dois processos."

APP_PID=""
NGROK_PID=""

cleanup() {
  trap - EXIT INT TERM
  if [[ -n "$NGROK_PID" ]]; then
    kill "$NGROK_PID" 2>/dev/null || true
  fi
  if [[ -n "$APP_PID" ]]; then
    kill "$APP_PID" 2>/dev/null || true
    wait "$APP_PID" 2>/dev/null || true
  fi
}
trap cleanup EXIT INT TERM

BROCADOS_EXTENSAO_ADDR="127.0.0.1:${PORT}" \
BROCADOS_EXTENSAO_DB="$DB" \
BROCADOS_EXTENSAO_TOKEN="$TOKEN" \
  ./brocados-extensao &
APP_PID=$!

# Aguarda o servidor HTTP responder (503 também conta: significa que subiu).
for _ in $(seq 1 30); do
  if curl -s -o /dev/null --max-time 1 "http://127.0.0.1:${PORT}/health"; then
    break
  fi
  sleep 1
done

ngrok http "$PORT" --url "$NGROK_URL" &
NGROK_PID=$!

# Encerra tudo se qualquer um dos dois processos terminar.
wait -n "$APP_PID" "$NGROK_PID" || true
