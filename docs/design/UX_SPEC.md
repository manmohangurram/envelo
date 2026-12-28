# UX specification — Envelo V1

The binding behaviour document for every screen, overlay and component. `frontend/UI_STANDARDS.md`
says how it *looks*; this says what it *does*. Where they disagree, the standards win on presentation
and this file wins on behaviour.

Read order: principles → shell → global patterns → pages → overlays → components → flows → copy.

---

## 1. Principles

1. **The pipeline is the page.** Every screen answers one of: what arrived, did it extract, did it
   deliver. Nothing decorative earns space.
2. **A failure is a place, not a popup.** Errors live in `AppErrorBand` or in the row that caused them,
   because they must survive a refresh.
3. **The user is never asked to choose during a poll.** Automation decides; the UI records what it
   decided and lets the user change the inputs afterwards.
4. **Every async surface has four states** — loading, empty, error, content. A blank panel is a bug.
5. **The exact thing is shown.** The document the webhook received, the payload that will be sent, the
   body the template was taught on. No summaries where an artifact exists.
6. **One primary action per screen.** The rest are outline or quiet.
7. **Words carry meaning; colour confirms it.** No stamp is colour alone.

---

## 2. Shell and navigation

**Desktop ≥ 1024px.** Fixed 244px rail on `--rail`, hairline right border, no card. Wordmark at the top,
then three groups:

```
Overview
Parsers
Matches
Mail
──────
Mailboxes
Notifiers
Settings
```

**Tablet 768–1023px.** Rail collapses to 64px icon rail; labels appear on hover/focus as a popover; the
active route keeps a left accent bar.

**Mobile < 768px.** Bottom bar with five destinations — Overview · Parsers · Matches · Mail · More —
where `More` opens a sheet with Mailboxes, Notifiers, Settings, Sign out. Bottom bar respects
`env(safe-area-inset-bottom)` and never sits over content: pages add matching bottom padding.

**Page frame.** `AppPageHeader` at the top-left; content padded 32px desktop / 16px mobile; the page
scrolls, never the rail. A sticky sub-header appears only where a form is dirty (parser editor, teach).

**Focus order.** Skip link → rail → page header actions → content → footer controls. Every overlay traps
focus and returns it to the trigger. The active rail item is `aria-current="page"`.

**Timestamps.** Table cells: `12:04` for today, `28 Nov 12:04` for the current year, `2025-11-29` older.
Status lines and prose: relative — `12s ago`, `3m ago`, `2h ago`, then the absolute form. All mono.

**Theme.** Dark is the default (Nocturne). The light tokens ship and are used when the OS asks for
light. No in-app toggle in V1.

---

## 3. Global patterns

### 3.1 Loading

A sentence in the space the answer will occupy — `Polling INBOX…`, `Fetching the message body…`,
`Sending test…`. Skeletons are static `--page-sunk` blocks with the real text rhythm, used only where
the shape of the answer is known (tables, cards). No page-wide spinner, ever.

### 3.2 Empty

One sentence saying what is absent, plus the next step when there is one. Never a shrug, never an
illustration. Full inventory in §8.

### 3.3 Errors

`AppErrorBand` at the top of the card or page: what failed · the code or status · an action.
Examples: `Mailbox refused the login (IMAP auth failed)` + `Test again`; `Webhook returned 401` +
`Retry delivery`; `Payload is not valid JSON` + `Open payload editor`. Sessions: 401 sends the SPA to
`/login` with `next=<path>` and shows `Your session ended — sign in again`.

### 3.4 Dirty forms and navigation

A form is dirty when any field differs from the loaded value. Dirty forms show an `UNSAVED` stamp beside
the title and a sticky footer with `Discard` / `Save`. Leaving by rail, back, or link raises
`ConfirmDialog`: `Discard unsaved changes?` — `Discard` / `Keep editing`. `beforeunload` guards a tab
close.

### 3.5 Confirmations

| Action | Confirm? | Because |
| --- | --- | --- |
| Delete parser, template, mailbox, notifier | yes | data loss |
| Remove a field that templates map | yes | templates become invalid |
| Add a field while templates exist | yes | templates become incomplete |
| Discard unsaved changes | yes | user work |
| Retry a delivery, poll now, send test | no | idempotent or cheap |
| Save anything | no | reversible |

Dialog copy always names the object and the count: `Delete “IDFC card spend”? Its 2 templates and 96
match records are deleted too.` No `OK`. The button carries the verb and the danger variant.

### 3.6 Toasts

Two messages only: `Copied` and `Saved`. 2 seconds, bottom-right on desktop, above the bottom bar on
mobile, dismissible, `role="status"`. An error never becomes a toast.

### 3.7 Keyboard

| Key | Where | Action |
| --- | --- | --- |
| `Esc` | any overlay | close, return focus to trigger |
| `Mod+Enter` | any form with a submit | save |
| `/` | Matches, Mail, Parsers | focus the search field |
| `↑ ↓` | menus, selects, tabs, field popover | move focus |
| `Home` / `End` | menus, lists | first / last |
| `Space` | switch, checkbox | toggle |
| `Tab` | everywhere | visible 2px accent ring; never removed |

The teach screen also supports `Shift`+click to extend a selection, as any text surface does. There is
no command palette and no shortcut sheet in V1.

### 3.8 Responsive rules

| Element | ≥1024 | 768–1023 | <768 |
| --- | --- | --- | --- |
| Rail | 244px | 64px icons | bottom bar |
| Tables | all columns | all columns | detailed columns fold into the first cell as a second line; time and status stay |
| Page padding | 32 | 24 | 16 |
| Two-column page (match detail, teach) | side by side | stacked | stacked |
| Sticky save bar | bottom of content | full width | fixed above bottom bar |
| Filters | inline row | inline row | one `Filters` button opening a sheet |

Numeric columns never wrap; long text wraps inside its own cell. Touch targets ≥ 44px.

### 3.9 Copy rules

A verb on a button (`Poll now`, `Send test`, `Teach template`, `Delete parser`), a fact in a label. Say
the number. Name the failed thing and where the detail is. No celebration, no apology, no exclamation
mark. Truncation in a row is fine; the full value is one click away.

---

## 4. Pages

### 4.1 `/setup` — first run

Centred 380px column, no rail, no bottom bar. Wordmark, eyebrow `ENVELO`, title `Create your operator
account`, one sentence: `This account is the only way into this instance.`

| Field | Rules |
| --- | --- |
| Username | 3–64 chars, `[a-zA-Z0-9._-]`, trimmed, case preserved |
| Password | ≥ 12 chars; a live strength line says `12 characters minimum` then `Good` |
| Confirm password | must match, validated on blur |

Footer: `Create account` (solid, full width). Submitting → button becomes `Creating…` and disabled.
`409` → `An account already exists` with a `Sign in` link (the setup screen is unreachable afterwards).
Validation is inline under each field after first blur, never a summary toast.

### 4.2 `/login` — sign in

Same shell. `Username`, `Password`, `Sign in`. Failures: `401` → `Incorrect username or password`
(one message for both, never which one); `429` → `Too many attempts — try again in a minute` with the
retry time. `setup still open` → a quiet link `Create the account` at the bottom, shown only when
`GET /api/auth/me` reports `setupRequired: true`.

### 4.3 `/` — Overview

```
PIPELINE                                          last poll 12s ago  [Poll all]
Overview
12 matched today
──────────────────────────────────────────────────────────────────────────────
Parsers 3 active   ·   Failed 24h 1   ·   Mailboxes 2 of 2 healthy
──────────────────────────────────────────────────────────────────────────────
Needs attention
⚠ Delivery failed · IDFC card spend → webhook (401)                      [Retry]
⚠ 2 messages matched more than one template                             [Review]
──────────────────────────────────────────────────────────────────────────────
Recent matches                                                         [All matches]
12:04  INR 569.00 was spent…   IDFC card spend   DELIVERED
```

- The hero figure (matches today) is the only display-face number; the band states three facts, and no
  number appears twice.
- **Needs attention** aggregates, in this order: mailbox errors, failed deliveries, `FAILED_EXTRACTION`
  in the last 24h, parsers with no complete template, tie-heavy parsers. Max five, then `View all` →
  `/matches?status=failed`. Empty → one muted line: `Nothing needs attention.`
- **Recent matches** is five rows, same row anatomy as Matches, each linking to its detail.
- **Not configured yet** (no mailboxes): replace the whole body with one folio — `Start with a mailbox`,
  three numbered lines (add a mailbox · teach a template · pick a notifier), solid `Add mailbox`.
- Loading: band skeleton + three row skeletons. Error: one band at the top with `Retry`; the rest of the
  page still renders whatever loaded.

### 4.4 `/parsers` — parser list

Header: title `Parsers`, subtitle `3 parsers · 2 active`, action `New parser` (solid). Search field
appears when there are more than five parsers; `/` focuses it.

Each parser is an `AppFolio` row, not a table row, because it carries a two-line summary:

| Slot | Content |
| --- | --- |
| Title | parser name |
| Condition sentence | `from ends with @idfcfirstbank.com · subject contains transaction — ALL`, one line, truncated, `--ink-soft` |
| Meta line (mono) | `4 fields · 2 templates · ntfy · matched 2m ago` |
| Right | state stamp · enabled switch · `⋯` menu |

States as stamps: `OK` (muted), `INCOMPLETE` (warn) when a template no longer maps every field,
`NO TEMPLATES` (warn) when the parser has none, `OFF` (mute) when disabled. Row click opens the editor;
the switch and the menu stop propagation.

`⋯` menu: `Duplicate` · `Disable`/`Enable` · `Delete`. Duplicate copies fields, conditions, templates,
mailboxes and payload, appends ` copy` to the name, and opens the copy in the editor.

Empty: `No parsers yet` + `A parser watches the mailboxes you select and turns matching mail into JSON.`
+ solid `New parser`.

### 4.5 `/parsers/:id` — parser editor

Sticky header: breadcrumb `Parsers / <name>`, the name as an inline editable title (Enter commits, Esc
reverts, empty is rejected), state stamp, enabled switch, `Preview` (quiet) and `Save` (solid, disabled
when clean).

Tabs: `Details · Conditions · Fields · Templates · Delivery`. A tab shows a dot when it has unsaved
changes and a warn dot when it has an unresolved validation error; the dot is the only indication —
labels never change.

**Details**
- `Name` — same value as the title, one source.
- `Mailboxes` — a list of checkboxes: label, host in mono, health stamp. A mailbox that a poll is
  currently running keeps a `POLLING` stamp. None selected → inline error `Select at least one mailbox`.
  No mailboxes exist → inline prompt with a `Add a mailbox` link.
- `Notifier` — a select showing `name · kind · endpoint` (endpoint mono, truncated). Choosing one updates
  the Delivery tab's default payload only if the payload is still the untouched default.
- Save requires: name, ≥1 mailbox, ≥1 condition. Fields and templates may be added later, saving the
  parser as `NO TEMPLATES`.

**Conditions**
- `ALL / ANY` segmented control at the top, then one row per condition:

```
[ From ▾ ] [ ends with ▾ ] [ @idfcfirstbank.com        ]  [×]
[ Subject ▾ ] [ contains  ▾ ] [ transaction            ]  [×]
+ Add condition
```

- Below the rows, the rule as a sentence: `Matches when from ends with @idfcfirstbank.com AND subject
  contains transaction.`
- Validation per row: empty value → `Enter a value`; `matches` with a bad pattern →
  `That is not a valid regular expression` (RE2); duplicate identical rows are allowed but a warn line
  says `This condition is already covered`. Zero rows → `Add at least one condition`.
- `×` removes without confirmation; `Add condition` appends with focus in the value input.
- Operators: `equals`, `contains`, `starts with`, `ends with`, `matches`. Matching is case-insensitive;
  a muted line under the segmented control says so.

**Fields**
- One row per field: `key` (mono input) · type shown as muted `string` · `×`. Declaration order is the
  document's key order and is shown by the row order.
- `Add field` appends a focused row. Valid keys: `[a-z][a-z0-9_]*`; duplicates and invalid keys get
  inline errors (`Use lowercase letters, digits and underscores`, `That key already exists`).
- Adding a field while templates exist → `ConfirmDialog`: `Add “currency” to this parser? Both templates
  cannot run until it is mapped, and matching mail will be recorded as failed extractions meanwhile.`
- Removing a mapped field → confirm: `Remove “merchant”? The slot is deleted from both templates.`
- Zero fields → `Declare at least one field. A parser's document is built from these keys.`

**Templates**
- One card per template: name · `maps 4 fields` · `matched 12 times · last 2 Nov 12:04`; actions
  `Edit`, `⋯` (`Duplicate`, `Delete`). An incomplete template shows `Doesn't map: merchant, posted_on`
  in `--warn` and an `Finish mapping` action instead of `Edit`.
- `Teach template` (solid) opens `EmailPickerModal`, then navigates to the teach screen with the chosen
  message.
- Zero templates → `This parser will not run until it has one template.` + `Teach template`.
- Deleting a template with matches keeps the match records (they keep the stored document) and says so.

**Delivery**
- `Notifier` select (same control as Details), plus `New notifier` link.
- `Payload` — `AppCodeEditor`, mono 12.5px, 14 rows, placeholders emphasised in `--accent`. Under it a
  chip row of available placeholders (`{{message.id}}`, `{{message.subject}}`, `{{data}}`,
  `{{data.<field>}}` for each declared field); clicking a chip inserts at the caret. A short help line:
  `A placeholder alone inside quotes injects a JSON string; {{data}} injects the whole object.`
- Validation on blur and on save: `Payload is not valid JSON (line 4, column 3)`;
  `Unknown placeholder {{data.ammount}}`; `A payload cannot be empty`.
- `Preview with a real match` (quiet) opens `PayloadPreviewModal` and picks the newest delivered match of
  this parser; if none exists, the picker lists recent messages instead.
- `Reset to default` (quiet) is confirmed and restores the default for the selected notifier's kind.

**Save and Preview**
- `Save` submits every tab at once. Server `400` responses map to the offending tab, focus moves to the
  first invalid control, and the tab gets the warn dot. Success → `Saved` toast, `UNSAVED` clears.
- `Preview` (header) runs `POST /api/parsers/{id}/preview` against the newest matching message and opens
  a read-only sheet: conditions result, per-template outcome, document, rendered payload. It never
  writes.

### 4.6 `/parsers/:id/templates/:tid` — teach template

Two panes, 60/40, stacked below 1024px. Route also accepts `?message=<id>` for a new template.

**Left — the message**
- Header: `FROM` / `SUBJECT` / `RECEIVED` as labelled facts; addresses in mono.
- Body: selectable text, Plex Sans 14/1.7, max 72ch, on `--page-sunk`, `white-space: pre-wrap`.
- Mapped selections get a tinted background and a small mono label with the field key at the end.
  Hovering a label highlights the right-pane row and vice versa.
- Loading: `Fetching the message body…`. Failure (stale UID or fetch error):
  `This message is no longer on the server` + `Pick another message` + the server's reason.

**Selection → mapping**
- On mouse-up or `Shift+Arrow` release with a non-empty selection, `MapFieldPopover` opens beside the
  selection listing unmapped fields, then `New field…`.
- Selecting `New field…` reveals an inline key input; Enter creates the field on the parser and maps it.
- Two selections may not overlap: an overlapping pick shows `Overlaps “amount”` and assigns nothing.
- Mapping out of document order is allowed; the template is assembled from the mapped ranges sorted by
  position, with the text between them as anchors. The user never sees or writes anchors.
- Removing a mapping: click its label → `Unmap`, or `×` in the right-pane row.
- No undo stack. `Clear all mappings` (quiet, confirmed) is the reset.

**Right — the template**
- `Name` (required, unique per parser, default `Template 3`).
- Field checklist: one row per declared field — key, type as muted `string`, captured value in mono or
  `—`, and a `pending` note when unmapped.
- Buttons: `Preview` (outline) and `Save` (solid, disabled until every field is mapped and the name is
  valid, with the reason written next to it: `2 fields still pending`).
- `Preview` shows per-field captures and flags any empty capture before saving.
- Sticky footer on mobile with the same two buttons and the pending count.

**Keyboard** — `Mod+Enter` saves; `Esc` closes the popover or the picker, not the page.

### 4.7 `/matches` — match list

Header: `Matches`, subtitle `4 matched today · 1 failed`, action `Refresh` (quiet).

Filters (URL state: `status`, `parser`, `q`, `from`, `to`, `page`):

```
[ All ][ Matched ][ Failed ]     [ Search subject or sender ]     [ Parser ▾ ]  [ 7d ▾ ]
```

| Column | Content |
| --- | --- |
| Time | mono, `12:04` |
| Subject | truncated, full value in the detail |
| From | mono, truncated |
| Parser | name, truncated |
| Status | stamp: `DELIVERED` ok · `FAILED EXTRACTION` fail · `RETRYING` warn · `FAILED DELIVERY` fail · `TIED` warn |

- Row click → detail. No inline actions: a match is read, not edited.
- Page size 25; `AppPager` in the footer. Filters reset `page`.
- Search debounces 250ms. `Clear filters` appears only when a filter is active.
- Loading: five skeleton rows. Filtered empty: `No matches for these filters` + `Clear filters`. Never
  empty: `No matches yet` + `A parser produces a match when mail arrives.` + `Open parsers`.
- No auto-refresh; `Refresh` is explicit, and the subtitle's `last updated 12s ago` tells the truth.

### 4.8 `/matches/:id` — match detail

Back link `‹ Matches`. Title is the message subject, truncated to two lines. A stamp row under it:
status, plus `TIED` when applicable, plus the parser name as a link.

**Left — the document** (`AppJson`, mono 12.5, `--page-sunk`, copy button)
- Above: `Template IDFC v2 · delivered 12:04 · attempt 1`.
- When tied: a warn line `2 templates matched this message. The newest was delivered.` with `Compare`
  opening a sheet that shows both documents side by side with their template names.
- `FAILED_EXTRACTION`: the card instead lists per-template diagnostics — template name, the failing
  field, and the anchor excerpt — plus `Teach a template from this email` (solid), which opens the teach
  screen for this message.

**Right — delivery**
- Target: name, kind, endpoint in mono.
- Attempts timeline: `12:04 · 200 · 128ms`, `12:04 · 500 · 1m retry`, `12:09 · 200 · 96ms`. Failed
  attempts show the first line of the response body, in mono, truncated.
- `Retry delivery` (outline) when `FAILED_DELIVERY`; disabled with `Waiting for the next attempt at
  12:19` while `RETRYING`.
- `message.id` in mono with a copy button, labelled `Idempotency key`.

**Envelope card** — from/to/cc, received, mailbox; `Open the email` → `/mail/:id`. A note: `Bodies are
never stored; opening this fetches it again.`

Not found → `This match no longer exists` + `‹ Matches`.

### 4.9 `/mail` — stored envelopes

Header: `Mail`, subtitle `Envelopes only — bodies are fetched when you open them.`, action `Poll all`.

Filters: mailbox select, search, date range (plus `Filters` sheet under 768px).

| Column | Content |
| --- | --- |
| Received | mono |
| From | mono, truncated |
| Subject | truncated |
| Mailbox | label |
| Matches | `2` when matches exist, `—` otherwise |

Row → `/mail/:id`. `⋯` on the row: `Teach a template`, `Open body`. Page size 25.

Empty: `Nothing stored yet` + `Mail appears here after the first poll.` + `Add a mailbox` (when none).

### 4.10 `/mail/:id` — message view

Envelope as a definition list (From, To, Cc, Received, Mailbox, UID), addresses in mono. Body below, text
only on `--page-sunk`, `pre-wrap`, 72ch, selectable but not editable.

- Actions: `Teach a template` (solid, opens the parser picker then the teach screen), `Open match`
  (quiet, only when a match exists), `Back to mail`.
- A muted line under the body: `Fetched live from the server · not stored`.
- Body failure: `This message is no longer on the server` + the server reason + `Back to mail`.

### 4.11 `/mailboxes`

Header: `Mailboxes`, subtitle `2 configured · 1 error`, action `Add mailbox` (solid).

One card per mailbox:
- Top: label + status stamp (`OK` mint, `ERROR` rose, `STALE` warn when the last poll is older than
  three intervals).
- Facts: host and username in mono; `every 5m · last poll 12s ago · 412 messages stored`.
- Actions: `Poll now` (quiet; becomes `Polling…`, disabled, and the result appears as an inline line:
  `Polled 3 new messages` or a rose line with the IMAP error), `Test` (quiet, inline result), `⋯`
  (`Edit`, `Delete`).
- Delete confirm names the counts: `Delete “HDFC primary”? 412 stored messages and 96 matches are
  deleted too.`

Empty: `No mailboxes yet` + `Envelo reads mail over IMAP. It never sends, moves or deletes anything.` +
solid `Add mailbox`.

### 4.12 `/notifiers`

Header: `Notifiers`, subtitle `2 configured`, action `Add notifier` (solid). A table:

| Name | Kind stamp `NTFY` / `WEBHOOK` | Endpoint (mono, truncated) | Enabled | Actions |

- `Send test` (quiet) expands an inline result row: `POST https://ntfy.sh/envelo → 200 in 128ms` or the
  failure with status and first line of the response. It stays until dismissed or another row is tested.
- `⋯`: `Edit`, `Delete`. Delete confirm: `Delete “IDFC card push”? Parsers using it must be pointed
  somewhere else before they can deliver.`
- Empty: `No notifiers yet` + `A notifier is where a parser sends its JSON.` + solid `Add notifier`.

### 4.13 `/settings`

Three folios, no tabs.

- **Account** — `Username` (read-only, mono), `Password` with `Change password` (outline) opening the
  modal. A line: `Signing out everywhere else happens when you change the password.`
- **Retention** — `Delete messages and matches older than [ 30 ] days` with `Save` (solid, enabled only
  when changed). Help: `Bodies are never stored. This bounds the envelope and match history; delivered
  documents older than this disappear with their matches.` Range 1–3650.
- **About** — version, build time, schema version, instance URL with copy, and a line:
  `Envelo reads IMAP mail only. It never sends, moves, flags or deletes anything in a mailbox.`

---

## 5. Overlays

Seven, no more. Modals for create/edit (max 560px unless noted), pages for detail, popovers for inline
choice.

### 5.1 `MailboxFormModal`

- Tabs: `Connection · Folders · Schedule`; the modal title is `Add mailbox` or `Edit mailbox`.
- **Connection** — label (required), host (required, trimmed), port (1–65535, default 993), TLS
  (`implicit` default, `STARTTLS`, `none` with a warn line), username (required), password (required on
  create; on edit blank means unchanged, placeholder `••••••2483`).
- **Folders** — chips for the folder list, default `INBOX`; an input adds one; removing the last chip is
  rejected with `Keep at least one folder`.
- **Schedule** — interval in minutes (1–1440, default 5) with the sentence `Polls every 5 minutes while
  enabled.`; `Enabled` switch.
- Footer: `Test connection` (quiet, left) · `Cancel` · `Save` (solid). Test shows its result inline above
  the footer, never in a toast, and never blocks saving — a broken mailbox may be saved disabled.
- Validation is inline per field after first blur; `Save` is enabled whenever the required fields are
  non-empty so a save is never a mystery.

### 5.2 `NotifierFormModal`

- `Kind` segmented (`ntfy` / `webhook`) first; switching resets endpoint fields with no confirmation.
- **ntfy** — name, server URL (default `https://ntfy.sh`), topic (required, `[A-Za-z0-9_-]`), token
  (optional; stored encrypted).
- **webhook** — name, URL (required, http/https), token (optional, sent as `Authorization: Bearer …`).
- Footer: `Send test` · `Cancel` · `Save`. Token fields never echo a stored value; on edit they show
  `Replace token` and a last-four hint.

### 5.3 `EmailPickerModal` (720px)

- Title `Choose a message to teach from`. Search input (subject/from), list of stored envelopes: received
  (mono), from (mono), subject. Single select; `Continue` (solid) disabled until a row is chosen.
- Empty: `No messages stored` + `Polling stores envelopes; bodies stay on the server.` + `Poll now`.
- Footer: `Cancel` · `Continue`.

### 5.4 `MapFieldPopover` (220px)

- Opens beside the selection. Lists unmapped fields (`key` mono) then `New field…`.
- `New field…` expands to a key input; Enter creates and maps; Esc collapses back to the list.
- If every field is mapped: `Every field is mapped` (muted) and `Unmap one to remap`.
- Arrow keys move, Enter selects, Esc closes without mapping.

### 5.5 `ConfirmDialog` (440px)

- Title is the question (`Delete “IDFC card spend”?`), body is one sentence with the consequence and the
  counts, then `Cancel` · `<verb>`.
- Destructive action uses the danger variant and is **not** focused by default; `Cancel` is. Esc
  cancels. Enter activates the focused button only.

### 5.6 `PayloadPreviewModal` (720px)

- Left: the rendered payload (`AppJson`), `Copy`.
- Right: resolved placeholders as a list — `{{data.amount}}` → `"569.00"` — and, when something failed,
  a rose band naming the unresolved placeholder instead of a document.
- Footer: `Close` only. Read-only.

### 5.7 `ChangePasswordModal`

- Fields: current password, new password (≥12), confirm. Inline errors per field.
- On success: closes, `Saved` toast, and a note in the Account folio: `Other sessions were signed out.`
- Wrong current password → inline `That password is not correct`; the modal stays open and keeps the
  username field disabled.

---

## 6. Components

Every component lives in `frontend/src/components/ui/` and is the only place its markup exists.

| Component | Anatomy | Variants / sizes | States | Notes |
| --- | --- | --- | --- | --- |
| `AppShell` | rail + page column; mobile bar + `More` sheet | desktop / icon rail / mobile | route active | Rail never scrolls; skip link is its first child |
| `AppPageHeader` | eyebrow, title, subtitle, actions slot | `withActions`, `compact` | — | One per view; title is the only `<h1>` |
| `AppFolio` | head (title + actions), body, footer | `plain` (no head) | — | The only card; nested cards are a bug |
| `AppTable` | tracked head, rows, optional empty slot, footer slot | dense (32px) only in Terminal-like contexts — not used in V1 | loading / empty / error / content | Real `<table>`, `<th scope>`; mono columns right-aligned |
| `AppButton` | label, optional leading icon | solid, outline, quiet, danger, icon; 34px / 28px (`sm`) | hover, focus, active, disabled, loading (`Polling…`) | Pill at every size; one solid per view; loading keeps width |
| `AppField` | label, control, help, error | inline / stacked | default, focus, invalid, disabled | Order is fixed: label, control, help, error |
| `AppInput` | daisyUI `input` + tokens | text, password, number, search | as field | `autocomplete` always set for credentials |
| `AppTextarea` | daisyUI `textarea` + tokens | 4/8/14 rows | as field | Used for payload? no — `AppCodeEditor` |
| `AppSelect` | button + `AppMenu` popover | single | open, empty | Never a native `<select>`; keyboard per APG combobox |
| `AppSwitch` | track + thumb + optional label | sm / md | on, off, disabled, pending | `role="switch"`, `aria-checked`; label is the accessible name |
| `AppCheckbox` | box + label + optional mono hint | — | checked, indeterminate, disabled | Used for mailbox selection |
| `AppTabs` | tablist + panels | underline | active, hover, focus, dirty dot, error dot | Arrow keys, `Home`/`End`; `aria-controls` |
| `AppSegmented` | joined buttons | 2–3 options | active | `role="radiogroup"`; used for ALL/ANY and status filters |
| `AppStamp` | mono caps in a tinted box | ok, warn, fail, mute, tie | — | Word always present; never colour alone |
| `AppJson` | `<pre>` of pretty JSON + copy | 12.5px | empty | Keys `--ink-mute`, values `--ink`; no syntax rainbow; `aria-label` |
| `AppCodeEditor` | mono textarea + line count + validation slot | 8–20 rows | focused, invalid | Placeholder emphasis via a same-metrics overlay; caret preserved |
| `AppEmpty` | one sentence + optional action | inline / page | — | Never an image; one sentence only |
| `AppErrorBand` | icon, message, code, action | page / inline | — | `role="alert"`; the only place an error persists |
| `AppSkeleton` | static blocks | text, row, card | — | No shimmer; `aria-busy` on the container |
| `AppPager` | `‹ Prev · Page n of m · Next ›` | — | disabled ends | No counts, no numbers strip |
| `AppModal` | scrim, panel, head, body, footer | 440 / 560 / 720 | entering, open, closing | Focus trap, Esc, restore focus |
| `AppPopover` | anchored panel | — | open | Closes on Esc, click-away, never on scroll |
| `AppConfirm` | wraps `AppModal` + `ConfirmDialog` layout | — | — | Cancel focused by default |
| `AppToaster` | stack of messages | — | — | Only `Copied` / `Saved`; `role="status"` |
| `AppMenu` | button + listbox | — | open | APG menu keyboard; used by `⋯` and selects |
| `AppStat` | label, mono figure, note | — | — | The band on Overview |
| `AppChip` | pill with optional `×` | field, folder, filter, placeholder | removable | Placeholder chips insert at the caret |
| `AppCopyButton` | icon + `Copied` toast | — | — | `aria-label` names what is copied |
| `AppIcon` | lucide, currentColor | 14 / 16 / 20 | — | One stroke weight; decorative icons `aria-hidden` |

**Composites** (`components/`): `ParserRow`, `ConditionRow`, `FieldRow`, `TemplateCard`, `MatchRow`,
`MatchDocument`, `DeliveryAttempts`, `EnvelopeFacts`, `BodyViewer`, `FieldChecklist`, `PayloadEditor`,
`NeedsAttentionList`.

**Rules that apply to all components** — no local colour; no raw hex; no page-local `.btn`/`.input`
markup; a component that needs a new state gets it here, not as an inline class on one page.

---

## 7. Flows

### 7.1 First run

`/setup` → create account → `/` with the not-configured folio → `Add mailbox` (test connection, save) →
`Teach template` from the parser editor's empty state → pick a message → map fields → save → the parser
turns `OK`. The user is never sent to a wizard; each step is the next obvious action on the page.

### 7.2 A new bank email arrives

Poll stores the envelope → conditions pass → body fetched → the newest complete template extracts →
match `PENDING_DELIVERY` → payload rendered → sent → `DELIVERED`. The Overview's recent list and the
Matches row update on the next manual refresh; the match detail is the deep view.

### 7.3 Repairing a broken extraction

The bank rewords. Matches show `FAILED EXTRACTION` → Overview lists it under attention → the user opens
one → the diagnostics name the failing field and anchor → `Teach a template from this email` → the body
is fetched, the previous template is offered as a starting draft (`Open a copy of IDFC v1`) → map →
save → the next message matches the new template. Older failures stay recorded and are not re-run (V1).

### 7.4 Debugging a failed delivery

Match detail shows `FAILED DELIVERY` and the response line → the target is wrong or the token expired →
`Notifiers → Send test` shows the real status → fix and save → `Retry delivery` → the same `message.id`
is sent again, so a consumer that dedupes does not double-post.

---

## 8. Copy inventory

| Where | Empty | Error |
| --- | --- | --- |
| Overview | `Nothing needs attention.` | `Could not load the overview` + `Retry` |
| Parsers | `No parsers yet` | `Could not load parsers` |
| Parser editor | per tab, §4.5 | mapped to the tab |
| Templates | `This parser will not run until it has one template.` | `Doesn't map: …` |
| Matches | `No matches yet` / `No matches for these filters` | `Could not load matches` |
| Match detail | — | `This match no longer exists` |
| Mail | `Nothing stored yet` | `Could not load mail` |
| Message view | — | `This message is no longer on the server` |
| Mailboxes | `No mailboxes yet` | `Mailbox refused the login (IMAP auth failed)` |
| Notifiers | `No notifiers yet` | `Webhook returned 401` |
| Settings | — | `Could not save settings` |
| Teach | — | `This message is no longer on the server` |

No string in the product contains `Oops`, `Success!`, `Error!`, `Something went wrong`, or an
exclamation mark.

---

## 9. Accessibility per screen

Applies to every route, checked before a screen is called done:

- Keyboard reachable end to end: rail → header → content → footer, with the accent focus ring visible.
- One `<h1>` per page; headings do not skip levels.
- Tables are real tables with `<th scope>`; the status column's stamp text is read, not just its colour.
- Async results announce politely: poll result, test result, save, retry — `role="status"`.
- Errors are `role="alert"` and are reachable from the control that produced them.
- Overlays trap focus, Esc closes, focus returns to the trigger.
- Text contrast ≥ 4.5:1 in both themes; nothing relies on `--ink-mute` for information.
- Motion respects `prefers-reduced-motion`.
- The teach screen is operable with keyboard only: `Shift+Arrow` selects, the popover is arrow-navigable,
  and the mapping is announced (`amount mapped to 569.00`).

---

## 10. Deliberately absent in V1

No command palette, no charts, no drag-and-drop reordering of fields, no bulk actions on matches, no
inline editing of a document, no wizard, no theme toggle, no notification centre, no keyboard shortcut
sheet, no drawer for match detail (it is a page), no re-run of historical matches, no body search.
