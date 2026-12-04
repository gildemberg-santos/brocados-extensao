#!/usr/bin/env bash
# Envia uma mensagem pelo brocados-extensao (webhook de WhatsApp).
#
# Uso:
#   BROCADOS_EXTENSAO_URL=http://127.0.0.1:8080 \
#   BROCADOS_EXTENSAO_TOKEN=segredo \
#   ./examples/enviar.sh "+55 11 99999-1234" "Mensagem de teste" "+55 11 88888-8888"
#
# O terceiro argumento (storeNumber) é opcional.
#
# Variáveis (aceita também BROCADOS_WHATSAPP_* e WHATSAPP_WEBHOOK_*):
#   BROCADOS_EXTENSAO_URL   (padrão http://127.0.0.1:8080)
#   BROCADOS_EXTENSAO_TOKEN (opcional)
#   BROCADOS_EXTENSAO_PATH  (padrão /send)

set -euo pipefail

if [[ $# -lt 2 || $# -gt 3 ]]; then
  echo "Uso: $0 <numero> <mensagem> [storeNumber]" >&2
  exit 2
fi

base="${BROCADOS_EXTENSAO_URL:-${BROCADOS_WHATSAPP_URL:-${WHATSAPP_WEBHOOK_URL:-http://127.0.0.1:8080}}}"
path="${BROCADOS_EXTENSAO_PATH:-${BROCADOS_WHATSAPP_PATH:-${WHATSAPP_WEBHOOK_PATH:-/send}}}"
token="${BROCADOS_EXTENSAO_TOKEN:-${BROCADOS_WHATSAPP_TOKEN:-${WHATSAPP_WEBHOOK_TOKEN:-}}}"

payload="$(python3 - "$1" "$2" "${3:-}" <<'PY'
import json, sys
data = {"number": sys.argv[1], "message": sys.argv[2]}
if sys.argv[3]:
    data["storeNumber"] = sys.argv[3]
print(json.dumps(data, ensure_ascii=False))
PY
)"

headers=(-H 'Content-Type: application/json')
if [[ -n "$token" ]]; then
  headers+=(-H "Authorization: Bearer $token")
fi

curl --fail-with-body --silent --show-error \
  --max-time 30 \
  "${headers[@]}" \
  -X POST \
  -d "$payload" \
  "${base%/}${path}"
echo
