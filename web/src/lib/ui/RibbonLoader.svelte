<!--
  RibbonLoader — the twisted-ribbon loading animation (9router-next).

  Extracted from AppLoader so any surface can use the same loader: the
  global overlay centres it large, the changelog modal shows it small above
  its caption. A canvas drawing a ribbon shaded by a cosine palette,
  far-to-near each frame; `prefers-reduced-motion` slows it instead of
  removing it. The loop runs while the component is mounted and stops on
  destroy, so an idle surface pays nothing for it.
-->
<script lang="ts">
  import { onMount } from 'svelte'

  let { class: className = 'h-44 w-44' }: { class?: string } = $props()

  let canvas: HTMLCanvasElement | null = $state(null)
  let raf = 0
  let running = false

  const T = Math.PI * 2
  const N = 90
  let W = 0
  let H = 0
  let slow = 1

  function fit(): void {
    if (!canvas) return
    const d = window.devicePixelRatio || 1
    W = canvas.width = canvas.clientWidth * d
    H = canvas.height = canvas.clientHeight * d
  }

  // Smooth cosine palette, a perfect loop.
  function pal(u: number, k: number): number[] {
    return [0, 0.33, 0.67].map((o) => (0.5 + 0.5 * Math.cos(T * (u + o))) * 255 * k)
  }

  function frame(ms: number): void {
    if (!running || !canvas) return
    const g = canvas.getContext('2d')
    if (!g) return
    const ph = (((ms / 1000) * slow) / 3) % 1 * T
    const ay = 0.7 * Math.sin(ph)
    const ca = Math.cos(ay)
    const sa = Math.sin(ay)
    const S = Math.min(W, H) * 0.42
    const pr = ([x, y, z]: number[]): number[] => {
      const X = x * ca + z * sa
      const Z = -x * sa + z * ca
      const s = 1 / (1 + Z * 0.4)
      return [W / 2 + X * s * S, H / 2 + y * s * S, Z]
    }
    const P: number[][][] = []
    const ths: number[] = []
    for (let i = 0; i <= N; i++) {
      // S-curve ribbon, tapered ends, twisting along its length.
      const t = i / N
      const w = Math.pow(Math.sin(Math.PI * t), 0.8) * 0.34
      const th = t * 4.5 - ph
      const y = 0.3 * Math.sin(T * t + ph)
      const x = (t - 0.5) * 2
      const dy = w * Math.cos(th)
      const dz = w * Math.sin(th)
      P.push([
        [x, y + dy, dz],
        [x, y - dy, -dz],
      ])
      ths.push(th)
    }
    const q: { p: number[][]; z: number; t: number; th: number }[] = []
    for (let i = 0; i < N; i++) {
      const a = P[i]
      const b = P[i + 1]
      const p = [pr(a[0]), pr(b[0]), pr(b[1]), pr(a[1])]
      q.push({ p, z: (p[0][2] + p[1][2] + p[2][2] + p[3][2]) / 4, t: i / N, th: ths[i] })
    }
    q.sort((m, n) => n.z - m.z) // farthest first
    g.clearRect(0, 0, W, H)
    g.lineWidth = 1.5
    g.lineJoin = 'round'
    for (const k of q) {
      const sh = 0.35 + 0.65 * Math.abs(Math.cos(k.th + ay))
      const hl = Math.pow(sh, 10) * 70
      const col = pal(k.t * 0.55 + ph / T, sh).map((v) => Math.min(255, (v + hl) | 0))
      g.fillStyle = g.strokeStyle = `rgb(${col[0]},${col[1]},${col[2]})`
      g.beginPath()
      k.p.forEach((v, j) => (j ? g.lineTo(v[0], v[1]) : g.moveTo(v[0], v[1])))
      g.closePath()
      g.fill()
      g.stroke()
    }
    raf = requestAnimationFrame(frame)
  }

  function start(): void {
    if (running || !canvas) return
    running = true
    raf = requestAnimationFrame(frame)
  }

  function stop(): void {
    running = false
    cancelAnimationFrame(raf)
  }

  onMount(() => {
    slow = window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 0.2 : 1
    fit()
    window.addEventListener('resize', fit)
    start()
    return () => {
      window.removeEventListener('resize', fit)
      stop()
    }
  })
</script>

<canvas bind:this={canvas} class="block {className}"></canvas>
