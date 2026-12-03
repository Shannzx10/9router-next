# Edit Model capabilities: Auto (detection) or Manual (pins)

The Edit Model dialog's Vision/Reasoning/Jailbreak toggles showed
only the custom row's saved flags, while the tiles and the caps
editor showed detection — so a detected model read as "off" in the
dialog while its eye/brain icons were lit, and a saved "off" never
actually turned a detected capability off (the row caps map is
additive-only). The dialog now offers the two real conditions per
capability, with the same Auto/On/Off select the caps editor uses:

- Auto follows detection and stores nothing; the detected value is
  shown under the field, read from the caps override endpoint.
- On/Off are stored as capability pins — the same store the Model
  capabilities editor writes — merged over the pins already there,
  so fields the dialog does not show survive a save. Saving strips
  the three keys from the row's caps map, so a stale row flag can
  no longer force a capability on behind the pins' back; a stored
  row flag that is on still opens as Manual On, so existing models
  keep their effective behaviour and migrate on their next save.
- Jailbreak joined the pin store (it was the one Edit Model field
  that could not be pinned), which also gives the Model
  capabilities editor a Jailbreak row. The batch paste path keeps
  writing plain row flags, as before.

One compiled-contract assertion in the modal's test followed the
old row-caps spread and now asserts the pin save instead.
