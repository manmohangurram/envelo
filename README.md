<p align="center">
  <img src="docs/icon.svg" width="120" alt="Envelo: a mail envelope with a rule mark">
</p>

<h1 align="center">Envelo</h1>

<p align="center">
  <a href="https://github.com/manmohangurram/envelo/actions/workflows/ci.yml"><img src="https://github.com/manmohangurram/envelo/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/manmohangurram/envelo/actions/workflows/docker-publish.yml"><img src="https://github.com/manmohangurram/envelo/actions/workflows/docker-publish.yml/badge.svg" alt="Docker"></a>
  <a href="https://github.com/manmohangurram/envelo/blob/main/LICENSE"><img src="https://img.shields.io/github/license/manmohangurram/envelo" alt="Licence"></a>
  <a href="https://github.com/manmohangurram/envelo/tags"><img src="https://img.shields.io/github/v/tag/manmohangurram/envelo?label=release" alt="Release"></a>
  <a href="https://github.com/manmohangurram/envelo/pkgs/container/envelo"><img src="https://img.shields.io/badge/GHCR-linux%2Farm64-blue" alt="Container image"></a>
</p>

**Envelo** is a self-hosted mail rule engine for IMAP. You write conditions on the envelope — `from`,
`to`, `cc`, `subject` — and teach a template by selecting text in a real email; every matching
message becomes a structured JSON document delivered to ntfy or a webhook.

Envelo reads mail only. It never sends, moves, flags or deletes anything in the mailbox. Headers are
stored; bodies are fetched live by UID only when a parser is going to read them, then discarded.

## Current Features

- **Mailboxes over IMAP, read-only.** Multiple accounts and folders with a per-folder cursor
  (`UIDVALIDITY` + `UID`), configurable poll interval, encrypted credentials at rest, and a live
  connection test that lists readable folders without storing mail.
- **Rules on the envelope, never the body.** Conditions on `from`, `to`, `cc` or `subject` combine as
  `ALL` or `ANY` (`equals`, `contains`, `startsWith`, `endsWith`, regex). An empty condition set never
  matches, and a mailbox that does not qualify costs no body download.
- **Teach a template by selecting text.** Fields fix the document's shape and type (`string` or
  `date`); a template maps every declared field. Save is blocked until every field is mapped, and
  preview runs the same engine that evaluates real mail.
- **Newest template wins, ties are recorded.** A template added to repair a bank's changed wording is
  tried before older ones. When two complete templates match the same message, the newest is
  delivered and the tie is recorded on the match instead of stalling delivery.
- **Nothing dropped.** Every message that passed a parser's conditions has a match row — the document
  and winning template, or `FAILED_EXTRACTION` with diagnostics naming the field and missing anchor.
- **Backfill and repair.** Saving a parser or template re-evaluates stored envelopes in its mailboxes,
  so mail that arrived before the parser existed still produces matches. A repairing template revives
  a failed extraction in place; delivered and retrying matches are never overwritten.
- **Bodies are never stored.** Only from/to/cc/subject/date/UID are persisted. Opening a message,
  previewing or evaluating fetches the body over IMAP on demand and discards it; a body from a stale
  UID epoch is refused.
- **Delivery to ntfy or webhook.** Each parser owns its JSON payload template (`{{parser.name}}`,
  `{{message.*}}`, `{{data}}`, `{{data.<field>}}`). Any 2xx is success; failures record the real HTTP
  status or error, retry three times with 1m → 5m backoff, then wait for a manual `Retry`.
- **Auditable matches.** Every match keeps the delivered JSON byte-for-byte, the winning template,
  extraction diagnostics, attempts and last error. Retries reuse the same `message.id` so an
  idempotent consumer can dedupe.
- **A complete console.** Dashboard, Mail, Mailboxes, Notifiers, parser wizard/editor, Matches and
  match detail, and Settings — with light/dark themes and a mobile navigation drawer.
- **Cursor pagination.** Mail, Matches and Parsers use keyset cursors (`nextCursor` / `prevCursor`)
  with an opaque token; offset remains supported for older callers.
- **One operator, signed in.** First run asks for the single operator account; passwords are hashed
  with argon2id, sessions are server-side cookies, login attempts are rate-limited, and changing the
  password revokes other sessions.
- **Secrets encrypted at rest.** Mailbox passwords and notifier tokens are stored with an `enc:v1:`
  prefix, encrypted with a key derived from `ENVELO_SECRET_KEY`; no endpoint returns them.
- **Bounded history.** Retention (default 30 days, editable in Settings) sweeps old envelopes and
  matches daily. Parsers, templates, mailboxes and notifiers are never deleted by retention, and a
  delivery in flight is protected.
- **Configured in the UI.** Mailboxes, notifiers, parsers, templates, payloads and retention live in
  the app; only boot settings come from the environment.
- **Version is the tag.** The git tag is stamped into the binary and shown in the UI footer,
  `/api/health` and the boot log; a plain build reports `dev`.

## How it works

```
                    ┌─ poll every mailbox on its interval ──────────────────────┐
IMAP mailbox ───────┤ envelopes (from / to / cc / subject / date / UID)         │
                    └────────────────────────┬──────────────────────────────────┘
                                             ▼
                               parser conditions (ALL or ANY)
                                             │ pass
                                             ▼
                               fetch body live by UID (never stored)
                                             ▼
                      normalize text → templates (newest first) → JSON document
                                             ▼
                        match row + ntfy / webhook (retries 1m → 5m)
```

Longer notes: [`architecture/RULE_ENGINE.md`](architecture/RULE_ENGINE.md) for conditions, templates
and ties; [`architecture/DELIVERY.md`](architecture/DELIVERY.md) for payloads, retries and leases;
[`architecture/REQUEST_FLOW.md`](architecture/REQUEST_FLOW.md) for the request path and layered
services.

## Getting Started

```yaml
services:
  envelo:
    image: ghcr.io/manmohangurram/envelo:latest
    container_name: envelo
    restart: unless-stopped
    ports:
      - "${PORT:-8080}:8080"
    environment:
      ENVELO_SECRET_KEY: ${ENVELO_SECRET_KEY:?set ENVELO_SECRET_KEY in .env — openssl rand -base64 32}
      TZ: ${TZ:-Asia/Kolkata}
    volumes:
      - ${DATA_DIR:-./data}:/data
```

```bash
cp .env.example .env      # then put an `openssl rand -base64 32` in ENVELO_SECRET_KEY
docker compose up -d
open http://localhost:8080
```

First run: create the operator account, add a **Mailbox**, add a **Notifier**, then create a
**Parser** from the Parsers page: conditions, fields, then teach a template from a stored email.
The image is built for `linux/arm64` and is published only from a `v*` tag.

Running from source:

```bash
cp .env.example .env      # fill ENVELO_SECRET_KEY; the Go process reads the environment, not .env
set -a && . ./.env && set +a
cd frontend && npm ci && npm run build && cd ..
go run ./cmd/envelo       # API + UI on :8080
```

The database is created on first boot at `data/envelo.db`; the schema is applied from the embedded
migration.

### Frontend development

```bash
cd frontend && npm run dev    # Vite on :5173, calls the API on :8080 over CORS
```

## Sign in

The first time you open the app it asks you to create the single operator account — username and a
password of at least twelve characters. Every launch after that asks you to sign in.

Sessions are server-side rows behind the `envelo_session` cookie (`HttpOnly`, `SameSite=Lax`,
`Secure` when served over HTTPS or behind a proxy sending `X-Forwarded-Proto: https`) with a
seven-day sliding expiry. Signing out deletes the session; changing the password revokes the other
sessions; failed logins are rate-limited without revealing whether the username exists.

There is one account and no password reset flow. A forgotten password is recovered by deleting the
`users` row with the database stopped (documented, not built into the UI).

## Configuration

All boot settings come from the environment and are read once. Settings shown in the UI are stored
rows; only retention is editable there.

| Variable                | Default                      | Meaning                                                         |
| ----------------------- | ---------------------------- | --------------------------------------------------------------- |
| `ENVELO_SECRET_KEY`     | —                            | **required**; 32+ chars encrypting mailbox passwords and tokens |
| `ENVELO_ADDR`           | `:8080`                      | listen address; the image sets `0.0.0.0:8080`                   |
| `ENVELO_DATA_DIR`       | `data`                       | where the SQLite database lives; the image sets `/data`         |
| `ENVELO_SQLITE_PATH`    | `$ENVELO_DATA_DIR/envelo.db` | the SQLite file                                                 |
| `ENVELO_STATIC_DIR`     | `frontend/dist`              | built SPA directory                                             |
| `ENVELO_ALLOW_ORIGIN`   | `http://localhost:5173`      | origin allowed by CORS during Vite development                  |
| `ENVELO_RETENTION_DAYS` | `30`                         | default retention (1–3650 days); editable in Settings           |
| `ENVELO_LOG_LEVEL`      | `info`                       | `debug` / `info` / `warn` / `error`                             |
| `ENVELO_LOG_FORMAT`     | `text`                       | `text` / `json`                                                 |

Logs carry one `request` line per API call with an `X-Request-Id` echoed to the client; services log
the ids they act on. `ENVELO_SECRET_KEY` is mandatory at boot: a missing or short key is a startup
error, never a silent plaintext fallback. Rotating it makes existing stored mailbox passwords and
notifier tokens unreadable until they are re-entered.

## Development

```bash
go mod tidy                          # must leave go.mod/go.sum unchanged
gofmt -l cmd internal migrate.go    # must print nothing
go vet ./...
go build ./...
go test ./...                        # no network: .eml fixtures and httptest servers only
govulncheck ./...
cd frontend && npm ci && npm run format:check && npm test && npm run build
```

The UI is not embedded in the Go binary; build `frontend/dist` and reload. The API and UI are served
by one process on `:8080`. Further reading:

- [`AGENTS.md`](AGENTS.md) — commands, gates and workflow rules
- [`architecture/LAYERING.md`](architecture/LAYERING.md) — packages and what may import what
- [`docs/specs/parser-pipeline/`](docs/specs/parser-pipeline/) — parser, extraction and delivery spec
- [`docs/specs/cursor-pagination/`](docs/specs/cursor-pagination/) — cursor pagination contract
- [`docs/specs/parser-backfill/`](docs/specs/parser-backfill/) — backfill and teach-time filtering
- [`docs/standards/`](docs/standards/) — Go and frontend standards

## Releases

Releasing is a tag push:

```bash
git tag v0.1.0
git push origin v0.1.0
```

The `v*` tag runs `.github/workflows/docker-publish.yml`, which builds the arm64 image natively,
stamps the tag into the binary and pushes `ghcr.io/manmohangurram/envelo:v0.1.0` plus `:latest`.
`prune-packages.yml` keeps the newest five release images. `ci.yml` runs the gates on a pull request
when it is marked ready for review (`ready_for_review`) or dispatched by hand; `warm-cache.yml` seeds
the main-scoped Go and npm caches on each push to `main` so the next PR run starts warm. Release
notes live in [`CHANGELOG.md`](CHANGELOG.md).

## Support

- Bug reports and feature requests: [GitHub Issues](https://github.com/manmohangurram/envelo/issues)
- Before asking: [`architecture/`](architecture/) and [`docs/specs/`](docs/specs/) cover the pipeline,
  extraction rules, delivery retries and pagination contracts.

## Security

Single-operator authentication protects the app: first-run setup, argon2id password hashing,
server-side sessions and rate-limited login. Mailbox passwords and notifier tokens are encrypted at
rest (`enc:v1:`) with a key derived from `ENVELO_SECRET_KEY`, which guards a copied database — not a
compromised host. Secrets arrive from the environment; `.env` is gitignored and `.env.example` is the
template.

Everything extracted from a message is untrusted input: mail is converted to text, never rendered as
HTML, never executed, and never echoed into logs. IMAP access is read-only by design.

## Limitations worth knowing

- **IMAP only, read-only.** Envelo never sends, moves, flags or deletes mail. Conditions are on the
  envelope only; `body` is not a condition field because bodies are not stored or fetched for
  filtering.
- **Bodies are fetched live.** Opening a message, previewing or evaluating needs the mailbox to be
  reachable; a body from an older `UIDVALIDITY` epoch is refused because its UID points elsewhere.
- **Templates are anchor sequences, not a scripting language.** Wording changes can make a template
  fail with a named anchor instead of guessing; teaching another template is the repair path.
- **One process, one SQLite file.** No clustering, no read replicas, no multi-user management. That is
  the point.
- **Container image is `linux/arm64` only.** Built natively on an arm64 runner; build from source for
  another architecture.
- **Retention is bounded by default.** Envelopes and matches older than the configured retention are
  swept daily; bodies are never stored at all.

## Licence

Apache 2.0 — see [LICENSE](LICENSE).
