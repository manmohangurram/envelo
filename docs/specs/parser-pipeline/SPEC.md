# Spec: Envelo Parser Pipeline — V1

Status: approved — 2026-11-29. UI direction: **A, Nocturne** (`docs/design/UI_OPTIONS.md`).

## Objective

Envelo watches mailboxes over IMAP, matches each new message against user-written **parsers**, turns a
match into a JSON document using a **template** the user teaches by selecting text from a real email,
and delivers that document to a **notifier** (ntfy or webhook) using a **payload the user composes**.

The user is one person running envelo for themselves; first start asks for a username and password,
and every screen after that is behind it.

Success is: a bank's transaction email arrives, and within one poll interval a JSON document with every
declared field filled has reached the user's ntfy topic or webhook — with no code, no regex written by
hand, and no LLM in the loop.

V1 is a **template extractor**, not an AI extractor. Every value comes from text the user pointed at,
for fields the user declared, in a document whose shape the user chose.

## Product model

| Concept      | Owner                         | Contents                                                                                                                          |
| ------------ | ----------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| **Mailbox**  | global CRUD                   | label, host, port, TLS mode, username, encrypted password, folder list, poll interval, enabled, poll cursor                       |
| **Notifier** | global CRUD                   | name, kind (`ntfy` \| `webhook`), endpoint (server + topic, or URL), encrypted token, enabled                                     |
| **Parser**   | the unit you build            | name, enabled, selected mailboxes, **required fields**, condition set, ordered template list, selected notifier, payload template |
| **Message**  | stored once per mailbox+UID   | envelope only: from, to, cc, subject, received at, UID; **no body, no attachments**                                               |
| **Match**    | one row per (parser, message) | winning template, extracted document, delivery attempts, status                                                                   |

A parser has **no schedule of its own**. Scheduling is per mailbox: one poller per mailbox, on that
mailbox's interval, one cursor, one IMAP connection at a time. Every enabled parser that selects the
mailbox is offered each newly stored message once.

## Flow

```
scheduler (per mailbox)
  └─ IMAP FETCH headers for UIDs > cursor      → store envelope rows, advance cursor
       └─ for each enabled parser selecting this mailbox:
            ├─ conditions on from/to/cc/subject → fail: stop, message is not this parser's
            ├─ IMAP FETCH body (BODY.PEEK[]) by UID → text-normalize → discard after extraction
            ├─ templates, newest first → first template that fills every required field wins
            ├─ build document → store on the match
            └─ render payload template → POST to notifier → 2xx = DELIVERED
```

Bodies are never persisted. Opening a match or teaching a template re-fetches the body by UID.

## Fields

Fields are declared on the parser **before** any template exists. They are the contract: every
document the parser ever produces has exactly these keys, and every template exists to fill them.

A field has a **type**:

| Type               | What the value is                                                                                                              | Stored in the document as                     |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------- |
| `string` (default) | the captured text, verbatim — separators, decimals and all, so `1,88,658.88` arrives as `"1,88,658.88"` and `2483` as `"2483"` | the same string                               |
| `date`             | the captured text, whatever format the bank printed                                                                            | RFC 3339 **UTC**, e.g. `2026-11-29T00:00:00Z` |

A `date` capture is parsed against a fixed list of layouts — date alone (`02 Jan 2006`, `2026-11-29`,
`29/11/2026`) and date with time (`2026-11-29T10:30:00Z`, `02 Jan 2006 15:04:05`, RFC 1123/822) — and
converted to UTC. A value with a zone keeps its instant; a value **without** a zone is treated as
already UTC; a date-only value becomes midnight UTC. A capture that matches no layout **fails the
template**, exactly like an empty capture, naming the field and the value so the operator can see what
the bank printed.

`MM/DD/YYYY` and `DD/MM/YYYY` are ambiguous; `DD/MM/YYYY` is tried first because the mail this product
reads is mostly Indian. The preview screen is the safety net: it renders the same normalisation before
a single message is stored.

A capture must be non-empty after trimming. Anything else invalidates the template rather than storing
a guess.

### Field edits after templates exist

- **Adding** a field marks every existing template **incomplete** (`parser_state = INCOMPLETE`). An
  incomplete template does not run, so a message that passes conditions is recorded as
  `FAILED_EXTRACTION` with the reason `field "x" not mapped` until the templates are updated. The UI
  shows the parser as needing attention; nothing is delivered half-shaped.
- **Removing** a field is confirmed in the UI and removes that slot from every template, since a slot
  for a key that no longer exists would violate the contract.
- **Renaming** is remove + add; no silent migration.
- Keys are `[a-z][a-z0-9_]*`, unique per parser, flat (nested output is deferred).

## Extraction

### Template model

A template is an ordered list of segments, produced by selecting text in a real email. The text around
each selection becomes an anchor, and the selection is assigned to one of the parser's declared fields.

```go
type Segment struct {
	Kind  string `json:"kind"`            // "text" | "slot"
	Value string `json:"value,omitempty"` // anchor text, for kind=text
	Field string `json:"field,omitempty"` // declared field key, for kind=slot
}
```

For the sample below, the stored template is:

```
text "INR " · slot amount · text " was spent using your IDFC FIRST Bank Credit Card ending XX"
· slot card_last4 · text " at " · slot merchant · text " on "
· slot posted_on · text " at " · slot posted_at
```

```
Your transaction was successful!

INR 569.00 was spent using your IDFC FIRST Bank Credit Card ending XX2483 at FRESHTOHOME FOODS PRIV on 29 NOV 2026 at 11:14 AM.

Available Limit: INR 188658.88
```

### Creation and teaching are dialogs

Both multi-step flows are dialogs with a fixed box, so the step you are on never moves the controls
under the cursor:

- **New parser** — Match → Extract → Deliver → create, opened from the Parsers page. The step bodies
  are the same component the editor renders, so the dialog and the editor cannot drift apart.
- **Teach a template** — Pick an email → Map the values, opened from step 3 of the editor. Teaching
  never navigates away from the parser it belongs to.

### Teaching flow (what the editor enforces)

1. The parser's fields are shown as chips; unmapped fields are visibly pending.
2. The user opens a stored message, reads its normalized body, and selects a value; the selection is
   assigned to a chip.
3. A field may be mapped **once** per template. A second mapping of the same field is a validation
   error, not an overwrite.
4. The template ends with an anchor (or the end of the selected line). A trailing slot with no closing
   anchor cannot be saved.
5. **Save is blocked until every declared field is mapped.** A template is complete by construction, so
   `FAILED_EXTRACTION` at runtime always means _the message changed_, never _the template was saved
   half-finished_.
6. `Preview` runs the draft template against the open message and shows every field's captured value,
   and whether any capture came back empty, before saving.

### Matching

1. **Normalize the body** before matching: HTML mail is converted to text (HTML is never rendered),
   CRLF → LF, trailing whitespace per line removed, runs of blank lines collapsed to one, tabs → single
   space. Selections are recorded against the normalized text, so a template always applies to the form
   it was taught on.
2. The first text segment locates the start (`strings.Index` from position 0).
3. Each slot captures from the current position up to the **next text segment**, searched forward from
   that position. Matching is strictly left-to-right: a repeated anchor such as `at` in the sample is
   unambiguous only because the sequence fixes its turn. This is why a template is a sequence, not a bag
   of regexes.
4. Each capture is trimmed; an empty capture invalidates the whole template.
5. **The winning template is whichever one fills every required field.** Templates are tried
   newest-first, because a template added to repair a bank's changed wording should beat the older one
   that still happens to match. The winner's `id`, `last_matched_at` and `match_count` are recorded on
   the match and the template.
6. No template completes → `FAILED_EXTRACTION` with per-template diagnostics (failing field, failing
   anchor). The envelope stays, the body does not, and the user can teach another template from that
   same message.
7. **A parser only runs when it has at least one complete template.** `NO_TEMPLATES` means it has
   none; `INCOMPLETE` means templates exist but at least one no longer maps every field (usually after
   a field was added). Incomplete templates are skipped, so a half-built parser cannot fill the match
   list with failures; the parser list shows it as needing attention instead. Teaching a template
   through the teach flow requires it to be complete, and the refusal names the missing fields.

### Ties

Two templates can both fill every field of the same message — usually because the user added a
replacement without deleting the one it replaced. Delivery must not stall waiting for a decision, so
envelo sends with the **newest complete** template and records the tie:

- the match stores every template that also completed and is flagged `tied`;
- the match row and the parser row say so in words (`3 templates matched this message`), with a warning
  stamp when a parser's recent matches are tied often;
- **the resolution is the user's**: they open the match, compare the documents, and delete the template
  they no longer want. Deleting a template is the consent action — envelo never asks mid-poll and never
  discards a template on its own.

A tie is not an error. It is a prompt the user may act on.

### Output contract

The document contains exactly the parser's declared keys, in declaration order, each a string. It is
stored on the match exactly as delivered, so "what the webhook got" is inspectable afterwards.

## Payload

The payload is **per parser**, not per notifier: it names `data.*` keys that belong to that parser's
output, so it cannot live on a shared notifier.

The payload is authored text with `{{placeholder}}` support, validated at save time and injected at
send time.

### Placeholders

| Placeholder                                              | Value                                                      |
| -------------------------------------------------------- | ---------------------------------------------------------- |
| `{{parser.id}}` · `{{parser.name}}`                      | the parser that fired                                      |
| `{{message.id}}`                                         | the match's stable id — the idempotency key for a consumer |
| `{{message.messageId}}`                                  | the RFC 5322 `Message-ID` header                           |
| `{{message.from}}` · `{{message.to}}` · `{{message.cc}}` | header values                                              |
| `{{message.subject}}`                                    | subject                                                    |
| `{{message.sentAt}}`                                     | the message's own `Date:` header, RFC 3339 **UTC**         |
| `{{message.receivedAt}}`                                 | when the server took delivery, RFC 3339 **UTC**            |
| `{{message.mailbox}}`                                    | the mailbox label                                          |
| `{{message.folder}}`                                     | the IMAP folder the message was stored from                |
| `{{message.uid}}`                                        | the IMAP UID, as text                                      |
| `{{data}}`                                               | the whole extracted document                               |
| `{{data.<field>}}`                                       | one declared field's value                                 |

### Injection rules

1. `"{{data.amount}}"` — the string literal is exactly one placeholder → the literal is replaced by the
   **JSON encoding** of the value, so the string is quoted and escaped correctly and `{{data}}` becomes
   an object.
2. `"Total: {{data.amount}} INR"` — a placeholder inside a larger string → textual substitution with
   JSON string escaping.
3. `{{data}}` outside quotes → JSON encoding.
4. An unknown namespace or field is a **save-time error** (fields are known when the parser is saved),
   not a send-time surprise.
5. An empty `string` field substitutes as an empty string; a missing `data` key fails the delivery
   (`payload invalid after injection`) and the match is recorded as failed with that reason.
6. The rendered payload must parse as JSON. A payload that does not parse is never sent.

### Defaults

Saved with the parser at creation, fully editable afterwards, always visible in the editor — never a
hidden default.

`webhook`:

```json
{
  "parser": { "id": "{{parser.id}}", "name": "{{parser.name}}" },
  "message": {
    "id": "{{message.id}}",
    "messageId": "{{message.messageId}}",
    "from": "{{message.from}}",
    "to": "{{message.to}}",
    "cc": "{{message.cc}}",
    "subject": "{{message.subject}}",
    "receivedAt": "{{message.receivedAt}}"
  },
  "data": {{data}}
}
```

`ntfy` — the notifier stores server + topic, so the payload carries only what the topic needs:

```json
{
  "title": "{{parser.name}}",
  "message": "{{message.subject}}",
  "priority": 3,
  "tags": ["email"]
}
```

## Delivery

- **webhook:** `POST` the rendered payload to the notifier URL, `Content-Type: application/json`,
  `Authorization: Bearer <token>` when a token is set. 10s timeout. Any 2xx is success; anything else is
  failure, with the status code and the first 500 bytes of the response recorded.
- **ntfy:** `POST` the rendered payload to `{server}/{topic}`, `Content-Type: application/json`,
  `Authorization: Bearer <token>` when set.
- **Retry:** 3 attempts total, backoff 1m → 5m, recorded on the match (`attempts`, `next_attempt_at`).
  After the third failure the match is `FAILED_DELIVERY` and waits for a manual `Retry`, which reopens
  it with a fresh budget. A retry reuses the same `message.id`, so an idempotent consumer can dedupe —
  this is the whole reason the envelope exists.
- **Nothing is dropped.** Every message that passed a parser's conditions has a match row, and every
  match row ends in `DELIVERED` or `FAILED_*` with a reason.

## First run and authentication

V1 is single-operator, but authenticated.

- **First start:** no user row exists, so every API call except `/api/setup` and the static assets is
  refused, and the SPA shows a setup screen asking for **username** and **password** (entered twice).
  `POST /api/setup` creates the single user and opens a session. It returns `409` once a user exists —
  setup cannot be replayed.
- **Password:** minimum 12 characters, no composition rules; hashed with **argon2id** (per-user salt,
  stored parameters). No password is ever logged or returned by any endpoint.
- **Sessions:** server-side row (`sessions`), cookie `envelo_session` — `HttpOnly`, `SameSite=Lax`,
  `Secure` when served over HTTPS, 7-day sliding expiry. `POST /api/auth/logout` deletes the row, so a
  session is revocable.
- **Login:** `POST /api/auth/login`. Failed attempts are rate-limited per username+IP (5 per minute,
  then 429) and never reveal whether the username exists.
- **Change password:** in Settings; requires the current password and revokes other sessions.
- A forgotten password is recovered by deleting the `users` row with the database stopped (documented,
  not built into the UI).

`ENVELO_SECRET_KEY` is required at boot: it encrypts mailbox passwords and notifier tokens (`enc:v1:`
prefix). A missing key is a boot error with instructions, never a silent plaintext fallback.

## Data model

SQLite, one baseline migration, applied at boot.

```
users(id, username, password_hash, created_at, password_changed_at)
sessions(id, user_id, expires_at, created_at)

mailboxes(id, label, host, port, tls, username, password_enc, folders, poll_interval_sec, enabled,
          cursor_uid, cursor_uidvalidity, last_polled_at, last_error, created_at, updated_at)

notifiers(id, name, kind, url, topic, token_enc, enabled, last_error, created_at, updated_at)

parsers(id, name, enabled, notifier_id, conditions_mode, state, payload_template, created_at, updated_at)
         -- state: OK | INCOMPLETE | NO_TEMPLATES
parser_mailboxes(parser_id, mailbox_id)              -- PRIMARY KEY (parser_id, mailbox_id)
parser_fields(id, parser_id, key, type, position)
parser_conditions(id, parser_id, field, operator, value, position)
parser_templates(id, parser_id, name, segments, complete, created_at, last_matched_at, match_count)

messages(id, mailbox_id, uidvalidity, uid, message_id, from_addr, to_addr, cc_addr, subject,
         sent_at, received_at, stored_at, evaluated_at)
         -- UNIQUE (mailbox_id, uidvalidity, uid)

matches(id, parser_id, message_id, template_id, status, document, tied, tied_with, diagnostics,
        attempts, last_error, next_attempt_at, delivered_at, created_at)
        -- UNIQUE (parser_id, message_id)

settings(key, value)

idempotency(key, method, path, request_hash, status, response, created_at)
```

**Timestamps.** Every timestamp the product stores or emits is RFC 3339 **UTC**. `sent_at` is the
message's own `Date:` header, converted at ingest; `received_at` is the server's delivery time
(`INTERNALDATE`), converted at ingest, falling back to `sent_at` when the server reports none. The
mail's original `+05:30` never reaches a document or a payload unfixed.

- `id` values are UUIDv7 in text (as in `../stock-predictor`), so `ORDER BY id DESC` is newest-first.
- `from_addr`/`to_addr`/`cc_addr` store the raw header value plus a normalized form used by conditions.
- `matches.status` ∈ `FAILED_EXTRACTION` · `PENDING_DELIVERY` · `RETRYING` · `DELIVERED` ·
  `FAILED_DELIVERY`.

### Conditions

Fields: `from`, `to`, `cc`, `subject`. **`body` is out of scope** — the body is not stored and is not
fetched for filtering, so a body condition could not be honoured at poll time.

Operators: `equals`, `contains`, `startsWith`, `endsWith`, `matches` (RE2 regex). All matching is
case-insensitive. `to` and `cc` match against **any** recipient in that header. `conditions_mode` is
`ALL` or `ANY`. An empty condition set on an enabled parser is a validation error, not a wildcard.

### UIDVALIDITY

`cursor_uid` is only meaningful within `cursor_uidvalidity`. When a poll observes a different
UIDVALIDITY for a folder, stored UIDs for that mailbox are invalidated (envelope rows marked stale and
never fetched again), the cursor resets to the folder's current highest UID, and the event is recorded
on the mailbox. Fetching a body by a UID from a stale epoch is the bug this rule exists to prevent.

### Retention

A settings value `retention_days` (default 30) deletes `messages` and `matches` older than that on a
daily sweep. The audit trail is therefore bounded, and the Settings page says so.

## First poll

On mailbox creation, the first poll stores the **last 20 envelope rows** in every selected folder and
sets the cursor to the highest UID seen. That gives the user something real to teach a template from on
day one, without importing years of mail. `Poll now` on a mailbox fetches new mail only.

## API

`/api` JSON. Errors are `{code, message}` with the matching status.

| Method + path                                                                      | Purpose                                                                                     |
| ---------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| `POST /api/setup`                                                                  | first run only: create the operator account, open a session                                 |
| `POST /api/auth/login` · `POST /api/auth/logout` · `GET /api/auth/me`              | session lifecycle                                                                           |
| `PUT /api/auth/password`                                                           | change password, revoke other sessions                                                      |
| `GET/POST /api/mailboxes`, `GET/PUT/DELETE /api/mailboxes/{id}`                    | mailbox CRUD                                                                                |
| `POST /api/mailboxes/{id}/test`                                                    | connect, authenticate, list folders — no message stored                                     |
| `POST /api/mailboxes/{id}/poll`                                                    | poll immediately                                                                            |
| `GET/POST /api/notifiers`, `GET/PUT/DELETE /api/notifiers/{id}`                    | notifier CRUD                                                                               |
| `POST /api/notifiers/{id}/test`                                                    | send a fixed test payload; report the real HTTP status                                      |
| `GET/POST /api/parsers`, `GET/PUT/DELETE /api/parsers/{id}`                        | parser CRUD, including fields, mailbox selection, notifier, payload                         |
| `POST /api/parsers/{id}/templates`, `PUT/DELETE /api/parsers/{id}/templates/{tid}` | template CRUD; saved only when complete                                                     |
| `POST /api/parsers/{id}/preview`                                                   | dry run over a stored message: conditions, per-template outcome, document, rendered payload |
| `GET /api/messages`                                                                | stored envelopes, filterable, paged                                                         |
| `GET /api/messages/{id}/body`                                                      | **live** IMAP fetch of the normalized body                                                  |
| `GET /api/matches`, `GET /api/matches/{id}`                                        | match list, and one match with document + delivery attempts                                 |
| `POST /api/matches/{id}/retry`                                                     | retry a failed delivery                                                                     |
| `GET/PUT /api/settings`                                                            | retention and instance settings                                                             |

`POST /api/parsers/{id}/preview` is the contract that makes the UI teachable: the same engine that runs
at poll time runs here, against a stored message, and returns every template's failure reason, the
document **after** date normalisation, and the rendered payload.

### Retrying a create

`POST /api/mailboxes`, `/api/notifiers` and `/api/parsers` accept an optional `Idempotency-Key`
header. An accepted key is stored with the request hash and the first answer: a second request with
the same key and the same body replays that answer (`Idempotent-Replay: true`) instead of creating a
second row. The same key with a different body is `422 idempotency_key_reused`; a key whose first
request is still running is `409 idempotency_in_progress`. A request that created nothing releases
its key, so a corrected request may reuse it. Keys are pruned after 24 hours. Without the header the
endpoint behaves as before — the contract is opt-in.

## Tech stack

- Go (current stable), plain `net/http` + `encoding/json`, no web framework.
- `github.com/emersion/go-imap/v2` for IMAP; `net/mail` + a small HTML-to-text converter for body
  normalization; RE2 (`regexp`) for the `matches` operator.
- `glebarez/sqlite` (pure Go, no CGO), WAL, single writer pool + read pool.
- `golang.org/x/crypto/argon2` for password hashing.
- Frontend: Vue 3, Vite, TypeScript, Tailwind CSS v4 + daisyUI v5, `vue-router`, `vitest`.
- No LLM, no external service, no telemetry.

## Commands

```bash
# backend, from repo root
go run ./cmd/envelo          # API on :8080, config from ENVELO_*
go build ./... && go vet ./... && go test ./...
gofmt -l cmd internal migrate.go
govulncheck ./...

# frontend, from frontend/
npm run dev                  # Vite on :5173, calls the backend over CORS
npm run build                # vue-tsc -b && vite build
npm test
npm run format:check
```

## Project structure

```
cmd/envelo/                 entry point: config, db, wiring, server
internal/config/            ENVELO_* env, defaults, boot-time validation
internal/db/                pools, embedded migrations
internal/db/migrations/     one baseline schema
internal/model/             wire types (camelCase JSON)
internal/repo/              interfaces + row types
internal/repo/sqlite/       SQL
internal/imap/              connection, folder selection, envelope + body fetch
internal/extract/           normalization, template model, matching, field types
internal/parserservice/     parser CRUD, condition evaluation, message evaluation
internal/pollerservice/     per-mailbox scheduler, cursors, UIDVALIDITY handling
internal/deliveryservice/   payload rendering + ntfy/webhook send + retry
internal/authservice/       setup, login, sessions, password change
internal/secrets/           enc:v1: at-rest encryption
internal/settingsservice/   settings, retention sweep
internal/server/            handlers, routes, auth middleware
internal/errors/            *errors.Error with status mapping
frontend/src/{views,components/ui,components,lib,router}
frontend/UI_STANDARDS.md    binding for every screen
```

## Code style

Wire and storage types stay separate; the service layer translates. Errors are values, mapped to HTTP
at the boundary.

```go
// internal/extract/capture.go
func capture(body string, pos int, anchor string) (value string, next int, err error) {
	idx := strings.Index(body[pos:], anchor)
	if idx < 0 {
		return "", 0, fmt.Errorf("anchor %q not found", anchor)
	}
	value = strings.TrimSpace(body[pos : pos+idx])
	if value == "" {
		return "", 0, fmt.Errorf("empty value before anchor %q", anchor)
	}
	return value, pos + idx, nil
}
```

Conventions: full-word names, no stutter, predicate booleans, interfaces declared by the consumer,
`[]T{}` where the wire contract needs `[]`, and `gofmt`/`go vet` as the arbiters.

## Testing strategy

`go test ./...` never touches the network.

| Package           | What is proven                                                                                                                                                                                                                                                                                                         |
| ----------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `extract`         | the IDFC sample → `{"amount": "569.00", "card_last4": "2483", "merchant": "FRESHTOHOME FOODS PRIV", …}`; repeated anchors ordered correctly; a reworded message fails naming the anchor; an empty capture invalidates the template; whitespace and separators survive verbatim; HTML→text and whitespace normalization |
| `parserservice`   | ALL/ANY per field, case-insensitive, any-recipient semantics, empty conditions rejected, newest-first template order, one template filling all fields wins, a template with an unmapped field cannot be saved                                                                                                          |
| `deliveryservice` | payload injection (whole-literal, escaped inside-string, `{{data}}` as object), unknown field rejected at save, rendered payload is valid JSON, httptest 2xx/4xx/5xx, ntfy body shape, retry backoff with a fake clock                                                                                                 |
| `authservice`     | setup only once (409 after), argon2id verify, wrong password rejected, rate limit returns 429, logout revokes the session, password change revokes others                                                                                                                                                              |
| `pollerservice`   | cursor advances, duplicate UIDs ignored, UIDVALIDITY change invalidates and resets, first poll stores 20, retention sweep deletes old rows                                                                                                                                                                             |
| `repo/sqlite`     | each repo against `db.Open(t.TempDir()/…)`                                                                                                                                                                                                                                                                             |
| `server`          | handler happy paths + validation errors; IMAP client is an interface, so no live server                                                                                                                                                                                                                                |

Frontend: `vitest` covers pure helpers (payload preview rendering, condition summaries, field chips);
screens are checked in a browser at 1440 and 390.

## Boundaries

- **Always:** run `gofmt -l cmd internal migrate.go`, `go vet ./...`, `go build ./...`, `go test ./...`
  before a commit; keep `frontend/UI_STANDARDS.md` as the UI authority; re-fetch bodies rather than
  storing them; record a failure rather than dropping a match.
- **Ask first:** changing the payload placeholder syntax or the envelope shape; changing the field-type
  semantics; adding a dependency outside the listed stack; changing the retry policy; any change to the
  stored-vs-fetched split or to authentication.
- **Never:** store a body or attachment, render mail HTML, log a message body, a secret or a password,
  send a payload that failed validation, silently skip a matched message, write a raw hex outside
  `frontend/src/assets/main.css`.

## Success criteria

1. First boot shows setup; a second `POST /api/setup` is refused with 409; after logout, any API call
   without a session is 401 and the SPA returns to login.
2. Create a mailbox against a test IMAP server; first poll stores 20 envelope rows and no bodies.
3. Declare fields `amount`, `card_last4`, `merchant` on a parser, plus a
   `from endsWith @idfcfirstbank.com` condition, and teach a template from a stored message. The preview
   shows `"569.00"`, `"2483"`, `"FRESHTOHOME FOODS PRIV"`.
4. Saving a template with `merchant` unmapped is refused with the field named.
5. A later handled message from the same sender produces the same keys with no manual step.
6. A reworded message fails all templates, appears as `FAILED_EXTRACTION` naming the failing anchor, and
   teaching a second template from it makes the **new** template win for that variant while the old one
   still wins for the original message.
7. When both templates fill the original message, the match is flagged `tied` and lists both, and
   deleting the redundant template clears the flag on the next match.
8. Adding a fourth field marks existing templates incomplete, the parser shows `INCOMPLETE`, affected
   messages record `FAILED_EXTRACTION` with `field "x" not mapped`, and completing the templates
   restores delivery.
9. A webhook payload containing `"amount": "{{data.amount}}"` and `"count": {{data.card_last4}}`
   receives `"569.00"` and `"2483"`, both as JSON strings.
10. A webhook returning 500 twice then 200 is `DELIVERED` with 3 attempts recorded.
11. A webhook returning 401 three times ends `FAILED_DELIVERY` with the status recorded; `Retry` after
    the endpoint is fixed delivers without duplicating `message.id`.
12. Changing UIDVALIDITY on the test server resets the cursor and never fetches a body for a stale UID.
13. An unknown placeholder in the payload is rejected when the parser is saved, not at send time.
14. Retention at 1 day deletes yesterday's messages and matches on the next sweep.
15. `go test ./...` passes with no network access, and the UI shows every one of the above states.

## Out of scope (deferred)

- **Attachments** — fetching is cheap, parsing a PDF statement is a different product.
- **`body` as a condition** — incompatible with not storing bodies.
- **LLM extraction** — V1 is deterministic by design; a fallback extractor is a separate delta spec.
- **Re-running history** when a template is added — V1 repairs future mail only.
- **Multiple notifiers per parser** — a second target is a second parser.
- **Nested JSON output and key paths.**
- **Numeric field types** — `integer` and `currency` stay strings; only `date` is typed. A date
  is normalised to RFC 3339 UTC (see [Fields](#fields)). Numeric types remain a delta spec.
- **Multi-user, signup for more than one account, roles.**
- **Cron schedules, active windows, IMAP IDLE** — polling only.
- **OAuth/XOAUTH2 mailboxes** — app passwords only.

## Decisions taken

These were open questions during review; each is settled with the default below and stays cheap to
revisit in a delta spec.

1. **Ties deliver and are recorded**, not queued. The newest complete template wins, the match lists
   every template that also completed and is flagged `tied`, and the user resolves it by deleting a
   template. A stalled pipeline would be worse than a reviewable flag.
2. **Retention defaults to 30 days** for messages and matches, editable in Settings.
3. **Match detail is a page**, not a drawer; the parser editor uses five tabs. Both are layout
   decisions recorded in `docs/design/UI_OPTIONS.md`.
