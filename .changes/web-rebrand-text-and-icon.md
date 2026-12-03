---
type: Changed
---

The dashboard now calls the product 9router-next everywhere it speaks to the operator: the browser tab title and PWA manifest names, the login welcome and default brand name, the sidebar and profile placeholders, the Donate and Update dialogs, the CLI tools guides, the analytics cards, the share-provider text, and the Classic theme's description. The Donate dialog's GitHub and releases links point at the 9router-next repository. Deliberately unchanged: the `9router-go update` command (the binary still carries that name, so the instruction users copy must too) and the skills catalog source.

The icon is new: the gradient ribbon mark replaces the old favicon everywhere it is served — favicon.svg, a regenerated favicon.ico (16/32/48), and the PWA icons (192/512 PNG and SVG) — which also covers the sidebar, login screen, and analytics cards, since they all render /favicon.svg. The service worker cache name moved to 9router-next-static-v3 so installed clients pick the new shell up instead of serving the old one from cache.

Follow-up the same day: the mark is now full-bleed. The black rounded-square frame is gone from the artwork; the ribbon itself is scaled to the full width of the canvas on transparency, and every generated size (ICO frames, PWA PNGs) was re-rendered from it. The versioned logo URL moved to ?v=full so clients that had just cached the framed version fetch this one.
