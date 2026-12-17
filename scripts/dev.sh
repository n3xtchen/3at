#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

STRIPE_WEBHOOK_EVENTS="${STRIPE_WEBHOOK_EVENTS:-payment_intent.succeeded,payment_intent.canceled,payment_intent.payment_failed}"
STRIPE_WEBHOOK_URL="${STRIPE_WEBHOOK_URL:-http://127.0.0.1:8080/api/v1/webhooks/stripe}"

run_stripe_listen() {
  exec stripe listen \
    --events "$STRIPE_WEBHOOK_EVENTS" \
    --forward-to "$STRIPE_WEBHOOK_URL"
}

SEED_FLAG=""
STRIPE_LISTEN_ONLY=false
for arg in "$@"; do
  case "$arg" in
    --seed)
      SEED_FLAG="--seed"
      ;;
    --stripe-listen)
      STRIPE_LISTEN_ONLY=true
      ;;
    *)
      echo "Unknown option: $arg" >&2
      exit 1
      ;;
  esac
done

if [[ "$STRIPE_LISTEN_ONLY" == "true" ]]; then
  run_stripe_listen
fi

if [[ "${SEED_DATA:-false}" == "true" || "${APP_SEED_DATA:-false}" == "true" ]]; then
  SEED_FLAG="--seed"
fi

PIDS=()

cleanup() {
  echo ""
  echo "Stopping development services..."
  for pid in "${PIDS[@]:-}"; do
    if kill -0 "$pid" 2>/dev/null; then
      kill "$pid" 2>/dev/null || true
    fi
  done
  wait 2>/dev/null || true
}

trap cleanup INT TERM EXIT

# 1. Stripe CLI Webhook listener (optional but recommended for async webhook events)
if command -v stripe >/dev/null 2>&1; then
  WEBHOOK_SECRET="$(stripe listen --print-secret 2>/dev/null | tr -d '[:space:]' || true)"
  if [[ -n "$WEBHOOK_SECRET" && "$WEBHOOK_SECRET" == whsec_* ]]; then
    export STRIPE_WEBHOOK_SECRET="$WEBHOOK_SECRET"
    echo "[stripe] Using webhook signing secret from local Stripe CLI."
    echo "[stripe] Starting webhook forwarder -> $STRIPE_WEBHOOK_URL"
    run_stripe_listen &
    PIDS+=($!)
  else
    echo "[stripe] Warning: Stripe CLI is not logged in (run 'stripe login' to enable local webhooks)."
    echo "[stripe] Falling back to active order status sync on /orderdetails/:id."
  fi
else
  echo "[stripe] Warning: Stripe CLI not found. Local webhooks disabled; active sync remains enabled."
fi

# 2. Go Backend
echo "[backend] Starting Gin server on http://127.0.0.1:8080 ..."
if [[ -n "$SEED_FLAG" ]]; then
  echo "[backend] Test data seeding enabled (--seed)."
fi
(cd "$ROOT_DIR/backend" && go run ./cmd/server ${SEED_FLAG:+"$SEED_FLAG"}) &
PIDS+=($!)

# 3. Vite Frontend
echo "[frontend] Starting Vite dev server on http://localhost:5173 ..."
npm --prefix "$ROOT_DIR/frontend" run dev &
PIDS+=($!)

echo "[dev] All services launched. Press Ctrl+C to stop."
wait
