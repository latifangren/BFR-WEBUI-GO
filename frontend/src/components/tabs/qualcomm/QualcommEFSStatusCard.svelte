<script lang="ts">
  import {
    Database,
    Download,
    RefreshCw,
    Lock,
    Unlock,
    Key,
    RotateCcw,
    Radio,
  } from '@lucide/svelte'
  import Card from '../../ui/Card.svelte'
  import Button from '../../ui/Button.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import { formatEfsBytes, type EfsStatus } from './qualcommEfsTypes'

  interface Props {
    status: EfsStatus
    isLoading: boolean
    isConnecting: boolean
    onToggleReadOnly: () => void
    onOpenSpc: () => void
    onOpenNv: () => void
    onOpenCa: () => void
    onDownloadBackup: () => void
    onOpenSsr: () => void
    onConnect: () => void
  }

  let {
    status,
    isLoading,
    isConnecting,
    onToggleReadOnly,
    onOpenSpc,
    onOpenNv,
    onOpenCa,
    onDownloadBackup,
    onOpenSsr,
    onConnect,
  }: Props = $props()
</script>

<!-- STATUS & TOOLBAR HEADER -->
<Card tone="ice" title={$LL.qualcomm.efs.title()} subtitle={$LL.qualcomm.efs.subtitle()}>
  {#snippet action()}
    <div class="flex items-center gap-1.5 flex-wrap">
      <Button
        variant={status.readonly ? 'outline' : 'danger'}
        size="sm"
        onclick={onToggleReadOnly}
      >
        {#if status.readonly}
          <Lock class="w-3.5 h-3.5 mr-1 text-amber-400" />
          <span>{$LL.qualcomm.efs.readOnly()}</span>
        {:else}
          <Unlock class="w-3.5 h-3.5 mr-1 text-red-400 animate-pulse" />
          <span>{$LL.qualcomm.efs.writeAllowed()}</span>
        {/if}
      </Button>

      <Button
        variant="outline"
        size="sm"
        onclick={onOpenSpc}
      >
        <Key class="w-3.5 h-3.5 mr-1 {status.unlocked_spc ? 'text-emerald-400' : 'text-muted'}" />
        <span>{status.unlocked_spc ? $LL.qualcomm.efs.spcUnlocked() : $LL.qualcomm.efs.unlockSpc()}</span>
      </Button>

      <Button
        variant="outline"
        size="sm"
        onclick={onOpenNv}
      >
        <Database class="w-3.5 h-3.5 mr-1 text-cyan-400" />
        <span>{$LL.qualcomm.efs.nvInspector()}</span>
      </Button>

      <Button
        variant="outline"
        size="sm"
        onclick={onOpenCa}
      >
        <Radio class="w-3.5 h-3.5 mr-1 text-emerald-400" />
        <span>{$LL.qualcomm.efs.caVisualizer()}</span>
      </Button>

      <Button
        variant="outline"
        size="sm"
        disabled={isLoading}
        onclick={onDownloadBackup}
      >
        <Download class="w-3.5 h-3.5 mr-1 text-accent" />
        <span>{$LL.qualcomm.efs.dumpTar()}</span>
      </Button>

      <Button
        variant="secondary"
        size="sm"
        disabled={status.readonly}
        onclick={onOpenSsr}
      >
        <RotateCcw class="w-3.5 h-3.5 mr-1 text-amber-400" />
        <span>{$LL.qualcomm.efs.restartModem()}</span>
      </Button>

      <Button
        variant="primary"
        size="sm"
        disabled={isLoading || isConnecting}
        onclick={onConnect}
      >
        <RefreshCw class="w-3.5 h-3.5 mr-1 text-accent-text {isLoading || isConnecting ? 'animate-spin' : ''}" />
        <span>{status.connected ? $LL.common.refresh() : $LL.qualcomm.efs.connect()}</span>
      </Button>
    </div>
  {/snippet}

  <!-- METRICS STRIP -->
  <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5 pt-1 text-xs">
    <div class="p-2 bg-card-sub border border-border rounded flex flex-col justify-between">
      <span class="text-[10px] text-muted uppercase font-bold">{$LL.qualcomm.efs.diagBus()}</span>
      <div class="flex items-center gap-1.5 mt-1">
        <span class="w-2 h-2 rounded-full {status.connected ? 'bg-emerald-400 animate-pulse' : 'bg-red-400'}"></span>
        <span class="font-bold text-foreground truncate">{status.transport || 'QRTR Svc 4097'}</span>
      </div>
    </div>

    <div class="p-2 bg-card-sub border border-border rounded flex flex-col justify-between">
      <span class="text-[10px] text-muted uppercase font-bold">{$LL.qualcomm.efs.subsysProtocol()}</span>
      <span class="font-bold text-cyan-400 mt-1">
        {status.subsys === 0x13 ? '0x13 (Standard)' : status.subsys === 0x3E ? '0x3E (Alternate)' : 'Auto-Detected'}
      </span>
    </div>

    <div class="p-2 bg-card-sub border border-border rounded flex flex-col justify-between">
      <span class="text-[10px] text-muted uppercase font-bold">{$LL.qualcomm.efs.writeSafety()}</span>
      <span class="font-bold {status.readonly ? 'text-amber-400' : 'text-red-400'} mt-1">
        {status.readonly ? $LL.qualcomm.efs.protectedRo() : $LL.qualcomm.efs.unlockedRaw()}
      </span>
    </div>

    <div class="p-2 bg-card-sub border border-border rounded flex flex-col justify-between">
      <span class="text-[10px] text-muted uppercase font-bold">{$LL.qualcomm.efs.storageCapacity()}</span>
      {#if status.statfs}
        <div class="flex items-center justify-between gap-1 mt-1">
          <span class="font-bold text-foreground">
            {$LL.qualcomm.efs.freeBytes({ size: formatEfsBytes(status.statfs.free_bytes) })}
          </span>
          <span class="text-[10px] text-muted">
            {$LL.qualcomm.efs.usedPercent({ percent: status.statfs.used_percent })}
          </span>
        </div>
      {:else}
        <span class="font-bold text-muted mt-1">{$LL.qualcomm.efs.readyOnQuery()}</span>
      {/if}
    </div>
  </div>
</Card>
