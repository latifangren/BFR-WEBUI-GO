<script lang="ts">
  import {
    RefreshCw,
    Edit3,
    AlertTriangle,
    Copy,
    Cpu,
    MinusCircle,
  } from '@lucide/svelte'
  import Button from '../../ui/Button.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import {
    categoryColor,
    dataTypeBadge,
    fmtHex,
    type NVItem,
    type NVReadResult,
  } from './qualcommNvTypes'

  interface Props {
    selectedItem: NVItem | null
    readResult: NVReadResult | null
    isReading: boolean
    isNotAvailable: boolean
    onReadItem: (item: NVItem) => void
    onOpenWriteModal: () => void
    onCopy: (text: string) => void
  }

  let {
    selectedItem,
    readResult,
    isReading,
    isNotAvailable,
    onReadItem,
    onOpenWriteModal,
    onCopy,
  }: Props = $props()
</script>

<!-- ── RIGHT: Detail & Read Panel ─────────────────────────────────────── -->
<div class="border-2 border-border rounded-lg overflow-hidden">
  {#if !selectedItem}
    <div class="flex flex-col items-center justify-center h-full min-h-[300px] text-muted text-xs gap-3">
      <Cpu class="w-10 h-10 opacity-20" />
      <p>{$LL.qualcomm.nv.selectItem()}</p>
    </div>
  {:else}
    <!-- Item header -->
    <div class="p-3 bg-card border-b-2 border-border flex items-start justify-between gap-2">
      <div class="min-w-0">
        <div class="flex items-center gap-2 flex-wrap">
          <span class="text-base font-black text-accent">#{selectedItem.id}</span>
          <span class="text-sm font-bold text-foreground">{selectedItem.name}</span>
          {#if selectedItem.read_only}
            <span class="text-[9px] font-bold px-1.5 py-0.5 rounded border border-amber-500/40 bg-amber-500/10 text-amber-400">{$LL.qualcomm.nv.readOnlyBadge()}</span>
          {/if}
        </div>
        <p class="text-[11px] text-muted mt-0.5">{selectedItem.description}</p>
        <div class="flex items-center gap-1.5 mt-1.5 flex-wrap">
          <span class="text-[9px] font-bold px-1.5 py-0.5 rounded border {categoryColor(selectedItem.category)}">
            {selectedItem.category}
          </span>
          <span class="text-[9px] font-bold px-1.5 py-0.5 rounded border {dataTypeBadge(selectedItem.data_type)}">
            {selectedItem.data_type.toUpperCase()}
          </span>
          <span class="text-[9px] text-muted border border-border rounded px-1.5 py-0.5">
            {selectedItem.size}B
          </span>
        </div>
      </div>
      <div class="flex items-center gap-1.5 shrink-0">
        <Button size="sm" variant="secondary" disabled={isReading} onclick={() => onReadItem(selectedItem!)}>
          <RefreshCw class="w-3 h-3 {isReading ? 'animate-spin' : ''}" />
        </Button>
        {#if !selectedItem.read_only}
          <Button size="sm" variant="primary" onclick={onOpenWriteModal}>
            <Edit3 class="w-3 h-3 mr-1" />{$LL.qualcomm.nv.write()}
          </Button>
        {/if}
      </div>
    </div>

    <!-- Read result body -->
    <div class="p-3 space-y-3">
      {#if isReading}
        <div class="flex items-center gap-2 text-muted text-xs py-8 justify-center">
          <RefreshCw class="w-4 h-4 animate-spin" />{$LL.qualcomm.nv.reading()}
        </div>
      {:else if readResult}
        {#if readResult.success}
          <!-- ✅ Success -->
          <div class="space-y-1">
            <p class="text-[10px] text-muted uppercase font-bold">{$LL.qualcomm.nv.formattedValue()}</p>
            <div class="flex items-center gap-2">
              <p class="text-base font-black text-foreground break-all">{readResult.formatted}</p>
              <button class="text-muted hover:text-accent transition-colors shrink-0"
                onclick={() => onCopy(readResult!.formatted)}>
                <Copy class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
          <div class="space-y-1">
            <p class="text-[10px] text-muted uppercase font-bold">{$LL.qualcomm.nv.rawHex()}</p>
            <div class="flex items-start gap-2">
              <code class="text-[11px] font-mono text-accent break-all leading-relaxed flex-1
                            bg-card border border-border rounded p-2">
                {fmtHex(readResult.data_hex)}
              </code>
              <button class="text-muted hover:text-accent transition-colors mt-2 shrink-0"
                onclick={() => onCopy(readResult!.data_hex)}>
                <Copy class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-2 text-[10px]">
            <div class="p-2 bg-card border border-border rounded">
              <p class="text-muted uppercase font-bold mb-0.5">{$LL.qualcomm.nv.dataSize()}</p>
              <p class="font-bold text-foreground">{$LL.qualcomm.nv.bytes({ count: readResult.size })}</p>
            </div>
            <div class="p-2 bg-card border border-border rounded">
              <p class="text-muted uppercase font-bold mb-0.5">{$LL.qualcomm.nv.dataType()}</p>
              <p class="font-bold text-foreground">{readResult.data_type.toUpperCase()}</p>
            </div>
          </div>

        {:else if isNotAvailable}
          <!-- ℹ️ Not provisioned on this device — not an error -->
          <div class="flex flex-col items-center justify-center py-8 gap-2 text-muted">
            <MinusCircle class="w-8 h-8 opacity-30" />
            <p class="text-xs font-bold">{$LL.qualcomm.nv.notAvailable()}</p>
            <p class="text-[10px] text-center max-w-[220px] opacity-70">
              {$LL.qualcomm.nv.notAvailableBody({ id: readResult.id })}
            </p>
          </div>

        {:else}
          <!-- ❌ Real error -->
          <div class="flex items-start gap-2 p-3 bg-red-500/10 border border-red-500/30 rounded text-xs text-red-400">
            <AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
            <div>
              <p class="font-bold">{$LL.qualcomm.nv.readFailed()}</p>
              <p class="opacity-80 break-all">{readResult.error}</p>
            </div>
          </div>
        {/if}

      {:else}
        <div class="flex items-center justify-center py-8 text-muted text-xs">
          {$LL.qualcomm.nv.clickToReadA()} <RefreshCw class="w-3 h-3 mx-1" /> {$LL.qualcomm.nv.clickToReadB()}
        </div>
      {/if}
    </div>
  {/if}
</div>
