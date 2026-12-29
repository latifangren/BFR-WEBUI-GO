<script lang="ts">
  import { ArrowRight } from '@lucide/svelte'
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

<!-- CPU Detail Telemetry Modal -->
<Modal
  {open}
  title={$LL.overview.cpuModal.title()}
  onclose={() => (open = false)}
  class="!max-w-2xl"
>
  <div class="space-y-4 font-mono text-xs">
    <!-- Summary Header Cards -->
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.cpuModal.overallLoad()}</span>
        <span class="text-lg font-black text-accent">{stats ? stats.cpu_usage.toFixed(1) : 0}%</span>
      </div>
      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.cpuModal.cpuTemp()}</span>
        <span class="text-lg font-black text-amber-400">{stats?.cpu_temp ? stats.cpu_temp.toFixed(1) + '°C' : 'N/A'}</span>
      </div>
      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.cpuModal.governor()}</span>
        <span class="text-xs font-bold text-foreground truncate block">{stats?.governor || 'schedutil'}</span>
      </div>
      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.cpuModal.chipset()}</span>
        <span class="text-xs font-bold text-foreground truncate block">{stats?.soc || 'ARM64'}</span>
      </div>
    </div>

    <!-- Load Average Strip -->
    {#if stats?.load_avg}
      <div class="p-2.5 rounded bg-card-sub border border-border flex items-center justify-between flex-wrap gap-2 text-[11px]">
        <span class="text-muted font-bold uppercase text-[10px]">{$LL.overview.cpuModal.loadAverage()}</span>
        <div class="flex items-center gap-3">
          <span>1m: <strong class="text-foreground">{stats.load_avg.one.toFixed(2)}</strong></span>
          <span>5m: <strong class="text-foreground">{stats.load_avg.five.toFixed(2)}</strong></span>
          <span>15m: <strong class="text-foreground">{stats.load_avg.fifteen.toFixed(2)}</strong></span>
        </div>
      </div>
    {/if}

    <!-- Per Core Frequency & Usage Grid -->
    <div class="space-y-2">
      <div class="flex items-center justify-between text-[11px] font-bold uppercase text-muted">
        <span>{$LL.overview.cpuModal.activeCores({ count: stats?.cpu_cores?.length || 0 })}</span>
        <span>{$LL.overview.cpuModal.freqLoad()}</span>
      </div>
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
        {#each stats?.cpu_cores || [] as core}
          <div class="p-2 rounded bg-card-sub border border-border space-y-1.5">
            <div class="flex items-center justify-between">
              <span class="font-bold text-accent">{$LL.overview.cpuModal.core({ core: core.core })}</span>
              <span class="text-[10px] text-muted font-bold">{(core.freq_mhz / 1000).toFixed(2)} GHz</span>
            </div>
            <div class="w-full bg-card border border-border h-1.5 rounded overflow-hidden">
              <div
                class="h-full bg-accent transition-all duration-300"
                style="width: {Math.min(core.usage, 100)}%"
              ></div>
            </div>
            <div class="flex items-center justify-between text-[10px] text-muted">
              <span>{core.freq_mhz} MHz</span>
              <span class="text-foreground font-bold">{core.usage.toFixed(0)}%</span>
            </div>
          </div>
        {/each}
      </div>
    </div>

    <!-- Thermal Sensors / Zones -->
    {#if stats?.thermals && stats.thermals.length > 0}
      <div class="space-y-2">
        <span class="text-[11px] font-bold uppercase text-muted block">{$LL.overview.cpuModal.thermalSensors()}</span>
        <div class="grid grid-cols-2 sm:grid-cols-3 gap-2 max-h-36 overflow-y-auto pr-1">
          {#each stats.thermals as tz}
            <div class="p-2 rounded bg-card-sub border border-border flex items-center justify-between">
              <span class="text-[10px] text-muted truncate max-w-[120px]">{tz.name}</span>
              <span class="text-[11px] font-bold {tz.temp > 65 ? 'text-red-400' : tz.temp > 50 ? 'text-amber-400' : 'text-emerald-400'}">
                {tz.temp.toFixed(1)}°C
              </span>
            </div>
          {/each}
        </div>
      </div>
    {/if}
  </div>

  {#snippet footer()}
    <Button
      variant="secondary"
      size="sm"
      onclick={() => {
        open = false
        navigationStore.setTab('sysinfo')
      }}
    >
      <span>{$LL.overview.cpuModal.openSysinfo()}</span>
      <ArrowRight class="w-3.5 h-3.5 ml-1" />
    </Button>
    <Button variant="primary" size="sm" onclick={() => (open = false)}>
      <span>{$LL.common.close()}</span>
    </Button>
  {/snippet}
</Modal>
