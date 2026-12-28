# Envelo

Watches mailboxes over IMAP, matches user-written rules on `from` / `to` / `cc` / `subject`, extracts a
structured JSON document from the body, and delivers it to ntfy or a webhook.

Envelo reads mail. It never sends, moves, flags or deletes anything in the mailbox.

```
IMAP ──► envelopes (headers only) ──► conditions ──► body, live ──► templates ──► document ──► ntfy / webhook
```

## Run it

```sh
cp .env.example .env          # set ENVELO_SECRET_KEY (32+ random bytes)
go run ./cmd/envelo           # API + UI on :8080
```

The database is created on first boot at `data/envelo.db` and the schema is applied from the embedded
migration. The first visit asks for the single operator account; there is no user management beyond it.

The UI is not built into the binary: build it, then reload.

```sh
cd frontend && npm install && npm run build
```

The version shown in the UI footer, `/api/health` and the logs is the git tag the binary was built
from, stamped with `-ldflags "-X github.com/mohan9182/envelo/internal/version.Version=vX.Y.Z"`. A
plain `go build` / `go run` reports `dev`.

## Docker

```sh
docker build -t envelo .
docker run -d --name envelo -p 8080:8080 \
  -e ENVELO_SECRET_KEY="$(openssl rand -base64 32)" \
  -v envelo-data:/data \
  envelo
```

The image is arm64 only (built natively on an arm64 runner), serves the API and the built SPA from
one container on `:8080`, and keeps the database in `/data`.

### Frontend development

```sh
cd frontend && npm run dev    # Vite on :5173, calls the API on :8080 over CORS
```

## Configuration

All settings come from the environment and are read once at boot.

| Variable            | Default         | Meaning                                                      |
| ------------------- | --------------- | ------------------------------------------------------------ |
| `ENVELO_SECRET_KEY` | —               | **required**; encrypts mailbox passwords and notifier tokens |
| `ENVELO_ADDR`       | `:8080`         | listen address                                               |
| `ENVELO_DATA_DIR`   | `data`          | where `envelo.db` lives                                      |
| `ENVELO_STATIC_DIR` | `frontend/dist` | built SPA                                                    |
| `ENVELO_LOG_LEVEL`  | `info`          | `debug` / `info` / `warn` / `error`                          |
| `ENVELO_LOG_FORMAT` | `text`          | `text` / `json`                                              |

Behind a TLS proxy the session cookie is still marked `Secure`: the app trusts
`X-Forwarded-Proto`.

## The model

- **Mailbox** — an IMAP account whose folders are polled on an interval. Passwords are encrypted at
  rest. Each folder keeps one cursor (`UIDVALIDITY` + `UID`).
- **Parser** — `fields` (the document's keys), `conditions` (on the envelope), ordered `templates`
  (taught by selecting text in a real email), one `notifier`, and a `payload` template.
- **Match** — one parser's verdict on one message: the document, or why it did not extract. It ends
  delivered or failed with a reason.
- **Notifier** — an ntfy topic or a webhook. Tokens are encrypted and never returned.

Bodies are never stored: only headers are persisted, and a body is fetched by UID when a parser is
actually going to read it.

## Pointers

- [architecture/REQUEST_FLOW.md](architecture/REQUEST_FLOW.md) — middleware, handlers, error mapping
- [architecture/LAYERING.md](architecture/LAYERING.md) — packages and what may import what
- [architecture/RULE_ENGINE.md](architecture/RULE_ENGINE.md) — conditions, templates, coercion, ties
- [architecture/DELIVERY.md](architecture/DELIVERY.md) — payload injection, retries, leases
- [AGENTS.md](AGENTS.md) — commands, gates, and the rules a change must follow
- [docs/specs/parser-pipeline/](docs/specs/parser-pipeline/) — the spec, plan and task list

## Releases

Releasing is a tag push:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The `v*` tag runs `.github/workflows/docker-publish.yml`, which builds the arm64 image, stamps the
tag into the binary and pushes `ghcr.io/<owner>/envelo:v0.1.0` plus `:latest`. `prune-packages.yml`
keeps the newest five release images. `ci.yml` runs the gates on a pull request when it is marked
ready for review (`ready_for_review`) or dispatched by hand. Release notes live in
[CHANGELOG.md](CHANGELOG.md).

## Tests

```sh
go test ./...        # no network: .eml fixtures and httptest servers only
cd frontend && npm test
```

## Gates

```sh
go mod tidy                          # must leave go.mod/go.sum unchanged
gofmt -l cmd internal migrate.go    # must print nothing
go vet ./... && go build ./... && go test ./... && govulncheck ./...
cd frontend && npm run format:check && npm run build && npm test
```
