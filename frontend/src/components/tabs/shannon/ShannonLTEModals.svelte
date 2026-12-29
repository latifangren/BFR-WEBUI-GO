<script lang="ts">
  import {
    CheckCircle2,
    AlertTriangle,
    XCircle,
    Sliders,
  } from '@lucide/svelte'
  import { api } from '../../../api/client'
  import { toastStore } from '../../../stores/toast.svelte'
  import Button from '../../ui/Button.svelte'
  import Badge from '../../ui/Badge.svelte'
  import Modal from '../../ui/Modal.svelte'
  import SakugaCheckbox from '../../ui/SakugaCheckbox.svelte'
  import { themeStore } from '../../../stores/theme.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { Combo, CAEditorStatus, ValidationResult } from './shannonTypes'

  interface Props {
    status?: CAEditorStatus
    combos?: Combo[]
    isLteLoading?: boolean
    isGenerating?: boolean
    showAutoGenModal?: boolean
    showPruneModal?: boolean
    showValidationModal?: boolean
    showLteUploadModal?: boolean
    validationResult: ValidationResult | null
  }

  let {
    status = $bindable<CAEditorStatus>(),
    combos = $bindable<Combo[]>([]),
    isLteLoading = $bindable<boolean>(false),
    isGenerating = $bindable<boolean>(false),
    showAutoGenModal = $bindable<boolean>(false),
    showPruneModal = $bindable<boolean>(false),
    showValidationModal = $bindable<boolean>(false),
    showLteUploadModal = $bindable<boolean>(false),
    validationResult,
  }: Props = $props()

  let autoGenInput = $state('1+3+8B+40D+28')
  let autoGenMaxCC = $state(5)
  let autoGenUL = $state('fdd_aa')
  let autoGenBCS = $state(2147483648)
  let autoGenConfIds = $state('0, 1, 2')
  let pruneBands = $state('1, 3, 5, 8, 20, 28, 40')
  let pruneMaxCombos = $state(128)
  let pruneExcludeIntra = $state(true)

  async function handleLteFileUpload(e: Event) {
    const input = e.target as HTMLInputElement
    if (!input.files || input.files.length === 0) return

    const file = input.files[0]
    const formData = new FormData()
    formData.append('file', file)

    try {
      isLteLoading = true
      const data = await api.post<{ success: boolean; combos?: Combo[]; status: CAEditorStatus; error?: string }>('/api/shannon/ca/upload', formData)
      combos = data.combos || []
      status = data.status
      showLteUploadModal = false
      toastStore.success($LL.shannon.ca.importedLte({ count: combos.length, name: file.name }))
    } catch (err: any) {
      toastStore.danger(err.message || $LL.shannon.ca.uploadError())
    } finally {
      isLteLoading = false
      if (input) input.value = ''
    }
  }

  async function runAutoGen() {
    try {
      isGenerating = true
      const rawCombos = autoGenInput.split('\n').map(s => s.trim()).filter(Boolean)
      const confIds = autoGenConfIds.split(',').map(s => parseInt(s.trim())).filter(n => !isNaN(n))

      const res = await api.post<{ success: boolean; combos: Combo[]; count: number }>('/api/shannon/ca/autogen', {
        input_combos: rawCombos,
        max_cc: autoGenMaxCC,
        ul_option: autoGenUL,
        bcs_option: autoGenBCS,
        conf_ids: confIds,
      })

      if (res.success && res.combos) {
        combos = [...combos, ...res.combos]
        showAutoGenModal = false
        toastStore.success($LL.shannon.ca.generated({ count: res.count }))
      }
    } catch (err: any) {
      toastStore.danger(err.message || $LL.shannon.ca.generateFailed())
    } finally {
      isGenerating = false
    }
  }

  async function runPrune() {
    try {
      const allowed = pruneBands.split(',').map(s => parseInt(s.trim())).filter(n => !isNaN(n))
      const res = await api.post<{ success: boolean; combos: Combo[]; count: number }>('/api/shannon/ca/prune', {
        combos,
        allowed_bands: allowed,
        max_combos: pruneMaxCombos,
        exclude_intra_band: pruneExcludeIntra,
      })
      if (res.success && res.combos) {
        combos = res.combos
        showPruneModal = false
        toastStore.success($LL.shannon.ca.pruned({ count: res.count }))
      }
    } catch (err: any) {
      toastStore.danger(err.message || $LL.shannon.ca.pruneFailed())
    }
  }
</script>

<!-- AUTO GENERATOR MODAL -->
<Modal open={showAutoGenModal} onclose={() => (showAutoGenModal = false)} title={$LL.shannon.ca.autogenTitle()} size="md">
  <div class="space-y-4 font-mono text-xs">
    <p class="text-muted text-[11px] leading-relaxed">
      {$LL.shannon.ca.autogenBodyA()} <code>1+3+8B+40D+28</code>{$LL.shannon.ca.autogenBodyB()}
    </p>

    <div>
      <label class="block text-[10px] text-muted uppercase font-bold mb-1">
        <span>{$LL.shannon.ca.autogenTarget()}</span>
        <textarea
          bind:value={autoGenInput}
          rows="3"
          class="neo-input mt-1 w-full bg-card-sub border-2 border-border rounded p-2 text-foreground focus:outline-none focus:border-accent text-xs"
          placeholder="1+3+8B+40D+28"
        ></textarea>
      </label>
    </div>

    <div class="grid grid-cols-2 gap-3">
      <div>
        <label class="block text-[10px] text-muted uppercase font-bold mb-1">
          <span>{$LL.shannon.ca.autogenMaxCc()}</span>
          <input
            type="number"
            min="1"
            max="5"
            bind:value={autoGenMaxCC}
            class="neo-input mt-1 w-full bg-card-sub border-2 border-border rounded px-2.5 py-1.5 text-foreground focus:outline-none focus:border-accent text-xs"
          />
        </label>
      </div>

      <div>
        <label class="block text-[10px] text-muted uppercase font-bold mb-1">
          <span>{$LL.shannon.ca.autogenUl()}</span>
          <select
            bind:value={autoGenUL}
            class="neo-input mt-1 w-full bg-card-sub border-2 border-border rounded px-2.5 py-1.5 text-foreground focus:outline-none focus:border-accent text-xs"
          >
            <option value="none">{$LL.shannon.ca.ulSingle()}</option>
            <option value="fdd_aa">{$LL.shannon.ca.ulFddAa()}</option>
            <option value="tdd_aa">{$LL.shannon.ca.ulTddAa()}</option>
            <option value="tdd_fdd">{$LL.shannon.ca.ulTddFdd()}</option>
          </select>
        </label>
      </div>
    </div>

    <div>
      <label class="block text-[10px] text-muted uppercase font-bold mb-1">
        <span>{$LL.shannon.ca.autogenConfIds()}</span>
        <input
          type="text"
          bind:value={autoGenConfIds}
          class="neo-input mt-1 w-full bg-card-sub border-2 border-border rounded px-2.5 py-1.5 text-foreground focus:outline-none focus:border-accent text-xs"
          placeholder="0, 1, 2"
        />
      </label>
    </div>
  </div>

  {#snippet footer()}
    <Button variant="secondary" size="sm" onclick={() => (showAutoGenModal = false)}>{$LL.common.cancel()}</Button>
    <Button variant="primary" size="sm" disabled={isGenerating} onclick={runAutoGen}>
      <span>{isGenerating ? $LL.shannon.ca.generating() : $LL.shannon.ca.generate()}</span>
    </Button>
  {/snippet}
</Modal>

<!-- PRUNE MODAL -->
<Modal open={showPruneModal} onclose={() => (showPruneModal = false)} title={$LL.shannon.ca.pruneTitle()} size="md">
  <div class="space-y-4 font-mono text-xs">
    <p class="text-muted text-[11px] leading-relaxed">
      {$LL.shannon.ca.pruneBodyA()} <code>requestedFrequencyBands-r11</code>{$LL.shannon.ca.pruneBodyB()}
    </p>

    <div>
      <label class="block text-[10px] text-muted uppercase font-bold mb-1">
        <span>{$LL.shannon.ca.pruneBands()}</span>
        <input
          type="text"
          bind:value={pruneBands}
          class="neo-input mt-1 w-full bg-card-sub border-2 border-border rounded px-2.5 py-1.5 text-foreground focus:outline-none focus:border-accent text-xs"
          placeholder="1, 3, 5, 8, 20, 28, 40"
        />
      </label>
    </div>

    <div class="grid grid-cols-2 gap-3">
      <div>
        <label class="block text-[10px] text-muted uppercase font-bold mb-1">
          <span>{$LL.shannon.ca.pruneMaxCount()}</span>
          <input
            type="number"
            bind:value={pruneMaxCombos}
            class="neo-input mt-1 w-full bg-card-sub border-2 border-border rounded px-2.5 py-1.5 text-foreground focus:outline-none focus:border-accent text-xs"
          />
        </label>
      </div>

      <div class="flex items-center pt-5">
        <label class="flex items-center gap-2 cursor-pointer">
          {#if themeStore.useSakugaControls()}
            <SakugaCheckbox bind:checked={pruneExcludeIntra} />
          {:else}
          <input type="checkbox" bind:checked={pruneExcludeIntra} class="accent-accent" />
          {/if}
          <span class="text-[11px] text-foreground font-bold">{$LL.shannon.ca.pruneExcludeIntra()}</span>
        </label>
      </div>
    </div>
  </div>

  {#snippet footer()}
    <Button variant="secondary" size="sm" onclick={() => (showPruneModal = false)}>{$LL.common.cancel()}</Button>
    <Button variant="primary" size="sm" onclick={runPrune}>
      <span>{$LL.shannon.ca.applyPruning()}</span>
    </Button>
  {/snippet}
</Modal>

<!-- VALIDATION RESULTS MODAL -->
<Modal open={showValidationModal} onclose={() => (showValidationModal = false)} title={$LL.shannon.ca.validationTitle()} size="md">
  <div class="space-y-3 font-mono text-xs">
    {#if validationResult}
      <div class="flex items-center justify-between p-3 rounded bg-zinc-950 border-2 border-border">
        <div class="flex items-center gap-2">
          {#if validationResult.valid}
            <CheckCircle2 class="w-5 h-5 text-emerald-400" />
            <span class="font-bold text-emerald-400 text-sm">{$LL.shannon.ca.validConfig()}</span>
          {:else}
            <XCircle class="w-5 h-5 text-red-400" />
            <span class="font-bold text-red-400 text-sm">{$LL.shannon.ca.ruleViolations()}</span>
          {/if}
        </div>
        <div class="flex items-center gap-2">
          <Badge variant={validationResult.error_count > 0 ? 'danger' : 'success'}>
            {$LL.shannon.ca.errorCount({count: validationResult.error_count})}
          </Badge>
          <Badge variant={validationResult.warning_count > 0 ? 'warning' : 'info'}>
            {$LL.shannon.ca.warningCount({count: validationResult.warning_count})}
          </Badge>
        </div>
      </div>

      {#if validationResult.issues.length === 0}
        <p class="text-emerald-300 text-center py-4">
          {$LL.shannon.ca.allValid()}
        </p>
      {:else}
        <div class="max-h-64 overflow-y-auto space-y-1.5 p-2 bg-zinc-900 border border-border rounded text-[11px]">
          {#each validationResult.issues as issue}
            <p class="text-amber-200/90 leading-relaxed">• {issue}</p>
          {/each}
        </div>
      {/if}
    {/if}
  </div>

  {#snippet footer()}
    <Button variant="primary" size="sm" onclick={() => (showValidationModal = false)}>{$LL.common.close()}</Button>
  {/snippet}
</Modal>

<!-- LTE UPLOAD MODAL -->
<Modal open={showLteUploadModal} onclose={() => (showLteUploadModal = false)} title={$LL.shannon.ca.lteUploadTitle()} size="sm">
  <div class="space-y-3 font-mono text-xs">
    <p class="text-muted text-[11px]">
      {$LL.shannon.ca.lteUploadBodyA()} <code>.binarypb</code> {$LL.shannon.ca.lteUploadBodyB()}
    </p>

    <div class="p-4 border-2 border-dashed border-border rounded text-center">
      <input
        type="file"
        accept=".binarypb,.pb,.bin"
        onchange={handleLteFileUpload}
        class="text-xs file:mr-2 file:py-1 file:px-2 file:rounded file:border-0 file:text-xs file:bg-accent file:text-accent-text cursor-pointer"
      />
    </div>
  </div>

  {#snippet footer()}
    <Button variant="secondary" size="sm" onclick={() => (showLteUploadModal = false)}>{$LL.common.cancel()}</Button>
  {/snippet}
</Modal>
