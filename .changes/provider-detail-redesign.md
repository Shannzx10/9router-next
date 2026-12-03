# Provider detail pages redesigned

The last old-style page joins the 1.0 design language. The provider
detail view (`/providers/*`, one component for every provider type)
was still built from 14px-radius cards; it now uses the same language
as Endpoint and the Providers overview:

- The bare header became a head card: provider icon and name, a
  dot-count status line (active / errors / banned, or "Ready — no
  auth needed"), and Connections / Errors / Models stat boxes, with
  the provider-wide enable toggle kept at the right.
- Every section card (compatible-node details, the no-auth card,
  Connections, and both Available Models variants) moved to 10px
  radii with the standard padding; modals on the page match at 10px.
- Section headers gained the overview's pattern — brand icon chip,
  title, count pill, and a short description (Connections, Models,
  node details).
- The connections list is now a bordered inner box, and the
  Active/Error/Banned tab bar sits on a muted surface.

No behaviour changed: connection rows, badges, OAuth and API-key
flows, model toolbars, and all handlers are untouched.
