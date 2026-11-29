# CLAUDE.md — smart-laundry

Приложение «Умная стирка»: гардероб + планировщик стирки для домохозяйства. Полная спецификация: `docs/SPEC.md`
(читать перед любой задачей). План работ для ralph: `prd.json` (user stories с acceptance criteria), журнал: `progress.txt`.

## Стек (зафиксирован, не менять без явного запроса владельца)
- **Backend:** Go (последняя стабильная, сейчас 1.27), роутер `chi`, `database/sql` + SQLite через `modernc.org/sqlite`
  (pure Go, без CGO), запросы через `sqlc`, миграции `goose` (встроенные через `embed`), логирование `log/slog`.
- **Frontend:** Nuxt 4 + Vue 3 Composition API + TypeScript, SPA-режим (`ssr: false`, `nuxi generate`), Nuxt UI для компонентов,
  `vue-draggable-plus` для drag-n-drop, `@vite-pwa/nuxt` для PWA. Пакетный менеджер — `pnpm`.
- Сборка: `nuxi generate` → копирование в `internal/webui/dist` → `go:embed` → один бинарник `bin/smart-laundry`.

## Структура
```
cmd/smart-laundry/      main.go — запуск сервера
internal/planner/       ЧИСТЫЙ алгоритм разбивки на заходы (без БД/HTTP), table-driven тесты
internal/care/          модель бирок ISO 3758, дефолты по категориям/тканям
internal/store/         sqlc-код, миграции (internal/store/migrations), репозитории
internal/api/           HTTP-хендлеры, DTO, middleware (сессии)
internal/webui/         embed статики Nuxt
web/                    Nuxt-приложение
```

## Команды (Makefile)
- `make test` — `go test ./...` + `pnpm -C web test` (vitest)
- `make lint` — `go vet ./...` + `gofmt -l` пусто + `pnpm -C web lint` + `pnpm -C web typecheck`
- `make web` — сборка фронта и копирование в embed-папку
- `make build` — `make web` + `go build -o bin/smart-laundry ./cmd/smart-laundry`
- `make dev` — Go на :8080 + `nuxi dev` на :3000 с proxy `/api` → :8080

## Правила
- Язык UI и текстов `rationale` — русский. Код, идентификаторы, коммиты — английский.
- Planner — чистые функции, детерминированный результат, покрытие тестами каждой стратегии и правила «самое строгое побеждает».
- Никаких TODO-заглушек, `t.Skip`, `.only`, фейковых данных вместо реализации. Если что-то блокирует — записать в `progress.txt`.
- Каждая story заканчивается зелёными `make test` и `make lint`, затем отдельный коммит `feat(scope): ...` (Conventional Commits).
- Не пушить в удалённый репозиторий (его нет), не публиковать ничего наружу.
- Секреты не коммитить; конфиг через env (`SL_DB_PATH`, `SL_ADDR`, `SL_UPLOAD_DIR`, `SL_SESSION_SECRET`).
