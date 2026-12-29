<script lang="ts">
  import {
    RefreshCw,
    Download,
    Upload,
    Save,
    AlertTriangle,
    Check,
    X,
  } from '@lucide/svelte'
  import Button from '../../ui/Button.svelte'
  import Modal from '../../ui/Modal.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { NVBackupStats, NVItem } from './qualcommNvTypes'

  interface Props {
    selectedItem: NVItem | null
    allItemsCount: number

    writeModalOpen: boolean
    writeHex: string
    isWriting: boolean
    writeError: string
    onWriteItem: () => Promise<void> | void

    backupModalOpen: boolean
    backupMode: 'catalog' | 'range'
    backupFilename: string
    backupRangeStart: number
    backupRangeEnd: number
    isBackingUp: boolean
    backupStats: NVBackupStats | null
    onRunBackup: () => Promise<void> | void

    restoreModalOpen: boolean
    restoreFilename: string
    isRestoring: boolean
    restoreStats: NVBackupStats | null
    onRunRestore: () => Promise<void> | void

    showSpcModal: boolean
    spcInput: string
    isUnlockingSpc: boolean
    onSubmitSpcUnlock: () => Promise<void> | void
  }

  let {
    selectedItem,
    allItemsCount,

    writeModalOpen = $bindable(false),
    writeHex = $bindable(''),
    isWriting = false,
    writeError = $bindable(''),
    onWriteItem,

    backupModalOpen = $bindable(false),
    backupMode = $bindable('catalog'),
    backupFilename = $bindable('/sdcard/nv_backup.json'),
    backupRangeStart = $bindable(0),
    backupRangeEnd = $bindable(1000),
    isBackingUp = false,
    backupStats = $bindable(null),
    onRunBackup,

    restoreModalOpen = $bindable(false),
    restoreFilename = $bindable('/sdcard/nv_backup.json'),
    isRestoring = false,
    restoreStats = $bindable(null),
    onRunRestore,

    showSpcModal = $bindable(false),
    spcInput = $bindable('000000'),
    isUnlockingSpc = false,
    onSubmitSpcUnlock,
  }: Props = $props()
</script>

<!-- ─────────────────────────────────────────────────────────────────────────── -->
<!-- WRITE MODAL — bind:open pattern                                             -->
<!-- ─────────────────────────────────────────────────────────────────────────── -->

<Modal title={$LL.qualcomm.nv.writeTitle({ id: selectedItem?.id ?? 0, name: selectedItem?.name ?? '' })} bind:open={writeModalOpen}
  onclose={() => { writeError = '' }}>
  <div class="space-y-4 text-xs font-mono">
    <div class="p-3 bg-amber-500/10 border border-amber-500/30 rounded flex items-start gap-2 text-amber-400">
      <AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
      <p>{$LL.qualcomm.nv.writeWarning()}</p>
    </div>

    <div class="space-y-1">
      <span class="text-[10px] text-muted uppercase font-bold block">
        {$LL.qualcomm.nv.hexData({ size: selectedItem?.size ?? 0 })}
      </span>
      <input
        type="text"
        bind:value={writeHex}
        placeholder={$LL.qualcomm.nv.hexPlaceholder()}
        class="w-full px-3 py-2 text-xs font-mono bg-card border-2 border-border rounded
               text-foreground placeholder:text-muted focus:outline-none focus:border-accent transition-colors"
      />
      <p class="text-[10px] text-muted">
        {$LL.qualcomm.nv.bytesEntered({ entered: Math.floor(writeHex.replace(/\s/g, '').length / 2), total: selectedItem?.size ?? 0 })}
      </p>
    </div>

    {#if writeError}
      <p class="text-red-400 text-[11px] flex items-center gap-1">
        <X class="w-3.5 h-3.5 shrink-0" />{writeError}
      </p>
    {/if}

    <div class="flex gap-2 pt-1">
      <Button variant="secondary" size="sm" class="flex-1" onclick={() => { writeModalOpen = false }}>
        {$LL.common.cancel()}
      </Button>
      <Button
        variant="primary"
        size="sm"
        class="flex-1"
        disabled={isWriting || writeHex.replace(/\s/g, '').length < 2}
        onclick={onWriteItem}
      >
        {#if isWriting}
          <RefreshCw class="w-3.5 h-3.5 animate-spin mr-1" />
        {:else}
          <Save class="w-3.5 h-3.5 mr-1" />
        {/if}
        {$LL.qualcomm.nv.writeToModem()}
      </Button>
    </div>
  </div>
</Modal>

<!-- ─────────────────────────────────────────────────────────────────────────── -->
<!-- BACKUP MODAL                                                                -->
<!-- ─────────────────────────────────────────────────────────────────────────── -->

<Modal title={$LL.qualcomm.nv.backupTitle()} bind:open={backupModalOpen} onclose={() => { backupStats = null }}>
  <div class="space-y-4 text-xs font-mono">
    <div class="flex gap-1">
      {#each [{ key: 'catalog', label: 'Catalog Items' }, { key: 'range', label: 'ID Range' }] as mode}
        <button
          class="flex-1 py-1.5 text-[11px] font-bold rounded border-2 transition-all
                 {backupMode === mode.key
                   ? 'border-accent bg-accent/15 text-accent'
                   : 'border-border text-muted hover:text-foreground'}"
          onclick={() => { backupMode = mode.key as 'catalog' | 'range' }}
        >{mode.key === 'catalog' ? $LL.qualcomm.nv.catalogItems() : $LL.qualcomm.nv.idRange()}</button>
      {/each}
    </div>

    {#if backupMode === 'range'}
      <div class="grid grid-cols-2 gap-2">
        <div class="space-y-1">
          <span class="text-[10px] text-muted uppercase font-bold block">{$LL.qualcomm.nv.startId()}</span>
          <input type="number" bind:value={backupRangeStart} min="0" max="65535"
            class="w-full px-3 py-1.5 text-xs bg-card border-2 border-border rounded
                   text-foreground focus:outline-none focus:border-accent transition-colors" />
        </div>
        <div class="space-y-1">
          <span class="text-[10px] text-muted uppercase font-bold block">{$LL.qualcomm.nv.endId()}</span>
          <input type="number" bind:value={backupRangeEnd} min="0" max="65535"
            class="w-full px-3 py-1.5 text-xs bg-card border-2 border-border rounded
                   text-foreground focus:outline-none focus:border-accent transition-colors" />
        </div>
      </div>
      <p class="text-[10px] text-muted">
        {$LL.qualcomm.nv.rangeEstimate({ count: backupRangeEnd - backupRangeStart + 1, seconds: Math.ceil((backupRangeEnd - backupRangeStart + 1) * 0.25) })}
      </p>
    {:else}
      <p class="text-[10px] text-muted">{$LL.qualcomm.nv.backupAll({ count: allItemsCount })}</p>
    {/if}

    <div class="space-y-1">
      <span class="text-[10px] text-muted uppercase font-bold block">{$LL.qualcomm.nv.outputPath()}</span>
      <input type="text" bind:value={backupFilename} placeholder="/sdcard/nv_backup.json"
        class="w-full px-3 py-1.5 text-xs font-mono bg-card border-2 border-border rounded
               text-foreground placeholder:text-muted focus:outline-none focus:border-accent transition-colors" />
    </div>

    {#if backupStats}
      <div class="p-3 bg-card border-2 border-border rounded space-y-2">
        <p class="text-[10px] uppercase font-bold text-muted">{$LL.qualcomm.nv.result()}</p>
        <div class="grid grid-cols-3 gap-2 text-center">
          <div>
            <p class="text-lg font-black text-emerald-400">{backupStats.success}</p>
            <p class="text-[9px] text-muted uppercase">{$LL.qualcomm.nv.statOk()}</p>
          </div>
          <div>
            <p class="text-lg font-black text-red-400">{backupStats.failed}</p>
            <p class="text-[9px] text-muted uppercase">{$LL.qualcomm.nv.statFailed()}</p>
          </div>
          <div>
            <p class="text-lg font-black text-amber-400">{backupStats.skipped}</p>
            <p class="text-[9px] text-muted uppercase">{$LL.qualcomm.nv.statSkipped()}</p>
          </div>
        </div>
        {#if !backupStats.error}
          <p class="text-emerald-400 text-[10px] flex items-center gap-1">
            <Check class="w-3 h-3" /> {$LL.qualcomm.nv.savedTo({ path: backupFilename })}
          </p>
        {:else}
          <p class="text-red-400 text-[10px]">{backupStats.error}</p>
        {/if}
      </div>
    {/if}

    <div class="flex gap-2 pt-1">
      <Button variant="secondary" size="sm" class="flex-1" onclick={() => { backupModalOpen = false; backupStats = null }}>{$LL.common.close()}</Button>
      <Button variant="primary" size="sm" class="flex-1" disabled={isBackingUp} onclick={onRunBackup}>
        {#if isBackingUp}
          <RefreshCw class="w-3.5 h-3.5 animate-spin mr-1" />{$LL.qualcomm.nv.backingUp()}
        {:else}
          <Download class="w-3.5 h-3.5 mr-1" />{$LL.qualcomm.nv.startBackup()}
        {/if}
      </Button>
    </div>
  </div>
</Modal>

<!-- ─────────────────────────────────────────────────────────────────────────── -->
<!-- RESTORE MODAL                                                               -->
<!-- ─────────────────────────────────────────────────────────────────────────── -->

<Modal title={$LL.qualcomm.nv.restoreTitle()} bind:open={restoreModalOpen} onclose={() => { restoreStats = null }}>
  <div class="space-y-4 text-xs font-mono">
    <div class="p-3 bg-red-500/10 border border-red-500/30 rounded flex items-start gap-2 text-red-400">
      <AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
      <p>{$LL.qualcomm.nv.restoreWarning()}</p>
    </div>

    <div class="space-y-1">
      <span class="text-[10px] text-muted uppercase font-bold block">{$LL.qualcomm.nv.restorePath()}</span>
      <input type="text" bind:value={restoreFilename} placeholder="/sdcard/nv_backup.json"
        class="w-full px-3 py-1.5 text-xs font-mono bg-card border-2 border-border rounded
               text-foreground placeholder:text-muted focus:outline-none focus:border-accent transition-colors" />
    </div>

    {#if restoreStats}
      <div class="p-3 bg-card border-2 border-border rounded space-y-2">
        <p class="text-[10px] uppercase font-bold text-muted">{$LL.qualcomm.nv.result()}</p>
        <div class="grid grid-cols-2 gap-2 text-center">
          <div>
            <p class="text-lg font-black text-emerald-400">{restoreStats.success}</p>
            <p class="text-[9px] text-muted uppercase">{$LL.qualcomm.nv.statRestored()}</p>
          </div>
          <div>
            <p class="text-lg font-black text-red-400">{restoreStats.failed}</p>
            <p class="text-[9px] text-muted uppercase">{$LL.qualcomm.nv.statFailed()}</p>
          </div>
        </div>
        {#if !restoreStats.error}
          <p class="text-emerald-400 text-[10px] flex items-center gap-1">
            <Check class="w-3 h-3" /> {$LL.qualcomm.nv.restoreComplete()}
          </p>
        {:else}
          <p class="text-red-400 text-[10px]">{restoreStats.error}</p>
        {/if}
      </div>
    {/if}

    <div class="flex gap-2 pt-1">
      <Button variant="secondary" size="sm" class="flex-1" onclick={() => { restoreModalOpen = false; restoreStats = null }}>{$LL.common.close()}</Button>
      <Button variant="danger" size="sm" class="flex-1" disabled={isRestoring} onclick={onRunRestore}>
        {#if isRestoring}
          <RefreshCw class="w-3.5 h-3.5 animate-spin mr-1" />{$LL.qualcomm.nv.restoring()}
        {:else}
          <Upload class="w-3.5 h-3.5 mr-1" />{$LL.qualcomm.nv.restoreNow()}
        {/if}
      </Button>
    </div>
  </div>
</Modal>

<!-- ─────────────────────────────────────────────────────────────────────────── -->
<!-- SPC UNLOCK MODAL                                                             -->
<!-- ─────────────────────────────────────────────────────────────────────────── -->

<Modal title={$LL.qualcomm.efsModals.spcTitle()} bind:open={showSpcModal} size="sm">
  <div class="space-y-3 font-mono text-xs">
    <p class="text-muted text-[11px]">
      {$LL.qualcomm.nv.spcBodyA()} <code>000000</code>{$LL.qualcomm.nv.spcBodyB()}
    </p>

    <div>
      <label class="block text-[10px] text-muted uppercase font-bold mb-1">
        <span>{$LL.qualcomm.efsModals.spcLabel()}</span>
        <input
          type="text"
          maxlength="6"
          bind:value={spcInput}
          class="w-full bg-card border-2 border-border rounded px-3 py-2 font-mono text-sm tracking-widest text-center text-foreground focus:outline-none focus:border-accent transition-colors"
          placeholder="000000"
        />
      </label>
    </div>

    <div class="flex gap-2 pt-2">
      <Button variant="secondary" size="sm" class="flex-1" onclick={() => (showSpcModal = false)}>{$LL.common.cancel()}</Button>
      <Button variant="primary" size="sm" class="flex-1" disabled={isUnlockingSpc} onclick={onSubmitSpcUnlock}>
        <span>{isUnlockingSpc ? $LL.qualcomm.efsModals.verifying() : $LL.qualcomm.efs.unlockSpc()}</span>
      </Button>
    </div>
  </div>
</Modal>
