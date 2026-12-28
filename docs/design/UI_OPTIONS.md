# UI options and screen design — Envelo

Status: **selected — direction A, Nocturne.** `frontend/UI_STANDARDS.md` governs the tokens; this file
governs the screens at summary level, and [UX_SPEC.md](UX_SPEC.md) is the binding behaviour contract for
every page, overlay and component. Nothing here is implemented yet. Open `docs/design/options.html` in
a browser to see the three skins side by side.

## What is already decided

Fixed by the spec and `AGENTS.md`, and not part of the choice below:

- Vue 3 + Vite + TypeScript + Tailwind v4 + daisyUI v5. daisyUI classes are the base of every
  interactive primitive; the tokens are the design.
- One accent for interaction; colour never the only signal; every async surface has loading, empty,
  error and content states.
- Machine strings (addresses, ids, UIDs, timestamps, counts, JSON) in mono; prose in the UI face;
  page titles in the display face.
- Verified in a browser at 1440 and 390 with screenshots before a screen is called done.
- `frontend/UI_STANDARDS.md` is rewritten to whichever direction you pick. It currently contains
  direction A.

The **structure** below is independent of the skin. Pick the skin, keep the structure.

---

## The three directions

### A — Nocturne (dark-first, control room)

Inherits the system already used by `../financer` and, in spirit, `../stock-predictor`. Cool canvas, one
elevated card, hairline rules, sky accent, serif titles, mono data.

| Token    | Dark (default) | Light     |
| -------- | -------------- | --------- |
| canvas   | `#080b10`      | `#f4f6fa` |
| card     | `#111823`      | `#ffffff` |
| sunk     | `#0d141d`      | `#eef1f7` |
| ink      | `#e9eef6`      | `#0f1620` |
| ink-soft | `#a9b6c7`      | `#46536b` |
| ink-mute | `#8b99ab`      | `#6b7891` |
| accent   | `#7dd3fc`      | `#0369a1` |
| ok       | `#4ade80`      | `#047857` |
| fail     | `#fb7185`      | `#be123c` |
| warn     | `#fbbf24`      | `#b45309` |

- **Type:** Newsreader (titles, hero figure) · IBM Plex Sans (UI) · Plex Mono (values).
- **Shape:** cards 14px, controls 8px, overlays 18px, buttons 999px, stamps 4px. Row height 40px.
- **Depth:** hairline + surface shift. One soft glow top-right on the page. No card shadows in dark.
- **Optimises:** continuity with the other repos, a quiet monitoring surface you leave open all day,
  strong hierarchy between "the number" and "the rows".
- **Weak at:** daylight rooms and print; a dark UI is harder to skim when projected.
- **Cost:** zero — it is already written into `UI_STANDARDS.md`.

### B — Paper (light-first, desk diary)

Stock-predictor's paper-and-ink language, tuned for an email product: mail is letters, so the surface
is warm and the structure is ruled rather than glow-lit.

| Token    | Light (default) | Dark      |
| -------- | --------------- | --------- |
| canvas   | `#f5f2ea`       | `#1c1f22` |
| card     | `#fffdf8`       | `#24282c` |
| sunk     | `#ece7dc`       | `#1a1d20` |
| ink      | `#1b2430`       | `#ece7dc` |
| ink-soft | `#46536b`       | `#b9c1ca` |
| ink-mute | `#6f7a8a`       | `#8d97a3` |
| accent   | `#0f6b6b`       | `#5fb3b3` |
| ok       | `#2f7d4f`       | `#7ec98f` |
| fail     | `#a8323c`       | `#e8898f` |
| warn     | `#96650f`       | `#d9a94a` |

- **Type:** Newsreader · IBM Plex Sans · Plex Mono. Same three faces, warmer ink.
- **Shape:** cards 10px, controls 6px, overlays 14px, buttons 999px, stamps 3px. Row height 44px.
- **Depth:** ruled paper — a 1px rule under every row, no elevation at all except overlays.
- **Optimises:** daylight use, screenshots and docs, a friendlier first impression, and the
  "one email, one row" reading that matches the domain.
- **Weak at:** feeling less like a monitoring tool; warm canvas can clash with the rose/amber status
  colours if they are not tuned.
- **Cost:** the same components, different token values — a day of tuning, not a rewrite.

### C — Terminal (dense, mono-forward)

For someone who reads a pipeline like a log: near-black canvas, cyan accent, mono labels, 32px rows,
almost no rounding.

| Token    | Value     |
| -------- | --------- |
| canvas   | `#0a0c0d` |
| card     | `#101415` |
| sunk     | `#0c0f10` |
| ink      | `#d8dee3` |
| ink-soft | `#93a1ad` |
| ink-mute | `#66727c` |
| accent   | `#56d4dd` |
| ok       | `#7ee787` |
| fail     | `#ff7b72` |
| warn     | `#e3b341` |

- **Type:** IBM Plex Mono for labels and values, Plex Sans 600 for titles. **No serif.**
- **Shape:** 3px everywhere. Row height 32px. Tables borderless with hairline separators.
- **Depth:** flat. Panels are 1px boxes, never cards.
- **Optimises:** volume — 40 matches on one screen, every value aligned, no decorative space.
- **Weak at:** long sessions, accessibility at small sizes (mono at 13px is dense), and it reads as
  "for developers only" to anyone else.
- **Cost:** loses the serif title layer that makes the family feel like the other two apps.

### Side by side

|               | A — Nocturne                          | B — Paper                        | C — Terminal           |
| ------------- | ------------------------------------- | -------------------------------- | ---------------------- |
| Default theme | dark                                  | light                            | dark                   |
| Accent        | sky                                   | teal                             | cyan                   |
| Page titles   | Newsreader                            | Newsreader                       | Plex Sans              |
| Row height    | 40                                    | 44                               | 32                     |
| Card radius   | 14                                    | 10                               | 3                      |
| Density       | medium                                | roomy                            | dense                  |
| Reads as      | control room                          | desk diary                       | log viewer             |
| Best for      | all-day monitoring, family continuity | daylight, docs, first impression | power users, many rows |
| Family fit    | highest                               | medium                           | low                    |

**My recommendation: A**, because it keeps the three projects visually related and the product is
something you leave open rather than visit. If you want the tool to feel like correspondence rather
than telemetry, choose B.

---

## Information architecture

Fixed for all skins. Desktop: a 244px rail, page content fluid with 32px padding. Mobile (<768): a
bottom bar of five destinations, the rest under `More`.

| Route                         | Page           | Job                                               |
| ----------------------------- | -------------- | ------------------------------------------------- |
| `/setup`                      | Setup          | first run: create the operator account            |
| `/login`                      | Login          | sign in                                           |
| `/`                           | Overview       | "is anything wrong right now?"                    |
| `/parsers`                    | Parsers        | the list of parsers and their health              |
| `/parsers/:id`                | Parser editor  | conditions, fields, templates, delivery           |
| `/parsers/:id/templates/:tid` | Teach template | select text in a real email, map to fields        |
| `/matches`                    | Matches        | what has been extracted and delivered             |
| `/matches/:id`                | Match detail   | the exact document + delivery attempts            |
| `/mail`                       | Mail           | stored envelopes; browse and open a body          |
| `/mail/:id`                   | Message view   | live body, actions: teach template, create parser |
| `/mailboxes`                  | Mailboxes      | IMAP accounts, poll now, health                   |
| `/notifiers`                  | Notifiers      | ntfy/webhook targets, send test                   |
| `/settings`                   | Settings       | account, retention, about                         |

Rail order: Overview · Parsers · Matches · Mail — then Mailboxes · Notifiers · Settings.
A page joins a group; nothing is appended to the end of the rail.

---

## Pages

### 1. Setup (`/setup`)

Centred column, 380px, no rail. Wordmark, "Create your operator account", username, password, confirm,
one solid button. Inline rules under each field, not a toast. A 409 from the API becomes an error band:
"An account already exists — sign in instead."

### 2. Login (`/login`)

Same shell. Username, password, "Sign in". 401 → "Incorrect username or password" (never which one).
429 → "Too many attempts — try again in a minute." A link to Setup only when the API says setup is
still open.

### 3. Overview (`/`)

```
┌──────────────────────────────────────────────────────────────────────┐
│ PIPELINE                                   last poll 12s ago  [Poll] │
│ Today                                                                │
│ 12 matched                                                           │
│ ──────────────────────────────────────────────────────────────────── │
│ Rules active 3 │ Failed 24h 1 │ Mailboxes 2/2 │ Ties 1               │
├──────────────────────────────────────────────────────────────────────┤
│ Needs attention                                                      │
│ ⚠ Delivery failed · IDFC card spend → webhook (401)      [Retry]     │
│ ⚠ 2 messages matched two templates                       [Review]    │
├──────────────────────────────────────────────────────────────────────┤
│ Recent matches                                                       │
│ 12:04  INR 569.00 was spent…   IDFC card spend   DELIVERED           │
│ 11:02  Salary credited        HDFC salary        DELIVERED           │
└──────────────────────────────────────────────────────────────────────┘
```

The hero figure is today's match count in the display face. "Needs attention" is empty when nothing is
wrong — it collapses to one muted line, not an empty card. Not-configured state: a single folio with
"Add your first mailbox" and the solid button.

### 4. Parsers (`/parsers`)

```
PARSERS                                            [New parser]
┌──────────────────────────────────────────────────────────────────────┐
│ IDFC card spend      from ends with @idfcfirstbank.com   4 fields    │
│                      2 templates · 1 tie        ntfy · 2m ago   [on] │
├──────────────────────────────────────────────────────────────────────┤
│ HDFC salary          from equals alerts@hdfcbank…        3 fields    │
│                      INCOMPLETE — 1 field unmapped          [on]     │
└──────────────────────────────────────────────────────────────────────┘
```

Each row: name, condition summary in words, field count, template count with a tie stamp when recent,
notifier name, last match, enabled switch, `⋯` menu (Duplicate · Disable · Delete). `INCOMPLETE` is a
warning stamp, not an error. Row click opens the editor.

### 5. Parser editor (`/parsers/:id`)

Sticky header: breadcrumb, name, state stamp, enabled switch, `Preview` (quiet) and `Save` (solid).
Five tabs; the tab label carries a dot when that tab has an unsaved change or a validation error.

```
DETAILS │ CONDITIONS │ FIELDS │ TEMPLATES │ DELIVERY
```

- **Details** — name; mailboxes as a checkbox list (label, host in mono, health stamp); notifier select
  showing kind and endpoint in mono.
- **Conditions** — `ALL / ANY` segmented control, then one row per condition: field select · operator
  select · value input · remove. `Add condition` is a quiet full-width row. Below, the live sentence:
  _"Matches when from ends with @idfcfirstbank.com AND subject contains transaction."_
- **Fields** — one row per field: key (mono, editable), type shown as muted `string`, remove. `Add
field` appends a row with focus in the key input. Adding or removing while templates exist raises the
  confirm dialog explaining exactly what breaks.
- **Templates** — one folio per template: name, "maps 4 fields", last matched, match count, actions
  (Edit · Duplicate · Delete). `Teach template` is the solid button and opens the email picker.
- **Delivery** — notifier select, then the payload editor: a monospace textarea on the sunk surface,
  `{{…}}` placeholders highlighted in the accent, validation under it, and a quiet `Preview with a real
match` that opens the payload preview. `Reset to default` is quiet and confirmed.

Unsaved state is a `UNSAVED` stamp beside the title and a sticky footer bar with `Discard` / `Save`.
Navigating away with unsaved changes raises the confirm dialog.

### 6. Teach template (`/parsers/:id/templates/:tid`)

Two panes, 60/40 on desktop, stacked on mobile.

```
┌────────────────────────────────────────────┬─────────────────────────┐
│ FROM  alerts@idfcfirstbank.com             │ TEMPLATE                │
│ SUBJ  Transaction alert                    │ [ IDFC v2            ]  │
├────────────────────────────────────────────┼─────────────────────────┤
│ Your transaction was successful!           │ FIELDS                  │
│                                            │ ✓ amount      "569.00"  │
│ INR 569.00 was spent using your IDFC        │ ✓ card_last4  "2483"    │
│ FIRST Bank Credit Card ending XX2483 at     │ ○ merchant    —         │
│ FRESHTOHOME FOODS PRIV on 29 NOV 2026       │ ○ posted_on   —         │
│ at 11:14 AM.                                │                         │
│                                            │ [Preview]     [Save]    │
└────────────────────────────────────────────┴─────────────────────────┘
```

- Body is selectable prose (Plex Sans 14/1.6) on the sunk surface, with the anchors shown as faint
  chrome once mapped. Selection on mouse-up opens a popover listing the unmapped fields plus
  `New field…`.
- The right pane is the checklist: mapped fields show the exact captured string in mono; unmapped show
  an em dash and a muted "pending". `Save` stays disabled until none are pending, with the reason
  written next to it, not in a tooltip.
- `Preview` runs the draft against this message and shows per-field captures plus any empty-capture
  warning before saving.
- Body fetch failure (stale UID): error band "This message is no longer on the server" with a `Pick
another message` action.

### 7. Matches (`/matches`)

|         |                                                                          |
| ------- | ------------------------------------------------------------------------ |
| Header  | title, "4 today · 1 failed"                                              |
| Filters | `ALL / MATCHED / FAILED` segmented · search · parser select · date range |

Rows: time (mono), subject (truncated with the full value in the detail page), from (mono truncated),
parser, template name, status stamp (`DELIVERED`, `FAILED_EXTRACTION`, `RETRYING`, `FAILED_DELIVERY`)
plus a `TIED` stamp when more than one template completed. Footer: `AppPager`. Empty: "No matches yet —
a parser fires when mail arrives."

### 8. Match detail (`/matches/:id`)

Two columns on desktop, stacked on mobile.

- **Left — the document.** `AppJson`, mono 13px on sunk, `Copy` action, plus a line above it: "template
  IDFC v2 · 2 templates also matched this message" with the tie explanation and a `Compare documents`
  action.
- **Right — delivery.** Target name and kind, endpoint in mono, a timeline of attempts (time, status
  code, first line of the response), and `Retry delivery` when failed.
- **Footer — the envelope.** from/to/cc/subject/received at, and `Open the email` which fetches the body
  and opens Message view.

### 9. Mail (`/mail`)

Stored envelopes only, and it says so: a muted line "Bodies are fetched from the server when you open
them; nothing is stored."

Columns: received (mono), from (mono, truncated), subject, mailbox, and a `MATCHED` marker when a match
row exists. Filters: mailbox, parser, search, date range. `Poll now` in the page head. Row click →
Message view; `⋯` → `Teach a template`, `Open body`.

### 10. Message view (`/mail/:id`)

Envelope header (labelled facts, addresses in mono), then the body rendered as text on the sunk surface
with a loading sentence while it is fetched. Actions: `Teach a template` (solid, opens the picker of
parsers) and `Open match` when one exists. HTML in the body is never rendered.

### 11. Mailboxes (`/mailboxes`)

One folio per mailbox: label, host and user in mono, poll interval, last poll, status stamp (`OK`,
`ERROR`, `STALE`), enabled switch; actions `Poll now`, `Test`, `Edit`, `Delete`. `Add mailbox` is the
solid button. A mailbox error shows the server's message text under the row, with `Test` beside it.

### 12. Notifiers (`/notifiers`)

One row per notifier: name, `NTFY` or `WEBHOOK` stamp, endpoint in mono (truncated), enabled switch;
actions `Send test`, `Edit`, `Delete`. The test result appears inline under the row — the real status
code and the first line of the response — never in a toast.

### 13. Settings (`/settings`)

Three folios, no tabs:

- **Account** — username (read-only), `Change password`.
- **Retention** — `Delete messages and matches older than [30] days.` with the sentence that this
  bounds the audit trail, and a quiet `Save`.
- **About** — version, build, schema version, the instance URL.

---

## Popups and overlays

Modals for create/edit forms (max 560px, Esc closes, focus returns to the trigger); pages for detail.
Consistency beats novelty here: seven overlays, no more.

| Overlay               | Trigger                                                             | Contents                                                                                                                          | Rules                                                                                                       |
| --------------------- | ------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| `MailboxFormModal`    | Add/Edit mailbox                                                    | Tabs: Connection (label, host, port, TLS select, username, password) · Folders (chips, add/remove) · Schedule (interval, enabled) | `Test connection` in the footer reports inline; Save stays enabled (a broken mailbox can be saved disabled) |
| `NotifierFormModal`   | Add/Edit notifier                                                   | Kind toggle first (`ntfy` / `webhook`), then endpoint fields, then token                                                          | Kind change resets the payload-independent fields; token shows last-four only                               |
| `EmailPickerModal`    | Teach template, Message → teach                                     | Search + list of stored envelopes (received, from, subject)                                                                       | Empty state offers `Poll now`                                                                               |
| `MapFieldPopover`     | Text selected in the body                                           | Unmapped fields, then `New field…`                                                                                                | Not a modal; closes on Esc or click-away, never on scroll                                                   |
| `ConfirmDialog`       | Delete anything, discard unsaved, add/remove a field with templates | One sentence naming the object and the consequence, then `Cancel` / verb                                                          | The verb is the action's own word (`Delete parser`), never `OK`                                             |
| `PayloadPreviewModal` | Parser → Delivery → Preview                                         | Rendered payload with a chosen match, and the injection notes (which placeholders resolved)                                       | Read-only; `Copy`                                                                                           |
| `ChangePasswordModal` | Settings → Account                                                  | Current, new, confirm                                                                                                             | Errors inline per field; on success, other sessions are revoked and it says so                              |

Not overlays: a failed test, a failed delivery, a stale UID, or an invalid payload. Those are error
bands or row-level text, because they need to survive a refresh.

Toasts are used for two things only: `Copied` and `Saved`.

---

## UI kit

`frontend/src/components/ui/`, one file per primitive, no page-local copies.

| Component                                                              | Variants / notes                                                                            |
| ---------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| `AppShell`                                                             | rail + page column; the rail never scrolls, only the page does; mobile bottom bar           |
| `AppPageHeader`                                                        | eyebrow, title, subtitle, actions slot                                                      |
| `AppFolio`                                                             | card: head (title + actions), body, footer; the only card                                   |
| `AppTable`                                                             | tracked head, row slot, empty slot, footer slot; mono columns right-aligned                 |
| `AppButton`                                                            | solid · outline · quiet · danger · icon; one solid per view; pill at every size             |
| `AppField`                                                             | label, control, help, error — in that order, always                                         |
| `AppInput` · `AppTextarea` · `AppSelect` · `AppSwitch` · `AppCheckbox` | daisyUI base + tokens                                                                       |
| `AppTabs`                                                              | roving focus, arrow keys, dot for dirty/error                                               |
| `AppSegmented`                                                         | `ALL / ANY`, `ALL / MATCHED / FAILED`                                                       |
| `AppStamp`                                                             | mono caps, tinted by meaning; `DELIVERED` `FAILED` `RETRYING` `TIED` `INCOMPLETE` `UNSAVED` |
| `AppJson`                                                              | pretty JSON on sunk, keys muted, `Copy`; the product's primary artifact                     |
| `AppCodeEditor`                                                        | mono textarea for the payload, `{{}}` emphasis, line count, validation slot                 |
| `AppEmpty`                                                             | one sentence + optional action                                                              |
| `AppErrorBand`                                                         | what failed, the status code, a retry action                                                |
| `AppSkeleton`                                                          | static sunk blocks, no shimmer                                                              |
| `AppPager`                                                             | `‹ Prev · Page n of m · Next ›`                                                             |
| `AppModal` · `AppPopover` · `AppToaster` · `AppConfirm`                | overlay primitives; one focus trap                                                          |
| `AppMenu`                                                              | the row `⋯` and selects; never a native `<select>`                                          |
| `AppStat`                                                              | label, mono figure, note                                                                    |
| `AppChip`                                                              | field chips, folder chips, filter chips                                                     |
| `AppCopyButton`                                                        | clipboard + `Copied` toast                                                                  |
| `AppIcon`                                                              | `lucide-vue-next`, one stroke weight, sizes from tokens                                     |

Composites (`components/`): `ParserRow`, `ConditionRow`, `FieldRow`, `TemplateCard`, `MatchRow`,
`DeliveryAttempt`, `MailboxCard`, `NotifierRow`, `PayloadEditor`, `BodyViewer`, `FieldChecklist`.

Charts: none in V1. There is no series worth a chart; the stats band carries the numbers as text.

---

## Decisions

1. **Skin: A — Nocturne.** Dark-first, sky accent, 40px rows, 14px cards. `frontend/UI_STANDARDS.md`
   already carries these tokens; it is now final rather than a draft.
2. **Match detail: a page** (`/matches/:id`), as designed — a document plus a delivery timeline does not
   fit a drawer, and the page is linkable from a webhook log or a message.
3. **Parser editor: five tabs**, as designed. Tabs keep a six-section form scannable; the sticky
   `UNSAVED` bar answers "did I save it" without a long scroll.

Both of 2 and 3 are cheap to revisit after the first screen exists; a drawer or a long page is a
layout change inside the same components.
