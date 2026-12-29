<script lang="ts">
  import {
    Download,
    Upload,
    Trash2,
    Radio,
    Search,
    Sparkles,
  } from '@lucide/svelte'
  import { api } from '../../../api/client'
  import { toastStore } from '../../../stores/toast.svelte'
  import Card from '../../ui/Card.svelte'
  import Button from '../../ui/Button.svelte'
  import Badge from '../../ui/Badge.svelte'
  import Modal from '../../ui/Modal.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { NRCombo, NREditorStatus } from './shannonTypes'

  interface Props {
    nrStatus?: NREditorStatus
    nrCombos?: NRCombo[]
    isNrLoading?: boolean
  }

  let {
    nrStatus = $bindable<NREditorStatus>(),
    nrCombos = $bindable<NRCombo[]>([]),
    isNrLoading = $bindable<boolean>(false),
  }: Props = $props()

  let nrSearchQuery = $state('')
  let nrTypeFilter = $state<'ALL' | 'ENDC' | 'NRCA' | 'NRDC'>('ALL')
  let showNrUploadModal = $state(false)

  async function loadNrFile(path: string) {
    try {
      isNrLoading = true
      const res = await api.post<{ success: boolean; combos: NRCombo[]; status: NREditorStatus }>('/api/shannon/nr/load', { path })
      if (res.success) {
        nrCombos = res.combos || []
        nrStatus = res.status
        toastStore.success($LL.shannon.ca.loadedNr({ count: nrCombos.length }))
      }
    } catch (err: any) {
      toastStore.danger(err.message || $LL.shannon.ca.loadNrFailed())
    } finally {
      isNrLoading = false
    }
  }

  async function loadNrDemo() {
    try {
      isNrLoading = true
      const res = await api.get<{ success: boolean; combos: NRCombo[]; status: NREditorStatus }>('/api/shannon/nr/demo')
      if (res.success) {
        nrCombos = res.combos || []
        nrStatus = res.status
        toastStore.success($LL.shannon.ca.demoLoaded({ count: nrCombos.length }))
      }
    } catch (err: any) {
      toastStore.danger(err.message || $LL.shannon.ca.demoFailed())
    } finally {
      isNrLoading = false
    }
  }

  async function handleNrFileUpload(e: Event) {
    const input = e.target as HTMLInputElement
    if (!input.files || input.files.length === 0) return

    const file = input.files[0]
    const formData = new FormData()
    formData.append('file', file)

    try {
      isNrLoading = true
      const data = await api.post<{ success: boolean; combos?: NRCombo[]; status: NREditorStatus; error?: string }>('/api/shannon/nr/upload', formData)
      nrCombos = data.combos || []
      nrStatus = data.status
      showNrUploadModal = false
      toastStore.success($LL.shannon.ca.importedNr({ count: nrCombos.length, name: file.name }))
    } catch (err: any) {
      toastStore.danger(err.message || $LL.shannon.ca.uploadError())
    } finally {
      isNrLoading = false
      if (input) input.value = ''
    }
  }

  function downloadNrFile() {
    window.location.href = '/api/shannon/nr/download'
  }

  async function unloadNrDocument() {
    try {
      isNrLoading = true
      await api.post('/api/shannon/nr/clear', {})
      nrCombos = []
      nrStatus = {
        ...nrStatus,
        total_combos: 0,
        endc_count: 0,
        nrca_count: 0,
        nrdc_count: 0,
        active_file_path: '',
      }
      toastStore.info($LL.shannon.ca.unloadedNr())
    } catch (err: any) {
      toastStore.danger(err.message || $LL.shannon.ca.unloadFailed())
    } finally {
      isNrLoading = false
    }
  }

  const filteredNrCombos = $derived(
    nrCombos.filter(combo => {
      // Type filter
      if (nrTypeFilter !== 'ALL' && combo.type !== nrTypeFilter) {
        return false
      }
      // Search query filter
      if (nrSearchQuery.trim() !== '') {
        const q = nrSearchQuery.toLowerCase()
        const matchesString = (combo.combo_string || '').toLowerCase().includes(q)
        const matchesLteBand = (combo.components_lte || []).some(c => `b${c.band}`.includes(q) || `${c.band}` === q)
        const matchesNrBand = (combo.components_nr || []).some(c => `n${c.band}`.includes(q) || `${c.band}` === q)
        return matchesString || matchesLteBand || matchesNrBand
      }
      return true
    })
  )
</script>

<Card
  title={$LL.shannon.ca.nrTitle()}
  subtitle={$LL.shannon.ca.nrSubtitle()}
  tone="ice"
>
  {#snippet action()}
    <div class="flex items-center flex-wrap gap-1.5">
      <Button variant="outline" size="sm" onclick={loadNrDemo}>
        <Sparkles class="w-3.5 h-3.5 mr-1 text-accent" />
        <span>{$LL.shannon.ca.loadDemo()}</span>
      </Button>

      {#if nrCombos.length > 0}
        <Button variant="outline" size="sm" onclick={unloadNrDocument} title={$LL.shannon.ca.unloadTitle()}>
          <Trash2 class="w-3.5 h-3.5 mr-1 text-red-400" />
          <span>{$LL.shannon.ca.unload()}</span>
        </Button>
      {/if}

      <Button variant="outline" size="sm" onclick={() => (showNrUploadModal = true)}>
        <Upload class="w-3.5 h-3.5 mr-1 text-cyan-400" />
        <span>{$LL.shannon.ca.importFile()}</span>
      </Button>

      <Button variant="outline" size="sm" onclick={downloadNrFile} disabled={nrCombos.length === 0}>
        <Download class="w-3.5 h-3.5 mr-1 text-emerald-400" />
        <span>{$LL.shannon.ca.exportFile()}</span>
      </Button>
    </div>
  {/snippet}

  <div class="space-y-3 font-mono text-xs">
    <!-- SEARCH & TYPE FILTER -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
      <div class="md:col-span-2">
        <label class="block text-[10px] text-muted uppercase font-bold mb-1">
          <span>{$LL.shannon.ca.filterLabel()}</span>
          <div class="relative mt-1">
            <Search class="w-3.5 h-3.5 text-muted absolute left-2.5 top-2.5" />
            <input
              type="text"
              bind:value={nrSearchQuery}
              class="neo-input w-full bg-card-sub border-2 border-border rounded pl-8 pr-3 py-1.5 text-foreground focus:outline-none focus:border-accent text-xs"
              placeholder={$LL.shannon.ca.filterPlaceholder()}
            />
          </div>
        </label>
      </div>

      <div>
        <span class="block text-[10px] text-muted uppercase font-bold mb-1">{$LL.shannon.ca.comboCategory()}</span>
        <div class="flex items-center gap-1 mt-1">
          {#each [
            { id: 'ALL', label: $LL.common.all(), count: nrCombos.length },
            { id: 'ENDC', label: 'EN-DC', count: nrStatus.endc_count },
            { id: 'NRCA', label: 'NR-CA', count: nrStatus.nrca_count },
            { id: 'NRDC', label: 'NR-DC', count: nrStatus.nrdc_count },
          ] as f}
            <button
              type="button"
              class="flex-1 px-2 py-1.5 rounded border text-[10px] font-bold transition-all cursor-pointer {nrTypeFilter === f.id
                ? 'border-accent bg-accent/20 text-accent'
                : 'border-border bg-card-sub text-muted hover:text-foreground'}"
              onclick={() => (nrTypeFilter = f.id as typeof nrTypeFilter)}
            >
              {f.label} ({f.count})
            </button>
          {/each}
        </div>
      </div>
    </div>

    <!-- DETECTED FILES SHORTCUTS ON DEVICE -->
    {#if nrStatus.detected_paths && nrStatus.detected_paths.length > 0}
      <div class="flex items-center gap-2 flex-wrap text-[11px] p-2 bg-card-sub border border-border rounded">
        <span class="text-muted font-bold">{$LL.shannon.ca.detectedOnPhone()}</span>
        {#each nrStatus.detected_paths as path}
          <button
            type="button"
            class="px-2 py-0.5 bg-zinc-800 hover:bg-accent/20 hover:text-accent rounded border border-border transition-colors cursor-pointer text-[10px]"
            onclick={() => loadNrFile(path)}
          >
            {path}
          </button>
        {/each}
      </div>
    {/if}

    <!-- STATS BAR -->
    <div class="flex items-center justify-between text-[11px] p-2 bg-zinc-950 border border-border rounded flex-wrap gap-2">
      <div class="flex items-center gap-2">
        <span class="text-muted">{$LL.shannon.ca.totalCombos()}</span>
        <span class="font-bold text-accent">{nrCombos.length}</span>
        <span class="text-muted">•</span>
        <span class="text-muted">EN-DC:</span>
        <span class="font-bold text-cyan-400">{nrStatus.endc_count}</span>
        <span class="text-muted">•</span>
        <span class="text-muted">NR-CA:</span>
        <span class="font-bold text-emerald-400">{nrStatus.nrca_count}</span>
        {#if nrStatus.nrdc_count > 0}
          <span class="text-muted">•</span>
          <span class="text-muted">NR-DC:</span>
          <span class="font-bold text-purple-400">{nrStatus.nrdc_count}</span>
        {/if}
      </div>

      <div>
        {#if nrStatus.version > 0}
          <span class="text-muted">{$LL.shannon.ca.protoVersion()}</span>
          <span class="font-bold text-foreground ml-1">{nrStatus.version}</span>
        {/if}
        {#if nrStatus.id > 0}
          <span class="text-muted ml-2">ID:</span>
          <span class="font-bold text-foreground ml-1">{nrStatus.id}</span>
        {/if}
      </div>
    </div>

    <!-- 5G NR TABLE -->
    {#if filteredNrCombos.length === 0}
      <div class="p-8 text-center border-2 border-dashed border-border rounded space-y-2">
        <Radio class="w-8 h-8 text-muted mx-auto" />
        <p class="font-bold text-foreground">{$LL.shannon.ca.nrEmptyTitle()}</p>
        <p class="text-[11px] text-muted max-w-md mx-auto">
          {$LL.shannon.ca.click()} <strong>"{$LL.shannon.ca.loadDemo()}"</strong> {$LL.shannon.ca.nrEmptyBodyB()} <strong>"{$LL.shannon.ca.importFile()}"</strong> {$LL.shannon.ca.nrEmptyBodyC()}
        </p>
      </div>
    {:else}
      <div class="border-2 border-border rounded overflow-hidden">
        <div class="max-h-[520px] overflow-y-auto">
          <table class="w-full text-left border-collapse text-[11px]">
            <thead class="bg-card-sub text-muted font-bold uppercase sticky top-0 border-b-2 border-border z-10">
              <tr>
                <th class="p-2 w-12 text-center">#</th>
                <th class="p-2 w-20 text-center">{$LL.shannon.ca.thType()}</th>
                <th class="p-2">{$LL.shannon.ca.thCombo()}</th>
                <th class="p-2">{$LL.shannon.ca.thLteAnchor()}</th>
                <th class="p-2">{$LL.shannon.ca.thNrCarriers()}</th>
                <th class="p-2 text-center w-20">{$LL.shannon.ca.thStreams()}</th>
                <th class="p-2 text-center w-24">{$LL.shannon.ca.thPowerBcs()}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border font-mono">
              {#each filteredNrCombos as combo, idx}
                <tr class="hover:bg-accent/5 transition-colors">
                  <td class="p-2 text-center text-muted">{idx + 1}</td>
                  <td class="p-2 text-center">
                    {#if combo.type === 'ENDC'}
                      <Badge variant="info" class="text-[9px]">EN-DC</Badge>
                    {:else if combo.type === 'NRDC'}
                      <Badge variant="warning" class="text-[9px]">NR-DC</Badge>
                    {:else}
                      <Badge variant="success" class="text-[9px]">NR-CA</Badge>
                    {/if}
                  </td>
                  <td class="p-2">
                    <span class="font-bold text-accent">{combo.combo_string}</span>
                  </td>
                  <td class="p-2">
                    <div class="flex items-center gap-1 flex-wrap">
                      {#if !combo.components_lte || combo.components_lte.length === 0}
                        <span class="text-muted text-[10px]">{$LL.shannon.ca.noneSa()}</span>
                      {:else}
                        {#each combo.components_lte as comp}
                          <span class="px-1.5 py-0.5 rounded bg-amber-950/40 border border-amber-600/60 text-amber-300 text-[10px]">
                            B{comp.band}{comp.bw_class_dl} [{comp.mimo_dl}x{comp.mimo_dl}]
                          </span>
                        {/each}
                      {/if}
                    </div>
                  </td>
                  <td class="p-2">
                    <div class="flex items-center gap-1 flex-wrap">
                      {#if !combo.components_nr || combo.components_nr.length === 0}
                        <span class="text-muted text-[10px]">{$LL.common.none()}</span>
                      {:else}
                        {#each combo.components_nr as comp}
                          <span class="px-1.5 py-0.5 rounded bg-cyan-950/40 border border-cyan-500/60 text-cyan-300 text-[10px]">
                            n{comp.band}{comp.bw_class_dl} [{comp.mimo_dl}x{comp.mimo_dl}]
                            {#if comp.max_bw_dl > 0}
                              <span class="text-muted text-[9px]">({comp.max_bw_dl}MHz)</span>
                            {/if}
                            {#if comp.max_scs > 0}
                              <span class="text-emerald-400 text-[9px]">{comp.max_scs}kHz</span>
                            {/if}
                          </span>
                        {/each}
                      {/if}
                    </div>
                  </td>
                  <td class="p-2 text-center">
                    <Badge variant="info">{combo.total_dl_streams} DL</Badge>
                  </td>
                  <td class="p-2 text-center text-[10px]">
                    {#if combo.power_class && combo.power_class !== 'Default'}
                      <span class="text-amber-400 font-bold block">{combo.power_class}</span>
                    {/if}
                    {#if combo.bcs_nr > 0}
                      <span class="text-muted">BCS:{combo.bcs_nr}</span>
                    {:else}
                      <span class="text-muted">BCS:0</span>
                    {/if}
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

<!-- NR UPLOAD MODAL -->
<Modal open={showNrUploadModal} onclose={() => (showNrUploadModal = false)} title={$LL.shannon.ca.nrUploadTitle()} size="sm">
  <div class="space-y-3 font-mono text-xs">
    <p class="text-muted text-[11px]">
      {$LL.shannon.ca.nrUploadBodyA()} <code>.binarypb</code> {$LL.shannon.ca.nrUploadBodyB()} <code>sub6.binarypb</code>, <code>mmWave.binarypb</code>{$LL.shannon.ca.nrUploadBodyC()}
    </p>

    <div class="p-4 border-2 border-dashed border-border rounded text-center">
      <input
        type="file"
        accept=".binarypb,.pb,.bin"
        onchange={handleNrFileUpload}
        class="text-xs file:mr-2 file:py-1 file:px-2 file:rounded file:border-0 file:text-xs file:bg-cyan-500 file:text-black cursor-pointer"
      />
    </div>
  </div>

  {#snippet footer()}
    <Button variant="secondary" size="sm" onclick={() => (showNrUploadModal = false)}>{$LL.common.cancel()}</Button>
  {/snippet}
</Modal>
