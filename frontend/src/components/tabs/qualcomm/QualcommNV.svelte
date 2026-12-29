<script lang="ts">
  import { onMount } from 'svelte'
  import {
    Database,
    Search,
    RefreshCw,
    Download,
    Upload,
    Key,
  } from '@lucide/svelte'
  import { api } from '../../../api/client'
  import { toastStore } from '../../../stores/toast.svelte'
  import Button from '../../ui/Button.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import QualcommNVItemList from './QualcommNVItemList.svelte'
  import QualcommNVDetailPanel from './QualcommNVDetailPanel.svelte'
  import QualcommNVModals from './QualcommNVModals.svelte'
  import {
    isNvNotAvailableResult,
    type NVBackupStats,
    type NVItem,
    type NVReadResult,
  } from './qualcommNvTypes'

  // ─── State ───────────────────────────────────────────────────────────────────

  let allItems = $state<NVItem[]>([])
  let categories = $state<string[]>([])
  let filteredItems = $state<NVItem[]>([])

  let selectedCategory = $state('all')
  let searchQuery = $state('')
  let isLoading = $state(false)

  // Selected item + read result
  let selectedItem = $state<NVItem | null>(null)
  let readResult = $state<NVReadResult | null>(null)
  let isReading = $state(false)

  // Write modal — use bind:open pattern
  let writeModalOpen = $state(false)
  let writeHex = $state('')
  let isWriting = $state(false)
  let writeError = $state('')

  // Backup modal
  let backupModalOpen = $state(false)
  let backupMode = $state<'catalog' | 'range'>('catalog')
  let backupFilename = $state('/sdcard/nv_backup.json')
  let backupRangeStart = $state(0)
  let backupRangeEnd = $state(1000)
  let isBackingUp = $state(false)
  let backupStats = $state<NVBackupStats | null>(null)

  // Restore modal
  let restoreModalOpen = $state(false)
  let restoreFilename = $state('/sdcard/nv_backup.json')
  let isRestoring = $state(false)
  let restoreStats = $state<NVBackupStats | null>(null)

  // SPC unlock state
  let showSpcModal = $state(false)
  let spcInput = $state('000000')
  let isUnlockingSpc = $state(false)
  let isSpcUnlocked = $state(false)

  // ─── Derived ─────────────────────────────────────────────────────────────────

  // A "not available" result means modem simply doesn't have this NV item —
  // not a real error, just absent. Bad command / rejected = not provisioned.
  const isNotAvailable = $derived(isNvNotAvailableResult(readResult))

  // ─── Lifecycle ────────────────────────────────────────────────────────────────

  onMount(async () => {
    try {
      const st = await api.get<{ ok: boolean; status?: { unlocked_spc: boolean } }>('/api/efs/status')
      if (st?.status?.unlocked_spc) {
        isSpcUnlocked = true
      }
    } catch {}
    await loadCatalog()
  })

  // ─── Catalog ─────────────────────────────────────────────────────────────────

  async function loadCatalog() {
    try {
      isLoading = true
      const res = await api.get<{ items: NVItem[]; categories: string[] }>('/api/efs/nv/items')
      if (res) {
        allItems = res.items
        categories = res.categories
        applyFilter()
      }
    } catch {
      toastStore.error($LL.qualcomm.nv.loadFailed())
    } finally {
      isLoading = false
    }
  }

  function applyFilter() {
    let items = allItems
    if (selectedCategory !== 'all') {
      items = items.filter((i) => i.category === selectedCategory)
    }
    if (searchQuery.trim() !== '') {
      const q = searchQuery.toLowerCase()
      items = items.filter(
        (i) =>
          i.name.toLowerCase().includes(q) ||
          i.description.toLowerCase().includes(q) ||
          String(i.id).includes(q),
      )
    }
    filteredItems = items.slice().sort((a, b) => a.id - b.id)
  }

  $effect(() => {
    selectedCategory
    searchQuery
    applyFilter()
  })

  // ─── Read ─────────────────────────────────────────────────────────────────────

  async function readItem(item: NVItem) {
    selectedItem = item
    readResult = null
    writeError = ''
    writeHex = ''
    try {
      isReading = true
      const res = await api.post<{ ok: boolean; result: NVReadResult; error?: string }>(
        '/api/efs/nv/read',
        { id: item.id, index: 0 },
      )
      if (res?.result) {
        readResult = res.result
        if (res.result.success) {
          writeHex = res.result.data_hex
        }
      } else if (res && !res.ok) {
        readResult = {
          id: item.id, name: item.name, category: item.category,
          index: 0, data_hex: '', formatted: '', data_type: item.data_type,
          size: 0, success: false, error: res.error ?? $LL.qualcomm.nv.unknownError(),
        }
      }
    } catch (e: any) {
      readResult = {
        id: item.id, name: item.name, category: item.category,
        index: 0, data_hex: '', formatted: '', data_type: item.data_type,
        size: 0, success: false, error: e?.message ?? $LL.qualcomm.nv.requestFailed(),
      }
    } finally {
      isReading = false
    }
  }

  // ─── Write ───────────────────────────────────────────────────────────────────

  async function submitSpcUnlock() {
    try {
      isUnlockingSpc = true
      const res = await api.post<{ ok: boolean; unlocked: boolean; error?: string }>('/api/efs/spc', {
        spc: spcInput.trim(),
      })
      if (res?.ok && res.unlocked) {
        isSpcUnlocked = true
        toastStore.success($LL.qualcomm.efs.spcAccepted())
        showSpcModal = false
      } else {
        toastStore.error(res?.error || $LL.qualcomm.efs.spcRejected())
      }
    } catch (err: any) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.spcFailed())
    } finally {
      isUnlockingSpc = false
    }
  }

  function openWriteModal() {
    writeError = ''
    if (!writeHex && readResult?.data_hex) {
      writeHex = readResult.data_hex
    }
    writeModalOpen = true
  }

  async function writeItem() {
    if (!selectedItem) return
    writeError = ''
    try {
      isWriting = true
      const res = await api.post<{ ok: boolean; error?: string }>('/api/efs/nv/write', {
        id: selectedItem.id,
        index: 0,
        data_hex: writeHex.replace(/\s/g, ''),
      })
      if (res?.ok) {
        toastStore.success($LL.qualcomm.nv.written({ id: selectedItem.id, name: selectedItem.name }))
        writeModalOpen = false
        await readItem(selectedItem)
      } else {
        writeError = res?.error ?? $LL.qualcomm.nv.writeFailed()
      }
    } catch (e: any) {
      writeError = e?.message ?? $LL.qualcomm.nv.diagWriteError()
    } finally {
      isWriting = false
    }
  }

  // ─── Backup ──────────────────────────────────────────────────────────────────

  async function runBackup() {
    backupStats = null
    try {
      isBackingUp = true
      const body: Record<string, unknown> = { filename: backupFilename }
      if (backupMode === 'range') {
        body.start_id = backupRangeStart
        body.end_id = backupRangeEnd
      }
      const res = await api.post<{ ok: boolean; stats: NVBackupStats; error?: string }>(
        '/api/efs/nv/backup', body,
      )
      if (res?.ok) {
        backupStats = res.stats
        toastStore.success($LL.qualcomm.nv.backupToast({ success: res.stats.success, failed: res.stats.failed }))
      } else {
        toastStore.error(res?.error ?? $LL.qualcomm.nv.backupFailed())
      }
    } catch (e: any) {
      toastStore.error(e?.message ?? $LL.qualcomm.nv.backupError())
    } finally {
      isBackingUp = false
    }
  }

  // ─── Restore ─────────────────────────────────────────────────────────────────

  async function runRestore() {
    restoreStats = null
    try {
      isRestoring = true
      const res = await api.post<{ ok: boolean; stats: NVBackupStats; error?: string }>(
        '/api/efs/nv/restore', { filename: restoreFilename },
      )
      if (res?.ok) {
        restoreStats = res.stats
        toastStore.success($LL.qualcomm.nv.restoreToast({ success: res.stats.success, failed: res.stats.failed }))
      } else {
        toastStore.error(res?.error ?? $LL.qualcomm.nv.restoreFailed())
      }
    } catch (e: any) {
      toastStore.error(e?.message ?? $LL.qualcomm.nv.restoreError())
    } finally {
      isRestoring = false
    }
  }

  // ─── Helpers ─────────────────────────────────────────────────────────────────

  function copyToClipboard(text: string) {
    navigator.clipboard.writeText(text).then(() => toastStore.success($LL.qualcomm.nv.copied()))
  }
</script>

<!-- ─────────────────────────────────────────────────────────────────────────── -->
<!-- NV MANAGER UI                                                              -->
<!-- ─────────────────────────────────────────────────────────────────────────── -->

<div class="space-y-4 font-mono">

  <!-- Header bar -->
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
    <div class="flex items-center gap-2">
      <Database class="w-4 h-4 text-accent" />
      <span class="text-sm font-black uppercase tracking-wider text-foreground">{$LL.qualcomm.nv.title()}</span>
      <span class="text-[10px] text-muted font-normal">
        {$LL.qualcomm.nv.itemCount({ filtered: filteredItems.length, total: allItems.length })}
      </span>
    </div>
    <div class="flex items-center gap-2">
      <Button variant="ghost" size="sm" onclick={() => { showSpcModal = true }}>
        <Key class="w-3.5 h-3.5 mr-1 {isSpcUnlocked ? 'text-emerald-400' : 'text-muted'}" />
        <span>{isSpcUnlocked ? $LL.qualcomm.efs.spcUnlocked() : $LL.qualcomm.efs.unlockSpc()}</span>
      </Button>
      <Button variant="ghost" size="sm" onclick={() => { backupModalOpen = true }}>
        <Download class="w-3.5 h-3.5 mr-1" />{$LL.qualcomm.nv.backup()}
      </Button>
      <Button variant="ghost" size="sm" onclick={() => { restoreModalOpen = true }}>
        <Upload class="w-3.5 h-3.5 mr-1" />{$LL.qualcomm.nv.restore()}
      </Button>
      <Button variant="secondary" size="sm" disabled={isLoading} onclick={loadCatalog}>
        <RefreshCw class="w-3.5 h-3.5 {isLoading ? 'animate-spin' : ''}" />
      </Button>
    </div>
  </div>

  <!-- Filter bar -->
  <div class="flex flex-col sm:flex-row gap-2">
    <div class="flex items-center gap-1 flex-wrap">
      <button
        class="px-2.5 py-1 text-[10px] font-bold uppercase rounded border-2 transition-all
               {selectedCategory === 'all'
                 ? 'border-accent bg-accent/15 text-accent'
                 : 'border-border text-muted hover:text-foreground hover:border-border/80'}"
        onclick={() => { selectedCategory = 'all' }}
      >{$LL.common.all()}</button>
      {#each categories as cat}
        <button
          class="px-2.5 py-1 text-[10px] font-bold uppercase rounded border-2 transition-all
                 {selectedCategory === cat
                   ? 'border-accent bg-accent/15 text-accent'
                   : 'border-border text-muted hover:text-foreground'}"
          onclick={() => { selectedCategory = cat }}
        >{cat}</button>
      {/each}
    </div>
    <div class="relative flex-1 min-w-[180px]">
      <Search class="absolute left-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-muted pointer-events-none" />
      <input
        type="text"
        placeholder={$LL.qualcomm.nv.searchPlaceholder()}
        bind:value={searchQuery}
        class="w-full pl-8 pr-3 py-1.5 text-xs bg-card border-2 border-border rounded
               text-foreground placeholder:text-muted focus:outline-none focus:border-accent transition-colors"
      />
    </div>
  </div>

  <!-- Main split: item list | detail panel -->
  <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
    <QualcommNVItemList
      {filteredItems}
      {selectedItem}
      {isLoading}
      onSelectItem={readItem}
    />

    <QualcommNVDetailPanel
      {selectedItem}
      {readResult}
      {isReading}
      {isNotAvailable}
      onReadItem={readItem}
      onOpenWriteModal={openWriteModal}
      onCopy={copyToClipboard}
    />
  </div>
</div>

<QualcommNVModals
  {selectedItem}
  allItemsCount={allItems.length}
  bind:writeModalOpen
  bind:writeHex
  {isWriting}
  bind:writeError
  onWriteItem={writeItem}
  bind:backupModalOpen
  bind:backupMode
  bind:backupFilename
  bind:backupRangeStart
  bind:backupRangeEnd
  {isBackingUp}
  bind:backupStats
  onRunBackup={runBackup}
  bind:restoreModalOpen
  bind:restoreFilename
  {isRestoring}
  bind:restoreStats
  onRunRestore={runRestore}
  bind:showSpcModal
  bind:spcInput
  {isUnlockingSpc}
  onSubmitSpcUnlock={submitSpcUnlock}
/>
