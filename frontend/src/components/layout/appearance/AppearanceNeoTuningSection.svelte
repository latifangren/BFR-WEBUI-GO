<script lang="ts">
  import { Sliders, RotateCcw } from '@lucide/svelte'
  import { themeStore } from '../../../stores/theme.svelte'
  import { toastStore } from '../../../stores/toast.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import SakugaSlider from '../../ui/SakugaSlider.svelte'
</script>

<!-- Section 2.4: Neobrutalism Extended Tuning -->
<div class="p-3.5 bg-card-sub border border-border rounded-xl space-y-3.5">
  <div class="flex items-center justify-between border-b border-border/50 pb-2">
    <span class="text-xs font-bold uppercase text-foreground flex items-center gap-1.5">
      <Sliders class="w-3.5 h-3.5 text-accent" />
      {$LL.appearance.neoTuning()}
    </span>
    <button
      type="button"
      class="inline-flex items-center gap-1 text-[10px] font-bold py-1 px-2 rounded bg-card hover:bg-card-sub text-muted hover:text-foreground border border-border transition-colors cursor-pointer"
      title={$LL.appearance.resetNeoTitle()}
      onclick={() => {
        themeStore.resetNeobrutalSettings()
        toastStore.success($LL.appearance.neoResetToast())
      }}
    >
      <RotateCcw class="w-2.5 h-2.5" />
      <span>{$LL.appearance.resetDefault()}</span>
    </button>
  </div>

  <!-- Sliders Grid (4 sliders) -->
  <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
    <!-- Shadow Depth -->
    <div class="space-y-1">
      <div class="flex justify-between text-[10px]">
        <span class="text-muted font-bold">{$LL.appearance.shadow()}</span>
        <span class="text-accent font-mono font-bold">{themeStore.neoShadowSize}px</span>
      </div>
      {#if themeStore.useSakugaControls()}
        <SakugaSlider value={themeStore.neoShadowSize} min={0} max={8} step={1} oninput={(e) => themeStore.setNeoShadowSize(Number((e.target as HTMLInputElement).value))} />
      {:else}
      <input
        type="range"
        min="0"
        max="8"
        step="1"
        value={themeStore.neoShadowSize}
        oninput={(e) => themeStore.setNeoShadowSize(Number((e.target as HTMLInputElement).value))}
        class="w-full accent-accent cursor-pointer"
      />
      {/if}
    </div>

    <!-- Border Thickness -->
    <div class="space-y-1">
      <div class="flex justify-between text-[10px]">
        <span class="text-muted font-bold">{$LL.appearance.border()}</span>
        <span class="text-accent font-mono font-bold">{themeStore.neoBorderWidth}px</span>
      </div>
      {#if themeStore.useSakugaControls()}
        <SakugaSlider value={themeStore.neoBorderWidth} min={1} max={4} step={1} oninput={(e) => themeStore.setNeoBorderWidth(Number((e.target as HTMLInputElement).value))} />
      {:else}
      <input
        type="range"
        min="1"
        max="4"
        step="1"
        value={themeStore.neoBorderWidth}
        oninput={(e) => themeStore.setNeoBorderWidth(Number((e.target as HTMLInputElement).value))}
        class="w-full accent-accent cursor-pointer"
      />
      {/if}
    </div>

    <!-- Corner Radius -->
    <div class="space-y-1">
      <div class="flex justify-between text-[10px]">
        <span class="text-muted font-bold">{$LL.appearance.radius()}</span>
        <span class="text-accent font-mono font-bold">{themeStore.neoRadius}px</span>
      </div>
      {#if themeStore.useSakugaControls()}
        <SakugaSlider value={themeStore.neoRadius} min={0} max={14} step={1} oninput={(e) => themeStore.setNeoRadius(Number((e.target as HTMLInputElement).value))} />
      {:else}
      <input
        type="range"
        min="0"
        max="14"
        step="1"
        value={themeStore.neoRadius}
        oninput={(e) => themeStore.setNeoRadius(Number((e.target as HTMLInputElement).value))}
        class="w-full accent-accent cursor-pointer"
      />
      {/if}
    </div>

    <!-- Press Depth -->
    <div class="space-y-1">
      <div class="flex justify-between text-[10px]">
        <span class="text-muted font-bold">{$LL.appearance.clickPop()}</span>
        <span class="text-accent font-mono font-bold">{themeStore.neoPressDepth}px</span>
      </div>
      {#if themeStore.useSakugaControls()}
        <SakugaSlider value={themeStore.neoPressDepth} min={1} max={4} step={1} oninput={(e) => themeStore.setNeoPressDepth(Number((e.target as HTMLInputElement).value))} />
      {:else}
      <input
        type="range"
        min="1"
        max="4"
        step="1"
        value={themeStore.neoPressDepth}
        oninput={(e) => themeStore.setNeoPressDepth(Number((e.target as HTMLInputElement).value))}
        class="w-full accent-accent cursor-pointer"
      />
      {/if}
    </div>
  </div>

  <!-- Pattern Texture Options -->
  <div class="space-y-2 pt-1 border-t border-border/50">
    <div class="flex items-center justify-between">
      <span class="text-[11px] font-bold uppercase text-muted">{$LL.appearance.patternTexture()}</span>
      <div class="flex items-center gap-2">
        <span class="text-[10px] text-muted">{$LL.appearance.opacity()}</span>
        <span class="text-[10px] font-mono text-accent font-bold">{Math.round(themeStore.neoPatternOpacity * 100)}%</span>
        {#if themeStore.useSakugaControls()}
          <SakugaSlider value={themeStore.neoPatternOpacity} min={0} max={0.12} step={0.01} oninput={(e) => themeStore.setNeoPatternOpacity(Number((e.target as HTMLInputElement).value))} />
        {:else}
        <input
          type="range"
          min="0"
          max="0.12"
          step="0.01"
          value={themeStore.neoPatternOpacity}
          oninput={(e) => themeStore.setNeoPatternOpacity(Number((e.target as HTMLInputElement).value))}
          class="w-20 accent-accent cursor-pointer"
        />
        {/if}
      </div>
    </div>

    <div class="grid grid-cols-3 gap-2">
      <button
        type="button"
        class="py-1.5 px-2 rounded-lg border text-xs font-bold transition-all cursor-pointer {themeStore.neoPattern === 'dots' ? 'bg-accent text-accent-text border-accent shadow-neobrutal-sm' : 'bg-card text-muted hover:text-foreground border-border'}"
        onclick={() => themeStore.setNeoPattern('dots')}
      >
        {$LL.appearance.patternDots()}
      </button>
      <button
        type="button"
        class="py-1.5 px-2 rounded-lg border text-xs font-bold transition-all cursor-pointer {themeStore.neoPattern === 'grid' ? 'bg-accent text-accent-text border-accent shadow-neobrutal-sm' : 'bg-card text-muted hover:text-foreground border-border'}"
        onclick={() => themeStore.setNeoPattern('grid')}
      >
        {$LL.appearance.patternGrid()}
      </button>
      <button
        type="button"
        class="py-1.5 px-2 rounded-lg border text-xs font-bold transition-all cursor-pointer {themeStore.neoPattern === 'none' ? 'bg-accent text-accent-text border-accent shadow-neobrutal-sm' : 'bg-card text-muted hover:text-foreground border-border'}"
        onclick={() => themeStore.setNeoPattern('none')}
      >
        {$LL.appearance.patternPlain()}
      </button>
    </div>
  </div>
</div>
