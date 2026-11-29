# Умная стирка (smart-laundry)

Гардероб и планировщик стирки для домохозяйства: один Go-бинарник с API и встроенным Nuxt SPA.
Спецификация — [docs/SPEC.md](docs/SPEC.md).

## Требования
- Go 1.27+
- Node.js 24+ и pnpm

## Запуск
```sh
make build            # собрать фронт и бинарник bin/smart-laundry
./bin/smart-laundry   # http://localhost:8080
```

Разработка: `make dev` — Go на :8080 и `nuxi dev` на :3000 (запросы `/api` проксируются на :8080).

## Проверки
```sh
make test    # go test + vitest
make lint    # go vet, gofmt, eslint, nuxt typecheck
make smoke   # собрать бинарник и проверить /api/health и отдачу SPA
```

## Лицензия
MIT
