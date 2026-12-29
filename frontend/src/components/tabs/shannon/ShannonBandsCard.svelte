<script lang="ts">
  import { Lock, RotateCcw, Check } from '@lucide/svelte'
  import Card from '../../ui/Card.svelte'
  import Button from '../../ui/Button.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import {
    availableLTEBands,
    availableNRBands,
    availableWCDMABands,
    availableGSMBands,
  } from './shannonTypes'

  interface Props {
    isShannon: boolean
    isResetting: boolean
    isApplying: boolean
    bandCategory?: 'lte' | 'sa' | 'nsa' | 'wcdma' | 'gsm'
    selectedLTEBands?: number[]
    selectedSABands?: number[]
    selectedNSABands?: number[]
    selectedWCDMABands?: number[]
    selectedGSMBands?: number[]
    onOpenReset: () => void
    onApply: () => void
  }

  let {
    isShannon,
    isResetting,
    isApplying,
    bandCategory = $bindable<'lte' | 'sa' | 'nsa' | 'wcdma' | 'gsm'>('lte'),
    selectedLTEBands = $bindable<number[]>([]),
    selectedSABands = $bindable<number[]>([]),
    selectedNSABands = $bindable<number[]>([]),
    selectedWCDMABands = $bindable<number[]>([]),
    selectedGSMBands = $bindable<number[]>([]),
    onOpenReset,
    onApply,
  }: Props = $props()

  function toggleBand(targetArray: number[], bandNum: number): number[] {
    if (targetArray.includes(bandNum)) {
      return targetArray.filter((x) => x !== bandNum)
    }
    return [...targetArray, bandNum].sort((a, b) => a - b)
  }
</script>

<Card title={$LL.shannon.bands.title()} subtitle={$LL.shannon.bands.subtitle()} tone="ice">
  {#snippet action()}
    <div class="flex items-center gap-1.5">
      <Button
        variant="outline"
        size="sm"
        disabled={!isShannon || isResetting || isApplying}
        onclick={() => (onOpenReset())}
      >
        <RotateCcw class="w-3.5 h-3.5 mr-1" />
        <span>{$LL.shannon.bands.resetAll()}</span>
      </Button>
      <Button
        variant="primary"
        size="sm"
        disabled={!isShannon || isApplying}
        onclick={onApply}
      >
        <Lock class="w-3.5 h-3.5 mr-1 text-accent-text" />
        <span>{isShannon ? (isApplying ? $LL.shannon.bands.applying() : $LL.shannon.bands.applyLock()) : $LL.shannon.locked()}</span>
      </Button>
    </div>
  {/snippet}

  <div class="space-y-4 text-xs">
    <!-- RAT Category Switcher -->
    <div class="flex items-center gap-2 flex-wrap border-b border-border/60 pb-3">
      {#each [
        { id: 'lte', label: '4G LTE', count: selectedLTEBands.length, total: availableLTEBands.length },
        { id: 'sa', label: '5G NR-SA', count: selectedSABands.length, total: availableNRBands.length },
        { id: 'nsa', label: '5G NR-NSA', count: selectedNSABands.length, total: availableNRBands.length },
        { id: 'wcdma', label: '3G WCDMA', count: selectedWCDMABands.length, total: availableWCDMABands.length },
        { id: 'gsm', label: '2G GSM', count: selectedGSMBands.length, total: availableGSMBands.length },
      ] as cat}
        <button
          type="button"
          class="px-3 py-1.5 rounded-md border-2 text-xs font-bold transition-all cursor-pointer flex items-center gap-1.5 {bandCategory === cat.id
            ? 'border-accent bg-accent/20 text-accent shadow-neobrutal-sm'
            : 'border-border bg-card-sub text-muted hover:text-foreground'}"
          onclick={() => (bandCategory = cat.id as typeof bandCategory)}
        >
          <span>{cat.label}</span>
          <span class="text-[10px] px-1.5 py-0.2 rounded bg-card text-muted">
            {cat.count}/{cat.total}
          </span>
        </button>
      {/each}
    </div>

    <!-- 1. LTE Category -->
    {#if bandCategory === 'lte'}
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <span class="font-bold text-foreground uppercase tracking-wider">{$LL.shannon.bands.lteTitle()}</span>
          <div class="flex items-center gap-1.5">
            <button
              type="button"
              class="px-2 py-0.5 text-[10px] font-bold border-2 border-border rounded bg-card-sub hover:border-accent text-muted hover:text-foreground cursor-pointer"
              onclick={() => (selectedLTEBands = availableLTEBands.map((b) => b.band))}
            >
              {$LL.common.selectAll()}
            </button>
            <button
              type="button"
              class="px-2 py-0.5 text-[10px] font-bold border-2 border-border rounded bg-card-sub hover:border-red-500 text-muted hover:text-red-400 cursor-pointer"
              onclick={() => (selectedLTEBands = [])}
            >
              {$LL.common.clearAll()}
            </button>
          </div>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-4 md:grid-cols-6 gap-2.5">
          {#each availableLTEBands as b}
            {@const isChecked = selectedLTEBands.includes(b.band)}
            <button
              type="button"
              class="p-2 rounded-md border-2 transition-all text-left cursor-pointer flex flex-col justify-between {isChecked ? 'border-accent bg-accent/10 text-foreground shadow-neobrutal-sm' : 'border-border bg-card-sub text-muted hover:border-muted-foreground'}"
              onclick={() => (selectedLTEBands = toggleBand(selectedLTEBands, b.band))}
            >
              <div class="flex items-center justify-between">
                <span class="font-black text-sm {isChecked ? 'text-accent' : 'text-muted'}">{b.label}</span>
                <span class="w-4 h-4 rounded border flex items-center justify-center {isChecked ? 'bg-accent border-black text-black' : 'border-border bg-card'}">
                  {#if isChecked}
                    <Check class="w-3 h-3 stroke-[3]" />
                  {/if}
                </span>
              </div>
              <div class="text-[9px] text-muted mt-1 leading-tight">{b.name}</div>
            </button>
          {/each}
        </div>
      </div>
    {/if}

    <!-- 2. NR-SA Category -->
    {#if bandCategory === 'sa'}
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <div>
            <span class="font-bold text-foreground uppercase tracking-wider">{$LL.shannon.bands.saTitle()}</span>
            <span class="text-[10px] text-muted ml-2">Written to !NRRRC.MANUAL_NR_BAND_LIST</span>
          </div>
          <div class="flex items-center gap-1.5">
            <button
              type="button"
              class="px-2 py-0.5 text-[10px] font-bold border-2 border-border rounded bg-card-sub hover:border-cyan-500 text-muted hover:text-foreground cursor-pointer"
              onclick={() => (selectedSABands = availableNRBands.map((b) => b.band))}
            >
              {$LL.common.selectAll()}
            </button>
            <button
              type="button"
              class="px-2 py-0.5 text-[10px] font-bold border-2 border-border rounded bg-card-sub hover:border-red-500 text-muted hover:text-red-400 cursor-pointer"
              onclick={() => (selectedSABands = [])}
            >
              {$LL.common.clearAll()}
            </button>
          </div>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-4 md:grid-cols-6 gap-2.5">
          {#each availableNRBands as b}
            {@const isChecked = selectedSABands.includes(b.band)}
            <button
              type="button"
              class="p-2 rounded-md border-2 transition-all text-left cursor-pointer flex flex-col justify-between {isChecked ? 'border-cyan-500 bg-cyan-950/20 text-foreground shadow-neobrutal-sm' : 'border-border bg-card-sub text-muted hover:border-muted-foreground'}"
              onclick={() => (selectedSABands = toggleBand(selectedSABands, b.band))}
            >
              <div class="flex items-center justify-between">
                <span class="font-black text-sm {isChecked ? 'text-cyan-400' : 'text-muted'}">{b.label}</span>
                <span class="w-4 h-4 rounded border flex items-center justify-center {isChecked ? 'bg-cyan-500 border-black text-black' : 'border-border bg-card'}">
                  {#if isChecked}
                    <Check class="w-3 h-3 stroke-[3]" />
                  {/if}
                </span>
              </div>
              <div class="text-[9px] text-muted mt-1 leading-tight">{b.name}</div>
            </button>
          {/each}
        </div>
      </div>
    {/if}

    <!-- 3. NR-NSA Category -->
    {#if bandCategory === 'nsa'}
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <div>
            <span class="font-bold text-foreground uppercase tracking-wider">{$LL.shannon.bands.nsaTitle()}</span>
            <span class="text-[10px] text-muted ml-2">Written to !LTE.NR Manual Band List</span>
          </div>
          <div class="flex items-center gap-1.5">
            <button
              type="button"
              class="px-2 py-0.5 text-[10px] font-bold border-2 border-border rounded bg-card-sub hover:border-cyan-500 text-muted hover:text-foreground cursor-pointer"
              onclick={() => (selectedNSABands = availableNRBands.map((b) => b.band))}
            >
              {$LL.common.selectAll()}
            </button>
            <button
              type="button"
              class="px-2 py-0.5 text-[10px] font-bold border-2 border-border rounded bg-card-sub hover:border-red-500 text-muted hover:text-red-400 cursor-pointer"
              onclick={() => (selectedNSABands = [])}
            >
              {$LL.common.clearAll()}
            </button>
          </div>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-4 md:grid-cols-6 gap-2.5">
          {#each availableNRBands as b}
            {@const isChecked = selectedNSABands.includes(b.band)}
            <button
              type="button"
              class="p-2 rounded-md border-2 transition-all text-left cursor-pointer flex flex-col justify-between {isChecked ? 'border-cyan-500 bg-cyan-950/20 text-foreground shadow-neobrutal-sm' : 'border-border bg-card-sub text-muted hover:border-muted-foreground'}"
              onclick={() => (selectedNSABands = toggleBand(selectedNSABands, b.band))}
            >
              <div class="flex items-center justify-between">
                <span class="font-black text-sm {isChecked ? 'text-cyan-400' : 'text-muted'}">{b.label}</span>
                <span class="w-4 h-4 rounded border flex items-center justify-center {isChecked ? 'bg-cyan-500 border-black text-black' : 'border-border bg-card'}">
                  {#if isChecked}
                    <Check class="w-3 h-3 stroke-[3]" />
                  {/if}
                </span>
              </div>
              <div class="text-[9px] text-muted mt-1 leading-tight">{b.name}</div>
            </button>
          {/each}
        </div>
      </div>
    {/if}

    <!-- 4. WCDMA Category -->
    {#if bandCategory === 'wcdma'}
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <span class="font-bold text-foreground uppercase tracking-wider">{$LL.shannon.bands.wcdmaTitle()}</span>
          <div class="flex items-center gap-1.5">
            <button
              type="button"
              class="px-2 py-0.5 text-[10px] font-bold border-2 border-border rounded bg-card-sub hover:border-accent text-muted hover:text-foreground cursor-pointer"
              onclick={() => (selectedWCDMABands = availableWCDMABands.map((b) => b.band))}
            >
              {$LL.common.selectAll()}
            </button>
            <button
              type="button"
              class="px-2 py-0.5 text-[10px] font-bold border-2 border-border rounded bg-card-sub hover:border-red-500 text-muted hover:text-red-400 cursor-pointer"
              onclick={() => (selectedWCDMABands = [])}
            >
              {$LL.common.clearAll()}
            </button>
          </div>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-5 gap-2.5">
          {#each availableWCDMABands as b}
            {@const isChecked = selectedWCDMABands.includes(b.band)}
            <button
              type="button"
              class="p-2.5 rounded-md border-2 transition-all text-left cursor-pointer flex flex-col justify-between {isChecked ? 'border-amber-500 bg-amber-950/20 text-foreground shadow-neobrutal-sm' : 'border-border bg-card-sub text-muted hover:border-muted-foreground'}"
              onclick={() => (selectedWCDMABands = toggleBand(selectedWCDMABands, b.band))}
            >
              <div class="flex items-center justify-between">
                <span class="font-black text-sm {isChecked ? 'text-amber-400' : 'text-muted'}">{b.label}</span>
                <span class="w-4 h-4 rounded border flex items-center justify-center {isChecked ? 'bg-amber-500 border-black text-black' : 'border-border bg-card'}">
                  {#if isChecked}
                    <Check class="w-3 h-3 stroke-[3]" />
                  {/if}
                </span>
              </div>
              <div class="text-[9px] text-muted mt-1 leading-tight">{b.name}</div>
            </button>
          {/each}
        </div>
      </div>
    {/if}

    <!-- 5. GSM Category -->
    {#if bandCategory === 'gsm'}
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <span class="font-bold text-foreground uppercase tracking-wider">{$LL.shannon.bands.gsmTitle()}</span>
          <div class="flex items-center gap-1.5">
            <button
              type="button"
              class="px-2 py-0.5 text-[10px] font-bold border-2 border-border rounded bg-card-sub hover:border-accent text-muted hover:text-foreground cursor-pointer"
              onclick={() => (selectedGSMBands = availableGSMBands.map((b) => b.band))}
            >
              {$LL.common.selectAll()}
            </button>
            <button
              type="button"
              class="px-2 py-0.5 text-[10px] font-bold border-2 border-border rounded bg-card-sub hover:border-red-500 text-muted hover:text-red-400 cursor-pointer"
              onclick={() => (selectedGSMBands = [])}
            >
              {$LL.common.clearAll()}
            </button>
          </div>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
          {#each availableGSMBands as b}
            {@const isChecked = selectedGSMBands.includes(b.band)}
            <button
              type="button"
              class="p-2.5 rounded-md border-2 transition-all text-left cursor-pointer flex flex-col justify-between {isChecked ? 'border-orange-500 bg-orange-950/20 text-foreground shadow-neobrutal-sm' : 'border-border bg-card-sub text-muted hover:border-muted-foreground'}"
              onclick={() => (selectedGSMBands = toggleBand(selectedGSMBands, b.band))}
            >
              <div class="flex items-center justify-between">
                <span class="font-black text-sm {isChecked ? 'text-orange-400' : 'text-muted'}">{b.label}</span>
                <span class="w-4 h-4 rounded border flex items-center justify-center {isChecked ? 'bg-orange-500 border-black text-black' : 'border-border bg-card'}">
                  {#if isChecked}
                    <Check class="w-3 h-3 stroke-[3]" />
                  {/if}
                </span>
              </div>
              <div class="text-[9px] text-muted mt-1 leading-tight">{b.name}</div>
            </button>
          {/each}
        </div>
      </div>
    {/if}
  </div>
</Card>
