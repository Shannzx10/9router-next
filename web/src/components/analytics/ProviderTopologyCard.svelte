<script lang="ts">
  import { onMount } from 'svelte'
  import type { ActiveRequestItem } from './types'
  import ProviderArtwork from '../providers/ProviderArtwork.svelte'

  interface ProviderNodeItem {
    id: string
    name: string
    color?: string
    type?: string
    alias?: string
  }

  interface Props {
    providers?: ProviderNodeItem[]
    activeRequests?: ActiveRequestItem[]
    pulseProvider?: string
    lastProvider?: string
    errorProvider?: string
    onRefresh?: () => void
  }

  let {
    providers = [],
    activeRequests = [],
    pulseProvider = '',
    lastProvider = '',
    errorProvider = '',
  }: Props = $props()

  // Upstream parity (#4615): an empty list renders an empty state, it does not
  // fall back to a hardcoded free-provider roster. Those nodes have no
  // connection behind them, and upstream #4615 exists precisely because
  // drawing them unconditionally made an idle map look busy — so a catalog
  // fallback here would re-introduce the very bug that PR removed, on the one
  // screen where nothing is actually in use.
  let displayProviders = $derived(providers)

  let activeProviderIds = $derived.by(() => {
    const set = new Set<string>()
    for (const r of activeRequests) {
      const p = r.provider?.toLowerCase().trim()
      if (p) set.add(p)
    }
    return set
  })

  let hasPulse = $derived(Boolean(pulseProvider))
  let activeCount = $derived(
    Math.max(activeRequests.reduce((sum, r) => sum + (r.count || 1), 0), hasPulse ? 1 : 0)
  )
  // Container sizing and fitView state
  let containerEl = $state<HTMLDivElement | null>(null)
  let containerWidth = $state(800)
  let containerHeight = $state(480)

  // Zoom & Pan transforms
  let zoom = $state(0.85)
  let panX = $state(0)
  let panY = $state(0)
  let isDragging = $state(false)
  let dragStart = { x: 0, y: 0 }

  // Touch support. On a phone the map used to hand every one-finger move to the
  // page, so the card could not be panned at all — it just scrolled the dashboard.
  // The card owns its gestures (`touch-none`) and tracks every pointer: one pans,
  // two pinch-zoom around their midpoint, like a normal map.
  const MIN_ZOOM = 0.25
  const MAX_ZOOM = 2.2
  let pointers = new Map<number, { x: number; y: number }>()
  let pinchStart: {
    dist: number
    zoom: number
    midX: number
    midY: number
    panX: number
    panY: number
  } | null = null

  // Upstream exact node radius formula:
  // s = providers.length
  // a = Math.max(320, 204 * s / (2 * Math.PI)) // rx
  // i = Math.max(200, 0.55 * a)                 // ry
  //
  // On a phone the upstream 320px radius put the side nodes outside the card, so
  // they were clipped on first paint and the ring could not be read at all. The
  // radius is capped at a share of the container there and the node cards shrink
  // with it, so the whole map is in view before the user pans anything.
  const compact = $derived(containerWidth > 0 && containerWidth < 520)
  let geometry = $derived.by(() => {
    const s = displayProviders.length
    const upstreamRx = Math.max(320, (204 * s) / (2 * Math.PI))
    // Compact ring: half the card width, so neighbouring nodes keep a gap between
    // their cards. Anything tighter and the LEFT/RIGHT nodes overlap each other.
    const rx = compact ? Math.min(upstreamRx, Math.max(150, containerWidth * 0.5)) : upstreamRx
    const ry = compact
      ? Math.min(0.55 * rx, Math.max(110, containerHeight * 0.32))
      : Math.max(200, 0.55 * rx)

    const nodes = displayProviders.map((p, idx) => {
      const angle = -Math.PI / 2 + (2 * Math.PI * idx) / s
      const x = rx * Math.cos(angle)
      const y = ry * Math.sin(angle)

      const pid = p.id.toLowerCase().trim()
      const pname = (p.name || '').toLowerCase().trim()
      const palias = (p.alias || '').toLowerCase().trim()
      const isProviderMatch = (target: string) => {
        if (!target) return false
        const t = target.toLowerCase().trim()
        return t === pid || t === pname || (Boolean(palias) && t === palias)
      }

      const isActive =
        activeProviderIds.has(pid) ||
        activeProviderIds.has(pname) ||
        (Boolean(palias) && activeProviderIds.has(palias)) ||
        (hasPulse && isProviderMatch(pulseProvider))
      const isLast = !isActive && Boolean(lastProvider) && isProviderMatch(lastProvider)
      const isError = !isActive && Boolean(errorProvider) && isProviderMatch(errorProvider)
      // Edge handle coordinates based on angle
      let sourceX = 0
      let sourceY = 0
      let targetX = x
      let targetY = y
      let isVertical = false

      if (
        Math.abs(angle + Math.PI / 2) < Math.PI / 4 ||
        Math.abs(angle - (3 * Math.PI) / 2) < Math.PI / 4
      ) {
        // Top quadrant
        sourceX = 0
        sourceY = -22
        targetX = x
        targetY = y + 26
        isVertical = true
      } else if (Math.abs(angle - Math.PI / 2) < Math.PI / 4) {
        // Bottom quadrant
        sourceX = 0
        sourceY = 22
        targetX = x
        targetY = y - 26
        isVertical = true
      } else if (angle > -Math.PI / 2 && angle < Math.PI / 2) {
        // Right quadrant
        sourceX = 65
        sourceY = 0
        targetX = x - 75
        targetY = y
        isVertical = false
      } else {
        // Left quadrant
        sourceX = -65
        sourceY = 0
        targetX = x + 75
        targetY = y
        isVertical = false
      }

      const path = isVertical
        ? `M ${sourceX} ${sourceY} C ${sourceX} ${(sourceY + targetY) / 2}, ${targetX} ${(sourceY + targetY) / 2}, ${targetX} ${targetY}`
        : `M ${sourceX} ${sourceY} C ${(sourceX + targetX) / 2} ${sourceY}, ${(sourceX + targetX) / 2} ${targetY}, ${targetX} ${targetY}`

      const returnPath = isVertical
        ? `M ${targetX} ${targetY} C ${targetX} ${(sourceY + targetY) / 2}, ${sourceX} ${(sourceY + targetY) / 2}, ${sourceX} ${sourceY}`
        : `M ${targetX} ${targetY} C ${(sourceX + targetX) / 2} ${targetY}, ${(sourceX + targetX) / 2} ${sourceY}, ${sourceX} ${sourceY}`

      return {
        ...p,
        x,
        y,
        isActive,
        isLast,
        isError,
        path,
        returnPath,
        color: p.color || '#6b7280'
      }
    })

    return { rx, ry, nodes }
  })

  function fitView() {
    if (!containerWidth || !containerHeight) return
    // The margins are the node card plus the gap around it: 220px for the full
    // card, 110px for the compact one. A wider margin than the node actually
    // needs would shrink the whole map for no reason.
    // The node card is ~150px wide (96 on compact, but a long name wins), and
    // the fit has to leave room for both halves of the ring plus that card.
    const nodeRoom = compact ? 160 : 220
    const requiredWidth = 2 * geometry.rx + nodeRoom
    const requiredHeight = 2 * geometry.ry + (compact ? 90 : 120)
    const scaleX = (containerWidth - 16) / requiredWidth
    const scaleY = (containerHeight - 16) / requiredHeight
    zoom = Math.min(1.05, Math.max(compact ? 0.35 : 0.5, Math.min(scaleX, scaleY)))
    panX = 0
    panY = 0
  }

  let prevNodeCount = 0
  $effect(() => {
    const count = geometry.nodes.length
    if (count !== prevNodeCount) {
      prevNodeCount = count
      fitView()
    }
  })
  function clampZoom(value: number) {
    return Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, value))
  }

  function handlePointerDown(e: PointerEvent) {
    if ((e.target as HTMLElement).closest('button')) return
    pointers.set(e.pointerId, { x: e.clientX, y: e.clientY })
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)

    if (pointers.size === 1) {
      isDragging = true
      dragStart = { x: e.clientX - panX, y: e.clientY - panY }
      return
    }

    // Second finger down: the drag becomes a pinch, measured from this instant.
    isDragging = false
    const [a, b] = [...pointers.values()]
    pinchStart = {
      dist: Math.hypot(a.x - b.x, a.y - b.y),
      zoom,
      midX: (a.x + b.x) / 2,
      midY: (a.y + b.y) / 2,
      panX,
      panY
    }
  }

  function handlePointerMove(e: PointerEvent) {
    if (!pointers.has(e.pointerId)) return
    pointers.set(e.pointerId, { x: e.clientX, y: e.clientY })

    if (pointers.size >= 2 && pinchStart) {
      const [a, b] = [...pointers.values()]
      const dist = Math.hypot(a.x - b.x, a.y - b.y)
      if (pinchStart.dist > 0) zoom = clampZoom(pinchStart.zoom * (dist / pinchStart.dist))
      panX = pinchStart.panX + ((a.x + b.x) / 2 - pinchStart.midX)
      panY = pinchStart.panY + ((a.y + b.y) / 2 - pinchStart.midY)
      return
    }

    if (!isDragging) return
    panX = e.clientX - dragStart.x
    panY = e.clientY - dragStart.y
  }

  function handlePointerUp(e: PointerEvent) {
    pointers.delete(e.pointerId)
    try {
      ;(e.currentTarget as HTMLElement).releasePointerCapture(e.pointerId)
    } catch {}

    if (pointers.size < 2) pinchStart = null
    if (pointers.size === 0) isDragging = false
  }

  function handleWheel(e: WheelEvent) {
    e.preventDefault()
    const zoomFactor = e.deltaY < 0 ? 1.08 : 0.92
    zoom = clampZoom(zoom * zoomFactor)
  }

  onMount(() => {
    if (!containerEl) return
    const observer = new ResizeObserver((entries) => {
      for (const entry of entries) {
        containerWidth = entry.contentRect.width || 800
        containerHeight = entry.contentRect.height || 480
        fitView()
      }
    })
    observer.observe(containerEl)
    fitView()
    return () => observer.disconnect()
  })
</script>

<div
  bind:this={containerEl}
  role="region"
  aria-label="Provider topology map"
  class="h-[320px] w-full min-w-0 touch-none rounded-md bg-bg-subtle/30 sm:h-[480px] relative overflow-hidden select-none cursor-grab active:cursor-grabbing"
  onpointerdown={handlePointerDown}
  onpointermove={handlePointerMove}
  onpointerup={handlePointerUp}
  onpointercancel={handlePointerUp}
  onwheel={handleWheel}
>
  <!-- Interactive Viewport Layer (centered at 0, 0) -->
  <div
    class="absolute inset-0 pointer-events-none"
    style="transform: translate({containerWidth / 2 + panX}px, {containerHeight / 2 + panY}px) scale({zoom}); transform-origin: 0 0;"
  >
    <!-- SVG Layer for Bezier Edges -->
    <svg class="absolute inset-0 overflow-visible pointer-events-none" style="transform: translate(0, 0);">

      <!-- Edges connecting router to provider nodes -->
      {#each geometry.nodes as node (node.id)}
        {#if node.isActive}
          <!-- Expanding Shockwave Ripples from Provider Target -->
          <g class="topology-shockwave-group">
            <circle
              cx={node.x}
              cy={node.y}
              r="35"
              fill="none"
              stroke={node.color || '#22d3ee'}
              opacity="0"
            >
              <animate attributeName="r" values="32;105" dur="1.1s" repeatCount="indefinite" />
              <animate attributeName="opacity" values="0.85;0" dur="1.1s" repeatCount="indefinite" />
              <animate attributeName="stroke-width" values="3.5;0.5" dur="1.1s" repeatCount="indefinite" />
            </circle>
          </g>

          <!-- Bidirectional Neural Stream (Router <-> Provider) -->
          <g class="topology-edge-electric">
            <!-- 1. Outgoing Prompt Stream: Outer electric halo (Router -> Provider) -->
            <path
              d={node.path}
              fill="none"
              stroke="#22d3ee"
              stroke-width="10"
              stroke-opacity="0.32"
              stroke-linecap="round"
              class="topology-edge-halo"
            />
            <!-- 2. Mid plasma forward stream -->
            <path
              d={node.path}
              fill="none"
              stroke="#06b6d4"
              stroke-width="4.5"
              stroke-opacity="0.8"
              stroke-linecap="round"
              class="topology-edge-plasma"
            />
            <!-- 3. Hot core laser forward beam -->
            <path
              d={node.path}
              fill="none"
              stroke="#f8fafc"
              stroke-width="2"
              class="topology-edge-kame"
            />

            <!-- 4. Incoming Token Stream: Reverse emerald/gold plasma (Provider -> Router) -->
            <path
              d={node.returnPath}
              fill="none"
              stroke="#10b981"
              stroke-width="3"
              stroke-opacity="0.9"
              class="topology-edge-return"
            />
            <path
              d={node.returnPath}
              fill="none"
              stroke="#fef08a"
              stroke-width="1.4"
              class="topology-edge-return"
            />

            <!-- One forwarding token and one returning token per hop. The
                 previous version ran three forward dots, four reverse dots and
                 four sparks, and every one of them carried a drop-shadow
                 filter, so each frame re-rasterised the filter region of every
                 active edge (issue #381 follow-up). -->
            <circle r="4.5" fill="#38bdf8" opacity="0.95">
              <animateMotion dur="0.42s" repeatCount="indefinite" path={node.path} />
            </circle>
            <circle r="4.2" fill="#34d399" opacity="0.95">
              <animateMotion dur="0.48s" repeatCount="indefinite" path={node.returnPath} />
            </circle>
          </g>
        {:else if node.isLast}
          <!-- Last Provider Active Edge (Amber) -->
          <path
            d={node.path}
            fill="none"
            stroke="#f59e0b"
            stroke-width="2"
            opacity="0.7"
          />
        {:else if node.isError}
          <!-- Error Edge (Red) -->
          <path
            d={node.path}
            fill="none"
            stroke="#ef4444"
            stroke-width="2.5"
            opacity="0.9"
          />
        {:else}
          <!-- Inactive Subtle Edge -->
          <path
            d={node.path}
            fill="none"
            stroke="var(--color-border)"
            stroke-width="1"
            opacity="0.3"
          />
        {/if}
      {/each}
      <!-- Center Router Absorption Rings when activeCount > 0 -->
      {#if activeCount > 0}
        <g class="topology-router-absorption">
          <circle
            cx="0"
            cy="0"
            r="30"
            fill="none"
            stroke="#22d3ee"
            stroke-dasharray="5 5"
            opacity="0"
          >
            <animate attributeName="r" values="55;20" dur="0.9s" repeatCount="indefinite" />
            <animate attributeName="opacity" values="0;0.8;0" dur="0.9s" repeatCount="indefinite" />
            <animate attributeName="stroke-width" values="1;2.5;0.5" dur="0.9s" repeatCount="indefinite" />
          </circle>
          <circle
            cx="0"
            cy="0"
            r="30"
            fill="none"
            stroke="#facc15"
            stroke-dasharray="4 6"
            opacity="0"
          >
            <animate attributeName="r" values="65;24" dur="1.1s" begin="0.45s" repeatCount="indefinite" />
            <animate attributeName="opacity" values="0;0.7;0" dur="1.1s" begin="0.45s" repeatCount="indefinite" />
            <animate attributeName="stroke-width" values="0.8;2;0.5" dur="1.1s" begin="0.45s" repeatCount="indefinite" />
          </circle>
        </g>
      {/if}
    </svg>

    <!-- HTML Router Node (Center 0, 0). Hidden while the map is empty: the
         core would sit under the empty-state message and the two overlapped. -->
    {#if displayProviders.length > 0}
    <div
      class="absolute z-10 flex items-center justify-center rounded-xl border-2 px-3 py-2 sm:px-5 sm:py-3 min-w-[108px] sm:min-w-[130px] {activeCount > 0 ? 'topology-router-core border-yellow-300 bg-surface bg-gradient-to-br from-primary/25 via-yellow-400/15 to-cyan-400/20' : 'border-primary bg-surface shadow-md'} pointer-events-auto"
      style="left: 0px; top: 0px; transform: translate(-50%, -50%);"
    >
      <span class="mr-2 flex size-8 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-black p-1.5">
        <img
          src="/favicon.svg?v=padded"
          alt="9router-next"
          class="h-full w-full object-contain {activeCount > 0 ? 'topology-router-icon' : ''}"
          loading="lazy"
          decoding="async"
        />
      </span>
      <span class="text-sm font-bold {activeCount > 0 ? 'topology-router-label text-yellow-300' : 'text-primary'}">
        9router-next
      </span>
      {#if activeCount > 0}
        <span class="ml-2 px-1.5 py-0.5 rounded-full bg-yellow-400 text-black text-xs font-bold topology-router-badge">
          {activeCount}
        </span>
      {/if}
    </div>
    {/if}
    <!-- HTML Provider Nodes -->
    {#each geometry.nodes as node (node.id)}
      <div
        class="absolute flex items-center gap-2 rounded-lg border-2 bg-bg px-2.5 py-2 shadow-sm transition-all duration-300 pointer-events-auto sm:gap-2.5 sm:px-4 sm:py-2.5 {node.isActive ? 'topology-node-active-bounce' : ''}"
        style="left: {node.x}px; top: {node.y}px; transform: translate(-50%, -50%); border-color: {node.isActive ? node.color : node.isLast ? '#f59e0b' : 'var(--color-border)'}; box-shadow: {node.isActive ? `0 0 0 2px ${node.color}33` : node.isLast ? '0 0 8px rgba(245, 158, 11, 0.25)' : 'none'}; min-width: {compact ? '96px' : '150px'};"
      >
        <!-- Sidebar treatment: a tinted tile with the artwork inset on all
             four sides, no border. The provider PNGs are opaque squares, so
             the gap has to come from the image size, not from padding. -->
        <span
          class="flex size-7 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-white/5 sm:size-8"
        >
          <ProviderArtwork id={node.id} class="size-5 object-contain" />
        </span>
        <span
          class="truncate text-xs font-medium sm:max-w-[200px] sm:text-base"
          style="color: {node.isActive ? node.color : 'var(--color-text)'}"
          title={node.name}
        >
          {node.name}
        </span>

        <!-- Active indicator -->
        {#if node.isActive}
          <div class="flex items-center gap-1.5 ml-auto shrink-0">
            <span class="hidden rounded border border-emerald-500/30 bg-emerald-500/15 px-1.5 py-0.5 text-[10px] font-bold uppercase tracking-wider text-emerald-400 sm:inline">
              Live
            </span>
            <span class="relative flex h-2 w-2">
              <span
                class="animate-ping absolute inline-flex h-full w-full rounded-full opacity-75"
                style="background-color: {node.color};"
              ></span>
              <span
                class="relative inline-flex rounded-full h-2 w-2"
                style="background-color: {node.color};"
              ></span>
            </span>
          </div>
        {/if}
      </div>
    {/each}
  </div>
  <!-- Upstream empty state: nothing has been used in the period, so there is
       nothing honest to draw. The router core and the zoom controls stay put so
       the card keeps its shape instead of collapsing. -->
  {#if displayProviders.length === 0}
    <div class="pointer-events-none absolute inset-0 z-10 flex flex-col items-center justify-center gap-1 px-4 text-center">
      <span class="material-symbols-outlined text-[24px] text-text-muted/40">hub</span>
      <p class="text-xs text-text-muted">No providers connected</p>
    </div>
  {/if}

  <!-- Compact screens only: the card owns its gestures, so say so instead of
       letting a swipe look broken. -->
  <div class="pointer-events-none absolute right-3 top-3 z-20 flex items-center gap-1 rounded-full border border-border bg-surface/90 px-2 py-1 text-[10px] text-text-muted backdrop-blur sm:hidden">
    <span class="material-symbols-outlined text-[12px] leading-none">pan_tool</span>
    Drag · pinch
  </div>

  <!-- Bottom-left React Flow style controls -->
  <div class="absolute bottom-4 left-4 z-20 flex flex-col rounded-md border border-border bg-surface/90 shadow-md overflow-hidden backdrop-blur">
    <button
      type="button"
      onclick={() => (zoom = Math.min(2.5, zoom * 1.2))}
      class="p-1.5 text-text-muted hover:text-text-main hover:bg-surface-2 transition-colors border-b border-border cursor-pointer flex items-center justify-center"
      title="Zoom In"
      aria-label="Zoom In"
    >
      <span class="material-symbols-outlined text-[16px]">add</span>
    </button>
    <button
      type="button"
      onclick={() => (zoom = Math.max(0.2, zoom / 1.2))}
      class="p-1.5 text-text-muted hover:text-text-main hover:bg-surface-2 transition-colors border-b border-border cursor-pointer flex items-center justify-center"
      title="Zoom Out"
      aria-label="Zoom Out"
    >
      <span class="material-symbols-outlined text-[16px]">remove</span>
    </button>
    <button
      type="button"
      onclick={fitView}
      class="p-1.5 text-text-muted hover:text-text-main hover:bg-surface-2 transition-colors cursor-pointer flex items-center justify-center"
      title="Fit View"
      aria-label="Fit View"
    >
      <span class="material-symbols-outlined text-[16px]">crop_free</span>
    </button>
  </div>
</div>
