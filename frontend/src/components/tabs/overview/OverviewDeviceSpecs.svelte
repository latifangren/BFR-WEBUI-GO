<script lang="ts">
  import Card from '../../ui/Card.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { SysinfoStats } from '../../../types/sysinfo'
  import { formatUptime } from './overviewUtils'

  interface Props {
    stats: SysinfoStats | null
  }

  let { stats }: Props = $props()
</script>

<!-- Device Status & Platform Specs -->
<Card title={$LL.overview.device.title()}>
  <div class="grid grid-cols-2 sm:grid-cols-2 md:grid-cols-4 gap-2 sm:gap-3 font-mono text-xs">
    <!-- 1. Device Model -->
    <div class="bg-card-sub border border-border p-2.5 sm:p-3 rounded space-y-1">
      <span class="text-[10px] text-muted uppercase font-bold">{$LL.overview.device.model()}</span>
      <p class="font-bold text-foreground truncate" title={stats?.model}>
        {stats?.model || $LL.overview.device.modelFallback()}
        {#if stats?.device_name}
          <span class="text-[10px] text-muted font-normal">({stats.device_name})</span>
        {/if}
      </p>
    </div>

    <!-- 2. ROM / OS Build -->
    <div class="bg-card-sub border border-border p-2.5 sm:p-3 rounded space-y-1">
      <span class="text-[10px] text-muted uppercase font-bold">{$LL.overview.device.rom()}</span>
      <p class="font-bold text-foreground truncate" title={stats?.rom}>
        {stats?.rom || $LL.overview.device.romFallback()}
      </p>
    </div>

    <!-- 3. Root Provider -->
    <div class="bg-card-sub border border-border p-2.5 sm:p-3 rounded space-y-1">
      <span class="text-[10px] text-muted uppercase font-bold">{$LL.overview.device.root()}</span>
      <p class="font-bold text-emerald-400 flex items-center gap-1.5 truncate">
        <span class="w-2 h-2 rounded-full bg-emerald-400 shrink-0"></span>
        <span>{stats?.root_type || 'Rooted (su)'}</span>
      </p>
    </div>

    <!-- 4. SoC / Chipset -->
    <div class="bg-card-sub border border-border p-2.5 sm:p-3 rounded space-y-1">
      <span class="text-[10px] text-muted uppercase font-bold">{$LL.overview.device.chipset()}</span>
      <p class="font-bold text-foreground truncate" title={stats?.chipset}>
        {stats?.chipset || 'Generic ARM64'}
      </p>
    </div>

    <!-- 5. Android & SDK -->
    <div class="bg-card-sub border border-border p-2.5 sm:p-3 rounded space-y-1">
      <span class="text-[10px] text-muted uppercase font-bold">{$LL.overview.device.androidSdk()}</span>
      <p class="font-bold text-foreground">
        {$LL.overview.device.androidSdkValue({ android: stats?.android_ver || 'N/A', sdk: stats?.sdk_ver || 'N/A' })}
      </p>
    </div>

    <!-- 6. System Uptime -->
    <div class="bg-card-sub border border-border p-2.5 sm:p-3 rounded space-y-1">
      <span class="text-[10px] text-muted uppercase font-bold">{$LL.overview.device.uptime()}</span>
      <p class="font-bold text-accent">
        {stats ? formatUptime(stats.uptime) : '0m'}
      </p>
    </div>

    <!-- 7. Kernel Version -->
    <div class="bg-card-sub border border-border p-2.5 sm:p-3 rounded space-y-1">
      <span class="text-[10px] text-muted uppercase font-bold">{$LL.overview.device.kernel()}</span>
      <p class="font-bold text-foreground truncate" title={stats?.kernel}>
        {stats?.kernel || 'Linux'}
      </p>
    </div>

    <!-- 8. Platform & Security -->
    <div class="bg-card-sub border border-border p-2.5 sm:p-3 rounded space-y-1">
      <span class="text-[10px] text-muted uppercase font-bold">{$LL.overview.device.security()}</span>
      <p class="font-bold text-foreground truncate">
        {stats?.selinux || 'Enforcing'} • {stats?.webui_version || 'v1.3.2'}
      </p>
    </div>
  </div>
</Card>
