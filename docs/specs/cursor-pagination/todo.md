# Tasks — Cursor pagination

- [x] **1 Repo cursor filters** — add `repo.Cursor`, cursor fields on message/match filters, keyset
      SQL with `limit + 1`, deterministic `(key, id)` ordering, counts untouched by cursor.
- [x] **2 Server cursors** — parse/encode opaque tokens, `nextCursor`/`prevCursor` in both list
      responses, `400 invalid_cursor`, keep offset compatibility.
- [x] **3 Server tests** — keyset walk forward/back with tied timestamps, both list endpoints,
      invalid cursor, legacy window echo.
- [x] **4 Frontend API + composable** — cursor params/fields in `lib/api.ts`, `useCursorPage` with
      vitest coverage.
- [x] **5 Mail & Matches UI** — cursor-driven Previous/Next, reset on filter/search, same summary.
- [x] **6 Parsers endpoint + UI** — `GET /api/parsers` cursor page (name ASC), service/repo filter,
      cursor pager on ParsersView, total-aware header count/stats, other callers read `total`/`limit=200`.
- [x] **7 Parser keyset test** — alphabetical walk forward/back and invalid cursor.
