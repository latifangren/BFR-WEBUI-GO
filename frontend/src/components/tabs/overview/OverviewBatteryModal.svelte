<script lang="ts">
  import { Battery, BatteryCharging, Zap, ArrowRight } from '@lucide/svelte'
  import { navigationStore } from '../../../stores/navigation.svelte'
  import Modal from '../../ui/Modal.svelte'
  import Button from '../../ui/Button.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { SysinfoStats } from '../../../types/sysinfo'

  interface Props {
    open: boolean
    stats: SysinfoStats | null
  }

  let { open = $bindable(false), stats }: Props = $props()
</script>

<!-- Battery Detail Telemetry Modal -->
<Modal
  {open}
  title={$LL.overview.batteryModal.title()}
  onclose={() => (open = false)}
  class="!max-w-xl"
>
  <div class="space-y-4 font-mono text-xs">
    <!-- State Banner -->
    <div class="p-4 rounded bg-card-sub border border-border flex items-center justify-between">
      <div class="flex items-center gap-3">
        <div class="w-12 h-12 rounded bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 flex items-center justify-center">
          {#if stats?.battery_status === 'Charging'}
            <BatteryCharging class="w-7 h-7 animate-pulse" />
          {:else}
            <Battery class="w-7 h-7" />
          {/if}
        </div>
        <div>
          <div class="text-xl font-black text-foreground">{stats ? stats.battery_level : 0}%</div>
          <p class="text-[11px] text-muted">
            {$LL.common.status()}: <span class="text-emerald-400 font-bold">{stats?.battery_status || $LL.header.discharging()}</span>
          </p>
        </div>
      </div>
      <div class="text-right">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.batteryModal.health()}</span>
        <span class="text-xs font-bold text-emerald-400 uppercase">
          {stats?.battery_detail?.health || $LL.overview.device.healthGood()}
        </span>
      </div>
    </div>

    <!-- Battery Metrics Grid -->
    <div class="grid grid-cols-2 sm:grid-cols-3 gap-2.5">
      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.batteryModal.voltage()}</span>
        <span class="text-sm font-bold text-foreground">
          {stats?.battery_detail?.voltage_mv ? (stats.battery_detail.voltage_mv / 1000).toFixed(3) + ' V' : 'N/A'}
        </span>
      </div>

      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.batteryModal.current()}</span>
        <span class="text-sm font-bold {stats?.battery_detail?.current_now && stats.battery_detail.current_now < 0 ? 'text-amber-400' : 'text-emerald-400'}">
          {stats?.battery_detail?.current_now !== undefined ? stats.battery_detail.current_now + ' mA' : 'N/A'}
        </span>
      </div>

      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.batteryModal.batteryTemp()}</span>
        <span class="text-sm font-bold {stats?.battery_temp && stats.battery_temp > 42 ? 'text-red-400' : 'text-amber-400'}">
          {stats?.battery_temp ? stats.battery_temp.toFixed(1) + ' °C' : 'N/A'}
        </span>
      </div>

      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.batteryModal.technology()}</span>
        <span class="text-sm font-bold text-foreground">
          {stats?.battery_detail?.technology || 'Li-poly'}
        </span>
      </div>

      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.batteryModal.capacity()}</span>
        <span class="text-sm font-bold text-foreground">
          {stats?.battery_detail?.capacity || stats?.battery_level || 0}%
        </span>
      </div>

      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.batteryModal.fullChargeMax()}</span>
        <span class="text-sm font-bold text-foreground">
          {stats?.battery_detail?.charge_full ? stats.battery_detail.charge_full + ' mAh' : 'N/A'}
        </span>
      </div>
    </div>

    <!-- Battery Saver / Charging Limit Note -->
    <div class="p-3 rounded bg-card-sub border border-border/80 flex items-start gap-2.5">
      <Zap class="w-4 h-4 text-accent shrink-0 mt-0.5" />
      <p class="text-[11px] text-muted leading-relaxed">
        {$LL.overview.batteryModal.chargingNote()}
      </p>
    </div>
  </div>

  {#snippet footer()}
    <Button
      variant="secondary"
      size="sm"
      onclick={() => {
        open = false
        navigationStore.setTab('charger')
      }}
    >
      <span>{$LL.overview.batteryModal.chargingLimit()}</span>
      <ArrowRight class="w-3.5 h-3.5 ml-1" />
    </Button>
    <Button variant="primary" size="sm" onclick={() => (open = false)}>
      <span>{$LL.common.close()}</span>
    </Button>
  {/snippet}
</Modal>
