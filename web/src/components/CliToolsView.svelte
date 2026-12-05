<script lang="ts">
  import { onMount } from 'svelte'
  import { copyToClipboard } from '../lib/clipboard'
  import { api, type APIKey } from '../api/client'
  import Button from '../lib/ui/Button.svelte'
  import Modal from '../lib/ui/Modal.svelte'
  import RibbonLoader from '../lib/ui/RibbonLoader.svelte'
  import HermesToolCard from './cli-tools/HermesToolCard.svelte'
  import CliToolConfigForm from './cli-tools/CliToolConfigForm.svelte'

  interface Props {
    apiKeys?: APIKey[]
    onRefresh?: () => void
  }

  let {
    apiKeys = []
  }: Props = $props()

  let statuses = $state<Record<string, { installed?: boolean; version?: string | null; has9Router?: boolean } | null>>({})
  let isLoading = $state(true)
  let searchQuery = $state('')
  let activeCategory = $state<'all' | 'cli' | 'ide' | 'mitm'>('all')
  let copiedSnippetId = $state<string | null>(null)
  // Modal target for the tool-detail dialog. d8aa5ec3 dropped this declaration
  // while leaving ~20 references behind, so the template threw
  // "ReferenceError: selectedTool is not defined" and the view never rendered
  // past the loading state. tsc does not typecheck .svelte files and the svelte
  // compiler does not scope-check templates, so nothing in CI noticed.
  let selectedTool = $state<ToolItem | null>(null)

  // Claude Code specific settings
  let autoCompactWindow = $state<'default' | '100k' | '150k' | '180k'>('default')
  let enable1mContext = $state(false)
  // SSR fallback uses the Go default port 20130; live origin wins on mount.
  let localOrigin = $state(typeof window !== 'undefined' ? window.location.origin : 'http://localhost:20130')
  const ADAPTER_SUPPORTED_TOOLS = new Set([
    'claude',
    'codex',
    'opencode',
    'droid',
    'crush',
    'kilo',
    'cline',
    'pi',
  ])
  onMount(() => {
    if (typeof window !== 'undefined') {
      localOrigin = window.location.origin
    }
    loadStatuses()
  })

  // What the guide cards paste. With no key on the instance the snippet still
  // has to be shaped like a real config, so it carries an explicit
  // placeholder rather than an empty string (an empty apiKey makes pi treat
  // the provider as unauthenticated) and the card says why it is a placeholder.
  const API_KEY_PLACEHOLDER = '<your-9router-api-key>'
  let snippetApiKey = $derived(apiKeys[0]?.key || API_KEY_PLACEHOLDER)
  let noApiKey = $derived(!apiKeys[0]?.key)

  async function loadStatuses() {
    isLoading = true
    try {
      statuses = await api.getCliToolsStatuses()
    } finally {
      isLoading = false
    }
  }

  interface ToolItem {
    id: string
    name: string
    category: 'cli' | 'ide' | 'mitm'
    description: string
    color: string
    image?: string
    icon?: string
    configType: 'env' | 'settings' | 'guide' | 'mitm'
    envVars?: Record<string, string>
    instructions?: string[]
    defaultKey?: string
  }

  let toolsCatalog = $derived.by((): ToolItem[] => [
    {
      id: 'claude',
      name: 'Claude Code',
      category: 'cli',
      image: '/providers/claude.png',
      description: 'Anthropic Claude Code CLI research & coding agent',
      color: '#D97757',
      configType: 'env',
      envVars: {
        ANTHROPIC_BASE_URL: `${localOrigin}`,
        ANTHROPIC_API_KEY: 'sk-9router-local-token',
        ...(autoCompactWindow !== 'default'
          ? {
              CLAUDE_CODE_AUTO_COMPACT_WINDOW:
                autoCompactWindow === '100k'
                  ? '100000'
                  : autoCompactWindow === '150k'
                    ? '150000'
                    : '180000',
            }
          : {}),
      },
      instructions: [
        `Add to your shell profile (~/.zshrc or ~/.bashrc):`,
        `export ANTHROPIC_BASE_URL="${localOrigin}"`,
        `export ANTHROPIC_API_KEY="<your-api-key>"`,
        ...(autoCompactWindow !== 'default'
          ? [
              `export CLAUDE_CODE_AUTO_COMPACT_WINDOW="${
                autoCompactWindow === '100k'
                  ? '100000'
                  : autoCompactWindow === '150k'
                    ? '150000'
                    : '180000'
              }"`,
            ]
          : []),
        enable1mContext
          ? `Run 'claude --model claude-sonnet-4-6[1m]' (or append [1m] to any supported 1M context model).`
          : `Run 'claude' in any directory to start coding with 9router-next routing.`,
      ],
    },
    {
      id: 'cursor',
      name: 'Cursor IDE',
      category: 'ide',
      image: '/providers/cursor.png',
      description: 'AI-first code editor with OpenAI/Anthropic model support',
      color: '#3B82F6',
      configType: 'settings',
      instructions: [
        'Open Cursor Settings > Models.',
        `Under OpenAI API Key: enter your 9router-next API Key.`,
        `Click Override OpenAI Base URL and enter: ${localOrigin}/v1`,
        'Enable your favorite models in the Cursor model list.',
      ],
    },
    {
      id: 'cline',
      name: 'Cline',
      category: 'ide',
      image: '/providers/cline.png',
      description: 'Autonomous coding agent extension for VS Code',
      color: '#F97316',
      configType: 'settings',
      instructions: [
        'Open Cline extension settings in VS Code.',
        'Select API Provider: "OpenAI Compatible".',
        `Set Base URL: ${localOrigin}/v1`,
        'Set API Key: enter your 9router-next API Key.',
        'Set Model ID: choose any configured model or combo.',
      ],
    },
    {
      id: 'antigravity',
      name: 'Antigravity MITM',
      category: 'mitm',
      image: '/providers/antigravity.png',
      description: 'Google Antigravity IDE proxy & tool uncloaking',
      color: '#4285F4',
      configType: 'mitm',
      instructions: [
        'Antigravity MITM intercepts Google Cloud Code PA traffic transparently.',
        `Point HTTP_PROXY or system proxy to 9router-next on port 20130.`,
        'All tools with _ide suffixes will be seamlessly uncloaked and routed to configured connections.',
      ],
    },
    {
      id: 'kiro',
      name: 'Kiro MITM',
      category: 'mitm',
      image: '/providers/kiro.png',
      description: 'Kiro AI IDE transparent request interception',
      color: '#A855F7',
      configType: 'mitm',
      instructions: [
        'Kiro MITM captures telemetry and auth token exchanges.',
        `Ensure Kiro network routing directs through 9router-next gateway.`,
      ],
    },
    {
      id: 'codex',
      name: 'OpenAI Codex CLI',
      category: 'cli',
      image: '/providers/codex.png',
      description: 'Command line coding assistant and OpenAI client',
      color: '#10B981',
      configType: 'env',
      envVars: {
        OPENAI_BASE_URL: `${localOrigin}/v1`,
        OPENAI_API_KEY: 'sk-9router-local-token',
      },
      instructions: [
        `export OPENAI_BASE_URL="${localOrigin}/v1"`,
        `export OPENAI_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'copilot',
      name: 'GitHub Copilot',
      category: 'ide',
      image: '/providers/copilot.png',
      description: 'GitHub Copilot completions and chat forwarding',
      color: '#6366F1',
      configType: 'guide',
      instructions: [
        'Configurable via VS Code HTTP proxy settings.',
        `Set "http.proxy": "${localOrigin}" in VS Code settings.json.`,
      ],
    },
    {
      id: 'droid',
      name: 'Factory Droid',
      category: 'cli',
      image: '/providers/droid.png',
      description: 'Factory Droid automated software engineering CLI',
      color: '#EC4899',
      configType: 'env',
      envVars: {
        DROID_BASE_URL: `${localOrigin}/v1`,
        DROID_API_KEY: 'sk-9router-local-token',
      },
      instructions: [
        `export DROID_BASE_URL="${localOrigin}/v1"`,
        `export DROID_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'devin',
      name: 'Devin CLI',
      category: 'cli',
      image: '/providers/devin-cli.png',
      description: 'Devin autonomous software engineer terminal CLI',
      color: '#14B8A6',
      configType: 'env',
      envVars: {
        DEVIN_BASE_URL: `${localOrigin}/v1`,
        DEVIN_API_KEY: 'sk-9router-local-token',
      },
      instructions: [
        `export DEVIN_BASE_URL="${localOrigin}/v1"`,
        `export DEVIN_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'hermes',
      name: 'Hermes Agent',
      category: 'cli',
      image: '/providers/hermes.png',
      description: 'Hermes multi-step autonomous agent environment',
      color: '#F59E0B',
      configType: 'env',
      envVars: {
        HERMES_BASE_URL: `${localOrigin}/v1`,
        HERMES_API_KEY: 'sk-9router-local-token',
      },
      instructions: [
        `export HERMES_BASE_URL="${localOrigin}/v1"`,
        `export HERMES_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'openclaw',
      name: 'Open Claw',
      category: 'cli',
      image: '/providers/openclaw.png',
      description: 'Open-source web scraping and agentic tool caller',
      color: '#8B5CF6',
      configType: 'env',
      instructions: [
        `export OPENCLAW_ENDPOINT="${localOrigin}/v1"`,
        `export OPENCLAW_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'kilo',
      name: 'Kilo Code',
      category: 'cli',
      image: '/providers/kilocode.png',
      description: 'Lightweight terminal coding assistant',
      color: '#06B6D4',
      configType: 'env',
      instructions: [
        `export KILO_BASE_URL="${localOrigin}/v1"`,
        `export KILO_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'grok-build',
      name: 'Grok Build',
      category: 'cli',
      image: '/providers/grok-cli.png',
      description: 'xAI Grok build and reasoning terminal suite',
      color: '#E11D48',
      configType: 'env',
      instructions: [
        `export GROK_BASE_URL="${localOrigin}/v1"`,
        `export GROK_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'opencode',
      name: 'OpenCode',
      category: 'cli',
      image: '/providers/opencode.png',
      description: 'Open source AI code engine with native completions',
      color: '#22C55E',
      configType: 'env',
      instructions: [
        `export OPENCODE_BASE_URL="${localOrigin}/v1"`,
        `export OPENCODE_API_KEY="<your-api-key>"`,
      ],
    },
    {
      id: 'cowork',
      name: 'Claude Cowork',
      category: 'ide',
      image: '/providers/claude.png',
      description: 'Claude Desktop MCP server and multi-agent coordination',
      color: '#D97757',
      configType: 'settings',
      instructions: [
        'Add 9router-next MCP servers to your claude_desktop_config.json.',
        `Point MCP endpoints to ${localOrigin}/v1.`,
      ],
    },
    {
      id: 'roo',
      name: 'Roo Code',
      category: 'ide',
      image: '/providers/roo.png',
      description: 'Roo Code VS Code AI assistant',
      color: '#38BDF8',
      configType: 'settings',
      instructions: [
        'In Roo Code provider settings, select OpenAI Compatible.',
        `Base URL: ${localOrigin}/v1`,
        'API Key: enter your 9router-next key.',
      ],
    },
    {
      id: 'continue',
      name: 'Continue.dev',
      category: 'ide',
      image: '/providers/continue.png',
      description: 'Open-source autopilot extension for VS Code & JetBrains',
      color: '#F43F5E',
      configType: 'settings',
      instructions: [
        'In ~/.continue/config.json, configure models with:',
        `"apiBase": "${localOrigin}/v1"`,
        '"apiKey": "<your-api-key>"',
      ],
    },
    {
      id: 'amp',
      name: 'Amp CLI',
      category: 'cli',
      image: '/providers/amp.png',
      color: '#F97316',
      description: 'Sourcegraph Amp coding assistant CLI with 9router-next model aliases',
      configType: 'guide',
      instructions: [
        `export OPENAI_BASE_URL="${localOrigin}/v1"`,
        `export OPENAI_API_KEY="<your-api-key>"`,
        `amp --model "gemini-2.5-pro"`,
      ],
    },
    {
      id: 'qwen',
      name: 'Qwen Code',
      category: 'cli',
      image: '/providers/qwen.png',
      color: '#10B981',
      description: 'Alibaba Qwen Code CLI — supports OpenAI, Anthropic & Gemini providers',
      configType: 'guide',
      instructions: [
        `Configure ~/.qwen/settings.json:`,
        `Set "selectedType": "openai", "baseUrl": "${localOrigin}/v1", "apiKey": "<your-api-key>"`,
      ],
    },
    {
      id: 'deepseek-tui',
      name: 'DeepSeek TUI',
      category: 'cli',
      image: '/providers/deepseek-tui.png',
      color: '#4D6BFE',
      description: 'DeepSeek Terminal Coding Agent (Rust TUI)',
      configType: 'env',
      instructions: [
        `Configure ~/.deepseek/config.toml:`,
        `Set provider to "openai" mode with base_url = "${localOrigin}/v1"`,
      ],
    },
    {
      id: 'jcode',
      name: 'jcode',
      category: 'cli',
      image: '/providers/jcode.png',
      color: '#FF6B35',
      description: 'High-performance Rust-based coding agent harness',
      configType: 'env',
      instructions: [
        `export JCODE_9ROUTER_API_KEY="<your-api-key>"`,
        `Configure [[providers.9router]] with base_url = "${localOrigin}/v1"`,
      ],
    },
    {
      id: 'opendesign',
      name: 'OpenDesign',
      category: 'cli',
      image: '/providers/opendesign.png',
      color: '#7C3AED',
      description: 'OpenDesign — claude.ai/design open-sourced! Agent-native design skills pack',
      configType: 'guide',
      instructions: [
        `/plugin marketplace add manalkaff/opendesign`,
        `/plugin install opendesign@opendesign`,
        `Inherits host agent's model config via 9router-next.`,
      ],
    },
    {
      id: 'pi',
      name: 'Pi',
      category: 'cli',
      image: '/providers/pi.png',
      color: '#111827',
      description: 'pi coding agent — point ~/.pi/agent/models.json at the 9router-next gateway',
      configType: 'settings',
      instructions: [
        `Add a 9router-next provider to ~/.pi/agent/models.json (Windows: %USERPROFILE%\\.pi\\agent\\models.json):`,
        `{"providers":{"9router":{"baseUrl":"${localOrigin}/v1","api":"openai-completions","apiKey":"${snippetApiKey}","models":[{"id":"kr/claude-sonnet-4.5","name":"9router kr/claude-sonnet-4.5","reasoning":true,"contextWindow":200000,"maxTokens":64000}]}}}`,
        noApiKey
          ? `No API key exists yet — open API Keys, create one, then reopen this card. Pasting the line as-is will send "<your-9router-api-key>" upstream and get 401.`
          : `Run 'pi', then /model to pick the model — models.json is re-read without a restart.`,
        `If the model does not show up, set "api" to "openai-responses"; the gateway serves both lanes.`,
        `List every routable id with: curl -s ${localOrigin}/v1/models -H "Authorization: Bearer ${snippetApiKey}"`,
      ],
    },
    {
      id: 'omp',
      name: 'Oh My Pi',
      category: 'cli',
      color: '#7C3AED',
      image: '/providers/omp.png',
      description: 'omp coding agent — register the gateway in ~/.omp/agent/models.yml',
      configType: 'guide',
      instructions: [
        `Add a 9router-next provider to ~/.omp/agent/models.yml (profiles live in ~/.omp/profiles/<name>/agent/):`,
        `providers:\n  9router:\n    baseUrl: ${localOrigin}/v1\n    api: openai-completions\n    authHeader: true\n    apiKey: 9ROUTER_API_KEY\n    models:\n      - id: kr/claude-sonnet-4.5\n        name: 9router kr/claude-sonnet-4.5\n        reasoning: true\n        contextWindow: 200000\n        maxTokens: 64000`,
        noApiKey
          ? `No API key exists yet — open API Keys, create one, then reopen this card; 9ROUTER_API_KEY has to be set to that key before 'omp' can authenticate.`
          : `export 9ROUTER_API_KEY="${snippetApiKey}" before starting 'omp' — the key is read from the environment first, and an unset variable is sent as its literal name.`,
        `Run 'omp', then /model to select the model. 'omp models' lists everything the gateway exposes.`,
        `Use api: openai-responses instead if a model does not stream correctly over Chat Completions.`,
      ],
    },
    {
      id: 'crush',
      name: 'Crush',
      category: 'cli',
      image: '/providers/crush.png',
      color: '#8B5CF6',
      description: 'Crush AI terminal agent — configure ~/.config/crush/crush.json',
      configType: 'guide',
      instructions: [
        `Add 9router-next to your Crush config in ~/.config/crush/crush.json:`,
        `{"providers":{"9router":{"type":"openai-compat","base_url":"${localOrigin}/v1","api_key":"${snippetApiKey}","models":["claude-sonnet-4-6"]}}}`,
        noApiKey
          ? `No API key exists yet — create one in API Keys first, then update "api_key".`
          : `Point your active model to 9router in crush.json or pass --provider 9router on startup.`,
        `List available models: curl -s ${localOrigin}/v1/models -H "Authorization: Bearer ${snippetApiKey}"`,
      ],
    },
    {
      id: 'forge',
      name: 'Forge',
      category: 'cli',
      image: '/providers/forge.png',
      color: '#F97316',
      description: 'Forge AI coding CLI — configure ~/.forge/config.toml',
      configType: 'guide',
      instructions: [
        `Configure 9router-next endpoint under the [openai] section in ~/.forge/config.toml:`,
        `[openai]\nbase_url = "${localOrigin}/v1"\napi_key = "${snippetApiKey}"`,
        noApiKey
          ? `No API key exists yet — create one in API Keys first, then update api_key.`
          : `Run 'forge' to start working with models routed through 9router-next.`,
        `Optionally override model via --model flag or config.toml default_model setting.`,
      ],
    },
    {
      id: 'smelt',
      name: 'Smelt',
      category: 'cli',
      image: '/providers/smelt.svg',
      color: '#E11D48',
      description: 'Smelt terminal coding agent — configure ~/.smelt/config.json',
      configType: 'guide',
      instructions: [
        `Add 9router-next gateway configuration to ~/.smelt/config.json:`,
        `{"baseUrl":"${localOrigin}/v1","apiKey":"${snippetApiKey}","_managedBy":"9router"}`,
        noApiKey
          ? `No API key exists yet — create one in API Keys first, then update "apiKey".`
          : `Launch 'smelt' in your workspace directory to begin.`,
        `Compatible with standard OpenAI completions and Responses endpoints.`,
      ],
    },
    {
      id: 'codewhale',
      name: 'CodeWhale',
      category: 'cli',
      image: '/providers/codewhale.svg',
      color: '#06B6D4',
      description: 'CodeWhale terminal developer suite — configure ~/.codewhale/config.toml',
      configType: 'guide',
      instructions: [
        `Add 9router-next endpoint under [openai] in ~/.codewhale/config.toml:`,
        `[openai]\nbase_url = "${localOrigin}/v1"\napi_key = "${snippetApiKey}"`,
        noApiKey
          ? `No API key exists yet — create one in API Keys first, then update api_key.`
          : `Run 'codewhale' to begin terminal-assisted coding workflows.`,
        `Verify connection with: codewhale check`,
      ],
    },
  ])
  let filteredTools = $derived(
    toolsCatalog.filter((tool) => {
      const matchCategory = activeCategory === 'all' || tool.category === activeCategory
      const matchSearch =
        !searchQuery.trim() ||
        tool.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
        tool.description.toLowerCase().includes(searchQuery.toLowerCase())
      return matchCategory && matchSearch
    })
  )

  const CATEGORY_LABELS: Record<ToolItem['category'], string> = {
    cli: 'CLI agent',
    ide: 'IDE & editor',
    mitm: 'MITM proxy',
  }
  const CONFIG_LABELS: Record<ToolItem['configType'], string> = {
    env: 'Environment',
    settings: 'Settings file',
    guide: 'Settings UI',
    mitm: 'Transparent',
  }
  const CONFIG_ICONS: Record<ToolItem['configType'], string> = {
    env: 'terminal',
    settings: 'tune',
    guide: 'description',
    mitm: 'swap_horiz',
  }

  let connectedCount = $derived(toolsCatalog.filter((tool) => statuses[tool.id]?.has9Router).length)
  let categoryTabs = $derived<Array<{ id: 'all' | ToolItem['category']; label: string; count: number }>>([
    { id: 'all', label: 'All tools', count: toolsCatalog.length },
    { id: 'cli', label: 'CLI agents', count: toolsCatalog.filter((tool) => tool.category === 'cli').length },
    { id: 'ide', label: 'IDE & editors', count: toolsCatalog.filter((tool) => tool.category === 'ide').length },
    { id: 'mitm', label: 'MITM proxies', count: toolsCatalog.filter((tool) => tool.category === 'mitm').length },
  ])

  let effectiveApiKey = $derived(apiKeys[0]?.key || '')

  function copyText(text: string, id: string) {
    copyToClipboard(text)
    copiedSnippetId = id
    setTimeout(() => {
      if (copiedSnippetId === id) copiedSnippetId = null
    }, 2000)
  }

  function getToolStatus(toolId: string) {
    const s = statuses[toolId]
    if (!s) {
      return { label: 'Guide', cls: 'border-sky-500/30 bg-sky-500/10 text-sky-400' }
    }
    if (s.installed) {
      if (s.has9Router) {
        return { label: 'Connected', cls: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-400' }
      }
      return { label: 'Not configured', cls: 'border-amber-500/30 bg-amber-500/10 text-amber-400' }
    }
    return { label: 'Not installed', cls: 'border-border bg-surface-2 text-text-subtle' }
  }
</script>

<div class="flex min-w-0 flex-col gap-4">
  <!-- Page header. Same frame as the Usage, Token saver and Quota pages: icon
       chip, title with a live count, one line of context, and the scan verb on
       the right. The filters keep their own row below, because they narrow the
       catalog rather than act on it. -->
  <div class="overflow-hidden rounded-[14px] border border-border bg-surface shadow-[var(--shadow-soft)]">
    <div class="flex items-start gap-3 px-4 py-3.5 sm:px-5">
      <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
        <span class="material-symbols-outlined text-[18px]" aria-hidden="true">terminal</span>
      </span>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-2">
          <h1 class="text-sm font-semibold text-text-main">CLI &amp; IDE tools</h1>
          <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-semibold text-text-muted">
            {filteredTools.length === toolsCatalog.length
              ? `${toolsCatalog.length} tools`
              : `${filteredTools.length} of ${toolsCatalog.length}`}
          </span>
          {#if connectedCount > 0}
            <span class="inline-flex items-center gap-1 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-2 py-0.5 text-[10px] font-medium text-emerald-400">
              <span class="size-1.5 rounded-full bg-emerald-400"></span>
              {connectedCount} connected
            </span>
          {/if}
        </div>
        <p class="mt-0.5 text-[11px] text-text-muted">
          Point Cursor, Claude Code, Cline and terminal agents at this gateway.
        </p>
      </div>
      <div class="flex shrink-0 items-center gap-1.5">
        <button
          type="button"
          onclick={loadStatuses}
          disabled={isLoading}
          class="inline-flex h-8 items-center gap-1.5 rounded-lg bg-brand-500 px-2 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-brand-600 disabled:opacity-50 sm:px-3"
          title="Re-scan the machine for installed CLI tools and their 9router config"
        >
          {#if isLoading}
            <RibbonLoader class="h-4 w-4 shrink-0" />
          {:else}
            <span class="material-symbols-outlined text-[16px]">refresh</span>
          {/if}
          <span class="hidden sm:inline">{isLoading ? 'Scanning…' : 'Scan tools'}</span>
        </button>
      </div>
    </div>

    <div class="flex flex-col gap-2 border-t border-border-subtle px-4 py-2.5 sm:flex-row sm:items-center sm:justify-between sm:px-5">
      <div class="-mx-1 flex items-center gap-1 overflow-x-auto px-1 sm:mx-0 sm:px-0" role="group" aria-label="Filter tools by category">
        {#each categoryTabs as tab (tab.id)}
          <button
            type="button"
            onclick={() => (activeCategory = tab.id)}
            aria-pressed={activeCategory === tab.id}
            class="flex h-7 shrink-0 items-center gap-1.5 rounded-md border px-2.5 text-[11px] font-medium transition-colors {activeCategory === tab.id
              ? 'border-brand-500/30 bg-brand-500/10 text-brand-500'
              : 'border-transparent text-text-muted hover:bg-surface-2 hover:text-text-main'}"
          >
            {tab.label}
            <span class="text-[10px] tabular-nums text-text-subtle">{tab.count}</span>
          </button>
        {/each}
      </div>

      <div class="relative w-full sm:w-56">
        <span class="material-symbols-outlined pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-[16px] text-text-subtle" aria-hidden="true">search</span>
        <input
          type="text"
          bind:value={searchQuery}
          placeholder="Filter tools…"
          aria-label="Filter tools"
          class="h-8 w-full rounded-lg border border-border bg-surface-2 pl-8 pr-8 text-xs text-text-main placeholder:text-text-subtle focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
        />
        {#if searchQuery}
          <button
            type="button"
            onclick={() => (searchQuery = '')}
            class="absolute right-1.5 top-1/2 flex size-5 -translate-y-1/2 items-center justify-center rounded text-text-subtle transition-colors hover:bg-surface-3 hover:text-text-main"
            aria-label="Clear search"
          >
            <span class="material-symbols-outlined text-[14px]">close</span>
          </button>
        {/if}
      </div>
    </div>
  </div>

  <!-- Tool catalog. Each card is a framed panel with an inset logo tile, the
       live install status, and one footer action, so a row of them reads like
       the rest of the dashboard instead of a tile wall. -->
  {#if filteredTools.length > 0}
    <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2 xl:grid-cols-3">
      {#each filteredTools as tool (tool.id)}
        {@const status = getToolStatus(tool.id)}
        <article class="group flex min-w-0 flex-col overflow-hidden rounded-[10px] border border-border bg-surface transition-colors hover:border-brand-500/40">
          <button
            type="button"
            onclick={() => (selectedTool = tool)}
            class="flex flex-1 flex-col gap-2 p-3.5 text-left focus:outline-none focus-visible:ring-2 focus-visible:ring-brand-500/50"
          >
            <span class="flex items-start gap-2.5">
              <span class="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-border-subtle bg-surface-2 p-1">
                {#if tool.image}
                  <img
                    src={tool.image}
                    alt=""
                    class="size-7 object-contain"
                    onerror={(e) => {
                      const img = e.currentTarget as HTMLElement
                      img.style.display = 'none'
                      const fallback = img.nextElementSibling as HTMLElement
                      if (fallback) fallback.style.display = 'flex'
                    }}
                    loading="lazy"
                    decoding="async"
                  />
                  <span
                    class="hidden size-7 items-center justify-center rounded-md text-[10px] font-bold text-white"
                    style="background-color: {tool.color}"
                  >
                    {tool.name.slice(0, 2).toUpperCase()}
                  </span>
                {:else if tool.icon}
                  <span class="material-symbols-outlined text-[20px]" style="color: {tool.color}">
                    {tool.icon}
                  </span>
                {:else}
                  <span
                    class="flex size-7 items-center justify-center rounded-md text-[10px] font-bold text-white"
                    style="background-color: {tool.color}"
                  >
                    {tool.name.slice(0, 2).toUpperCase()}
                  </span>
                {/if}
              </span>

              <span class="min-w-0 flex-1">
                <span class="flex items-start justify-between gap-2">
                  <span class="truncate text-xs font-semibold text-text-main transition-colors group-hover:text-brand-500">
                    {tool.name}
                  </span>
                  <span class="shrink-0 rounded-full border px-2 py-0.5 text-[10px] font-medium {status.cls}">
                    {status.label}
                  </span>
                </span>
                <span class="mt-0.5 block text-[10px] uppercase tracking-wider text-text-subtle">
                  {CATEGORY_LABELS[tool.category]}
                </span>
              </span>
            </span>

            <span class="line-clamp-2 text-[11px] leading-relaxed text-text-muted">
              {tool.description}
            </span>
          </button>

          <div class="flex items-center justify-between gap-2 border-t border-border-subtle px-3.5 py-2">
            <span class="inline-flex min-w-0 items-center gap-1 text-[10px] text-text-subtle">
              <span class="material-symbols-outlined text-[13px]" aria-hidden="true">{CONFIG_ICONS[tool.configType]}</span>
              <span class="truncate">{CONFIG_LABELS[tool.configType]}</span>
            </span>
            <button
              type="button"
              onclick={() => (selectedTool = tool)}
              class="inline-flex h-9 shrink-0 items-center gap-1 rounded-md border border-border bg-surface-2 px-2.5 text-[11px] font-medium text-text-main transition-colors hover:border-brand-500/40 hover:text-brand-500 focus:outline-none focus-visible:ring-2 focus-visible:ring-brand-500/50 sm:h-7 sm:px-2"
            >
              Configure
              <span class="material-symbols-outlined text-[14px]" aria-hidden="true">arrow_forward</span>
            </button>
          </div>
        </article>
      {/each}
    </div>
  {:else}
    <div class="flex flex-col items-center justify-center gap-2 rounded-[14px] border border-dashed border-border px-4 py-12 text-center">
      <span class="material-symbols-outlined text-[28px] text-text-subtle">search_off</span>
      <p class="text-xs font-medium text-text-main">No tools match this filter</p>
      <p class="text-[11px] text-text-muted">Try another search term, or show every category again.</p>
      <Button
        variant="ghost"
        size="sm"
        onclick={() => {
          searchQuery = ''
          activeCategory = 'all'
        }}
      >
        Reset filters
      </Button>
    </div>
  {/if}
</div>

{#snippet cliToolsFooter()}
  <div class="flex w-full flex-wrap items-center justify-between gap-2">
    <span class="inline-flex min-w-0 items-center gap-1.5 font-mono text-[11px] text-text-subtle">
      <span class="material-symbols-outlined text-[14px] text-brand-500" aria-hidden="true">key</span>
      <span class="truncate">
        Active token: {noApiKey ? 'none created' : `${effectiveApiKey.slice(0, 10)}••••`}
      </span>
    </span>
    <Button onclick={() => (selectedTool = null)}>Done</Button>
  </div>
{/snippet}

<!-- MODAL: Tool configuration. The shared Modal owns the shell, Escape and
     scroll lock; this view only supplies the tool banner and the body. -->
<Modal
  isOpen={!!selectedTool}
  title={selectedTool?.name ?? ''}
  icon="tune"
  size="xl"
  onClose={() => (selectedTool = null)}
  footer={cliToolsFooter}
>
  {#if selectedTool}
    {@const status = getToolStatus(selectedTool.id)}
    <div class="flex flex-col gap-4">
      <div class="flex items-start gap-3 rounded-lg border border-border bg-surface-2/40 p-3">
        <span class="flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-border-subtle bg-surface p-1">
          {#if selectedTool.image}
            <img
              src={selectedTool.image}
              alt=""
              class="size-8 object-contain"
              onerror={(e) => {
                const img = e.currentTarget as HTMLElement
                img.style.display = 'none'
                const fallback = img.nextElementSibling as HTMLElement
                if (fallback) fallback.style.display = 'flex'
              }}
              loading="lazy"
              decoding="async"
            />
            <span
              class="hidden size-8 items-center justify-center rounded-md text-[11px] font-bold text-white"
              style="background-color: {selectedTool.color}"
            >
              {selectedTool.name.slice(0, 2).toUpperCase()}
            </span>
          {:else if selectedTool.icon}
            <span class="material-symbols-outlined text-[22px]" style="color: {selectedTool.color}">
              {selectedTool.icon}
            </span>
          {:else}
            <span
              class="flex size-8 items-center justify-center rounded-md text-[11px] font-bold text-white"
              style="background-color: {selectedTool.color}"
            >
              {selectedTool.name.slice(0, 2).toUpperCase()}
            </span>
          {/if}
        </span>

        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-1.5">
            <span class="rounded-full border px-2 py-0.5 text-[10px] font-medium {status.cls}">{status.label}</span>
            <span class="rounded-full border border-border bg-surface px-2 py-0.5 text-[10px] text-text-subtle">
              {CATEGORY_LABELS[selectedTool.category]}
            </span>
            <span class="rounded-full border border-border bg-surface px-2 py-0.5 text-[10px] text-text-subtle">
              {CONFIG_LABELS[selectedTool.configType]}
            </span>
          </div>
          <p class="mt-1 text-[11px] leading-relaxed text-text-muted">{selectedTool.description}</p>
        </div>
      </div>

      <!-- Hermes has per-profile settings the generic env snippet cannot express. -->
      {#if selectedTool.id === 'hermes'}
        <HermesToolCard installed={!!statuses.hermes?.installed} {apiKeys} />
      {:else if ADAPTER_SUPPORTED_TOOLS.has(selectedTool.id)}
        <CliToolConfigForm
          toolId={selectedTool.id}
          toolName={selectedTool.name}
          {apiKeys}
          installed={!!statuses[selectedTool.id]?.installed}
          has9Router={!!statuses[selectedTool.id]?.has9Router}
          envVars={selectedTool.envVars}
          instructions={selectedTool.instructions}
          onStatusChange={loadStatuses}
        />
      {:else}
        {#if selectedTool.envVars}
          <div class="overflow-hidden rounded-lg border border-border">
            <div class="flex items-center justify-between gap-2 border-b border-border-subtle bg-surface-2/40 px-3 py-2">
              <span class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Environment variables</span>
              <button
                type="button"
                onclick={() => {
                  const lines = Object.entries(selectedTool?.envVars || {})
                    .map(([k, v]) => `export ${k}="${k.includes('KEY') ? snippetApiKey : v}"`)
                    .join('\n')
                  copyText(lines, 'all-env')
                }}
                class="inline-flex h-6 items-center gap-1 rounded-md border border-border bg-surface px-2 text-[10px] font-medium text-text-muted transition-colors hover:text-text-main"
              >
                <span class="material-symbols-outlined text-[13px]" aria-hidden="true">
                  {copiedSnippetId === 'all-env' ? 'check' : 'content_copy'}
                </span>
                {copiedSnippetId === 'all-env' ? 'Copied' : 'Copy all'}
              </button>
            </div>
            <div class="space-y-1 bg-surface px-3 py-2.5 font-mono text-[11px] leading-relaxed text-text-main select-all">
              {#each Object.entries(selectedTool.envVars) as [key, val]}
                <div class="flex items-center justify-between gap-2">
                  <span class="min-w-0 break-all text-text-muted">export {key}="<span class="text-brand-400">{key.includes('KEY') ? snippetApiKey : val}</span>"</span>
                  <button
                    type="button"
                    onclick={() => copyText(`export ${key}="${key.includes('KEY') ? snippetApiKey : val}"`, key)}
                    class="flex size-6 shrink-0 items-center justify-center rounded text-text-subtle transition-colors hover:bg-surface-2 hover:text-text-main"
                    title="Copy this variable"
                    aria-label="Copy {key}"
                  >
                    <span class="material-symbols-outlined text-[13px]">
                      {copiedSnippetId === key ? 'check' : 'content_copy'}
                    </span>
                  </button>
                </div>
              {/each}
            </div>
          </div>
        {/if}

        {#if selectedTool.instructions}
          <div class="space-y-1.5">
            <h3 class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Setup steps</h3>
            {#each selectedTool.instructions as step, idx}
              <div class="flex items-start gap-2 rounded-lg border border-border-subtle bg-surface-2/30 px-2.5 py-2">
                <span class="mt-0.5 flex size-4 shrink-0 items-center justify-center rounded-full bg-brand-500/10 text-[9px] font-bold text-brand-500">
                  {idx + 1}
                </span>
                <span class="min-w-0 flex-1 whitespace-pre-wrap break-words text-[11px] leading-relaxed text-text-muted select-text">
                  {step}
                </span>
              </div>
            {/each}
          </div>
        {/if}
      {/if}
    </div>
  {/if}
</Modal>
