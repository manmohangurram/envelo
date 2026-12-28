# Plan — Envelo V1

- **Behaviour:** [docs/specs/parser-pipeline/SPEC.md](../specs/parser-pipeline/SPEC.md) (approved)
- **Screens:** [docs/design/UX_SPEC.md](../design/UX_SPEC.md) (binding) · [UI_OPTIONS.md](../design/UI_OPTIONS.md) (summary)
- **Visual system:** [frontend/UI_STANDARDS.md](../../frontend/UI_STANDARDS.md) (Nocturne)
- **Tasks:** [todo.md](todo.md)

## Shape of the work

Bottom-up, because every layer is provable without the one above it: schema and plumbing → extraction
engine (pure, no IO) → IMAP adapter behind an interface → poller → parsers → evaluation → delivery →
settings. The frontend starts after evaluation, when the API shape has stopped moving, so no screen is
built twice.

Each phase ends with the same gates and its own checkpoint. A phase is done when the checkpoint passes,
not when the code exists.

```
0 skeleton ─ 1 auth ─ 2 extract ─ 3 mailboxes ─ 4 poller ─ 5 parsers
                                                            │
                                         6 evaluation ──────┘
                                               │
                                         7 delivery ─ 8 settings
                                               │
                       9 frontend foundation ─ 10 screens ─ 11 hardening
```

## Phases

### 0 — Skeleton and schema

`go.mod`, `cmd/envelo`, `internal/config` (`ENVELO_*`), `internal/db` (writer + reader pools, embedded
migration), one baseline schema with every table from the spec, `internal/errors`, `/api/health`.

**Checkpoint:** boots on a fresh dir, creates the SQLite file, serves `200` on health, and exits
non-zero with a readable message when `ENVELO_SECRET_KEY` is missing.

### 1 — Auth and first run

`users`/`sessions`, argon2id, `/api/setup` (409 after the first), login, logout, me, password change,
cookie middleware, per username+IP rate limit.

**Checkpoint:** fresh DB shows setup; the second setup is refused; every `/api` route except setup and
health is 401 without a session; logout revokes the row.

### 2 — Extraction engine

`internal/extract` only. Normalization (HTML→text, CRLF, trailing whitespace, blank runs), segment model,
ordered capture, template-set evaluation returning the winner + document or per-template diagnostics,
tie collection.

**Checkpoint:** `go test ./internal/extract` proves the IDFC sample, the repeated ` at ` anchor, a
reworded message failing with the anchor named, an empty capture rejected, and the normalization cases.

### 3 — Mailboxes and the IMAP adapter

Mailbox repo + CRUD, `internal/secrets` (`enc:v1:`), an `imap.Client` interface declared by its
consumer, the `go-imap/v2` implementation behind it, `POST /api/mailboxes/{id}/test`.

**Checkpoint:** all service tests use a fake client; a real auth failure surfaces as
`{"code":"imap_auth"}` (400), not a 500.

### 4 — Poller

Envelope repo with dedupe on `(mailbox, uidvalidity, uid)`, per-mailbox schedule, cursor advance, first
poll stores 20, UIDVALIDITY reset, `last_error`, `Poll now`, plus the messages API (list + live body).

**Checkpoint:** tests cover cursor advance, duplicate UIDs, UIDVALIDITY reset, first-poll 20, and one
failing mailbox not stopping the others.

### 5 — Parsers

Parser repo and service: fields, conditions, mailbox links, templates, notifier, payload default by
kind; validation (key shape, duplicate keys, empty conditions, one notifier); `state` transitions
`OK` / `INCOMPLETE` / `NO_TEMPLATES`.

**Checkpoint:** a parser cannot be saved without name, mailbox and condition; adding a field after
templates flips the state to `INCOMPLETE`; templates with an unmapped field are refused.

### 6 — Evaluation and matches

Condition evaluation, message evaluation (fetch body → template set → document → match), diagnostics,
tie recording, `POST /api/parsers/{id}/preview`, matches list/detail API.

**Checkpoint:** with a fake IMAP client and a tempfile DB, one fixture message produces one match, the
expected document, and the recorded winning template; a reworded fixture produces `FAILED_EXTRACTION`
with the failing anchor.

### 7 — Delivery and payload

Payload rendering (placeholders, typed whole-literal, escaping), validation at save, ntfy and webhook
senders, retry with 1m/5m/15m, delivery states, `Retry`, `POST /api/notifiers/{id}/test`.

**Checkpoint:** `httptest` proves 2xx/4xx/5xx handling, three attempts with a fake clock, no payload sent
when rendering fails, and the same `message.id` across retries.

### 8 — Settings and retention

Settings key/value API, retention sweep (daily), about payload.

**Checkpoint:** retention 1 day deletes yesterday's messages and matches and leaves today's.

### 9 — Frontend foundation

Vite + TS + Tailwind v4 + daisyUI v5 with the Nocturne theme in `main.css`, self-hosted fonts, router
with setup/login guards, `AppShell`, the kit primitives, overlays, toaster.

**Checkpoint:** `npm run build` and `npm test` pass; setup → login → empty Overview works in a browser;
`getComputedStyle` shows the tokens applied and no raw hex outside `main.css`.

### 10 — Screens

In this order, each slice finished (states, keyboard, 1440/390) before the next: Overview → Parsers list
→ Parser editor (Details/Conditions/Fields) → Templates + teach → Matches + detail → Mail + message →
Mailboxes + Notifiers → Settings.

**Checkpoint per slice:** the four states exist, console clean, screenshots at 1440 and 390.

### 11 — Hardening

Full gate run, browser pass over every flow in `UX_SPEC.md` §7, `architecture/` notes, `README.md`,
`.env.example`, review skills (`ponytail-review`, `code-simplification`, `code-review-and-quality`).

**Checkpoint:** all gates green, every flow walked, no P1 left in the review notes.

## Risks

| Risk | Impact | Mitigation |
| --- | --- | --- |
| `go-imap/v2` API churn | adapter rewrites | a thin `imap.Client` interface owned by the consumer; the adapter has no logic beyond fetch/parse |
| Anchor drift when a bank rewords | silent extraction failure | ordered capture, failing anchor named in diagnostics, teach-again flow, ties recorded |
| Body normalization edge cases (quoted replies, HTML tables) | wrong captures | fixture tests per shape; HTML never rendered; document the limits in `architecture/` |
| Payload injection producing invalid JSON | bad webhook calls | typed whole-literal rules, escaping, parse-before-send, save-time placeholder validation |
| UIDVALIDITY changes | wrong body fetched | UID stored with its epoch, reset on change, test |
| SQLite writer contention while polling | slow polls | one writer connection, short transactions, no long-lived rows |
| daisyUI v5 theming without a config file | visual drift | tokens only in `main.css`, verified in Phase 9 before screens |
| No browser automation in this environment | unverified screens | screenshots are a manual step in the Phase 10 checkpoint; a screen is not called done without them |

## Sequencing rules

- Backend before frontend for a slice; a screen is built against a working endpoint.
- One phase per branch off `main`; Conventional Commits; no force-push.
- The spec is updated before the code when a decision changes; `todo.md` checkboxes track progress.
- Nothing in Phase 0–8 needs the frontend, and nothing in Phase 10 changes the schema.
