# Plan — Parser backfill and teaching-time message filter

1. **Repo** — `MessageRepo.ResetEvaluated(ctx, mailboxIDs)` clears `evaluated_at` for stored
   envelopes; `MatchRepo.Insert` upserts when the existing row is `FAILED_EXTRACTION`.
2. **Poller** — coalescing `RequestBackfill(mailboxIDs)` queue drained by `Run`; `backfillMailbox`
   locks the mailbox, resets, connects, selects each folder and drains `PendingForEval`; shared
   batch evaluator with `Poll`.
3. **Server** — parser create/update/template handlers call `RequestBackfill` for enabled `OK`
   parsers; `GET /api/messages?parser=` filters by parser mailboxes + conditions before windowning.
4. **Frontend** — `api.messages` accepts `parser`; `ParserEditView` teach step uses it; empty-state
   copy.
5. **Tests** — poller backfill tests, match upsert change, server parser-filter tests, frontend
   format/build/test gates.
