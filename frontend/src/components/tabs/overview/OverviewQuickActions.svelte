<script lang="ts">
  import { Activity, Wifi, Shield, Power, ArrowRight } from '@lucide/svelte'
  import { navigationStore } from '../../../stores/navigation.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { SysinfoStats } from '../../../types/sysinfo'
  import { formatBytes } from './overviewUtils'

  interface Props {
    stats: SysinfoStats | null
    onOpenNetwork: () => void
  }

  let { stats, onOpenNetwork }: Props = $props()
</script>

<!-- Quick Action Jump Cards -->
<div class="grid grid-cols-2 sm:grid-cols-2 lg:grid-cols-4 gap-2.5 sm:gap-4">
  <!-- Network & Traffic Telemetry Card (Interactive) -->
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="neo-button bg-card hover:bg-card-sub p-2.5 sm:p-4 rounded border-2 border-border text-left flex items-center justify-between cursor-pointer hover:border-accent group select-none transition-colors"
    onclick={onOpenNetwork}
    title={$LL.overview.actions.networkTitle()}
    role="button"
    tabindex="0"
  >
    <div class="flex items-center gap-2 sm:gap-3">
      <div class="p-2 sm:p-2.5 rounded bg-card-sub border border-border text-accent group-hover:scale-105 transition-transform">
        <Activity class="w-4 h-4 sm:w-5 sm:h-5" />
      </div>
      <div>
        <h4 class="font-mono font-bold text-xs uppercase text-foreground flex items-center gap-1 group-hover:text-accent transition-colors">
          {$LL.overview.actions.network()}
          <span class="text-[10px] text-accent font-mono opacity-80">↗</span>
        </h4>
        <p class="text-[11px] font-mono text-muted truncate max-w-[150px] sm:max-w-[180px]">
          {#if stats?.net_rx || stats?.net_tx}
            ↓ {formatBytes(stats.net_rx || 0)} ↑ {formatBytes(stats.net_tx || 0)}
          {:else if stats?.network_detail?.ip_addresses?.[0]}
            {stats.network_detail.ip_addresses[0]}
          {:else}
            DNS, TTL & sysctl
          {/if}
        </p>
      </div>
    </div>
    <ArrowRight class="w-4 h-4 text-muted group-hover:text-foreground transition-colors hidden sm:block" />
  </div>

  <button
    type="button"
    class="neo-button bg-card hover:bg-card-sub p-2.5 sm:p-4 rounded border-2 border-border text-left flex items-center justify-between cursor-pointer group"
    onclick={() => navigationStore.setTab('hotspot')}
  >
    <div class="flex items-center gap-2 sm:gap-3">
      <div class="p-2 sm:p-2.5 rounded bg-card-sub border border-border text-amber-400 group-hover:scale-105 transition-transform">
        <Wifi class="w-4 h-4 sm:w-5 sm:h-5" />
      </div>
      <div>
        <h4 class="font-mono font-bold text-xs uppercase text-foreground">{$LL.nav.tabs.hotspot()}</h4>
        <p class="text-[11px] font-mono text-muted">{$LL.overview.actions.tetheringDesc()}</p>
      </div>
    </div>
    <ArrowRight class="w-4 h-4 text-muted group-hover:text-foreground transition-colors hidden sm:block" />
  </button>

  <button
    type="button"
    class="neo-button bg-card hover:bg-card-sub p-2.5 sm:p-4 rounded border-2 border-border text-left flex items-center justify-between cursor-pointer group"
    onclick={() => navigationStore.setTab('proxy')}
  >
    <div class="flex items-center gap-2 sm:gap-3">
      <div class="p-2 sm:p-2.5 rounded bg-card-sub border border-border text-purple-400 group-hover:scale-105 transition-transform">
        <Shield class="w-4 h-4 sm:w-5 sm:h-5" />
      </div>
      <div>
        <h4 class="font-mono font-bold text-xs uppercase text-foreground">{$LL.overview.actions.clashCore()}</h4>
        <p class="text-[11px] font-mono text-muted">{$LL.overview.actions.clashDesc()}</p>
      </div>
    </div>
    <ArrowRight class="w-4 h-4 text-muted group-hover:text-foreground transition-colors hidden sm:block" />
  </button>

  <button
    type="button"
    class="neo-button bg-card hover:bg-card-sub p-2.5 sm:p-4 rounded border-2 border-border text-left flex items-center justify-between cursor-pointer group"
    onclick={() => navigationStore.setTab('power')}
  >
    <div class="flex items-center gap-2 sm:gap-3">
      <div class="p-2 sm:p-2.5 rounded bg-card-sub border border-border text-red-400 group-hover:scale-105 transition-transform">
        <Power class="w-4 h-4 sm:w-5 sm:h-5" />
      </div>
      <div>
        <h4 class="font-mono font-bold text-xs uppercase text-foreground">{$LL.overview.actions.power()}</h4>
        <p class="text-[11px] font-mono text-muted">{$LL.overview.actions.powerDesc()}</p>
      </div>
    </div>
    <ArrowRight class="w-4 h-4 text-muted group-hover:text-foreground transition-colors hidden sm:block" />
  </button>
</div>
