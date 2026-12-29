<script lang="ts">
  import { Lock } from '@lucide/svelte'
  import Card from '../../ui/Card.svelte'
  import Button from '../../ui/Button.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { ShannonStatus } from './shannonTypes'

  interface Props {
    status: ShannonStatus
    isApplying: boolean
    selectedVoNR?: number
    onApply: () => void
  }

  let {
    status,
    isApplying,
    selectedVoNR = $bindable<number>(-1),
    onApply,
  }: Props = $props()
</script>

<div class="grid grid-cols-1 lg:grid-cols-2 gap-3 sm:gap-6">
  <!-- VoNR Configuration -->
  <Card title="VoNR (Voice over New Radio)" subtitle={$LL.shannon.vonr.subtitle()} tone="ice">
    <div class="space-y-4 text-xs">
      <p class="text-muted text-[11px]">
        {$LL.shannon.vonr.controlsA()} <code>OEM_GFEATURE_QMS_VONR_SAVE_AP_VALUE</code> {$LL.shannon.vonr.controlsB()} <code>OMC.BASED.VONR.PLMN.ENABLE</code> {$LL.shannon.vonr.controlsC()}
      </p>

      <div class="space-y-2">
        {#each [
          { val: 1, label: $LL.shannon.vonr.forcedOn(), desc: $LL.shannon.vonr.forcedOnDesc() },
          { val: 0, label: $LL.shannon.vonr.forcedOff(), desc: $LL.shannon.vonr.forcedOffDesc() },
          { val: -1, label: $LL.shannon.vonr.carrierDefault(), desc: $LL.shannon.vonr.carrierDefaultDesc() },
        ] as v}
          <button
            type="button"
            class="w-full p-3 rounded-md border-2 transition-all text-left cursor-pointer flex items-center justify-between {selectedVoNR === v.val ? 'border-accent bg-accent/15 text-foreground shadow-neobrutal-sm' : 'border-border bg-card-sub text-muted hover:text-foreground'}"
            onclick={() => (selectedVoNR = v.val)}
          >
            <div>
              <strong class="block {selectedVoNR === v.val ? 'text-accent' : 'text-foreground'}">{v.label}</strong>
              <span class="text-[10px] text-muted">{v.desc}</span>
            </div>
            <span class="w-4 h-4 rounded-full border flex items-center justify-center {selectedVoNR === v.val ? 'border-accent bg-accent' : 'border-border'}">
              {#if selectedVoNR === v.val}
                <span class="w-2 h-2 rounded-full bg-black"></span>
              {/if}
            </span>
          </button>
        {/each}
      </div>

      <div class="pt-3 border-t border-border/60 flex items-center justify-end">
        <Button
          variant="primary"
          size="sm"
          disabled={!status.is_shannon || isApplying}
          onclick={onApply}
        >
          <Lock class="w-3.5 h-3.5 mr-1 text-accent-text" />
          <span>{status.is_shannon ? (isApplying ? $LL.shannon.vonr.applying() : $LL.shannon.vonr.apply()) : $LL.shannon.locked()}</span>
        </Button>
      </div>
    </div>
  </Card>

  <!-- Live NV Inspector & Diagnostics -->
  <Card title={$LL.shannon.nv.title()} subtitle={$LL.shannon.nv.subtitle()} tone="ice">
    <div class="space-y-3 text-xs">
      <div class="flex items-center justify-between p-2 rounded bg-card-sub border border-border">
        <span class="text-muted">{$LL.shannon.nv.lteManual()}</span>
        <span class="font-bold {status.lte_manual_enabled ? 'text-amber-400' : 'text-emerald-400'}">
          {status.lte_manual_enabled ? $LL.shannon.nv.enabledManual() : $LL.shannon.nv.disabledAuto()}
        </span>
      </div>

      <div class="flex items-center justify-between p-2 rounded bg-card-sub border border-border">
        <span class="text-muted">{$LL.shannon.nv.saManual()}</span>
        <span class="font-bold {status.sa_manual_enabled ? 'text-amber-400' : 'text-emerald-400'}">
          {status.sa_manual_enabled ? $LL.shannon.nv.enabledManual() : $LL.shannon.nv.disabledAuto()}
        </span>
      </div>

      <div class="flex items-center justify-between p-2 rounded bg-card-sub border border-border">
        <span class="text-muted">{$LL.shannon.nv.nsaManual()}</span>
        <span class="font-bold {status.nsa_manual_enabled ? 'text-amber-400' : 'text-emerald-400'}">
          {status.nsa_manual_enabled ? $LL.shannon.nv.enabledManual() : $LL.shannon.nv.disabledAuto()}
        </span>
      </div>

      <div class="flex items-center justify-between p-2 rounded bg-card-sub border border-border">
        <span class="text-muted">{$LL.shannon.nv.activeRats()}</span>
        <span class="font-bold text-accent">
          {status.active_rats && status.active_rats.length > 0 ? status.active_rats.join(' • ') : $LL.common.none()}
        </span>
      </div>

      <div class="flex items-center justify-between p-2 rounded bg-card-sub border border-border">
        <span class="text-muted">{$LL.shannon.nv.vonrStatus()}</span>
        <span class="font-bold text-foreground">
          {status.vonr_state === 1 ? $LL.shannon.vonr.forcedOn() : status.vonr_state === 0 ? $LL.shannon.vonr.forcedOff() : status.vonr_state === -1 ? $LL.shannon.vonr.defaultValue() : $LL.common.unknown()}
        </span>
      </div>

      <div class="flex items-center justify-between p-2 rounded bg-card-sub border border-border">
        <span class="text-muted">{$LL.shannon.nv.nsgStatus()}</span>
        <span class="font-bold {status.nsg_running ? 'text-red-400' : 'text-emerald-400'}">
          {status.nsg_running ? $LL.shannon.nv.nsgRunning() : $LL.shannon.nv.nsgClear()}
        </span>
      </div>
    </div>
  </Card>
</div>
