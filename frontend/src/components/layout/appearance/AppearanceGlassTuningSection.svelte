<script lang="ts">
  import { Check, Upload, Trash2, Sliders, Image, Loader2 } from '@lucide/svelte'
  import { themeStore } from '../../../stores/theme.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { WallpaperItem } from '../../../types/common'
  import SakugaSlider from '../../ui/SakugaSlider.svelte'
  import type { WallpaperPreset } from './types'

  interface Props {
    presets: WallpaperPreset[]
    wallpapers: WallpaperItem[]
    isUploading: boolean
    onUpload: (e: Event) => void
    onDelete: (item: WallpaperItem, e: MouseEvent) => void
  }

  let { presets, wallpapers, isUploading, onUpload, onDelete }: Props = $props()
</script>

<!-- Section 2.5: Glassmorphism Customizer (Only shown when Glass style active) -->
<div class="p-3.5 bg-card-sub border border-border rounded-xl space-y-3.5">
  <div class="flex items-center justify-between border-b border-border/50 pb-2">
    <span class="text-xs font-bold uppercase text-foreground flex items-center gap-1.5">
      <Sliders class="w-3.5 h-3.5 text-accent" />
      {$LL.appearance.glassTuning()}
    </span>
    <span class="text-[10px] text-muted">{$LL.appearance.perDevice()}</span>
  </div>

  <!-- Sliders Grid -->
  <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
    <!-- Blur Slider -->
    <div class="space-y-1">
      <div class="flex justify-between text-[10px]">
        <span class="text-muted font-bold">{$LL.appearance.blurAmount()}</span>
        <span class="text-accent font-mono font-bold">{themeStore.glassBlur}px</span>
      </div>
      {#if themeStore.useSakugaControls()}
        <SakugaSlider value={themeStore.glassBlur} min={4} max={32} step={2} oninput={(e) => themeStore.setGlassBlur(Number((e.target as HTMLInputElement).value))} />
      {:else}
      <input
        type="range"
        min="4"
        max="32"
        step="2"
        value={themeStore.glassBlur}
        oninput={(e) => themeStore.setGlassBlur(Number((e.target as HTMLInputElement).value))}
        class="w-full accent-accent cursor-pointer"
      />
      {/if}
    </div>

    <!-- Opacity Slider -->
    <div class="space-y-1">
      <div class="flex justify-between text-[10px]">
        <span class="text-muted font-bold">{$LL.appearance.cardOpacity()}</span>
        <span class="text-accent font-mono font-bold">{Math.round(themeStore.glassOpacity * 100)}%</span>
      </div>
      {#if themeStore.useSakugaControls()}
        <SakugaSlider value={themeStore.glassOpacity} min={0.2} max={0.95} step={0.05} oninput={(e) => themeStore.setGlassOpacity(Number((e.target as HTMLInputElement).value))} />
      {:else}
      <input
        type="range"
        min="0.2"
        max="0.95"
        step="0.05"
        value={themeStore.glassOpacity}
        oninput={(e) => themeStore.setGlassOpacity(Number((e.target as HTMLInputElement).value))}
        class="w-full accent-accent cursor-pointer"
      />
      {/if}
    </div>

    <!-- Dim Slider -->
    <div class="space-y-1">
      <div class="flex justify-between text-[10px]">
        <span class="text-muted font-bold">{$LL.appearance.wallpaperDim()}</span>
        <span class="text-accent font-mono font-bold">{Math.round(themeStore.glassDim * 100)}%</span>
      </div>
      {#if themeStore.useSakugaControls()}
        <SakugaSlider value={themeStore.glassDim} min={0.2} max={1} step={0.05} oninput={(e) => themeStore.setGlassDim(Number((e.target as HTMLInputElement).value))} />
      {:else}
      <input
        type="range"
        min="0.2"
        max="1.0"
        step="0.05"
        value={themeStore.glassDim}
        oninput={(e) => themeStore.setGlassDim(Number((e.target as HTMLInputElement).value))}
        class="w-full accent-accent cursor-pointer"
      />
      {/if}
    </div>
  </div>

  <!-- Wallpaper Gallery & Presets -->
  <div class="space-y-2 pt-1 border-t border-border/50">
    <div class="flex items-center justify-between">
      <span class="text-[11px] font-bold uppercase text-muted flex items-center gap-1.5">
        <Image class="w-3.5 h-3.5 text-accent" />
        {$LL.appearance.activeWallpaper()}
      </span>

      <!-- Upload Button -->
      <label class="cursor-pointer inline-flex items-center gap-1.5 text-[10px] font-bold py-1 px-2.5 rounded bg-accent/20 hover:bg-accent/30 text-accent border border-accent/40 transition-colors">
        {#if isUploading}
          <Loader2 class="w-3 h-3 animate-spin" />
          <span>{$LL.common.uploading()}</span>
        {:else}
          <Upload class="w-3 h-3" />
          <span>{$LL.appearance.uploadNew()}</span>
        {/if}
        <input
          type="file"
          accept="image/png,image/jpeg,image/webp,image/gif,image/avif,image/jfif,image/bmp"
          class="hidden"
          onchange={onUpload}
          disabled={isUploading}
        />
      </label>
    </div>

    <!-- Preset / Uploaded Grid -->
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 max-h-48 overflow-y-auto pr-1">
      <!-- Presets -->
      {#each presets as preset}
        {@const isSelected = themeStore.activeWallpaper === preset.id || (!themeStore.activeWallpaper && preset.id === 'preset:none')}
        <button
          type="button"
          class="relative flex flex-col items-center justify-center h-16 rounded-lg border-2 transition-all overflow-hidden p-1 text-center cursor-pointer {isSelected ? 'border-accent shadow-neobrutal-sm' : 'border-border/60 hover:border-border'}"
          style="background: {preset.preview}; background-size: cover;"
          onclick={() => themeStore.setActiveWallpaper(preset.id)}
        >
          <span class="text-[10px] font-bold bg-black/60 px-1.5 py-0.5 rounded text-white">
            {preset.name}
          </span>
          {#if isSelected}
            <div class="absolute top-1 right-1 w-4 h-4 bg-accent text-accent-text rounded-full flex items-center justify-center">
              <Check class="w-2.5 h-2.5" />
            </div>
          {/if}
        </button>
      {/each}

      <!-- Uploaded Wallpapers from HP / Server -->
      {#each wallpapers as item}
        {@const isSelected = themeStore.activeWallpaper === item.url}
        <div
          class="group relative flex flex-col items-center justify-end h-16 rounded-lg border-2 transition-all overflow-hidden p-1 text-center cursor-pointer {isSelected ? 'border-accent shadow-neobrutal-sm' : 'border-border/60 hover:border-border'}"
          style="background-image: url('{item.url}'); background-size: cover; background-position: center;"
          onclick={() => themeStore.setActiveWallpaper(item.url)}
          role="button"
          tabindex="0"
          onkeydown={(e) => e.key === 'Enter' && themeStore.setActiveWallpaper(item.url)}
        >
          <span class="text-[9px] font-bold bg-black/70 px-1.5 py-0.5 rounded text-white truncate max-w-full">
            {item.name}
          </span>

          {#if isSelected}
            <div class="absolute top-1 right-1 w-4 h-4 bg-accent text-accent-text rounded-full flex items-center justify-center">
              <Check class="w-2.5 h-2.5" />
            </div>
          {/if}

          <!-- Delete Button -->
          <button
            type="button"
            class="absolute top-1 left-1 w-5 h-5 bg-red-600/90 hover:bg-red-600 text-white rounded flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity cursor-pointer shadow"
            title={$LL.appearance.deleteWallpaperTitle()}
            onclick={(e) => onDelete(item, e)}
          >
            <Trash2 class="w-3 h-3" />
          </button>
        </div>
      {/each}
    </div>
  </div>
</div>
