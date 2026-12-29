<script lang="ts">
  import {
    Download,
    Upload,
    Save,
    CheckCircle2,
    Trash2,
    Filter,
    FileSpreadsheet,
    ShieldAlert,
    Sliders,
    Search,
  } from '@lucide/svelte'
  import { api } from '../../../api/client'
  import { toastStore } from '../../../stores/toast.svelte'
  import Card from '../../ui/Card.svelte'
  import Button from '../../ui/Button.svelte'
  import Badge from '../../ui/Badge.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { Combo, CAEditorStatus, ValidationResult } from './shannonTypes'
  import ShannonLTEModals from './ShannonLTEModals.svelte'

  interface Props {
    status?: CAEditorStatus
    combos?: Combo[]
    isLteLoading?: boolean
    targetSavePath?: string
    onRefresh: () => void
  }

  let {
    status = $bindable<CAEditorStatus>(),
    combos = $bindable<Combo[]>([]),
    isLteLoading = $bindable<boolean>(false),
    targetSavePath = $bindable<string>('/vendor/firmware/stable_modem/uecap/uecap.binarypb'),
    onRefresh,
  }: Props = $props()

  let isSaving = $state(false)
  let isGenerating = $state(false)
  let lteSearchQuery = $state('')
  let showAutoGenModal = $state(false)
  let showPruneModal = $state(false)
  let showValidationModal = $state(false)
  let showLteUploadModal = $state(false)
  let validationResult = $state<ValidationResult | null>(null)

  async function loadLteFile(path: string) {
    try {
      isLteLoading = true
      const res = await api.post<{ success: boolean; combos: Combo[]; status: CAEditorStatus }>('/api/shannon/ca/load', { path })
      if (res.success) {
        combos = res.combos || []
        status = res.status
        toastStore.success($LL.shannon.ca.loadedLte({ count: combos.length }))
      }
    } catch (err: any) {
      toastStore.danger(err.message || $LL.shannon.ca.loadFailed())
    } finally {
      isLteLoading = false
    }
  }

  async function saveLteFile() {
    try {
      isSaving = true
      const res = await api.post<{ success: boolean; message?: string }>('/api/shannon/ca/save', {
        path: targetSavePath,
        combos,
      })
      if (res.success) {
        toastStore.success(res.message || $LL.shannon.ca.saved())
        onRefresh()
      }
    } catch (err: any) {
      toastStore.danger(err.message || $LL.shannon.ca.saveFailed())
    } finally {
      isSaving = false
    }
  }

  async function runValidation() {
    try {
      const res = await api.post<ValidationResult>('/api/shannon/ca/validate', { combos })
      validationResult = res
      showValidationModal = true
    } catch (err: any) {
      toastStore.danger(err.message || $LL.shannon.ca.validateFailed())
    }
  }

  function deleteLteCombo(idx: number) {
    combos = combos.filter((_, i) => i !== idx)
  }

  function downloadLteFile() {
    window.location.href = '/api/shannon/ca/download'
  }

  async function unloadLteDocument() {
    try {
      isLteLoading = true
      await api.post('/api/shannon/ca/clear', {})
      combos = []
      status = {
        ...status,
        combo_count: 0,
        active_file_path: '',
      }
      toastStore.info($LL.shannon.ca.unloadedLte())
    } catch (err: any) {
      toastStore.danger(err.message || $LL.shannon.ca.unloadFailed())
    } finally {
      isLteLoading = false
    }
  }

  const filteredLteCombos = $derived(
    lteSearchQuery.trim() === ''
      ? combos
      : combos.filter(c =>
          (c.combo_string || '').toLowerCase().includes(lteSearchQuery.toLowerCase()) ||
          (c.conf_ids || []).some(id => id.toString().includes(lteSearchQuery))
        )
  )
</script>

<Card
  title={$LL.shannon.ca.lteTitle()}
  subtitle={$LL.shannon.ca.lteSubtitle()}
  tone="ice"
>
  {#snippet action()}
    <div class="flex items-center flex-wrap gap-1.5">
      <Button variant="outline" size="sm" onclick={() => (showLteUploadModal = true)}>
        <Upload class="w-3.5 h-3.5 mr-1 text-accent" />
        <span>{$LL.shannon.ca.importFile()}</span>
      </Button>

      <Button variant="outline" size="sm" onclick={downloadLteFile} disabled={combos.length === 0}>
        <Download class="w-3.5 h-3.5 mr-1 text-cyan-400" />
        <span>{$LL.shannon.ca.exportFile()}</span>
      </Button>

      <Button variant="outline" size="sm" onclick={() => (showAutoGenModal = true)}>
        <Sliders class="w-3.5 h-3.5 mr-1 text-emerald-400" />
        <span>{$LL.shannon.ca.autoGen()}</span>
      </Button>

      <Button variant="outline" size="sm" onclick={() => (showPruneModal = true)} disabled={combos.length === 0}>
        <Filter class="w-3.5 h-3.5 mr-1 text-purple-400" />
        <span>{$LL.shannon.ca.prune()}</span>
      </Button>

      <Button variant="outline" size="sm" onclick={runValidation} disabled={combos.length === 0}>
        <ShieldAlert class="w-3.5 h-3.5 mr-1 text-amber-400" />
        <span>{$LL.shannon.ca.validate()}</span>
      </Button>

      <Button variant="primary" size="sm" onclick={saveLteFile} disabled={isSaving || combos.length === 0}>
        <Save class="w-3.5 h-3.5 mr-1" />
        <span>{isSaving ? $LL.shannon.ca.saving() : $LL.shannon.ca.saveToSystem()}</span>
      </Button>
    </div>
  {/snippet}

  <div class="space-y-3 font-mono text-xs">
    <!-- FILE SELECTOR & SEARCH -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
      <div>
        <label class="block text-[10px] text-muted uppercase font-bold mb-1">
          <span>{$LL.shannon.ca.targetPath()}</span>
          <input
            type="text"
            bind:value={targetSavePath}
            class="neo-input mt-1 w-full bg-card-sub border-2 border-border rounded px-3 py-1.5 text-foreground focus:outline-none focus:border-accent text-xs"
            placeholder="/vendor/firmware/stable_modem/uecap/uecap.binarypb"
          />
        </label>
      </div>

      <div>
        <label class="block text-[10px] text-muted uppercase font-bold mb-1">
          <span>{$LL.shannon.ca.searchLabel()}</span>
          <div class="relative mt-1">
            <Search class="w-3.5 h-3.5 text-muted absolute left-2.5 top-2.5" />
            <input
              type="text"
              bind:value={lteSearchQuery}
              class="neo-input w-full bg-card-sub border-2 border-border rounded pl-8 pr-3 py-1.5 text-foreground focus:outline-none focus:border-accent text-xs"
              placeholder={$LL.shannon.ca.searchPlaceholder()}
            />
          </div>
        </label>
      </div>
    </div>

    <!-- DETECTED FILES SHORTCUTS -->
    {#if status.detected_paths && status.detected_paths.length > 0}
      <div class="flex items-center gap-2 flex-wrap text-[11px] p-2 bg-card-sub border border-border rounded">
        <span class="text-muted font-bold">{$LL.shannon.ca.detectedOnPhone()}</span>
        {#each status.detected_paths as path}
          <button
            type="button"
            class="px-2 py-0.5 bg-zinc-800 hover:bg-accent/20 hover:text-accent rounded border border-border transition-colors cursor-pointer text-[10px]"
            onclick={() => loadLteFile(path)}
          >
            {path}
          </button>
        {/each}
      </div>
    {/if}

    <!-- STATS BAR -->
    <div class="flex items-center justify-between text-[11px] p-2 bg-zinc-950 border border-border rounded">
      <div>
        <span class="text-muted">{$LL.shannon.ca.totalCombos()}</span>
        <span class="font-bold text-accent ml-1">{combos.length}</span>
        {#if combos.length > 128}
          <Badge variant="warning" class="ml-2 text-[9px]">{$LL.shannon.ca.exceeds128()}</Badge>
        {:else if combos.length > 0}
          <Badge variant="success" class="ml-2 text-[9px]">{$LL.shannon.ca.within128()}</Badge>
        {/if}
      </div>

      <div>
        <span class="text-muted">{$LL.shannon.ca.protoBufVersion()}</span>
        <span class="font-bold text-foreground ml-1">{status.version}</span>
      </div>
    </div>

    <!-- COMBO TABLE -->
    {#if filteredLteCombos.length === 0}
      <div class="p-8 text-center border-2 border-dashed border-border rounded space-y-2">
        <FileSpreadsheet class="w-8 h-8 text-muted mx-auto" />
        <p class="font-bold text-foreground">{$LL.shannon.ca.lteEmptyTitle()}</p>
        <p class="text-[11px] text-muted max-w-md mx-auto">
          {$LL.shannon.ca.click()} "{$LL.shannon.ca.autoGen()}" {$LL.shannon.ca.lteEmptyBodyB()} "{$LL.shannon.ca.importFile()}" {$LL.shannon.ca.lteEmptyBodyC()}
        </p>
      </div>
    {:else}
      <div class="border-2 border-border rounded overflow-hidden">
        <div class="max-h-[500px] overflow-y-auto">
          <table class="w-full text-left border-collapse text-[11px]">
            <thead class="bg-card-sub text-muted font-bold uppercase sticky top-0 border-b-2 border-border z-10">
              <tr>
                <th class="p-2 w-12 text-center">#</th>
                <th class="p-2">{$LL.shannon.ca.thCaCombo()}</th>
                <th class="p-2">{$LL.shannon.ca.thComponents()}</th>
                <th class="p-2 text-center w-24">{$LL.shannon.ca.thStreams()}</th>
                <th class="p-2 text-center w-28">{$LL.shannon.ca.thConfIds()}</th>
                <th class="p-2 text-center w-16">{$LL.shannon.ca.thAction()}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border font-mono">
              {#each filteredLteCombos as combo, idx}
                <tr class="hover:bg-accent/5 transition-colors">
                  <td class="p-2 text-center text-muted">{idx + 1}</td>
                  <td class="p-2">
                    <span class="font-bold text-accent">{combo.combo_string}</span>
                  </td>
                  <td class="p-2">
                    <div class="flex items-center gap-1.5 flex-wrap">
                      {#each combo.components as comp}
                        <span class="px-1.5 py-0.5 rounded bg-zinc-900 border border-border text-[10px]">
                          B{comp.band}: {comp.dl_class} ({comp.dl_mimo}x{comp.dl_mimo})
                          {#if comp.ul_class !== 'None'}
                            <span class="text-amber-400 font-bold ml-0.5">UL:{comp.ul_class}</span>
                          {/if}
                        </span>
                      {/each}
                    </div>
                  </td>
                  <td class="p-2 text-center">
                    <Badge variant={combo.total_streams > 24 ? 'danger' : 'info'}>
                      {combo.total_streams} / 24
                    </Badge>
                  </td>
                  <td class="p-2 text-center">
                    {#if combo.conf_ids.length > 0}
                      <span class="text-muted text-[10px]">[{combo.conf_ids.join(', ')}]</span>
                    {:else}
                      <span class="text-muted text-[10px]">Default (0)</span>
                    {/if}
                  </td>
                  <td class="p-2 text-center">
                    <button
                      type="button"
                      class="p-1 text-red-400 hover:text-red-300 hover:bg-red-950/40 rounded transition-colors cursor-pointer"
                      onclick={() => deleteLteCombo(idx)}
                      title={$LL.shannon.ca.deleteCombo()}
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </div>
    {/if}
  </div>
</Card>

<ShannonLTEModals
  bind:status
  bind:combos
  bind:isLteLoading
  bind:isGenerating
  bind:showAutoGenModal
  bind:showPruneModal
  bind:showValidationModal
  bind:showLteUploadModal
  {validationResult}
/>
