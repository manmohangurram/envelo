# Frontend standards — Envelo

Binding for every file under `frontend/`. The **visual** system is
[`frontend/UI_STANDARDS.md`](../frontend/UI_STANDARDS.md); this file is about structure: where code
lives, where a class belongs, and how data and events are passed. When the two disagree, the visual
system wins on appearance and this file wins on structure.

The frontend does not exist yet (phases 9–11). These rules are the contract the first component is
written against, so the kit is consistent from the first file instead of cleaned up later.

## 1. Folders and files

```
frontend/src/
  main.ts                 app bootstrap: create app, router, mount
  App.vue                 the shell slot only
  router/index.ts         routes + guards (setup, login, app)
  lib/api.ts              the one fetch wrapper
  lib/types.ts            wire types mirroring internal/model
  lib/<domain>.ts         pure helpers (format, condition summary, payload preview)
  composables/use<X>.ts   reusable state and effects
  components/ui/          the kit: AppButton, AppModal, AppTable, …
  components/<Feature>.vue screens' own parts: MatchRow, MailboxCard, …
  views/<Name>View.vue    one route = one view
  assets/main.css         the only file with tokens and `@theme`
```

- Components and views are `PascalCase.vue` named after the thing, not the page position
  (`MatchRow.vue`, not `RowItem2.vue`). Views end in `View` because the router maps to them.
- The kit (`components/ui`) is `App<Thing>.vue` and knows nothing about Envelo: it takes props and
  emits events. A kit component never imports `lib/api` and never fetches.
- A composable is `use<Thing>.ts` and returns reactive state plus functions. It is the only place a
  component may keep logic longer than three lines.
- No barrel `index.ts` re-exports. Import the file you use, so the dependency is visible.

## 2. Where a class goes

One order, from most binding to most local:

1. **Tokens** — `assets/main.css` only, as CSS custom properties. Never a raw hex anywhere else, never
   a second `@theme` block.
2. **daisyUI** — the component class in the template: `btn`, `input`, `select`, `textarea`, `checkbox`,
   `table`, `card`, `modal`, `tabs`, `badge`, `alert`, `skeleton`, `link`, `stat`. A daisyUI component
   is never re-implemented with divs.
3. **Tailwind utilities** — layout and spacing, in the template, ordered layout → box → typography →
   colour → state: `flex items-center gap-2 px-4 py-2 text-sm text-[var(--ink-mute)] hover:text-[var(--ink)]`.
   Arbitrary values only point at a token; `text-[#8fa3bd]` is a bug, `text-[var(--ink-mute)]` is fine.
4. **`<style scoped>`** — only for what a utility cannot express (a keyframe, a print rule, a complex
   selector). It reads tokens, never literals.

Component-level variants are props (`variant="ghost"`), not new classes invented at a call site. A
call-site `class=""` may add spacing or width; it may not change colour, radius or type.

## 3. Component contract

```vue
<script setup lang="ts">
interface Props {
  match: Match
  compact?: boolean
}
const props = withDefaults(defineProps<Props>(), { compact: false })
const emit = defineEmits<{
  select: [id: string]
  retry: [id: string]
}>()
</script>
```

- Props: typed by an `interface Props`, camelCase in script, kebab-case in the template
  (`:match-id="id"`). Required props have no default; optional ones use `withDefaults`.
- Events: declared with `defineEmits`, named in the past tense or the intent (`select`, `retry`,
  `saved`), payload typed as a tuple. No `emit('update')` with a bag of fields.
- `v-model` is `modelValue` in, `update:modelValue` out, declared explicitly. A form component never
  mutates the object it was given.
- One-way data flow: a child never writes a prop. It emits, the owner changes state.
- Slots are named (`#actions`, `#empty`) and documented by an `interface Slots` when a component has
  more than one.
- No `defineExpose` unless a parent must call a method (focus, scroll). State travels by props.
- A component with more than ~150 lines of template is doing two jobs: split by job, not by line count.

## 4. Where state lives and is initialised

| State | Lives in |
|---|---|
| server data (parsers, mailboxes, matches) | the owning view, loaded in `onMounted` via `lib/api` |
| form draft | the form component, initialised from props once, reset by an explicit `reset()` |
| cross-screen session (`me`, setup state) | `composables/useSession.ts`, a module-level singleton |
| toasts/overlays | `composables/useToaster.ts` |
| derived values | `computed`, never a parallel `ref` kept in sync |

- A module-level `ref` is allowed only for genuine singletons (session, toaster), created in the
  composable file and exported by the composable function.
- Effects go in `onMounted` / `watch` and clean up what they open (`onBeforeUnmount`, watcher stop
  handles, abort controllers).
- Nothing touches `window`, `document` or `localStorage` at module scope: the app must be importable
  in a test without a DOM.
- A URL is state where the user expects it: filters and paging live in the route query, not in a ref.

## 5. Passing data between layers

- The view owns the API call and holds the server state; presentational components receive data by
  prop and return intent by event. A component never fetches its own data.
- Two levels of prop drilling is the limit. Beyond that the middle component is a pass-through:
  either it owns the data, or the state moves to a composable both can use.
- A list receives the array and renders rows; a row never receives the whole page object when it needs
  three fields — pass what it renders.
- Composable functions take their collaborators as arguments (`useMatches(api)`), so a test can pass a
  fake. The module singleton is the default at the call site, not a hard dependency inside.

## 6. API layer

- `lib/api.ts` is the only file that calls `fetch`. It sets `Content-Type: application/json`,
  `credentials: 'include'`, parses `{code, message}` on failure and throws an `ApiError`.
- Responses are typed with the types in `lib/types.ts`, which mirror `internal/model` field for field
  (camelCase, `omitempty` → optional `?`).
- Creates send an `Idempotency-Key` (a `crypto.randomUUID()` generated once per submit intent, reused
  on retry). The backend replays the first answer, so a double-click cannot create two parsers.
- `401` is handled in one place (the API layer or the router guard) and redirects to `/login?next=…`.
- Never bind a URL from `import.meta.env` inside a component; the base URL is one constant in `api.ts`.

## 7. Status and types

- Status values are the backend's strings, wrapped in a discriminated union in `lib/types.ts`
  (`'PENDING_DELIVERY' | 'RETRYING' | 'DELIVERED' | 'FAILED_DELIVERY' | 'FAILED_EXTRACTION'`), so a
  `switch` is exhaustive and a new status fails to compile.
- No `any`. Unknown JSON is validated at the boundary of `lib/api.ts` and then trusted.
- A money-like, id-like or timestamp-like value is rendered through one formatter in `lib/format.ts`,
  never with inline string building in a template.

## 8. Accessibility and interaction

- Every icon-only control has `aria-label`; every icon beside text has `aria-hidden="true"`.
- A modal traps focus, closes on `Esc`, and restores focus to the element that opened it. A confirm's
  default focus is *cancel*.
- Colour is never the only signal: a status carries a label or a stamp, not just a dot.
- Loading is a skeleton in the shape of the content; empty is an explanation plus the action that
  fills it; error is the reason plus the retry.
- Untrusted text (subjects, bodies, a notifier's `lastError` returned by a third party) is rendered as
  text interpolation. `v-html` does not exist in this codebase.

## 9. Testing

- `vitest` covers `lib/*` pure helpers and composables with a fake API.
- Components are proven in the browser (1440 and 390, light and dark, console clean), because a green
  build says nothing about how a screen looks. Screenshots belong in the PR.

## 10. Naming quick table

| Thing | Convention | Example |
|---|---|---|
| View | `PascalCase` + `View` | `MatchesView.vue` |
| Kit component | `App` + `PascalCase` | `AppModal.vue` |
| Feature component | `PascalCase` | `ConditionRow.vue` |
| Composable | `use` + `PascalCase` | `useSession.ts` |
| Prop | camelCase, kebab in template | `parserId` / `:parser-id` |
| Emit | verb | `save`, `retry`, `select` |
| CSS token | `--kebab-case` | `--ink-mute`, `--page-sunk` |
| Route name | kebab-case | `parser-edit`, `match-detail` |
