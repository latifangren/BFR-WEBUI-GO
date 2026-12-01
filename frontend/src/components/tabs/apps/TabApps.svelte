<script lang="ts">
  import { onMount } from 'svelte'
  import {
    Package,
    RefreshCw,
    Upload,
    Search,
    Play,
    Square,
    Power,
    Trash2,
    Download,
    Eraser,
    AlertTriangle,
    ShieldCheck,
    FileArchive,
    Terminal,
    X,
  } from '@lucide/svelte'
  import { api } from '../../../api/client'
  import { LL } from '../../../i18n/i18n-svelte'
  import { toastStore } from '../../../stores/toast.svelte'
  import type {
    AppInfo,
    AppsResponse,
    AppDetail,
    ProcessInfo,
    ProcessesResponse,
    Capabilities,
    InstallJob,
  } from '../../../types/apps'
  import Card from '../../ui/Card.svelte'
  import Button from '../../ui/Button.svelte'
  import Badge from '../../ui/Badge.svelte'
  import Modal from '../../ui/Modal.svelte'
  import Input from '../../ui/Input.svelte'
  import SakugaTabs from '../../ui/SakugaTabs.svelte'
  import SakugaCheckbox from '../../ui/SakugaCheckbox.svelte'

  let apps = $state<AppInfo[]>([])
  let processes = $state<ProcessInfo[]>([])
  let caps = $state<Capabilities | null>(null)
  let isLoading = $state(false)
  let isLoadingProcs = $state(false)
  let subtab = $state(0) // 0 = Apps, 1 = Processes
  let filter = $state<'all' | 'user' | 'system' | 'disabled'>('all')
  let search = $state('')

  // Install state
  let selectedFile = $state<File | null>(null)
  let isDragOver = $state(false)
  let fileInputEl: HTMLInputElement | null = $state(null)
  let isUploading = $state(false)
  let grantAll = $state(false)
  let installOutput = $state<string | null>(null)
  let installJobId = $state<string | null>(null)

  // Detail modal state
  let detail = $state<AppDetail | null>(null)
  let detailOpen = $state(false)
  let detailLoading = $state(false)
  let busyPkg = $state<string | null>(null)
  let keepData = $state(false)
  let confirmText = $state('')
  let confirmKind = $state<'uninstall' | 'disable' | 'clear-data' | null>(null)

  onMount(async () => {
    await Promise.all([fetchCaps(), fetchApps(), fetchProcesses()])
  })

  function formatBytes(n: number): string {
    if (n < 0) return $LL.appManager.detail.unknownSize()
    if (n < 1024) return `${n} B`
    if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
    if (n < 1024 * 1024 * 1024) return `${(n / (1024 * 1024)).toFixed(2)} MB`
    return `${(n / (1024 * 1024 * 1024)).toFixed(2)} GB`
  }

  async function fetchCaps() {
    try {
      caps = await api.get<Capabilities>('/api/apps/capabilities')
    } catch {
      caps = null
    }
  }

  async function fetchApps() {
    try {
      isLoading = true
      const res = await api.get<AppsResponse>(`/api/apps/list?filter=${filter}`)
      if (res && Array.isArray(res.apps)) apps = res.apps
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.appManager.toasts.fetchFailed())
    } finally {
      isLoading = false
    }
  }

  async function fetchProcesses() {
    try {
      isLoadingProcs = true
      const res = await api.get<ProcessesResponse>('/api/apps/processes')
      if (res && Array.isArray(res.processes)) processes = res.processes
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.appManager.toasts.processesFailed())
    } finally {
      isLoadingProcs = false
    }
  }

  let filteredApps = $derived(
    apps.filter((a) => {
      if (!search) return true
      const q = search.toLowerCase()
      return a.package_name.toLowerCase().includes(q) || a.label.toLowerCase().includes(q)
    }),
  )

  async function openDetail(app: AppInfo) {
    detailOpen = true
    detailLoading = true
    detail = null
    confirmKind = null
    confirmText = ''
    keepData = false
    try {
      detail = await api.get<AppDetail>(`/api/apps/detail?package=${encodeURIComponent(app.package_name)}`)
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : $LL.appManager.toasts.fetchFailed())
      detailOpen = false
    } finally {
      detailLoading = false
    }
  }

  async function runAction(
    endpoint: string,
    app: AppInfo,
    body: Record<string, unknown>,
    okMsg: string,
    failMsg: string,
  ) {
    try {
      busyPkg = app.package_name
      await api.post(endpoint, body)
      toastStore.success(okMsg)
      await fetchApps()
      if (detail && detail.package_name === app.package_name) await openDetail(app)
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : failMsg)
    } finally {
      busyPkg = null
    }
  }

  // Modal actions: narrow `detail` once here so the onclick closures in the
  // template never see a possibly-null value.
  async function actOnDetail(endpoint: string, okMsg: string, failMsg: string) {
    const d = detail
    if (!d) return
    await runAction(endpoint, d, { package: d.package_name }, okMsg, failMsg)
  }

  async function confirmAction() {
    if (!detail || !confirmKind) return
    const app = detail
    const kind = confirmKind
    confirmKind = null
    detailOpen = false
    if (kind === 'uninstall') {
      await runAction(
        '/api/apps/uninstall',
        app,
        { package: app.package_name, keep_data: keepData },
        $LL.appManager.toasts.uninstalled({ name: app.label }),
        $LL.appManager.toasts.uninstallFailed(),
      )
    } else if (kind === 'disable') {
      await runAction(
        '/api/apps/disable',
        app,
        { package: app.package_name },
        $LL.appManager.toasts.disabled({ name: app.label }),
        $LL.appManager.toasts.toggleFailed(),
      )
    } else if (kind === 'clear-data') {
      await runAction(
        '/api/apps/clear-data',
        app,
        { package: app.package_name, confirm: confirmText },
        $LL.appManager.toasts.dataCleared({ name: app.label }),
        $LL.appManager.toasts.dataClearFailed(),
      )
    }
  }

  async function pollInstallJob(jobId: string) {
    for (let i = 0; i < 120; i++) {
      await new Promise((r) => setTimeout(r, 1000))
      const job = await api.get<InstallJob>(`/api/apps/jobs?job=${encodeURIComponent(jobId)}`)
      installOutput = job.progress ? `${job.progress}: ${job.output ?? ''}`.trim() : (job.output ?? '')
      if (job.status === 'done') {
        installJobId = null
        toastStore.success($LL.appManager.toasts.installed())
        selectedFile = null
        if (fileInputEl) fileInputEl.value = ''
        await fetchApps()
        return
      }
      if (job.status === 'failed') {
        installJobId = null
        const msg = job.error || $LL.appManager.toasts.installFailed()
        installOutput = `Error: ${msg}`
        toastStore.error(msg)
        return
      }
    }
    installOutput = `${$LL.appManager.installer.timeout()}\nJob ID: ${jobId}`
    toastStore.error($LL.appManager.installer.timeout())
  }

  async function checkInstallStatus() {
    const jobId = installJobId
    if (!jobId || isUploading) return
    isUploading = true
    installOutput = null
    try {
      await pollInstallJob(jobId)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : $LL.appManager.toasts.installFailed()
      installOutput = `Error: ${msg}\nJob ID: ${jobId}`
      toastStore.error(msg)
    } finally {
      isUploading = false
    }
  }

  async function installApk() {
    if (!selectedFile) return
    try {
      isUploading = true
      installOutput = null
      installJobId = null
      const formData = new FormData()
      formData.append('apk', selectedFile)
      formData.append('grant_all', grantAll ? 'true' : 'false')
      const res = await api.post<{ success?: boolean; job_id?: string }>('/api/apps/install', formData)
      const jobId = res.job_id ?? null
      installJobId = jobId
      if (!jobId) {
        installOutput = $LL.appManager.installer.complete()
        toastStore.success($LL.appManager.toasts.installed())
        selectedFile = null
        await fetchApps()
        return
      }
      await pollInstallJob(jobId)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : $LL.appManager.toasts.installFailed()
      installOutput = `Error: ${msg}`
      toastStore.error(msg)
    } finally {
      isUploading = false
    }
  }

  function handleFileSelect(e: Event) {
    const target = e.target as HTMLInputElement
    if (target.files && target.files[0]) selectedFile = target.files[0]
  }

  function handleDrop(e: DragEvent) {
    e.preventDefault()
    isDragOver = false
    if (e.dataTransfer && e.dataTransfer.files && e.dataTransfer.files[0]) {
      selectedFile = e.dataTransfer.files[0]
    }
  }
</script>

<div class="space-y-3 sm:space-y-6">
  <div class="flex items-center justify-between">
    <div class="flex items-center gap-2">
      <Package class="w-5 h-5 text-accent" />
      <h2 class="text-base sm:text-lg font-mono font-bold uppercase tracking-wider text-foreground">
        {$LL.appManager.title()}
      </h2>
      <Badge variant="default">{$LL.appManager.installedCount({ count: apps.length })}</Badge>
      {#if caps}
        <Badge variant={caps.root_available && caps.pm_available ? 'success' : 'default'}>
          {caps.android_release ? `Android ${caps.android_release}` : 'Android'}
          {caps.root_available ? ' · root' : ' · no-root'}
        </Badge>
      {/if}
    </div>
    <div class="flex items-center gap-2">
      <Button variant="secondary" size="sm" disabled={isLoading} onclick={fetchApps}>
        <RefreshCw class="w-3.5 h-3.5 mr-1.5 {isLoading ? 'animate-spin' : ''}" />
        <span>{$LL.common.refresh()}</span>
      </Button>
    </div>
  </div>

  <SakugaTabs
    bind:selected={subtab}
    options={[$LL.appManager.subtabs.list(), $LL.appManager.subtabs.processes()]}
  />

  {#if subtab === 0}
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-3 sm:gap-6">
      <!-- Installer -->
      <Card
        title={$LL.appManager.installer.title()}
        subtitle={$LL.appManager.installer.subtitle()}
        tone="mint"
        class="order-2 lg:order-1 lg:col-span-1"
      >
        <div class="space-y-4 font-mono text-xs">
          <input type="file" accept=".apk" class="hidden" bind:this={fileInputEl} onchange={handleFileSelect} />
          <!-- svelte-ignore a11y_click_events_have_key_events -->
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <div
            class="border-2 border-dashed rounded-lg p-3.5 sm:p-6 text-center transition-colors cursor-pointer {isDragOver
              ? 'border-accent bg-accent/10'
              : 'border-border bg-card-sub hover:border-accent'}"
            ondragover={(e) => {
              e.preventDefault()
              isDragOver = true
            }}
            ondragleave={() => {
              isDragOver = false
            }}
            ondrop={handleDrop}
            onclick={() => fileInputEl?.click()}
          >
            <Upload class="w-8 h-8 mx-auto mb-2 text-muted" />
            {#if selectedFile}
              <div class="text-foreground font-bold break-all">{selectedFile.name}</div>
              <span class="text-[10px] text-accent block mt-1">{(selectedFile.size / (1024 * 1024)).toFixed(2)} MB</span>
            {:else}
              <span class="font-bold text-foreground block">{$LL.appManager.installer.selectOrDrop()}</span>
              <span class="text-[10px] text-muted">{$LL.appManager.installer.supports()}</span>
            {/if}
          </div>
          <label class="flex items-center gap-2 cursor-pointer select-none text-foreground">
            <SakugaCheckbox checked={grantAll} onchange={() => (grantAll = !grantAll)} />
            <span>{$LL.appManager.installer.grantAll()}</span>
          </label>
          <Button
            variant="primary"
            size="md"
            class="w-full justify-center min-h-12"
            disabled={!selectedFile || isUploading}
            onclick={installApk}
          >
            <FileArchive class="w-3.5 h-3.5 mr-1.5 {isUploading ? 'animate-spin' : ''}" />
            <span>{isUploading ? $LL.appManager.installer.installing() : $LL.appManager.installer.install()}</span>
          </Button>
          {#if installOutput}
            <div class="space-y-1 pt-2 border-t border-border">
              <span class="text-[10px] text-muted uppercase font-bold flex items-center gap-1">
                <Terminal class="w-3 h-3 text-accent" />
                {$LL.appManager.installer.complete()}
              </span>
              <pre class="bg-black/80 border border-border rounded p-2 text-[11px] text-emerald-400 font-mono whitespace-pre-wrap max-h-48 overflow-y-auto">{installOutput}</pre>
              {#if installJobId}
                <Button variant="secondary" size="sm" disabled={isUploading} onclick={checkInstallStatus}>
                  {$LL.appManager.installer.checkStatus()}
                </Button>
              {/if}
            </div>
          {/if}
        </div>
      </Card>

      <!-- App list -->
      <Card
        title={$LL.appManager.list.title()}
        subtitle={$LL.appManager.list.subtitle()}
        tone="mint"
        class="order-1 lg:order-2 lg:col-span-2"
      >
        <div class="space-y-3 font-mono text-xs">
          <div class="flex flex-col sm:flex-row gap-2">
            <div class="relative flex-1">
              <Search class="w-3.5 h-3.5 absolute left-2.5 top-1/2 -translate-y-1/2 text-muted" />
              <Input
                type="text"
                placeholder={$LL.appManager.list.searchPlaceholder()}
                class="pl-8"
                bind:value={search}
              />
            </div>
            <div class="flex gap-1.5">
              {#each [['all', $LL.appManager.list.filterAll()], ['user', $LL.appManager.list.filterUser()], ['system', $LL.appManager.list.filterSystem()], ['disabled', $LL.appManager.list.filterDisabled()]] as [f, label]}
                <Button
                  variant={filter === f ? 'primary' : 'secondary'}
                  size="sm"
                  onclick={() => {
                    filter = f as typeof filter
                    fetchApps()
                  }}
                >
                  {label}
                </Button>
              {/each}
            </div>
          </div>

          {#if isLoading && apps.length === 0}
            <div class="p-8 text-center text-muted">
              <RefreshCw class="w-6 h-6 animate-spin mx-auto mb-2 text-accent" />
              {$LL.appManager.list.scanning()}
            </div>
          {:else if filteredApps.length === 0}
            <div class="p-8 text-center text-muted">
              <Package class="w-6 h-6 mx-auto mb-2 opacity-50" />
              {$LL.appManager.list.empty()}
            </div>
          {:else}
            <div class="space-y-2 max-h-[60vh] overflow-y-auto pr-1">
              {#each filteredApps as app (app.package_name)}
                <button
                  type="button"
                  class="w-full text-left p-3 bg-card-sub border border-border rounded-lg space-y-1 hover:border-accent transition-colors cursor-pointer min-h-12"
                  onclick={() => openDetail(app)}
                >
                  <div class="flex items-start justify-between gap-3">
                    <div class="min-w-0">
                      <div class="flex items-center gap-2 flex-wrap">
                        <span class="font-bold text-foreground text-sm truncate">{app.label}</span>
                        <Badge variant={app.is_system ? 'default' : 'success'}>
                          {app.is_system ? $LL.appManager.list.system() : $LL.appManager.list.user()}
                        </Badge>
                        {#if !app.is_enabled}
                          <Badge variant="default">{$LL.appManager.list.disabled()}</Badge>
                        {/if}
                        {#if app.is_protected}
                          <Badge variant="default">
                            <ShieldCheck class="w-3 h-3 mr-0.5" />
                            {$LL.appManager.list.protected()}
                          </Badge>
                        {/if}
                      </div>
                      <div class="text-[11px] text-muted mt-0.5 break-all">{app.package_name}</div>
                    </div>
                    <span class="text-muted shrink-0">›</span>
                  </div>
                </button>
              {/each}
            </div>
          {/if}
        </div>
      </Card>
    </div>
  {:else}
    <Card title={$LL.appManager.processes.title()} subtitle={$LL.appManager.processes.subtitle()} tone="mint">
      <div class="space-y-3 font-mono text-xs">
        <div class="flex justify-end">
          <Button variant="secondary" size="sm" disabled={isLoadingProcs} onclick={fetchProcesses}>
            <RefreshCw class="w-3.5 h-3.5 mr-1.5 {isLoadingProcs ? 'animate-spin' : ''}" />
            <span>{$LL.common.refresh()}</span>
          </Button>
        </div>
        {#if isLoadingProcs && processes.length === 0}
          <div class="p-8 text-center text-muted">
            <RefreshCw class="w-6 h-6 animate-spin mx-auto mb-2 text-accent" />
            {$LL.appManager.processes.scanning()}
          </div>
        {:else if processes.length === 0}
          <div class="p-8 text-center text-muted">{$LL.appManager.processes.empty()}</div>
        {:else}
          <div class="overflow-x-auto">
            <table class="w-full text-left">
              <thead>
                <tr class="text-muted border-b border-border">
                  <th class="py-2 pr-2">PID</th>
                  <th class="py-2 pr-2">Process</th>
                  <th class="py-2 pr-2">Package</th>
                  <th class="py-2 pr-2 text-right">RAM</th>
                  <th class="py-2 text-right">CPU</th>
                </tr>
              </thead>
              <tbody>
                {#each processes as proc (proc.pid)}
                  <tr class="border-b border-border/50">
                    <td class="py-2 pr-2 text-accent">{proc.pid}</td>
                    <td class="py-2 pr-2 text-foreground break-all">{proc.name}</td>
                    <td class="py-2 pr-2 text-muted break-all">
                      {proc.package_name || $LL.appManager.processes.unknownPackage()}
                    </td>
                    <td class="py-2 pr-2 text-right">{formatBytes(proc.rss_bytes)}</td>
                    <td class="py-2 text-right">{proc.cpu_percent.toFixed(1)}%</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {/if}
      </div>
    </Card>
  {/if}
</div>

<!-- Detail modal -->
<Modal bind:open={detailOpen} title={detail ? detail.label : $LL.appManager.detail.title()} size="lg">
  {#if detailLoading}
    <div class="p-8 text-center text-muted font-mono text-xs">
      <RefreshCw class="w-6 h-6 animate-spin mx-auto mb-2 text-accent" />
      {$LL.appManager.list.scanning()}
    </div>
  {:else if detail}
    <div class="space-y-4 font-mono text-xs">
      <div class="flex items-center gap-2 flex-wrap">
        <Badge variant={detail.is_system ? 'default' : 'success'}>
          {detail.is_system ? $LL.appManager.list.system() : $LL.appManager.list.user()}
        </Badge>
        <Badge variant={detail.is_enabled ? 'success' : 'default'}>
          {detail.is_enabled ? $LL.appManager.list.enabled() : $LL.appManager.list.disabled()}
        </Badge>
        {#if detail.is_protected}
          <Badge variant="default">{$LL.appManager.list.protected()}</Badge>
        {/if}
        <span class="text-muted break-all">{detail.package_name}</span>
      </div>

      <div class="grid grid-cols-2 gap-2">
        <div><span class="text-muted">{$LL.appManager.detail.version()}: </span><span class="text-foreground">{detail.version_name || '—'}</span></div>
        <div><span class="text-muted">{$LL.appManager.detail.versionCode()}: </span><span class="text-foreground">{detail.version_code || '—'}</span></div>
        <div><span class="text-muted">{$LL.appManager.detail.installer()}: </span><span class="text-foreground break-all">{detail.installer || '—'}</span></div>
        <div><span class="text-muted">{$LL.appManager.detail.cacheMethod()}: </span><span class="text-foreground">{detail.cache_only_method || '—'}</span></div>
        <div><span class="text-muted">{$LL.appManager.detail.appSize()}: </span><span class="text-foreground">{formatBytes(detail.storage.app_bytes)}</span></div>
        <div><span class="text-muted">{$LL.appManager.detail.dataSize()}: </span><span class="text-foreground">{formatBytes(detail.storage.data_bytes)}</span></div>
        <div><span class="text-muted">{$LL.appManager.detail.cacheSize()}: </span><span class="text-foreground">{formatBytes(detail.storage.cache_bytes)}</span></div>
        <div><span class="text-muted">{$LL.appManager.detail.totalSize()}: </span><span class="text-foreground">{formatBytes(detail.storage.total_bytes)}</span></div>
      </div>
      {#if detail.apk_path}
        <div class="text-muted break-all"><span>{$LL.appManager.detail.apkPath()}: </span>{detail.apk_path}</div>
      {/if}
      {#if detail.permissions && detail.permissions.length > 0}
        <div>
          <div class="text-muted mb-1">{$LL.appManager.detail.permissions()} ({detail.permissions.length})</div>
          <div class="flex flex-wrap gap-1">
            {#each detail.permissions.slice(0, 20) as perm}
              <Badge variant="default">{perm.replace('android.permission.', '')}</Badge>
            {/each}
          </div>
        </div>
      {/if}

      {#if confirmKind}
        <div class="border-2 border-red-500/60 rounded-lg p-3 space-y-2 bg-red-500/5">
          <div class="flex items-start gap-2 text-foreground">
            <AlertTriangle class="w-4 h-4 shrink-0 text-red-500" />
            <span>
              {#if confirmKind === 'uninstall'}
                {$LL.appManager.detail.confirmUninstall({ name: detail.label })}
              {:else if confirmKind === 'disable'}
                {$LL.appManager.detail.confirmDisable({ name: detail.label })}
              {:else}
                {$LL.appManager.detail.confirmClearData({ name: detail.label })}
              {/if}
            </span>
          </div>
          {#if confirmKind === 'uninstall'}
            <label class="flex items-center gap-2 cursor-pointer select-none">
              <SakugaCheckbox checked={keepData} onchange={() => (keepData = !keepData)} />
              <span>{$LL.appManager.detail.keepData()}</span>
            </label>
          {/if}
          {#if confirmKind === 'clear-data'}
            <Input
              type="text"
              placeholder={$LL.appManager.detail.confirmPlaceholder()}
              bind:value={confirmText}
            />
          {/if}
          <div class="flex gap-2">
            <Button
              variant="primary"
              size="sm"
              class="min-h-11"
              disabled={confirmKind === 'clear-data' && confirmText !== detail.package_name}
              onclick={confirmAction}
            >
              {$LL.appManager.detail.confirm()}
            </Button>
            <Button variant="secondary" size="sm" class="min-h-11" onclick={() => (confirmKind = null)}>
              {$LL.appManager.detail.cancel()}
            </Button>
          </div>
        </div>
      {:else}
        <div class="flex flex-wrap gap-2">
          <Button
            variant="secondary"
            size="sm"
            class="min-h-11"
            disabled={busyPkg === detail.package_name}
            onclick={() =>
              actOnDetail(
                '/api/apps/launch',
                $LL.appManager.toasts.launched({ name: detail?.label ?? '' }),
                $LL.appManager.toasts.launchFailed(),
              )}
          >
            <Play class="w-3.5 h-3.5 mr-1.5" />{$LL.appManager.detail.launch()}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            class="min-h-11"
            disabled={busyPkg === detail.package_name}
            onclick={() =>
              actOnDetail(
                '/api/apps/force-stop',
                $LL.appManager.toasts.forceStopped({ name: detail?.label ?? '' }),
                $LL.appManager.toasts.forceStopFailed(),
              )}
          >
            <Square class="w-3.5 h-3.5 mr-1.5" />{$LL.appManager.detail.forceStop()}
          </Button>
          {#if detail.is_enabled}
            <Button
              variant="secondary"
              size="sm"
              class="min-h-11"
              disabled={detail.is_protected || busyPkg === detail.package_name}
              onclick={() => (confirmKind = 'disable')}
            >
              <Power class="w-3.5 h-3.5 mr-1.5" />{$LL.appManager.detail.disable()}
            </Button>
          {:else}
            <Button
              variant="secondary"
              size="sm"
              class="min-h-11"
              disabled={busyPkg === detail.package_name}
              onclick={() =>
                actOnDetail(
                  '/api/apps/enable',
                  $LL.appManager.toasts.enabled({ name: detail?.label ?? '' }),
                  $LL.appManager.toasts.toggleFailed(),
                )}
            >
              <Power class="w-3.5 h-3.5 mr-1.5" />{$LL.appManager.detail.enable()}
            </Button>
          {/if}
          <Button
            variant="secondary"
            size="sm"
            class="min-h-11"
            disabled={busyPkg === detail.package_name}
            onclick={() =>
              actOnDetail(
                '/api/apps/clear-cache',
                $LL.appManager.toasts.cacheCleared({ name: detail?.label ?? '' }),
                $LL.appManager.toasts.cacheClearFailed(),
              )}
          >
            <Eraser class="w-3.5 h-3.5 mr-1.5" />{$LL.appManager.detail.clearCache()}
          </Button>
          <a
            class="inline-flex items-center justify-center gap-1.5 rounded-md border-2 border-border bg-card px-3 py-1.5 font-mono text-xs font-bold text-foreground hover:border-accent min-h-11"
            href="/api/apps/backup?package={encodeURIComponent(detail.package_name)}"
          >
            <Download class="w-3.5 h-3.5" />{$LL.appManager.detail.backupApk()}
          </a>
          {#if !detail.is_system}
            <Button
              variant="secondary"
              size="sm"
              class="min-h-11"
              disabled={detail.is_protected || busyPkg === detail.package_name}
              onclick={() => (confirmKind = 'uninstall')}
            >
              <Trash2 class="w-3.5 h-3.5 mr-1.5" />{$LL.appManager.detail.uninstall()}
            </Button>
          {/if}
          <Button
            variant="secondary"
            size="sm"
            class="min-h-11"
            disabled={detail.is_protected || busyPkg === detail.package_name}
            onclick={() => (confirmKind = 'clear-data')}
          >
            <X class="w-3.5 h-3.5 mr-1.5" />{$LL.appManager.detail.clearData()}
          </Button>
        </div>
      {/if}
    </div>
  {/if}
</Modal>
