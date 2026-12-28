# Tasks — Parser backfill and teaching-time message filter

- [x] **1 Repo** — `ResetEvaluated` + failed-extraction upsert in match repo.
- [x] **2 Poller backfill** — queue, `Run` drain, lock-serialised reset + folder drain.
- [x] **3 Server** — parser change backfill trigger; `GET /api/messages?parser=`.
- [x] **4 Frontend** — `api.messages` parser param, Teach picker uses it, empty copy.
- [x] **5 Tests** — poller, match/evaluator, server filter, plus format/build gates.
- [x] **6 E2E** — rebuild, restart, save parser, verify matches + Teach picker in the browser.
