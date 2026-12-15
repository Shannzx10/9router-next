### Added

- **Hoonify is now a built-in API Key provider with per-key models.** Hoonify
  sells per-model token subscriptions: each API key unlocks exactly one
  model, named by that key's own `/v1/models` answer. Instead of one custom
  provider node per key, the operator adds one connection per key under the
  single `hoonify` provider. The gateway discovers each key's model through
  the existing per-connection live catalog, publishes the union under the
  `hoonify/` prefix in `/v1/models`, and routes a model only to a connection
  whose key actually serves it — a model no key serves is refused at
  selection time instead of failing upstream. A key bought for a model the
  registry has never heard of publishes and routes with no code change.
  Known models (`zai-org/GLM-5.3`, `Qwen/Qwen3.6-27B`) carry pinned
  capabilities (1M context; GLM reasoning + tools without vision, Qwen
  vision + tools + reasoning). The mechanism is generic
  (`ProviderMeta.PerKeyModels`), so another per-key provider is a registry
  entry, not new routing code.

  This is an operator-requested feature, not upstream parity: decolua/9router
  has no Hoonify provider and no per-key catalogue concept, so the registry
  entry and the `perKeyModels` flag are additive.
