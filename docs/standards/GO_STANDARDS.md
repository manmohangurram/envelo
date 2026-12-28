# Go standards — Envelo backend

Binding for every `.go` file in this repo. Where a rule is not obvious it says why; where it is
mechanical it gives the gate that catches it. If a rule and the code disagree, one of them is wrong —
fix whichever it is in the same change.

Contents: [layers](#1-layers) · [construction](#2-construction-and-wiring) · [passing](#3-how-things-are-passed)
· [files](#4-files-and-packages) · [naming](#5-naming) · [zero values](#6-zero-values-and-initialisation)
· [errors](#7-errors) · [time](#8-time) · [logging](#9-logging) · [http](#10-http-handlers) · [sql](#11-sql)
· [tests](#12-tests) · [comments](#13-comments) · [gates](#14-gates)

## 1. Layers

```
cmd/envelo  →  server  →  <domain>service  →  repo (interface)  →  repo/sqlite (SQL)
                    ↘  model   (wire types only, no logic, imported by server and services)
```

- A package may import only the layer below it. `repo/sqlite` never imports a service. `repo` imports
  nothing but `context`. `extract` and `mailparse` are leaves: pure functions on strings and bytes.
- `model` holds wire types only. If a function needs a decision, it belongs in a service.
- `internal/errors` is imported by every layer. It is the only type the HTTP layer renders.
- A consumer declares the narrow interface it needs (`pollerservice.Connector`,
  `pollerservice.Evaluator`). The provider never exports an interface just because it has a struct.
  `server` takes concrete services: it is the top of the graph and there is nothing to fake.

## 2. Construction and wiring

**One composition root.** Every repo, service, client and background loop is constructed in
`cmd/envelo/main.go`, in dependency order, and handed down. No package builds its own dependencies.

**Constructors are `New`.** `New(...)` returns a ready-to-use value; there is no `Init`, no `Start`
except for loops, no two-phase setup. A struct that cannot work without a dependency takes it as a
parameter, not a setter.

**Four parameters is the ceiling.** More than four values to construct something means the call site is
unreadable and the argument order is easy to get wrong. Group them in a `Deps` struct with named fields:

```go
// Deps is what the poller needs; it is a struct because the list is longer than a
// reader can track positionally.
type Deps struct {
    Mailboxes repo.MailboxRepo
    Folders   repo.FolderStateRepo
    Messages  repo.MessageRepo
    Connector Connector
    Evaluator Evaluator
}

func New(deps Deps) *Service { ... }
```

Optionally nil-able collaborators stay a plain field (`s.evaluator`, `s.idempotency`) and every use
checks `nil` — a nil dependency means "this part is off", never "skip the work silently".

**No `init()`.** No package-level mutable state. Package-level `var` is allowed only for things that
never change after program start: compiled regexps, constant tables (`retryDelays`), and lookup maps
(`messageFields`). Anything that changes at runtime is a field.

**If a value is constructed, it gets a name.** A constructor call is never nested inside an argument
list or a composite literal — the reader has to un-nest it to see the order:

```go
// no: which argument is which?
poller := pollerservice.New(mailboxRepo, folderRepo, messageRepo, mailboxes, evaluator.HandleMessage)
settings := settingsservice.New(settingsservice.Deps{
    Idempotency: sqliterepo.NewIdempotencyRepo(dbs),
    ...
})

// yes
idempotencyRepo := sqliterepo.NewIdempotencyRepo(dbs)
settings := settingsservice.New(settingsservice.Deps{Idempotency: idempotencyRepo, ...})
```

One construction per statement, repos first, then services in dependency order, then loops. This holds
in `main`, in tests, everywhere.

**Tests construct their own fixture.** A test helper (`newFixture`, `newService`, `newHarness`) builds
the real repos against a temp database and returns what the test needs. A test never reaches into
`main`'s wiring.

## 3. How things are passed

| Kind                            | Passed as                                                                    | Example                             |
| ------------------------------- | ---------------------------------------------------------------------------- | ----------------------------------- |
| request scope, cancellable work | `ctx context.Context` as the **first** parameter, never stored in a struct   | `Get(ctx, id)`                      |
| data records                    | **by value** (`repo.Message`, `extract.Template`)                            | `Insert(ctx, message repo.Message)` |
| find-or-nil reads               | `(*repo.Mailbox, error)` — nil means not found, no `sql.ErrNoRows` leaks out | `Mailboxes.Get`                     |
| collaborators                   | pointer or interface, held in a field                                        | `s.parsers`, `s.sender`             |
| optional collaborators          | nil-able field, guarded at the use site                                      | `s.evaluator`                       |
| collections out of a repo       | `[]T` that starts non-nil; JSON callers never see `null`                     | `List` returns `[]repo.MatchRow{}`  |
| time                            | `clock` for timestamps; `time.Now`/`time.Since` for elapsed durations        | see §8                              |

Rules that follow from the table:

- `context.Context` is never a struct field and never a global. If a method needs work without a caller
  context (a background loop), the loop takes one from `main`.
- Do not pass a `*repo.X` where the value is all that is read; do not pass a value where the caller must
  see later mutation.
- A callback that does one thing is a named function type (`FetchBody`, `Evaluator`), so the wiring in
  `main` is a method value: `evaluator.HandleMessage`.
- Never pass `nil` where the callee will dereference. Optional is `nil` + guard, or two constructors —
  not a sentinel.

## 4. Files and packages

- One package = one job. `internal/<name>service` is a domain; `internal/repo/sqlite` is the only
  package that writes SQL.
- The package comment sits on the file a reader would open first: the one named after the package
  (`service.go` in a service, `server.go` in `server`), or the first file alphabetically when no file
  carries the name (`config/config.go`, `repo/auth.go`, `repo/sqlite/auth.go`). Not an empty `doc.go`.
- Files are named for the job: `conditions.go`, `payload.go`, `retention.go`, `idempotency.go`.
  `utils.go`, `helpers.go`, `common.go` are banned: they collect unrelated things.
- Handlers: one file per resource in `internal/server` (`mailboxes.go`, `matches.go`). Wiring is
  `server.go` only.
- Imports: three groups — stdlib, third party, this module — separated by blank lines, `gofmt`
  handles the rest.

## 5. Naming

- A doc comment is not mandatory on every exported identifier. Write one only when it
  says something the name does not: a contract (`Insert reports false when…`), a unit, a
  non-obvious ordering, or why the thing exists. `// Notifier is a destination` on a type named
  `Notifier` is noise — delete it. Package comments stay.
- Receivers are one or two letters drawn from the type: `s` for `Service`, `r` for a repo, `c` for
  `Context`. The same type uses the same letter everywhere in the package.
- Repos: `New<Thing>Repo`, methods `List`/`Get`/`Create`/`Update`/`Delete` plus only the verbs the
  domain needs (`MarkDelivered`, `Claim`).
- Services: verbs that say what the operator did — `Test`, `Poll`, `Preview`, `Retry`, `Sweep`.
- Booleans read as facts: `Enabled`, `Complete`, `Tied`, `HasToken`. Never `flag` or `isOk`.
- Errors: `ErrSomething` for sentinels (`extract.ErrNoTemplate`), typed errors carry a machine `Code`
  in snake_case (`match_not_retryable`) and a message that is a sentence ending in a period.
- IDs are UUIDv7 text, generated with `uuid.Must(uuid.NewV7()).String()` at creation time only.
- No abbreviations a newcomer must decode: `mailbox` not `mb`, `message` not `msg` — except
  `ctx`, `err`, `id`, `url`, `api`, `repo`, `db`, `cfg`.

## 6. Zero values and initialisation

- Use the zero value when it is the right value. `var out strings.Builder`, `var wg sync.WaitGroup`,
  `var clauses []string` — no `new`, no constructor call.
- A slice returned to JSON starts non-nil: `make([]T, 0, len(src))`. Under `omitempty` a nil slice may
  stay nil, because it means "absent" there.
- Slices and maps that are appended to with an unknown final size may be nil; give a capacity hint only
  when the size is already known.
- Declare a variable at first use, next to the code that needs it. A block of `var` at the top of a
  function is a C habit, not a Go one.
- Struct literals are always keyed (`repo.Match{Status: …}`). Positional literals break on every field
  insertion.
- Mutating a value receiver is a bug even when Go allows it: `func (c Context) encode` must not assign
  `c.Data`. Fix the receiver or the caller, not the symptom.

## 7. Errors

- Inside a layer, wrap with context: `fmt.Errorf("listing matches: %w", err)`.
- At the boundary (`server`), a failure becomes `*apperrors.Error` with a status, a code, and a message
  the operator can act on. `apperrors.Internal(err)` keeps the cause for the log and tells the client
  nothing.
- Never swallow an error. If a failure cannot be handled, it is logged with the ids that locate it, and
  the caller's state stays retryable (`evaluated_at` stays NULL, a match stays `RETRYING`).
- Never `panic` for input. `panic` only for a broken invariant a programmer caused; `withRecover`
  exists so a panic becomes a 500 rather than a dead connection.
- An error message says what the operator can do: "Put the access token in the token field: it is
  encrypted at rest, a URL is not." Not "invalid request".
- Production reasons never include a stack trace and never include a secret.

## 8. Time

- A stored or displayed timestamp is `clock.Now()` / `clock.Stamp(t)` — UTC, RFC 3339, second
  precision. Never `time.Now()` for a persisted value, so tests and backoffs agree.
- An elapsed duration or a timeout uses `time.Now`/`time.Since` directly: monotonic readings matter
  and `clock` deliberately truncates.
- Backoff and retry times are computed from the injected clock (`s.now`) so a test can advance it.
- A comparison of stored timestamps parses with `clock.Parse`, never `time.Parse` in a handler.

## 9. Logging

- The logger is built once in `main` by `logging.New` from `ENVELO_LOG_LEVEL` (`debug` · `info` ·
  `warn` · `error`) and `ENVELO_LOG_FORMAT` (`text` · `json`). Packages use the `slog` default; no
  package builds its own handler.
- `log/slog`, structured, never `fmt.Print`. Message is an event name in lowercase words:
  `slog.Warn("delivery failed", "match", id, "attempts", n, "err", err)`.
- Every line carries the ids that locate the object: `mailbox`, `parser`, `message`, `match`,
  `notifier`, `key`. An HTTP line carries `request`, the id also sent back in `X-Request-Id`.
- Levels: `Error` for something that broke and needs a look; `Warn` for degraded but handled
  (a retry scheduled, a slow request, a failed login); `Info` for a business event (delivered,
  extraction failed, poll stored mail, sweep deleted rows) and for the per-request access line;
  `Debug` for detail that is off in production (a poll that found nothing, a replayed match).
- One API request produces exactly one access line from `withTiming` (`request`, `method`, `path`,
  `status`, `ms`). A 5xx additionally produces one `request failed` line from `writeError` with the
  same `request` id and the cause — the access line says what the client got, the error line says why.
- Never log a body, a password, a token, or a full request. The far side's answer is sanitised before
  it is stored (`deliveryservice.readable`) and is logged as an id, not as text.

## 10. HTTP handlers

Each handler in `internal/server` is a thin adapter. In order:

1. **Parse.** `decodeBody` is the one body parser. Every state-changing route uses it, which is half
   the CSRF defence. A create that a browser can double-submit goes through `s.idempotent`.
2. **Call one service method.** No business rule lives in a handler.
3. **Write.** `writeJSON(w, status, body)` or `writeRaw`; errors via `writeError(w, err)`.
   `writeError` picks the status from `*apperrors.Error`.

Status codes: `200` read, `201` created, `204` deleted with no body, `400` malformed or invalid,
`401` no session, `409` state conflict (epoch changed, not retryable, tag already exists), `422`
well-formed but semantically refused (an `Idempotency-Key` reused for a different body), `429`
rate-limited, `500` internal.

Response shapes: one resource → `{"parser": {...}}`; a list → `{"matches": [...], "total": n,
"limit": l, "offset": o}`. `camelCase` JSON, `omitempty` for an absent optional field.

## 11. SQL

- All SQL lives in `internal/repo/sqlite`. No SQL string appears in a service or a handler.
- Always placeholders (`?`); never string-concatenate a value. Dynamic filters append fixed clause
  strings and `any` args, as in `matchWhere`.
- Empty means NULL at the boundary: `nullIfEmpty` on write, `COALESCE` on read, so a scan never fails
  on a nullable column.
- Every list takes a limit and the repo clamps it (`limitOr`) — a caller asking for 10,000 gets 200.
- Ordering is deterministic: `ORDER BY created_at DESC, id DESC`. Second-precision timestamps tie,
  and a paging list must not shuffle between requests.
- Multi-table writes go in one `BeginTx`; a partial parser is worse than a failed save.
- A new index needs the query that uses it named in the comment above it in the migration.

## 12. Tests

- Table tests for rules with many cases (operators, statuses); one focused test for a behaviour.
- No network. IMAP is `imap.FakeClient`, delivery is `httptest`, the database is
  `db.Open(filepath.Join(t.TempDir(), "envelo.db"))`.
- Every fixture closes what it opens: `t.Cleanup(func() { dbs.Close() })`.
- A test name says the behaviour, not the method: `TestAFailedDeliveryIsVisibleInTheMatchList`.
- Tests assert what the operator sees (status code, JSON field) before what the database holds.
- A concurrency guarantee gets a test that fails when the concurrency is removed
  (`TestDeliveriesRunAtTheSameTime`, `TestDueMailboxesArePolledAtTheSameTime`).
- `go test -race ./...` must pass before a PR that touches goroutines.

## 13. Comments

The project rule holds: if deleting the comment loses no understanding, delete it. Keep one line where
it carries the non-obvious _why_ — a load-bearing ordering ("saving the cursor first is deliberate"),
a client quirk, a security rationale ("a URL is stored in clear"). Package comments and section
separators are welcome; restating the code is not.

## 14. Gates

```
gofmt -l cmd internal migrate.go      # must print nothing
go vet ./...
go build ./...
go test ./...                         # no network
go test -race ./...                   # when goroutines changed
govulncheck ./...
```
