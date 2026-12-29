<script lang="ts">
  import { ArrowRight } from '@lucide/svelte'
  import { navigationStore } from '../../../stores/navigation.svelte'
  import Modal from '../../ui/Modal.svelte'
  import Button from '../../ui/Button.svelte'
  import Badge from '../../ui/Badge.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { SysinfoStats } from '../../../types/sysinfo'
  import { formatBytes } from './overviewUtils'

  interface Props {
    open: boolean
    stats: SysinfoStats | null
  }

  let { open = $bindable(false), stats }: Props = $props()
</script>

<!-- Network Detail Telemetry Modal -->
<Modal
  {open}
  title={$LL.overview.networkModal.title()}
  onclose={() => (open = false)}
  class="!max-w-2xl"
>
  <div class="space-y-4 font-mono text-xs">
    <!-- Active Interface & Traffic Header -->
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.networkModal.activeInterface()}</span>
        <span class="text-sm font-black text-accent truncate block">
          {stats?.network?.interface || stats?.network_detail?.interface || (stats?.network_detail?.wifi_ssid ? 'wlan0' : 'rmnet0')}
        </span>
      </div>

      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.networkModal.networkMode()}</span>
        <span class="text-sm font-bold text-emerald-400 truncate block">
          {stats?.network_detail?.sim_slots?.[0]?.network_type || (stats?.network_detail?.wifi_ssid ? 'Wi-Fi 802.11' : 'Cellular LTE/5G')}
        </span>
      </div>

      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.networkModal.totalDownload()}</span>
        <span class="text-sm font-black text-foreground truncate block">
          {formatBytes(stats?.net_rx || 0)}
        </span>
      </div>

      <div class="p-2.5 rounded bg-card-sub border border-border space-y-1">
        <span class="text-[10px] text-muted uppercase font-bold block">{$LL.overview.networkModal.totalUpload()}</span>
        <span class="text-sm font-black text-foreground truncate block">
          {formatBytes(stats?.net_tx || 0)}
        </span>
      </div>
    </div>

    <!-- IP Addresses & Gateway Details -->
    <div class="p-3 bg-card-sub border border-border rounded space-y-2">
      <div class="flex items-center justify-between border-b border-border/70 pb-1.5">
        <span class="font-bold text-foreground uppercase tracking-wider text-[11px]">{$LL.overview.networkModal.ipRouting()}</span>
        <Badge variant="info">IPv4 / IPv6</Badge>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 text-[11px]">
        <div class="flex items-center justify-between p-2 rounded bg-card border border-border">
          <span class="text-muted">{$LL.overview.networkModal.primaryIpv4()}</span>
          <span class="font-bold text-accent select-text">
            {stats?.network_detail?.ip_addresses?.find((ip) => ip.includes('.')) || stats?.network_detail?.ip || '192.168.43.1'}
          </span>
        </div>

        <div class="flex items-center justify-between p-2 rounded bg-card border border-border">
          <span class="text-muted">{$LL.overview.networkModal.gateway()}</span>
          <span class="font-bold text-foreground select-text">
            {stats?.network_detail?.gateway || '192.168.43.1'}
          </span>
        </div>

        <div class="flex items-center justify-between p-2 rounded bg-card border border-border">
          <span class="text-muted">{$LL.overview.networkModal.subnetMask()}</span>
          <span class="font-bold text-foreground select-text">
            255.255.255.0 (/24)
          </span>
        </div>

        <div class="flex items-center justify-between p-2 rounded bg-card border border-border">
          <span class="text-muted">{$LL.overview.networkModal.systemMtu()}</span>
          <span class="font-bold text-foreground select-text">
            {stats?.mtu || '1500'}
          </span>
        </div>
      </div>

      <!-- IPv6 if present -->
      {#if stats?.network_detail?.ip_addresses?.some((ip) => ip.includes(':'))}
        <div class="p-2 rounded bg-card border border-border flex flex-col sm:flex-row sm:items-center justify-between gap-1 text-[10px]">
          <span class="text-muted">{$LL.overview.networkModal.ipv6()}</span>
          <span class="font-mono text-cyan-400 font-bold select-text break-all">
            {stats.network_detail.ip_addresses.filter((ip) => ip.includes(':')).join(', ')}
          </span>
        </div>
      {/if}
    </div>

    <!-- DNS & Carrier / Wi-Fi Strip -->
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
      <!-- DNS Resolvers -->
      <div class="p-3 bg-card-sub border border-border rounded space-y-2">
        <div class="flex items-center justify-between border-b border-border/70 pb-1.5">
          <span class="font-bold text-foreground uppercase tracking-wider text-[11px]">{$LL.overview.networkModal.dnsResolvers()}</span>
          <span class="text-[10px] text-muted">Port 53 / 1053</span>
        </div>
        <div class="space-y-1.5 text-[11px]">
          <div class="flex items-center justify-between">
            <span class="text-muted">{$LL.overview.networkModal.primaryDns()}</span>
            <span class="font-bold text-emerald-400 select-text">{stats?.network_detail?.dns1 || stats?.network_detail?.dns?.[0] || '1.1.1.1'}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-muted">{$LL.overview.networkModal.secondaryDns()}</span>
            <span class="font-bold text-emerald-400 select-text">{stats?.network_detail?.dns2 || stats?.network_detail?.dns?.[1] || '1.0.0.1'}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-muted">{$LL.overview.networkModal.defaultTtl()}</span>
            <span class="font-bold text-accent">{stats?.default_ttl || '64'}</span>
          </div>
        </div>
      </div>

      <!-- Wi-Fi / Cellular Connection -->
      <div class="p-3 bg-card-sub border border-border rounded space-y-2">
        <div class="flex items-center justify-between border-b border-border/70 pb-1.5">
          <span class="font-bold text-foreground uppercase tracking-wider text-[11px]">{$LL.overview.networkModal.wireless()}</span>
          <Badge variant="default">{stats?.network_detail?.wifi_ssid ? 'Wi-Fi' : $LL.overview.networkModal.mobileData()}</Badge>
        </div>
        <div class="space-y-1.5 text-[11px]">
          {#if stats?.network_detail?.wifi_ssid}
            <div class="flex items-center justify-between">
              <span class="text-muted">{$LL.overview.networkModal.ssid()}</span>
              <span class="font-bold text-accent">{stats.network_detail.wifi_ssid}</span>
            </div>
            <div class="flex items-center justify-between">
              <span class="text-muted">{$LL.overview.networkModal.signal()}</span>
              <span class="font-bold text-foreground">{stats.network_detail.wifi_signal || `${stats.network_detail.wifi_rssi || -60} dBm`}</span>
            </div>
          {:else}
            <div class="flex items-center justify-between">
              <span class="text-muted">{$LL.overview.networkModal.carrier()}</span>
              <span class="font-bold text-accent">{stats?.network_detail?.sim_slots?.[0]?.operator || $LL.overview.device.operatorFallback()}</span>
            </div>
            <div class="flex items-center justify-between">
              <span class="text-muted">{$LL.overview.networkModal.radioMode()}</span>
              <span class="font-bold text-foreground">{stats?.network_detail?.sim_slots?.[0]?.network_type || '4G LTE-A / 5G'}</span>
            </div>
          {/if}
          <div class="flex items-center justify-between">
            <span class="text-muted">{$LL.overview.networkModal.connectedClients()}</span>
            <span class="font-bold text-cyan-400">{$LL.overview.networkModal.devices({ count: stats?.network_detail?.hotspot_clients ?? 0 })}</span>
          </div>
        </div>
      </div>
    </div>
  </div>

  {#snippet footer()}
    <div class="flex items-center justify-between w-full">
      <Button
        variant="outline"
        size="sm"
        onclick={() => {
          open = false
          navigationStore.setTab('network')
        }}
      >
        <ArrowRight class="w-3.5 h-3.5 mr-1" />
        <span>{$LL.overview.networkModal.openTuning()}</span>
      </Button>

      <Button
        variant="primary"
        size="sm"
        onclick={() => (open = false)}
      >
        {$LL.common.close()}
      </Button>
    </div>
  {/snippet}
</Modal>
