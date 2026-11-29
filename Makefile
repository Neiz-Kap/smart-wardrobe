SHELL := /bin/bash
.DEFAULT_GOAL := build

BIN      := bin/smart-laundry
WEB_DIST := internal/webui/dist
PNPM     := pnpm -C web

.PHONY: test lint web build dev smoke e2e sqlc clean

web/node_modules: web/package.json web/pnpm-lock.yaml
	$(PNPM) install --frozen-lockfile
	@touch web/node_modules

test: web/node_modules
	go test ./...
	$(PNPM) test

lint: web/node_modules
	go vet ./...
	sqlc diff
	@out="$$(gofmt -l cmd internal)"; \
	  if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi
	$(PNPM) lint
	$(PNPM) typecheck

web: web/node_modules
	$(PNPM) generate
	find $(WEB_DIST) -mindepth 1 ! -name .gitkeep -delete
	cp -r web/.output/public/. $(WEB_DIST)/
	# 200.html is Nuxt's SPA shell; the prerendered index.html is not needed.
	cp web/.output/public/200.html $(WEB_DIST)/index.html

build: web
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN) ./cmd/smart-laundry

smoke: build
	./scripts/smoke.sh $(BIN)

e2e: build
	$(PNPM) exec playwright install chromium
	$(PNPM) exec playwright test

sqlc:
	sqlc generate

dev: web/node_modules
	@trap 'kill 0' EXIT; \
	  go run ./cmd/smart-laundry & \
	  $(PNPM) dev --port 3000 & \
	  wait

clean:
	rm -rf bin web/.output web/.nuxt
	find $(WEB_DIST) -mindepth 1 ! -name .gitkeep -delete
