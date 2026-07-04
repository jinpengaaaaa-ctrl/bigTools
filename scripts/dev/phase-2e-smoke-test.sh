#!/usr/bin/env bash
set -euo pipefail

if [[ "${ALLOW_PHASE2E_SMOKE:-}" != "1" ]]; then
  echo "Refusing to run. Set ALLOW_PHASE2E_SMOKE=1 for a local/test environment." >&2
  exit 1
fi

API_BASE_URL="${API_BASE_URL:-http://127.0.0.1:8080}"
case "$API_BASE_URL" in
  *example.com*|*bigTools.shop*|*bigtools.shop*|*bigTools.admin*|*bigtools.admin*)
    echo "Refusing to run against a production-looking host: $API_BASE_URL" >&2
    exit 1
    ;;
esac

if [[ -z "${ADMIN_TOKEN:-}" ]]; then
  echo "ADMIN_TOKEN is required. Use a test admin token only." >&2
  exit 1
fi
if [[ -z "${PRODUCT_ID:-}" ]]; then
  echo "PRODUCT_ID is required." >&2
  exit 1
fi

for bin in curl jq; do
  if ! command -v "$bin" >/dev/null 2>&1; then
    echo "$bin is required." >&2
    exit 1
  fi
done

suffix="$(date +%s)"
SKU_ID="${SKU_ID:-0}"
SUPPLIER_USERNAME="${SUPPLIER_USERNAME:-phase2e_supplier_${suffix}}"
SUPPLIER_EMAIL="${SUPPLIER_EMAIL:-phase2e_supplier_${suffix}@example.test}"
SUPPLIER_PHONE="${SUPPLIER_PHONE:-139${suffix: -8}}"
SUPPLIER_PASSWORD="${SUPPLIER_PASSWORD:-Phase2e_${suffix}_Pwd1}"
SMOKE_CARD_SECRET="${SMOKE_CARD_SECRET:-phase2e-${suffix}-stock}"

api() {
  local method="$1"
  local path="$2"
  local body="${3:-}"
  shift 3 || true
  if [[ -n "$body" ]]; then
    curl -fsS -X "$method" "$API_BASE_URL$path" \
      -H 'Content-Type: application/json' \
      "$@" \
      -d "$body"
  else
    curl -fsS -X "$method" "$API_BASE_URL$path" "$@"
  fi
}

admin_auth=(-H "Authorization: Bearer ${ADMIN_TOKEN}")

echo "1/16 Register supplier"
register_payload="$(jq -n \
  --arg username "$SUPPLIER_USERNAME" \
  --arg email "$SUPPLIER_EMAIL" \
  --arg phone "$SUPPLIER_PHONE" \
  --arg password "$SUPPLIER_PASSWORD" \
  '{username:$username,email:$email,phone:$phone,password:$password,display_name:"Phase 2E Smoke Supplier"}')"
register_response="$(api POST /api/v1/supplier/auth/register "$register_payload")"
supplier_id="$(jq -r '.data.supplier.id // empty' <<<"$register_response")"
if [[ -z "$supplier_id" ]]; then
  echo "Could not parse supplier id." >&2
  exit 1
fi
echo "Supplier registered with pending review status."

echo "2/16 Approve supplier"
api POST "/api/v1/admin/suppliers/${supplier_id}/approve" "" "${admin_auth[@]}" >/dev/null

echo "3/16 Grant supplier product permission"
permission_payload='{"can_view_total_stock":true,"can_add_stock":true,"can_delete_own_stock":true,"can_view_own_stock_detail":true,"can_handle_after_sale":true,"can_view_full_card":false}'
api PUT "/api/v1/admin/suppliers/${supplier_id}/product-permissions/${PRODUCT_ID}" "$permission_payload" "${admin_auth[@]}" >/dev/null

echo "4/16 Supplier login"
login_payload="$(jq -n --arg login "$SUPPLIER_USERNAME" --arg password "$SUPPLIER_PASSWORD" '{login:$login,password:$password}')"
login_response="$(api POST /api/v1/supplier/auth/login "$login_payload")"
supplier_token="$(jq -r '.data.token // empty' <<<"$login_response")"
if [[ -z "$supplier_token" ]]; then
  echo "Could not parse supplier token." >&2
  exit 1
fi
supplier_auth=(-H "Authorization: Bearer ${supplier_token}")
echo "Supplier login succeeded. Token is stored in memory only."

echo "5/16 Supplier lists authorized products"
api GET "/api/v1/supplier/products?page=1&page_size=20" "" "${supplier_auth[@]}" >/dev/null

echo "6/16 Supplier adds stock"
stock_payload="$(jq -n --argjson sku_id "$SKU_ID" --arg secret "$SMOKE_CARD_SECRET" '{sku_id:$sku_id,secret:$secret}')"
stock_response="$(api POST "/api/v1/supplier/products/${PRODUCT_ID}/cards" "$stock_payload" "${supplier_auth[@]}")"
card_id="$(jq -r '.data.cards[0].id // empty' <<<"$stock_response")"
if [[ -z "$card_id" ]]; then
  echo "Could not parse created card id." >&2
  exit 1
fi
echo "Stock added. Card secret was not printed."

echo "7/16 Supplier reads stock summary"
api GET "/api/v1/supplier/products/${PRODUCT_ID}/stock-summary?sku_id=${SKU_ID}" "" "${supplier_auth[@]}" >/dev/null

echo "8/16 Supplier deletes available stock"
api DELETE "/api/v1/supplier/cards/${card_id}" "" "${supplier_auth[@]}" >/dev/null

if [[ -z "${SMOKE_ORDER_NO:-}" || -z "${SMOKE_ORDER_EMAIL:-}" || -z "${SMOKE_ORDER_PASSWORD:-}" || -z "${SMOKE_SOLD_CARD_SECRET:-}" ]]; then
  echo "9-16 skipped: set SMOKE_ORDER_NO, SMOKE_ORDER_EMAIL, SMOKE_ORDER_PASSWORD, and SMOKE_SOLD_CARD_SECRET to exercise after-sale flow."
  exit 0
fi

echo "9/16 Create guest after-sale ticket"
after_sale_payload="$(jq -n \
  --arg order_no "$SMOKE_ORDER_NO" \
  --arg email "$SMOKE_ORDER_EMAIL" \
  --arg order_password "$SMOKE_ORDER_PASSWORD" \
  --argjson product_id "$PRODUCT_ID" \
  --argjson sku_id "$SKU_ID" \
  --arg card_secret "$SMOKE_SOLD_CARD_SECRET" \
  '{order_no:$order_no,email:$email,order_password:$order_password,product_id:$product_id,sku_id:$sku_id,card_secret:$card_secret,contact_email:"phase2e-smoke@example.test",reason:"invalid_card",description:"Phase 2E smoke after-sale",desired_resolution:"replace"}')"
after_sale_response="$(api POST /api/v1/guest/after-sales "$after_sale_payload")"
ticket_id="$(jq -r '.data.ticket.id // empty' <<<"$after_sale_response")"
if [[ -z "$ticket_id" ]]; then
  echo "Could not parse after-sale ticket id." >&2
  exit 1
fi
echo "After-sale ticket created. Sold card secret was not printed."

echo "10/16 Admin lists after-sale tickets"
api GET "/api/v1/admin/after-sales?order_no=${SMOKE_ORDER_NO}" "" "${admin_auth[@]}" >/dev/null

echo "11/16 Admin assigns supplier"
assign_payload="$(jq -n --argjson supplier_id "$supplier_id" '{supplier_id:$supplier_id,remark:"phase2e smoke assign"}')"
api PATCH "/api/v1/admin/after-sales/${ticket_id}/assign-supplier" "$assign_payload" "${admin_auth[@]}" >/dev/null

echo "12/16 Supplier reads after-sale detail"
api GET "/api/v1/supplier/after-sales/${ticket_id}" "" "${supplier_auth[@]}" >/dev/null

echo "13/16 Supplier replies"
api POST "/api/v1/supplier/after-sales/${ticket_id}/messages" '{"content":"Phase 2E smoke supplier reply"}' "${supplier_auth[@]}" >/dev/null

echo "14/16 Supplier marks resolved"
api POST "/api/v1/supplier/after-sales/${ticket_id}/mark-resolved" '{"content":"Phase 2E smoke supplier resolved"}' "${supplier_auth[@]}" >/dev/null

echo "15/16 Admin closes after-sale ticket"
api POST "/api/v1/admin/after-sales/${ticket_id}/close" '{"remark":"phase2e smoke close"}' "${admin_auth[@]}" >/dev/null

echo "16/16 Smoke test completed"
