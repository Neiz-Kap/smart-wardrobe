#!/usr/bin/env bash
# Starts the built binary against a scratch data dir (bin/.smoke) and checks
# that the API and the embedded SPA are served.
set -euo pipefail

cd "$(dirname "$0")/.."
bin="${1:-bin/smart-laundry}"
port="${SMOKE_PORT:-18080}"
base="http://127.0.0.1:${port}"

rm -rf bin/.smoke
mkdir -p bin/.smoke

SL_ADDR="127.0.0.1:${port}" SL_DB_PATH="bin/.smoke/sl.db" SL_UPLOAD_DIR="bin/.smoke/uploads" \
  "${bin}" >bin/.smoke/server.log 2>&1 &
pid=$!
cleanup() { kill "${pid}" 2>/dev/null || true; wait "${pid}" 2>/dev/null || true; }
trap cleanup EXIT

for _ in $(seq 1 50); do
  curl -fsS "${base}/api/health" >/dev/null 2>&1 && break
  sleep 0.1
done

fail() { echo "SMOKE FAIL: $*" >&2; cat bin/.smoke/server.log >&2; exit 1; }

[[ "$(curl -fsS "${base}/api/health")" == *'"status":"ok"'* ]] || fail "health"
curl -fsS "${base}/" | grep -q '<div id="__nuxt"' || fail "index.html at /"
shell="$(curl -fsS "${base}/")"
[[ "$(grep -o '</html>' <<<"${shell}" | wc -l)" == "1" && "${shell}" == *'</html>' ]] || fail "index.html must end with a single </html>"
curl -fsS "${base}/wardrobe/some/client/route" | grep -q '<div id="__nuxt"' || fail "SPA fallback"
curl -fsS -o /dev/null -w '%{content_type}' "${base}/manifest.webmanifest" | grep -q 'application/manifest+json' || fail "manifest content type"
curl -fsS "${base}/manifest.webmanifest" | grep -q '"name":"Умная стирка"' || fail "manifest name"
curl -fsS "${base}/sw.js" | grep -q 'url:`200`' || fail "service worker must precache the app shell"
code="$(curl -s -o /dev/null -w '%{http_code}' "${base}/api/does-not-exist")"
[[ "${code}" == "404" ]] || fail "unknown /api path returned ${code}, want 404"
echo "smoke OK"
