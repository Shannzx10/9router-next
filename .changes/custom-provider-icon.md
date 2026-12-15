### Added

- **Custom provider nodes can carry their own logo.** The Add/Edit Custom
  Provider dialogs gain an Icon / Logo field: paste an image URL, or upload
  a PNG/JPEG/WebP/SVG/GIF file, which is downscaled in the browser to at
  most 128×128 and stored with the node as a data URI. The icon shows on
  the provider card, the detail header, and every other surface that draws
  the provider's mark, falling back to the generic compatible artwork when
  unset or when the image fails to load. Stored in the existing node `data`
  blob (`icon`), so no schema change; the API validates it as an absolute
  http(s) URL or a capped base64 image data URI, treats an omitted `icon`
  on update as "keep", and an empty string as "clear".

  This is an operator-requested feature, not upstream parity: decolua/9router
  has no per-node icon, so the field is additive and older clients simply
  never send it.
