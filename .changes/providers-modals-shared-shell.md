---
type: Changed
---

The six remaining provider-area modals now sit on the shared Modal shell instead of their own hand-rolled backdrops: Add Connection, Edit Connection, Export Keys, Custom headers, the model capabilities editor, and Free Pi Connect. Each used to wire its own overlay, Escape handling, and close button, with its own height and scroll behaviour; they now share the shell's escape stack (only the topmost dialog closes), body scroll lock, height cap, and header/footer layout. Content, fields, and behaviour are unchanged — the Add Connection form still wraps the dialog so its submit button and Enter-to-submit work as before, Free Pi's dismiss still cancels its polling, and per-modal extras (Export Keys' provider line and key count, the capabilities editor's model chip) moved into the body rather than disappearing.

The Apply Proxy dialog inside the provider detail page was on its own hand-rolled shell too and joins the same conversion: its cancel already meant Stop while an apply is running and Close otherwise, so as the shared shell's onClose every dismiss path now does the right one of those.
