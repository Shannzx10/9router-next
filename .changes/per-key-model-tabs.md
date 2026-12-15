### Added

- **Per-key providers get model tabs in the Connections box.** For a
  `PerKeyModels` provider (Hoonify), the provider detail page now shows a
  parent tab per catalog model — GLM-5.3, Qwen3.6-27B, Gemma 4 31B,
  Inkling Small — with the existing Active/Error/Banned sub-tabs inside
  each, counts at both levels, and Select All scoped to the visible
  model+status tab. Keys are filed by their `enabledModels` pin, then
  assigned model, then name match for keys added before model tabs existed;
  anything unresolved lands in an "Other" tab shown only when non-empty, so
  no key disappears. Adding a key from inside a model tab prefills the
  model name and pins the key to that model (`enabledModels`, the same
  field routing filters on), including bulk add. Other providers keep the
  flat Connections UI unchanged. Gemma 4 31B and Inkling Small join the
  Hoonify catalog rows and pinned capabilities (vision + reasoning, 1M
  context per the vendor listing; not yet verified with a live key).

  Operator-requested, not upstream parity.
