<script lang="ts">
  import { Palette, Check, X, Sliders, Lock } from '@lucide/svelte'
  import { themeStore } from '../../stores/theme.svelte'
  import { toastStore } from '../../stores/toast.svelte'
  import { LL } from '../../i18n/i18n-svelte'
  import { request } from '../../api/client'
  import type { WallpaperItem } from '../../types/common'
  import Button from '../ui/Button.svelte'
  import SakugaButton from '../ui/SakugaButton.svelte'
  import type { ThemeOption, WallpaperPreset } from './appearance/types'
  import AppearanceThemeSection from './appearance/AppearanceThemeSection.svelte'
  import AppearanceLayoutSection from './appearance/AppearanceLayoutSection.svelte'
  import AppearanceNeoTuningSection from './appearance/AppearanceNeoTuningSection.svelte'
  import AppearanceGlassTuningSection from './appearance/AppearanceGlassTuningSection.svelte'
  import AppearanceLoginWallpaperSection from './appearance/AppearanceLoginWallpaperSection.svelte'

  interface Props {
    open?: boolean
    onclose?: () => void
  }

  let { open = false, onclose }: Props = $props()

  const isOpen = $derived(open || themeStore.showAppearanceModal)

  function handleClose() {
    onclose?.()
    themeStore.closeAppearanceModal()
  }

  // Theme names/taglines come from the locale so they follow the language.
  const themes = $derived.by((): ThemeOption[] => [
    {
      id: 'dark',
      name: $LL.appearance.themes.dark.name(),
      tagline: $LL.appearance.themes.dark.tagline(),
      bg: '#090d16',
      card: '#131927',
      border: '#2a3449',
      accent: '#7c3aed',
      text: '#f8fafc',
    },
    {
      id: 'light',
      name: $LL.appearance.themes.light.name(),
      tagline: $LL.appearance.themes.light.tagline(),
      bg: '#f4f6fa',
      card: '#ffffff',
      border: '#0f172a',
      accent: '#2563eb',
      text: '#0f172a',
    },
    {
      id: 'neobrutalism-light',
      name: $LL.appearance.themes.neobrutalismLight.name(),
      tagline: $LL.appearance.themes.neobrutalismLight.tagline(),
      bg: '#fff6e8',
      card: '#fffdf8',
      border: '#17151a',
      accent: '#ff5ca8',
      text: '#17151a',
    },
    {
      id: 'neobrutalism',
      name: $LL.appearance.themes.neobrutalism.name(),
      tagline: $LL.appearance.themes.neobrutalism.tagline(),
      bg: '#18151e',
      card: '#24202b',
      border: '#0d0b10',
      accent: '#ffe14a',
      text: '#fffaf4',
    },
  ])

  // Footer style name, translated like the style buttons.
  const styleName = $derived.by(() => {
    if (themeStore.currentStyle === 'modern') return $LL.appearance.styleModern()
    if (themeStore.currentStyle === 'glass') return $LL.appearance.styleGlass()
    return $LL.appearance.styleNeobrutal()
  })

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape' && isOpen) {
      handleClose()
    }
  }

  let wallpapers = $state<WallpaperItem[]>([])
  let isLoadingWallpapers = $state(false)
  let isUploading = $state(false)
  let showAdvancedTuning = $state(false)
  let showLoginWallpaper = $state(false)

  const PRESETS = $derived.by((): WallpaperPreset[] => [
    { id: 'preset:none', name: $LL.appearance.presets.none(), preview: 'linear-gradient(135deg, rgba(255,255,255,0.05), rgba(255,255,255,0.02))' },
    { id: 'preset:cyber-neon', name: $LL.appearance.presets.cyberNeon(), preview: 'linear-gradient(135deg, #0d0f18, #1a102f, #0d273a)' },
    { id: 'preset:aurora-mesh', name: $LL.appearance.presets.auroraMesh(), preview: 'linear-gradient(135deg, #120b29, #172554, #3b0764, #042f2e)' },
    { id: 'preset:sunset-glow', name: $LL.appearance.presets.sunsetGlow(), preview: 'linear-gradient(135deg, #1b0a2a, #3d1445, #5e1c43)' },
    { id: 'preset:dark-velvet', name: $LL.appearance.presets.darkVelvet(), preview: 'linear-gradient(160deg, #18151e, #2b1f38, #110e16)' },
  ])

  async function loadWallpapers() {
    isLoadingWallpapers = true
    try {
      const res = await request<{ success: boolean; data: WallpaperItem[] }>('/api/theme/wallpapers')
      if (res && res.success && Array.isArray(res.data)) {
        wallpapers = res.data
      }
    } catch (err) {
      console.error('Failed to load wallpapers', err)
    } finally {
      isLoadingWallpapers = false
    }
  }

  $effect(() => {
    if (isOpen) {
      loadWallpapers()
    }
  })

  async function handleUploadWallpaper(e: Event) {
    const input = e.target as HTMLInputElement
    if (!input.files || input.files.length === 0) return
    const file = input.files[0]
    isUploading = true
    try {
      const fd = new FormData()
      fd.append('file', file)
      const res = await request<{ success: boolean; data: WallpaperItem }>('/api/theme/wallpapers/upload', {
        method: 'POST',
        body: fd,
      })
      if (res && res.success && res.data) {
        wallpapers = [res.data, ...wallpapers]
        themeStore.setActiveWallpaper(res.data.url)
        toastStore.success($LL.appearance.wallpaperUploaded({ name: res.data.name }))
      }
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : $LL.appearance.uploadFailed()
      toastStore.error(msg)
    } finally {
      isUploading = false
      input.value = ''
    }
  }

  async function handleDeleteWallpaper(item: WallpaperItem, e: MouseEvent) {
    e.stopPropagation()
    if (!confirm($LL.appearance.deleteConfirm({ name: item.name }))) return
    try {
      await request(`/api/theme/wallpapers/delete?id=${encodeURIComponent(item.id)}`, { method: 'DELETE' })
      wallpapers = wallpapers.filter((w) => w.id !== item.id)
      if (themeStore.activeWallpaper === item.url) {
        themeStore.setActiveWallpaper('')
      }
      toastStore.success($LL.appearance.wallpaperDeleted({ name: item.name }))
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : $LL.appearance.deleteFailed()
      toastStore.error(msg)
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} />

{#if isOpen}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-4 overflow-y-auto">
    <!-- Backdrop -->
    <div
      class="fixed inset-0 bg-black/80 backdrop-blur-sm transition-opacity"
      onclick={handleClose}
    ></div>

    <!-- Modal Dialog Window -->
    <div
      class="neo-card relative w-full max-w-xl bg-card border-2 border-border p-4 sm:p-5 z-10 space-y-4 max-h-[92vh] overflow-y-auto my-auto shadow-2xl text-foreground font-mono"
    >
      <!-- Header -->
      <div class="flex items-center justify-between border-b border-border pb-3">
        <div class="flex items-center gap-2.5">
          <div class="w-8 h-8 rounded bg-accent/15 text-accent border border-accent/30 flex items-center justify-center">
            <Palette class="w-4 h-4" />
          </div>
          <div>
            <h2 class="text-sm font-bold uppercase tracking-wider text-foreground">
              {$LL.appearance.title()}
            </h2>
            <p class="text-[10px] text-muted">{$LL.appearance.subtitle()}</p>
          </div>
        </div>

        <button
          type="button"
          class="p-1 rounded border border-border text-muted hover:text-foreground hover:border-accent cursor-pointer transition-colors"
          onclick={handleClose}
          aria-label={$LL.common.close()}
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <AppearanceThemeSection {themes} />

      <AppearanceLayoutSection />

      <!-- Advanced Tuning (collapsed by default) -->
      {#if themeStore.currentStyle === 'neobrutal' || themeStore.currentStyle === 'glass'}
      <button
        type="button"
        class="w-full flex items-center justify-between p-2.5 bg-card-sub border border-border rounded-lg text-xs font-bold text-foreground hover:border-accent transition-colors cursor-pointer"
        onclick={() => showAdvancedTuning = !showAdvancedTuning}
      >
        <span class="flex items-center gap-1.5">
          <Sliders class="w-3.5 h-3.5 text-accent" />
          {$LL.appearance.advancedTuning()}
        </span>
        <span class="text-muted">{showAdvancedTuning ? $LL.common.close() : $LL.common.open()}</span>
      </button>
      {/if}

      {#if showAdvancedTuning && themeStore.currentStyle === 'neobrutal'}
        <AppearanceNeoTuningSection />
      {/if}

      {#if showAdvancedTuning && themeStore.currentStyle === 'glass'}
        <AppearanceGlassTuningSection
          presets={PRESETS}
          {wallpapers}
          {isUploading}
          onUpload={handleUploadWallpaper}
          onDelete={handleDeleteWallpaper}
        />
      {/if}

      <!-- Login Screen Wallpaper (collapsed by default) -->
      <button
        type="button"
        class="w-full flex items-center justify-between p-2.5 bg-card-sub border border-border rounded-lg text-xs font-bold text-foreground hover:border-accent transition-colors cursor-pointer"
        onclick={() => showLoginWallpaper = !showLoginWallpaper}
      >
        <span class="flex items-center gap-1.5">
          <Lock class="w-3.5 h-3.5 text-accent" />
          {$LL.appearance.loginWallpaper()}
        </span>
        <span class="text-muted">{showLoginWallpaper ? $LL.common.close() : $LL.common.open()}</span>
      </button>
      {#if showLoginWallpaper}
        <AppearanceLoginWallpaperSection
          presets={PRESETS}
          {wallpapers}
          {isUploading}
          onUpload={handleUploadWallpaper}
          onDelete={handleDeleteWallpaper}
        />
      {/if}

      <!-- Footer: Summary and Done Button -->
      <div class="flex items-center justify-between pt-3 border-t border-border">
        <span class="text-[11px] text-muted">
          {$LL.appearance.activeLabel()} <strong class="text-foreground">{themes.find((t) => t.id === themeStore.currentTheme)?.name}</strong> ({styleName})
        </span>
        {#if themeStore.useSakugaControls()}
          <SakugaButton onclick={handleClose}>{$LL.common.doneApply()}</SakugaButton>
        {:else}
          <Button variant="primary" size="sm" onclick={handleClose}>
            <Check class="w-3.5 h-3.5 mr-1" />
            <span>{$LL.common.doneApply()}</span>
          </Button>
        {/if}
      </div>
    </div>
  </div>
{/if}
