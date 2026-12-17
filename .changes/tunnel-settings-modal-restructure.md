### Changed
- **Tunnel/Tailscale menus and the tunnel settings modal were restructured.**
  - An inactive Tunnel or Tailscale row's ⋮ menu now offers `Enable` *and*
    `Settings`. The modal's knobs used to be reachable only while a tunnel was
    already running, which is backwards: that is when an operator least needs
    to configure one.
  - The settings modal shows **one section per opening** instead of a three-tab
    strip: Local → Global, Tunnel → Cloudflare, Tailscale → Tailscale. The
    menu that opened it already named the section; a caption under the title
    keeps the context without the chip row.
  - The modal is responsive by shape, not just width: a **bottom sheet** on
    phones, a centred **vertical** dialog on tablets, and a centred
    **landscape** rectangle on desktop where the sections flow in two
    columns. Pinned by `web/e2e/endpointLayout.test.ts` (bottom-anchored at
    390px, portrait at 768px, landscape at 1440px; the off-state menus carry
    both verbs; the Cloudflare opening shows no Global-only rows and no tab
    strip).
