### Playground image lightbox and compact stopped state

- Clicking an image attachment thumbnail in the composer or in a sent user
  turn opens a full-size lightbox (`data-image-lightbox`) above all layers,
  closable via its close button, backdrop click or Escape.
- A force-stopped reply no longer renders the oversized warning "Stopped"
  pill with an info icon; the stopped state stays in the compact reply
  metadata (`5.6s · stopped`) and the warning badge is reserved for real
  notes/errors.
