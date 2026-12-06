# Agenda — Development

Getting a local Agenda running, the tasks that exist, the quality gate, and the one thing
in this repo you must not regenerate blindly.

## Prerequisites

| Tool | Version | Why |
|---|---|---|
| Go | 1.26 | `apps/api/go.mod` declares `go 1.26.11`; `mise.toml` pins `go = "1.26"` |
| Bun | any recent | Client package manager and dev server |
| Docker | any recent | Postgres 16 for local development |
| mise | optional | Runs the tasks below; each is a one-line shell command you can run by hand |

## Setup

```sh
mise run hooks
mise run install
mise run db
```

`mise run hooks` installs `lefthook.yml`'s hooks: a pre-push hook that runs `scripts/check.sh`.
`mise run install` runs `bun install --frozen-lockfile` in `apps/client`.

`mise run db` runs `docker compose -f docker-compose.yml -f docker-compose.dev.yml up db -d`.
The dev overlay maps **5442**, not 5432, so it cannot collide with a Postgres already
listening on the default port.

## Running

The API takes configuration from the process environment — **there is no `.env` loading in
the Go code**. Export what you need by hand or via your shell:

```sh
cd apps/api
DB_USER=agenda DB_PASSWORD=agenda DB_HOST=localhost DB_PORT=5442 \
  CORS_ALLOWED_ORIGINS=http://localhost:5173 go run .
```

The client, in another terminal:

```sh
mise run client
```

The client reads no environment. It calls `/api`, relative, always, through
`requestApi` (`apps/client/src/lib/api.ts` / `apps/client/src/lib/backend.ts`).

The API listens on `:4000` and the client on `:5173`. Vite proxies `/api`, `/files` and
`/dav` to `http://127.0.0.1:4000` (`apps/client/vite.config.ts`), so development takes the
same same-origin path as production and needs no CORS origin.

Migrations run automatically at startup (`schemas.MigrateWithLogger`). To change the schema,
add the next numbered file under `apps/api/migrations/` with both `-- +goose Up` and
`-- +goose Down`, update the struct in `schemas/` by hand, and regenerate `apps/api/schema.sql`:

```sh
pg_dump --schema-only --no-owner --no-privileges --no-comments --no-tablespaces --schema=public \
  --exclude-table=goose_db_version --exclude-table=goose_db_version_id_seq "$DATABASE_URL" \
  | grep -vE '^(SET |SELECT pg_catalog\.set_config|\\restrict|\\unrestrict|--|CREATE SCHEMA)' | cat -s
```

`go run . migrate status` lists what is applied. `scripts/check.sh` fails on any
`.AutoMigrate(` outside a test file.

## Tasks

| Task | Command | What it does |
|---|---|---|
| `mise run dev` | `cd apps/api && go run .` | Run the API |
| `mise run client` | `bun run dev` in `apps/client` | Client dev server on `:5173` |
| `mise run db` | `docker compose … up db -d` | Postgres on `:5442` |
| `mise run install` | `bun install --frozen-lockfile` in `apps/client` | Client dependencies |
| `mise run check` | `sh ./scripts/check.sh` | The full quality gate: Go, then the client |
| `mise run check-go` | `sh ./scripts/check.sh --go-only` | Go half only |
| `mise run format` | `sh ./scripts/check.sh --format` | `go fmt ./...`, rewriting files in place |
| `mise run hooks` | `lefthook install --reset-hooks-path` | Installs the tracked `lefthook.yml` hooks in this clone |

Client scripts, run from `apps/client`: `bun run dev`, `bun run build`, `bun run preview`,
`bun run check` (`svelte-check` against `tsconfig.json`).

## The quality gate

`scripts/check.sh` is the gate, and lefthook's pre-push runs it. It
reports and never rewrites, except under `--format`:

1. `gofmt -l .` over `apps/api`, ignoring `vendor/`. Any listed file fails the gate.
2. `go vet ./...`
3. `go test ./...`
4. `bun run check` in `apps/client`, skipped with a warning if `bun` is not on `PATH`.

Two deliberate details worth knowing before you "fix" the script:

- **It is not invoked through mise.** `mise run` resolves every tool in the merged config
  before running any task body, so one broken tool in your global mise config would take
  the gate down with it. The hook calls `sh` directly.
- **It resolves the toolchain from `GOROOT`.** mise exports `GOROOT` for the pinned version
  but can leave an unrelated `go` earlier on `PATH`; mixing them produces
  `compile: version "X" does not match go tool version "Y"`.

Bypass once with `git push --no-verify`.

## Tests

```sh
cd apps/api
go test ./...
```

| File | What it covers |
|---|---|
| `main_test.go` | Routing: every URL the client calls is routed, unknown `/api` paths do not reach the SPA, health survives the `/api` mount, the legacy OIDC callback redirects |
| `modules/caldav/backend_test.go` | `MKCALENDAR` body parsing, tasks-only calendar detection, calendar-object fallback |
| `internal/crypto/crypto_test.go` | AES-GCM round trip, empty string, nonce uniqueness, wrong key, deterministic key derivation |

`main_test.go` carries a `clientCalls` list. **Add to it when you add an endpoint** — that
is the mechanism keeping the client and the router from drifting apart.

There is no client-side test setup.

## The vendored go-webdav patch

`apps/api/vendor/github.com/emersion/go-webdav` is **not a clean copy of v0.7.0.** It
carries four local fixes, all of them for Apple client compatibility. Running
`go mod vendor` will silently throw them away and break iOS sync, with no compile error to
warn you.

| Fix | File | Why |
|---|---|---|
| `propFindRoot` returns the requested path as the response href, not the principal path | `caldav/server.go` | iOS ignores a PROPFIND response whose href does not match the requested URL, so it never discovered `current-user-principal` and left the account inactive |
| Trailing-slash normalization on principal and home-set path comparisons | `caldav/server.go` | Clients that append `/` still match |
| `cs:getctag` exposed in calendar PROPFIND | `caldav/caldav.go`, `caldav/elements.go`, `caldav/server.go` | Apple's CalendarServer extension; lets iOS and macOS detect changes without fetching every event. Adds a `SyncToken` field to `caldav.Calendar` |
| `PropPatch` answers 207 Multi-Status with 403 per property instead of a bare 501 | `caldav/server.go` | iOS treats a 501 as a fatal server error and may mark the account inactive; a 403 propstat reads as "read-only property" and is handled gracefully |

If you must re-vendor, do it and then re-apply these by hand — the commits are
`ece0543`, `73082f0`, and `65dfa13`.

## Dependencies

Go dependencies are vendored in `apps/api/vendor`, and the Docker build runs
`go build -mod=vendor`. To add a module without touching the go-webdav patch, edit the
vendor tree by hand:

1. Add the `require` line to `go.mod`, and the two `h1:` lines from
   `go mod download -json <module>@<version>` (`Sum`, `GoModSum`) to `go.sum`.
2. Copy the module's non-test `.go` files into `vendor/<module path>/`.
3. Add its block to `vendor/modules.txt` in module-path order (`# <module> <version>`,
   `## explicit; go <version>`, then each imported package).
4. Check it: in a scratch copy of `apps/api`, `rm -rf vendor && go mod vendor`, and diff.
   Only the three go-webdav `caldav/` files may differ.

## Conventions

- Svelte 5 runes only. UI primitives come from `@facile/muse`.
- Each API module keeps the same layout: `router.go` wires paths, `controller.go` decodes
  and shapes, `service.go` holds the logic and GORM calls, `types.go` holds the request and
  response structs.
- Every new JSON endpoint goes under `/api`. Root-level paths are reserved for URLs held
  outside this repo — see [architecture.md](architecture.md#the-url-space-and-why-it-is-shaped-that-way).
- `calendars.sync_token` must be bumped on every event mutation. Both `modules/events` and
  `modules/caldav` have their own `bumpSyncToken`; a write path that skips it leaves Apple
  clients showing stale data.
