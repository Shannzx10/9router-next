<script lang="ts">
  // Custom logo for a provider node: paste an image URL, or upload a file.
  //
  // Uploads are downscaled client-side to at most 128x128 and stored as a
  // data URI in the node itself, so the logo needs no external hosting and
  // survives the upstream being offline. SVG uploads are kept as-is (they
  // are already resolution-independent); the server caps the stored size.
  import Button from '../../lib/ui/Button.svelte'
  import Input from '../../lib/ui/Input.svelte'

  interface Props {
    /** The icon value: '' (generic artwork), an http(s) URL, or a data URI. */
    value: string
  }

  let { value = $bindable('') }: Props = $props()

  let error = $state('')
  let previewFailed = $state(false)
  let fileInput = $state<HTMLInputElement | null>(null)

  const MAX_DIMENSION = 128
  const ACCEPTED = ['image/png', 'image/jpeg', 'image/webp', 'image/svg+xml', 'image/gif']

  // The URL box shows a data URI as a label, not as thousands of base64
  // characters the operator cannot edit anyway.
  let urlText = $derived(value.startsWith('data:') ? '' : value)
  let isUpload = $derived(value.startsWith('data:'))

  function setFromUrl(text: string) {
    value = text.trim()
    error = ''
    previewFailed = false
  }

  async function handleFile(event: Event) {
    const input = event.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return
    error = ''
    previewFailed = false
    if (!ACCEPTED.includes(file.type)) {
      error = 'Choose a PNG, JPEG, WebP, SVG or GIF image.'
      return
    }
    try {
      value = file.type === 'image/svg+xml' ? await readAsDataUri(file) : await downscale(file)
    } catch {
      error = 'That image could not be read.'
    }
  }

  function readAsDataUri(file: File): Promise<string> {
    return new Promise((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(String(reader.result))
      reader.onerror = () => reject(reader.error)
      reader.readAsDataURL(file)
    })
  }

  async function downscale(file: File): Promise<string> {
    const bitmap = await createImageBitmap(file)
    const scale = Math.min(1, MAX_DIMENSION / Math.max(bitmap.width, bitmap.height))
    const width = Math.max(1, Math.round(bitmap.width * scale))
    const height = Math.max(1, Math.round(bitmap.height * scale))
    const canvas = document.createElement('canvas')
    canvas.width = width
    canvas.height = height
    const ctx = canvas.getContext('2d')
    if (!ctx) throw new Error('canvas unavailable')
    ctx.drawImage(bitmap, 0, 0, width, height)
    bitmap.close()
    // PNG keeps transparency; a 128px logo stays far under the server cap.
    return canvas.toDataURL('image/png')
  }

  function clear() {
    value = ''
    error = ''
    previewFailed = false
  }
</script>

<div class="flex flex-col gap-1.5">
  <span class="text-sm font-medium text-text-main">Icon / Logo</span>
  <div class="flex items-start gap-3">
    <div
      class="flex size-11 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-border bg-black/5 dark:bg-white/5"
      role="img"
      aria-label="Icon preview"
    >
      {#if value && !previewFailed}
        <img
          src={value}
          alt=""
          class="max-h-8 max-w-8 object-contain"
          onerror={() => (previewFailed = true)}
        />
      {:else}
        <span class="material-symbols-outlined text-[20px] text-text-muted" aria-hidden="true">image</span>
      {/if}
    </div>
    <div class="flex min-w-0 flex-1 flex-col gap-2">
      <Input
        value={urlText}
        oninput={(e) => setFromUrl((e.currentTarget as HTMLInputElement).value)}
        placeholder={isUpload ? 'Uploaded image (paste a URL to replace it)' : 'https://example.com/logo.png'}
        hint="Optional. Shown on this provider's card and detail page instead of the generic artwork."
        inputClass="font-mono"
      />
      <div class="flex flex-wrap gap-2">
        <Button variant="secondary" onclick={() => fileInput?.click()}>Upload image</Button>
        {#if value}
          <Button variant="ghost" onclick={clear}>Clear</Button>
        {/if}
      </div>
      <input
        bind:this={fileInput}
        type="file"
        accept="image/png,image/jpeg,image/webp,image/svg+xml,image/gif"
        class="hidden"
        onchange={handleFile}
      />
      {#if error}
        <p class="text-xs text-red-500" role="alert">{error}</p>
      {:else if previewFailed}
        <p class="text-xs text-red-500" role="alert">That icon could not be loaded; the generic artwork will show instead.</p>
      {/if}
    </div>
  </div>
</div>
