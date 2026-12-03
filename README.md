# Smart Laundry

**A household wardrobe and a deterministic laundry planner, shipped as a single ~14 MB binary.**

Mark what you wore, and the app decides *what to wash with what, and how*: it groups dirty items into compatible loads
by colour and care label (ISO 3758 / GINETEX), picks a program on your machine, and explains every decision.
Two people share one household, so a black polo with a delicate print and a partner's black underwear can end up in
the **same** 30° delicate load, saving water, without anyone reading a tag.

> The product UI is in Russian (the target users are a Russian-speaking household); code, identifiers, commits and
> docs are in English.

<p align="center">
  <img src="docs/screenshots/loads-375.png" alt="Loads board" width="230">
  <img src="docs/screenshots/care-label-375.png" alt="Care label editor" width="230">
  <img src="docs/screenshots/wardrobe-375.png" alt="Wardrobe" width="230">
</p>

## The problem

Sorting laundry by hand means reading care labels (ISO 3758 / GINETEX), remembering whose black polo bleeds, and still
ending up with more half-empty loads than necessary. For two people sharing a household it also means nobody knows
what is actually dirty.

## The solution

A deterministic planner turns "what we wore" into "what to wash with what, and how", with a rationale for every load.
It runs as a PWA served by a single self-contained Go binary, so it can live on any always-on home machine.

## Why this project is interesting

| | |
|---|---|
| **Pure, deterministic domain core** | The planner is a side-effect-free package: no DB, no HTTP, no clock, no randomness. Same input, same output, including when the input order is shuffled. **100% statement coverage.** |
| **Care labels as an algebra** | "Strictest rule wins" is modelled as a merge over a bounded semilattice (commutative, associative, idempotent, with a neutral element). The laws are tested exhaustively over a label corpus rather than by a few hand-picked cases. |
| **One artifact, zero runtime dependencies** | Go API + embedded Nuxt SPA in one static binary (`CGO_ENABLED=0`), SQLite via pure-Go `modernc.org/sqlite`, migrations embedded with `goose`. Runs from a 16 MB distroless, non-root image. |
| **Type-safe data layer** | SQL is written as SQL and compiled by `sqlc` into typed Go; CI-style `sqlc diff` runs inside `make lint`, so generated code can never drift. |
| **Concurrency treated seriously** | Race-prone transitions are single conditional statements inside a transaction (see [Key decisions](#key-decisions)), with regression tests. |
| **Tested at every level** | Table-driven unit tests, HTTP tests against a real temp SQLite file (including "restart the server and the state is still there"), vitest for client logic, and Playwright e2e at a 375px viewport with real drag-and-drop and offline mode. |
| **Installable PWA** | Service-worker app shell, Russian manifest, offline banner. Verified by an e2e test that goes offline and reloads. |

## How the planner works

`internal/planner` takes items, a machine (or "hand wash"), and a strategy, and returns loads plus a list of items that
must not be washed at all.

```mermaid
flowchart LR
    A[Dirty items] --> B{Washable?}
    B -- "dry-clean / steam-only / do-not-wash" --> N[Not-washable list<br/>with advice]
    B -- yes --> C[Hard groups<br/>colour, bleeds, machine vs hand]
    C --> D[Cluster by strategy tolerance<br/>quality=1 step, balanced=2, minimum=unbounded]
    D --> E[First-fit-decreasing bin packing<br/>50% cap for delicate and wool]
    E --> F[Merge labels: strictest wins<br/>temp, mode, spin, bleach, tumble]
    F --> G[Match a machine program]
    G --> H[Pre-treatment, drying, detergent hints]
    H --> I[Human-readable rationale]
```

- **Strictness ordering.** Temperature steps `95 > 60 > 40 > 30 > cold > none` and wash modes
  `normal < mild < very_mild < hand < do_not_wash` give every item a position; a load's settings are the minimum
  temperature, the most delicate mode, the lowest spin and the strictest bleach/tumble of its items.
- **Strategies are tolerances.** For each item the planner measures the *downgrade* (how many steps colder or more
  delicate the load is than the item allows). `quality` allows at most 1 step, `balanced` 2, `minimum` is unbounded and
  minimises the number of loads. The same basket yields more loads under `quality` than under `minimum`, and a test
  asserts exactly that.
- **Explainability.** Every load carries a rationale naming the limiting item, for example:
  *"Ограничение задаёт «Поло FILA»: 30°, деликатная, без барабана."* ("The limit is set by the FILA polo: 30°, delicate, no tumble dryer.")
- **Manual overrides stay safe.** Dragging an item to another load re-runs `planner.Evaluate` on both loads and returns
  the hard rules the move breaks (mixed colours, bleeding items, tolerance exceeded, overload) instead of silently
  allowing it.

## Architecture

```mermaid
flowchart TB
    subgraph Browser
      SPA["Nuxt 4 SPA (Vue 3, TS, Nuxt UI)<br/>PWA service worker"]
    end
    subgraph "Single Go binary"
      API["internal/api<br/>chi router, sessions, DTOs"]
      WEB["internal/webui<br/>go:embed + SPA fallback"]
      PLAN["internal/planner (pure)"]
      CARE["internal/care<br/>ISO 3758 model"]
      STORE["internal/store<br/>sqlc queries, goose migrations, lifecycle rules"]
    end
    DB[("SQLite file<br/>WAL, foreign keys")]
    SPA -- "/api/*" --> API
    SPA -- "static assets" --> WEB
    API --> PLAN --> CARE
    API --> STORE
    STORE --> DB
```

| Package | Responsibility |
|---|---|
| `internal/care` | Typed care-label model, strictness orderings, `Merge`, defaults per category and fabric |
| `internal/planner` | Pure planning algorithm: grouping, tolerance clustering, packing, program matching, rationale |
| `internal/store` | SQLite access, embedded migrations, sqlc-generated queries, load lifecycle state machine |
| `internal/api` | HTTP handlers, auth middleware, validation, uploads |
| `internal/webui` | Embedded SPA with client-side-routing fallback, correct MIME types and cache headers |
| `web/` | Nuxt app: typed API client, store factories, pages, PWA config, vitest and Playwright |

## Key decisions

Decisions worth a closer look:

- **Atomic state transitions, not check-then-act.** Two household members can press "split into loads" at the same
  moment. Items are claimed with `UPDATE items SET state='in_load' … WHERE id=? AND household_id=? AND state='dirty'`
  inside the transaction; zero affected rows aborts the whole plan with `409`. Invites are single-use by the same
  technique (`UPDATE invites … WHERE used_at IS NULL AND expires_at > ?`).
- **Lifecycle as a small, explicit state machine.** `created → running → drying → done`, with cancellation allowed until
  done. Item effects are tied to transitions: `done`/archive/delete make items clean with `wear_count = 0`; `cancelled`
  returns them to the basket. Invalid transitions return `409`.
- **Tenant isolation by construction.** Every item/load/machine query carries `household_id`; cross-household access
  returns `404`, not `403`, so ids cannot be probed. Covered by tests per resource.
- **Sessions.** Cookies are `HttpOnly; SameSite=Lax` (`Secure` behind HTTPS), the database stores only an HMAC-SHA256 of
  the token, so a leaked database does not leak live sessions.
- **Photo uploads.** Size capped at 5 MB, type decided by content sniffing (not the client's header), JPEG/PNG/WebP
  only, random server-side file names, served only to the owning household with `nosniff`.
- **SQLite done right for a single node.** WAL, `foreign_keys=ON`, `busy_timeout`, `_txlock=immediate` so write
  transactions don't deadlock on lock upgrades. Pure-Go driver keeps cross-compilation and `scratch`-style images trivial.
- **Testable frontend logic without a framework runtime.** Composables such as the items and loads stores are factories
  over an injected API, so they are unit-tested with plain vitest. The typed client mirrors the Go DTOs.
- **Honest e2e.** Drag-and-drop is tested with real mouse events through the actual `vue-draggable-plus`/SortableJS
  stack, and the PWA test goes offline and reloads to prove the shell comes from the service-worker cache.

## Tests

Table-driven Go unit tests, HTTP tests against a real temporary SQLite file, vitest for client logic and Playwright e2e
at a 375px viewport. See [Development](#development) for the commands and coverage.

## Quick start

### Docker Compose

```sh
docker compose up -d --build
# http://localhost:8080  (data and photos persist in ./data)
```

### From source

Requires Go 1.27+, Node.js 24+ and pnpm 11+.

```sh
make build              # nuxt generate -> embed -> bin/smart-laundry
./bin/smart-laundry     # http://localhost:8080
```

First run: create a household, generate an invite link on the **Home** tab for the second person, add a machine
(**Machines → Add → Apply the typical program set**), add a few items, mark them dirty, and press **Split into loads**
in the basket.

### Configuration

| Variable | Default | Purpose |
|---|---|---|
| `SL_ADDR` | `:8080` | Listen address |
| `SL_DB_PATH` | `./data/smart-laundry.db` | SQLite file; created and migrated on start |
| `SL_UPLOAD_DIR` | `./data/uploads` | Item photos |
| `SL_SESSION_SECRET` | generated, stored in DB | HMAC key for session hashes |
| `SL_SECURE_COOKIE` | `false` | Set `true` behind an HTTPS reverse proxy |

## Development

```sh
make dev     # Go on :8080 + nuxi dev on :3000 (proxying /api)
make test    # go test ./... + vitest
make lint    # go vet, sqlc diff, gofmt, eslint, nuxt typecheck
make smoke   # build the binary and curl health, SPA fallback, manifest, service worker
make e2e     # Playwright at 375px: onboarding, wardrobe, full laundry flow, offline PWA
make sqlc    # regenerate the typed query layer
```

**Stack:** Go · chi · SQLite (`modernc.org/sqlite`) · sqlc · goose · `log/slog` · Nuxt 4 · Vue 3 · TypeScript · Nuxt UI ·
vue-draggable-plus · `@vite-pwa/nuxt` · vitest · Playwright · Docker (distroless).

**Quality gates at a glance:** 68 Go test functions and 18 vitest cases plus 3 Playwright scenarios; planner coverage
100%, care model 96%, API 83%; `go vet`, `gofmt`, `sqlc diff`, ESLint and `vue-tsc` are all clean.

### Run it on your home network

Run the container on any always-on machine and open `http://<host>:8080` from your phone. Installing the app as a PWA
requires HTTPS: the easiest options are `tailscale serve --bg 8080` or Caddy with `tls internal`; set
`SL_SECURE_COOKIE=true` behind either. Do not expose the port to the public internet: authentication is intentionally
minimal (invite links and cookie sessions).

### Backups

Everything is one SQLite file plus the uploads folder. The database runs in WAL mode, so use the online backup rather
than a plain `cp`:

```sh
sqlite3 data/smart-laundry.db ".backup 'backup/smart-laundry-$(date +%F).db'"
cp -r data/uploads backup/uploads-$(date +%F)
```

## Scope

This is an MVP. Out of scope by design: AI features, weather, garment catalogue/outfits, parsing machine manuals,
i18n and app-store packaging. The full product spec is in [docs/SPEC.md](docs/SPEC.md).

## License

MIT, see [LICENSE](LICENSE).
