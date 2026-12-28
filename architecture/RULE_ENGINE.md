# Rule engine

A parser is four things: **fields** that fix the document's shape, **conditions** that decide which
mail is offered, **templates** that extract, and one **notifier** that receives the result.

## 1. Conditions (envelope only, no body)

A condition is `{field, operator, value}` on `from`, `to`, `cc` or `subject`. `body` is not a
condition field: the body is fetched only after the envelope has qualified, so matching stays cheap
and a mailbox with no match costs no download.

- `from` matches the single sender; `to` and `cc` match **any** address in the header.
- Operators: `contains`, `equals`, `startsWith`, `endsWith`, `matches`.
- `conditionsMode` is `ALL` or `ANY`. An empty set never matches — a parser is not a wildcard.

## 2. Normalisation

`mailparse.Text` returns the first `text/plain` part, or the HTML part converted to text when there is
no plain alternative. HTML is converted, never rendered, and a body over the size limit is an error
rather than a truncation: half a statement would report "anchor not found" and blame the sender.

`extract.Normalize` then produces the one form both recording and matching use: CRLF collapsed, runs
of blanks squeezed, trailing spaces trimmed. A template is recorded against that form, so a
reformatted bank email still matches.

## 3. Templates

A template is an ordered list of segments: literal **anchors** and **slots** (one declared field each).
The operator teaches one by selecting text in a real email; `compose` turns the selections into
anchors on each side, keeping the part adjacent to the value so the anchor survives a reflow.

Extraction walks the template left to right with `strings.Index`. A repeated anchor such as `" at "` is
unambiguous because the sequence fixes its turn. The last slot runs to the end of its line. Missing any
anchor fails the template with a `FieldError` naming the field and the anchor — the diagnostics a match
detail screen shows.

## 4. Fields and coercion

Each field declares a type:

| Type     | Behaviour                                                                                                                                                                                                     |
| -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `string` | captured text verbatim                                                                                                                                                                                        |
| `date`   | parsed and normalised to RFC 3339 UTC; `DD/MM/YYYY` is tried before `MM/DD/YYYY` because these statements are mostly Indian; a value that matches no layout fails the template, exactly like an empty capture |

A template that does not map every declared field is **incomplete**: the parser is saved, its state
says `INCOMPLETE`, and it is skipped until the field is mapped or removed. `NO_TEMPLATES` is its own
state — there is nothing to run yet.

## 5. Evaluation

`extract.Evaluate` tries templates **newest first**: a template added to repair a bank's wording wins
over the older one. The first complete template produces the document; every remaining template is
still checked, so a second success is recorded as a **tie** (`tied_with`). A tie is resolved by the
operator deleting the template they no longer trust — the engine never guesses.

`evaluatorservice` runs this per message over every enabled parser watching its mailbox, writes one
match row per parser per message (`UNIQUE (parser_id, message_id)` makes a re-poll idempotent), and
records `FAILED_EXTRACTION` with the diagnostics when nothing extracted. A message is marked evaluated
only after the attempt, so a crash between storing and evaluating is recoverable: `PendingForEval`
hands it to the next poll.

When a parser becomes effective (created or enabled with state `OK`, or a template is added, changed
or removed), the server asks the poller to **backfill** its mailboxes: under the mailbox lock it
clears `evaluated_at` on stored envelopes and drains each configured folder in batches, so mail that
arrived before the parser still gets a match. Re-evaluation replaces a `FAILED_EXTRACTION` row with
the new outcome (teaching a repairing template revives the match) but never overwrites any delivery
state (`PENDING_DELIVERY`, `RETRYING`, `DELIVERED`, `FAILED_DELIVERY`).

## 6. Preview

`POST /api/parsers/{id}/preview` runs the same engine over one stored message and writes nothing. The
body is opened on demand, so a preview whose conditions already fail needs no IMAP connection at all.
It is the contract that makes the teach screen honest: what preview shows is what the next matching
message will produce. The teach picker asks `GET /api/messages?parser={id}`, which returns only stored
envelopes in the parser's mailboxes that pass its conditions — the same envelope rule evaluation uses.
