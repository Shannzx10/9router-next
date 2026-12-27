<script lang="ts">
  import { onMount } from 'svelte'
  import {
    api,
    onUnauthorized,
    type APIKey,
    type Combo,
    type ProviderConnection,
    type ProviderNode,
    type Settings
  } from './api/client'
  import AnalyticsView from './components/analytics/AnalyticsView.svelte'
  import CliToolsView from './components/CliToolsView.svelte'
  import CombosView from './components/combos/CombosView.svelte'
  import ConnectionsView from './components/connections/ConnectionsView.svelte'
  import AddProviderFromLinkModal from './components/connections/AddProviderFromLinkModal.svelte'
  import ImportProviderModal from './components/connections/ImportProviderModal.svelte'
  import { parseProviderShareHash, type ProviderShareLink } from './lib/providerShare'
  import OAuthCallbackView from './components/connections/OAuthCallbackView.svelte'
  import EndpointView from './components/EndpointView.svelte'
  import PlaygroundView from './components/PlaygroundView.svelte'
  import LoginView from './components/LoginView.svelte'
  import ModelBreakerView from './components/ModelBreakerView.svelte'
  import MediaKindView from './components/media/MediaKindView.svelte'
  import MediaProviderDetail from './components/media/MediaProviderDetail.svelte'
  import MediaWebView from './components/media/MediaWebView.svelte'
  import QuotaTrackerView from './components/QuotaTrackerView.svelte'
  import SkillsView from './components/SkillsView.svelte'
  import SecurityPanel from './components/security/SecurityPanel.svelte'
  import PoliciesView from './components/policies/PoliciesView.svelte'
  import Sidebar from './components/Sidebar.svelte'
  import UpdateModal from './components/UpdateModal.svelte'
  import type { SystemVersionInfo } from './api/client'
  import Toasts from './lib/ui/Toasts.svelte'
  import AppLoader from './lib/ui/AppLoader.svelte'
  import { notifications } from './lib/notifications'
  import { clearNotifications, syncNotifications } from './lib/notifications.svelte'
  import TerminalView from './components/TerminalView.svelte'
  import TokenSaverView from './components/TokenSaverView.svelte'
  import PromptInjectionView from './components/PromptInjectionView.svelte'
  import TopBar from './components/TopBar.svelte'
  import CommandPalette from './components/CommandPalette.svelte'
  import { parseMediaProvider, parseProviderId, pathToTab, providerPath, mediaProviderPath, TAB_ROUTES, type ActiveTab, type MediaProviderRoute } from './lib/router'
  import { PROVIDER_CATALOG, loadProviderCatalog } from './lib/providers'
  import { getIconPath } from './components/connections/types'
  import { isNavHidden, isNavLinkActive, NAV_ORDER, normalizeHiddenNav, normalizeNavOrder } from './lib/nav'
  import { loadSearchBookmarks } from './lib/searchBookmarks.svelte'
  import { loadSearchRecents, recordRecentPage } from './lib/searchRecents.svelte'
  import { setDisplayCurrency } from './lib/currency.svelte'
  import { applyAnimationLevel } from './lib/displayPrefs'

  let activeTab = $state<ActiveTab>(
    typeof window !== 'undefined' ? pathToTab(window.location.pathname) : 'endpoint'
  )
  let connections = $state<ProviderConnection[]>([])
  let providerNodes = $state<ProviderNode[]>([])
  let combos = $state<Combo[]>([])
  let apiKeys = $state<APIKey[]>([])
  let settings = $state<Settings>({})
  // True once the boot fetch has resolved, so the visibility guard can tell
  // "this deployment stores no hide list" from "the list has not arrived yet".
  let settingsLoaded = $state(false)

  // Feature Visibility: the entries the operator hid, and the arrangement they
  // moved them into. The sidebar and this guard read the same settings
  // (web/src/lib/nav.ts).
  let hiddenNav = $derived(normalizeHiddenNav(settings.navVisibility))
  let navOrder = $derived(normalizeNavOrder(settings.navVisibility))

  // The pinned entries are a per-operator localStorage preference, read once
  // against this build's ids so an entry removed from nav.ts leaves no pin
  // that renders nothing.
  $effect(() => loadSearchBookmarks(NAV_ORDER))
  $effect(() => loadSearchRecents(NAV_ORDER))
  // The search palette's Recent list is fed from here: every tab the
  // operator lands on, however they got there, moves to its front.
  $effect(() => {
    // Alias tabs (keys, terminal, the usage sub-pages) record as the nav
    // entry that represents them, so the recent row is the page's own.
    const navId = NAV_ORDER.find((id) => isNavLinkActive(id as ActiveTab, activeTab)) ?? activeTab
    recordRecentPage(navId, NAV_ORDER)
  })

  // A hidden tab must not stay reachable by its own URL: the panel promises the
  // entry is gone, and a bookmark or a back navigation would otherwise reopen
  // it. Endpoint & Key is never hideable, so the redirect always terminates.
  //
  // The guard waits for the boot fetch: until it resolves `settings` is empty,
  // so the fallback list would bounce a deep link to an entry the operator has
  // since made visible.
  $effect(() => {
    if (!settingsLoaded) return
    if (isNavHidden(activeTab, hiddenNav)) {
      navigate('endpoint', true)
    }
  })

  let isLoading = $state(true)
  // True once loadProviderCatalog() populates PROVIDER_CATALOG, because that
  // array is non-reactive and derived lookups would otherwise stick on empty.
  let catalogLoaded = $state(false)
  let isAuthChecking = $state(true)
  let isAuthenticatedState = $state(false)
  // A share link waiting to be reviewed, and the import surface that fills it.
  // The receiver modal is the only place a link is confirmed and written.
  let pendingAddLinks = $state<ProviderShareLink[]>([])
  let isImportOpen = $state(false)
  let requireLogin = $state(false)
  let isCreateComboOpen = $state(false)
  let isMobileMenuOpen = $state(false)
  // The global search palette. Ctrl+K / Cmd+K anywhere in the dashboard opens
  // it, which is why the listener lives here rather than in a component that
  // would have to be mounted first.
  let isPaletteOpen = $state(false)
  let selectedProviderId = $state<string | null>(
    typeof window !== 'undefined' ? parseProviderId(window.location.pathname) : null
  )
  let selectedMedia = $state<MediaProviderRoute | null>(
    typeof window !== 'undefined' ? parseMediaProvider(window.location.pathname) : null
  )
  // OAuth callback tab (provider redirect target): standalone page, no login
  // gate — it only hands the code over to the dashboard tab via storage.
  let isOAuthCallback = $state(
    typeof window !== 'undefined' && window.location.pathname.replace(/\/+$/, '') === '/callback'
  )

  function navigate(tab: ActiveTab, replace = false, providerId?: string | null) {
    activeTab = tab
    selectedMedia = null
    if (tab === 'connections') {
      selectedProviderId = providerId || null
      const path = providerId ? providerPath(providerId) : TAB_ROUTES.connections
      if (typeof window !== 'undefined' && window.location.pathname !== path) {
        const snapshot = { tab, providerId: providerId ?? null }
        if (replace) {
          window.history.replaceState(snapshot, '', path)
        } else {
          window.history.pushState(snapshot, '', path)
        }
      }
      return
    }
    selectedProviderId = null
    const path = TAB_ROUTES[tab]
    if (typeof window !== 'undefined' && window.location.pathname !== path) {
      const snapshot = { tab }
      if (replace) {
        window.history.replaceState(snapshot, '', path)
      } else {
        window.history.pushState(snapshot, '', path)
      }
    }
  }

  function navigateMediaProvider(kind: string, providerId: string, replace = false) {
    const path = mediaProviderPath(kind, providerId)
    activeTab = pathToTab(path)
    selectedMedia = { kind, providerId }
    selectedProviderId = null
    if (typeof window !== 'undefined' && window.location.pathname !== path) {
      const snapshot = { tab: activeTab, mediaKind: kind, mediaProviderId: providerId }
      if (replace) {
        window.history.replaceState(snapshot, '', path)
      } else {
        window.history.pushState(snapshot, '', path)
      }
    }
  }

  async function loadData() {
    // The provider catalog is the one input no provider view can render without:
    // every card reads its icon, colour and category from it. It is fetched
    // here, inside the authenticated branch, rather than at module scope,
    // because an unauthenticated fetch answers 401 and leaves the catalog empty
    // for the whole session — the login page does not need it, and a fresh
    // install would render an error where the login form belongs.
    try {
      await loadProviderCatalog()
      catalogLoaded = true
    } catch (err) {
      console.error('provider catalog failed to load', err)
    }
    try {
      const [connsRes, nodesRes, combosRes, keysRes, settingsRes] = await Promise.all([
        api.getConnections().catch(() => []),
        api.getProviderNodes().catch(() => []),
        api.getCombos().catch(() => []),
        api.getApiKeys().catch(() => []),
        api.getSettings().catch((): Settings => ({})),
      ])
      connections = connsRes
      providerNodes = nodesRes
      combos = combosRes
      apiKeys = keysRes
      settings = settingsRes
      // Every cost surface reads the display currency from the store, so it is
      // pushed in wherever the settings land.
      setDisplayCurrency(settingsRes.displayCurrency)
    } finally {
      settingsLoaded = true
      isLoading = false
    }
  }

  async function checkAuth() {
    try {
      const authStatus = await api.checkRequireLogin()
      requireLogin = !!authStatus.requireLogin
      if (requireLogin) {
        // When login is required, only the server-verified session cookie is authoritative.
        isAuthenticatedState = !!authStatus.authenticated
        if (!isAuthenticatedState) {
          sessionStorage.removeItem('9router_auth')
          localStorage.removeItem('9router_auth')
        }
      } else {
        isAuthenticatedState = true
      }
    } catch {
      requireLogin = false
      isAuthenticatedState = true
    } finally {
      // An unauthenticated boot has no dashboard data to fetch, so `loadData`
      // will not clear `isLoading`. The login form holds the global loader
      // while it reads `/api/auth/status`, then calls `onReady`, which clears
      // `isLoading`. The login success handler re-arms it for the dashboard's
      // own boot fetch. One loader, not two.
      isAuthChecking = false
    }
  }

  onMount(() => {
    applyAnimationLevel()
    // A share link is read from the fragment on mount, and from the login stash
    // when the redirect to /login lost it. sessionStorage, not localStorage: a
    // pending link must not outlive the tab it was opened in.
    const stashed = sessionStorage.getItem('9router_pending_add')
    if (stashed) sessionStorage.removeItem('9router_pending_add')
    const parsed = parseProviderShareHash(stashed || window.location.hash)
    if (Array.isArray(parsed)) pendingAddLinks = parsed
    else if (parsed) pendingAddLinks = [parsed]
    // ?import=1 opens the paste surface directly. It is stashed for the same
    // reason the fragment is: navigate('login', true) drops the query string, so
    // an operator who arrives unauthenticated would otherwise land on the
    // dashboard instead of the paste surface.
    if (new URLSearchParams(window.location.search).get('import') === '1') {
      sessionStorage.setItem('9router_pending_import', '1')
    }
    if (sessionStorage.getItem('9router_pending_import') === '1') {
      sessionStorage.removeItem('9router_pending_import')
      isImportOpen = true
    }
    // Ctrl+K / Cmd+K opens the search palette from anywhere in the dashboard.
    // The guard on the modifier is what keeps a bare "k" from opening it while
    // the operator types in a field.
    function handlePaletteShortcut(event: KeyboardEvent) {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault()
        isPaletteOpen = !isPaletteOpen
      }
    }
    window.addEventListener('keydown', handlePaletteShortcut)
    const unsubscribeUnauthorized = onUnauthorized(() => {
      isAuthenticatedState = false
      requireLogin = true
      if (activeTab !== 'login') {
        navigate('login', true)
      }
    })

    checkAuth().then(() => {
      if (requireLogin && !isAuthenticatedState) {
        if (activeTab !== 'login') {
          navigate('login', true)
        }
      } else {
        if (activeTab === 'login') {
          navigate('endpoint', true)
        }
        loadData()
      }
    })

    const rawPath = window.location.pathname.replace(/\/+$/, '') || '/'
    if (isAuthenticatedState && (rawPath === '/' || rawPath === '/dashboard')) {
      window.history.replaceState({ tab: activeTab }, '', TAB_ROUTES[activeTab])
    }
    // Old combo deep links (/media-providers/combo/:id) pointed at a detail page
    // that was never implemented; they used to land on the web page with the URL
    // still naming a page that does not exist. Combos are web-only and are managed
    // in a dialog there, so say so and rewrite the address bar.
    if (/\/media-providers\/combo\//.test(rawPath)) {
      window.history.replaceState({ tab: 'media-web' }, '', TAB_ROUTES['media-web'])
      activeTab = 'media-web'
      notifications.info('Combos are managed in a dialog on the Web Fetch & Search page.')
    }

    function handlePopState() {
      activeTab = pathToTab(window.location.pathname)
      selectedProviderId = parseProviderId(window.location.pathname)
      selectedMedia = parseMediaProvider(window.location.pathname)
    }
    window.addEventListener('popstate', handlePopState)

    // Tabs whose own content is drawn from `connections` / `providerNodes`.
    // Every other tab (Usage, Quota, Token Saver, Settings, …) renders
    // nothing from these lists, so the poll below would be re-fetching 28 KB
    // every ten seconds for a page that cannot change.
    const READS_CONNECTIONS: ActiveTab[] = [
      'endpoint',
      'connections',
      'combos',
      'proxy-pools',
      'media-embedding',
      'media-image',
      'media-tts',
      'media-stt',
      'media-video',
      'media-systemone',
      'media-web',
      // Its model picker is drawn from connections/providerNodes.
      'prompt-injection',
    ]
    const interval = setInterval(async () => {
      if (typeof document !== 'undefined' && document.hidden) return
      if (requireLogin && !isAuthenticatedState) return
      // A tab that does not draw these lists gets them from the navigation
      // that leaves it: `loadData()` runs on the way in, so the poll only has
      // to keep an already-visible list fresh.
      if (!READS_CONNECTIONS.includes(activeTab)) return
      try {
        const [connsRes, nodesRes] = await Promise.all([
          api.getConnections().catch(() => null),
          api.getProviderNodes().catch(() => null)
        ])
        if (connsRes) connections = connsRes
        if (nodesRes) providerNodes = nodesRes
      } catch {
        // silent refresh error
      }
    }, 10000)

    return () => {
      clearInterval(interval)
      window.removeEventListener('popstate', handlePopState)
      window.removeEventListener('keydown', handlePaletteShortcut)
      unsubscribeUnauthorized()
    }
  })

  let activeConnectionsCount = $derived(connections.filter((c) => c.isActive === 1).length)
  // Connections whose last probe or request failed. `lastError` is what the
  // detail page reads, so the badge counts the same thing the operator would
  // see there rather than a second opinion about health.
  let failingConnections = $derived(
    connections.filter((c) => c.isActive === 1 && !!c.lastError).length
  )
  let selectedMediaCatalogItem = $derived.by(() => {
    if (!catalogLoaded || !selectedMedia) return null
    return PROVIDER_CATALOG.find((p) => p.id === selectedMedia!.providerId) || null
  })
  // A media deeplink naming a provider the catalog does not know (a typo, or a
  // provider since removed) used to render the kind index silently while the
  // address bar still claimed a detail page that does not exist. Send the
  // operator to the index and rewrite the URL to match.
  $effect(() => {
    if (!catalogLoaded || !selectedMedia || selectedMediaCatalogItem) return
    const tab = pathToTab(`/dashboard/media-providers/${selectedMedia.kind}`)
    const path = TAB_ROUTES[tab]
    if (typeof window !== 'undefined') window.history.replaceState({}, '', path)
    selectedMedia = null
    activeTab = tab
  })
  let selectedProviderMeta = $derived.by(() => {
    if (selectedMedia && selectedMediaCatalogItem) {
      return {
        id: selectedMedia.providerId,
        name: selectedMediaCatalogItem.name || selectedMedia.providerId,
        icon: getIconPath(selectedMedia.providerId)
      }
    }
    if (activeTab !== 'connections' || !selectedProviderId) return null
    const node = providerNodes.find((n) => n.id === selectedProviderId)
    const cat = catalogLoaded
      ? PROVIDER_CATALOG.find((p) => p.id === selectedProviderId)
      : undefined
    return {
      id: selectedProviderId,
      name: node?.name || cat?.name || selectedProviderId,
      icon: getIconPath(selectedProviderId, node?.apiType)
    }
  })
  const pageMeta: Record<ActiveTab, { title: string; description: string }> = {
    login: { title: 'Login', description: 'Authenticate to access 9router-next' },
    endpoint: { title: 'Endpoint & Key', description: 'API endpoint and key configuration' },
    playground: { title: 'Playground', description: 'One chat turn through the gateway, no key needed' },
    connections: { title: 'Providers & Endpoints', description: 'Manage your AI provider connections' },
    combos: { title: 'Combo & Routing', description: 'Model combos and failover strategies' },
    // The two moved tabs are sections of the Usage page, so the TopBar keeps
    // the Usage title and the section's own header below it names the section.
    'usage-cache': { title: 'Usage & Analytics', description: 'Monitor your API usage, token consumption, and request logs' },
    'usage-compression': { title: 'Usage & Analytics', description: 'Monitor your API usage, token consumption, and request logs' },
    analytics: { title: 'Usage & Analytics', description: 'Monitor your API usage, token consumption, and request logs' },
    quota: { title: 'Quota Tracker', description: 'Track and manage your API quota limits' },
    'token-saver': { title: 'Token Saver', description: 'Compress prompts and outputs to save tokens' },
    'cli-tools': { title: 'CLI Tools', description: 'Configure CLI tools and API keys' },
    'media-embedding': { title: 'Embedding Models', description: 'Vector embeddings and semantic retrieval' },
    'media-image': { title: 'Text to Image', description: 'Image generation and transformation models' },
    'media-tts': { title: 'Text to Speech', description: 'Voice synthesis and audio generation models' },
    'media-stt': { title: 'Speech to Text', description: 'Audio transcription and speech recognition models' },
    'media-video': { title: 'Video', description: 'Manage your Video providers' },
    'media-systemone': { title: 'System One', description: 'Structured state evaluation models' },
    'media-web': { title: 'Web Fetch & Search', description: 'Configure web search and scrape tools' },
    'proxy-pools': { title: 'Proxy Pools', description: 'Manage your proxy pool configurations' },
    'model-breakers': { title: 'Model Breakers', description: 'Per-model circuit breakers — see which model is being held back and lift it' },
    skills: { title: 'Agent Skills', description: 'Copy a link and paste to your AI to use 9router-next — no install needed' },
    'console-log': { title: 'Console Log', description: 'Live server console output' },
    terminal: { title: 'Console Log', description: 'Live server console output' },
    settings: { title: 'Settings', description: 'Manage your preferences and configuration' },
    security: {
      title: 'Security',
      description: 'Encrypt provider credentials at rest, and scan prompts for personal data and injection attempts before they leave the gateway',
    },
    policies: { title: 'Policies', description: 'The limits every API key is governed by' },
    developer: { title: 'Developer API', description: 'Scoped tokens for managing keys, policies and combos from other projects' },
    models: { title: 'Models', description: 'What /v1/models offers' },
    jailbreak: { title: 'Persona', description: 'Per-model system-prompt injection and Gemini safety bypass' },
    'prompt-injection': {
      title: 'Prompt Injection',
      description: 'Attach prompts to every request, one API key, one model, or a custom-named variant model',
    },
    keys: { title: 'Endpoint & Key', description: 'API endpoint and key configuration' },
  }

  let isUpdateModalOpen = $state(false)
  let systemUpdateInfo = $state<SystemVersionInfo | null>(null)
  let systemVersion = $state(typeof __APP_VERSION__ !== 'undefined' ? __APP_VERSION__ : '')

  // The sidebar used to carry a second green card for updates. It now
  // publishes the same fact through the header bell, so the sidebar stays
  // navigation only and every actionable warning lives in one place.
  $effect(() => {
    const info = systemUpdateInfo
    if (!info?.hasUpdate) {
      clearNotifications('update')
      return
    }
    syncNotifications('update', [
      {
        id: `update-${info.latestVersion}`,
        severity: 'info',
        title: `Update available: v${info.latestVersion}`,
        message: `You are on v${info.currentVersion || systemVersion || '1.0.0'}. Review the release notes and install when ready.`,
        actionLabel: 'Update now',
        onAction: () => {
          isUpdateModalOpen = true
        },
        dismissible: true,
      },
    ])
    return () => clearNotifications('update')
  })
</script>

{#if isOAuthCallback}
  <OAuthCallbackView />
{:else if isAuthChecking}
  <!-- Blank while auth resolves: the global AppLoader overlay is the one
       loading screen (9router-next), pages no longer grow their own. -->
  <div class="min-h-screen bg-bg"></div>
{:else if (requireLogin && !isAuthenticatedState) || activeTab === 'login'}
  <LoginView
    onReady={() => (isLoading = false)}
    onSuccess={() => {
      isAuthenticatedState = true
      // The login path reached the global loader while there was no session;
      // the dashboard's own boot fetch runs now, so let the loader cover it.
      isLoading = true
      loadData()
      if (activeTab === 'login') {
        navigate('endpoint')
      }
    }}
  />
{:else}
  <div class="flex h-screen w-full overflow-hidden bg-bg text-text-main font-body transition-colors duration-300">
    <Toasts />
    {#if isImportOpen}
      <ImportProviderModal
        isOpen
        onClose={() => {
          isImportOpen = false
          // Drop ?import=1 so a reload does not reopen the modal.
          if (typeof window !== 'undefined' && window.location.search.includes('import=1')) {
            const url = new URL(window.location.href)
            url.searchParams.delete('import')
            window.history.replaceState({ tab: activeTab }, '', url.pathname + url.hash)
          }
        }}
        onImport={(links) => {
          isImportOpen = false
          pendingAddLinks = links
        }}
      />
    {/if}
    {#if pendingAddLinks.length}
      <AddProviderFromLinkModal
        isOpen
        links={pendingAddLinks}
        onClose={() => (pendingAddLinks = [])}
        onDone={(prov, added, skipped) => {
          pendingAddLinks = []
          loadData()
          navigate('connections', false, prov)
          if (added > 0 || skipped > 0) {
            notifications.success(`${added} model(s) added to ${prov}${skipped ? `, ${skipped} skipped` : ''}`)
          } else {
            notifications.success(`Provider ${prov} added`)
          }
        }}
      />
    {/if}
    <!-- Mobile sidebar drawer backdrop -->
    {#if isMobileMenuOpen}
      <div
        class="fixed inset-0 z-40 bg-black/50 backdrop-blur-sm lg:hidden"
        onclick={() => (isMobileMenuOpen = false)}
        onkeydown={(e) => e.key === 'Escape' && (isMobileMenuOpen = false)}
        role="button"
        tabindex="-1"
        aria-label="Close menu backdrop"
      ></div>
    {/if}

    <!-- Left Sidebar -->
    <!-- z-50 is the mobile drawer's layer, above its backdrop at z-40. On
         desktop the wrapper returns to normal flow (lg:static), and an index
         there made it a sibling stacking context above the content column:
         every dialog opened inside <main> painted underneath the sidebar and
         lost its left edge (issue #729). lg:z-auto drops the index exactly
         where the drawer becomes the static column. -->
    <div
      class="fixed inset-y-0 left-0 z-50 lg:static lg:z-auto transition-transform duration-300 transform lg:transform-none {isMobileMenuOpen
        ? 'translate-x-0'
        : '-translate-x-full lg:translate-x-0 pointer-events-none lg:pointer-events-auto'}"
    >
      <Sidebar
        bind:activeTab
        navigate={(tab, replace) => {
          navigate(tab, replace, null)
        }}
        activeConnections={activeConnectionsCount}
        totalConnections={connections.length}
        comboCount={combos.length}
        apiKeyCount={apiKeys.length}
        failingConnections={failingConnections}
        onClose={() => (isMobileMenuOpen = false)}
        bind:updateInfo={systemUpdateInfo}
        hiddenNav={hiddenNav}
        navOrder={navOrder}
        brandName={settings.appName || ''}
        brandLogo={settings.appLogoUrl || ''}
      />
    </div>

    <!-- Global Update Modal & Disconnected Overlay outside of transform containers -->
    <UpdateModal
      bind:isOpen={isUpdateModalOpen}
      updateInfo={systemUpdateInfo}
      currentVersion={systemVersion}
    />
    <!-- Global search: Ctrl+K / Cmd+K, or the button in the top bar. -->
    <CommandPalette
      bind:isOpen={isPaletteOpen}
      onClose={() => (isPaletteOpen = false)}
      onNavigate={(route) => {
        // The palette hands back a route, not a tab: a model row points at the
        // endpoint page and a provider row at the providers page, so the route
        // is the only thing every row has in common.
        window.history.pushState({}, '', route)
        activeTab = pathToTab(route)
        selectedProviderId = parseProviderId(route)
        selectedMedia = parseMediaProvider(route)
      }}
    />

    <!-- Main Viewport (TopBar + Scrollable Canvas) -->
    <div class="flex-1 flex flex-col min-w-0 h-full relative isolate">
      <!-- Faint grid background (upstream landing-grid) -->
      <div class="landing-grid absolute inset-0 pointer-events-none -z-10" aria-hidden="true"></div>

      <TopBar
        {activeTab}
        pageTitle={pageMeta[activeTab]?.title}
        pageDescription={pageMeta[activeTab]?.description}
        selectedProvider={selectedProviderMeta}
        onBackToProviders={() => navigate('connections', false, null)}
        onMenuClick={() => (isMobileMenuOpen = !isMobileMenuOpen)}
        onLogout={() => {
          isAuthenticatedState = false
          navigate('login')
        }}
        onOpenSearch={() => (isPaletteOpen = true)}
        requireLogin={requireLogin}
      />

      <!-- Canvas padding steps down on a phone: p-6/p-10 is a desktop
           register, a 390px viewport gets half of it, and the bottom inset
           keeps the iOS home indicator off the last control. -->
      <main
        class="flex-1 overflow-y-auto custom-scrollbar px-4 py-4 sm:p-6 lg:p-10 pb-safe"
      >
        <div class="max-w-7xl mx-auto">
          <!-- No per-page loading state: the view renders underneath the
               global AppLoader overlay, which stays up until the initial
               data lands (isLoading), so the operator never sees a
               half-populated page or a page-specific spinner. -->
            {#if activeTab === 'endpoint'}
              <EndpointView {apiKeys} {settings} onRefresh={loadData} navigate={(tab) => navigate(tab)} />
            {:else if activeTab === 'playground'}
              <PlaygroundView {connections} {combos} {providerNodes} />
            {:else if activeTab === 'connections'}
              <ConnectionsView
                {connections}
                {providerNodes}
                onRefresh={loadData}
                bind:selectedProviderId
                onSelectProvider={(id) => navigate('connections', false, id)}
                onBackToOverview={() => navigate('connections', false, null)}
                onImport={() => (isImportOpen = true)}
              />
            {:else if activeTab === 'combos'}
              <CombosView {combos} {connections} {providerNodes} onRefresh={loadData} bind:isCreatingOpen={isCreateComboOpen} />
            {:else if activeTab === 'analytics' || activeTab === 'usage-cache' || activeTab === 'usage-compression'}
              <!-- Cache and Compression Analytics are Usage sections (#200);
                   AnalyticsView renders all four sections under one header. -->
              <AnalyticsView {connections} {providerNodes} tab={activeTab} onNavigate={(next) => navigate(next)} />
            {:else if activeTab === 'quota'}
              <QuotaTrackerView {connections} />
            {:else if activeTab === 'token-saver'}
              <TokenSaverView {settings} onRefresh={loadData} />
            {:else if activeTab === 'cli-tools'}
              <CliToolsView {apiKeys} onRefresh={loadData} />
            {:else if activeTab === 'media-embedding'}
              {#if selectedMedia && selectedMediaCatalogItem}
                <MediaProviderDetail
                  provider={selectedMediaCatalogItem}
                  kind="embedding"
                  {connections}
                  {apiKeys}
                  {settings}
                  onBack={() => {
                    selectedMedia = null
                    navigate('media-embedding')
                  }}
                  onRefresh={loadData}
                />
              {:else}
                <MediaKindView
                  {catalogLoaded}
                  kind="embedding"
                  {connections}
                  onRefresh={loadData}
                  onSelectProvider={(k, id) => navigateMediaProvider(k, id)}
                />
              {/if}
            {:else if activeTab === 'media-image'}
              {#if selectedMedia && selectedMediaCatalogItem}
                <MediaProviderDetail
                  provider={selectedMediaCatalogItem}
                  kind="image"
                  {connections}
                  {apiKeys}
                  {settings}
                  onBack={() => {
                    selectedMedia = null
                    navigate('media-image')
                  }}
                  onRefresh={loadData}
                />
              {:else}
                <MediaKindView
                  {catalogLoaded}
                  kind="image"
                  {connections}
                  onRefresh={loadData}
                  onSelectProvider={(k, id) => navigateMediaProvider(k, id)}
                />
              {/if}
            {:else if activeTab === 'media-tts'}
              {#if selectedMedia && selectedMediaCatalogItem}
                <MediaProviderDetail
                  provider={selectedMediaCatalogItem}
                  kind="tts"
                  {connections}
                  {apiKeys}
                  {settings}
                  onBack={() => {
                    selectedMedia = null
                    navigate('media-tts')
                  }}
                  onRefresh={loadData}
                />
              {:else}
                <MediaKindView
                  {catalogLoaded}
                  kind="tts"
                  {connections}
                  onRefresh={loadData}
                  onSelectProvider={(k, id) => navigateMediaProvider(k, id)}
                />
              {/if}
            {:else if activeTab === 'media-stt'}
              {#if selectedMedia && selectedMediaCatalogItem}
                <MediaProviderDetail
                  provider={selectedMediaCatalogItem}
                  kind="stt"
                  {connections}
                  {apiKeys}
                  {settings}
                  onBack={() => {
                    selectedMedia = null
                    navigate('media-stt')
                  }}
                  onRefresh={loadData}
                />
              {:else}
                <MediaKindView
                  {catalogLoaded}
                  kind="stt"
                  {connections}
                  onRefresh={loadData}
                  onSelectProvider={(k, id) => navigateMediaProvider(k, id)}
                />
              {/if}
            {:else if activeTab === 'media-video'}
              {#if selectedMedia && selectedMediaCatalogItem}
                <MediaProviderDetail
                  provider={selectedMediaCatalogItem}
                  kind="video"
                  {connections}
                  {apiKeys}
                  {settings}
                  onBack={() => {
                    selectedMedia = null
                    navigate('media-video')
                  }}
                  onRefresh={loadData}
                />
              {:else}
                <MediaKindView
                  {catalogLoaded}
                  kind="video"
                  {connections}
                  onRefresh={loadData}
                  onSelectProvider={(k, id) => navigateMediaProvider(k, id)}
                />
              {/if}
            {:else if activeTab === 'media-systemone'}
              {#if selectedMedia && selectedMediaCatalogItem}
                <MediaProviderDetail
                  provider={selectedMediaCatalogItem}
                  kind={selectedMedia.kind as any}
                  {connections}
                  {apiKeys}
                  {settings}
                  onBack={() => {
                    selectedMedia = null
                    navigate('media-systemone')
                  }}
                  onRefresh={loadData}
                />
              {:else}
                <MediaKindView
                  {catalogLoaded}
                  kind="systemone"
                  {connections}
                  onRefresh={loadData}
                  onSelectProvider={(k, id) => navigateMediaProvider(k, id)}
                />
              {/if}
            {:else if activeTab === 'media-web'}
              {#if selectedMedia && selectedMediaCatalogItem}
                <MediaProviderDetail
                  provider={selectedMediaCatalogItem}
                  kind={selectedMedia.kind as any}
                  {connections}
                  {apiKeys}
                  {settings}
                  onBack={() => {
                    selectedMedia = null
                    navigate('media-web')
                  }}
                  onRefresh={loadData}
                />
              {:else}
                <MediaWebView
                  {catalogLoaded}
                  {connections}
                  {combos}
                  onRefresh={loadData}
                  onSelectProvider={(kind, id) => navigateMediaProvider(kind, id)}
                />
              {/if}
            {:else if activeTab === 'proxy-pools'}
              {#await import('./components/ProxyPoolsView.svelte') then mod}
                <mod.default />
              {/await}
            {:else if activeTab === 'model-breakers'}
              <ModelBreakerView />
            {:else if activeTab === 'skills'}
              <SkillsView />
            {:else if activeTab === 'console-log' || activeTab === 'terminal'}
              <TerminalView />
            {:else if activeTab === 'settings'}
              {#await import('./components/ProfileSettingsView.svelte') then mod}
                <mod.default {settings} onRefresh={loadData} />
              {/await}
            {:else if activeTab === 'security'}
              <SecurityPanel />
            {:else if activeTab === 'policies'}
              <PoliciesView />
            {:else if activeTab === 'developer'}
              {#await import('./components/DeveloperApiView.svelte') then mod}
                <mod.default />
              {/await}
            {:else if activeTab === 'models'}
              {#await import('./components/ModelsView.svelte') then mod}
                <mod.default navigate={(tab) => navigate(tab)} {providerNodes} />
              {/await}
            {:else if activeTab === 'jailbreak'}
              {#await import('./components/JailbreakView.svelte') then mod}
                <mod.default />
              {/await}
            {:else if activeTab === 'prompt-injection'}
              <PromptInjectionView {connections} {combos} {providerNodes} />
            {/if}
        </div>
      </main>
    </div>
  </div>
{/if}

<!-- The one global loader: covers auth checking and the initial data load,
     then fades out over the fully rendered page. -->
<AppLoader active={isAuthChecking || isLoading} />
