# Provider detail: mobile tidiness pass

Owner feedback on the redesigned detail page was that it still did
not read as tidy on a phone. Class-level layout fixes, no behaviour
changes:

- Head card: the provider toggle no longer drops to its own row under
  the stat boxes; it sits on the same line as the Connections /
  Errors / Models boxes.
- Compatible-node actions: Add API Key spans the row and the other
  four actions (Export Keys, Share, Edit, Delete) form a two-column
  grid instead of five full-width stacked buttons.
- The capacity summary is now a bordered inner box instead of a
  loose wrapping line.
- Connections toolbar controls wrap to content width instead of
  stacking as full-width rows.
- Connection rows: the multi-select checkbox aligns to the row's
  first line instead of floating mid-row, and the Proxy / menu /
  toggle actions group at the right instead of spreading across the
  row with justify-between.
- Compatible model rows are tighter, and the model-id chip now flexes
  and truncates so the copy / test / visibility actions stay on the
  same line instead of wrapping underneath it.
- Follow-up from the second screenshot round: the provider toggle
  moved to the far right of the provider title row, with the stat
  boxes as their own full-width row underneath; and the capacity
  summary's usage parts (tokens, this minute, in flight) render as
  separate pills instead of one wrapping mono line.
- Third screenshot round (Token Harbor): the registry notice box is
  tidied — info icon in a soft chip, description in muted body text
  instead of bright blue, and the Get API Key button is a compact
  right-sized button instead of a full-width slab on phones. The
  duplicate Get API Key link beside the provider name is hidden
  whenever the notice box carries its own button for the same URL;
  the title link still appears for signup / website URLs that have
  no notice button. (The compact button was itself walked back in a
  later round: the operator preferred the full-width button, so it
  is full-width on phones again at h-9, content-width on desktop.)
- Under the Connections list, Export Keys and Share sit side by
  side (two columns) on phones instead of stacking full-width;
  an sm:contents wrapper dissolves the pair back into the desktop
  flex row.
- The models card is titled just "Models" (was "Available
  Models") on both branches, with a small description under the
  title in the Connections-card pattern; the compatible branch's
  standalone intro paragraph moved into that description slot.
  The header's Disable All / Enable All button is gone — the
  batch bar's Select all + Disable selected covers it — along
  with its now-unused handler and derived. The model toolbar is
  a labelled Filters section: a tune-icon "Filters" header inside
  a firmer-bordered panel, and the batch bar no longer draws its
  own box inside it — it is the panel's flat footer row behind a
  divider. Follow-up: the status chip row is removed entirely (the
  filter state keeps its all-off default, which the apply logic
  already treats as unfiltered), the caps chips fold into the sort
  dropdown as a Caps option group whose entries toggle and carry a
  check when on, and that dropdown — icon dropped — moves to the
  far right of the Filters header row. ModelFilterChips is renamed
  ModelFilterSelect for what it now is.
- Model selection only covers active models: selectionState,
  toggleSelectAll and selectedVisibleIds in modelListFilter.ts now
  skip disabled rows (with tests), so Select all on a provider
  with 5 of 10 models disabled selects 5, and the batch bar counts
  match. Compatible rows render a disabled model's checkbox
  disabled. With only active models selectable, the batch bar's
  Enable selected is pointless and its Clear is redundant with
  unchecking Select all — both buttons, their props, and the two
  orphaned handlers are removed.
- The models card footer loses Check All Models and Disable dead
  models — the operator does not use either; per-model test, Test
  selected, and the blocked-retry banner keep the shared sweep
  machinery, only the two buttons and their exclusive handlers
  (handleCheckAllModels, handleAutoDisableDeadModels) go. The
  compatible panel's Disable dead models button goes with them;
  its Test all models stays.
- The FREE badge on model rows is removed — the free tier is
  already in the model names and the Caps filter; the badge was
  noise. (Sync Models itself stays: it is wired to
  POST /api/models/sync and only clears stale Deprecated badges
  against the provider's live catalogue, a different job from
  Check Latest Models, which lists not-yet-added models.)
- The Check Latest Models result box (new-models list, or the
  up-to-date / error message) gets a dismiss (×) at its top right
  that clears both the list and the message — same treatment as
  the connection sweep summary.
- The Thinking picker leaves the title cluster: on both Models
  headers it now sits at the far right of the header row
  (ml-auto), aligned with the card edge instead of crowding the
  title and count pill.
- Add Custom Model modal redesigned (markup only, every handler
  and state field untouched): the form is sectioned into bordered
  boxes in the Filters-panel language — identity (type + id +
  Test), Capabilities as divided toggle rows with the switch on
  the right, Token limits with its own header — bulk results,
  bulk errors and probe verdicts render as tinted status boxes
  instead of bare coloured text, the header gains the smart_toy
  icon, and Cancel / Add move into the Modal shell's footer bar.
- The two remaining hand-rolled modals on this page get the same
  treatment (markup only). Model capabilities editor: brand icon
  chip header, the eleven pin fields as divided rows inside one
  bordered box instead of eleven separate boxes, error and saved
  states as tinted boxes, house button geometry in the footer.
  Export Keys: chip header with the provider as the description
  line and a key-count pill, key rows on the shared surface tint,
  shell radius and shadow. Share Provider follows the same
  sectioning: every group (scope, credential, models, endpoint
  fields, bulk keys, provider set, note) becomes a bordered box
  with an icon mini-header, inputs move onto the background
  surface, warnings gain icons, and the output preview becomes
  its own box with the format chips at the right.
- The Edit OpenAI/Anthropic Compatible modal is sectioned the
  same way: an Identity box (name, prefix, URL suffix, API type),
  an Endpoint box (base URL, key check, model id) whose Valid /
  Invalid verdict becomes a tinted status box instead of a badge,
  and Save / Cancel in the shell footer. The shared capacity
  limits field becomes a boxed collapsible section with the
  same mini-header, so the Add node dialog picks the look up too.
- The Add API Key modal loses its macOS traffic-light header for
  the house chip header, its Single / Bulk Add switch becomes a
  segmented control, and both modes get a fixed footer bar.
  Single mode is sectioned into Connection (name, credential,
  check verdict as a tinted status box), provider panels (AWS,
  Cloudflare, Azure) as mini-header boxes, a Session credential
  box for the DeepSeek cookie / OpenDesign control key, Routing
  (region, default model) and Serving (priority, proxy pool,
  ignore rate limit). Bulk mode becomes one box with the format
  hint, a bordered mono textarea and a tinted result box. All
  fields move to the bordered background-surface style.
- The compatible-node Models card is unified with the registered
  branch: the inline Model ID field and its loose action row are
  gone, replaced by the same footer row — Add Model (dashed,
  opening the shared dialog, whose paste-a-list covers the old
  field), Import from /models, Import free only, Test all,
  Check Latest Models, Sync Models, Remove all — with the Check
  Latest result box underneath. Both Check Latest and Sync read
  the node's own /v1/models through an active connection via the
  existing handlers; the Add Model dialog's `!isCompatibleNode`
  render guard is dropped since its save path writes the same
  custom-model store the node rows read. The row delete button
  takes the registered rows' muted styling, and Check Latest's
  known set now includes non-chat custom models so an imported
  TTS/video row is not offered as new.
- The unification is then taken all the way, at the operator's
  word that duplicated actions are worse than fewer ones: Import
  from /models and Import free only are removed (Check Latest
  covers the fetch), Test all models and Remove all models are
  removed (Select all + Test/Disable selected cover them), the
  batch bar's Delete selected is hidden on this branch, the
  per-row eye toggle is removed, and disabled models leave the
  list into a "Disabled models (n)" pills section under it —
  exactly the registered branch's arrangement. The dead handlers
  and state went with their buttons.
- Fourth screenshot round, the Connections list: rows are compact
  again — the row wraps as one unit with the actions pulled up beside
  the name block (right-aligned on their own line only when they
  truly do not fit), the reorder chevrons are a tight centered pair,
  and the Proxy picker is a horizontal chip instead of a tall
  icon-over-label stack. The Banned tab drops its stray block icon
  so all three tabs read the same. The Sensor Email toggle is
  removed from this card: these rows are API keys, and the mask
  control still lives in Quota Tracker for the OAuth accounts that
  do carry emails (the shared store default is unmasked, so nothing
  is locked behind the removed button).
- Fifth screenshot round: the row's right side is now only the
  kebab menu. The Proxy picker and the on/off switch moved inside
  it — Enable/Disable as a menu item, and one "Proxy: <pool>" item
  per pool with a check on the assigned one ("Proxy: none
  available" when the instance has no pools) — reusing the same
  toggleConnectionActive and assignProxyPool actions, so the
  fixed-position dropdown, its backdrop, and its position state
  are deleted. The cooldown pill shrinks to the exact geometry of
  the status badges (same padding, gap and type size, hourglass at
  badge size, no border), so Quota Exhausted sits beside the error
  badge as an equal instead of looming over the row.
- Sixth screenshot round: the hourglass glyph still rendered the
  cooldown pill taller than the error badge (the icon font's line
  box, not the padding), so the pill now uses the same size-1.5
  dot as every other status badge — identical box, guaranteed.
  The API Key / OAuth auth-type badge is removed from the row,
  and the #priority tag moves up beside the connection name,
  where the operator looks for it.
- The decorative lock icon beside every connection name is
  removed: it was a static span with no handler and no state —
  the same glyph on every row, API key or OAuth — inherited
  decoration that only cost the row width.
- The compatible-node Models card is gone as a separate branch:
  there is now exactly one Models card — the registered providers'
  version, tiles and all — and a node's different workings are
  handled underneath it. Its grid items are built from the node's
  own rows (custom models of every kind plus legacy aliases) instead
  of the chat-only catalog; probes write the shared test state, so
  the tile test button, the batch bar and the latency sort behave
  identically; Delete looks up every stored custom model, so a
  node's non-chat models delete instead of disabling; an alias row
  wears the registry treatment (× disables, batch Delete removes
  the alias). The node's parallel probe state, its row list, and
  its duplicate copy/test/delete handlers are deleted, and with
  them the always-visible red trash icon the rows used to carry —
  the standard tile's × (and its error-state delete) is the only
  row delete left, on every provider.
- Follow-up to the single Models card: on a compatible node the
  tile × now disables instead of deleting. Every model on a node
  is a custom row, so the registered × rule (custom = delete)
  made the whole list one misclick from gone; the node follows
  the registry rule — the model moves to the Disabled models
  pills and a click there brings it back. The error-state delete
  button disables on a node too. Permanent removal stays
  available through the batch bar's Delete selected, which
  already knew how to remove a node's custom rows and aliases.
- Model tiles are uniform now: every tile in the Models grid
  takes the same column width (full row on phones, half at sm,
  a third at xl) instead of sizing to its content, so a short id
  like syn-pro no longer shrinks its card. The Add Model tile
  follows the same widths. A failed probe's message moves out of
  the tile's flex row — where it crushed the id chip and wrecked
  the layout — onto its own full-width line under the row. And
  the Filters dropdown always offers the full Caps group: hiding
  the caps no row carries made the group vanish on nodes whose
  imported models declare no flags, which read as a broken
  control; a cap with no matches now just filters to empty.
- Saving a custom model now refreshes the capability map too.
  The add/edit modal, bulk save, Check Latest adds and the import
  panel only reloaded the model list, so the rows kept their
  pre-save flags: an operator who switched Vision on in Edit
  Model watched the Vision filter come back empty (and the caps
  editor appear to disagree) until a full page reload, even
  though the flag was saved and the caps endpoint already
  answered with it. A both-keys refresh (alias + id, the pair
  loadData merges) now follows every custom-row write, and the
  caps editor's onSaved uses it too.
- The caps editor's header chip now leads with the model id and
  puts the provider id underneath: the combined
  "{provider}/{model}" chip truncated the model away entirely
  on compatible nodes, whose provider ids are long UUIDs, so the
  operator could not tell which model they were pinning.
- Backend: the caps editor's Auto values now include a custom
  row's saved flags on a cold process. Detection resolves through
  a process-wide registry that learns a custom row only when a
  publisher registers it; the caps list and /v1/models publish,
  the override endpoint never did, so after every restart the
  editor reported a saved Vision flag as "Auto: off" until an
  unrelated list call warmed the registry — while the list
  itself (and the Edit Model toggles) told the truth. Both
  override handlers now publish the provider's custom rows
  before resolving, with a regression test that reads the
  editor before any list call.
- Direct loads of a provider page no longer lose the capability
  map. loadData gated its caps fetch on the catalog map and on
  isCompatibleNode — the node flag rides on the providerNodes
  prop, which the parent is still fetching when loadData runs on
  a cold load — so the fetch was skipped outright and the chips
  and Thinking picker stayed empty until the operator navigated
  away and back into a warm page. The fetch is unconditional
  now; the endpoint answers an empty map where there are no
  caps, and the unused catalog-map import went with the gate.
- The registry notice box now carries the provider's action as a
  button whenever it has anywhere to point — the key page when the
  registry names one, otherwise the signup/website URL — instead of
  only for key pages, which left OAuth providers like Antigravity
  with a text link beside the title and a buttonless box. The
  title-row link steps aside only when that button actually
  renders, so a key URL without notice text keeps its link.
- The bottom action row for the Google-consumer providers
  (antigravity, agy-acp) is the same Connect Google Account button
  the empty state shows, not a generic "+ Add": those providers
  have no API key to add, and the row no longer reads as a key
  form that does not exist for them.
- The Risk Notice modal and the OAuth connect modal moved into
  the shared Modal shell (icon-chip header, tinted verdict box for
  the warning, footer action bar for the risk confirmation). The
  connect modal's steps and logic are untouched; the shell adds
  the height cap and scroll it never had.
- The connections empty state is text only now — a centered icon
  and "No connections yet" (plus the dual-auth hint where it
  applies) — with no buttons of its own. Every provider's
  add/connect action already lives in the bottom action row, so
  the empty state's duplicate buttons (Connect Google Account
  twice on Antigravity, Authorize/Connect/Add elsewhere) are
  gone: one action, one place.
- The generic yellow risk box no longer duplicates a provider's
  own registry notice. Providers whose catalog notice is itself a
  risk notice (Antigravity, agy-acp, Gemini CLI, Kiro — the text
  opens with "Risk Notice:") showed both boxes with near-identical
  warnings as soon as an OAuth connection existed; the generic
  box now renders only when the registry notice is not already
  one, keeping a single warning in the provider's own words.
- The website link beside the provider name is gone entirely.
  A provider's destination URL now lives in exactly one place —
  the button in its notice box — instead of also sitting next to
  the title; providers without a notice box (DeepSeek Web) no
  longer show a stray "Sign up / Learn more" in the header that
  duplicated the connect flow's own link.
- The Add Connection modal's Routing box no longer renders as an
  empty shell. All three of its fields are conditional (Region,
  Default Model, the Ollama host note), so for providers where
  none apply — DeepSeek Web among them — the box showed a header
  and nothing else; it now only renders when at least one of its
  fields does.
- An empty connections tab no longer claims "No connections yet"
  when the provider has connections in other tabs: the empty state
  now distinguishes the two, reading "No connections in this tab"
  (with the dual-auth hint kept for the genuinely empty provider).
