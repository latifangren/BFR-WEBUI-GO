<script lang="ts">
  import { onMount } from 'svelte'
  import {
    RefreshCw,
    FileSpreadsheet,
    Radio,
  } from '@lucide/svelte'
  import { api } from '../../../api/client'
  import Button from '../../ui/Button.svelte'
  import Badge from '../../ui/Badge.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type {
    Combo,
    CAEditorStatus,
    NRCombo,
    NREditorStatus,
  } from './shannonTypes'
  import ShannonNREditorCard from './ShannonNREditorCard.svelte'
  import ShannonLTEEditorCard from './ShannonLTEEditorCard.svelte'

  // Active view mode within CA Editor
  let viewMode = $state<'lte' | 'nr'>('nr')

  // --- LTE STATE ---
  let status = $state<CAEditorStatus>({
    supported_device: false,
    device_model: '',
    tensor_gen: '',
    detected_paths: [],
    combo_count: 0,
    version: 1,
    bitmask: 0,
  })
  let combos = $state<Combo[]>([])
  let isLteLoading = $state(false)
  let targetSavePath = $state('/vendor/firmware/stable_modem/uecap/uecap.binarypb')

  // --- 5G NR & EN-DC STATE ---
  let nrStatus = $state<NREditorStatus>({
    supported_device: false,
    device_model: '',
    tensor_gen: '',
    detected_paths: [],
    total_combos: 0,
    endc_count: 0,
    nrca_count: 0,
    nrdc_count: 0,
    version: 1,
    id: 0,
  })
  let nrCombos = $state<NRCombo[]>([])
  let isNrLoading = $state(false)

  onMount(() => {
    fetchLteStatus()
    fetchNrStatus()
  })

  async function fetchLteStatus() {
    try {
      isLteLoading = true
      const res = await api.get<CAEditorStatus>('/api/shannon/ca/status')
      if (res) {
        status = res
        if (res.active_file_path) {
          targetSavePath = res.active_file_path
        } else if (res.detected_paths && res.detected_paths.length > 0) {
          targetSavePath = res.detected_paths[0]
        }
      }
      const docRes = await api.get<{ loaded: boolean; combos: Combo[] }>('/api/shannon/ca/document')
      if (docRes && docRes.loaded) {
        combos = docRes.combos || []
      }
    } catch {
      // Retain state
    } finally {
      isLteLoading = false
    }
  }

  async function fetchNrStatus() {
    try {
      isNrLoading = true
      const res = await api.get<NREditorStatus>('/api/shannon/nr/status')
      if (res) {
        nrStatus = res
      }
      const docRes = await api.get<{
        loaded: boolean
        combos: NRCombo[]
        total_combos: number
        endc_count: number
        nrca_count: number
        nrdc_count: number
      }>('/api/shannon/nr/document')
      if (docRes && docRes.loaded) {
        nrCombos = docRes.combos || []
      }
    } catch {
      // Retain state
    } finally {
      isNrLoading = false
    }
  }
</script>

<div class="space-y-4">
  <!-- HARDWARE & COMPATIBILITY BANNER (PIXEL 6 THROUGH PIXEL 10) -->
  <div class="p-4 bg-card-sub border-2 border-border rounded-lg space-y-2">
    <div class="flex items-center justify-between flex-wrap gap-2">
      <div class="flex items-center gap-2">
        <Badge variant={status.supported_device || nrStatus.supported_device ? 'success' : 'warning'}>
          {status.supported_device || nrStatus.supported_device ? $LL.shannon.ca.verified() : $LL.shannon.ca.architecture()}
        </Badge>
        <span class="font-bold text-foreground text-xs">
          {status.tensor_gen || nrStatus.tensor_gen || $LL.shannon.ca.tensorFallback()}
        </span>
      </div>

      <div class="flex items-center gap-1.5 text-xs">
        <Button
          variant="secondary"
          size="sm"
          onclick={() => {
            fetchLteStatus()
            fetchNrStatus()
          }}
          disabled={isLteLoading || isNrLoading}
        >
          <RefreshCw class="w-3.5 h-3.5 mr-1 {isLteLoading || isNrLoading ? 'animate-spin' : ''}" />
          <span>{$LL.common.refresh()}</span>
        </Button>
      </div>
    </div>

    <div class="p-3 bg-zinc-950/70 border border-border rounded text-xs space-y-1">
      <p class="font-bold flex items-center gap-1.5 text-accent">
        <Radio class="w-4 h-4 text-accent" />
        <span>{$LL.shannon.ca.scopeTitle()}</span>
      </p>
      <p class="text-[11px] leading-relaxed text-muted">
        {$LL.shannon.ca.scopeBodyA()} <strong>Shannon Modem Protocol Buffers</strong> (<code>ShannonNrUECap</code> {$LL.shannon.ca.scopeBodyB()} <code>ShannonLteUECap</code> {$LL.shannon.ca.scopeBodyC()}
      </p>
      <p class="text-[10px] text-muted/80 font-mono">
        {$LL.shannon.ca.scopeNote()}
      </p>
    </div>
  </div>

  <!-- UNIFIED CA & UE CAPABILITY MODE SWITCHER -->
  <div class="flex items-center gap-2 border-b-2 border-border pb-2 text-xs">
    <button
      type="button"
      class="neo-button relative z-10 flex items-center gap-2 px-3 py-2 rounded font-bold transition-all cursor-pointer select-none {viewMode === 'nr'
        ? 'border-2 border-accent bg-accent/20 text-accent shadow-neobrutal-sm'
        : 'border-2 border-border bg-card-sub text-muted hover:text-foreground'}"
      onclick={(e) => {
        e.preventDefault()
        viewMode = 'nr'
      }}
    >
      <Radio class="w-3.5 h-3.5 text-cyan-400 pointer-events-none" />
      <span class="pointer-events-none">{$LL.shannon.ca.modeNr()}</span>
      {#if nrCombos.length > 0}
        <span class="px-1.5 py-0.2 rounded bg-card text-[10px] text-cyan-300 font-mono pointer-events-none">
          {nrCombos.length}
        </span>
      {/if}
    </button>

    <button
      type="button"
      class="neo-button relative z-10 flex items-center gap-2 px-3 py-2 rounded font-bold transition-all cursor-pointer select-none {viewMode === 'lte'
        ? 'border-2 border-accent bg-accent/20 text-accent shadow-neobrutal-sm'
        : 'border-2 border-border bg-card-sub text-muted hover:text-foreground'}"
      onclick={(e) => {
        e.preventDefault()
        viewMode = 'lte'
      }}
    >
      <FileSpreadsheet class="w-3.5 h-3.5 text-amber-400 pointer-events-none" />
      <span class="pointer-events-none">{$LL.shannon.ca.modeLte()}</span>
      {#if combos.length > 0}
        <span class="px-1.5 py-0.2 rounded bg-card text-[10px] text-amber-300 font-mono pointer-events-none">
          {combos.length}
        </span>
      {/if}
    </button>
  </div>

  <!-- VIEW 1: 5G NR & EN-DC DUAL CONNECTIVITY -->
  {#if viewMode === 'nr'}
    <ShannonNREditorCard
      bind:nrStatus
      bind:nrCombos
      bind:isNrLoading
    />
  {/if}

  <!-- VIEW 2: 4G LTE CARRIER AGGREGATION -->
  {#if viewMode === 'lte'}
    <ShannonLTEEditorCard
      bind:status
      bind:combos
      bind:isLteLoading
      bind:targetSavePath
      onRefresh={fetchLteStatus}
    />
  {/if}
</div>
