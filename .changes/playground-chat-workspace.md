# Redesign the Playground as a chat workspace

The Playground no longer renders as a plain stack of form controls. It is
now a two-panel chat workspace built from the existing design tokens:

- A page head summarises the session (routed model count, API keys, turns).
- A sticky Session setup rail holds the model picker, API key scope, reply
  view (Markdown/Raw), live session totals, and the new-conversation action.
- The conversation stage uses aligned message bubbles with avatars, model /
  duration / token / finish metadata, a streaming indicator, and an empty
  state with one-tap starter prompts that only fill the composer.
- The composer is docked at the bottom of the stage with the send/stop
  action and the Enter / Shift+Enter hint inline.

No behaviour changed: turns still go through `api.playgroundChatStream`
with the same key scoping, history, abort, and throttled markdown rendering.

Follow-up (same day): the page head now stacks cleanly on a phone (title
row, full-width description, full-width stats; side-by-side only from lg),
and the model field is no longer a text input with a native datalist — it
is a picker button opening the Combos `ModelPickerModal` (new `playground`
target: single-select, click applies and closes). App passes its loaded
connections/combos/providerNodes through, so the picker shows the same
groups as on the Combos page.

Second follow-up (same day): corner radii now match the Endpoint page
instead of the theme family's card radius — the three main boxes and the
chat bubbles/composer use a fixed 10px, and every inner box uses
rounded-lg, with one padding register (p-4 / sm:p-5) across the head,
setup rail, and conversation stage.
