<script lang="ts">
  import { onMount } from 'svelte'
  import { api } from '../../../api/client'
  import { toastStore } from '../../../stores/toast.svelte'
  import EfsEditorModal from './EfsEditorModal.svelte'
  import EfsModals from './EfsModals.svelte'
  import QualcommEFSStatusCard from './QualcommEFSStatusCard.svelte'
  import QualcommEFSTable from './QualcommEFSTable.svelte'
  import {
    formatEfsBytes,
    SAMPLE_CARRIER_POLICY,
    type CarrierPolicyParseResult,
    type EfsEntry,
    type EfsStatus,
    type FileContent,
    type NVItemResult,
  } from './qualcommEfsTypes'
  import { LL } from '../../../i18n/i18n-svelte'

  let status = $state<EfsStatus>({
    connected: false,
    is_qualcomm: false,
    readonly: true,
    transport: '',
    subsys: 0,
    unlocked_spc: false,
  })

  let currentPath = $state<string>('/')
  let entries = $state<EfsEntry[]>([])
  let isLoading = $state(false)
  let isConnecting = $state(false)
  let searchQuery = $state('')

  // Editor Modal States
  let showEditorModal = $state(false)
  let activeFile = $state<FileContent | null>(null)
  let editorMode = $state<'text' | 'hex' | 'ca'>('text')
  let editorTextContent = $state('')
  let isSavingFile = $state(false)

  // Carrier Policy Visualizer Filters
  let caSearchBand = $state('')
  let caMimoFilter = $state<'all' | '4x4' | '2x2'>('all')
  let caUlFilter = $state(false)

  let filteredCaCombos = $derived.by(() => {
    if (!activeFile?.carrier_policy?.combos) return []
    let list = activeFile.carrier_policy.combos

    if (caSearchBand.trim()) {
      const q = caSearchBand.trim().toLowerCase().replace(/^b/, '')
      list = list.filter((c) =>
        c.components.some((comp) => comp.band.toString() === q || comp.band.toString().includes(q))
      )
    }

    if (caMimoFilter === '4x4') {
      list = list.filter((c) => c.components.some((comp) => comp.dl_mimo.includes('4')))
    } else if (caMimoFilter === '2x2') {
      list = list.filter((c) => c.components.every((comp) => !comp.dl_mimo.includes('4')))
    }

    if (caUlFilter) {
      list = list.filter((c) => c.components.some((comp) => comp.ul_class && comp.ul_class !== 'None'))
    }

    return list
  })

  // Standalone CA Combos Parser Modal States
  let showCaModal = $state(false)
  let caInputContent = $state('')
  let isParsingCa = $state(false)

  async function parseCustomCarrierPolicy() {
    if (!caInputContent.trim()) {
      toastStore.warning($LL.qualcomm.efs.enterInput())
      return
    }
    try {
      isParsingCa = true
      const res = await api.post<{ ok: boolean; result: CarrierPolicyParseResult; error?: string }>(
        '/api/efs/carrier-policy/parse',
        { content: caInputContent }
      )
      if (res && res.ok && res.result && res.result.total_combos > 0) {
        activeFile = {
          path: 'Custom Carrier Policy / Combo Input',
          size: caInputContent.length,
          is_binary: false,
          carrier_policy: res.result,
        }
        editorMode = 'ca'
        caSearchBand = ''
        caMimoFilter = 'all'
        caUlFilter = false
        showCaModal = false
        showEditorModal = true
        toastStore.success($LL.qualcomm.efs.parsed({ count: res.result.total_combos }))
      } else {
        toastStore.error(res?.error || $LL.qualcomm.efs.noCombos())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.parseFailed())
    } finally {
      isParsingCa = false
    }
  }

  function loadSampleCarrierPolicy() {
    caInputContent = SAMPLE_CARRIER_POLICY
  }

  // SPC Unlock Modal States
  let showSpcModal = $state(false)
  let spcInput = $state('000000')
  let isUnlockingSpc = $state(false)

  // NV Inspector Modal States
  let showNvModal = $state(false)
  let nvItemInput = $state<number>(550)
  let nvIndexInput = $state<number>(-1)
  let nvHexInput = $state('')
  let nvResult = $state<NVItemResult | null>(null)
  let isLoadingNv = $state(false)
  let isWritingNv = $state(false)

  // SSR Modal
  let showSsrModal = $state(false)
  let isRestartingModem = $state(false)

  // Read-Only Warning Modal
  let showUnlockWarningModal = $state(false)

  // Create Dir Modal
  let showMkdirModal = $state(false)
  let newDirName = $state('')
  let isCreatingDir = $state(false)

  // Delete Modal
  let showDeleteModal = $state(false)
  let entryToDelete = $state<EfsEntry | null>(null)
  let isDeleting = $state(false)

  onMount(async () => {
    await fetchStatus()
    if (status.is_qualcomm) {
      await loadDirectory('/')
    }
  })

  async function fetchStatus() {
    try {
      isLoading = true
      const res = await api.get<EfsStatus>('/api/efs/status')
      if (res) {
        status = res
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.statusFailed())
    } finally {
      isLoading = false
    }
  }

  async function connectEfs() {
    try {
      isConnecting = true
      const res = await api.post<{ ok: boolean; status: EfsStatus; error?: string }>('/api/efs/connect', {})
      if (res && res.ok) {
        status = res.status
        toastStore.success($LL.qualcomm.efs.connected())
        await loadDirectory(currentPath)
      } else {
        toastStore.error(res?.error || $LL.qualcomm.efs.connectFailed())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.connectionFailed())
    } finally {
      isConnecting = false
    }
  }

  async function loadDirectory(dirPath: string) {
    try {
      isLoading = true
      const res = await api.get<{ ok: boolean; path: string; entries: EfsEntry[]; error?: string }>(
        `/api/efs/list?path=${encodeURIComponent(dirPath)}`
      )
      if (res && res.ok) {
        currentPath = res.path
        entries = res.entries || []
        searchQuery = ''
      } else {
        toastStore.error(res?.error || $LL.qualcomm.efs.listFailed({ path: dirPath }))
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.listError())
    } finally {
      isLoading = false
    }
  }

  function navigateTo(pathSegment: string) {
    if (pathSegment === '/') {
      loadDirectory('/')
      return
    }
    const clean = pathSegment.startsWith('/') ? pathSegment : `/${pathSegment}`
    loadDirectory(clean)
  }

  function handleEntryClick(entry: EfsEntry) {
    if (entry.type === 'dir') {
      loadDirectory(entry.path)
    } else {
      openFile(entry.path)
    }
  }

  async function openFile(filePath: string) {
    try {
      isLoading = true
      const res = await api.get<FileContent & { ok: boolean; error?: string }>(
        `/api/efs/read?path=${encodeURIComponent(filePath)}`
      )
      if (res && res.ok) {
        activeFile = res
        editorTextContent = res.text_content || ''
        if (res.carrier_policy && res.carrier_policy.total_combos > 0) {
          editorMode = 'ca'
          caSearchBand = ''
          caMimoFilter = 'all'
          caUlFilter = false
        } else {
          editorMode = res.is_binary ? 'hex' : 'text'
        }
        showEditorModal = true
      } else {
        toastStore.error(res?.error || $LL.qualcomm.efs.openFailed())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.readFailed())
    } finally {
      isLoading = false
    }
  }

  function copySingleCombo(str: string) {
    if (!str) return
    navigator.clipboard.writeText(str)
    toastStore.success($LL.qualcomm.efs.comboCopied())
  }

  function copyAllCombos() {
    if (!activeFile?.carrier_policy?.combos) return
    const rawList = filteredCaCombos.map((c) => c.raw_combo_string).join(';\n')
    navigator.clipboard.writeText(rawList)
    toastStore.success($LL.qualcomm.efs.copiedCombos({ count: filteredCaCombos.length }))
  }

  function exportCombosJson() {
    if (!activeFile?.carrier_policy) return
    const blob = new Blob([JSON.stringify(activeFile.carrier_policy, null, 2)], {
      type: 'application/json',
    })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `carrier_policy_combos_${Date.now()}.json`
    a.click()
    URL.revokeObjectURL(url)
    toastStore.success($LL.qualcomm.efs.exportedJson())
  }

  async function saveFile() {
    if (!activeFile) return
    if (status.readonly) {
      toastStore.warning($LL.qualcomm.efs.readonlyLocked())
      return
    }

    try {
      isSavingFile = true
      const payload = {
        path: activeFile.path,
        data: editorMode === 'text' ? editorTextContent : activeFile.data_hex,
        format: editorMode === 'text' ? 'text' : 'hex',
        mode: 0o644,
        force_item: -1,
        backup: true,
        verify: true,
      }
      const res = await api.post<{ ok: boolean; backed_up?: boolean; verified?: boolean; error?: string }>('/api/efs/write', payload)
      if (res && res.ok) {
        toastStore.success(
          res.backed_up
            ? $LL.qualcomm.efs.saved({ path: activeFile.path })
            : $LL.qualcomm.efs.savedVerified({ path: activeFile.path })
        )
        showEditorModal = false
        await loadDirectory(currentPath)
      } else {
        toastStore.error(res?.error || $LL.qualcomm.efs.saveFailed())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.saveError())
    } finally {
      isSavingFile = false
    }
  }

  async function toggleReadOnly() {
    if (status.readonly) {
      showUnlockWarningModal = true
    } else {
      await setReadOnlyMode(true)
    }
  }

  async function setReadOnlyMode(ro: boolean) {
    try {
      const res = await api.post<{ ok: boolean; readonly: boolean }>('/api/efs/readonly', { readonly: ro })
      if (res && res.ok) {
        status.readonly = res.readonly
        showUnlockWarningModal = false
        toastStore.info(ro ? $LL.qualcomm.efs.readonlyOn() : $LL.qualcomm.efs.readonlyOff())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.toggleFailed())
    }
  }

  async function submitSpcUnlock() {
    try {
      isUnlockingSpc = true
      const res = await api.post<{ ok: boolean; unlocked: boolean; error?: string }>('/api/efs/spc', {
        spc: spcInput.trim(),
      })
      if (res && res.ok && res.unlocked) {
        status.unlocked_spc = true
        toastStore.success($LL.qualcomm.efs.spcAccepted())
        showSpcModal = false
      } else {
        toastStore.error(res?.error || $LL.qualcomm.efs.spcRejected())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.spcFailed())
    } finally {
      isUnlockingSpc = false
    }
  }

  async function triggerSsr() {
    try {
      isRestartingModem = true
      const res = await api.post<{ ok: boolean; message?: string; error?: string }>('/api/efs/ssr', {})
      if (res && res.ok) {
        toastStore.success($LL.qualcomm.efs.ssrInitiated())
        showSsrModal = false
        setTimeout(async () => {
          await connectEfs()
        }, 3000)
      } else {
        toastStore.error(res?.error || $LL.qualcomm.efs.restartFailed())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.restartRequestFailed())
    } finally {
      isRestartingModem = false
    }
  }

  async function createDirectory() {
    if (!newDirName.trim()) return
    const target = currentPath === '/' ? `/${newDirName.trim()}` : `${currentPath}/${newDirName.trim()}`
    try {
      isCreatingDir = true
      const res = await api.post<{ ok: boolean; error?: string }>('/api/efs/mkdir', { path: target, mode: 0o755 })
      if (res && res.ok) {
        toastStore.success($LL.qualcomm.efs.dirCreated({ path: target }))
        showMkdirModal = false
        newDirName = ''
        await loadDirectory(currentPath)
      } else {
        toastStore.error(res?.error || $LL.qualcomm.efs.mkdirFailed())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.mkdirError())
    } finally {
      isCreatingDir = false
    }
  }

  async function confirmDelete() {
    if (!entryToDelete) return
    try {
      isDeleting = true
      const res = await api.post<{ ok: boolean; error?: string }>('/api/efs/unlink', { path: entryToDelete.path })
      if (res && res.ok) {
        toastStore.success($LL.qualcomm.efs.deleted({ name: entryToDelete.name }))
        showDeleteModal = false
        entryToDelete = null
        await loadDirectory(currentPath)
      } else {
        toastStore.error(res?.error || $LL.qualcomm.efs.deleteFailed())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.deleteError())
    } finally {
      isDeleting = false
    }
  }

  async function readNvItem() {
    try {
      isLoadingNv = true
      nvResult = null
      const url = `/api/efs/nv/read?item=${nvItemInput}${nvIndexInput >= 0 ? `&index=${nvIndexInput}` : ''}`
      const res = await api.get<{ ok: boolean; data: NVItemResult; error?: string }>(url)
      if (res && res.ok) {
        nvResult = res.data
        nvHexInput = res.data.data_hex
      } else {
        toastStore.error(res?.error || $LL.qualcomm.efs.nvReadFailed())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.nvReadError())
    } finally {
      isLoadingNv = false
    }
  }

  async function writeNvItem() {
    if (status.readonly) {
      toastStore.warning($LL.qualcomm.efs.nvReadonlyLocked())
      return
    }
    try {
      isWritingNv = true
      const payload = {
        item: nvItemInput,
        index: nvIndexInput,
        data_hex: nvHexInput.trim(),
      }
      const res = await api.post<{ ok: boolean; data: NVItemResult; error?: string }>('/api/efs/nv/write', payload)
      if (res && res.ok) {
        toastStore.success($LL.qualcomm.efs.nvWritten({ item: nvItemInput, status: res.data.status_str }))
        nvResult = res.data
      } else {
        toastStore.error(res?.error || $LL.qualcomm.efs.nvWriteFailed())
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.qualcomm.efs.nvWriteError())
    } finally {
      isWritingNv = false
    }
  }

  function downloadFile(p: string) {
    window.open(`/api/efs/read?path=${encodeURIComponent(p)}&format=download`, '_blank')
  }

  function downloadBackup() {
    window.open(`/api/efs/backup?path=${encodeURIComponent(currentPath)}`, '_blank')
  }

  // Filtered entries
  const filteredEntries = $derived.by(() => {
    if (!searchQuery.trim()) return entries
    const q = searchQuery.toLowerCase()
    return entries.filter((e) => e.name.toLowerCase().includes(q))
  })

  // Breadcrumbs segments
  const breadcrumbSegments = $derived.by(() => {
    if (currentPath === '/') return []
    const parts = currentPath.split('/').filter(Boolean)
    let cumulative = ''
    return parts.map((part) => {
      cumulative += `/${part}`
      return { label: part, path: cumulative }
    })
  })
</script>

<div class="space-y-4 text-xs font-mono">
  <QualcommEFSStatusCard
    {status}
    {isLoading}
    {isConnecting}
    onToggleReadOnly={toggleReadOnly}
    onOpenSpc={() => (showSpcModal = true)}
    onOpenNv={() => (showNvModal = true)}
    onOpenCa={() => (showCaModal = true)}
    onDownloadBackup={downloadBackup}
    onOpenSsr={() => (showSsrModal = true)}
    onConnect={connectEfs}
  />

  <QualcommEFSTable
    {currentPath}
    {breadcrumbSegments}
    bind:searchQuery
    {filteredEntries}
    {isLoading}
    readonly={status.readonly}
    onNavigateTo={navigateTo}
    onOpenMkdir={() => (showMkdirModal = true)}
    onEntryClick={handleEntryClick}
    onDownloadFile={downloadFile}
    onOpenFile={openFile}
    onDeleteEntry={(item) => {
      entryToDelete = item
      showDeleteModal = true
    }}
  />
</div>

<!-- FILE VIEWER / EDITOR MODAL -->
<EfsEditorModal
  bind:open={showEditorModal}
  {activeFile}
  {status}
  bind:editorMode
  bind:editorTextContent
  {filteredCaCombos}
  bind:caSearchBand
  bind:caMimoFilter
  bind:caUlFilter
  {isSavingFile}
  formatBytes={formatEfsBytes}
  {downloadFile}
  {saveFile}
  {copySingleCombo}
  {copyAllCombos}
  {exportCombosJson}
/>

<EfsModals
  {status}
  bind:showSpcModal
  bind:spcInput
  {isUnlockingSpc}
  {submitSpcUnlock}

  bind:showNvModal
  bind:nvItemInput
  bind:nvIndexInput
  {isLoadingNv}
  {nvResult}
  bind:nvHexInput
  {isWritingNv}
  {readNvItem}
  {writeNvItem}

  bind:showSsrModal
  {isRestartingModem}
  {triggerSsr}

  bind:showUnlockWarningModal
  {setReadOnlyMode}

  bind:showMkdirModal
  bind:newDirName
  {isCreatingDir}
  {createDirectory}

  bind:showDeleteModal
  {entryToDelete}
  {isDeleting}
  {confirmDelete}

  bind:showCaModal
  bind:caInputContent
  {isParsingCa}
  {loadSampleCarrierPolicy}
  {parseCustomCarrierPolicy}
/>
