<script lang="ts">
  // Port of decolua/9router src/shared/components/Modal.js ConfirmModal
  import Button from './Button.svelte'
  import Modal from './Modal.svelte'

  let {
    isOpen = false,
    onClose,
    onConfirm,
    title = 'Confirm',
    message = '',
    confirmText = 'Confirm',
    cancelText = 'Cancel',
    variant = 'danger',
    loading = false,
    hideCancel = false,
  }: {
    isOpen?: boolean
    onClose?: () => void
    onConfirm?: () => void
    title?: string
    message?: string
    confirmText?: string
    cancelText?: string
    variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'danger' | 'success'
    loading?: boolean
    /** Single-action mode: the dialog only acknowledges (used for alerts). */
    hideCancel?: boolean
  } = $props()

  type Tone = { ring: string; iconName: string }
  const tones: Record<string, Tone> = {
    danger: { ring: 'bg-rose-500/10 text-rose-400', iconName: 'warning' },
    success: { ring: 'bg-emerald-500/10 text-emerald-400', iconName: 'check_circle' },
    primary: { ring: 'bg-brand-500/10 text-brand-500', iconName: 'info' },
  }
  let tone = $derived(tones[variant] ?? tones.primary)
</script>

{#snippet footer()}
  {#if !hideCancel}
    <Button variant="ghost" onclick={() => onClose?.()} disabled={loading}>
      {cancelText}
    </Button>
  {/if}
  <Button {variant} onclick={() => onConfirm?.()} {loading}>
    {confirmText}
  </Button>
{/snippet}

<Modal {isOpen} {onClose} {title} size="sm" {footer}>
  <div class="flex items-start gap-3">
    <span class="flex size-9 shrink-0 items-center justify-center rounded-full {tone.ring}">
      <span class="material-symbols-outlined text-[18px]">{tone.iconName}</span>
    </span>
    <p class="pt-1.5 text-sm leading-relaxed text-text-muted">{message}</p>
  </div>
</Modal>
