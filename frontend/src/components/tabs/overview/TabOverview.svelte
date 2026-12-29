<script lang="ts">
  import { sysinfoStore } from '../../../stores/sysinfo.svelte'
  import NoticeBanner from '../../common/NoticeBanner.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import OverviewGauges from './OverviewGauges.svelte'
  import OverviewShortcuts from './OverviewShortcuts.svelte'
  import OverviewQuickActions from './OverviewQuickActions.svelte'
  import OverviewDeviceSpecs from './OverviewDeviceSpecs.svelte'
  import OverviewCpuModal from './OverviewCpuModal.svelte'
  import OverviewBatteryModal from './OverviewBatteryModal.svelte'
  import OverviewNetworkModal from './OverviewNetworkModal.svelte'

  // Telemetry Modals State
  let showCpuModal = $state(false)
  let showBatteryModal = $state(false)
  let showNetworkModal = $state(false)

  let stats = $derived(sysinfoStore.stats)
</script>

<div class="space-y-4 sm:space-y-6">
  <OverviewGauges
    {stats}
    cpuHistory={sysinfoStore.cpuHistory}
    ramHistory={sysinfoStore.ramHistory}
    onOpenBattery={() => (showBatteryModal = true)}
  />

  <OverviewShortcuts />

  <OverviewQuickActions
    {stats}
    onOpenNetwork={() => (showNetworkModal = true)}
  />

  <OverviewDeviceSpecs {stats} />

  <!-- System Notice Banner -->
  <NoticeBanner
    title={$LL.overview.notice.title()}
    message={$LL.overview.notice.message({ model: stats?.model || $LL.overview.device.modelFallback(), kernel: stats?.kernel || 'Kernel' })}
    icon="bulb"
  />
</div>

<OverviewCpuModal bind:open={showCpuModal} {stats} />
<OverviewBatteryModal bind:open={showBatteryModal} {stats} />
<OverviewNetworkModal bind:open={showNetworkModal} {stats} />
