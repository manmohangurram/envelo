# Delivery

A match ends in `DELIVERED` or in a failure with a reason. Nothing is silently dropped.

## 1. The document and the payload

The stored `document` is the extracted JSON object, exactly as produced. The **payload template** is a
separate JSON document with `{{placeholders}}`, so the same extraction can feed an ntfy topic and a
webhook with different shapes.

Placeholders come from one list (`deliveryservice.messageFields` plus the parser and data names):
`parser.id`, `parser.name`, `message.{id,messageId,from,to,cc,subject,sentAt,receivedAt,mailbox,folder,uid}`,
`data`, `data.<field>`. Validation at save and injection at send read the same list, so a name cannot be
accepted at save time and refused at send time.

Injection has three shapes:

| Written as | Becomes |
|---|---|
| `"{{data.amount}}"` — a quoted literal that is exactly one placeholder | a JSON value (number, object, string) |
| `"Amount: {{data.amount}}"` — a placeholder inside a larger string | escaped text |
| `{{data}}` — a bare placeholder | a JSON value |

The result must parse as JSON; if it does not, the delivery fails with that reason and is not retried —
a payload that cannot be rendered never will be.

## 2. Destinations

| Kind | Stored | Sent to |
|---|---|---|
| `ntfy` | server + topic + optional token | `POST {server}/{topic}` |
| `webhook` | one URL + optional token | `POST {url}` |

Tokens are encrypted at rest (`enc:v1:`) and never returned by a read route — only a presence flag.
A notifier URL refuses `?auth=`: ntfy accepts a token in the query string and the URL is stored in
clear, so the encrypted token field is the only path.

`POST /api/notifiers/{id}/test` sends a fixed payload and reports the far side's real answer, including
a failure.

## 3. The state machine

```
PENDING_DELIVERY ──► DELIVERED
       │  ▲
 retry │  │ requeue (operator)
       ▼  │
   RETRYING ──► FAILED_DELIVERY
```

- Three attempts: the first immediately, then after 1 minute and 5 minutes.
- Any `2xx` is success. Anything else — or no answer at all — is an error carrying the status and the
  beginning of the body, with control characters stripped and the text capped so a far side's answer is
  safe to store and to show.
- `FAILED_DELIVERY` keeps `last_error` and `attempts`; the operator can retry by hand, which sends now
  and reports the real result instead of a promise.

## 4. Concurrency and leasing

`delivery.Run` ticks every 15 seconds and works through due matches, four sends at a time: a dead
endpoint costs a ten-second timeout and must not delay the rest.

A manual retry takes a **lease** on the match (`Requeue`). The lease keeps the background loop away from
the row while the manual attempt runs, and makes an interrupted retry due again afterwards. One
delivery therefore never has two writers.

## 5. Retention

The daily sweep deletes documents and messages older than the retention window, except a match whose
delivery is still in flight — retention is never allowed to drop a delivery that has not resolved.
