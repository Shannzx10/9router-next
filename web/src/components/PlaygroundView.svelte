<script lang="ts">
  import { api, type APIKey, type Combo, type ModelCaps, type ProviderConnection, type ProviderNode } from '../api/client'
  import ModelPickerModal from './combos/ModelPickerModal.svelte'
  import SourceFavicon from './connections/SourceFavicon.svelte'
  import ScrollFade from './ScrollFade.svelte'
  import { portal } from '../lib/ui/portal'
  import { highlightCodeHtml, renderMarkdown } from '../lib/markdown'
  import { getModelsByProviderId } from '../lib/models'
  import { copyToClipboard } from '../lib/clipboard'

  /**
   * The Playground: a conversation with any model the gateway routes, from the
   * dashboard session, through the engine's own dispatch.
   *
   * The turn reaches the gateway the way a client's does (the same
   * `HandleChatCompletions` path the Gemini surface takes), so routing, combo
   * fallback, personas, the limiter and usage accounting are production code
   * rather than a parallel implementation that can drift.
   *
   * `keyId` scopes every turn: the usage rows are attributed to that key, its
   * budget is spent, and its model allowlist is enforced by the gate the public
   * lane uses. No key is the global scope — a keyless caller, billed to nothing.
   *
   * The conversation lives in this component's state and nowhere else. It is
   * deliberately not persisted: no localStorage, no sessionStorage, no rows.
   * Reloading the page starts a fresh conversation, and the only thing a turn
   * writes on the server is the usage row its own attribution requires.
   */

  interface Props {
    classes?: string
    connections?: ProviderConnection[]
    combos?: Combo[]
    providerNodes?: ProviderNode[]
  }

  type AttachmentKind = 'image' | 'text' | 'pdf'
  interface AttachedFile {
    id: string
    name: string
    kind: AttachmentKind
    mime: string
    size: number
    /** Data URL for an image or PDF, raw text for a text file. */
    payload: string
  }

  interface Source {
    title: string
    url: string
    snippet?: string
  }

  interface Turn {
    role: 'user' | 'assistant'
    content: string
    /** What actually went on the wire when it differs from `content` (multimodal parts). */
    wire?: unknown
    /** Files the user attached to this turn, for the bubble previews. */
    files?: {
      name: string
      kind: AttachmentKind
      /** Data URL for an image or PDF. */
      preview?: string
      content?: string
      mime?: string
      size?: number
    }[]
    /** Web sources the reply leaned on, for the badge under it. */
    sources?: Source[]
    /** Every reply this turn has produced (retries append; the pager switches). */
    versions?: ReplyVersion[]
    /** Index into `versions` currently displayed. */
    versionIndex?: number
    /** Every user message version this turn has produced (edits append). */
    userVersions?: UserVersion[]
    userVersionIndex?: number
    /** The rendered markdown of an assistant turn, kept beside the source. */
    html?: string
    reasoning?: string
    /** Set on an assistant turn while its stream is still arriving. */
    pending?: boolean
    /** Set when the turn failed or was stopped, so the card says which. */
    note?: string
    ms?: number
    model?: string
    tokens?: number | null
    finish?: string
  }

  interface ReplyVersion {
    content: string
    reasoning?: string
    sources?: Source[]
    model?: string
    tokens?: number | null
    finish?: string
    ms?: number
    note?: string
  }
  interface UserVersion {
    content: string
    wire?: unknown
    files?: {
      name: string
      kind: AttachmentKind
      preview?: string
      content?: string
      mime?: string
      size?: number
    }[]
    /** Which assistant reply version belongs to this edited user message. */
    replyVersionIndex?: number
  }

  /**
   * How an assistant reply is shown: as the model wrote it, or as the
   * markdown it wrote it in.
   *
   * Markdown is the default because a model answer is markdown in practice,
   * and the raw asterisks and backticks are noise. Raw stays one click away
   * because rendering is lossy: the exact text is what goes back to the model
   * on the next turn and what the operator copies.
   */
  type ReplyView = 'markdown' | 'raw'


  let { classes = '', connections = [], combos = [], providerNodes = [] }: Props = $props()

  let modelId = $state('')
  let keyId = $state('')
  let prompt = $state('')
  let turns = $state<Turn[]>([])
  let replyView = $state<ReplyView>('markdown')
  // Generation settings. `null` means "not sent": the provider's own default
  // applies, which is what a playground is for. Nothing is persisted, like
  // the conversation itself.
  interface GenSettings {
    system: string
    temperature: number | null
    topP: number | null
    maxTokens: number | null
    topK: number | null
    presencePenalty: number | null
    frequencyPenalty: number | null
    seed: number | null
    stop: string
  }
  const DEFAULT_GEN: GenSettings = {
    system: '',
    temperature: null,
    topP: null,
    maxTokens: null,
    topK: null,
    presencePenalty: null,
    frequencyPenalty: null,
    seed: null,
    stop: '',
  }
  type NumericParam = 'maxTokens' | 'topK' | 'presencePenalty' | 'frequencyPenalty' | 'seed'
  const NUMERIC_PARAMS: { key: NumericParam; label: string }[] = [
    { key: 'maxTokens', label: 'Max tokens' },
    { key: 'topK', label: 'Top K' },
    { key: 'presencePenalty', label: 'Presence' },
    { key: 'frequencyPenalty', label: 'Frequency' },
    { key: 'seed', label: 'Seed' },
  ]
  let gen = $state<GenSettings>({ ...DEFAULT_GEN })
  let copiedTurn = $state<number | null>(null)
  type PreviewState =
    | { kind: 'image'; src: string; name: string }
    | { kind: 'file'; name: string; text: string; mime?: string; size?: number; previewable: boolean }
    | { kind: 'pdf'; name: string; src: string; size?: number }
  let lightbox = $state<PreviewState | null>(null)
  let showSettings = $state(false)
  const TEXT_EXTENSIONS = new Set([
    'txt', 'text', 'md', 'markdown', 'json', 'jsonc', 'csv', 'tsv', 'log', 'xml',
    'yaml', 'yml', 'toml', 'ini', 'conf', 'env', 'js', 'mjs', 'cjs', 'jsx', 'ts',
    'tsx', 'py', 'sh', 'bash', 'zsh', 'sql', 'go', 'html', 'htm', 'css', 'scss',
    'less', 'java', 'c', 'h', 'cpp', 'cc', 'cs', 'rs', 'rb', 'php', 'swift', 'kt',
    'dart', 'svg', 'vue', 'svelte', 'gitignore', 'dockerfile',
  ])
  function fileExtension(name: string): string {
    const base = name.split(/[\\/]/).pop() ?? name
    const dot = base.lastIndexOf('.')
    return dot > 0 ? base.slice(dot + 1).toLowerCase() : base.toLowerCase()
  }
  function formatBytes(bytes?: number): string {
    if (bytes == null || !Number.isFinite(bytes)) return ''
    if (bytes < 1024) return `${bytes} B`
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
  }
  function looksBinary(text: string): boolean {
    const sample = text.slice(0, 4096)
    let bad = 0
    for (let i = 0; i < sample.length; i++) {
      const code = sample.charCodeAt(i)
      if (code === 0xfffd) return true
      if (code < 32 && code !== 9 && code !== 10 && code !== 13) bad++
    }
    return sample.length > 0 && bad / sample.length > 0.05
  }
  function isPreviewableText(name: string, text: string, mime?: string): boolean {
    const ext = fileExtension(name)
    const mimeText =
      (mime ?? '').startsWith('text/') ||
      /(json|xml|javascript|ecmascript|yaml|x-sh|x-httpd-php|sql|csv)/i.test(mime ?? '') ||
      TEXT_EXTENSIONS.has(ext)
    return mimeText && !looksBinary(text)
  }
  function openLightbox(src: string, name: string): void {
    lightbox = { kind: 'image', src, name }
  }
  function openPdfPreview(name: string, src: string, size?: number): void {
    lightbox = { kind: 'pdf', name, src, size }
  }
  function openFilePreview(file: { name: string; text: string; mime?: string; size?: number }): void {
    lightbox = {
      kind: 'file',
      name: file.name,
      text: file.text,
      mime: file.mime,
      size: file.size,
      previewable: isPreviewableText(file.name, file.text, file.mime),
    }
  }
  $effect(() => {
    if (!lightbox) return
    const onEsc = (ev: KeyboardEvent) => {
      if (ev.key === 'Escape') lightbox = null
    }
    document.addEventListener('keydown', onEsc)
    return () => document.removeEventListener('keydown', onEsc)
  })
  // Which reply's sources panel is open (index into turns), like the
  // reference's CitationsCluster: one open at a time, closed by a second
  // click, an outside click or Escape.
  let openSources = $state<number | null>(null)
  // Where the pill was when the popover opened: the portalled panel is fixed,
  // so it cannot inherit the pill's position from the DOM. It opens downward
  // unless the lower half of the screen has no room for it.
  let sourceAnchor = $state<{ left: number; top: number; bottom: number; vw: number; vh: number } | null>(null)
  function toggleSources(event: MouseEvent, index: number): void {
    if (openSources === index) {
      openSources = null
      return
    }
    const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
    sourceAnchor = { left: rect.left, top: rect.top, bottom: rect.bottom, vw: window.innerWidth, vh: window.innerHeight }
    openSources = index
  }
  // The sources panel is a sheet on phones and a popover above them. A CSS
  // breakpoint cannot switch a portalled element's anchor, so the branch is
  // explicit: the sheet portals to <body>, the popover stays beside its pill.
  let isPhone = $state(false)
  $effect(() => {
    const mq = window.matchMedia('(max-width: 767px)')
    const sync = () => (isPhone = mq.matches)
    sync()
    mq.addEventListener('change', sync)
    return () => mq.removeEventListener('change', sync)
  })
  $effect(() => {
    if (openSources === null) return
    const onOutside = (ev: MouseEvent) => {
      const el = ev.target as HTMLElement | null
      if (!el?.closest('[data-sources-panel]')) openSources = null
    }
    const onEsc = (ev: KeyboardEvent) => {
      if (ev.key === 'Escape') openSources = null
    }
    document.addEventListener('mousedown', onOutside)
    document.addEventListener('keydown', onEsc)
    return () => {
      document.removeEventListener('mousedown', onOutside)
      document.removeEventListener('keydown', onEsc)
    }
  })
  function hostOf(url: string): string {
    try {
      return new URL(url).host.replace(/^www\./, '')
    } catch {
      return url
    }
  }
  let showArtifacts = $state(false)
  let artifactIndex = $state(0)
  let artifactView = $state<'code' | 'preview'>('code')
  let copiedArtifact = $state<number | null>(null)
  let editingTurnIndex = $state<number | null>(null)
  let editDraft = $state('')
  let copiedUserTurn = $state<number | null>(null)
  // ---- Attachments, web search, artifacts ----
  let attachments = $state<AttachedFile[]>([])
  let fileInputEl = $state<HTMLInputElement | null>(null)
  let webSearch = $state(false)
  let searching = $state(false)
  let searchError = $state('')
  const MAX_FILE_BYTES = 4 * 1024 * 1024

  interface Artifact {
    turn: number
    lang: string
    code: string
  }
  const CODE_EXTENSIONS: Record<string, string> = {
    javascript: 'js',
    js: 'js',
    jsx: 'jsx',
    typescript: 'ts',
    ts: 'ts',
    tsx: 'tsx',
    python: 'py',
    py: 'py',
    markdown: 'md',
    md: 'md',
    bash: 'sh',
    shell: 'sh',
    sh: 'sh',
    zsh: 'sh',
    yaml: 'yml',
    yml: 'yml',
    rust: 'rs',
    rs: 'rs',
    ruby: 'rb',
    csharp: 'cs',
    cs: 'cs',
    'c++': 'cpp',
    cpp: 'cpp',
    html: 'html',
    htm: 'html',
    text: 'txt',
    txt: 'txt',
  }
  function artifactExtension(lang: string): string {
    const key = lang.trim().toLowerCase()
    return CODE_EXTENSIONS[key] ?? (key || 'txt')
  }
  function artifactFileName(lang: string, index: number): string {
    return `artifact-${index + 1}.${artifactExtension(lang)}`
  }
  function artifactIcon(lang: string): string {
    switch (artifactExtension(lang)) {
      case 'html':
        return 'html'
      case 'css':
      case 'scss':
        return 'css'
      case 'js':
      case 'jsx':
      case 'ts':
      case 'tsx':
        return 'javascript'
      case 'json':
      case 'yml':
      case 'yaml':
        return 'data_object'
      case 'md':
        return 'article'
      case 'svg':
        return 'image'
      default:
        return 'code'
    }
  }
  type ArtifactPreviewKind = 'html' | 'svg' | 'markdown'
  function artifactPreviewKind(lang: string): ArtifactPreviewKind | null {
    const key = lang.trim().toLowerCase()
    if (key === 'html' || key === 'htm') return 'html'
    if (key === 'svg') return 'svg'
    if (key === 'markdown' || key === 'md') return 'markdown'
    return null
  }
  function artifactPreviewDoc(artifact: Artifact): string {
    if (artifactPreviewKind(artifact.lang) === 'svg') {
      return `<!doctype html><html><head><style>html,body{height:100%;margin:0;display:grid;place-items:center;background:#fff}svg{max-width:100%;max-height:100%}</style></head><body>${artifact.code}</body></html>`
    }
    return artifact.code
  }
  // One text node instead of one element per line: the gutter stays aligned
  // with the code post by sharing its fixed 20px line-height.
  function artifactLineNumbers(lineCount: number): string {
    let out = '1'
    for (let i = 2; i <= lineCount; i++) out += `\n${i}`
    return out
  }
  // Every fenced block in an assistant reply, newest reply last: the
  // workspace lists what the model produced as files you can copy or save.
  let artifacts = $derived.by((): Artifact[] => {
    const out: Artifact[] = []
    turns.forEach((turn, index) => {
      if (turn.role !== 'assistant') return
      const re = /```([\w+-]*)\n([\s\S]*?)```/g
      let match: RegExpExecArray | null
      while ((match = re.exec(turn.content)) !== null) {
        out.push({ turn: index, lang: match[1] || 'text', code: match[2] })
      }
    })
    return out
  })
  let activeArtifactIndex = $derived(Math.max(0, Math.min(artifactIndex, artifacts.length - 1)))
  let activeArtifact: Artifact = $derived(
    artifacts[activeArtifactIndex] ?? { turn: 0, lang: 'text', code: '' },
  )
  let activeArtifactPreview = $derived(artifactPreviewKind(activeArtifact.lang))
  let activeArtifactLines = $derived(activeArtifact.code.split('\n').length)
  let activeArtifactHighlight = $derived(
    highlightCodeHtml(activeArtifact.code, artifactExtension(activeArtifact.lang)),
  )
  function openArtifacts(index?: number): void {
    if (artifacts.length === 0) return
    artifactIndex = index ?? artifacts.length - 1
    artifactView = 'code'
    showArtifacts = true
  }
  function selectArtifact(index: number): void {
    artifactIndex = index
    if (!artifacts[index] || !artifactPreviewKind(artifacts[index].lang)) artifactView = 'code'
  }
  async function copyArtifact(artifact: Artifact, index: number): Promise<void> {
    if (!(await copyToClipboard(artifact.code))) return
    copiedArtifact = index
    window.setTimeout(() => {
      if (copiedArtifact === index) copiedArtifact = null
    }, 1500)
  }
  $effect(() => {
    if (!showArtifacts) return
    const onEsc = (ev: KeyboardEvent) => {
      if (ev.key === 'Escape') showArtifacts = false
    }
    document.addEventListener('keydown', onEsc)
    return () => document.removeEventListener('keydown', onEsc)
  })

  function isPdfFile(file: File): boolean {
    return file.type === 'application/pdf' || fileExtension(file.name) === 'pdf'
  }
  function readFile(file: File): Promise<AttachedFile | string> {
    return new Promise((resolve) => {
      const reader = new FileReader()
      const isImage = file.type.startsWith('image/')
      const isPdf = !isImage && isPdfFile(file)
      reader.onerror = () => resolve(`${file.name} could not be read.`)
      reader.onload = () =>
        resolve({
          id: crypto.randomUUID(),
          name: file.name,
          kind: isImage ? 'image' : isPdf ? 'pdf' : 'text',
          mime: file.type || (isPdf ? 'application/pdf' : ''),
          size: file.size,
          payload: String(reader.result ?? ''),
        })
      if (isImage || isPdf) reader.readAsDataURL(file)
      else reader.readAsText(file)
    })
  }
  async function onFilesPicked(e: Event): Promise<void> {
    const input = e.currentTarget as HTMLInputElement
    const files = Array.from(input.files ?? [])
    input.value = ''
    for (const file of files) {
      const isImage = file.type.startsWith('image/')
      const isPdf = !isImage && isPdfFile(file)
      if (isImage && visionBlocked) {
        error = `${modelLabel} doesn't support image attachments. Pick a vision model to attach images.`
        continue
      }
      if (isPdf && pdfBlocked) {
        error = `${modelLabel} doesn't support PDF attachments. Pick a model with PDF support to attach this file.`
        continue
      }
      if (file.size > MAX_FILE_BYTES) {
        error = `${file.name} is larger than 4 MB.`
        continue
      }
      const read = await readFile(file)
      if (typeof read === 'string') error = read
      else attachments = [...attachments, read]
    }
  }
  // OpenAI-style content parts: images stay images, PDFs ride as OpenAI file
  // blocks (Claude/Gemini lanes translate them to document/inlineData), text
  // files ride as text.
  function userContent(text: string): unknown {
    if (attachments.length === 0) return text
    const parts: unknown[] = []
    for (const a of attachments) {
      if (a.kind === 'image') {
        parts.push({ type: 'image_url', image_url: { url: a.payload } })
      } else if (a.kind === 'pdf') {
        parts.push({ type: 'file', file: { filename: a.name, file_data: a.payload } })
      } else {
        parts.push({ type: 'text', text: `Attached file ${a.name}:\n${a.payload}` })
      }
    }
    parts.push({ type: 'text', text })
    return parts
  }

  /** One gateway web-search call; returns the digest and the sources. */
  async function searchWeb(query: string): Promise<{ context: string; sources: Source[] } | null> {
    const res = await fetch('/api/playground/search', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ query, max_results: 5 }),
    })
    if (!res.ok) throw new Error(`web search answered ${res.status}`)
    const body = (await res.json()) as Record<string, unknown>
    const raw =
      (Array.isArray(body.results) && body.results) ||
      (Array.isArray(body.data) && body.data) ||
      (Array.isArray(body.items) && body.items) ||
      []
    const sources: Source[] = []
    const lines: string[] = []
    for (const item of raw) {
      if (!item || typeof item !== 'object') continue
      const row = item as Record<string, unknown>
      const title = String(row.title ?? row.name ?? '')
      const url = String(row.url ?? row.link ?? row.href ?? '')
      const snippet = String(row.content ?? row.snippet ?? row.description ?? '').slice(0, 400)
      if (!url && !title) continue
      // Every result feeds the pill; only the first few feed the prompt digest,
      // which is a context budget, not a display cap.
      sources.push({ title: title || url, url, snippet: snippet || undefined })
      if (lines.length < 10) {
        lines.push(`- ${title || url}${url ? ` (${url})` : ''}${snippet ? `: ${snippet}` : ''}`)
      }
    }
    if (lines.length === 0) return null
    return {
      context: `Web search results for "${query}" (fetched ${new Date().toISOString()}):\n${lines.join('\n')}`,
      sources,
    }
  }

  function downloadArtifact(a: Artifact, index: number): void {
    const blob = new Blob([a.code], { type: 'text/plain' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = artifactFileName(a.lang, index)
    link.click()
    URL.revokeObjectURL(url)
  }
  let genTouched = $derived(JSON.stringify(gen) !== JSON.stringify(DEFAULT_GEN))

  function resetGen(): void {
    gen = { ...DEFAULT_GEN }
  }
  function optionalNumber(raw: string): number | null {
    const trimmed = raw.trim()
    if (!trimmed) return null
    const n = Number(trimmed)
    return Number.isFinite(n) ? n : null
  }
  function stopList(): string[] {
    return gen.stop
      .split(/[\n,]+/)
      .map((part) => part.trim())
      .filter(Boolean)
  }
  async function copyTurn(index: number): Promise<void> {
    if (!(await copyToClipboard(turns[index].content))) return
    copiedTurn = index
    setTimeout(() => {
      if (copiedTurn === index) copiedTurn = null
    }, 1500)
  }
  async function handleMarkdownClick(event: MouseEvent): Promise<void> {
    const target = event.target as HTMLElement | null
    const button = target?.closest<HTMLButtonElement>('[data-copy-code]')
    if (!button) return
    const block = button.closest('[data-code-block]')
    const code = block?.querySelector('pre code')?.textContent ?? ''
    if (!code) return
    if (!(await copyToClipboard(code))) return
    button.dataset.copied = 'true'
    button.setAttribute('aria-label', 'Copied')
    const label = button.querySelector<HTMLElement>('[data-copy-label]')
    if (label) label.textContent = 'Copied'
    window.setTimeout(() => {
      if (!button.isConnected) return
      delete button.dataset.copied
      button.setAttribute('aria-label', 'Copy code')
      if (label) label.textContent = 'Copy'
    }, 1500)
  }
  let streaming = $state(false)
  let showModelPicker = $state(false)
  let error = $state('')
  let controller: AbortController | null = null
  let logEl: HTMLDivElement | null = $state(null)
  let promptEl: HTMLTextAreaElement | null = $state(null)

  let keys = $state<APIKey[]>([])

  let selectedKey = $derived(keys.find((k) => k.id === keyId))
  // Human name for the pill: the catalog's name for the picked id, with the
  // raw id as the honest fallback for live-only models.
  let modelLabel = $derived.by(() => {
    const id = modelId.trim()
    if (!id) return 'Choose a model'
    const slash = id.indexOf('/')
    const provider = slash === -1 ? id : id.slice(0, slash)
    const bare = slash === -1 ? '' : id.slice(slash + 1)
    const hit = getModelsByProviderId(provider).find((m) => m.id === bare)
    return hit?.name ?? id
  })
  // Capability gate for attachments: the selected model's /api/models/caps
  // block decides whether images and PDFs can be attached. A model absent from
  // the map (live catalog, combo, custom node without rows) is unknown and
  // stays permissive, matching the previous default; only a published false
  // disables the attachment type.
  let capsProvider = $state('')
  let modelCapsMap = $state<Record<string, ModelCaps> | null>(null)
  $effect(() => {
    const id = modelId.trim()
    const slash = id.indexOf('/')
    const provider = slash === -1 ? '' : id.slice(0, slash)
    const bare = slash === -1 ? '' : id.slice(slash + 1)
    if (!provider || !bare || provider === capsProvider) return
    capsProvider = provider
    modelCapsMap = null
    const want = id
    api
      .getModelCaps(provider)
      .then((res) => {
        if (modelId.trim() !== want) return
        modelCapsMap = res?.caps ?? {}
      })
      .catch(() => {
        if (modelId.trim() === want) modelCapsMap = {}
      })
  })
  let selectedCaps = $derived.by(() => {
    const id = modelId.trim()
    const slash = id.indexOf('/')
    if (slash === -1 || !modelCapsMap) return null
    return modelCapsMap[id.slice(slash + 1)] ?? null
  })
  let supportsVision = $derived(selectedCaps ? selectedCaps.vision !== false : true)
  let supportsPdf = $derived(selectedCaps ? selectedCaps.pdf !== false : true)
  let visionBlocked = $derived(!supportsVision)
  let pdfBlocked = $derived(!supportsPdf)
  let unsupportedAttachments = $derived(
    attachments.filter((a) => (a.kind === 'image' ? visionBlocked : a.kind === 'pdf' ? pdfBlocked : false)),
  )
  let attachmentBlocked = $derived(unsupportedAttachments.length > 0)
  let blockedHint = $derived.by(() => {
    if (!attachmentBlocked) return ''
    const kinds = new Set(unsupportedAttachments.map((a) => a.kind))
    const labels: string[] = []
    if (kinds.has('image')) labels.push('images')
    if (kinds.has('pdf')) labels.push('PDF files')
    const plural = unsupportedAttachments.length === 1 ? 'attachment' : 'attachments'
    return `${modelLabel} can't read ${labels.join(' or ')}. Remove the highlighted ${plural} to send.`
  })
  let acceptTypes = $derived.by(() => {
    const parts: string[] = []
    if (!visionBlocked) parts.push('image/*')
    parts.push(
      'text/*',
      '.txt',
      '.md',
      '.json',
      '.csv',
      '.log',
      '.xml',
      '.yaml',
      '.yml',
      '.toml',
      '.ini',
      '.conf',
      '.env',
      '.html',
      '.htm',
      '.css',
      '.scss',
      '.js',
      '.mjs',
      '.jsx',
      '.ts',
      '.tsx',
      '.py',
      '.sh',
      '.sql',
      '.go',
      '.java',
      '.c',
      '.h',
      '.cpp',
      '.rs',
      '.rb',
      '.php',
    )
    if (!pdfBlocked) parts.push('.pdf', 'application/pdf')
    return parts.join(',')
  })

  /** Prompts for the empty state: one tap fills the composer, nothing sends. */
  const STARTER_PROMPTS: { icon: string; label: string; prompt: string }[] = [
    {
      icon: 'lightbulb',
      label: 'Explain a concept',
      prompt: 'Explain how an AI gateway routes requests, in simple terms.',
    },
    {
      icon: 'code',
      label: 'Write code',
      prompt: 'Write a small JavaScript function that retries a failed fetch request three times.',
    },
    {
      icon: 'translate',
      label: 'Translate',
      prompt: 'Translate "The gateway is ready" into Indonesian, Japanese, and Spanish.',
    },
    {
      icon: 'summarize',
      label: 'Summarize',
      prompt: 'Summarize the benefits of streaming responses in three bullet points.',
    },
  ]

  function useStarter(text: string): void {
    if (streaming) return
    prompt = text
    promptEl?.focus()
  }

  $effect(() => {
    if (keys.length > 0) return
    api.getApiKeys().then(
      (list) => (keys = Array.isArray(list) ? list : []),
      () => (keys = []),
    )
  })

  // Keep the newest turn in view as it streams. Reading `turns` here makes the
  // effect re-run on every delta, which is exactly when the log grows.
  $effect(() => {
    void turns.length
    void turns[turns.length - 1]?.content
    const el = logEl
    if (el) el.scrollTop = el.scrollHeight
  })

  function message(e: unknown): string {
    return e instanceof Error ? e.message : String(e)
  }

  function stop(): void {
    controller?.abort()
    controller = null
  }

  function reset(): void {
    if (streaming) stop()
    if (renderTimer !== null) {
      clearTimeout(renderTimer)
      renderTimer = null
    }
    turns = []
    error = ''
  }

  /**
   * The rendered form of an assistant turn.
   *
   * The raw text is what the model produced and what goes back to it on the
   * next turn; the rendered form is only ever a view of it.
   */
  function renderTurn(turn: Turn): void {
    turn.html = renderMarkdown(turn.content)
  }

  /**
   * Re-rendering on every delta would re-parse the whole answer per token,
   * which is quadratic on a long reply. The parse is throttled to a fixed
   * rate instead: the reply keeps up with the stream, and the cost stays
   * proportional to the length rather than to the number of tokens.
   */
  const RENDER_INTERVAL_MS = 100
  let lastRenderAt = 0
  let renderTimer: ReturnType<typeof setTimeout> | null = null

  function scheduleRender(turn: Turn): void {
    if (renderTimer !== null) return
    const wait = Math.max(0, RENDER_INTERVAL_MS - (performance.now() - lastRenderAt))
    renderTimer = setTimeout(() => {
      renderTimer = null
      lastRenderAt = performance.now()
      renderTurn(turn)
    }, wait)
  }

  function flushRender(turn: Turn | undefined): void {
    if (renderTimer !== null) {
      clearTimeout(renderTimer)
      renderTimer = null
    }
    if (turn) renderTurn(turn)
  }

  // A pending render must not outlive the page: the timer is cleared when
  // the component goes away.
  $effect(() => {
    return () => {
      if (renderTimer !== null) {
        clearTimeout(renderTimer)
        renderTimer = null
      }
    }
  })

  async function generateReply(userIndex: number, carriedVersions: ReplyVersion[] = []): Promise<void> {
    const userTurn = turns[userIndex]
    if (!userTurn || userTurn.role !== 'user') return
    error = ''
    searchError = ''
    // Web search first: its digest rides a system message so the model can
    // cite it, and the sources are attached to the reply for the badge.
    let searchContext = ''
    let sources: Source[] = []
    if (webSearch) {
      searching = true
      try {
        const found = await searchWeb(userTurn.content)
        if (found) {
          searchContext = found.context
          sources = found.sources
        }
      } catch (e) {
        searchError = message(e)
      } finally {
        searching = false
      }
    }
    const history = turns
      .slice(0, userIndex)
      .filter((t) => t.content.trim())
      .map((t) => ({ role: t.role, content: t.wire ?? t.content }))
    const replyTurn: Turn = {
      role: 'assistant',
      content: '',
      pending: true,
      sources: sources.length ? sources : undefined,
    }
    turns = [...turns, replyTurn]
    streaming = true
    const started = performance.now()
    const ac = new AbortController()
    controller = ac
    try {
      const stops = stopList()
      const result = await api.playgroundChatStream(
        {
          model: modelId.trim(),
          messages: [
            ...(searchContext ? [{ role: 'system', content: searchContext }] : []),
            ...(gen.system.trim() ? [{ role: 'system', content: gen.system.trim() }] : []),
            ...history,
            { role: 'user', content: userTurn.wire ?? userTurn.content },
          ],
          ...(keyId ? { keyId } : {}),
          ...(gen.temperature !== null ? { temperature: gen.temperature } : {}),
          ...(gen.maxTokens !== null ? { maxTokens: gen.maxTokens } : {}),
          ...(gen.topP !== null ? { topP: gen.topP } : {}),
          ...(gen.topK !== null ? { topK: gen.topK } : {}),
          ...(gen.presencePenalty !== null ? { presencePenalty: gen.presencePenalty } : {}),
          ...(gen.frequencyPenalty !== null ? { frequencyPenalty: gen.frequencyPenalty } : {}),
          ...(stops.length ? { stop: stops } : {}),
          ...(gen.seed !== null ? { seed: gen.seed } : {}),
        },
        {
          signal: ac.signal,
          onDelta: (kind, chunk) => {
            // Mutate the last turn through the array so Svelte sees the change;
            // a per-token array copy would be O(n²) over a long answer.
            const last = turns[turns.length - 1]
            if (!last || !last.pending) return
            if (kind === 'content') {
              last.content += chunk
              scheduleRender(last)
            } else last.reasoning = (last.reasoning || '') + chunk
          },
        },
      )
      const last = turns[turns.length - 1]
      flushRender(last)
      if (last) {
        last.pending = false
        last.model = result.model || modelId.trim()
        last.tokens = result.tokens
        last.finish = result.finish || (ac.signal.aborted ? 'stopped' : '')
        last.ms = Math.round((performance.now() - started) / 100) / 10
        if (ac.signal.aborted) last.note = 'Stopped'
        if (!result.text && !result.reasoning && !last.note) last.note = 'The model returned no text.'
        if (carriedVersions.length > 0) {
          last.versions = [...carriedVersions, snapshotReply(last)]
          last.versionIndex = last.versions.length - 1
        }
      }
    } catch (e) {
      const last = turns[turns.length - 1]
      flushRender(last)
      if (ac.signal.aborted) {
        // Stop is a user action, not a failure: keep what arrived and say so.
        if (last) {
          last.pending = false
          last.finish = 'stopped'
          last.note = 'Stopped'
          last.ms = Math.round((performance.now() - started) / 100) / 10
        }
      } else {
        error = message(e)
        if (last) {
          last.pending = false
          last.note = message(e)
        }
      }
    } finally {
      if (controller === ac) controller = null
      streaming = false
    }
  }
  async function send(textOverride?: string, carriedVersions: ReplyVersion[] = []): Promise<void> {
    const text = (textOverride ?? prompt).trim()
    if (!text || !modelId.trim() || streaming || attachmentBlocked) return
    const files = attachments.map((a) => ({
      name: a.name,
      kind: a.kind,
      preview: a.kind === 'image' || a.kind === 'pdf' ? a.payload : undefined,
      content: a.kind === 'text' ? a.payload : undefined,
      mime: a.mime,
      size: a.size,
    }))
    const wire = userContent(text)
    const userTurn: Turn = {
      role: 'user',
      content: text,
      wire,
      files: files.length ? files : undefined,
    }
    const userIndex = turns.length
    turns = [...turns, userTurn]
    attachments = []
    prompt = ''
    await generateReply(userIndex, carriedVersions)
  }
  function snapshotUser(turn: Turn): UserVersion {
    return {
      content: turn.content,
      wire: turn.wire,
      files: turn.files ? [...turn.files] : undefined,
    }
  }
  function updateUserWireText(wire: unknown, text: string): unknown {
    if (!Array.isArray(wire)) return text
    const parts = [...wire]
    for (let i = parts.length - 1; i >= 0; i--) {
      const part = parts[i] as Record<string, unknown> | null
      if (part && part.type === 'text') {
        parts[i] = { ...part, text }
        return parts
      }
    }
    return [...parts, { type: 'text', text }]
  }
  function linkCurrentUserReplyVersion(userIndex: number): void {
    const userTurn = turns[userIndex]
    const reply = turns[userIndex + 1]
    if (!userTurn?.userVersions?.length || reply?.role !== 'assistant' || !reply.versions?.length) return
    const index = userTurn.userVersionIndex ?? userTurn.userVersions.length - 1
    const current = userTurn.userVersions[index]
    if (current) current.replyVersionIndex = reply.versionIndex ?? reply.versions.length - 1
  }
  function snapshotReply(turn: Turn): ReplyVersion {
    return {
      content: turn.content,
      reasoning: turn.reasoning,
      sources: turn.sources ? [...turn.sources] : undefined,
      model: turn.model,
      tokens: turn.tokens,
      finish: turn.finish,
      ms: turn.ms,
      note: turn.note,
    }
  }

  function applyUserVersion(turn: Turn, index: number): void {
    const version = turn.userVersions?.[index]
    if (!version) return
    turn.userVersionIndex = index
    turn.content = version.content
    turn.wire = version.wire
    turn.files = version.files ? [...version.files] : undefined
  }
  /** Switches the reply shown to one of its versions (the retry pager). */
  function showVersion(turn: Turn, index: number): void {
    const version = turn.versions?.[index]
    if (!version) return
    turn.versionIndex = index
    turn.content = version.content
    turn.reasoning = version.reasoning
    turn.sources = version.sources ? [...version.sources] : undefined
    turn.model = version.model
    turn.tokens = version.tokens
    turn.finish = version.finish
    turn.ms = version.ms
    turn.note = version.note
    turn.html = renderMarkdown(version.content)
    // Keep the user message pager in step: if this reply version belongs to a
    // previous edit of the prompt, show that prompt too.
    const userTurn = turns[turns.indexOf(turn) - 1]
    if (userTurn?.role === 'user' && userTurn.userVersions?.length) {
      const match = userTurn.userVersions.findIndex((v) => v.replyVersionIndex === index)
      if (match >= 0 && userTurn.userVersionIndex !== match) applyUserVersion(userTurn, match)
    }
  }
  function showUserVersion(turn: Turn, index: number): void {
    const version = turn.userVersions?.[index]
    if (!version) return
    applyUserVersion(turn, index)
    const reply = turns[turns.indexOf(turn) + 1]
    if (
      reply?.role === 'assistant' &&
      version.replyVersionIndex !== undefined &&
      reply.versions?.[version.replyVersionIndex]
    ) {
      showVersion(reply, version.replyVersionIndex)
    }
  }
  async function copyUserTurn(index: number): Promise<void> {
    if (!(await copyToClipboard(turns[index].content))) return
    copiedUserTurn = index
    window.setTimeout(() => {
      if (copiedUserTurn === index) copiedUserTurn = null
    }, 1500)
  }
  async function startUserEdit(index: number): Promise<void> {
    const turn = turns[index]
    if (!turn || turn.role !== 'user' || streaming) return
    editingTurnIndex = index
    editDraft = turn.content
  }
  function focusOnMount(node: HTMLElement): void {
    queueMicrotask(() => node.focus())
  }
  function cancelUserEdit(): void {
    editingTurnIndex = null
    editDraft = ''
  }
  async function saveUserEdit(index: number): Promise<void> {
    const text = editDraft.trim()
    if (!text || streaming) return
    const userTurn = turns[index]
    if (!userTurn || userTurn.role !== 'user') return
    editingTurnIndex = null
    editDraft = ''
    const assistant = turns[index + 1]?.role === 'assistant' ? turns[index + 1] : null
    let carriedReplies: ReplyVersion[] = []
    let currentReplyVersion: number | undefined
    if (assistant) {
      if (assistant.versions?.length) {
        carriedReplies = [...assistant.versions]
        currentReplyVersion = assistant.versionIndex ?? assistant.versions.length - 1
      } else if (assistant.content) {
        carriedReplies = [snapshotReply(assistant)]
        currentReplyVersion = 0
      }
    }
    const userVersions = userTurn.userVersions?.length ? [...userTurn.userVersions] : [snapshotUser(userTurn)]
    const currentUserVersion = userTurn.userVersions?.length
      ? (userTurn.userVersionIndex ?? userVersions.length - 1)
      : 0
    if (currentReplyVersion !== undefined && userVersions[currentUserVersion]) {
      userVersions[currentUserVersion] = {
        ...userVersions[currentUserVersion],
        replyVersionIndex: currentReplyVersion,
      }
    }
    const wire = updateUserWireText(userTurn.wire, text)
    const files = userTurn.files ? [...userTurn.files] : undefined
    userVersions.push({ content: text, wire, files })
    turns = [
      ...turns.slice(0, index),
      {
        ...userTurn,
        content: text,
        wire,
        files,
        userVersions,
        userVersionIndex: userVersions.length - 1,
      },
    ]
    await generateReply(index, carriedReplies)
    linkCurrentUserReplyVersion(index)
  }
  function onEditKeydown(event: KeyboardEvent): void {
    if (event.key === 'Escape') {
      event.preventDefault()
      cancelUserEdit()
    } else if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault()
      if (editingTurnIndex !== null) void saveUserEdit(editingTurnIndex)
    }
  }

  /**
   * Resend the last user turn. The reply it replaces is kept as a version, so
   * the pager can switch back to what the model said before the retry.
   */
  async function regenerate(): Promise<void> {
    if (streaming) return
    let lastUser = -1
    for (let i = turns.length - 1; i >= 0; i--) {
      if (turns[i].role === 'user') {
        lastUser = i
        break
      }
    }
    if (lastUser === -1) return
    const lastTurn = turns[turns.length - 1]
    let carried: ReplyVersion[] = []
    if (lastTurn?.role === 'assistant') {
      carried = lastTurn.versions ? [...lastTurn.versions] : lastTurn.content ? [snapshotReply(lastTurn)] : []
      turns = turns.slice(0, -1)
    }
    await generateReply(lastUser, carried)
    linkCurrentUserReplyVersion(lastUser)
  }
  let lastUserTurnIndex = $derived.by(() => {
    for (let i = turns.length - 1; i >= 0; i--) {
      if (turns[i].role === 'user') return i
    }
    return -1
  })

  function onKeydown(e: KeyboardEvent): void {
    // Enter sends, Shift+Enter is a newline — the convention every chat client
    // uses, and the reason this is a textarea rather than an input.
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      void send()
    }
  }
</script>

{#snippet sourcesPanelBody(sources: Source[], listClass: string)}
<div class="flex items-center justify-between gap-2 border-b border-border px-3.5 py-2.5">
                    <div class="flex items-center gap-1.5 text-xs font-semibold text-text-main">
                      <span class="material-symbols-outlined text-[15px] text-brand-500" aria-hidden="true">public</span>
                      <span>Cited Sources ({sources.length})</span>
                    </div>
                    <button
                      type="button"
                      onclick={() => (openSources = null)}
                      aria-label="Close sources"
                      class="flex size-6 items-center justify-center rounded-lg text-text-muted hover:text-text-main cursor-pointer"
                    >
                      <span class="material-symbols-outlined text-[15px]">close</span>
                    </button>
                  </div>
                  <div class="{listClass} space-y-1 overflow-y-auto p-2">
                    {#each sources as src, idx (idx)}
                      <a
                        href={src.url}
                        target="_blank"
                        rel="noreferrer"
                        class="group block space-y-1 rounded-xl p-2.5 transition-colors hover:bg-surface-2"
                      >
                        <div class="flex items-center justify-between gap-2">
                          <div class="flex min-w-0 flex-1 items-center gap-2">
                            <SourceFavicon url={src.url} />
                            <p class="truncate text-xs font-semibold text-text-main transition-colors group-hover:text-brand-500">
                              {src.title || hostOf(src.url)}
                            </p>
                          </div>
                          <span class="inline-flex shrink-0 items-center gap-1 font-mono text-[10px] text-text-muted/80">
                            <span>[{idx + 1}]</span>
                            <span class="material-symbols-outlined text-[12px] opacity-70 group-hover:text-brand-500" aria-hidden="true">open_in_new</span>
                          </span>
                        </div>
                        <p class="truncate font-mono text-[10.5px] text-text-muted">{hostOf(src.url)}</p>
                        {#if src.snippet}
                          <p class="line-clamp-2 text-[11px] leading-relaxed text-text-muted">{src.snippet}</p>
                        {/if}
                      </a>
                    {/each}
                  </div>

{/snippet}
<div class="flex flex-col gap-4 {classes}">
  <!-- One chat column, the shape the reference dashboard uses: an action
       header, the message stream, and a composer that owns its chips. The
       dashboard chrome (page head, setup rail, stats) is gone on purpose. -->
  <!-- Height is the viewport minus the app chrome above it (measured: 80px
       on phones, 104px from lg), so the composer sits at the bottom edge like
       the reference instead of floating with slack under it. -->
  <section class="relative flex h-[calc(100dvh-5rem)] min-h-[420px] min-w-0 flex-col lg:h-[calc(100dvh-6.5rem)]">

    <header class="sticky top-0 z-20 -mx-2 -mt-1 shrink-0 px-0 pb-1 pt-0 sm:-mx-4 sm:-mt-3 sm:pb-2 lg:-mx-8 lg:-mt-7">
      <div
        data-playground-header
        class="flex min-h-14 flex-nowrap items-center gap-2 rounded-[14px] border border-border-subtle bg-surface/95 px-2 py-2 shadow-[var(--shadow-soft)] backdrop-blur-xl sm:min-h-15 sm:px-3"
      >
      <button
        type="button"
        onclick={() => (showModelPicker = true)}
        aria-label="Select a model"
        class="flex min-w-0 max-w-full items-center gap-2.5 rounded-xl py-1.5 pl-1.5 pr-2 text-left transition-colors hover:bg-surface-2 cursor-pointer"
      >
        <span class="flex size-8 shrink-0 items-center justify-center rounded-full bg-brand-500/15 text-brand-500">
          <span class="material-symbols-outlined text-[18px]">smart_toy</span>
        </span>
        <span class="min-w-0">
          <span class="block truncate text-sm font-semibold text-text-main">{modelLabel}</span>
          <span class="block truncate font-code text-[10px] text-text-subtle">
            {modelId.trim() || 'No model selected'} · {selectedKey
              ? selectedKey.name || selectedKey.keyDisplay || selectedKey.id
              : 'Global'}
          </span>
        </span>
        <span class="material-symbols-outlined shrink-0 text-[18px] text-text-muted">expand_more</span>
      </button>
      <div class="ml-auto flex items-center gap-1">
        {#if artifacts.length > 0}
          <button
            type="button"
            onclick={() => openArtifacts()}
            aria-expanded={showArtifacts}
            aria-label="Artifacts"
            class="inline-flex h-8 items-center gap-1.5 rounded-full border border-border bg-surface-2 px-3 text-[11px] font-medium text-text-muted transition-colors hover:text-text-main cursor-pointer {showArtifacts
              ? 'border-brand-500/50 text-brand-500'
              : ''}"
          >
            <span class="material-symbols-outlined text-[15px]" aria-hidden="true">deployed_code</span>
            {artifacts.length}
          </button>
        {/if}
        <button
          type="button"
          onclick={reset}
          aria-label="New conversation"
          title="New conversation"
          class="flex size-8 items-center justify-center rounded-full text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main cursor-pointer"
        >
          <span class="material-symbols-outlined text-[18px]">add</span>
        </button>
        <button
          type="button"
          onclick={() => (showSettings = true)}
          aria-label="Session settings"
          title="Session settings"
          class="flex size-8 items-center justify-center rounded-full text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main cursor-pointer"
        >
          <span class="material-symbols-outlined text-[18px]">tune</span>
        </button>
      </div>
      </div>
    </header>

    {#if showArtifacts && artifacts.length > 0}
      <div use:portal class="fixed inset-0 z-[150]">
        <button
          type="button"
          tabindex="-1"
          aria-label="Dismiss artifacts overlay"
          onclick={() => (showArtifacts = false)}
          class="absolute inset-0 bg-black/70 backdrop-blur-sm cursor-default"
        ></button>
        <div
          role="dialog"
          aria-modal="true"
          aria-label="Artifacts"
          class="absolute inset-0 flex flex-col overflow-hidden bg-surface shadow-2xl md:inset-auto md:left-1/2 md:top-1/2 md:h-[min(88dvh,840px)] md:w-[min(1120px,94vw)] md:-translate-x-1/2 md:-translate-y-1/2 md:rounded-2xl md:border md:border-border"
        >
          <header class="flex shrink-0 items-center justify-between gap-3 border-b border-border-subtle px-4 py-3">
            <div class="flex min-w-0 items-center gap-2.5">
              <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/15 text-brand-500">
                <span class="material-symbols-outlined text-[18px]" aria-hidden="true">deployed_code</span>
              </span>
              <div class="min-w-0">
                <h3 class="text-sm font-bold text-text-main">Artifacts</h3>
                <p class="text-[10px] text-text-subtle">
                  {artifacts.length} file{artifacts.length === 1 ? '' : 's'} from this conversation
                </p>
              </div>
            </div>
            <button
              type="button"
              onclick={() => (showArtifacts = false)}
              aria-label="Close artifacts"
              class="flex size-8 shrink-0 items-center justify-center rounded-lg text-text-muted transition hover:bg-surface-2 hover:text-text-main cursor-pointer"
            >
              <span class="material-symbols-outlined text-[18px]">close</span>
            </button>
          </header>

          <div class="flex min-h-0 flex-1">
            <aside class="hidden w-64 shrink-0 flex-col border-r border-border-subtle bg-bg/40 md:flex">
              <p class="px-3 pb-1.5 pt-3 text-[10px] font-semibold uppercase tracking-wider text-text-subtle">
                Workspace files
              </p>
              <div class="min-h-0 flex-1 space-y-0.5 overflow-y-auto p-2 custom-scrollbar">
                {#each artifacts as artifact, index (artifact.turn + '-' + index)}
                  {@const active = index === activeArtifactIndex}
                  <button
                    type="button"
                    onclick={() => selectArtifact(index)}
                    aria-current={active ? 'true' : undefined}
                    data-artifact-item
                    class="flex w-full items-center gap-2.5 rounded-lg border px-2.5 py-2 text-left transition-colors cursor-pointer {active
                      ? 'border-brand-500/40 bg-brand-500/10'
                      : 'border-transparent hover:bg-surface-2'}"
                  >
                    <span
                      class="material-symbols-outlined text-[17px] {active ? 'text-brand-500' : 'text-text-muted'}"
                      aria-hidden="true">{artifactIcon(artifact.lang)}</span
                    >
                    <span class="min-w-0 flex-1">
                      <span class="block truncate font-code text-[11px] font-medium text-text-main"
                        >{artifactFileName(artifact.lang, index)}</span
                      >
                      <span class="block text-[10px] text-text-subtle"
                        >{artifact.lang.toUpperCase()} · {artifact.code.length.toLocaleString()} B</span
                      >
                    </span>
                    {#if active}
                      <span class="size-1.5 shrink-0 rounded-full bg-brand-500" aria-hidden="true"></span>
                    {/if}
                  </button>
                {/each}
              </div>
            </aside>

            <div class="flex min-h-0 min-w-0 flex-1 flex-col">
              <div
                data-artifact-tabs
                class="flex shrink-0 gap-1.5 overflow-x-auto border-b border-border-subtle px-3 py-2 [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden md:hidden"
              >
                {#each artifacts as artifact, index (artifact.turn + '-' + index)}
                  {@const active = index === activeArtifactIndex}
                  <button
                    type="button"
                    onclick={() => selectArtifact(index)}
                    aria-pressed={active}
                    class="inline-flex h-7 shrink-0 items-center gap-1.5 rounded-full border px-2.5 font-code text-[10px] font-medium transition-colors cursor-pointer {active
                      ? 'border-brand-500/50 bg-brand-500/10 text-brand-500'
                      : 'border-border bg-surface-2 text-text-muted'}"
                  >
                    <span class="material-symbols-outlined text-[13px]" aria-hidden="true"
                      >{artifactIcon(artifact.lang)}</span
                    >
                    {artifactFileName(artifact.lang, index)}
                  </button>
                {/each}
              </div>

              <div class="flex shrink-0 flex-wrap items-center gap-2 border-b border-border-subtle bg-surface-2/30 px-4 py-2.5">
                <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-brand-500">
                  <span class="material-symbols-outlined text-[18px]" aria-hidden="true"
                    >{artifactIcon(activeArtifact.lang)}</span
                  >
                </span>
                <div class="min-w-0 flex-1">
                  <p data-artifact-title class="truncate font-code text-[12px] font-semibold text-text-main">
                    {artifactFileName(activeArtifact.lang, activeArtifactIndex)}
                  </p>
                  <p class="text-[10px] text-text-subtle">
                    {activeArtifact.lang.toUpperCase()} · {activeArtifact.code.length.toLocaleString()} B · turn {activeArtifact
                      .turn + 1}
                  </p>
                </div>
                <div class="flex shrink-0 items-center gap-1">
                  {#if activeArtifactPreview}
                    <div
                      class="mr-1 inline-flex h-8 items-center rounded-lg border border-border bg-surface p-0.5 text-[11px] font-medium"
                      role="group"
                      aria-label="Artifact view"
                    >
                      <button
                        type="button"
                        onclick={() => (artifactView = 'preview')}
                        aria-pressed={artifactView === 'preview'}
                        data-artifact-view="preview"
                        class="inline-flex h-7 items-center gap-1 rounded-md px-2 transition-colors cursor-pointer {artifactView ===
                        'preview'
                          ? 'bg-brand-500/15 text-brand-500'
                          : 'text-text-muted hover:text-text-main'}"
                      >
                        <span class="material-symbols-outlined text-[14px]" aria-hidden="true">visibility</span>
                        <span class="hidden sm:inline">Preview</span>
                      </button>
                      <button
                        type="button"
                        onclick={() => (artifactView = 'code')}
                        aria-pressed={artifactView === 'code'}
                        data-artifact-view="code"
                        class="inline-flex h-7 items-center gap-1 rounded-md px-2 transition-colors cursor-pointer {artifactView ===
                        'code'
                          ? 'bg-brand-500/15 text-brand-500'
                          : 'text-text-muted hover:text-text-main'}"
                      >
                        <span class="material-symbols-outlined text-[14px]" aria-hidden="true">code</span>
                        <span class="hidden sm:inline">Code</span>
                      </button>
                    </div>
                  {/if}
                  <button
                    type="button"
                    onclick={() => void copyArtifact(activeArtifact, activeArtifactIndex)}
                    aria-label="Copy artifact"
                    data-copied={copiedArtifact === activeArtifactIndex ? 'true' : undefined}
                    class="inline-flex h-8 items-center gap-1.5 rounded-lg border bg-surface px-2.5 text-[11px] font-medium transition-colors hover:bg-surface-2 cursor-pointer {copiedArtifact ===
                    activeArtifactIndex
                      ? 'border-success/40 text-success'
                      : 'border-border text-text-muted hover:text-text-main'}"
                  >
                    {#if copiedArtifact === activeArtifactIndex}
                      <svg class="size-3.5 shrink-0" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true">
                        <path d="M3 8.5l3 3 7-7" stroke-linecap="round" stroke-linejoin="round" />
                      </svg>
                    {:else}
                      <span class="material-symbols-outlined text-[15px]" aria-hidden="true">content_copy</span>
                    {/if}
                    <span class="hidden sm:inline">{copiedArtifact === activeArtifactIndex ? 'Copied' : 'Copy'}</span>
                  </button>
                  <button
                    type="button"
                    onclick={() => downloadArtifact(activeArtifact, activeArtifactIndex)}
                    aria-label="Download artifact"
                    class="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-surface px-2.5 text-[11px] font-medium text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main cursor-pointer"
                  >
                    <span class="material-symbols-outlined text-[15px]" aria-hidden="true">download</span>
                    <span class="hidden sm:inline">Download</span>
                  </button>
                </div>
              </div>

              {#if artifactView === 'preview' && activeArtifactPreview}
                {#if activeArtifactPreview === 'markdown'}
                  <div
                    data-artifact-preview="markdown"
                    class="min-h-0 flex-1 overflow-auto bg-surface px-5 py-4 custom-scrollbar"
                  >
                    <div class="markdown-body mx-auto max-w-3xl">{@html renderMarkdown(activeArtifact.code)}</div>
                  </div>
                {:else}
                  <div class="min-h-0 flex-1 bg-white">
                    <iframe
                      data-artifact-preview={activeArtifactPreview}
                      title="{artifactFileName(activeArtifact.lang, activeArtifactIndex)} preview"
                      sandbox="allow-scripts allow-forms allow-popups"
                      referrerpolicy="no-referrer"
                      srcdoc={artifactPreviewDoc(activeArtifact)}
                      class="h-full w-full border-0 bg-white"
                    ></iframe>
                  </div>
                {/if}
              {:else}
                <div data-artifact-code class="min-h-0 flex-1 overflow-auto bg-bg-alt custom-scrollbar">
                  <div class="flex min-h-full w-max min-w-full">
                    <pre
                      data-artifact-gutter
                      aria-hidden="true"
                      class="sticky left-0 z-10 shrink-0 select-none border-r border-border-subtle bg-bg-alt px-3 py-3 text-right font-code text-[12px] leading-[20px] text-text-subtle">{artifactLineNumbers(activeArtifactLines)}</pre>
                    <pre
                      class="code-preview m-0 flex-1 bg-transparent px-4 py-3 font-code text-[12px] leading-[20px] text-text-main"><code>{@html activeArtifactHighlight}</code></pre>
                  </div>
                </div>
              {/if}
            </div>
          </div>
        </div>
      </div>
    {/if}
    <div
      bind:this={logEl}
      class="relative isolate z-0 flex min-h-[320px] flex-1 flex-col gap-5 overflow-y-auto px-2 py-4 max-lg:pb-52 sm:px-3 sm:py-5"
      aria-label="Conversation"
      role="log"
    >
      {#if turns.length === 0}
        <div class="flex flex-1 flex-col items-center justify-center py-8 text-center">
          <div class="flex size-14 items-center justify-center rounded-full bg-brand-500/10 text-brand-500">
            <span class="material-symbols-outlined text-[30px]">play_circle</span>
          </div>
          <h3 class="mt-4 text-base font-bold text-text-main">Start a conversation</h3>
          <p class="mt-1 max-w-sm text-xs leading-relaxed text-text-muted">
            Choose a model above, then send a prompt. The reply streams in with the model the
            gateway resolved, its token count, and the finish reason.
          </p>
          <div class="mt-5 grid w-full max-w-lg gap-2 sm:grid-cols-2">
            {#each STARTER_PROMPTS as starter (starter.label)}
              <button
                type="button"
                onclick={() => useStarter(starter.prompt)}
                class="flex cursor-pointer items-center gap-2.5 rounded-lg border border-border bg-surface px-3 py-2.5 text-left transition-colors hover:border-brand-500/40 hover:bg-surface-2"
              >
                <span class="material-symbols-outlined shrink-0 text-[19px] text-brand-500">
                  {starter.icon}
                </span>
                <span class="text-xs font-semibold text-text-main">{starter.label}</span>
              </button>
            {/each}
          </div>
        </div>
      {:else}
        {#each turns as turn, i (i)}
          <article class="group flex {turn.role === 'user' ? 'justify-end' : 'justify-start'}">
            <div
              class="flex min-w-0 flex-col gap-1.5 {turn.role === 'user'
                ? 'max-w-[88%] items-end sm:max-w-[80%]'
                : 'w-full items-start'}"
            >
              {#if turn.role === 'assistant'}
                <div class="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11px] text-text-subtle">
                  <span class="font-semibold tracking-wider text-text-muted uppercase">
                    Reply
                  </span>
                  {#if turn.model}
                    <span class="font-code">{turn.model}</span>
                  {/if}
                  {#if turn.pending}
                    <span class="inline-flex items-center gap-1 font-semibold text-brand-500">
                      <span class="size-1.5 animate-pulse rounded-full bg-brand-500"></span>
                      streaming
                    </span>
                  {/if}
                  {#if !turn.pending && (turn.ms != null || turn.tokens != null || turn.finish)}
                    <span>
                      {turn.ms != null ? `${turn.ms}s` : ''}{turn.tokens != null ? ` · ${turn.tokens} tok` : ''}{turn.finish ? ` · ${turn.finish}` : ''}
                    </span>
                  {/if}
                </div>
              {/if}

              {#if turn.role === 'assistant' && turn.reasoning}
                <details data-reasoning class="group w-fit max-w-full text-xs text-text-subtle">
                  <summary class="inline-flex cursor-pointer list-none select-none items-center gap-1 rounded-md px-1 py-0.5 text-[11px] font-medium text-text-subtle/80 transition-colors hover:bg-surface-2 hover:text-text-muted [&::-webkit-details-marker]:hidden [&::marker]:content-none">
                    <span>Reasoning</span>
                    <span class="material-symbols-outlined text-[14px] transition-transform duration-200 group-open:rotate-180" aria-hidden="true">expand_more</span>
                  </summary>
                  <div class="mt-1 border-l border-border-subtle pl-2.5">
                    <p class="whitespace-pre-wrap break-words text-[11px] leading-relaxed text-text-subtle/90">
                      {turn.reasoning}
                    </p>
                  </div>
                </details>
              {/if}
              {#if editingTurnIndex === i && turn.role === 'user'}
                <div data-user-editor class="w-full rounded-2xl border border-brand-500/40 bg-surface p-3 shadow-[var(--shadow-soft)]">
                  <textarea
                    use:focusOnMount
                    bind:value={editDraft}
                    onkeydown={onEditKeydown}
                    rows={Math.min(8, Math.max(2, editDraft.split('\n').length))}
                    aria-label="Edit message"
                    placeholder="Edit your message…"
                    class="w-full resize-none bg-transparent text-sm leading-relaxed text-text-main outline-none placeholder:text-text-subtle"
                  ></textarea>
                  <div class="mt-2 flex items-center justify-between gap-2 border-t border-border-subtle pt-2">
                    <span class="hidden text-[10px] text-text-subtle sm:inline">Enter to save · Esc to cancel</span>
                    <div class="ml-auto flex items-center gap-1.5">
                      <button
                        type="button"
                        onclick={cancelUserEdit}
                        class="inline-flex h-7 items-center rounded-md border border-border bg-surface-2 px-2.5 font-mono text-[10px] text-text-muted transition-colors hover:bg-surface-3 hover:text-text-main cursor-pointer"
                      >
                        Cancel
                      </button>
                      <button
                        type="button"
                        onclick={() => void saveUserEdit(i)}
                        disabled={!editDraft.trim() || streaming}
                        class="inline-flex h-7 items-center rounded-md bg-brand-500 px-2.5 text-[10px] font-semibold text-white transition hover:bg-brand-600 disabled:cursor-not-allowed disabled:opacity-40 cursor-pointer"
                      >
                        Save &amp; Resend
                      </button>
                    </div>
                  </div>
                </div>
              {:else}
                <div
                  data-user-bubble={turn.role === 'user' ? 'true' : undefined}
                  class={turn.role === 'user'
                    ? 'max-w-full overflow-hidden rounded-2xl rounded-br-md border border-brand-500/25 bg-brand-500/[0.12] px-4 py-3 text-text-main shadow-[var(--shadow-soft)]'
                    : 'min-w-0 w-full'}
                >
                  {#if turn.role === 'user'}
                    {#if turn.files && turn.files.length}
                      <ScrollFade outerClass="mb-2" strip="turn-attachments">
                        {#each turn.files as file (file.name)}
                          {#if file.kind === 'image' && file.preview}
                            <button
                              type="button"
                              onclick={() => openLightbox(file.preview!, file.name)}
                              aria-label={`Preview ${file.name}`}
                              class="h-28 w-28 shrink-0 overflow-hidden rounded-xl border border-border-subtle bg-surface/60 cursor-zoom-in transition-transform hover:scale-[1.02] sm:h-36 sm:w-36"
                            >
                              <img
                                src={file.preview}
                                alt={file.name}
                                title={file.name}
                                class="h-full w-full object-cover"
                              />
                            </button>
                          {:else}
                            <button
                              type="button"
                              onclick={() =>
                                file.kind === 'pdf'
                                  ? openPdfPreview(file.name, file.preview ?? '', file.size)
                                  : openFilePreview({ name: file.name, text: file.content ?? '', mime: file.mime, size: file.size })}
                              aria-label={`Preview ${file.name}`}
                              class="flex h-28 w-28 shrink-0 flex-col items-center justify-center gap-1.5 rounded-xl border border-border-subtle bg-surface/60 px-2 text-center text-brand-500/85 transition-colors hover:bg-surface/80 cursor-pointer sm:h-36 sm:w-36"
                            >
                              <span class="material-symbols-outlined text-[28px] sm:text-[36px]" aria-hidden="true">{file.kind === 'pdf' ? 'picture_as_pdf' : 'description'}</span>
                              <span class="w-full truncate text-[10px] font-medium text-text-muted">{file.name}</span>
                            </button>
                          {/if}
                        {/each}
                      </ScrollFade>
                    {/if}
                    <p class="text-sm leading-relaxed break-words whitespace-pre-wrap">{turn.content}</p>
                  {:else if turn.pending && !turn.content}
                    <p class="flex items-center gap-1.5 text-sm text-text-subtle">
                      <span class="size-1.5 animate-pulse rounded-full bg-brand-500"></span>
                      <span class="size-1.5 animate-pulse rounded-full bg-brand-500 [animation-delay:150ms]"></span>
                      <span class="size-1.5 animate-pulse rounded-full bg-brand-500 [animation-delay:300ms]"></span>
                      <span class="ml-1">Waiting for the model…</span>
                    </p>
                  {:else if replyView === 'markdown'}
                    <div
                      class="markdown-body text-sm break-words text-text-main sm:text-[15px]"
                      onclick={(event) => void handleMarkdownClick(event)}
                    >
                      {@html turn.html ?? ''}
                    </div>
                  {:else}
                    <p class="text-sm break-words whitespace-pre-wrap text-text-main">
                      {turn.content}
                    </p>
                  {/if}


                </div>
              {/if}
              {#if turn.role === 'user' && editingTurnIndex !== i}
                <div
                  data-user-actions
                  class="mt-2.5 flex flex-wrap items-center justify-end gap-1 text-text-muted transition-opacity {i ===
                  lastUserTurnIndex
                    ? 'opacity-85 hover:opacity-100'
                    : 'opacity-65 sm:opacity-0 sm:group-hover:opacity-100'}"
                >
                  {#if turn.userVersions && turn.userVersions.length > 1}
                    <div
                      data-user-pager
                      class="mr-1 inline-flex h-6 items-center gap-0.5 rounded-md border border-border bg-surface-2 px-0.5 font-mono text-[10px] text-text-muted"
                    >
                      <button
                        type="button"
                        disabled={(turn.userVersionIndex ?? 0) <= 0}
                        onclick={() => showUserVersion(turn, (turn.userVersionIndex ?? 0) - 1)}
                        aria-label="Previous message"
                        class="rounded p-0 hover:text-text-main disabled:opacity-35 cursor-pointer"
                      >
                        <span class="material-symbols-outlined text-[12px]">chevron_left</span>
                      </button>
                      <span class="px-0.5 tabular-nums">{(turn.userVersionIndex ?? 0) + 1}/{turn.userVersions.length}</span>
                      <button
                        type="button"
                        disabled={(turn.userVersionIndex ?? 0) >= turn.userVersions.length - 1}
                        onclick={() => showUserVersion(turn, (turn.userVersionIndex ?? 0) + 1)}
                        aria-label="Next message"
                        class="rounded p-0 hover:text-text-main disabled:opacity-35 cursor-pointer"
                      >
                        <span class="material-symbols-outlined text-[12px]">chevron_right</span>
                      </button>
                    </div>
                  {/if}
                  <button
                    data-user-action="copy"
                    type="button"
                    onclick={() => void copyUserTurn(i)}
                    class="inline-flex h-6 items-center gap-1 rounded-md border border-border bg-surface-2 px-2 font-mono text-[10px] text-text-muted transition-colors hover:bg-surface-3 hover:text-text-main cursor-pointer"
                  >
                    {#if copiedUserTurn === i}
                      <svg class="size-3 shrink-0 text-success" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true">
                        <path d="M3 8.5l3 3 7-7" stroke-linecap="round" stroke-linejoin="round" />
                      </svg>
                    {:else}
                      <svg class="size-3 shrink-0" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true">
                        <rect x="5.5" y="5.5" width="7" height="8" rx="1.5" />
                        <path d="M3.5 10.5V3.5c0-.66.54-1.2 1.2-1.2h5.3" stroke-linecap="round" />
                      </svg>
                    {/if}
                    <span>{copiedUserTurn === i ? 'Copied' : 'Copy'}</span>
                  </button>
                  {#if i === lastUserTurnIndex}
                    <button
                      data-user-action="edit"
                      type="button"
                      onclick={() => void startUserEdit(i)}
                      disabled={streaming}
                      aria-label="Edit last message"
                      title="Edit last message"
                      class="inline-flex h-6 items-center gap-1 rounded-md border border-border bg-surface-2 px-2 font-mono text-[10px] text-text-muted transition-colors hover:bg-surface-3 hover:text-text-main disabled:cursor-not-allowed disabled:opacity-40 cursor-pointer"
                    >
                      <svg class="size-3 shrink-0" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true">
                        <path d="M11.5 2.5l2 2-8 8-2.5.5.5-2.5 8-8z" stroke-linecap="round" stroke-linejoin="round" />
                      </svg>
                      <span>Edit</span>
                    </button>
                  {/if}
                </div>
              {/if}
              {#if turn.role === 'assistant' && !turn.pending}
                {@const turnArtifacts = artifacts
                  .map((a, index) => ({ ...a, index }))
                  .filter((a) => a.turn === i)}
                {#if turnArtifacts.length > 0}
                  <!-- One row that scrolls sideways when it fills, not a stack. -->
                  <div
                    data-turn-artifacts
                    class="mt-2.5 flex max-w-full flex-nowrap gap-2 overflow-x-auto [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
                  >
                    {#each turnArtifacts as artifact (artifact.index)}
                      <div class="flex shrink-0 items-center gap-1 rounded-xl border border-border bg-surface-2/60 py-1.5 pl-1.5 pr-2 transition-colors hover:border-brand-500/40 hover:bg-surface-2">
                        <button
                          type="button"
                          onclick={() => openArtifacts(artifact.index)}
                          aria-label={`Open ${artifactFileName(artifact.lang, artifact.index)}`}
                          class="flex min-w-0 items-center gap-2 rounded-lg px-1.5 py-1 text-left cursor-pointer"
                        >
                          <span class="material-symbols-outlined shrink-0 text-[18px] text-brand-500/85" aria-hidden="true">
                            {artifactIcon(artifact.lang)}
                          </span>
                          <span class="min-w-0">
                            <span class="block max-w-44 truncate text-[11px] font-semibold text-text-main">{artifactFileName(artifact.lang, artifact.index)}</span>
                            <span class="block text-[10px] text-text-subtle">{artifact.lang.toUpperCase()} · {artifact.code.length.toLocaleString()} B</span>
                          </span>
                        </button>
                        <div class="flex shrink-0 items-center gap-0.5">
                          <button
                            type="button"
                            onclick={() => void copyToClipboard(artifact.code)}
                            aria-label="Copy artifact"
                            class="flex size-6 items-center justify-center rounded text-text-muted hover:bg-surface-3 hover:text-text-main cursor-pointer"
                          >
                            <span class="material-symbols-outlined text-[14px]">content_copy</span>
                          </button>
                          <button
                            type="button"
                            onclick={() => downloadArtifact(artifact, artifact.index)}
                            aria-label="Download artifact"
                            class="flex size-6 items-center justify-center rounded text-text-muted hover:bg-surface-3 hover:text-text-main cursor-pointer"
                          >
                            <span class="material-symbols-outlined text-[14px]">download</span>
                          </button>
                        </div>
                      </div>
                    {/each}
                  </div>
                {/if}
              {/if}

              {#if turn.sources && turn.sources.length > 0 && !turn.pending}
                {@const open = openSources === i}
                {@const uniqueSources = turn.sources.filter(
                  (src, idx, arr) => arr.findIndex((x) => hostOf(x.url) === hostOf(src.url)) === idx,
                )}
                <div class="relative mt-1 inline-block max-w-full" data-sources-panel>
                  <button
                    type="button"
                    onclick={(event) => toggleSources(event, i)}
                    aria-expanded={open}
                    class="inline-flex h-8 items-center gap-2 rounded-full border pl-2 pr-2.5 transition-all cursor-pointer {open
                      ? 'border-brand-500/45 bg-brand-500/10 text-text-main'
                      : 'border-border bg-surface-2 text-text-main hover:border-brand-500/40'}"
                  >
                    <span class="isolate flex items-center -space-x-1.5">
                      {#each uniqueSources.slice(0, 5) as src, idx (src.url)}
                        <span class="relative flex" style={`z-index:${5 - idx}`}>
                          <SourceFavicon url={src.url} sizeClass="size-5 ring-2 ring-bg" />
                        </span>
                      {/each}
                      {#if turn.sources.length > Math.min(uniqueSources.length, 5)}
                        <span
                          class="relative flex size-5 items-center justify-center rounded-full bg-brand-500/15 text-[9px] font-mono font-bold text-brand-500 ring-2 ring-bg"
                        >
                          +{turn.sources.length - Math.min(uniqueSources.length, 5)}
                        </span>
                      {/if}
                    </span>
                    <span class="whitespace-nowrap text-[11.5px] font-semibold">
                      {turn.sources.length} {turn.sources.length === 1 ? 'source' : 'sources'}
                    </span>
                    <span
                      class="material-symbols-outlined text-[14px] text-text-muted transition-transform {open
                        ? 'rotate-180 text-brand-500'
                        : ''}"
                      aria-hidden="true"
                    >
                      expand_more
                    </span>
                  </button>
                  {#if open}
                    {#if isPhone}
                      <div
                        use:portal
                        data-sources-panel
                        class="fixed inset-x-0 bottom-0 z-[110] w-full overflow-hidden rounded-t-2xl border border-border bg-surface shadow-xl"
                      >
                        {@render sourcesPanelBody(turn.sources, 'max-h-[calc(60dvh-3rem)]')}
                      </div>
                    {:else if sourceAnchor}
                      <div
                        use:portal
                        data-sources-panel
                        class="fixed z-[110] w-[min(430px,92vw)] overflow-hidden rounded-2xl border border-border bg-surface shadow-xl"
                        style="left: {Math.max(8, Math.min(sourceAnchor.left, sourceAnchor.vw - 440))}px; {sourceAnchor.bottom +
                        8 +
                        332 >
                        sourceAnchor.vh
                          ? `bottom: ${sourceAnchor.vh - sourceAnchor.top + 8}px;`
                          : `top: ${sourceAnchor.bottom + 8}px;`}"
                      >
                        {@render sourcesPanelBody(turn.sources, 'max-h-72')}
                      </div>
                    {/if}
                  {/if}
                </div>
              {/if}

              {#if turn.role === 'assistant' && !turn.pending && turn.content}
                <div
                  data-turn-actions
                  class="mt-2.5 flex flex-wrap items-center gap-1 text-text-muted transition-opacity {i ===
                  turns.length - 1
                    ? 'opacity-85 hover:opacity-100'
                    : 'opacity-65 sm:opacity-0 sm:group-hover:opacity-100'}"
                >
                  {#if turn.versions && turn.versions.length > 1}
                    <div
                      data-version-pager
                      class="mr-1 inline-flex h-6 items-center gap-0.5 rounded-md border border-border bg-surface-2 px-0.5 font-mono text-[10px] text-text-muted"
                    >
                      <button
                        type="button"
                        disabled={(turn.versionIndex ?? 0) <= 0}
                        onclick={() => showVersion(turn, (turn.versionIndex ?? 0) - 1)}
                        aria-label="Previous version"
                        class="rounded p-0 hover:text-text-main disabled:opacity-35 cursor-pointer"
                      >
                        <span class="material-symbols-outlined text-[12px]">chevron_left</span>
                      </button>
                      <span class="px-0.5 tabular-nums">{(turn.versionIndex ?? 0) + 1}/{turn.versions.length}</span>
                      <button
                        type="button"
                        disabled={(turn.versionIndex ?? 0) >= turn.versions.length - 1}
                        onclick={() => showVersion(turn, (turn.versionIndex ?? 0) + 1)}
                        aria-label="Next version"
                        class="rounded p-0 hover:text-text-main disabled:opacity-35 cursor-pointer"
                      >
                        <span class="material-symbols-outlined text-[12px]">chevron_right</span>
                      </button>
                    </div>
                  {/if}
                  <button
                    data-turn-action="copy"
                    type="button"
                    onclick={() => void copyTurn(i)}
                    class="inline-flex h-6 items-center gap-1 rounded-md border border-border bg-surface-2 px-2 font-mono text-[10px] text-text-muted transition-colors hover:bg-surface-3 hover:text-text-main cursor-pointer"
                  >
                    {#if copiedTurn === i}
                      <svg class="size-3 shrink-0 text-success" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true">
                        <path d="M3 8.5l3 3 7-7" stroke-linecap="round" stroke-linejoin="round" />
                      </svg>
                    {:else}
                      <svg class="size-3 shrink-0" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true">
                        <rect x="5.5" y="5.5" width="7" height="8" rx="1.5" />
                        <path d="M3.5 10.5V3.5c0-.66.54-1.2 1.2-1.2h5.3" stroke-linecap="round" />
                      </svg>
                    {/if}
                    <span>{copiedTurn === i ? 'Copied' : 'Copy'}</span>
                  </button>
                  {#if i === turns.length - 1}
                    <button
                      data-turn-action="retry"
                      type="button"
                      onclick={() => void regenerate()}
                      disabled={streaming}
                      class="inline-flex h-6 items-center gap-1 rounded-md border border-border bg-surface-2 px-2 font-mono text-[10px] text-text-muted transition-colors hover:bg-surface-3 hover:text-text-main disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer"
                    >
                      <svg class="size-3 shrink-0" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
                        <path d="M13 8a5 5 0 1 1-1.46-3.54" stroke-linecap="round" />
                        <path d="M13 3.2v3.2h-3.2" stroke-linecap="round" stroke-linejoin="round" />
                      </svg>
                      <span>Retry</span>
                    </button>
                  {/if}
                </div>
              {/if}

              {#if turn.note && turn.note !== error && turn.note !== 'Stopped'}
                <p
                  data-turn-note
                  class="inline-flex items-center gap-1.5 rounded-full bg-warning/10 px-2.5 py-1 text-[11px] font-medium text-warning"
                >
                  <span class="material-symbols-outlined text-[14px]">info</span>
                  {turn.note}
                </p>
              {/if}
            </div>
          </article>
        {/each}
      {/if}
    </div>

    <!-- Fixed to the viewport on phones: the address bar changes the available
       height at runtime, so a sticky element can still end up short of the edge.
       From lg the layout is static and sticky is exact. -->
    <div class="sticky bottom-0 z-30 shrink-0 bg-gradient-to-t from-bg/75 via-bg/40 to-transparent px-2 pb-3 pt-2 backdrop-blur-xl sm:px-4 sm:pb-5 max-lg:fixed max-lg:inset-x-0 max-lg:bottom-0">
      {#if searchError}
        <p class="mb-3 flex items-start gap-2 rounded-lg bg-warning/10 px-3 py-2.5 text-xs font-medium text-warning">
          <span class="material-symbols-outlined shrink-0 text-[17px]">travel_explore</span>
          Web search: {searchError}
        </p>
      {/if}
      {#if error}
        <p
          class="mb-3 flex items-start gap-2 rounded-lg bg-error/10 px-3 py-2.5 text-xs font-medium text-error"
          role="alert"
        >
          <span class="material-symbols-outlined shrink-0 text-[17px]">error</span>
          {error}
        </p>
      {/if}
      <div class="mx-auto w-full max-w-3xl overflow-hidden rounded-3xl border border-border bg-surface shadow-sm transition-all focus-within:border-brand-500 focus-within:shadow-[var(--shadow-warm)]">
        {#if attachments.length > 0}
          <ScrollFade outerClass="px-3 pt-2.5" strip="composer-attachments">
            {#each attachments as file (file.id)}
              {#if file.kind === 'image'}
                <div class="relative shrink-0" data-unsupported={visionBlocked ? 'true' : undefined}>
                  <button
                    type="button"
                    onclick={() => openLightbox(file.payload, file.name)}
                    aria-label={`Preview ${file.name}`}
                    class="block h-20 w-20 overflow-hidden rounded-xl border bg-surface-2 cursor-zoom-in transition-transform hover:scale-[1.02] {visionBlocked
                      ? 'border-warning/70 ring-2 ring-warning/40'
                      : 'border-border'}"
                  >
                    <img
                      src={file.payload}
                      alt={file.name}
                      title={file.name}
                      class="h-full w-full object-cover"
                    />
                  </button>
                  <button
                    type="button"
                    onclick={() => (attachments = attachments.filter((a) => a.id !== file.id))}
                    aria-label={`Remove ${file.name}`}
                    class="absolute right-1 top-1 flex size-5 items-center justify-center rounded-full bg-black/65 text-white backdrop-blur transition-colors hover:bg-black/80 cursor-pointer"
                  >
                    <span class="material-symbols-outlined text-[13px]">close</span>
                  </button>
                </div>
              {:else}
                <div class="relative shrink-0" data-unsupported={file.kind === 'pdf' && pdfBlocked ? 'true' : undefined}>
                  <button
                    type="button"
                    onclick={() =>
                      file.kind === 'pdf'
                        ? openPdfPreview(file.name, file.payload, file.size)
                        : openFilePreview({ name: file.name, text: file.payload, mime: file.mime, size: file.size })}
                    aria-label={`Preview ${file.name}`}
                    class="flex h-20 w-28 flex-col items-center justify-center gap-1 rounded-xl border bg-surface-2 px-2 text-center text-brand-500/85 transition-colors hover:bg-surface-3 cursor-pointer {file.kind === 'pdf' &&
                    pdfBlocked
                      ? 'border-warning/70 ring-2 ring-warning/40'
                      : 'border-border'}"
                  >
                    <span class="material-symbols-outlined text-[24px]" aria-hidden="true">{file.kind === 'pdf' ? 'picture_as_pdf' : 'description'}</span>
                    <span class="w-full truncate text-[10px] font-medium text-text-muted">{file.name}</span>
                  </button>
                  <button
                    type="button"
                    onclick={() => (attachments = attachments.filter((a) => a.id !== file.id))}
                    aria-label={`Remove ${file.name}`}
                    class="absolute right-1 top-1 flex size-5 items-center justify-center rounded-full bg-black/65 text-white backdrop-blur transition-colors hover:bg-black/80 cursor-pointer"
                  >
                    <span class="material-symbols-outlined text-[13px]">close</span>
                  </button>
                </div>
              {/if}
            {/each}
          </ScrollFade>
        {/if}
        <input
          bind:this={fileInputEl}
          type="file"
          multiple
          accept={acceptTypes}
          class="hidden"
          onchange={onFilesPicked}
          aria-label="Attach files"
        />
        {#if attachmentBlocked}
          <p
            data-attachment-blocked
            class="mx-3 mt-2.5 flex items-start gap-1.5 rounded-lg bg-warning/10 px-2.5 py-2 text-[11px] font-medium text-warning"
          >
            <span class="material-symbols-outlined shrink-0 text-[15px]" aria-hidden="true">info</span>
            {blockedHint}
          </p>
        {/if}
        <textarea
          bind:this={promptEl}
          bind:value={prompt}
          onkeydown={onKeydown}
          rows="2"
          aria-label="Prompt to send"
          placeholder={modelId.trim() ? `Message ${modelId.trim()}…` : 'Pick a model, then ask anything…'}
          class="max-h-48 min-h-[64px] w-full resize-y bg-transparent px-4 pt-3 pb-1 text-sm text-text-main outline-none placeholder:text-text-subtle"
        ></textarea>
        <div class="flex items-center gap-1.5 px-2.5 pb-2.5">
          <div class="flex min-w-0 flex-1 items-center gap-1.5 overflow-x-auto [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
            <button
              type="button"
              onclick={() => fileInputEl?.click()}
              aria-label="Attach files"
              class="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-full border border-border bg-surface-2 px-3 text-[11px] font-medium text-text-muted transition-colors hover:text-text-main cursor-pointer"
            >
              <span class="material-symbols-outlined text-[15px]" aria-hidden="true">attach_file</span>
            </button>
            <button
              type="button"
              onclick={() => (webSearch = !webSearch)}
              aria-pressed={webSearch}
              aria-label="Search the web"
              class="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-full border px-3 text-[11px] font-medium transition-colors cursor-pointer {webSearch
                ? 'border-brand-500/50 bg-brand-500/10 text-brand-500'
                : 'border-border bg-surface-2 text-text-muted hover:text-text-main'}"
            >
              <span class="material-symbols-outlined text-[15px]" aria-hidden="true">{searching ? 'progress_activity' : 'search'}</span>
              Search
            </button>
            <button
              type="button"
              onclick={() => (replyView = replyView === 'markdown' ? 'raw' : 'markdown')}
              aria-pressed={replyView === 'raw'}
              class="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-full border border-border bg-surface-2 px-3 text-[11px] font-medium text-text-muted transition-colors hover:text-text-main cursor-pointer"
            >
              <span class="material-symbols-outlined text-[15px]" aria-hidden="true">
                {replyView === 'markdown' ? 'markdown' : 'code'}
              </span>
              {replyView === 'markdown' ? 'Markdown' : 'Raw'}
            </button>
          </div>
          {#if streaming}
            <button
              type="button"
              onclick={stop}
              aria-label="Stop"
              class="flex size-9 shrink-0 items-center justify-center rounded-full bg-error text-white transition-colors hover:opacity-90 cursor-pointer"
            >
              <span class="material-symbols-outlined text-[20px]">stop</span>
            </button>
          {:else}
            <button
              type="button"
              onclick={() => void send()}
              disabled={!modelId.trim() || !prompt.trim() || attachmentBlocked}
              aria-label="Send"
              class="flex size-9 shrink-0 items-center justify-center rounded-full bg-brand-500 text-white transition-colors hover:bg-brand-600 disabled:cursor-not-allowed disabled:opacity-40 cursor-pointer"
            >
              <span class="material-symbols-outlined text-[20px]">arrow_upward</span>
            </button>
          {/if}
        </div>
      </div>
    </div>
  </section>
{#if lightbox}
  <div
    use:portal
    data-image-lightbox={lightbox.kind === 'image' ? 'true' : undefined}
    data-file-preview={lightbox.kind !== 'image' ? 'true' : undefined}
    data-pdf-preview={lightbox.kind === 'pdf' ? 'true' : undefined}
    class="fixed inset-0 z-[200] flex items-center justify-center bg-black/85 p-4 backdrop-blur-sm"
    role="dialog"
    aria-modal="true"
    aria-label={lightbox.kind === 'image' ? 'Image preview' : 'File preview'}
    onclick={() => (lightbox = null)}
  >
    <button
      type="button"
      aria-label={lightbox.kind === 'image' ? 'Close image preview' : 'Close file preview'}
      onclick={() => (lightbox = null)}
      class="absolute right-4 top-4 z-10 flex size-9 items-center justify-center rounded-full bg-white/10 text-white backdrop-blur transition-colors hover:bg-white/20 cursor-pointer"
    >
      <span class="material-symbols-outlined text-[20px]">close</span>
    </button>
    {#if lightbox.kind === 'image'}
      <img
        src={lightbox.src}
        alt={lightbox.name}
        onclick={(event) => event.stopPropagation()}
        class="max-h-[88dvh] max-w-[94vw] rounded-2xl object-contain shadow-2xl"
      />
    {:else if lightbox.kind === 'pdf'}
      <div
        data-file-panel
        class="flex h-[min(80dvh,720px)] w-full max-w-4xl flex-col overflow-hidden rounded-2xl border border-border bg-surface shadow-2xl"
        onclick={(event) => event.stopPropagation()}
      >
        <div class="flex items-center gap-3 border-b border-border px-4 py-3 pr-14">
          <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
            <span class="material-symbols-outlined text-[20px]" aria-hidden="true">picture_as_pdf</span>
          </div>
          <div class="min-w-0 flex-1">
            <p class="truncate text-sm font-semibold text-text-main">{lightbox.name}</p>
            <p class="text-[10px] text-text-subtle">PDF{#if lightbox.size != null} · {formatBytes(lightbox.size)}{/if}</p>
          </div>
        </div>
        <iframe
          data-pdf-frame
          src={lightbox.src}
          title={lightbox.name}
          class="min-h-0 w-full flex-1 border-0 bg-bg-alt"
        ></iframe>
      </div>
    {:else}
      <div
        data-file-panel
        class="flex h-[min(70dvh,560px)] w-full max-w-3xl flex-col overflow-hidden rounded-2xl border border-border bg-surface shadow-2xl"
        onclick={(event) => event.stopPropagation()}
      >
        <div class="flex items-center gap-3 border-b border-border px-4 py-3 pr-14">
          <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
            <span class="material-symbols-outlined text-[20px]" aria-hidden="true">description</span>
          </div>
          <div class="min-w-0 flex-1">
            <p class="truncate text-sm font-semibold text-text-main">{lightbox.name}</p>
            <p class="text-[10px] text-text-subtle">
              {fileExtension(lightbox.name).toUpperCase()}{#if lightbox.size != null} · {formatBytes(lightbox.size)}{/if}
            </p>
          </div>
        </div>
        {#if lightbox.previewable && lightbox.text.length > 0}
          <div class="min-h-0 flex-1 overflow-auto bg-bg-alt p-4 custom-scrollbar">
            <pre class="code-preview whitespace-pre-wrap break-words font-code text-[12px] leading-relaxed text-text-main"><code>{@html highlightCodeHtml(lightbox.text, fileExtension(lightbox.name))}</code></pre>
          </div>
        {:else if lightbox.previewable}
          <div class="flex flex-1 flex-col items-center justify-center gap-3 px-6 py-12 text-center">
            <div class="flex size-12 items-center justify-center rounded-full bg-surface-2 text-text-subtle">
              <span class="material-symbols-outlined text-[24px]">description</span>
            </div>
            <div>
              <p class="text-sm font-semibold text-text-main">This file is empty</p>
              <p class="mt-1 max-w-sm text-xs leading-relaxed text-text-muted">There is no text to preview.</p>
            </div>
          </div>
        {:else}
          <div data-preview-empty class="flex flex-1 flex-col items-center justify-center gap-3 px-6 py-12 text-center">
            <div class="flex size-12 items-center justify-center rounded-full bg-surface-2 text-text-subtle">
              <span class="material-symbols-outlined text-[24px]">visibility_off</span>
            </div>
            <div>
              <p class="text-sm font-semibold text-text-main">Preview unavailable</p>
              <p class="mt-1 max-w-sm text-xs leading-relaxed text-text-muted">
                This attachment cannot be shown as plain text.
              </p>
            </div>
          </div>
        {/if}
      </div>
    {/if}
  </div>
{/if}

{#if showSettings}
  <div
    class="fixed inset-0 z-[100] flex items-end justify-center bg-black/75 backdrop-blur-sm p-0 md:items-center md:p-4"
    role="presentation"
    onclick={(e) => {
      if (e.target === e.currentTarget) showSettings = false
    }}
  >
    <div
      class="flex max-h-[92dvh] w-full flex-col rounded-t-2xl border border-border bg-surface shadow-2xl md:max-h-[90vh] md:max-w-lg md:rounded-2xl"
      role="dialog"
      aria-label="Session settings"
    >
      <div class="flex items-center justify-between gap-3 border-b border-border px-4 py-3.5 sm:px-5">
        <div class="min-w-0">
          <h3 class="text-base font-bold text-text-main">Session settings</h3>
          <p class="text-[11px] text-text-subtle">Key scope and sampling for the next turns. Nothing is stored.</p>
        </div>
        <button
          type="button"
          onclick={() => (showSettings = false)}
          aria-label="Close session settings"
          class="shrink-0 rounded-lg p-2 text-text-muted transition hover:bg-surface-2 hover:text-text-main cursor-pointer"
        >
          <span class="material-symbols-outlined text-[18px]">close</span>
        </button>
      </div>
      <div class="space-y-3 overflow-y-auto p-4 sm:p-5">
          <label class="block space-y-1.5">
            <span class="flex items-center gap-1.5 text-xs font-semibold text-text-main">
              <span class="material-symbols-outlined text-[16px] text-text-muted">key</span>
              API key scope
            </span>
            <select
              bind:value={keyId}
              aria-label="API key to bill the turn to"
              class="h-10 w-full cursor-pointer rounded-lg border border-border bg-bg px-3 text-sm text-text-main outline-none focus:border-brand-500"
            >
              <option value="">Global scope — no key</option>
              {#each keys as k (k.id)}
                <option value={k.id}>{k.name || k.keyDisplay || k.id}{k.policyName ? ` — ${k.policyName}` : ''}</option>
              {/each}
            </select>
            <span class="block text-[11px] leading-relaxed text-text-subtle">
              {selectedKey
                ? `Turns are billed to this key; its policy${selectedKey.policyName ? ` (${selectedKey.policyName})` : ''} sets the limits and model access.`
                : 'Keyless turns run in the global scope and are billed to nothing.'}
            </span>
          </label>
          <label class="block space-y-1.5">
            <span class="text-[11px] font-medium text-text-muted">System prompt</span>
            <textarea
              bind:value={gen.system}
              rows="2"
              aria-label="System prompt"
              placeholder="Optional instructions for the model…"
              class="w-full resize-y rounded-lg border border-border bg-bg px-3 py-2 text-xs text-text-main outline-none focus:border-brand-500"
            ></textarea>
          </label>
          <div class="space-y-1">
            <div class="flex items-center justify-between text-[11px]">
              <span class="font-medium text-text-muted">Temperature</span>
              <span class="font-mono text-text-main">{gen.temperature ?? 'default'}</span>
            </div>
            <input
              type="range"
              min="0"
              max="2"
              step="0.1"
              value={gen.temperature ?? 1}
              aria-label="Temperature"
              oninput={(e) => (gen.temperature = Number(e.currentTarget.value))}
              class="w-full accent-[var(--primary)] cursor-pointer"
            />
          </div>
          <div class="space-y-1">
            <div class="flex items-center justify-between text-[11px]">
              <span class="font-medium text-text-muted">Top P</span>
              <span class="font-mono text-text-main">{gen.topP ?? 'default'}</span>
            </div>
            <input
              type="range"
              min="0"
              max="1"
              step="0.05"
              value={gen.topP ?? 1}
              aria-label="Top P"
              oninput={(e) => (gen.topP = Number(e.currentTarget.value))}
              class="w-full accent-[var(--primary)] cursor-pointer"
            />
          </div>
          <div class="grid grid-cols-2 gap-2">
            {#each NUMERIC_PARAMS as param (param.key)}
              <label class="space-y-1">
                <span class="block text-[11px] font-medium text-text-muted">{param.label}</span>
                <input
                  type="number"
                  value={gen[param.key] ?? ''}
                  placeholder="default"
                  aria-label={param.label}
                  oninput={(e) => (gen[param.key] = optionalNumber(e.currentTarget.value))}
                  class="h-9 w-full rounded-lg border border-border bg-bg px-2.5 text-xs text-text-main outline-none focus:border-brand-500"
                />
              </label>
            {/each}
          </div>
          <label class="block space-y-1">
            <span class="block text-[11px] font-medium text-text-muted">Stop sequences</span>
            <input
              type="text"
              bind:value={gen.stop}
              placeholder="Comma or newline separated"
              aria-label="Stop sequences"
              class="h-9 w-full rounded-lg border border-border bg-bg px-2.5 text-xs text-text-main outline-none focus:border-brand-500"
            />
          </label>
          <div class="flex items-center justify-between gap-2">
            <p class="text-[11px] leading-relaxed text-text-subtle">
              Empty fields are not sent: the provider's own default applies.
            </p>
            {#if genTouched}
              <button
                type="button"
                onclick={resetGen}
                class="shrink-0 text-[11px] font-medium text-brand-500 hover:underline cursor-pointer"
              >
                Reset
              </button>
            {/if}
          </div>
      </div>
    </div>
  </div>
{/if}

  <ModelPickerModal
    isOpen={showModelPicker}
    target="playground"
    {connections}
    {combos}
    {providerNodes}
    addedModelValues={modelId ? [modelId] : []}
    onSelect={(val) => {
      modelId = val
      showModelPicker = false
    }}
    onDeselect={() => {
      modelId = ''
      showModelPicker = false
    }}
    onClose={() => (showModelPicker = false)}
  />
</div>
