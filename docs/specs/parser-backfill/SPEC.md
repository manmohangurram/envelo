# Spec: Parser backfill and teaching-time message filter

Status: approved — 2026-12-18.

## Objective

A message is evaluated once (`messages.evaluated_at`). When a parser is created afterwards, or gains a
new/changed template, already-stored envelopes never run through it again — the parser shows `OK` but
matches stay empty and the Teach picker offers mail that does not even pass its conditions. Fix both:

1. Saving a parser, or saving/updating/deleting one of its templates, re-evaluates the stored
   envelopes in the parser's mailboxes.
2. `GET /api/messages?parser=<id>` returns only messages in that parser's mailboxes that pass its
   conditions; the Teach flow uses it to pick the initial message and to fill the picker.

## Backfill

- Triggered after a successful `POST /api/parsers`, `PUT /api/parsers/{id}`,
  `POST /api/parsers/{id}/templates`, `PUT /api/parsers/{id}/templates/{tid}` or
  `DELETE /api/parsers/{id}/templates/{tid}`, only when the resulting parser is enabled and its state
  is `OK`. Requests are coalesced per mailbox and run on the poller's worker (never inside the HTTP
  request).
- For each requested mailbox, under the same per-mailbox lock as `Poll`: skip when the mailbox is
  missing, disabled, or has no stored messages; clear `evaluated_at` on its stored envelopes; open one
  IMAP connection; select each configured folder; evaluate pending envelopes in batches of 25 until
  none remain (a batch that makes no progress stops the drain so a failing evaluator cannot spin).
- A message keeps its existing match unless that match is `FAILED_EXTRACTION`: the match upsert
  replaces a failed-extraction row with the new outcome (usually `PENDING_DELIVERY`) so teaching a
  repairing template revives the match. `PENDING_DELIVERY`, `RETRYING`, `DELIVERED` and
  `FAILED_DELIVERY` rows are never overwritten by re-evaluation.
- If the server stops mid-backfill, envelopes left with `evaluated_at IS NULL` are picked up by the
  next poll of that folder, as before.

## Teaching-time filter

- `GET /api/messages?parser=<id>` keeps `q`, `limit`, `offset` and `cursor` and returns the usual
  shape (`messages`, `total`, `limit`, `offset`, `nextCursor`, `prevCursor`). A `mailbox` param, when
  present, narrows further.
- Only messages whose `mailbox_id` is one of the parser's mailboxes and whose envelope passes
  `parserservice.Matches` are returned; the envelope-only condition rules are unchanged. An unknown
  parser id is `404 parser_not_found`.
- Ordering stays `received_at DESC, id DESC`, so cursor tokens and offset windows behave as in
  `docs/specs/cursor-pagination/SPEC.md` over the filtered set.
- The Teach step requests `api.messages({ parser, limit: 20 })` for its picker and falls back to the
  first matching message; the empty state says no stored mail matches the conditions.

## Tests

- Poller: backfill re-evaluates already-evaluated envelopes, leaves no pending rows behind, skips a
  disabled mailbox, and does not loop when the evaluator fails.
- Match repo / evaluator: a `FAILED_EXTRACTION` row becomes `PENDING_DELIVERY` when a new template
  succeeds, while a delivered match is untouched.
- Server: `GET /api/messages?parser=` filters by mailbox and conditions, keeps `total` and cursor
  paging consistent, and returns `404` for an unknown parser.
