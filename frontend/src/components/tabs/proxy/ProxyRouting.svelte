<script lang="ts">
  import { onMount } from 'svelte'
  import {
    Route,
    Wifi,
    Cpu,
    Shield,
    Check,
    RotateCcw,
    Layers,
  } from '@lucide/svelte'
  import Card from '../../ui/Card.svelte'
  import Button from '../../ui/Button.svelte'
  import Input from '../../ui/Input.svelte'
  import { api } from '../../../api/client'
  import { toastStore } from '../../../stores/toast.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import { themeStore } from '../../../stores/theme.svelte'
  import SakugaCheckbox from '../../ui/SakugaCheckbox.svelte'

  interface BoxSettings {
    bin_name: string
    network_mode: string
    ipv6: boolean
    tproxy_port: string
    redir_port: string
    cgroup_memcg: boolean
    memcg_limit: string
    quic: string
    run_crontab: boolean
    update_geo: boolean
    update_subscription: boolean
    interva_update: string
    enable_network_service_control: boolean
    use_module_on_wifi_disconnect: boolean
    use_module_on_wifi: boolean
    use_ssid_matching: boolean
    use_wifi_list_mode: string
    wifi_ssids_list: string[]
  }

  interface HotspotConfig {
    proxy_hotspot: boolean
    ap_list: string[]
  }

  let settings = $state<BoxSettings>({
    bin_name: 'mihomo',
    network_mode: 'tproxy',
    ipv6: false,
    tproxy_port: '9898',
    redir_port: '9797',
    cgroup_memcg: false,
    memcg_limit: '150M',
    quic: 'enable',
    run_crontab: false,
    update_geo: false,
    update_subscription: false,
    interva_update: '0 0,6,12,18 * * *',
    enable_network_service_control: false,
    use_module_on_wifi_disconnect: true,
    use_module_on_wifi: false,
    use_ssid_matching: false,
    use_wifi_list_mode: 'blacklist',
    wifi_ssids_list: [],
  })

  let hotspot = $state<HotspotConfig>({
    proxy_hotspot: true,
    ap_list: ['ap0', 'wlan1', 'rndis0'],
  })

  let isLoading = $state(false)
  let isSaving = $state(false)

  const networkModes = $derived([
    { id: 'tproxy', label: 'TPROXY', desc: $LL.proxy.routing.modeTproxyDesc() },
    { id: 'redirect', label: 'REDIRECT', desc: $LL.proxy.routing.modeRedirectDesc() },
    { id: 'mixed', label: 'MIXED', desc: $LL.proxy.routing.modeMixedDesc() },
    { id: 'enhance', label: 'ENHANCE', desc: 'Redirect TCP + TProxy UDP' },
    { id: 'tun', label: 'TUN Mode', desc: $LL.proxy.routing.modeTunDesc() },
  ])

  const coreModeMatrix: Record<string, string[]> = {
    mihomo: ['tproxy', 'redirect', 'mixed', 'enhance', 'tun'],
    clash: ['tproxy', 'redirect', 'mixed', 'enhance', 'tun'],
    'sing-box': ['tproxy', 'redirect', 'mixed', 'enhance', 'tun'],
    xray: ['tproxy'],
    v2fly: ['tproxy'],
    hysteria: ['tproxy', 'redirect', 'enhance'],
  }

  function isModeSupportedForCore(core: string, mode: string): boolean {
    const allowed = coreModeMatrix[(core || 'mihomo').toLowerCase()]
    if (!allowed) return true
    return allowed.includes(mode)
  }

  onMount(async () => {
    await fetchSettings()
  })

  async function fetchSettings() {
    try {
      isLoading = true
      const [resSettings, resHotspot] = await Promise.allSettled([
        api.get<{ settings: BoxSettings }>('/api/proxy/settings'),
        api.get<{ config: HotspotConfig }>('/api/proxy/hotspot'),
      ])

      if (resSettings.status === 'fulfilled' && resSettings.value?.settings) {
        settings = { ...settings, ...resSettings.value.settings }
      }
      if (resHotspot.status === 'fulfilled' && resHotspot.value?.config) {
        hotspot = { ...hotspot, ...resHotspot.value.config }
      }
    } catch {
      // Ignored
    } finally {
      isLoading = false
    }
  }

  async function saveAllSettings() {
    try {
      isSaving = true
      await Promise.all([
        api.post('/api/proxy/settings', settings),
        api.post('/api/proxy/hotspot', hotspot),
      ])
      toastStore.success($LL.proxy.routing.toasts.saved())
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.proxy.routing.toasts.saveFailed())
    } finally {
      isSaving = false
    }
  }
</script>

<Card
  title={$LL.proxy.routing.title()}
  subtitle={$LL.proxy.routing.subtitle()}
  tone="peach"
>
  {#snippet action()}
    <Button
      variant="primary"
      size="sm"
      disabled={isSaving || isLoading}
      onclick={saveAllSettings}
    >
      <Check class="w-3.5 h-3.5 mr-1" />
      <span>{isSaving ? $LL.proxy.routing.saving() : $LL.proxy.routing.saveSettings()}</span>
    </Button>
  {/snippet}

  <div class="space-y-4 font-mono text-xs">
    <!-- Network Mode Selector -->
    <div>
      <span class="text-[10px] text-muted uppercase font-bold block mb-2">{$LL.proxy.routing.modeTitle()} ({settings.bin_name || 'mihomo'})</span>
      <div class="grid grid-cols-2 sm:grid-cols-5 gap-2">
        {#each networkModes as m}
          {@const supported = isModeSupportedForCore(settings.bin_name, m.id)}
          <button
            type="button"
            disabled={!supported}
            onclick={() => supported && (settings.network_mode = m.id)}
            class="neo-button p-2 text-center rounded border-2 transition-all { !supported ? 'border-border bg-card text-muted/40 cursor-not-allowed opacity-50' : settings.network_mode === m.id ? 'border-accent bg-accent/15 text-accent font-bold shadow-neobrutal-sm cursor-pointer' : 'border-border bg-card-sub text-muted hover:text-foreground cursor-pointer'}"
          >
            <div class="font-bold text-xs">{m.label}</div>
            <div class="text-[10px] opacity-75">{supported ? m.desc : `Unsupported on ${settings.bin_name}`}</div>
          </button>
        {/each}
      </div>
    </div>

    <!-- Go-managed scheduled Geo/subscription updates -->
    <div class="p-3 bg-card-sub border border-border rounded-lg space-y-3">
      <div class="flex items-center justify-between gap-3">
        <div>
          <div class="font-bold text-foreground">Scheduled data updates</div>
          <p class="text-[10px] text-muted">Go scheduler; disabled unless enabled here. Clash subscriptions only.</p>
        </div>
        <label class="flex items-center gap-2 text-[10px]">
          <input type="checkbox" bind:checked={settings.run_crontab} class="w-4 h-4 accent-accent" />
          Enable schedule
        </label>
      </div>
      {#if settings.run_crontab}
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
          <label class="flex items-center gap-2"><input type="checkbox" bind:checked={settings.update_geo} class="accent-accent" /> Update Geo data</label>
          <label class="flex items-center gap-2"><input type="checkbox" bind:checked={settings.update_subscription} class="accent-accent" /> Update subscription</label>
          <Input placeholder="0 0,6,12,18 * * *" bind:value={settings.interva_update} />
        </div>
      {/if}
    </div>

    <!-- Optional network-aware service policy -->
    <div class="p-3 bg-card-sub border border-border rounded-lg space-y-3">
      <label class="flex items-center justify-between gap-3">
        <div>
          <div class="font-bold text-foreground">Network-aware proxy service</div>
          <p class="text-[10px] text-muted">Checks default route every 15 seconds; changes start/stop automatically.</p>
        </div>
        <input type="checkbox" bind:checked={settings.enable_network_service_control} class="w-4 h-4 accent-accent" />
      </label>
      {#if settings.enable_network_service_control}
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 text-[10px]">
          <label class="flex items-center gap-2"><input type="checkbox" bind:checked={settings.use_module_on_wifi_disconnect} class="accent-accent" /> Run while Wi-Fi is disconnected</label>
          <label class="flex items-center gap-2"><input type="checkbox" bind:checked={settings.use_module_on_wifi} class="accent-accent" /> Run while connected to Wi-Fi</label>
          <label class="flex items-center gap-2"><input type="checkbox" bind:checked={settings.use_ssid_matching} class="accent-accent" /> Apply SSID list</label>
          <select bind:value={settings.use_wifi_list_mode} class="bg-card border border-border rounded px-2 py-1">
            <option value="blacklist">Blacklist: pause on listed SSIDs</option>
            <option value="whitelist">Whitelist: run only on listed SSIDs</option>
          </select>
          <Input placeholder="SSID 1, SSID 2" value={settings.wifi_ssids_list.join(', ')} oninput={(event: Event) => { const target = event.currentTarget as HTMLInputElement; settings.wifi_ssids_list = target.value.split(',').map((ssid: string) => ssid.trim()).filter(Boolean) }} />
        </div>
      {/if}
    </div>

    <!-- Toggles Grid: IPv6, Hotspot, Cgroup, QUIC -->
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2 border-t border-border">
      <!-- Hotspot / Tethering Proxy Toggle -->
      <label class="p-3 bg-card-sub border border-border rounded-lg flex items-center justify-between cursor-pointer hover:border-accent transition-colors">
        <div class="space-y-0.5">
          <div class="flex items-center gap-1.5 font-bold text-foreground">
            <Wifi class="w-4 h-4 text-accent" />
            <span>{$LL.proxy.routing.hotspotTitle()}</span>
          </div>
          <p class="text-[10px] text-muted">{$LL.proxy.routing.hotspotDesc()}</p>
        </div>
        {#if themeStore.useSakugaControls()}
          <SakugaCheckbox bind:checked={hotspot.proxy_hotspot} />
        {:else}
        <input
          type="checkbox"
          bind:checked={hotspot.proxy_hotspot}
          class="w-4 h-4 accent-accent cursor-pointer"
        />
        {/if}
      </label>

      <!-- IPv6 Proxy Toggle -->
      <label class="p-3 bg-card-sub border border-border rounded-lg flex items-center justify-between cursor-pointer hover:border-accent transition-colors">
        <div class="space-y-0.5">
          <div class="flex items-center gap-1.5 font-bold text-foreground">
            <Layers class="w-4 h-4 text-accent" />
            <span>{$LL.proxy.routing.ipv6Title()}</span>
          </div>
          <p class="text-[10px] text-muted">{$LL.proxy.routing.ipv6Desc()}</p>
        </div>
        {#if themeStore.useSakugaControls()}
          <SakugaCheckbox bind:checked={settings.ipv6} />
        {:else}
        <input
          type="checkbox"
          bind:checked={settings.ipv6}
          class="w-4 h-4 accent-accent cursor-pointer"
        />
        {/if}
      </label>

      <!-- Cgroup Memory Limit Toggle -->
      <div class="p-3 bg-card-sub border border-border rounded-lg space-y-2">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-1.5 font-bold text-foreground">
            <Cpu class="w-4 h-4 text-accent" />
            <span>{$LL.proxy.routing.cgroupTitle()}</span>
          </div>
          {#if themeStore.useSakugaControls()}
            <SakugaCheckbox bind:checked={settings.cgroup_memcg} />
          {:else}
          <input
            type="checkbox"
            bind:checked={settings.cgroup_memcg}
            class="w-4 h-4 accent-accent cursor-pointer"
          />
          {/if}
        </div>
        {#if settings.cgroup_memcg}
          <div class="flex items-center gap-2 pt-1">
            <Input placeholder="150M" bind:value={settings.memcg_limit} />
            <span class="text-[10px] text-muted shrink-0">{$LL.proxy.routing.maxRam()}</span>
          </div>
        {:else}
          <p class="text-[10px] text-muted">{$LL.proxy.routing.cgroupDesc()}</p>
        {/if}
      </div>

      <!-- QUIC UDP Block Toggle -->
      <label class="p-3 bg-card-sub border border-border rounded-lg flex items-center justify-between cursor-pointer hover:border-accent transition-colors">
        <div class="space-y-0.5">
          <div class="flex items-center gap-1.5 font-bold text-foreground">
            <Shield class="w-4 h-4 text-accent" />
            <span>{$LL.proxy.routing.quicTitle()}</span>
          </div>
          <p class="text-[10px] text-muted">{$LL.proxy.routing.quicDesc()}</p>
        </div>
        {#if themeStore.useSakugaControls()}
          <SakugaCheckbox checked={settings.quic === 'disable'} onchange={(e) => (settings.quic = (e.target as HTMLInputElement).checked ? 'disable' : 'enable')} />
        {:else}
        <input
          type="checkbox"
          checked={settings.quic === 'disable'}
          onchange={(e) => (settings.quic = e.currentTarget.checked ? 'disable' : 'enable')}
          class="w-4 h-4 accent-accent cursor-pointer"
        />
        {/if}
      </label>
    </div>
  </div>
</Card>
