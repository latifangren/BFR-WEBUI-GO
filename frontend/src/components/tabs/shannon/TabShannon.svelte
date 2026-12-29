<script lang="ts">
  import { onMount } from 'svelte'
  import {
    Layers,
    RefreshCw,
    RotateCcw,
    AlertTriangle,
    Radio,
    Sliders,
    PhoneCall,
    FileSpreadsheet,
  } from '@lucide/svelte'
  import { api } from '../../../api/client'
  import { toastStore } from '../../../stores/toast.svelte'
  import Button from '../../ui/Button.svelte'
  import Badge from '../../ui/Badge.svelte'
  import Modal from '../../ui/Modal.svelte'
  import ShannonCAEditor from './ShannonCAEditor.svelte'
  import ShannonBandsCard from './ShannonBandsCard.svelte'
  import ShannonRatModePanel from './ShannonRatModePanel.svelte'
  import ShannonVonrDiagPanel from './ShannonVonrDiagPanel.svelte'
  import { themeStore } from '../../../stores/theme.svelte'
  import SakugaTabs from '../../ui/SakugaTabs.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { ShannonStatus } from './shannonTypes'

  let subTab = $state<'bands' | 'rat_mode' | 'vonr_diag' | 'ca_combos'>('bands')
  const SUBTAB_IDS: Array<typeof subTab> = ['bands', 'rat_mode', 'vonr_diag', 'ca_combos']
  const SUBTAB_LABELS = $derived([$LL.shannon.subtabs.bands(), $LL.shannon.subtabs.ratMode(), $LL.shannon.subtabs.vonr(), $LL.shannon.subtabs.ca()])
  let bandCategory = $state<'lte' | 'sa' | 'nsa' | 'wcdma' | 'gsm'>('lte')

  let status = $state<ShannonStatus>({
    is_shannon: false,
    device_model: '',
    soc: '',
    router_available: false,
    dm_available: false,
    active_slot: 0,
    mode: 'both',
    lte_manual_enabled: false,
    active_lte_bands: [],
    sa_manual_enabled: false,
    active_sa_bands: [],
    nsa_manual_enabled: false,
    active_nsa_bands: [],
    wcdma_manual_enabled: false,
    active_wcdma_bands: [],
    gsm_manual_enabled: false,
    active_gsm_bands: [],
    active_rats: [],
    vonr_state: -2,
    supported_lte: [],
    supported_sa: [],
    supported_wcdma: [],
    supported_gsm: [],
    nsg_running: false,
  })

  let selectedSlot = $state<number>(0)
  let selectedMode = $state<string>('both')
  let selectedVoNR = $state<number>(-1)

  // Selection states
  let selectedLTEBands = $state<number[]>([1, 3, 8])
  let selectedSABands = $state<number[]>([1, 3, 28, 40, 77, 78])
  let selectedNSABands = $state<number[]>([1, 3, 28, 40, 77, 78])
  let selectedWCDMABands = $state<number[]>([1, 8])
  let selectedGSMBands = $state<number[]>([900, 1800])
  let selectedRATs = $state<string[]>(['GSM', 'WCDMA', 'LTE', 'NR'])

  let isLoading = $state(false)
  let isApplying = $state(false)
  let isResetting = $state(false)
  let showResetModal = $state(false)


  onMount(() => {
    fetchStatus()
  })

  async function fetchStatus() {
    try {
      isLoading = true
      const res = await api.get<ShannonStatus>('/api/shannon/status')
      if (res) {
        status = res
        selectedSlot = res.active_slot ?? 0
        selectedMode = res.mode || 'both'
        selectedVoNR = res.vonr_state ?? -1
        if (Array.isArray(res.active_lte_bands) && res.active_lte_bands.length > 0) {
          selectedLTEBands = [...res.active_lte_bands]
        }
        if (Array.isArray(res.active_sa_bands) && res.active_sa_bands.length > 0) {
          selectedSABands = [...res.active_sa_bands]
        }
        if (Array.isArray(res.active_nsa_bands) && res.active_nsa_bands.length > 0) {
          selectedNSABands = [...res.active_nsa_bands]
        }
        if (Array.isArray(res.active_wcdma_bands) && res.active_wcdma_bands.length > 0) {
          selectedWCDMABands = [...res.active_wcdma_bands]
        }
        if (Array.isArray(res.active_gsm_bands) && res.active_gsm_bands.length > 0) {
          selectedGSMBands = [...res.active_gsm_bands]
        }
        if (Array.isArray(res.active_rats) && res.active_rats.length > 0) {
          selectedRATs = [...res.active_rats]
        }
      }
    } catch {
      // Retain previous state
    } finally {
      isLoading = false
    }
  }

  async function applyChanges() {
    if (!status.is_shannon) {
      toastStore.warning($LL.shannon.notDetectedBlocked({ model: status.device_model || $LL.shannon.thisDevice() }))
      return
    }
    try {
      isApplying = true
      const payload = {
        slot: selectedSlot,
        mode: selectedMode,
        apply_mode: true,
        lte_bands: selectedLTEBands,
        apply_lte: true,
        lte_all: false,
        sa_bands: selectedSABands,
        apply_sa: true,
        sa_all: false,
        nsa_bands: selectedNSABands,
        apply_nsa: true,
        nsa_all: false,
        wcdma_bands: selectedWCDMABands,
        apply_wcdma: true,
        wcdma_all: false,
        gsm_bands: selectedGSMBands,
        apply_gsm: true,
        gsm_all: false,
        rats: selectedRATs,
        apply_rat: true,
        vonr_state: selectedVoNR,
        apply_vonr: selectedVoNR !== -2,
      }

      const res = await api.post<{ success: boolean; error?: string }>('/api/shannon/lock', payload)
      if (res && res.success) {
        toastStore.success($LL.shannon.settingsApplied())
        await fetchStatus()
      } else {
        toastStore.error(res?.error || $LL.shannon.applyFailed())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.shannon.applyError())
    } finally {
      isApplying = false
    }
  }

  async function confirmReset() {
    if (!status.is_shannon) {
      toastStore.warning($LL.shannon.notDetected({ model: status.device_model || $LL.shannon.thisDevice() }))
      showResetModal = false
      return
    }
    try {
      isResetting = true
      const res = await api.post<{ success: boolean; error?: string }>('/api/shannon/reset', {
        slot: selectedSlot,
      })
      if (res && res.success) {
        toastStore.success($LL.shannon.resetSuccess())
        showResetModal = false
        await fetchStatus()
      } else {
        toastStore.error(res?.error || $LL.shannon.resetFailed())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.shannon.resetError())
    } finally {
      isResetting = false
    }
  }
</script>

<div class="space-y-3 sm:space-y-6 pb-12 font-mono">
  <!-- TOP HERO & REFRESH -->
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b-2 border-border pb-4">
    <div>
      <div class="flex items-center gap-2">
        <Layers class="w-6 h-6 text-accent" />
        <h1 class="text-xl sm:text-2xl font-black uppercase tracking-wider text-foreground">
          {$LL.shannon.title()}
        </h1>
        <Badge variant="info" class="text-[10px]">Pixel 6/7/8/9/10</Badge>
        {#if status.dm_available}
          <Badge variant="success" class="text-[9px]">CFUN-Free Apply</Badge>
        {/if}
      </div>
      <p class="text-xs text-muted mt-1">
        {$LL.shannon.subtitle()}
      </p>
    </div>

    <div class="flex items-center gap-2">
      <Button
        variant="secondary"
        size="sm"
        disabled={isLoading || isApplying}
        onclick={fetchStatus}
      >
        <RefreshCw class="w-3.5 h-3.5 mr-1.5 {isLoading ? 'animate-spin' : ''}" />
        <span>{$LL.common.refresh()}</span>
      </Button>
    </div>
  </div>

  <!-- NON-SHANNON HARDWARE NOTICE BANNER -->
  {#if !status.is_shannon}
    <div class="p-4 bg-amber-950/30 border-2 border-amber-600/70 rounded-lg flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3 text-xs text-amber-200 shadow-neobrutal-sm">
      <div class="flex items-start gap-3">
        <AlertTriangle class="w-5 h-5 text-amber-400 shrink-0 mt-0.5" />
        <div class="space-y-1">
          <div class="flex items-center gap-2">
            <span class="font-bold text-amber-300 uppercase tracking-wide">
              {$LL.shannon.nonShannon.title()}
            </span>
            <Badge variant="warning" class="text-[9px]">{$LL.shannon.previewMode()}</Badge>
          </div>
          <p class="text-[11px] text-amber-200/90 leading-relaxed">
            {$LL.shannon.statusBar.detectedHardware()}: <strong class="text-white font-bold">{status.device_model || $LL.common.unknown()}</strong> (SoC: <strong class="text-white font-bold">{status.soc || 'Qualcomm'}</strong> — {status.modem_type || 'Qualcomm Snapdragon'}). {$LL.shannon.nonShannon.bodyA()} <strong>Google Pixel 6/7/8/9/10 Series (Google Tensor GS101/GS201/G3/G4/G5)</strong> {$LL.shannon.nonShannon.bodyB()}
          </p>
          <p class="text-[10px] text-amber-300/80 font-mono">
            ℹ️ {$LL.shannon.nonShannon.lockedNoteA()} <strong>Qualcomm Snapdragon</strong>{$LL.shannon.nonShannon.lockedNoteB()}
          </p>
        </div>
      </div>
    </div>
  {/if}

  <!-- NSG CONFLICT WARNING (ONLY ON REAL SHANNON HARDWARE) -->
  {#if status.is_shannon && status.nsg_running}
    <div class="p-3 bg-amber-950/40 border-2 border-amber-600 rounded-lg flex items-center gap-3 text-xs text-amber-200">
      <AlertTriangle class="w-5 h-5 text-amber-400 shrink-0" />
      <div>
        <p class="font-bold">{$LL.shannon.nsg.title()}</p>
        <p class="text-[11px] text-amber-300/80">
          {$LL.shannon.nsg.body()}
        </p>
      </div>
    </div>
  {/if}

  <!-- HARDWARE STATUS BAR -->
  <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs">
    <div class="p-2.5 bg-card-sub border-2 border-border rounded">
      <span class="text-[10px] text-muted uppercase font-bold block mb-1">{$LL.shannon.statusBar.detectedHardware()}</span>
      <p class="font-bold text-foreground truncate">{status.device_model || $LL.common.unknown()}</p>
      <span class="text-[10px] text-muted">{status.soc || $LL.shannon.generic()}</span>
    </div>
    <div class="p-2.5 bg-card-sub border-2 border-border rounded">
      <span class="text-[10px] text-muted uppercase font-bold block mb-1">{$LL.shannon.statusBar.modemArch()}</span>
      <p class="font-bold {status.is_shannon ? 'text-emerald-400' : 'text-amber-400'} truncate">
        {status.modem_type || (status.is_shannon ? 'Samsung Shannon' : 'Non-Shannon')}
      </p>
      <span class="text-[10px] {status.is_shannon ? 'text-emerald-300/80' : 'text-amber-300/80'}">
        {status.is_shannon ? $LL.shannon.statusBar.tensorOk() : $LL.shannon.statusBar.incompatible()}
      </span>
    </div>
    <div class="p-2.5 bg-card-sub border-2 border-border rounded">
      <span class="text-[10px] text-muted uppercase font-bold block mb-1">{$LL.shannon.statusBar.routerPort()}</span>
      <p class="font-bold {status.router_available ? 'text-emerald-400' : 'text-red-400'}">
        {status.router_available ? '/dev/umts_router (OK)' : $LL.shannon.unavailable()}
      </p>
      <span class="text-[10px] text-muted">{$LL.shannon.statusBar.routerSub()}</span>
    </div>
    <div class="p-2.5 bg-card-sub border-2 border-border rounded">
      <span class="text-[10px] text-muted uppercase font-bold block mb-1">{$LL.shannon.statusBar.dmPort()}</span>
      <p class="font-bold {status.dm_available ? 'text-cyan-400' : (status.is_shannon ? 'text-amber-400' : 'text-muted')}">
        {status.dm_available ? '/dev/umts_dm0 (OK)' : (status.is_shannon ? 'AT Fallback' : 'N/A')}
      </p>
      <span class="text-[10px] text-muted">{$LL.shannon.statusBar.dmSub()}</span>
    </div>
  </div>

  <!-- SUB-TAB SWITCHER -->
{#if themeStore.useSakugaControls()}
    <SakugaTabs
      selected={SUBTAB_IDS.indexOf(subTab)}
      options={SUBTAB_LABELS}
      onchange={(e) => { subTab = SUBTAB_IDS[(e.target as any).selected] }}
    />
  {:else}
  <div class="flex items-center gap-2 border-b-2 border-border pb-2 overflow-x-auto text-xs">
    {#each [
      { id: 'bands', label: $LL.shannon.subtabs.bands(), icon: Radio },
      { id: 'rat_mode', label: $LL.shannon.subtabs.ratMode(), icon: Sliders },
      { id: 'vonr_diag', label: $LL.shannon.subtabs.vonr(), icon: PhoneCall },
      { id: 'ca_combos', label: $LL.shannon.subtabs.ca(), icon: FileSpreadsheet },
    ] as tab}
      <button
        type="button"
        class="neo-button flex items-center gap-2 px-3 py-2 rounded-t font-bold transition-all cursor-pointer {subTab === tab.id
          ? 'border-2 border-b-0 border-accent bg-accent/15 text-accent shadow-neobrutal-sm'
          : 'border-2 border-transparent text-muted hover:text-foreground'}"
        onclick={() => (subTab = tab.id as typeof subTab)}
      >
        <tab.icon class="w-3.5 h-3.5" />
        <span>{tab.label}</span>
      </button>
    {/each}
  </div>
  {/if}



  <!-- SUB-TAB 1: FREQUENCY BANDS -->
  {#if subTab === 'bands'}
    <ShannonBandsCard
      isShannon={status.is_shannon}
      {isResetting}
      {isApplying}
      bind:bandCategory
      bind:selectedLTEBands
      bind:selectedSABands
      bind:selectedNSABands
      bind:selectedWCDMABands
      bind:selectedGSMBands
      onOpenReset={() => (showResetModal = true)}
      onApply={applyChanges}
    />
  {/if}

  <!-- SUB-TAB 2: RAT LOCK & 5G NR MODE -->
  {#if subTab === 'rat_mode'}
    <ShannonRatModePanel
      isShannon={status.is_shannon}
      {isApplying}
      bind:selectedRATs
      bind:selectedMode
      onApply={applyChanges}
    />
  {/if}

  <!-- SUB-TAB 3: VONR & DIAGNOSTICS -->
  {#if subTab === 'vonr_diag'}
    <ShannonVonrDiagPanel
      {status}
      {isApplying}
      bind:selectedVoNR
      onApply={applyChanges}
    />
  {/if}

  <!-- SUB-TAB 4: CARRIER AGGREGATION COMBOS (PIXEL 9 & PIXEL 10) -->
  {#if subTab === 'ca_combos'}
    <ShannonCAEditor />
  {/if}
</div>

<!-- RESET CONFIRMATION MODAL -->
<Modal
  open={showResetModal}
  title={$LL.shannon.reset.title()}
  onclose={() => (showResetModal = false)}
>
  <div class="space-y-3 text-xs">
    <div class="flex items-start gap-3 p-3 bg-red-950/30 border-2 border-red-800 rounded text-red-200">
      <AlertTriangle class="w-5 h-5 text-red-400 shrink-0 mt-0.5" />
      <div>
        <p class="font-bold text-red-400">{$LL.shannon.reset.heading()}</p>
        <p class="text-[11px] mt-1 text-red-300/80">
          {$LL.shannon.reset.body()}
        </p>
      </div>
    </div>
  </div>

  {#snippet footer()}
    <Button
      variant="outline"
      size="sm"
      disabled={isResetting}
      onclick={() => (showResetModal = false)}
    >
      {$LL.common.cancel()}
    </Button>
    <Button
      variant="danger"
      size="sm"
      disabled={isResetting}
      onclick={confirmReset}
    >
      <RotateCcw class="w-3.5 h-3.5 mr-1" />
      <span>{isResetting ? $LL.shannon.reset.restoring() : $LL.shannon.reset.restore()}</span>
    </Button>
  {/snippet}
</Modal>
