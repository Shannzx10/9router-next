### Prompt injection page redesign

- **One framed header** with the `text_snippet` icon chip, the live target
  count, an `N enabled` pill and the stacking order spelled out in the
  subtitle, matching the Usage, Security and CLI tools pages. `Refresh` keeps
  the ribbon loader and `New variant` is the primary verb.
- **Filter row moved into the header as counted tabs** (`All targets`,
  `Variants`, `Global`, `Per model`, `Per key`, `Templates`) plus a search box
  that matches a variant name, target coordinate, mode or prompt text across
  all five lists. The live count includes templates, so a search that hits only
  a template reads `1 of 8` instead of `0 of 6`. A search with no hit shows one
  dashed panel with a `Clear filters` action instead of an empty page.
- **Four summary tiles** on the compact register (uppercase label, inset icon
  chip, value, caption): targets with enabled/paused split, variants, global
  state, and templates. Counted from the same payload the lists render.
- **The five target kinds are framed `SectionPanel`s** — icon chip, title,
  count and the action that adds one (two for per-key) — with a divided body.
  Per model and Per API key share a `lg:grid-cols-2` row; the rest span the
  page. Rows render through one `InjectionRow`: name, compact mode/position/
  scope pills, one-line preview, switch and edit/delete icon buttons. Templates
  keep their `Use` action without hiding it on a phone.
- **Every empty list is the dashed panel** with a line about what that means
  for traffic, and the per-kind add button stays in the section header so the
  empty state is not a dead end.
- **The editor was rebuilt on the same register**: uppercase field labels on
  compact inputs and selects, the sampling trio stacking on a phone instead of
  squeezing three placeholders, `Single prompt` / `Scripted chat` and
  `Prepend` / `Append` as compact segmented controls, the scripted-turn rows
  as a compact list with a dashed `Add turn`, and the template save as a framed
  strip above the shared `Modal` footer. The modal header carries an icon and
  the submit verb is `Create` / `Save changes`.

### Fixed while porting the page

- **A variant's display label no longer overwrites its identity.** The client
  spread the entry fields after `{ name, model }`, so an empty label sent
  `name: null` and the save failed with "Variant needs a custom name without
  \"/\"", while a filled label silently renamed the variant to the label. The
  dashboard now sends the label as `label`, which the handler already reads
  back into `entry.name`. Pinned by
  `TestPromptInjectionVariantLabelKeepsIdentity` and a new live e2e test
  (`web/e2e/promptInjectionVariant.test.ts`) that fails on the previous client
  and passes on this one.
- **The backing picker no longer crashes on a shared name.** Combo names and
  model ids overlap (`Claude Elite`, `Free Mix`, …), and the combobox keyed its
  options by value, so opening it raised Svelte's `each_key_duplicate` and left
  the list unrendered. Options are deduped before filtering.

### Completing the page interactions

- **The backing picker is keyboard-operable.** Arrow keys move through the
  filtered options, `Enter` picks the highlighted one, `Escape` closes the list
  without closing the editor modal behind it, and the live option scrolls into
  view. Free text is still allowed: an id the list does not know yet remains a
  legitimate value.
- **The editor validates inline instead of after a round trip.** Name (required
  for variants and templates, no `/` in a variant), backing model, API key,
  prompt body / at least one non-empty scripted turn are checked before the
  request is sent, with the message under the field and `aria-invalid` on the
  input. Errors appear on the first submit attempt, not while the form is
  still pristine.
- **A `Stack preview` dialog** answers what one request would carry. Pick a
  variant/model/combo and optionally a key and it resolves the same order the
  engine uses (`global → key → variant → model → key + model`), suppresses the
  model scopes on an enabled variant pick, and shows the prepended text,
  appended text and inserted turns exactly as `applyInjectStackToBody` groups
  them. A combo selection is explained rather than guessed per member.
- **Section-level bulk actions** through the shared `Menu`: enable all, disable
  all and delete all for the rows a section currently lists (variants, per
  model, per API key; delete-all for templates). Each job is an ordinary
  single-coordinate endpoint call, so server-side validation still applies,
  failures are counted rather than aborting the run, and the list reloads even
  after a partial failure.
- **Rows now carry their last write time** (`edited 5m ago`, full timestamp in
  the `title`) beside the enabled/paused state, so a paused or edited row is
  distinguishable without opening it.
- **Export / Import JSON.** Export writes the writable half of the GET document
  (`kind: 9router-next.prompt-injection`, version, global, models, byKey,
  byKeyModel, variants, templates); import validates the bundle, shows a count
  summary and an `Import` confirmation, then replays it as coordinate saves.
  Unknown or malformed files are refused before any write.

Verified with `cd web && bun run build` (1990 KB → 374 KB brotli / 501 KB
gzip), `bun run ratchet:svelte` (0 unresolved identifiers, 0 errors),
`bun test src scripts` (1139 pass), the new live e2e suite
`web/e2e/promptInjectionWorkflow.test.ts` (4 pass: inline validation, stack
preview, bulk enable/disable, export → import round trip) plus the existing
`web/e2e/promptInjectionVariant.test.ts` (3 pass), `go test ./web/...` and
`go test ./internal/handlers/dashboard`. Live Chromium session at 1440 and 390
against a gateway holding six targets and two templates: tabs and counts
correct, search narrows to one row and to the dashed no-match panel, toggle
round-trips, create/edit/delete of a labelled variant round-trips with zero
console errors or overflow, and delaying every `/api/prompt-injection` call 2.5
s shows the ribbon (header refresh + content) with zero circular spinners.
