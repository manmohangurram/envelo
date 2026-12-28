# Spec: Cursor pagination for messages, matches and parsers

Status: approved — 2026-12-18.

## Objective

The stored-mail, match and parser lists paginate with `limit`/`offset`. Offset pagination shifts rows when
new mail is stored or retention deletes old rows, so a page can repeat or skip items. Add keyset
(cursor) pagination to `GET /api/messages`, `GET /api/matches` and `GET /api/parsers`, keep offset as a
compatible fallback, and drive the Mail, Matches and Parsers screens with cursors.

## API contract

Both list endpoints — and `GET /api/parsers` (response field `parsers`) — accept the existing filters
plus:

- `limit` — 1..200, default 50 (unchanged).
- `cursor` — opaque token from a previous response. When present, `offset` is ignored.
- `offset` — legacy fallback when `cursor` is absent (unchanged).

Response adds:

```json
{
  "messages": [],
  "total": 142,
  "limit": 50,
  "offset": 0,
  "nextCursor": "eyJrIjoiLi4uIiwiaSI6Ii4uLiIsImQiOiJuZXh0In0",
  "prevCursor": null
}
```

Same for `matches` and `parsers`. `total` remains the full row count. `nextCursor` / `prevCursor` are `null`
when no page exists in that direction. An unreadable or malformed token returns `400` with
`{"code":"invalid_cursor"}`.

### Ordering and token

- Messages: `received_at DESC, id DESC`.
- Matches: `created_at DESC, id DESC`.
- Parsers: `name ASC, id ASC` (alphabetical, unchanged display order).
- A cursor encodes `{k: sort key, i: row id, d: "next" | "prev"}` as base64url JSON. `next` walks
  toward older rows (keyset `<`), `prev` walks toward newer rows (keyset `>`). Cursors are stateless:
  the client only passes back the token the server returned.
- Filters are unchanged and are applied together with the keyset predicate.

### Windowing

- Cursor mode fetches `limit + 1` rows; the extra row only signals that another page exists in the
  walked direction. A `prev` page is trimmed to `limit` before being reversed into display order.
- `nextCursor` is emitted from the last (oldest) displayed row with direction `next` when another
  older page exists. `prevCursor` is emitted from the first (newest) displayed row with direction
  `prev` when a newer page exists. The first page has `prevCursor: null`.
- Offset mode also emits `nextCursor`/`prevCursor` from the returned window so older clients can
  adopt cursors; windowing stays `LIMIT/OFFSET` there.

## Frontend

- `api.messages` / `api.matches` accept `cursor` and return `nextCursor` / `prevCursor`.
- A shared `useCursorPage` composable owns cursor, page index, total and the summary text used by
  `AppPager`.
- `MailView`, `MatchesView` and `ParsersView` pass the cursor returned by the API, disable
  Previous/Next from cursor presence, and reset the cursor and page index whenever a filter/search
  changes. `ParsersView` shows the pager only when there is more than one page; its header count uses
  `total` and its status summary aggregates all parsers through the remaining cursor pages.
- Other parser consumers (shell counts, filters, notifier usage, overview, message evaluation) read
  `total` or request `limit=200` so pagination never truncates their view.

## Tests

- Server tests insert rows with identical timestamps and distinct ids; walking `nextCursor` twice
  and back with `prevCursor` returns the same rows in the same order with no overlap or gap.
- `messages`, `matches` and `parsers` endpoints are all covered (parsers with alphabetical order).
- A malformed cursor returns `400 invalid_cursor`; the existing offset window echo test still passes.
- Frontend vitest covers the composable summary/cursor transitions.
