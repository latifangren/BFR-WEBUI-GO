<script lang="ts">
  import { Database, RefreshCw } from '@lucide/svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import { categoryColor, type NVItem } from './qualcommNvTypes'

  interface Props {
    filteredItems: NVItem[]
    selectedItem: NVItem | null
    isLoading: boolean
    onSelectItem: (item: NVItem) => void
  }

  let {
    filteredItems,
    selectedItem,
    isLoading,
    onSelectItem,
  }: Props = $props()
</script>

<!-- ── LEFT: NV Item Table ─────────────────────────────────────────────── -->
<div class="border-2 border-border rounded-lg overflow-hidden">
  <div class="grid grid-cols-[56px_1fr_80px_60px] text-[10px] font-black uppercase tracking-wider
              text-muted bg-card border-b-2 border-border px-3 py-2">
    <span>{$LL.qualcomm.nv.thId()}</span><span>{$LL.qualcomm.nv.thName()}</span><span>{$LL.qualcomm.nv.thCategory()}</span><span class="text-right">{$LL.qualcomm.nv.thSize()}</span>
  </div>
  <div class="overflow-y-auto max-h-[460px]">
    {#if isLoading}
      <div class="flex items-center justify-center py-16 text-muted text-xs gap-2">
        <RefreshCw class="w-4 h-4 animate-spin" />{$LL.qualcomm.nv.loadingCatalog()}
      </div>
    {:else if filteredItems.length === 0}
      <div class="flex flex-col items-center justify-center py-16 text-muted text-xs gap-2">
        <Database class="w-8 h-8 opacity-30" /><span>{$LL.qualcomm.nv.noItems()}</span>
      </div>
    {:else}
      {#each filteredItems as item (item.id)}
        <button
          type="button"
          class="w-full grid grid-cols-[56px_1fr_80px_60px] items-center px-3 py-2
                 text-left border-b border-border/40 transition-all cursor-pointer
                 {selectedItem?.id === item.id
                   ? 'bg-accent/10 border-l-2 border-l-accent'
                   : 'hover:bg-card/60'}"
          onclick={() => onSelectItem(item)}
        >
          <span class="text-[11px] font-bold text-accent tabular-nums">{item.id}</span>
          <div class="min-w-0">
            <p class="text-xs font-bold text-foreground truncate leading-tight">{item.name}</p>
            <p class="text-[10px] text-muted truncate leading-tight">{item.description}</p>
          </div>
          <span class="text-[9px] font-bold px-1.5 py-0.5 rounded border {categoryColor(item.category)} truncate">
            {item.category}
          </span>
          <span class="text-[11px] text-muted text-right tabular-nums">{item.size}B</span>
        </button>
      {/each}
    {/if}
  </div>
</div>
