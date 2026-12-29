<script lang="ts">
  import { Sparkles, Layers, LayoutGrid, PanelLeft } from '@lucide/svelte'
  import { themeStore } from '../../../stores/theme.svelte'
  import { navigationStore } from '../../../stores/navigation.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { UIStyle } from '../../../types/common'

  function selectStyle(style: UIStyle) {
    themeStore.setStyle(style)
  }
</script>

<!-- Section 2: Navigation Layout (Top Bar vs Sidebar) -->
<div class="space-y-1.5">
  <span class="text-[11px] font-bold uppercase text-muted tracking-wider flex items-center gap-1.5">
    <LayoutGrid class="w-3.5 h-3.5 text-accent" />
    {$LL.appearance.navLayout()}
  </span>
  <div class="grid grid-cols-2 gap-2 bg-card-sub p-1 border border-border rounded-lg">
    <button
      type="button"
      class="flex items-center justify-center gap-2 py-2 px-3 rounded text-xs font-bold transition-all cursor-pointer {navigationStore.layout === 'topbar' ? 'bg-accent text-accent-text shadow-neobrutal-sm' : 'text-muted hover:text-foreground'}"
      onclick={() => navigationStore.setLayout('topbar')}
    >
      <LayoutGrid class="w-3.5 h-3.5" />
      <span>{$LL.appearance.layoutTopbar()}</span>
    </button>
    <button
      type="button"
      class="flex items-center justify-center gap-2 py-2 px-3 rounded text-xs font-bold transition-all cursor-pointer {navigationStore.layout === 'sidebar' ? 'bg-accent text-accent-text shadow-neobrutal-sm' : 'text-muted hover:text-foreground'}"
      onclick={() => navigationStore.setLayout('sidebar')}
    >
      <PanelLeft class="w-3.5 h-3.5" />
      <span>{$LL.appearance.layoutSidebar()}</span>
    </button>
  </div>
</div>

{#if !themeStore.isNeobrutalTheme()}
<!-- Section 3: UI Paradigm Style (Modern vs Glass) -->
<div class="space-y-1.5">
  <span class="text-[11px] font-bold uppercase text-muted tracking-wider flex items-center gap-1.5">
    <Layers class="w-3.5 h-3.5 text-accent" />
    {$LL.appearance.uiStyle()}
  </span>
  <div class="grid grid-cols-2 gap-2 bg-card-sub p-1 border border-border rounded-lg">
    <button
      type="button"
      class="flex flex-col items-center justify-center py-2 px-3 rounded text-xs font-bold transition-all cursor-pointer {themeStore.currentStyle === 'modern' ? 'bg-accent text-accent-text shadow-neobrutal-sm' : 'text-muted hover:text-foreground'}"
      onclick={() => selectStyle('modern')}
    >
      <span>{$LL.appearance.styleModern()}</span>
      <span class="text-[10px] font-normal opacity-80">{$LL.appearance.styleModernDesc()}</span>
    </button>
    <button
      type="button"
      class="flex flex-col items-center justify-center py-2 px-3 rounded text-xs font-bold transition-all cursor-pointer {themeStore.currentStyle === 'glass' ? 'bg-accent text-accent-text shadow-neobrutal-sm' : 'text-muted hover:text-foreground'}"
      onclick={() => selectStyle('glass')}
    >
      <span>{$LL.appearance.styleGlass()}</span>
      <span class="text-[10px] font-normal opacity-80">{$LL.appearance.styleGlassDesc()}</span>
    </button>
  </div>
</div>
{:else}
<div class="p-3 bg-card-sub border border-border rounded-lg text-[11px] text-muted">
  {$LL.appearance.neoLockedNote()}
</div>
{/if}

<!-- Sakuga FX (all themes) -->
<div class="space-y-1.5">
  <span class="text-[11px] font-bold uppercase text-muted tracking-wider flex items-center gap-1.5">
    <Sparkles class="w-3.5 h-3.5 text-accent" />
    {$LL.appearance.sakugaFx()}
  </span>
  <div class="flex items-center justify-between gap-3 p-2.5 bg-card-sub border border-border rounded-lg">
    <div class="min-w-0">
      <div class="text-xs font-bold text-foreground">{$LL.appearance.sakugaFxTitle()}</div>
      <p class="text-[10px] text-muted">{$LL.appearance.sakugaFxDesc()}</p>
    </div>
    <button
      type="button"
      role="switch"
      aria-checked={themeStore.sakugaFx}
      aria-label={$LL.appearance.sakugaFx()}
      class="shrink-0 w-11 h-6 rounded-full border-2 border-border transition-colors cursor-pointer relative {themeStore.sakugaFx ? 'bg-accent' : 'bg-card'}"
      onclick={() => themeStore.setSakugaFx(!themeStore.sakugaFx)}
    >
      <span class="absolute top-0.5 w-4 h-4 rounded-full bg-white border border-black/20 transition-all {themeStore.sakugaFx ? 'left-[22px]' : 'left-0.5'}"></span>
    </button>
  </div>
</div>
