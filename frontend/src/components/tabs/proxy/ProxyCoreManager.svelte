<script lang="ts">
  import {
    Download,
    Trash2,
    RotateCcw,
    ExternalLink,
    CheckCircle2,
    AlertTriangle,
    HardDrive,
    ShieldCheck,
  } from '@lucide/svelte'
  import Card from '../../ui/Card.svelte'
  import Button from '../../ui/Button.svelte'
  import Badge from '../../ui/Badge.svelte'
  import { api } from '../../../api/client'
  import { toastStore } from '../../../stores/toast.svelte'

  export interface CoreCatalogItem {
    id: string
    bin_name: string
    xclash_option?: string
    label: string
    description: string
    repo: string
    license: string
    archive_format: string
    install_rel_path: string
    default_config_rel_path: string
    installable: boolean
    install_notice?: string
    supports_subscriptions: boolean
    modes: Record<string, 'supported' | 'config_dependent' | 'unsupported'>
    mode_notes?: Record<string, string>
    installed: boolean
    installed_path: string
    installed_version?: string
    installed_source?: string
    installed_at?: string
    installed_sha256?: string
    size_bytes: number
    running: boolean
    pid: number
    memory?: string
    active: boolean
    config_path: string
    config_exists: boolean
    backup_exists: boolean
    target_abi: string
  }

  export interface CoreJobStatus {
    id: string
    core_id: string
    action: string
    state: 'running' | 'succeeded' | 'failed'
    step: string
    version?: string
    source_url?: string
    bytes_total?: number
    bytes_done?: number
    sha256?: string
    error?: string
  }

  interface Props {
    catalog: CoreCatalogItem[]
    activeCore: string
    targetAbi: string
    isLoading: boolean
    onRefresh: () => Promise<void>
    onSwitchCore: (core: string) => Promise<void>
  }

  let {
    catalog,
    activeCore,
    targetAbi,
    isLoading,
    onRefresh,
    onSwitchCore,
  }: Props = $props()

  let activeJobs = $state<Record<string, CoreJobStatus>>({})
  let busyCores = $state<Record<string, boolean>>({})

  const modeOrder = ['tproxy', 'redirect', 'mixed', 'enhance', 'tun']

  function formatBytes(bytes: number): string {
    if (!bytes || bytes <= 0) return '0 B'
    if (bytes < 1024) return `${bytes} B`
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
  }

  function modeBadgeClass(level?: string): string {
    switch (level) {
      case 'supported':
        return 'border-emerald-500/50 bg-emerald-500/10 text-emerald-400'
      case 'config_dependent':
        return 'border-amber-500/50 bg-amber-500/10 text-amber-400'
      default:
        return 'border-border bg-card text-muted/50 line-through'
    }
  }

  function modeSupportLabel(level?: string): string {
    switch (level) {
      case 'supported':
        return '✓'
      case 'config_dependent':
        return 'CFG'
      default:
        return '—'
    }
  }

  async function installOrUpdateCore(coreId: string) {
    try {
      busyCores[coreId] = true
      const res = await api.post<{ success: boolean; job?: CoreJobStatus; error?: string }>(
        '/api/proxy/cores',
        {
          action: 'install',
          core: coreId,
          version: 'latest',
        },
      )
      if (!res?.success || !res.job) {
        toastStore.error(res?.error || `Failed to start ${coreId} download`)
        busyCores[coreId] = false
        return
      }
      activeJobs[coreId] = res.job
      toastStore.info(`Downloading ${coreId} (${targetAbi || 'arm64'}) from upstream...`)
      await pollJob(coreId, res.job.id)
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : `Failed to install ${coreId}`)
      busyCores[coreId] = false
    }
  }

  async function pollJob(coreId: string, jobId: string) {
    for (let attempt = 0; attempt < 90; attempt++) {
      await new Promise((r) => setTimeout(r, 1500))
      try {
        const res = await api.get<{ job: CoreJobStatus }>(`/api/proxy/cores/jobs?id=${encodeURIComponent(jobId)}`)
        if (!res?.job) break
        activeJobs[coreId] = res.job
        if (res.job.state === 'succeeded') {
          toastStore.success(`${coreId} ${res.job.version || ''} installed`)
          busyCores[coreId] = false
          await onRefresh()
          return
        }
        if (res.job.state === 'failed') {
          toastStore.error(res.job.error || `${coreId} installation failed`)
          busyCores[coreId] = false
          await onRefresh()
          return
        }
      } catch {
        break
      }
    }
    busyCores[coreId] = false
    await onRefresh()
  }

  async function removeCore(item: CoreCatalogItem) {
    try {
      busyCores[item.id] = true
      const res = await api.post<{ success: boolean; error?: string }>('/api/proxy/cores', {
        action: 'remove',
        core: item.id,
      })
      if (res?.success) {
        toastStore.success(`${item.label} binary removed (config preserved)`)
        await onRefresh()
      } else {
        toastStore.error(res?.error || `Failed to remove ${item.label}`)
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : `Failed to remove ${item.label}`)
    } finally {
      busyCores[item.id] = false
    }
  }

  async function rollbackCore(item: CoreCatalogItem) {
    try {
      busyCores[item.id] = true
      const res = await api.post<{ success: boolean; error?: string }>('/api/proxy/cores', {
        action: 'rollback',
        core: item.id,
      })
      if (res?.success) {
        toastStore.success(`Restored previous ${item.label} binary`)
        await onRefresh()
      } else {
        toastStore.error(res?.error || `Failed to restore ${item.label} backup`)
      }
    } catch (err: unknown) {
      toastStore.error(err instanceof Error ? err.message : `Failed to restore ${item.label}`)
    } finally {
      busyCores[item.id] = false
    }
  }
</script>

<Card
  title="On-Demand Proxy Cores"
  subtitle="No proxy binaries are bundled by default. Install or update upstream Box engines on demand."
  tone="mint"
>
  {#snippet action()}
    <div class="flex items-center gap-2">
      <Badge variant="default" class="text-[10px]">
        ABI: {targetAbi || 'arm64'}
      </Badge>
    </div>
  {/snippet}

  <div class="space-y-3 font-mono text-xs">
    <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
      {#each catalog as item (item.id)}
        {@const job = activeJobs[item.id]}
        {@const isBusy = !!busyCores[item.id]}
        <div
          class="p-3 rounded-lg border-2 transition-colors flex flex-col justify-between gap-2.5 {item.active
            ? 'border-accent bg-accent/10'
            : 'border-border bg-card-sub'}"
        >
          <div class="space-y-1.5">
            <div class="flex items-start justify-between gap-2">
              <div>
                <div class="flex items-center gap-1.5 flex-wrap">
                  <span class="font-bold text-foreground text-sm">{item.label}</span>
                  {#if item.active}
                    <Badge variant="success" class="text-[9px]">ACTIVE</Badge>
                  {/if}
                  {#if item.installed}
                    <Badge variant="default" class="text-[9px]">
                      {item.installed_version || 'INSTALLED'}
                    </Badge>
                  {:else}
                    <Badge variant="danger" class="text-[9px]">NOT INSTALLED</Badge>
                  {/if}
                </div>
                <p class="text-[10px] text-muted mt-0.5">{item.description}</p>
              </div>

              <a
                href={item.repo}
                target="_blank"
                rel="noreferrer"
                class="inline-flex items-center gap-1 text-[10px] text-accent hover:underline shrink-0"
                title={item.repo}
              >
                <span>{item.license}</span>
                <ExternalLink class="w-3 h-3" />
              </a>
            </div>

            <!-- Network Mode Capability Matrix -->
            <div class="flex items-center gap-1 flex-wrap pt-1">
              <span class="text-[9px] text-muted uppercase font-bold mr-1">Modes:</span>
              {#each modeOrder as mode}
                {@const level = item.modes?.[mode]}
                <span
                  class="px-1.5 py-0.5 rounded border text-[9px] font-bold uppercase {modeBadgeClass(level)}"
                  title={item.mode_notes?.[mode] || `${mode}: ${level || 'unsupported'}`}
                >
                  {mode} {modeSupportLabel(level)}
                </span>
              {/each}
            </div>

            <!-- Binary / Config Paths & Provenance -->
            <div class="text-[10px] text-muted space-y-0.5 pt-1 border-t border-border/60">
              <div class="flex items-center justify-between gap-2">
                <span class="truncate" title={item.installed_path}>
                  <HardDrive class="w-3 h-3 inline mr-1 text-accent" />
                  {item.installed_path}
                </span>
                {#if item.installed && item.size_bytes > 0}
                  <span class="shrink-0 font-bold text-foreground">{formatBytes(item.size_bytes)}</span>
                {/if}
              </div>
              <div class="flex items-center justify-between gap-2">
                <span class="truncate" title={item.config_path}>
                  Config: {item.default_config_rel_path}
                </span>
                <span class={item.config_exists ? 'text-emerald-400 font-bold' : 'text-amber-400'}>
                  {item.config_exists ? 'Ready' : 'Default dir'}
                </span>
              </div>
              {#if item.installed_sha256}
                <div class="truncate text-[9px] opacity-75" title={item.installed_sha256}>
                  <ShieldCheck class="w-3 h-3 inline mr-1 text-emerald-400" />
                  SHA-256: {item.installed_sha256.slice(0, 16)}…
                </div>
              {/if}
            </div>

            {#if !item.installable && item.install_notice}
              <div class="p-2 rounded bg-amber-500/10 border border-amber-500/40 text-amber-300 text-[10px] flex items-start gap-1.5">
                <AlertTriangle class="w-3.5 h-3.5 shrink-0 mt-0.5" />
                <span>{item.install_notice}</span>
              </div>
            {/if}

            {#if job && job.state === 'running'}
              <div class="p-2 rounded bg-accent/10 border border-accent text-accent text-[10px] space-y-1">
                <div class="flex items-center justify-between font-bold">
                  <span>{job.step.toUpperCase()} {job.version || ''}</span>
                  {#if job.bytes_done}
                    <span>{formatBytes(job.bytes_done)}{job.bytes_total && job.bytes_total > 0 ? ` / ${formatBytes(job.bytes_total)}` : ''}</span>
                  {/if}
                </div>
              </div>
            {:else if job && job.state === 'failed' && job.error}
              <div class="p-2 rounded bg-red-500/10 border border-red-500/40 text-red-300 text-[10px]">
                {job.error}
              </div>
            {/if}
          </div>

          <div class="pt-2 border-t border-border/60 flex items-center justify-between gap-1.5 flex-wrap">
            <div class="flex items-center gap-1.5">
              {#if item.installable}
                <Button
                  variant={item.installed ? 'secondary' : 'primary'}
                  size="sm"
                  disabled={isBusy || isLoading}
                  onclick={() => installOrUpdateCore(item.id)}
                >
                  <Download class="w-3.5 h-3.5 mr-1" />
                  <span>{item.installed ? 'Update' : 'Install'}</span>
                </Button>
              {/if}

              {#if item.backup_exists}
                <Button
                  variant="secondary"
                  size="sm"
                  disabled={isBusy || isLoading}
                  onclick={() => rollbackCore(item)}
                >
                  <RotateCcw class="w-3.5 h-3.5 mr-1" />
                  <span>Rollback</span>
                </Button>
              {/if}

              {#if item.installed && !item.running}
                <Button
                  variant="danger"
                  size="sm"
                  disabled={isBusy || isLoading}
                  onclick={() => removeCore(item)}
                >
                  <Trash2 class="w-3.5 h-3.5 mr-1" />
                  <span>Remove</span>
                </Button>
              {/if}
            </div>

            {#if !item.active && (item.installed || item.installable)}
              <Button
                variant="secondary"
                size="sm"
                disabled={isBusy || isLoading || activeCore.toLowerCase() === item.id}
                onclick={() => onSwitchCore(item.id)}
              >
                <CheckCircle2 class="w-3.5 h-3.5 mr-1" />
                <span>Use Core</span>
              </Button>
            {/if}
          </div>
        </div>
      {/each}
    </div>
  </div>
</Card>
