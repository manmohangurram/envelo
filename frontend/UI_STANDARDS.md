# UI Standards — Envelo Precision Signal (Stitch)

> Source of truth: the Stitch export (`envelo_design_system.md` + the `code.html` mockups).
> Every value below is taken from that export and asserted against it in a headless-browser probe
> (computed styles, 1440×900, light and dark). When this file and a mockup disagree, the mockup wins
> and this file is updated. `frontend/src/assets/main.css` carries the tokens; no other file names a
> raw colour.

## 1. Design in one page

**Aesthetic.** Precision utilitarianism — obsidian-slate dark surfaces by default (`#101414`),
mineral-paper light counterpart (`#F7FAF8`), petrol teal accent (`#80D5CB` dark / `#005C55` light).
Hierarchy comes from tonal surface tiers and 1px hairlines (`outline-variant`), never drop shadows.
Status is never colour alone: every stamp pairs a tinted container with a word and an icon.

**The one line to remember:** a title is set in Wix Madefor Display, every control and sentence is
set in Instrument Sans, and every machine string (email address, IMAP host, UID, timestamp,
duration, JSON) is set in Red Hat Mono with `tabular-nums`.

## 2. Typography

| Token                | Family              | Size / Line | Weight | Tracking | Tailwind class                          |
| -------------------- | ------------------- | ----------- | ------ | -------- | --------------------------------------- |
| `display-xl`         | Wix Madefor Display | 48 / 52 px  | 700    | -1 px    | `font-display text-display-xl`          |
| `display-xl-mobile`  | Wix Madefor Display | 32 / 36 px  | 700    | -0.5 px  | `font-display text-display-xl-mobile`   |
| `headline-lg`        | Wix Madefor Display | 28 / 34 px  | 600    | -0.4 px  | `font-headline text-headline-lg`        |
| `headline-lg-mobile` | Wix Madefor Display | 22 / 28 px  | 600    | -0.25 px | `font-headline text-headline-lg-mobile` |
| `headline-md`        | Wix Madefor Display | 20 / 26 px  | 600    | -0.2 px  | `font-headline text-headline-md`        |
| `title-md`           | Instrument Sans     | 16 / 22 px  | 600    | 0        | `font-title text-title-md`              |
| `body-md`            | Instrument Sans     | 14 / 21 px  | 400    | 0        | `font-body text-body-md`                |
| `body-sm`            | Instrument Sans     | 13 / 19 px  | 400    | 0        | `font-body text-body-sm`                |
| `label-md`           | Instrument Sans     | 12 / 16 px  | 600    | 0.6 px   | `font-label text-label-md uppercase`    |
| `label-sm`           | Instrument Sans     | 12 / 16 px  | 500    | 0.5 px   | `font-label text-label-sm uppercase`    |
| `mono-md`            | Red Hat Mono        | 13 / 20 px  | 400    | 0        | `font-mono text-mono-md`                |
| `mono-sm`            | Red Hat Mono        | 12 / 18 px  | 400    | 0        | `font-mono text-mono-sm`                |

Rules:

- **No text below 12px.** Labels are always uppercase with positive tracking.
- Page titles use mobile size under `lg`, desktop size from `lg`: `text-headline-lg-mobile lg:text-headline-lg`.
- Counts, timestamps and numeric table columns carry `tabular-nums`.
- Faces are self-hosted via `@fontsource/wix-madefor-display@500/600/700`,
  `@fontsource/instrument-sans@400/500/600/700`, `@fontsource/red-hat-mono@400/500/600`
  (imported in `main.ts`); icons are Material Symbols Outlined (`material-symbols/outlined.css`).
- Body default: Instrument Sans, 16px / 1.5, on `--light-surface` (light) or `--dark-surface` (dark).

## 3. Colour

Tokens are defined in `main.css` as `@theme static` variables and used as
`bg-light-* dark:bg-dark-*`, `text-…`, `border-…`. Both modes must be checked; dark is the default.

### Roles

| Role                      | Light                 | Dark                  |
| ------------------------- | --------------------- | --------------------- |
| primary / on-primary      | `#005C55` / `#FFFFFF` | `#80D5CB` / `#003733` |
| primary-container / on    | `#0F766E` / `#A3FAEF` | `#0F766E` / `#A3FAEF` |
| secondary / on-secondary  | `#466460` / `#FFFFFF` | `#ACCDC8` / `#173532` |
| secondary-container / on  | `#C5E6E1` / `#173532` | `#304E4B` / `#C8E9E4` |
| tertiary / on-tertiary    | `#7F4025` / `#FFFFFF` | `#FFB598` / `#552007` |
| tertiary-container / on   | `#9C573A` / `#FFE5DB` | `#9C573A` / `#FFE5DB` |
| success / on-success      | `#146C43` / `#FFFFFF` | `#6CD4A0` / `#00391F` |
| success-container / on    | `#D1F2E1` / `#0A4228` | `#0D4D30` / `#B9F6D6` |
| warning / on-warning      | `#8A5300` / `#FFFFFF` | `#F5B851` / `#422700` |
| warning-container / on    | `#FDE8C8` / `#573300` | `#5C3800` / `#FDE8C8` |
| error / on-error          | `#BA1A1A` / `#FFFFFF` | `#FFB4AB` / `#690005` |
| error-container / on      | `#FFDAD6` / `#93000A` | `#93000A` / `#FFDAD6` |
| surface / on-surface      | `#F7FAF8` / `#181C1C` | `#101414` / `#E0E3E1` |
| surface-container-lowest  | `#FFFFFF`             | `#0B0F0E`             |
| surface-container-low     | `#F1F4F3`             | `#181C1C`             |
| surface-container         | `#EBEFED`             | `#1C2020`             |
| surface-container-high    | `#E5E9E7`             | `#262B2A`             |
| surface-container-highest | `#E0E3E1`             | `#313635`             |
| outline / outline-variant | `#6E7977` / `#BDC9C6` | `#889391` / `#3E4947` |
| on-surface-variant        | `#3E4947`             | `#BDC9C6`             |
| surface-variant           | `#D9E5E2`             | `#3E4947`             |
| inverse-surface / on      | `#2D3130` / `#EEF1F0` | `#E0E3E1` / `#2D3130` |
| inverse-primary           | `#80D5CB`             | `#005C55`             |

### Usage

- **Canvas:** `surface`. **Cards / panels:** `surface-container-low` with `1px outline-variant` border.
  **Inputs and wells:** `surface-container-lowest` in both modes. **Modals / sheets:**
  `surface-container-high` over a `scrim` backdrop.
- **Text:** `on-surface` for primary, `on-surface-variant` for labels and supporting copy,
  `primary` for accent text, `error` for inline errors.
- **Status:** `success-container/on-success-container` (delivered/ok), `warning-container/on-warning-container`
  (retrying/pending), `error-container/on-error-container` (failing). Never colour alone — always a word.
- Every `on-<role>` pair must clear 4.5:1 WCAG AA in both modes.

## 4. Spacing & layout

Strict 4/8px rhythm: **4 · 8 · 16 · 24 · 32 · 48** (`gap-1/2/4/6/8/12`, `p-…`, `py-…`, `px-…`).
Named Stitch steps: `xs 4` · `sm 8` · `md 16` · `lg 24` · `xl 32` · `2xl 48`. Gutters: **16px** narrow,
**32px** wide (`px-4 lg:px-8`). Do not add named `--spacing-*` variables to `@theme` (they hijack
Tailwind's `max-w-md`, `gap-md`, etc.).

- **Desktop ≥ 1024px:** 224px persistent left rail + full-bleed working surface, 32px page gutters.
- **Narrow (390px):** rail collapses to a sticky top bar with a slide-over nav sheet, 16px gutters.
- **Tap targets:** minimum 44×44px; primary CTA and nav rows honour it.
- **Measure:** prose capped at `max-w-prose` (72ch); tables, JSON inspectors and teach views full width.
- **Auth pages (`.internal` and setup):** header / centred card / footer, no side content —
  `max-w-sm` (384px) card, `rounded-md`, `p-6 lg:p-8`, `gap-6`, `surface-container-low`.
  Setup reuses the sign-in shell exactly (the Stitch two-column setup mockup is superseded here).

## 5. Radii, borders & elevation

| Token          | Value  | Used for                                                |
| -------------- | ------ | ------------------------------------------------------- |
| `rounded-sm`   | 4px    | inline code tags, status stamps, checkboxes, brand mark |
| DEFAULT        | 6px    | inputs, buttons, banners, selects, textareas            |
| `rounded-md`   | 8px    | panels and cards                                        |
| `rounded-lg`   | 12px   | modal dialogs                                           |
| `rounded-full` | 9999px | status dots / single-letter indicators only             |

- **Tailwind's default `rounded` is 4px; Stitch's DEFAULT is 6px.** Use `rounded-[6px]` for the
  6px default, and `rounded-sm` / `rounded-md` / `rounded-lg` for 4/8/12 (mapped in `@theme`).
- Never pill-shaped buttons.
- Elevation is tonal + `1px` hairline (`border-light-outline-variant dark:border-dark-outline-variant`);
  no shadows on surfaces.

## 6. Motion

| Token           | Duration | Easing                          |
| --------------- | -------- | ------------------------------- |
| `state-change`  | 120ms    | ease-out (hover, focus, toggle) |
| `surface-enter` | 180ms    | cubic-bezier(0.2, 0, 0, 1)      |
| `surface-exit`  | 120ms    | cubic-bezier(0.3, 0, 1, 1)      |

Nothing loops, bounces or celebrates. All animations honour `prefers-reduced-motion`.

## 7. Components (exact specs)

**Buttons** — start from daisyUI `btn`; primary buttons add `border-0` (daisyUI adds a 1px border
Stitch does not have).

- _Primary:_ `min-h-[44px] px-4 py-2 rounded-[6px] border-0 bg-light-primary dark:bg-dark-primary
text-light-on-primary dark:text-dark-on-primary font-label text-label-md inline-flex items-center
justify-center gap-2 hover:opacity-90`, focus-visible `ring-2` primary with `ring-offset-2`
  offset `surface-container-low`, 120ms transitions.
- _Secondary / theme button:_ `min-h-[40px] px-4 rounded-[6px] border border-light-outline-variant
dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low
text-light-on-surface dark:text-dark-on-surface font-label text-label-sm uppercase gap-1`, icon 16px.
- _Danger:_ same geometry as primary, `bg-light-error dark:bg-dark-error` + `on-error`.
- One primary button per view.

**Inputs** — daisyUI `input` / `select` / `textarea` plus:
`w-full min-h-[44px] px-4 py-2 rounded-[6px] border border-light-outline-variant
dark:border-dark-outline-variant bg-light-surface-container-lowest dark:bg-dark-surface-container-lowest
text-light-on-surface dark:text-dark-on-surface focus:outline-none focus:border-light-primary
dark:focus:border-dark-primary focus:ring-2 focus:ring-light-primary/30 dark:focus:ring-dark-primary/30
transition-colors duration-[120ms]`.

- Text inputs (username, host, addresses): `font-mono text-mono-md`.
- Secret / password inputs: `font-body text-body-md`.
- Error state: border `light-error`/`dark-error`, focus ring `error/30`, `aria-invalid="true"`,
  inline `body-sm` message in `error` below the field.

**Fields** — `<label class="flex flex-col gap-1">`: label (`font-label text-label-md uppercase
text-light-on-surface-variant dark:text-dark-on-surface-variant`), control, optional hint or error
(`font-body text-body-sm`). Order is label → control → message.

**Cards / panels** — `rounded-md border border-light-outline-variant dark:border-dark-outline-variant
bg-light-surface-container-low dark:bg-dark-surface-container-low`. Padding `p-6 lg:p-8` (`p-lg lg:p-xl`),
vertical rhythm `gap-6` (`gap-lg`). Nested wells go to `surface-container-lowest` (dark) /
`surface-container` (light).

**Error banner** — `rounded-[6px] border border-light-error dark:border-dark-error
bg-light-error-container dark:bg-dark-error-container text-light-on-error-container
dark:text-dark-on-error-container p-4 flex items-start gap-2`, `role="alert"`: 18px `error` icon,
inner `flex flex-col gap-1`, uppercase `label-md` title and `body-sm` message.

**Auth header / footer** — header `px-4 lg:px-8 py-4 flex items-center justify-between border-b
border-light-outline-variant dark:border-dark-outline-variant`; brand mark 24px square
(`w-6 h-6 rounded-sm bg-primary text-on-primary`) with 15px `mail_lock` icon, wordmark
`font-headline text-title-md`. Footer `px-4 lg:px-8 py-4 border-t … flex items-center justify-between
text-on-surface-variant` with `font-mono text-mono-sm` ends.

**Icons** — Material Symbols Outlined, sizes 15/16/18/20/24px via `text-[Npx]`, `aria-hidden="true"`
beside visible text; icon-only controls carry `aria-label`. Material Symbols is imported in the
Tailwind base layer so `text-[…]` utilities always override its 24px default.

## 8. Components kit (structure)

The kit lives in `frontend/src/components/ui/`. daisyUI is the component layer (`btn`, `input`,
`select`, `textarea`, `checkbox`, `table`, `card`, `modal`, `tabs`, `badge`, `alert`, `skeleton`,
`link`, `stat`, `join`, `steps`, `toast`) with the Stitch tokens applied on top as Tailwind utilities.
A page composes the kit; a page never re-declares a card, field, stamp or page head. Never hand-roll
a replacement for a daisyUI primitive, and never redeclare a daisyUI class name in `main.css`.

| Component      | Use                                                                                     |
| -------------- | --------------------------------------------------------------------------------------- |
| `AppCard`      | panel: `rounded-md` + `surface-container-low` + 1px `outline-variant`, head/body/footer |
| `AppButton`    | primary / outline / quiet / danger; **one primary per view**                            |
| `AppStamp`     | daisyUI `badge`, `rounded-sm`, label in `label-sm`/`label-md`, status container + word  |
| `AppField`     | label → control → help/error; wraps `AppInput` / `AppSelect` / `AppSwitch`              |
| `AppSegmented` | daisyUI `join`; active item surfaced, never loud                                        |
| `AppJson`      | mono 13px (`text-mono-md`) on `surface-container-lowest`, keys in `on-surface-variant`  |
| `AppEmpty`     | one sentence about what is absent and the next step                                     |
| `AppErrorBand` | daisyUI `alert` styled as the error banner; reason + retry, above the content           |
| `AppPager`     | `‹ Prev` · `Page n of m` · `Next ›`                                                     |
| `AppModal`     | daisyUI `modal`, `rounded-lg`, `surface-container-high` over scrim; Esc closes          |
| `AppWizard`    | multi-step dialog, fixed box 780×640 capped by viewport, steps header, Back/Continue    |
| `AppConfirm`   | small modal whose default focus is **cancel**                                           |
| `AppToaster`   | daisyUI `toast` + `alert`, transient confirmation only — never errors                   |
| `AppSkeleton`  | daisyUI `skeleton` rows with the text rhythm; no shimmer                                |

## 9. States

| State    | Where it shows                                                                                     |
| -------- | -------------------------------------------------------------------------------------------------- |
| hover    | tonal shift (`surface-container-high`) or `opacity-90` on primary, 120ms ease-out — never a shadow |
| focus    | 2px ring in primary (30% on inputs), 2px offset on buttons, never removed                          |
| disabled | 40% opacity, cursor default, label readable                                                        |
| loading  | a sentence where the answer will appear ("Polling INBOX…"), not a page-wide spinner                |
| empty    | "No parsers yet — add one to start matching mail."                                                 |
| error    | error banner above the content or inline under the field: what failed, status/detail, Retry        |
| pending  | warning container + `Pending` word; a retrying delivery shows its next attempt                     |
| unsaved  | the form's stamp reads `UNSAVED` (warning) and `SAVED` (success) once written                      |

## 10. Copy & content

- **Tone:** direct, factual, unhurried. No marketing copy, no exclamation marks, no apology.
- **Terminology:** use Envelo's nouns exactly — `parser`, `condition`, `field`, `template`, `anchor`,
  `slot`, `notifier`, `payload template`, `match`, `mailbox`. Never "rule" for parser, never
  "integration" for notifier.
- **Actions:** verb + object (`Create parser`, `Test connection`, `Send test`, `Retry delivery`,
  `Save template`), never "Submit" or "OK".
- **Say the number:** "polled 4s ago", "3 attempts, last at 12:04", "HTTP 401".
- **Errors name the thing that failed** and where the detail is.
- **Untrusted text:** subjects, senders, bodies and external error strings render as escaped plain
  text (mono or body), never HTML.
- **Dates:** ISO-like precision with `tabular-nums` (`29 Nov 2026 · 14:22:08 UTC`), relative with exact
  timestamp where space is tight (`4m ago`).
- **Secrets** show as `••••••l4f2` (last four only) with `Replace`, never `Show`.

## 11. Accessibility

- Text contrast ≥ 4.5:1 in both modes; `on-surface-variant` is for labels/metadata, never the only
  carrier of information.
- Colour never alone: every stamp carries its word; every failure carries a message/status.
- Focus ring is visible on every interactive element; Esc closes overlays; focus returns to trigger.
- Touch targets ≥ 44×44px; icon buttons carry `aria-label`; decorative icons `aria-hidden="true"`.
- Forms keep inline field errors; multi-error forms focus an error summary after submit.
- Tables use real `<table>`/`<th scope>`; JSON blocks are `<pre>` with a Copy button.
- `prefers-reduced-motion: reduce` removes transforms and non-essential transitions.

## 12. Implementation notes

- **Tailwind v4 + daisyUI v5**; no `tailwind.config.js` / `postcss.config.js`. Everything lives in
  `frontend/src/assets/main.css`:
  - `@import "tailwindcss"; @import "material-symbols/outlined.css" layer(base); @plugin "daisyui";`
  - `@custom-variant dark (&:where([data-theme="dark"], [data-theme="dark"] *));`
  - `@theme static { … }` with the Stitch palette (`--color-light-*`, `--color-dark-*`), fonts and
    the full type scale (`--text-*--line-height/letter-spacing/font-weight`), and radii
    `--radius-sm 4 / --radius-md 8 / --radius-lg 12`.
  - daisyUI theme variables for `:root` (light) and `[data-theme="dark"]` mapped to the same palette
    (`--radius-field: 6px; --radius-box: 8px; --radius-selector: 9999px; --border: 1px; --depth: 0`).
  - `body` uses `var(--color-light-surface)` / `[data-theme="dark"] body` uses `var(--color-dark-surface)`.
- Dark mode is driven by `data-theme` on `<html>`, not OS preference (`useTheme` toggles it).
- **One file owns colour; no raw hex outside `main.css`.**
- Do not re-add named `--spacing-*` tokens to `@theme` (breaks `max-w-md`, `gap-*`).
- Tailwind's `rounded` defaults to 4px; use `rounded-[6px]` for Stitch's 6px default.
- daisyUI `.btn` and `.input` set their own borders/padding — utilities (`border-0`, `px-4`, etc.)
  win, but check computed values after adding a class.
- Auth API: `POST /api/setup`, `POST /api/auth/login`.

## 13. Never

- Never a gradient, coloured card background, or shadow on a page surface.
- Never a second accent or a hue per parser, mailbox or tag.
- Never a machine string outside Red Hat Mono.
- Never text below 12px.
- Never a raw hex outside `main.css`.
- Never hand-roll a daisyUI primitive.
- Never a blank loading state, a whole-page spinner, "Oops", or an exclamation mark.
- Never an error inside a toast.
- Never a secret in clear text.
- Never render mail HTML into the page.
- Never a modal for something that fits inline.

## 14. Review checklist — before calling a screen done

1. **Probe, don't eyeball:** computed styles of the app vs the Stitch mockup match at 1440×900 in
   light and dark (font family/size/weight/tracking, colours, radius, padding, gaps, min-height).
2. **Screenshots at 1440 and 390**, both themes, read before claiming done; console clean.
3. **Spacing from the scale** — 4/8/16/24/32/48 only; alignment measured on shared left/right edges,
   `scrollWidth === clientWidth`.
4. **Radii:** 6px controls/buttons, 8px cards, 12px modals, 4px stamps/code.
5. **One primary button per view**, borderless; focus rings intact; 44px tap targets.
6. **All four async states** exist on the surface you touched.
7. **The exact JSON** delivered is reachable from the match it came from; nothing secret on screen.
8. **Every screen is confirmed with the user before starting the next one.**

## 15. Shared components — use these, never re-inline the classes

Every screen composes these primitives from `components/ui/`. If a style needs to change, change it
here once.

| Component        | Use for                                                                                                                                                                                                                                                        |
| ---------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `AppPageHeader`  | Every view header: sticky bar, `lg:hidden` menu button (or `back-to` link), headline, theme toggle, `slot` actions, `#below` slot for tabs. `variant="tabs"` for the parser editor.                                                                            |
| `AppButton`      | Text/icon+text buttons and button-styled links (`to`). Variants: `primary`, `outline`, `error`, `error-outline`, `surface`, `surface-outline`, `surface-low`, `ghost`. Sizes `sm` (uppercase label-sm), `md` 40px, `lg` 44px. `muted-disabled` for pagination. |
| `AppIconButton`  | Square icon-only buttons: theme toggle, dialog close, back, delete. Variants `outline`, `surface`, `error`, `ghost`, `danger-ghost`; sizes `xs`/`md`/`lg`. `label` is required and becomes `aria-label`.                                                       |
| `AppThemeToggle` | The contrast icon button; `variant="outline"` inside dialogs, `surface` on headers.                                                                                                                                                                            |
| `AppField`       | Uppercase `label-md` label wrapper with optional `hint` / `error`.                                                                                                                                                                                             |
| `AppInput`       | 44px text/number/password input; variants `body`, `bodySm`, `mono`, `monoMd`; `size="sm"` for 40px rows.                                                                                                                                                       |
| `AppSelect`      | Select with `.ctl-select`; variants `body`/`bodySm`/`mono`, sizes `md`/`lg`, surfaces `low`/`lowest`, padding `sm`/`mid`/`md`. Emits `change`.                                                                                                                 |
| `AppTextarea`    | Monospace multiline input (payload template).                                                                                                                                                                                                                  |
| `AppSearchInput` | Search input with leading icon and `enter` emit.                                                                                                                                                                                                               |
| `AppCheckbox`    | 16px `.ctl-check` checkbox with label.                                                                                                                                                                                                                         |
| `AppSegmented`   | Two-option pill switch (`ALL`/`ANY`).                                                                                                                                                                                                                          |
| `AppAlert`       | `layout="banner"` (page-level failure with `#action` retry) and `layout="inline"` (form/feedback). Tones `error`, `warning`, `success`, `info`; inline supports `title`.                                                                                       |
| `AppCard`        | Bordered 8px surface card: tones `low`, `lowest`, `high`; `padded` (`p-6 flex flex-col gap-4`), `divided` (list rows), `tag` for `article`.                                                                                                                    |
| `AppEmptyState`  | Centered empty block: icon tile, headline, message, action slot.                                                                                                                                                                                               |
| `AppTable`       | Table shell with `columns` header and `tbody` slot.                                                                                                                                                                                                            |
| `AppPager`       | Summary + Previous/Next footer for paginated lists.                                                                                                                                                                                                            |
| `AppCodeBlock`   | Monospace bordered `<pre>` for JSON payloads and previews.                                                                                                                                                                                                     |
| `AppStamp`       | Status badge (tone + icon).                                                                                                                                                                                                                                    |
| `AppModal`       | Dialog shell: `sm` 448px / `md` 512px / `lg` 672px, header + close, `gap` `lg` 24px / `md` 16px, Esc + Tab trap + focus restore.                                                                                                                               |
| `AppConfirm`     | Destructive `alertdialog` (p4) with focus ring on Cancel.                                                                                                                                                                                                      |
| `AppWizard`      | Multi-step modal shell (create parser).                                                                                                                                                                                                                        |
| `AppToaster`     | Bottom-right transient feedback card (p7).                                                                                                                                                                                                                     |

All interactive primitives carry `focus-visible` rings; icons are decorative (`aria-hidden`) beside text
or carry an accessible name through `AppIconButton`'s `label`.
