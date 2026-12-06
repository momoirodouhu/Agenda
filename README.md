# Agenda

Self-hosted calendar for creative studios and freelancers. Personal and shared calendars,
with real CalDAV sync to the apps people already use.

One Go binary serves the JSON API, the CalDAV endpoint, and the built SvelteKit client, so
a deployment is a single container behind a single Traefik router.


> **OIDC sign-in.** Agenda signs people in through any standards-compliant OIDC
> issuer; accounts, profile, locale and picture follow the OIDC claims.
> Set the environment by any means (`.env`, compose, your orchestrator).

## What it does

- Personal and shared calendars, with per-calendar `reader`, `writer`, and `admin` roles
- Events with locations, all-day flags, recurrence rules, attendees, and conference links
- CalDAV server at `/dav` with `.well-known` discovery, so Apple Calendar, iOS,
  Thunderbird, and DAVx⁵ sync natively
- Sign-in through any OpenID Connect provider (Pocket ID, Authentik, Keycloak, …) only; no local sign-up or passwords
- HTTP Basic Auth for CalDAV clients, with an API token as the password
- OIDC access and refresh tokens encrypted at rest with AES-GCM

## Stack

| Layer | Tech |
|---|---|
| API | Go 1.26.11, Chi v5, GORM, PostgreSQL 16, [tronc](https://github.com/FacileStudio/tronc) v0.27.0, [porte](https://github.com/FacileStudio/porte) v0.20.1 |
| CalDAV | go-webdav v0.7.0 (vendored and patched), go-ical |
| Client | SvelteKit 5 (runes), Tailwind CSS 4, muse |
| Deploy | Docker Compose, one distroless container behind Traefik |

## Quick start

`docker-compose.yml` publishes no host port and expects the external `dokploy-network`
with Traefik in front of it. It is how Agenda deploys, not how you browse it locally.

```sh
cp .env.example .env
docker compose up -d --build
```

### Local development

```sh
mise run install    # client dependencies
mise run db         # Postgres on :5442
mise run dev        # the API on :4000
mise run client     # the client dev server on :5173
```

The API never reads a `.env` file — there is no `godotenv` call in `env.Load`, so it takes
configuration from the process environment only. See [docs/development.md](docs/development.md).

The client calls `/api` relative to the page; in development Vite proxies it to the API on
`:4000`.

## Configuration

| Variable | What it does |
|---|---|
| `DB_USER`, `DB_PASSWORD` | Required unless `DATABASE_URL` is set; the DSN is assembled from them |
| `DATABASE_URL` | Full Postgres DSN, which short-circuits the `DB_*` assembly |
| `ENCRYPTION_KEY` | Passphrase for encrypting OIDC tokens at rest. Optional but recommended |
| `PORT` | HTTP listen port, `4000` by default in this repo |
| `CORS_ALLOWED_ORIGINS` | Comma-separated browser origins, only needed for a split deploy |
| `STORAGE_DIR` | Root for uploaded avatars, served back under `/files/` |

Full reference: [docs/configuration.md](docs/configuration.md).

## Structure

```
apps/
  api/       Go backend — modules/ (auth, calendars, events, users, settings,
             live, mcp, caldav), schemas/ (GORM models), vendor/ (patched go-webdav)
  client/    SvelteKit 5 SPA, built into the API image and served by it
scripts/     check.sh, the quality gate the pre-push hook runs
docs/        Architecture, configuration, development, deployment, API
```

## Documentation

| Doc | What's in it |
|---|---|
| [Architecture](docs/architecture.md) | Request flow, data model, CalDAV, how the pieces fit |
| [Configuration](docs/configuration.md) | Every environment variable and default |
| [Development](docs/development.md) | Local setup, tests, the quality gate, the vendored patch |
| [Deployment](docs/deployment.md) | Docker Compose, Dokploy, Traefik routing |
| [API](docs/api.md) | HTTP endpoints, payloads, and the CalDAV URL space |

---

## Credits

Icons are Solar by 480 Design ([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)), bundled through muse and `@iconify-json/solar`, and drawn by `iconify-icon`.

## License

Agenda is licensed under the [GNU Affero General Public License v3.0](LICENSE) (`AGPL-3.0-only`).
