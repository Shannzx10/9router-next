# Provider pages: direct-load reads of not-yet-filled arrays, swept

The provider pages kept losing pieces on a direct URL load that a
detour through another page mysteriously restored. Every case was
the same shape — a one-shot or untriggered read of a list that is
filled asynchronously: the shared catalog array (filled in place),
or the connections/nodes props (empty until the parent's fetch
lands). This sweep audited every reader on /providers* and fixed
the remaining ones:

- The Add API Key modal stays mounted while closed, so its catalog
  item froze on the empty pre-load array: auth type, website,
  regions and the AWS credential form never resolved for the
  session. It now reads the catalog-settled flag like the pages do.
- ProviderArtwork and ProviderIcon resolved the icon path and the
  initials glyph through the catalog with no reactive trigger, so
  tiles mounted before the catalog landed kept the generic OpenAI
  glyph and grey initials. Both leaf components now read the
  settled flag, which fixes every surface that renders them.
- Connection quotas were fetched in a loadData loop over the
  connections prop; on a direct load the prop was still empty and
  no quota was fetched all session. The fetch is now an effect
  keyed on the connections themselves, one request per connection,
  so late-arriving and newly added connections fill in too.
- The suggested-models lookup in loadData read the catalog through
  a derived whose readiness flag flips on a separate continuation;
  it reads the catalog directly now, after the awaited load.

Together with the earlier caps-fetch fix (now unconditional), no
read on the provider pages depends on winning a race against the
catalog or the parent fetch anymore.
