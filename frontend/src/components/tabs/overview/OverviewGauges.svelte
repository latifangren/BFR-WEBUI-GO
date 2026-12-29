<script lang="ts">
  import { Cpu, HardDrive, Battery, BatteryCharging } from '@lucide/svelte'
  import { navigationStore } from '../../../stores/navigation.svelte'
  import { themeStore } from '../../../stores/theme.svelte'
  import SparklineWave from '../../ui/SparklineWave.svelte'
  import AnimatedNumber from '../../ui/AnimatedNumber.svelte'
  import SakugaProgress from '../../ui/SakugaProgress.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { SysinfoStats } from '../../../types/sysinfo'
  import { formatBytes } from './overviewUtils'

  interface Props {
    stats: SysinfoStats | null
    cpuHistory: number[]
    ramHistory: number[]
    onOpenBattery: () => void
  }

  let { stats, cpuHistory, ramHistory, onOpenBattery }: Props = $props()
</script>

<!-- Bento Quick Gauges (4 Cards) -->
<div class="grid grid-cols-2 sm:grid-cols-2 lg:grid-cols-4 gap-2.5 sm:gap-4">
  <!-- CPU Gauge (Interactive: Click opens Kernel Manager) -->
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="neo-card bg-card p-3 sm:p-4 rounded flex flex-col justify-between cursor-pointer hover:border-accent transition-colors group select-none overflow-hidden"
    onclick={() => navigationStore.setTab('kernel')}
    title={$LL.overview.gauges.cpuTitle()}
  >
    <div>
      <div class="flex items-center justify-between text-muted mb-2 font-mono text-xs">
        <span class="font-bold uppercase tracking-wider group-hover:text-accent transition-colors flex items-center gap-1">
          {$LL.overview.gauges.cpuLoad()}
          <span class="text-[10px] text-accent font-mono opacity-80">↗</span>
        </span>
        <div class="neo-icon-box text-pink-500 bg-pink-500/10 border-pink-500/30">
          <Cpu class="w-4 h-4 text-pink-500" />
        </div>
      </div>
      <div class="flex items-baseline justify-between">
        <span class="text-xl sm:text-2xl font-black font-mono text-foreground">
          <AnimatedNumber value={stats ? stats.cpu_usage : 0} decimals={0} suffix="%" />
        </span>
        {#if stats?.cpu_temp}
          <span class="text-xs font-mono text-amber-400 font-bold">
            {stats.cpu_temp.toFixed(0)}°C
          </span>
        {/if}
      </div>
      {#if themeStore.useSakugaControls()}
        <SakugaProgress value={(stats ? Math.min(stats.cpu_usage, 100) : 0) / 100} label={$LL.overview.gauges.cpuUsage()} />
      {:else}
        <div class="neo-progress mt-3">
          <div
            class="neo-progress-fill bg-[#ff5ca8]"
            style="width: {stats ? Math.min(stats.cpu_usage, 100) : 0}%"
          ></div>
        </div>
      {/if}
    </div>
    <SparklineWave history={cpuHistory} value={stats ? stats.cpu_usage : 0} color="var(--color-mint, var(--neo-accent, #3b82f6))" height={24} class="mt-2" />
  </div>

  <!-- RAM Gauge -->
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="neo-card bg-card p-3 sm:p-4 rounded flex flex-col justify-between cursor-pointer hover:border-accent transition-colors select-none overflow-hidden"
    onclick={() => navigationStore.setTab('sysinfo')}
    title={$LL.overview.gauges.memoryTitle()}
  >
    <div>
      <div class="flex items-center justify-between text-muted mb-2 font-mono text-xs">
        <span class="font-bold uppercase tracking-wider">{$LL.overview.gauges.memory()}</span>
        <div class="neo-icon-box text-purple-400 bg-purple-500/10 border-purple-500/30">
          <HardDrive class="w-4 h-4 text-purple-400" />
        </div>
      </div>
      <div class="flex items-baseline justify-between">
        <span class="text-xl sm:text-2xl font-black font-mono text-foreground">
          <AnimatedNumber value={stats ? stats.mem_used_pct : 0} decimals={0} suffix="%" />
        </span>
        <div class="text-right font-mono">
          <div class="text-xs font-bold text-foreground">
            {stats ? formatBytes(stats.mem_used) : '0 B'} / {stats ? formatBytes(stats.mem_total) : '0 B'}
          </div>
          <div class="text-[10px] text-muted">
            {stats ? formatBytes(stats.mem_available || stats.mem_free) : '0 B'} {$LL.overview.gauges.free()}
          </div>
        </div>
      </div>
      {#if themeStore.useSakugaControls()}
        <SakugaProgress value={(stats ? Math.min(stats.mem_used_pct, 100) : 0) / 100} label={$LL.overview.gauges.memoryUsage()} />
      {:else}
        <div class="neo-progress mt-3">
          <div
            class="neo-progress-fill bg-[#9b7cff]"
            style="width: {stats ? Math.min(stats.mem_used_pct, 100) : 0}%"
          ></div>
        </div>
      {/if}
    </div>
    <SparklineWave history={ramHistory} value={stats ? stats.mem_used_pct : 0} color="var(--color-lavender, #c084fc)" height={24} class="mt-2" />
  </div>

  <!-- Storage Gauge -->
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="neo-card bg-card p-3 sm:p-4 rounded flex flex-col justify-between cursor-pointer hover:border-accent transition-colors select-none overflow-hidden"
    onclick={() => navigationStore.setTab('files')}
    title={$LL.overview.gauges.storageTitle()}
  >
    <div>
      <div class="flex items-center justify-between text-muted mb-2 font-mono text-xs">
        <span class="font-bold uppercase tracking-wider">{$LL.overview.gauges.storage()}</span>
        <div class="neo-icon-box text-cyan-400 bg-cyan-500/10 border-cyan-500/30">
          <HardDrive class="w-4 h-4 text-cyan-400" />
        </div>
      </div>
      <div class="flex items-baseline justify-between">
        <span class="text-xl sm:text-2xl font-black font-mono text-foreground">
          <AnimatedNumber value={stats ? stats.disk_used_pct : 0} decimals={0} suffix="%" />
        </span>
        <div class="text-right font-mono">
          <div class="text-xs font-bold text-foreground">
            {stats ? formatBytes(stats.disk_used) : '0 B'} / {stats ? formatBytes(stats.disk_total) : '0 B'}
          </div>
          <div class="text-[10px] text-muted">
            {stats ? formatBytes(stats.disk_free) : '0 B'} {$LL.overview.gauges.free()}
          </div>
        </div>
      </div>
      {#if themeStore.useSakugaControls()}
        <SakugaProgress value={(stats ? Math.min(stats.disk_used_pct, 100) : 0) / 100} label={$LL.overview.gauges.diskUsage()} />
      {:else}
        <div class="neo-progress mt-3">
          <div
            class="neo-progress-fill bg-[#55dfff]"
            style="width: {stats ? Math.min(stats.disk_used_pct, 100) : 0}%"
          ></div>
        </div>
      {/if}
    </div>
    <SparklineWave value={stats ? stats.disk_used_pct : 0} color="var(--color-ice, #60a5fa)" height={20} class="mt-2" />
  </div>

  <!-- Battery Gauge (Interactive: Click for Voltage, Current & Health) -->
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="neo-card bg-card p-3 sm:p-4 rounded flex flex-col justify-between cursor-pointer hover:border-accent transition-colors group select-none overflow-hidden"
    onclick={onOpenBattery}
    title={$LL.overview.gauges.batteryTitle()}
  >
    <div>
      <div class="flex items-center justify-between text-muted mb-2 font-mono text-xs">
        <span class="font-bold uppercase tracking-wider group-hover:text-accent transition-colors flex items-center gap-1">
          {$LL.overview.gauges.battery()}
          <span class="text-[10px] text-accent font-mono opacity-80">↗</span>
        </span>
        <div class="neo-icon-box text-emerald-400 bg-emerald-500/10 border-emerald-500/30 relative">
          {#if stats?.battery_status === 'Charging'}
            <span class="absolute -top-0.5 -right-0.5 w-2 h-2 rounded-full bg-emerald-400 beacon-pulse"></span>
            <BatteryCharging class="w-4 h-4 text-emerald-400 animate-pulse" />
          {:else}
            <Battery class="w-4 h-4 text-emerald-400" />
          {/if}
        </div>
      </div>
      <div class="flex items-baseline justify-between">
        <span class="text-xl sm:text-2xl font-black font-mono text-foreground">
          <AnimatedNumber value={stats?.battery_level ?? 0} decimals={0} suffix="%" />
        </span>
        <span class="text-xs font-mono text-emerald-400 font-bold">
          {stats?.battery_status || 'OK'}
        </span>
      </div>
      {#if themeStore.useSakugaControls()}
        <SakugaProgress value={(stats ? Math.min(stats.battery_level, 100) : 0) / 100} label={$LL.overview.gauges.batteryLevel()} />
      {:else}
        <div class="neo-progress mt-3">
          <div
            class="neo-progress-fill bg-[#b8f34a]"
            style="width: {stats ? Math.min(stats.battery_level, 100) : 0}%"
          ></div>
        </div>
      {/if}
    </div>
    <SparklineWave value={stats ? stats.battery_level : 0} color="var(--color-mint, #34d399)" height={20} class="mt-2" />
  </div>
</div>
