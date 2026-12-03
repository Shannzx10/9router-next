<script lang="ts">
  import { api } from '../api/client'
  import ProviderIcon from './connections/ProviderIcon.svelte'
  import ChangelogModal from './ChangelogModal.svelte'
  import Menu from '../lib/ui/Menu.svelte'
  import MenuItem from '../lib/ui/MenuItem.svelte'
  import NotificationsBell from '../lib/ui/NotificationsBell.svelte'
  import { type ActiveTab } from '../lib/router'
  import { promptInstall, subscribeInstallPrompt } from '../lib/pwa'

  // pageTitle/pageDescription remain in the props type (App.svelte passes
  // them) but are deliberately not destructured: the header no longer
  // renders a page title, so nothing reads them.
  let {
    activeTab = 'endpoint',
    selectedProvider = null,
    onBackToProviders,
    onMenuClick,
    onLogout,
    onOpenSearch,
    requireLogin = false,
  }: {
    activeTab?: ActiveTab
    pageTitle?: string
    pageDescription?: string
    selectedProvider?: { id: string; name: string; icon: string } | null
    onBackToProviders?: () => void
    onMenuClick?: () => void
    onLogout?: () => void
    onOpenSearch?: () => void
    requireLogin?: boolean
  } = $props()

  // The group invite rotates. Everything user-facing points at the redirect
  // page instead, so a revoked link is repaired by editing site/tg.html alone
  // and every already-installed dashboard follows the new one.
  const TELEGRAM_GROUP_URL = 'https://luqman-v1.github.io/9router-go/tg'

  let isDonateOpen = $state(false)
  let isChangelogOpen = $state(false)
  let isLogoutNoticeOpen = $state(false)
  let logoutNoticeButton: HTMLButtonElement | undefined = $state()
  let canInstall = $state(false)

  $effect(() => {
    return subscribeInstallPrompt((available) => {
      canInstall = available
    })
  })
  // Move focus into the dialog so keyboard and screen-reader users land on the
  // explanation rather than the menu trigger that opened it.
  $effect(() => {
    if (isLogoutNoticeOpen) logoutNoticeButton?.focus()
  })

  async function handleLogout() {
    // With Require login off there is no server session to end: the login view
    // would see requireLogin=false and bounce straight back here. Say so where
    // the click happened instead of looking like a failed logout (issue #1218).
    if (!requireLogin) {
      isLogoutNoticeOpen = true
      return
    }
    try {
      await api.logout()
    } catch {}
    if (onLogout) {
      onLogout()
    } else {
      window.location.assign('/login')
    }
  }

</script>

<header
  class="h-16 bg-vibrancy backdrop-blur-xl border-b border-border-subtle px-4 lg:px-8 flex items-center justify-between gap-4 flex-shrink-0 z-20 transition-colors"
>
  <!-- Left: Mobile menu toggle + Dynamic Title & Description -->
  <div class="flex items-center gap-3 min-w-0 flex-1">
    {#if onMenuClick}
      <button
        type="button"
        onclick={onMenuClick}
        class="lg:hidden p-1.5 rounded-lg text-text-muted hover:text-text-main hover:bg-surface-2 transition-colors cursor-pointer"
        aria-label="Toggle menu"
      >
        <span class="material-symbols-outlined text-[22px]">menu</span>
      </button>
    {/if}

    {#if activeTab === 'connections' && selectedProvider}
      <div class="flex items-center gap-2 min-w-0">
        <div class="flex items-center gap-2">
          <button
            type="button"
            onclick={onBackToProviders}
            class="hidden sm:block text-text-muted hover:text-primary transition-colors cursor-pointer text-sm font-normal"
          >
            Providers
          </button>
        </div>
        <div class="flex items-center gap-2 min-w-0">
          <span class="hidden sm:inline material-symbols-outlined text-text-muted text-base">chevron_right</span>
          <div class="flex items-center gap-2 min-w-0">
            <ProviderIcon id={selectedProvider.id} size="sm" />
            <h1 class="text-base lg:text-2xl font-semibold text-text-main tracking-tight truncate">
              {selectedProvider.name}
            </h1>
          </div>
        </div>
      </div>
    {/if}
    <!-- No page icon or title in the header (9router-next): the sidebar and
         the page itself already say where the operator is, so the strip
         carries only the menu toggle and the actions. -->
  </div>

  <!-- Right: one menu. Donate, install, theme, changelog and logout were five
       controls competing for the same strip, and on a phone they wrapped into
       two rows (issue #224). They now live behind a single trigger, which is
       why the separate language dropdown and app-drawer dropdown this file
       used to own are gone. The Language item is gone too: the dashboard ships
       English only, and the item's handler was an empty function, so clicking
       it did nothing (issue #240). -->
  <div class="flex items-center gap-1.5 sm:gap-2 shrink-0">
    <button
      type="button"
      onclick={() => onOpenSearch?.()}
      title="Search models, providers, pages and settings (Ctrl+K)"
      aria-label="Open search"
      class="flex h-[34px] w-[34px] items-center justify-center rounded-full border border-border bg-surface-2 text-text-muted transition-colors hover:border-brand-500/40 hover:text-text-main cursor-pointer"
    >
      <span class="material-symbols-outlined text-[16px] leading-none">search</span>
    </button>
    <!-- App notifications (9router-next): warnings publish to the bell from
         whichever view raises them, instead of rendering as banners inside
         that page. -->
    <NotificationsBell />
    <Menu label="Account and display options" triggerIcon="account_circle" minWidth="15rem">
      <MenuItem label="Donate" icon="volunteer_activism" onSelect={() => (isDonateOpen = true)} />

      {#if canInstall}
        <MenuItem label="Install App" icon="install_desktop" onSelect={promptInstall} />
      {/if}

      <div class="my-1 border-t border-border-subtle" role="separator"></div>

      <MenuItem label="Change Log" icon="history" onSelect={() => (isChangelogOpen = true)} />

      <div class="my-1 border-t border-border-subtle" role="separator"></div>

      <MenuItem label="Logout" icon="logout" danger onSelect={handleLogout} />
    </Menu>
  </div>
</header>

<!-- Escape closes the modal from anywhere on the page. The handler used to sit
     on the backdrop, which never receives focus, so it never fired; a
     <svelte:window> binding is the only place it actually runs. -->
<svelte:window
  onkeydown={(e) => {
    if (e.key !== 'Escape') return
    isDonateOpen = false
    isLogoutNoticeOpen = false
  }}
/>

<!-- Donate Modal — house modal shape, same as the logout notice below. -->
{#if isDonateOpen}
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 backdrop-blur-sm p-4"
    onclick={(e) => {
      if (e.target === e.currentTarget) isDonateOpen = false
    }}
  >
    <div
      class="w-full max-w-lg max-h-[90dvh] overflow-y-auto p-4 sm:p-6 rounded-2xl bg-surface border border-border shadow-2xl space-y-4"
    >
      <div class="flex items-center justify-between pb-3 border-b border-border">
        <h2 class="text-base font-bold text-text-main flex items-center gap-2">
          <span class="material-symbols-outlined text-pink-500">volunteer_activism</span>
          Support 9router-go
        </h2>
        <button
          type="button"
          onclick={() => (isDonateOpen = false)}
          class="text-text-muted hover:text-text-main cursor-pointer"
          aria-label="Close"
        >
          <span class="material-symbols-outlined text-[20px]">close</span>
        </button>
      </div>

      <p class="text-sm text-text-muted leading-relaxed">
        9router-go is a fast, lightweight and open-source high-throughput AI gateway in Go. If 9router-go saves you time and tokens, consider supporting the project!
      </p>

      <!-- Three destinations, stacked rather than tiled: a 2-column grid leaves
           the third card alone on its own row, and a full-width row per link
           reads as a list, which is what these are. -->
      <div class="flex flex-col gap-2.5">
        <a
          href="https://github.com/luqman-v1/9router-go"
          target="_blank"
          rel="noopener noreferrer"
          class="flex items-center gap-3 p-3.5 rounded-lg border border-border bg-surface-2 hover:border-brand-500/40 transition-colors group"
        >
          <div class="size-10 rounded-full flex items-center justify-center bg-brand-500/10 text-brand-500">
            <span class="material-symbols-outlined text-[22px]">star</span>
          </div>
          <div class="min-w-0">
            <div class="text-sm font-semibold text-text-main group-hover:text-brand-500 transition-colors">
              GitHub Repository
            </div>
            <div class="text-xs text-text-muted">Star & contribute on GitHub</div>
          </div>
        </a>

        <a
          href="https://github.com/luqman-v1/9router-go/releases"
          target="_blank"
          rel="noopener noreferrer"
          class="flex items-center gap-3 p-3.5 rounded-lg border border-border bg-surface-2 hover:border-pink-500/40 transition-colors group"
        >
          <div class="size-10 rounded-full flex items-center justify-center bg-pink-500/10 text-pink-500">
            <span class="material-symbols-outlined text-[22px]">rocket_launch</span>
          </div>
          <div class="min-w-0">
            <div class="text-sm font-semibold text-text-main group-hover:text-pink-500 transition-colors">
              Releases & Updates
            </div>
            <div class="text-xs text-text-muted">Latest releases & changelog</div>
          </div>
        </a>

        <!-- Points at the redirect page, not the invite, so a rotated or revoked
             group link is fixed in site/tg.html without shipping a new binary to
             everyone already running one. -->
        <a
          href={TELEGRAM_GROUP_URL}
          target="_blank"
          rel="noopener noreferrer"
          class="flex items-center gap-3 p-3.5 rounded-lg border border-border bg-surface-2 hover:border-sky-600/50 dark:hover:border-sky-400/50 transition-colors group"
        >
          <div class="size-10 rounded-full flex items-center justify-center bg-sky-500/10 text-sky-600 dark:text-sky-400">
            <span class="material-symbols-outlined text-[22px]">send</span>
          </div>
          <div class="min-w-0">
            <div class="text-sm font-semibold text-text-main group-hover:text-sky-700 dark:group-hover:text-sky-400 transition-colors">
              Telegram Group
            </div>
            <div class="text-xs text-text-muted">Release notes, questions, provider issues</div>
          </div>
        </a>
      </div>

      <div class="pt-1">
        <button
          type="button"
          onclick={() => (isDonateOpen = false)}
          class="w-full py-2 px-4 rounded-lg bg-surface-2 hover:bg-surface-3 text-text-main font-semibold text-xs transition cursor-pointer border border-border"
        >
          Close
        </button>
      </div>
    </div>
  </div>
{/if}

<!-- Logout with login disabled: there is no session to end. Styled as the
     house modal (9router-next), same as Create/Edit API Key: dimmed backdrop
     that closes on self-click, header with divider, one full-width action. -->
{#if isLogoutNoticeOpen}
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 backdrop-blur-sm p-4"
    onclick={(e) => {
      if (e.target === e.currentTarget) isLogoutNoticeOpen = false
    }}
  >
    <div
      class="w-full max-w-md max-h-[90dvh] overflow-y-auto p-4 sm:p-6 rounded-2xl bg-surface border border-border shadow-2xl space-y-4"
      role="dialog"
      aria-modal="true"
      aria-labelledby="logout-notice-title"
      aria-describedby="logout-notice-body"
    >
      <div class="flex items-center justify-between pb-3 border-b border-border">
        <h2 id="logout-notice-title" class="flex items-center gap-2 text-base font-bold text-text-main">
          <span class="material-symbols-outlined text-amber-500">lock_open</span>
          Login is not required
        </h2>
        <button
          type="button"
          onclick={() => (isLogoutNoticeOpen = false)}
          class="text-text-muted hover:text-text-main cursor-pointer"
          aria-label="Close"
        >
          <span class="material-symbols-outlined text-[20px]">close</span>
        </button>
      </div>

      <p id="logout-notice-body" class="text-sm text-text-muted leading-relaxed">
        This dashboard is accessible without an account or session. Logout is unavailable while
        <span class="font-semibold text-text-main">Require login</span> is turned off. You can enable
        password protection in <span class="font-semibold text-text-main">Profile → Security &amp; Password</span>.
      </p>

      <div class="pt-1">
        <button
          bind:this={logoutNoticeButton}
          type="button"
          onclick={() => (isLogoutNoticeOpen = false)}
          class="w-full py-2 px-4 rounded-lg bg-brand-500 hover:bg-brand-600 text-white font-semibold text-xs transition cursor-pointer"
        >
          Got it
        </button>
      </div>
    </div>
  </div>
{/if}

<!-- Change Log Modal -->
<ChangelogModal isOpen={isChangelogOpen} onClose={() => (isChangelogOpen = false)} />
