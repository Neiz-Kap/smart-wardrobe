#!/usr/bin/env bash
# Starts the built single binary on a fresh database for Playwright.
set -euo pipefail
cd "$(dirname "$0")/../.."
rm -rf bin/.e2e
mkdir -p bin/.e2e
exec env SL_ADDR=127.0.0.1:18090 SL_DB_PATH=bin/.e2e/sl.db SL_UPLOAD_DIR=bin/.e2e/uploads bin/smart-laundry
