# Changelog

All notable changes to Envelo are recorded here. Releases are GitHub tags (`vX.Y.Z`); the tag is
stamped into the binary and the container image.

## [0.1.0] - 2026-12-28

First release. Envelo watches IMAP mailboxes read-only, matches user-written rules on the envelope,
extracts a structured JSON document from the message body, and delivers it to ntfy or a webhook.

### Highlights

- **Mailboxes over IMAP (read-only)** — multiple accounts and folders, per-folder `UIDVALIDITY` + `UID`
  cursors, configurable poll interval, encrypted credentials at rest and a live connection test that
  lists readable folders.
- **Parsers** — conditions on `from` / `to` / `cc` / `subject` (`ALL` or `ANY`; equals, contains,
  starts with, ends with, regex), typed fields (`string`, `date`), one notifier and an editable JSON
  payload template per parser.
- **Teach by example** — templates are recorded by highlighting values in a stored email; `Preview`
  runs the real extraction engine over the open message and shows the document and every failure.
- **Extraction engine** — normalized body text, ordered anchor/slot segments, newest-first template
  evaluation, tie recording, per-template diagnostics on `FAILED_EXTRACTION`.
- **Backfill and repair** — saving a parser or template re-evaluates stored envelopes in its
  mailboxes; teaching a repairing template updates a failed match in place without touching delivery
  state.
- **Delivery** — ntfy or webhook, rendered payloads with placeholder injection, three attempts with
  1m → 5m backoff, `FAILED_DELIVERY` with manual retry; every match ends delivered or failed with a
  reason.
- **Web UI** — Vue 3, Tailwind CSS v4 and daisyUI v5: Dashboard, Mail, Mailboxes, Notifiers, parser
  wizard/editor, Matches and match detail, Settings, light/dark themes and a mobile navigation drawer.
- **Cursor pagination** — Mail, Matches and Parsers pages use keyset cursors with opaque
  `nextCursor` / `prevCursor` tokens; offset remains supported for older callers.
- **Single-operator auth** — first-run setup, argon2id password hashing, server-side sessions,
  login rate limiting, change password and session revocation.
- **Operations** — pure-Go SQLite (WAL) with an embedded baseline migration, retention sweep,
  structured request logs with `X-Request-Id`, `/api/health` with the stamped version, and a Docker
  image that serves the API and built SPA from one container.

### Fixes and polish

- Parser saves and template edits now backfill messages that arrived before the parser existed, so
  matches appear without waiting for new mail.
- The Teach message picker only offers stored mail in the parser's mailboxes that passes its
  conditions (`GET /api/messages?parser=<id>`).
- Successful matches always return `tiedWith` / `diagnostics` as arrays instead of `null`.
- Removing the initial mount race eliminated duplicate API and live IMAP body requests on page load.
- Form controls expose generated `id` and `name` attributes; stale connection and send-test results
  clear when a mailbox or notifier is saved.

### Container image

- Published to GHCR on a `v*` tag: `ghcr.io/manmohangurram/envelo:v0.1.0` and `:latest`.
- `linux/arm64` only, built natively on an arm64 runner; the git tag is stamped into the binary.

### Notes and limits

- Envelo reads mail only: it never sends, moves, flags or deletes messages in a mailbox.
- Envelopes are stored; bodies are fetched live by UID, used, and discarded.
- Single operator account, no multi-user management.
- Default retention is 30 days for stored envelopes and matches, configurable in Settings.
- The container image is arm64 only; build from source for another architecture.

### Getting started

```sh
cp .env.example .env            # set ENVELO_SECRET_KEY (32+ random bytes)
go run ./cmd/envelo             # API + UI on :8080
```

```sh
docker run -d --name envelo -p 8080:8080 \
  -e ENVELO_SECRET_KEY="$(openssl rand -base64 32)" \
  -v envelo-data:/data \
  ghcr.io/manmohangurram/envelo:v0.1.0
```

The UI is served from `frontend/dist` (built with `cd frontend && npm ci && npm run build`).
