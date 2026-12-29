<script lang="ts">
  import {
    Folder,
    FileText,
    Link2,
    Database,
    Download,
    Trash2,
    Edit3,
    RefreshCw,
    HardDrive,
    Search,
    ChevronRight,
    Plus,
  } from '@lucide/svelte'
  import Button from '../../ui/Button.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import { formatEfsBytes, type EfsEntry } from './qualcommEfsTypes'

  interface BreadcrumbSegment {
    label: string
    path: string
  }

  interface Props {
    currentPath: string
    breadcrumbSegments: BreadcrumbSegment[]
    searchQuery: string
    filteredEntries: EfsEntry[]
    isLoading: boolean
    readonly: boolean
    onNavigateTo: (path: string) => void
    onOpenMkdir: () => void
    onEntryClick: (entry: EfsEntry) => void
    onDownloadFile: (path: string) => void
    onOpenFile: (path: string) => void
    onDeleteEntry: (entry: EfsEntry) => void
  }

  let {
    currentPath,
    breadcrumbSegments,
    searchQuery = $bindable(''),
    filteredEntries,
    isLoading,
    readonly,
    onNavigateTo,
    onOpenMkdir,
    onEntryClick,
    onDownloadFile,
    onOpenFile,
    onDeleteEntry,
  }: Props = $props()
</script>

<!-- BREADCRUMB NAVIGATION & DIRECTORY ACTIONS -->
<div class="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-2 bg-card p-2.5 border-2 border-border rounded-lg shadow-neobrutal-sm">
  <div class="flex items-center gap-1 overflow-x-auto text-xs py-1">
    <button
      type="button"
      class="px-2 py-1 rounded hover:bg-accent/15 font-bold cursor-pointer text-accent flex items-center gap-1"
      onclick={() => onNavigateTo('/')}
    >
      <HardDrive class="w-3.5 h-3.5" />
      <span>efs://</span>
    </button>

    {#each breadcrumbSegments as segment}
      <ChevronRight class="w-3 h-3 text-muted shrink-0" />
      <button
        type="button"
        class="px-1.5 py-1 rounded hover:bg-accent/15 font-bold cursor-pointer text-foreground hover:text-accent whitespace-nowrap"
        onclick={() => onNavigateTo(segment.path)}
      >
        {segment.label}
      </button>
    {/each}
  </div>

  <div class="flex items-center gap-1.5 shrink-0">
    <div class="relative w-full sm:w-44">
      <Search class="w-3 h-3 absolute left-2 top-2.5 text-muted pointer-events-none" />
      <input
        type="text"
        bind:value={searchQuery}
        placeholder={$LL.qualcomm.efs.filterPlaceholder()}
        class="neo-input w-full bg-card-sub border border-border rounded pl-7 pr-2 py-1 text-[11px] text-foreground focus:outline-none focus:border-accent"
      />
    </div>

    <Button
      variant="outline"
      size="sm"
      disabled={readonly}
      onclick={onOpenMkdir}
    >
      <Plus class="w-3.5 h-3.5 mr-1 text-emerald-400" />
      <span>{$LL.qualcomm.efs.newFolder()}</span>
    </Button>
  </div>
</div>

<!-- DIRECTORY FILE TABLE -->
<div class="border-2 border-border rounded-lg overflow-hidden bg-card shadow-neobrutal-sm">
  <div class="overflow-x-auto max-h-[500px]">
    <table class="w-full text-left border-collapse text-[11px]">
      <thead class="bg-card-sub border-b-2 border-border sticky top-0 uppercase text-[10px] text-muted font-bold">
        <tr>
          <th class="p-2.5">{$LL.qualcomm.efs.thName()}</th>
          <th class="p-2.5 w-24">{$LL.qualcomm.efs.thType()}</th>
          <th class="p-2.5 w-24 text-right">{$LL.qualcomm.efs.thSize()}</th>
          <th class="p-2.5 w-20 text-center">{$LL.qualcomm.efs.thMode()}</th>
          <th class="p-2.5 w-36">{$LL.qualcomm.efs.thModified()}</th>
          <th class="p-2.5 w-24 text-right">{$LL.qualcomm.efs.thActions()}</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-border/60">
        {#if currentPath !== '/'}
          <tr
            class="hover:bg-accent/10 cursor-pointer transition-colors"
            onclick={() => {
              const parent = currentPath.substring(0, currentPath.lastIndexOf('/')) || '/'
              onNavigateTo(parent)
            }}
          >
            <td colspan="6" class="p-2 text-accent font-bold flex items-center gap-2">
              <ChevronRight class="w-3.5 h-3.5 rotate-180" />
              <span>{$LL.qualcomm.efs.parentDir()}</span>
            </td>
          </tr>
        {/if}

        {#if filteredEntries.length === 0}
          <tr>
            <td colspan="6" class="p-8 text-center text-muted">
              {#if isLoading}
                <div class="flex items-center justify-center gap-2">
                  <RefreshCw class="w-4 h-4 animate-spin text-accent" />
                  <span>{$LL.qualcomm.efs.readingTree()}</span>
                </div>
              {:else}
                <span>{$LL.qualcomm.efs.emptyDir()}</span>
              {/if}
            </td>
          </tr>
        {:else}
          {#each filteredEntries as item}
            <tr class="hover:bg-card-sub transition-colors group">
              <!-- Name -->
              <td class="p-2 font-medium">
                <button
                  type="button"
                  class="flex items-center gap-2 text-left cursor-pointer hover:text-accent font-bold"
                  onclick={() => onEntryClick(item)}
                >
                  {#if item.type === 'dir'}
                    <Folder class="w-4 h-4 text-amber-400 shrink-0 fill-amber-400/20" />
                  {:else if item.type === 'item'}
                    <Database class="w-4 h-4 text-cyan-400 shrink-0" />
                  {:else if item.type === 'link'}
                    <Link2 class="w-4 h-4 text-purple-400 shrink-0" />
                  {:else}
                    <FileText class="w-4 h-4 text-muted-foreground shrink-0" />
                  {/if}
                  <span class="truncate max-w-[200px] sm:max-w-xs">{item.name}</span>
                  {#if item.target}
                    <span class="text-[10px] text-muted truncate">→ {item.target}</span>
                  {/if}
                </button>
              </td>

              <!-- Type -->
              <td class="p-2">
                <span class="px-1.5 py-0.5 rounded text-[9px] font-bold uppercase {item.type === 'dir' ? 'bg-amber-950/40 text-amber-300 border border-amber-600/40' : item.type === 'item' ? 'bg-cyan-950/40 text-cyan-300 border border-cyan-600/40' : item.type === 'link' ? 'bg-purple-950/40 text-purple-300 border border-purple-600/40' : 'bg-zinc-800 text-zinc-300'}">
                  {item.type}
                </span>
              </td>

              <!-- Size -->
              <td class="p-2 text-right text-muted">
                {item.type === 'dir' ? '-' : formatEfsBytes(item.size)}
              </td>

              <!-- Mode -->
              <td class="p-2 text-center text-muted font-mono">
                {item.mode ? (item.mode & 0o777).toString(8).padStart(3, '0') : '-'}
              </td>

              <!-- Modified -->
              <td class="p-2 text-muted truncate">
                {item.mtime ? new Date(item.mtime).toLocaleDateString() : '-'}
              </td>

              <!-- Actions -->
              <td class="p-2 text-right">
                <div class="flex items-center justify-end gap-1 opacity-80 group-hover:opacity-100">
                  {#if item.type !== 'dir'}
                    <button
                      type="button"
                      class="p-1 hover:text-accent rounded cursor-pointer"
                      title={$LL.qualcomm.efs.downloadTitle()}
                      onclick={() => onDownloadFile(item.path)}
                    >
                      <Download class="w-3.5 h-3.5" />
                    </button>
                    <button
                      type="button"
                      class="p-1 hover:text-cyan-400 rounded cursor-pointer"
                      title={$LL.qualcomm.efs.viewEditTitle()}
                      onclick={() => onOpenFile(item.path)}
                    >
                      <Edit3 class="w-3.5 h-3.5" />
                    </button>
                  {/if}

                  <button
                    type="button"
                    class="p-1 hover:text-red-400 rounded cursor-pointer {readonly ? 'opacity-30 pointer-events-none' : ''}"
                    title={$LL.qualcomm.efs.deleteTitle()}
                    disabled={readonly}
                    onclick={() => onDeleteEntry(item)}
                  >
                    <Trash2 class="w-3.5 h-3.5" />
                  </button>
                </div>
              </td>
            </tr>
          {/each}
        {/if}
      </tbody>
    </table>
  </div>
</div>
