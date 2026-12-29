<script lang="ts">
  import { Lock, Check } from '@lucide/svelte'
  import Card from '../../ui/Card.svelte'
  import Button from '../../ui/Button.svelte'
  import { LL } from '../../../i18n/i18n-svelte'

  interface Props {
    isShannon: boolean
    isApplying: boolean
    selectedRATs?: string[]
    selectedMode?: string
    onApply: () => void
  }

  let {
    isShannon,
    isApplying,
    selectedRATs = $bindable<string[]>([]),
    selectedMode = $bindable<string>('both'),
    onApply,
  }: Props = $props()

  function toggleRAT(rat: string) {
    if (selectedRATs.includes(rat)) {
      selectedRATs = selectedRATs.filter((r) => r !== rat)
    } else {
      selectedRATs = [...selectedRATs, rat]
    }
  }

  function applyRATPreset(preset: '5g_only' | '4g_only' | '3g_only' | '2g_only' | 'lte_nr' | 'auto') {
    switch (preset) {
      case '5g_only':
        selectedRATs = ['NR']
        selectedMode = 'sa'
        break
      case '4g_only':
        selectedRATs = ['LTE']
        selectedMode = 'lte_only'
        break
      case '3g_only':
        selectedRATs = ['WCDMA']
        selectedMode = 'lte_only'
        break
      case '2g_only':
        selectedRATs = ['GSM']
        selectedMode = 'lte_only'
        break
      case 'lte_nr':
        selectedRATs = ['LTE', 'NR']
        selectedMode = 'both'
        break
      case 'auto':
        selectedRATs = ['GSM', 'WCDMA', 'LTE', 'NR']
        selectedMode = 'both'
        break
    }
  }
</script>

<div class="grid grid-cols-1 lg:grid-cols-2 gap-3 sm:gap-6">
  <!-- RAT Lock Card -->
  <Card title={$LL.shannon.ratLock.title()} subtitle={$LL.shannon.ratLock.subtitle()} tone="ice">
    <div class="space-y-4 text-xs">
      <!-- Quick Presets -->
      <div>
        <span class="text-[10px] text-muted uppercase font-bold block mb-2">{$LL.shannon.ratLock.quickPresets()}</span>
        <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
          <button
            type="button"
            class="p-2 rounded border-2 border-border bg-card-sub hover:border-accent text-center font-bold text-foreground cursor-pointer"
            onclick={() => applyRATPreset('5g_only')}
          >
            {$LL.shannon.ratLock.preset5gOnly()}
          </button>
          <button
            type="button"
            class="p-2 rounded border-2 border-border bg-card-sub hover:border-accent text-center font-bold text-foreground cursor-pointer"
            onclick={() => applyRATPreset('4g_only')}
          >
            {$LL.shannon.ratLock.preset4gOnly()}
          </button>
          <button
            type="button"
            class="p-2 rounded border-2 border-border bg-card-sub hover:border-accent text-center font-bold text-foreground cursor-pointer"
            onclick={() => applyRATPreset('lte_nr')}
          >
            {$LL.shannon.ratLock.presetLteNr()}
          </button>
          <button
            type="button"
            class="p-2 rounded border-2 border-border bg-card-sub hover:border-accent text-center font-bold text-foreground cursor-pointer"
            onclick={() => applyRATPreset('3g_only')}
          >
            {$LL.shannon.ratLock.preset3gOnly()}
          </button>
          <button
            type="button"
            class="p-2 rounded border-2 border-border bg-card-sub hover:border-accent text-center font-bold text-foreground cursor-pointer"
            onclick={() => applyRATPreset('2g_only')}
          >
            {$LL.shannon.ratLock.preset2gOnly()}
          </button>
          <button
            type="button"
            class="p-2 rounded border-2 border-border bg-card-sub hover:border-accent text-center font-bold text-accent cursor-pointer"
            onclick={() => applyRATPreset('auto')}
          >
            {$LL.shannon.ratLock.presetAuto()}
          </button>
        </div>
      </div>

      <!-- Active RAT Switches -->
      <div class="pt-3 border-t border-border/60">
        <span class="text-[10px] text-muted uppercase font-bold block mb-2">{$LL.shannon.ratLock.toggles()}</span>
        <div class="grid grid-cols-2 gap-2.5">
          {#each [
            { id: 'NR', label: '5G New Radio', desc: $LL.shannon.ratLock.ratNrDesc() },
            { id: 'LTE', label: '4G LTE', desc: 'LTE-FDD & LTE-TDD' },
            { id: 'WCDMA', label: '3G WCDMA / UMTS', desc: $LL.shannon.ratLock.ratWcdmaDesc() },
            { id: 'GSM', label: '2G GSM / EDGE', desc: $LL.shannon.ratLock.ratGsmDesc() },
          ] as rat}
            {@const isEnabled = selectedRATs.includes(rat.id)}
            <button
              type="button"
              class="p-3 rounded-md border-2 transition-all text-left cursor-pointer flex items-center justify-between {isEnabled ? 'border-accent bg-accent/15 text-foreground shadow-neobrutal-sm' : 'border-border bg-card-sub text-muted'}"
              onclick={() => toggleRAT(rat.id)}
            >
              <div>
                <strong class="block {isEnabled ? 'text-accent' : 'text-muted'}">{rat.label}</strong>
                <span class="text-[10px] text-muted">{rat.desc}</span>
              </div>
              <span class="w-5 h-5 rounded border flex items-center justify-center {isEnabled ? 'bg-accent border-black text-black' : 'border-border bg-card'}">
                {#if isEnabled}
                  <Check class="w-3.5 h-3.5 stroke-[3]" />
                {/if}
              </span>
            </button>
          {/each}
        </div>
      </div>
    </div>
  </Card>

  <!-- 5G NR Mode Card -->
  <Card title={$LL.shannon.nrMode.title()} subtitle={$LL.shannon.nrMode.subtitle()} tone="ice">
    <div class="space-y-4 text-xs">
      <span class="text-[10px] text-muted uppercase font-bold block">{$LL.shannon.nrMode.options()}</span>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        {#each [
          { id: 'both', label: $LL.shannon.nrMode.both(), desc: $LL.shannon.nrMode.bothDesc() },
          { id: 'sa', label: $LL.shannon.nrMode.saOnly(), desc: $LL.shannon.nrMode.saDesc() },
          { id: 'nsa', label: $LL.shannon.nrMode.nsaOnly(), desc: $LL.shannon.nrMode.nsaDesc() },
          { id: 'lte_only', label: $LL.shannon.nrMode.disabled(), desc: $LL.shannon.nrMode.disabledDesc() },
        ] as m}
          <button
            type="button"
            class="p-3 rounded-md border-2 transition-all text-left cursor-pointer flex flex-col justify-between {selectedMode === m.id ? 'border-cyan-500 bg-cyan-950/25 text-foreground shadow-neobrutal-sm' : 'border-border bg-card-sub text-muted hover:text-foreground'}"
            onclick={() => (selectedMode = m.id)}
          >
            <div>
              <strong class="block text-sm {selectedMode === m.id ? 'text-cyan-400' : 'text-foreground'}">{m.label}</strong>
              <p class="text-[10px] text-muted mt-1 leading-snug">{m.desc}</p>
            </div>
          </button>
        {/each}
      </div>

      <div class="pt-4 border-t border-border/60 flex items-center justify-end">
        <Button
          variant="primary"
          size="sm"
          disabled={!isShannon || isApplying}
          onclick={onApply}
        >
          <Lock class="w-3.5 h-3.5 mr-1 text-accent-text" />
          <span>{isShannon ? (isApplying ? $LL.shannon.nrMode.applying() : $LL.shannon.nrMode.saveReload()) : $LL.shannon.locked()}</span>
        </Button>
      </div>
    </div>
  </Card>
</div>
