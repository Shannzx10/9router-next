<script lang="ts">
  // Port of upstream EditCompatibleNodeModal.js (dashboard/providers/[id]).
  import Button from '../../lib/ui/Button.svelte'
  import Input from '../../lib/ui/Input.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import { api, type ProviderNode, type ProviderNodeLimits, type ProviderNodeLimitsPatch } from '../../api/client'
  import { nodeFormSeed } from './nodeFormSeed'
  import ProviderNodeLimitsField from './ProviderNodeLimitsField.svelte'
  import ProviderNodeIconField from './ProviderNodeIconField.svelte'
  import { nodeLimitsDraftOf, nodeLimitsPatchOf, type NodeLimitsDraft } from '../../lib/node-limits'

  interface Props {
    isOpen: boolean
    node?: ProviderNode | null
    isAnthropic?: boolean
    onClose: () => void
    onSave: (data: {
      name: string
      prefix: string
      apiType?: string
      baseUrl: string
      urlSuffix: string
      /** Custom logo; '' clears it back to the generic artwork. */
      icon: string
      /** The policy to store; the parent writes it once the node id is final. */
      limits: ProviderNodeLimitsPatch
    }) => Promise<void> | void
    /** Called with the stored policy after a token-count reset, so the page updates. */
    onLimitsSaved?: (limits: ProviderNodeLimits) => void
  }

  let { isOpen, node = null, isAnthropic = false, onClose, onSave, onLimitsSaved }: Props = $props()

  let formName = $state('')
  let formPrefix = $state('')
  let formUrlSuffix = $state('')
  let formApiType = $state<'chat' | 'responses'>('chat')
  let formBaseUrl = $state('')
  let formIcon = $state('')
  let checkKey = $state('')
  let checkModelId = $state('')
  let validating = $state(false)
  let validation = $state<'success' | 'failed' | null>(null)
  let saving = $state(false)
  let limitsDraft = $state<NodeLimitsDraft>(nodeLimitsDraftOf(null))
  let limitsError = $state('')
  // A reset answers with the fresh policy before the page's poll does, so show that
  // instead of mutating the `node` prop.
  let limitsAfterReset = $state<ProviderNodeLimits | null>(null)

  // Seed once per open, not once per `node` object.
  //
  // The dashboard polls /api/provider-nodes every 10s and replaces the array,
  // so `selectedNode` arrives here as a brand-new object with identical
  // contents every tick. Keying the seed on that identity re-ran this effect
  // while the user was still typing, overwriting every unsaved field with the
  // stored value (issue #234). The stable identity of a node is its id, and a
  // genuine edit — a different node, or a reopen — still has to reseed, or the
  // form would open carrying the previous node's values.
  //
  // Plain variables, not $state: writing them must not be something the effect
  // reads back and re-trigger on.
  let seededNodeId: string | null = null
  let wasOpen = false

  $effect(() => {
    const open = isOpen
    const id = node?.id ?? null
    // A node that only arrives after the modal opened (id goes null -> id) is
    // a first seed too, which is why identity is compared against the last
    // seeded one rather than only against `wasOpen`.
    const shouldSeed = open && !!node && (!wasOpen || id !== seededNodeId)
    wasOpen = open
    if (!shouldSeed || !node) return

    seededNodeId = id
    const seed = nodeFormSeed(node, isAnthropic)
    formName = seed.name
    formPrefix = seed.prefix
    formUrlSuffix = seed.urlSuffix
    formApiType = seed.apiType
    formBaseUrl = seed.baseUrl
    formIcon = node.icon ?? ''
    checkKey = ''
    checkModelId = ''
    validation = null
    saving = false
    limitsDraft = nodeLimitsDraftOf(node.limits ?? null)
    limitsError = ''
    limitsAfterReset = null
  })

  let saveDisabled = $derived(saving || !formName.trim() || !formBaseUrl.trim())

  async function handleValidate() {
    if (!checkKey || validating || !formBaseUrl.trim()) return
    validating = true
    try {
      const res = await api.validateProviderNode({
        baseUrl: formBaseUrl.trim(),
        apiKey: checkKey,
        type: isAnthropic ? 'anthropic-compatible' : 'openai-compatible',
        modelId: checkModelId.trim() || undefined,
      })
      validation = res.valid ? 'success' : 'failed'
    } catch {
      validation = 'failed'
    } finally {
      validating = false
    }
  }

  async function handleSubmit() {
    if (saveDisabled) return
    saving = true
    limitsError = ''
    try {
      const payload: {
        name: string
        prefix: string
        apiType?: string
        baseUrl: string
        urlSuffix: string
        icon: string
        limits: ProviderNodeLimitsPatch
      } = {
        name: formName.trim(),
        prefix: formPrefix.trim(),
        baseUrl: formBaseUrl.trim(),
        urlSuffix: formUrlSuffix.trim(),
        icon: formIcon,
        // The policy travels with the node save, and the page writes it *after* the
        // node: an edited URL suffix renames the provider id, and the limits columns
        // live on that row. Writing them here, against the id this dialog still
        // holds, is how an edit would leave the policy on an id that no longer
        // exists — the node would come back unlimited.
        limits: nodeLimitsPatchOf(limitsDraft),
      }
      if (!isAnthropic) payload.apiType = formApiType
      await onSave(payload)
    } catch (err) {
      limitsError = err instanceof Error ? err.message : String(err)
    } finally {
      saving = false
    }
  }
</script>

{#if node}
<Modal {isOpen} title={`Edit ${isAnthropic ? 'Anthropic' : 'OpenAI'} Compatible`} icon="dns" {onClose}>
  <div class="flex flex-col gap-3">
    <!-- Identity -->
    <div class="rounded-lg border border-border bg-surface-2/40 p-3">
      <div class="flex items-center gap-1.5">
        <span class="material-symbols-outlined text-[16px] text-text-muted">label</span>
        <span class="text-xs font-semibold text-text-main">Identity</span>
      </div>
      <div class="mt-3 flex flex-col gap-4">
        <Input
          label="Name"
          bind:value={formName}
          placeholder={`${isAnthropic ? 'Anthropic' : 'OpenAI'} Compatible (Prod)`}
          hint="Required. A friendly label for this node."
        />
        <ProviderNodeIconField bind:value={formIcon} />
        <Input
          label="Prefix"
          bind:value={formPrefix}
          placeholder={isAnthropic ? 'ac-prod' : 'oc-prod'}
          hint="Optional. Used as the provider prefix for model IDs; left blank it reuses this provider’s URL suffix, or a short token when the suffix is generated."
        />
        <Input
          label="Custom URL Suffix"
          bind:value={formUrlSuffix}
          placeholder="e.g. bai"
          hint={node.urlSuffixGenerated
            ? 'Optional. This provider still carries a randomized suffix; fill this in to name it.'
            : 'Optional. Changing this renames the provider id and carries this node\'s credentials, models and history with it.'}
          inputClass="font-mono"
        />
        {#if !isAnthropic}
          <div>
            <label for="edit-node-api-type" class="mb-1.5 block text-sm font-medium text-text-main">API Type</label>
            <select
              id="edit-node-api-type"
              bind:value={formApiType}
              class="w-full cursor-pointer rounded-lg border border-border bg-background px-3 py-2 text-sm text-text-main focus:border-primary focus:outline-none"
            >
              <option value="chat">Chat Completions</option>
              <option value="responses">Responses API</option>
            </select>
          </div>
        {/if}
      </div>
    </div>

    <!-- Endpoint & validation -->
    <div class="rounded-lg border border-border bg-surface-2/40 p-3">
      <div class="flex items-center gap-1.5">
        <span class="material-symbols-outlined text-[16px] text-text-muted">lan</span>
        <span class="text-xs font-semibold text-text-main">Endpoint</span>
      </div>
      <div class="mt-3 flex flex-col gap-4">
        <Input
          label="Base URL"
          bind:value={formBaseUrl}
          placeholder={isAnthropic ? 'https://api.anthropic.com/v1' : 'https://api.openai.com/v1'}
          hint={`Use the base URL (ending in /v1) for your ${isAnthropic ? 'Anthropic' : 'OpenAI'}-compatible API.`}
          inputClass="font-mono"
        />
        <div class="flex gap-2">
          <div class="flex-1">
            <Input
              label="API Key (for Check)"
              type="password"
              bind:value={checkKey}
            />
          </div>
          <div class="pt-6">
            <Button
              variant="secondary"
              onclick={handleValidate}
              disabled={!checkKey || validating || !formBaseUrl.trim()}
            >
              {validating ? 'Checking...' : 'Check'}
            </Button>
          </div>
        </div>
        <Input
          label="Model ID (optional)"
          bind:value={checkModelId}
          placeholder="e.g. my-model-id"
          hint="If provider lacks /models endpoint, enter a model ID to validate via chat/completions instead."
        />
        {#if validation}
          {#if validation === 'success'}
            <div class="flex items-center gap-2 rounded-lg border border-green-500/30 bg-green-500/10 px-3 py-2">
              <span class="material-symbols-outlined text-base text-green-600 dark:text-green-400">check_circle</span>
              <p class="text-xs font-medium text-green-600 dark:text-green-400">Valid</p>
            </div>
          {:else}
            <div class="flex items-center gap-2 rounded-lg border border-red-500/30 bg-red-500/10 px-3 py-2">
              <span class="material-symbols-outlined text-base text-red-600 dark:text-red-400">error</span>
              <p class="text-xs font-medium text-red-600 dark:text-red-400">Invalid</p>
            </div>
          {/if}
        {/if}
      </div>
    </div>

    <!-- Capacity limits share this form and its Save; the field renders its own
         boxed section, collapsed until needed. -->
    <ProviderNodeLimitsField
      bind:draft={limitsDraft}
      usage={limitsAfterReset ?? node.limits ?? null}
      nodeId={node.id}
      onReset={(limits) => {
        limitsAfterReset = limits
        onLimitsSaved?.(limits)
      }}
    />
    {#if limitsError}
      <div class="rounded-lg border border-red-500/30 bg-red-500/10 px-3 py-2">
        <p class="text-xs text-red-600 dark:text-red-400" role="alert">{limitsError}</p>
      </div>
    {/if}
  </div>

  {#snippet footer()}
    <div class="flex items-center justify-end gap-2">
      <Button onclick={onClose} variant="secondary">Cancel</Button>
      <Button onclick={handleSubmit} disabled={saveDisabled}>
        {saving ? 'Saving...' : 'Save'}
      </Button>
    </div>
  {/snippet}
</Modal>
{/if}
