# Tasks — Envelo V1

Ordered by dependency. One task ≈ one focused session, ≤5 files. A task is done when its acceptance
holds and its verify command passes.

## Phase 0 — Skeleton and schema

- [x] **0.1 Module, config and entry point**
  - Acceptance: `ENVELO_*` config loads with defaults, `ENVELO_SECRET_KEY` is required, `main` builds the
    router and listens.
  - Verify: `go build ./... && go run ./cmd/envelo` (exits non-zero without the key, prints the reason).
  - Files: `go.mod`, `cmd/envelo/main.go`, `internal/config/config.go`.

- [x] **0.2 Database open, pools and embedded migrations**
  - Acceptance: WAL enabled, one writer + N readers, `t.TempDir()` works, migrations apply at boot.
  - Verify: `go test ./internal/db/...`.
  - Files: `internal/db/sqlite.go`, `internal/db/migrate.go`, `migrate.go`.

- [x] **0.3 Baseline schema**
  - Acceptance: every table in the spec exists with its constraints (`UNIQUE (mailbox_id, uidvalidity,
uid)`, `UNIQUE (parser_id, message_id)`), plus indexes for list queries.
  - Verify: fresh boot creates the file; `go test ./internal/repo/sqlite/...` opens it.
  - Files: `internal/db/migrations/000001_initial_schema.up.sql`.

- [x] **0.4 Errors, router and health**
  - Acceptance: `*errors.Error` maps to status codes; `/api/health` returns `{status, version}`.
  - Verify: `curl localhost:8080/api/health`.
  - Files: `internal/errors/errors.go`, `internal/server/router.go`, `internal/server/health.go`.

## Phase 1 — Auth and first run

- [x] **1.1 Secrets at rest**
  - Acceptance: `enc:v1:` round-trip with `ENVELO_SECRET_KEY`; wrong key fails loudly, never falls back.
  - Verify: `go test ./internal/secrets/...`.
  - Files: `internal/secrets/secrets.go`, `internal/secrets/secrets_test.go`.

- [x] **1.2 Users and sessions repos**
  - Acceptance: single user row; session rows with expiry; revoke by id and by user.
  - Verify: `go test ./internal/repo/sqlite/... -run Auth`.
  - Files: `internal/repo/auth.go`, `internal/repo/sqlite/auth.go`.

- [x] **1.3 Auth service**
  - Acceptance: argon2id hash/verify, setup only when no user exists, login, logout, password change
    revokes other sessions.
  - Verify: `go test ./internal/authservice/...`.
  - Files: `internal/authservice/service.go`, `internal/authservice/password.go`,
    `internal/authservice/service_test.go`.

- [x] **1.4 Auth handlers, middleware and rate limit**
  - Acceptance: `/api/setup` (409 after first), `/api/auth/{login,logout,me}`, `/api/auth/password`;
    cookie `HttpOnly`/`SameSite=Lax`/`Secure` on HTTPS; 5/min per user+IP then 429.
  - Verify: `go test ./internal/server/... -run Auth`.
  - Files: `internal/server/auth.go`, `internal/server/middleware.go`, `internal/server/auth_test.go`.

## Phase 2 — Extraction engine

- [x] **2.1 Body normalization**
  - Acceptance: HTML→text, CRLF→LF, trailing whitespace trimmed, blank runs collapsed, tabs→space; CID
    images dropped.
  - Verify: `go test ./internal/extract/ -run Normalize`.
  - Files: `internal/extract/normalize.go`, `internal/extract/normalize_test.go`.

- [x] **2.2 Template model and ordered capture**
  - Acceptance: segments from mapped ranges; capture runs to the next anchor; empty capture fails naming
    the field; repeated anchors resolve by order.
  - Verify: `go test ./internal/extract/ -run Capture`.
  - Files: `internal/extract/template.go`, `internal/extract/template_test.go`.

- [x] **2.3 Template-set evaluation**
  - Acceptance: newest-first; first template filling every field wins; all winners collected for ties;
    per-template diagnostics carry field + anchor.
  - Verify: `go test ./internal/extract/` with the IDFC fixture and a reworded fixture.
  - Files: `internal/extract/evaluate.go`, `internal/extract/evaluate_test.go`,
    `internal/extract/testdata/*.eml`.

## Phase 3 — Mailboxes and IMAP

- [x] **3.1 Mailbox repo and service**
  - Acceptance: CRUD with encrypted password; `Test` never persists a message; delete cascades.
  - Verify: `go test ./internal/repo/sqlite/... ./internal/parserservice/... -run Mailbox`.
  - Files: `internal/repo/mailbox.go`, `internal/repo/sqlite/mailbox.go`, `internal/mailboxservice/service.go`.

- [x] **3.2 IMAP client interface and fake**
  - Acceptance: `Client` exposes `Test`, `Folders`, `Headers`, `Body`; the fake drives every test without
    a socket.
  - Verify: `go test ./internal/imap/...`.
  - Files: `internal/imap/client.go`, `internal/imap/fake.go`, `internal/imap/client_test.go`.

- [x] **3.3 go-imap adapter**
  - Acceptance: connect (implicit TLS + STARTTLS), auth, folder list, envelope fetch by UID range, body
    fetch with `BODY.PEEK[]`; context timeouts.
  - Verify: `go build ./...`; no network in tests (adapter exercised only through the fake).
  - Files: `internal/imap/gimap.go`.

- [x] **3.4 Mailbox handlers**
  - Acceptance: CRUD, `test`, `poll` routes; validation errors are 400 with a code; password never
    returned.
  - Verify: `go test ./internal/server/... -run Mailbox`.
  - Files: `internal/server/mailboxes.go`, `internal/server/mailboxes_test.go`.

## Phase 4 — Poller

- [x] **4.1 Envelope repo**
  - Acceptance: insert returns existing row on duplicate UID; list with filters and paging; delete by age.
  - Verify: `go test ./internal/repo/sqlite/... -run Message`.
  - Files: `internal/repo/message.go`, `internal/repo/sqlite/message.go`.

- [x] **4.2 Poll pass**
  - Acceptance: first poll stores 20 envelopes and sets the cursor; later polls store only new UIDs;
    UIDVALIDITY change invalidates stored UIDs and resets the cursor; one mailbox failing records
    `last_error` and does not stop others.
  - Verify: `go test ./internal/pollerservice/...`.
  - Files: `internal/pollerservice/poll.go`, `internal/pollerservice/poll_test.go`.

- [x] **4.3 Scheduler loop and poll now**
  - Acceptance: per-mailbox `next_run_at`, a single goroutine per mailbox at a time, `Poll now` enqueues
    immediately, graceful shutdown.
  - Verify: `go test ./internal/pollerservice/ -run Schedule`.
  - Files: `internal/pollerservice/scheduler.go`, `internal/pollerservice/scheduler_test.go`.

- [x] **4.4 Messages API**
  - Acceptance: `GET /api/messages` filtered + paged; `GET /api/messages/{id}/body` fetches live and never
    stores; stale UID returns a typed error.
  - Verify: `go test ./internal/server/... -run Messages`.
  - Files: `internal/server/messages.go`, `internal/server/messages_test.go`.

## Phase 5 — Parsers

- [x] **5.1 Parser repo**
  - Acceptance: parser + fields + conditions + mailbox links + templates + notifier in one transaction;
    ordered reads.
  - Verify: `go test ./internal/repo/sqlite/... -run Parser`.
  - Files: `internal/repo/parser.go`, `internal/repo/sqlite/parser.go`.

- [x] **5.2 Parser service rules**
  - Acceptance: name/mailbox/condition required; key shape and uniqueness; every template maps exactly
    the declared keys; state becomes `INCOMPLETE` on field add and `NO_TEMPLATES` with no complete
    template; default payload per notifier kind.
  - Verify: `go test ./internal/parserservice/...`.
  - Files: `internal/parserservice/service.go`, `internal/parserservice/validate.go`,
    `internal/parserservice/service_test.go`.

- [x] **5.3 Parser handlers**
  - Acceptance: CRUD, template CRUD, 400s mapping to field/tab; payload validated on save including
    unknown placeholders.
  - Verify: `go test ./internal/server/... -run Parsers`.
  - Files: `internal/server/parsers.go`, `internal/server/parsers_test.go`.

## Phase 6 — Evaluation and matches

- [x] **6.1 Condition evaluation**
  - Acceptance: ALL/ANY, case-insensitive, any-recipient for to/cc, five operators, RE2 errors rejected
    at save.
  - Verify: `go test ./internal/parserservice/ -run Conditions`.
  - Files: `internal/parserservice/conditions.go`, `internal/parserservice/conditions_test.go`.

- [x] **6.2 Message evaluation**
  - Acceptance: for each enabled parser selecting the mailbox — conditions, body fetch, template set,
    document, match row; `FAILED_EXTRACTION` diagnostics; tie list; `NO_TEMPLATES` parsers skipped.
  - Verify: `go test ./internal/parserservice/ -run Evaluate` with the fake client.
  - Files: `internal/parserservice/evaluate.go`, `internal/parserservice/evaluate_test.go`.

- [x] **6.3 Preview endpoint**
  - Acceptance: `POST /api/parsers/{id}/preview` runs the same engine against a chosen message and writes
    nothing.
  - Verify: `go test ./internal/server/... -run Preview`.
  - Files: `internal/server/preview.go`, `internal/server/preview_test.go`.

- [x] **6.4 Match repo and API**
  - Acceptance: list with filters + paging, detail with document + attempts + ties, `retry` stub wired.
  - Verify: `go test ./internal/server/... -run Matches`.
  - Files: `internal/repo/match.go`, `internal/repo/sqlite/match.go`, `internal/server/matches.go`.

## Phase 7 — Delivery

- [x] **7.1 Payload rendering**
  - Acceptance: placeholder sets resolved; whole-literal vs in-string; `{{data}}` as object; unknown
    placeholder rejected at save; unparsable result never sent.
  - Verify: `go test ./internal/deliveryservice/ -run Payload`.
  - Files: `internal/deliveryservice/payload.go`, `internal/deliveryservice/payload_test.go`.

- [x] **7.2 Notifier senders**
  - Acceptance: webhook POST + bearer, ntfy POST to `{server}/{topic}`, 10s timeout, status and first 500
    bytes recorded.
  - Verify: `go test ./internal/deliveryservice/ -run Send` with `httptest`.
  - Files: `internal/deliveryservice/sender.go`, `internal/deliveryservice/sender_test.go`.

- [x] **7.3 Delivery state machine and retry worker**
  - Acceptance: `PENDING_DELIVERY → DELIVERED` or `RETRYING → FAILED_DELIVERY`; 1m/5m/15m; same
    `message.id`; manual retry allowed from `FAILED_DELIVERY`.
  - Verify: `go test ./internal/deliveryservice/ -run Retry` with a fake clock.
  - Files: `internal/deliveryservice/service.go`, `internal/deliveryservice/retry.go`,
    `internal/deliveryservice/service_test.go`.

- [x] **7.4 Notifier CRUD and test endpoint**
  - Acceptance: CRUD with encrypted token; `Send test` reports the real status inline; token never
    returned.
  - Verify: `go test ./internal/server/... -run Notifiers`.
  - Files: `internal/server/notifiers.go`, `internal/server/notifiers_test.go`.

## Phase 8 — Settings and retention

- [x] **8.1 Settings API**
  - Acceptance: GET/PUT key/value with typed validation (`retention_days` 1–3650); about payload.
  - Verify: `go test ./internal/server/... -run Settings`.
  - Files: `internal/settingsservice/service.go`, `internal/server/settings.go`.

- [x] **8.2 Retention sweep**
  - Acceptance: daily sweep deletes messages and matches older than the setting; runs once at boot.
  - Verify: `go test ./internal/settingsservice/ -run Retention`.
  - Files: `internal/settingsservice/retention.go`, `internal/settingsservice/retention_test.go`.

## Phase 9 — Frontend foundation

- [x] **9. Scaffold, tokens and router**
  - Acceptance: Vite + TS builds; `main.css` carries the Nocturne theme and `@theme` mapping; fonts
    self-hosted; router with setup/login guards.
  - Verify: `npm run build`; `getComputedStyle(document.documentElement).getPropertyValue('--accent')`.
  - Files: `frontend/package.json`, `frontend/vite.config.ts`, `frontend/src/assets/main.css`,
    `frontend/src/main.ts`, `frontend/src/router/index.ts`.

- [x] **9. Kit part 1 — controls**
  - Acceptance: `AppButton`, `AppField`, `AppInput`, `AppSelect`, `AppSwitch`, `AppCheckbox`, `AppStamp`,
    `AppChip` with every state and keyboard support.
  - Verify: `npm run build`; vitest for the pure helpers they use.
  - Files: `frontend/src/components/ui/*.vue` (first batch).

- [x] **9. Kit part 2 — surfaces**
  - Acceptance: `AppFolio`, `AppTable`, `AppTabs`, `AppSegmented`, `AppEmpty`, `AppErrorBand`,
    `AppSkeleton`, `AppPager`, `AppJson`, `AppCodeEditor`.
  - Verify: `npm run build`.
  - Files: `frontend/src/components/ui/*.vue` (second batch).

- [x] **9. Overlay primitives**
  - Acceptance: `AppModal` (focus trap, Esc, restore), `AppPopover`, `AppMenu`, `AppConfirm`,
    `AppToaster`; cancel focused by default in confirms.
  - Verify: keyboard walk in the browser.
  - Files: `frontend/src/components/ui/*.vue` (third batch).

- [x] **9. Shell, guards, setup and login**
  - Acceptance: rail + mobile bar; `/setup` and `/login` against the real API; 401 redirects with `next`.
  - Verify: browser: fresh DB → setup → login → Overview empty state.
  - Files: `frontend/src/components/AppShell.vue`, `frontend/src/views/SetupView.vue`,
    `frontend/src/views/LoginView.vue`, `frontend/src/lib/api.ts`.

## Phase 10 — Screens

- [x] **10. Overview**
  - Acceptance: hero figure, three facts, needs-attention list, recent matches, not-configured state.
  - Verify: browser at 1440/390; console clean.
  - Files: `frontend/src/views/OverviewView.vue`, `frontend/src/components/NeedsAttentionList.vue`.

- [x] **10. Parsers list and editor shell**
  - Acceptance: list rows with stamps and menu; editor header, dirty bar, tab dots; Details and
    Conditions tabs save through the API.
  - Verify: create a parser end to end in the browser.
  - Files: `frontend/src/views/ParsersView.vue`, `frontend/src/views/ParserEditView.vue`,
    `frontend/src/components/ParserRow.vue`, `frontend/src/components/ConditionRow.vue`.

- [x] **10. Fields, templates and teach**
  - Acceptance: field rows with confirms; template cards; email picker; teach screen with selection →
    mapping, preview, save gated on completeness.
  - Verify: teach a template from a fixture message in the browser.
  - Files: `frontend/src/views/TeachTemplateView.vue`, `frontend/src/components/FieldChecklist.vue`,
    `frontend/src/components/BodyViewer.vue`, `frontend/src/components/EmailPickerModal.vue`.

- [x] **10. Matches list and detail**
  - Acceptance: filters in the URL, table, pager, detail with document, ties, attempts, retry, failed
    extraction diagnostics.
  - Verify: browser: filtered views, one failed match repaired.
  - Files: `frontend/src/views/MatchesView.vue`, `frontend/src/views/MatchDetailView.vue`,
    `frontend/src/components/MatchRow.vue`, `frontend/src/components/MatchDocument.vue`.

- [x] **10. Mail and message view**
  - Acceptance: envelope list with filters; message view with live body, error on stale UID, teach
    action.
  - Verify: browser at 1440/390.
  - Files: `frontend/src/views/MailView.vue`, `frontend/src/views/MessageView.vue`.

- [x] **10. Mailboxes and notifiers**
  - Acceptance: cards with inline poll/test results; CRUD modals with the three tabs; delete confirms
    with counts.
  - Verify: add a mailbox, test it, poll it, send a notifier test — in the browser.
  - Files: `frontend/src/views/MailboxesView.vue`, `frontend/src/views/NotifiersView.vue`,
    `frontend/src/components/MailboxFormModal.vue`, `frontend/src/components/NotifierFormModal.vue`.

- [x] **10. Settings and password**
  - Acceptance: retention with dirty save; change-password modal; about; sign out in the More sheet.
  - Verify: browser walk of all three folios.
  - Files: `frontend/src/views/SettingsView.vue`, `frontend/src/components/ChangePasswordModal.vue`.

## Phase 11 — Hardening

- [x] **11.1 Full gate run**
  - Acceptance: `gofmt -l` empty, vet/build/test/govulncheck green, `format:check`/`build`/`test` green.
  - Verify: the six commands, pasted output in the PR.

- [x] **11.2 Browser pass on every flow**
  - Acceptance: the four flows in `UX_SPEC.md` §7 walked at 1440 and 390, light and dark, console clean,
    screenshots attached.
  - Verify: screenshots in the PR. (`39` shots in the run log: 0 console, 0 network, 0 layout. Fixed
    on the way: the condition row at 390, table columns at 390, the step header type, mobile theme and
    sign-out, a persisted theme choice.)

- [x] **11.3 Docs**
  - Acceptance: `architecture/{REQUEST_FLOW,LAYERING,RULE_ENGINE,DELIVERY}.md`, `README.md`,
    `.env.example` (no secrets), `docs/specs/parser-pipeline/` all current.
  - Verify: a reader can run the app from `README.md` alone.

- [x] **11.4 Review pass**
  - Acceptance: `ponytail-review`, `code-simplification`, `code-review-and-quality` findings fixed or
    recorded.
  - Verify: review notes in the PR. (Noise-comment sweep over every `.go` file against the AGENTS.md
    rule; dead CSS removed; primitives rebuilt on daisyUI so no class shadows its names.)

- [x] **11.5 Component layer on daisyUI**
  - Acceptance: no hand-rolled rule for a daisyUI class name; every primitive starts from `btn`,
    `input`, `select`, `textarea`, `card`, `modal`, `badge`, `skeleton`, `alert`, `join`; bespoke
    containers carry their own names (`panel`, `table`, `figure`); icons come from `@lucide/vue`.
  - Verify: `grep -E '^\\.(btn|input|select|card|modal|toast|badge|skeleton)' main.css` prints nothing.
