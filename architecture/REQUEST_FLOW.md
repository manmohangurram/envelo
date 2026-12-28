# Request flow

One HTTP process serves the API and the built SPA. A browser request crosses the same chain every
time, and each layer has one job.

```
browser ──► server.Handler ──► withTiming ──► route ──► requireSession ──► handler ──► service ──► repo ──► SQLite
              (mux)          (id, log)      (pattern)     (cookie)      (JSON in/out)   (rules)   (SQL)
```

## 1. Entry

`cmd/envelo/main.go` loads config, opens the database, builds every repo and service, and hands one
`server.Server` to `http.Server`. Nothing else constructs a dependency; the wiring is one file.

## 2. Middleware

`withTiming` wraps the whole mux:

- accepts an inbound `X-Request-Id` (a proxy's) or generates one, puts it on the response and on the
  context so `writeError` can join its line to the access line;
- writes exactly one `request` line per API call — method, path, status, milliseconds, id;
- escalates to `warn` above `slowRequest`.

`requireSession` resolves the `envelo_session` cookie into a user and answers `401` with the body the
SPA renders. `handleMe` sits outside it: the SPA calls `/me` before it knows whether to show setup,
login or the app.

## 3. Handlers

One file per feature under `internal/server/`. A handler:

1. decodes JSON with `decodeBody` — the only body parser a state-changing route uses, which is half
   the CSRF defence since a cross-site form post cannot produce `application/json`;
2. calls one service method;
3. writes the shape from `internal/model`, or maps a typed error through `writeError`.

No business rule lives in a handler. A create that must survive a double-click wraps its work in
`idempotent`, which claims the `Idempotency-Key` first and replays the original answer.

## 4. Services

A service owns the rules and the transaction boundaries: validation, encryption and decryption of
secrets, the poll loop, the delivery state machine, retention. Services take a `context`, return
`*apperrors.Error` for anything the client may see, and never touch `http.ResponseWriter`.

## 5. Repos and storage

`internal/repo` declares the interfaces; `internal/repo/sqlite` is the only package that writes SQL.
"Not found" is a nil record with a nil error, so a missing row is the caller's decision, not an
exception.

`internal/db` opens two pools over one file: one long-lived writer connection (so the pragmas hold and
`foreign_keys` stays on) and a read pool, so a list is not queued behind a poll's writes.

## 6. SPA

`spaHandler` serves `frontend/dist` and falls back to `index.html` for client routes. Without a build it
explains itself instead of serving a bare `404`.
