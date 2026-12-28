# Layering

The dependency direction is one way and enforced by import paths, not convention.

```
cmd/envelo
   │
   ├── internal/server ──► internal/<domain>service ──► internal/repo ──► internal/db ──► SQLite
   │        │                      │                         ▲
   │        └──► internal/model    └──► internal/extract, imap, secrets, clock, errors
   │
   └── internal/config, logging
```

## Packages

| Package | Owns | May import |
|---|---|---|
| `config` | `ENVELO_*` reading once at boot | stdlib |
| `logging` | the process logger | stdlib |
| `errors` | the one error type the API renders | stdlib |
| `clock` | the stored timestamp shape (UTC, RFC 3339, seconds) | stdlib |
| `secrets` | AES-256-GCM, the `enc:v1:` prefix | stdlib |
| `model` | wire types: camelCase JSON, no storage concerns | stdlib |
| `repo` | storage interfaces and records | `model` only as values |
| `repo/sqlite` | every SQL statement | `repo`, `db` |
| `db` | pools, pragmas, migrations | stdlib |
| `extract` | anchors, slots, evaluation, date coercion — no IO | stdlib |
| `mailparse` | RFC 822 → the text the extractor sees | stdlib |
| `imap` | the mail-reading seam and its adapter | `repo` |
| `<domain>service` | the rules for that domain | `repo`, `extract`, `imap`, `secrets`, `clock`, `errors` |
| `server` | HTTP: routes, sessions, JSON, access log | services, `model`, `errors` |

A service never imports another service's package. When two need to collaborate — the poller calling
the evaluator, the evaluator calling delivery — the caller declares a narrow interface or function
type and `main.go` binds it. That is why `pollerservice.Evaluator` and `pollerservice.Connector` are
declared in the package that uses them.

## Construction

- Dependencies arrive through `New(deps)`. More than four go in a `Deps` struct, because five
  positional arguments are read at the call site by counting.
- No package reaches for a singleton, a package-level `var` connection, or `init()`. A test builds the
  same graph with fakes.
- Interfaces are declared where they are consumed, not where they are implemented, and only for the
  methods that call site actually uses.

## Errors

- A service returns `apperrors.Validation/NotFound/Conflict/Unauthorized/Internal`.
- `Internal` keeps the cause out of the response: the cause is logged with the request id, the client
  gets a generic message.
- The HTTP layer maps the type to a status and a `{code, message}` body; no handler formats an error
  string.

## Time and secrets

- Timestamps are RFC 3339 UTC with second precision, produced by `clock`. Conversion from a mail's
  offset happens at the boundary — in the poller — once.
- A secret is plaintext only inside the service that uses it. It is stored as `enc:v1:…`, never
  returned by a read route (a presence flag says whether one is stored), and never logged.
