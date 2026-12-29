<script lang="ts">
  import { Palette, Sparkles, Check, RotateCcw, Languages } from '@lucide/svelte'
  import { themeStore } from '../../../stores/theme.svelte'
  import { locale, LL, setLocale } from '../../../i18n/i18n-svelte'
  import { loadLocaleAsync } from '../../../i18n/i18n-util.async'
  import type { ThemeMode } from '../../../types/common'
  import type { ThemeOption } from './types'

  interface Props {
    themes: ThemeOption[]
  }

  let { themes }: Props = $props()

  async function selectLanguage(lang: 'en' | 'id') {
    try {
      await loadLocaleAsync(lang)
    } catch {
      // A failed chunk keeps the current locale; never block the switcher.
    }
    setLocale(lang)
    try {
      localStorage.setItem('locale', lang)
    } catch {
      // Private mode etc. — the choice just won't persist.
    }
  }

  function selectTheme(theme: ThemeMode) {
    themeStore.setTheme(theme)
  }

  // Accent picker presets: the pop colors already used across the themes.
  const ACCENT_PRESETS = $derived.by(() => [
    { name: $LL.appearance.accentPresets.pink(), hex: '#ff5ca8' },
    { name: $LL.appearance.accentPresets.yellow(), hex: '#ffe14a' },
    { name: $LL.appearance.accentPresets.cyan(), hex: '#55dfff' },
    { name: $LL.appearance.accentPresets.lime(), hex: '#b8f34a' },
    { name: $LL.appearance.accentPresets.purple(), hex: '#9b7cff' },
    { name: $LL.appearance.accentPresets.orange(), hex: '#ff9955' },
  ])

  // The accent actually shown: the custom override when set, otherwise the
  // active theme's own accent.
  const effectiveAccent = $derived(
    themeStore.customAccent ||
      themes.find((t) => t.id === themeStore.currentTheme)?.accent ||
      '#ffe14a',
  )
</script>

<!-- Section 1: Color Themes (4 Palettes) -->
<div class="space-y-1.5">
  <span class="text-[11px] font-bold uppercase text-muted tracking-wider flex items-center gap-1.5">
    <Sparkles class="w-3.5 h-3.5 text-accent" />
    {$LL.appearance.colorThemes({ count: themes.length })}
  </span>
  <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
    {#each themes as t}
      {@const isSelected = themeStore.currentTheme === t.id}
      <button
        type="button"
        class="p-2.5 rounded-lg border-2 text-left transition-all cursor-pointer relative flex flex-col justify-between gap-1.5 {isSelected ? 'border-accent bg-accent/10 shadow-neobrutal-sm' : 'border-border bg-card-sub hover:border-accent/60'}"
        onclick={() => selectTheme(t.id)}
      >
        <div class="flex items-center justify-between">
          <!-- 3 Color Swatches -->
          <div class="flex items-center gap-1">
            <span class="w-3.5 h-3.5 rounded-full border border-black/20 shrink-0" style="background-color: {t.bg};"></span>
            <span class="w-3.5 h-3.5 rounded-full border border-black/20 shrink-0" style="background-color: {t.card};"></span>
            <span class="w-3.5 h-3.5 rounded-full border border-black/20 shrink-0" style="background-color: {isSelected && themeStore.customAccent ? themeStore.customAccent : t.accent};"></span>
          </div>
          {#if isSelected}
            <span class="w-4 h-4 rounded-full bg-accent text-accent-text flex items-center justify-center text-[10px] font-black">
              <Check class="w-2.5 h-2.5" />
            </span>
          {/if}
        </div>
        <div class="font-bold text-xs text-foreground truncate">
          {t.name}
        </div>
      </button>
    {/each}
  </div>
</div>

<!-- Section 1a: Language -->
<div class="space-y-1.5">
  <span class="text-[11px] font-bold uppercase text-muted tracking-wider flex items-center gap-1.5">
    <Languages class="w-3.5 h-3.5 text-accent" />
    {$LL.appearance.language()}
  </span>
  <p class="text-[10px] text-muted">{$LL.appearance.languageDesc()}</p>
  <div class="grid grid-cols-2 gap-2 bg-card-sub p-1 border border-border rounded-lg">
    <button
      type="button"
      class="flex items-center justify-center gap-2 py-2 px-3 rounded text-xs font-bold transition-all cursor-pointer {$locale === 'en' ? 'bg-accent text-accent-text shadow-neobrutal-sm' : 'text-muted hover:text-foreground'}"
      onclick={() => selectLanguage('en')}
    >
      <span>{$LL.appearance.languageEnglish()}</span>
      {#if $locale === 'en'}
        <Check class="w-3.5 h-3.5" />
      {/if}
    </button>
    <button
      type="button"
      class="flex items-center justify-center gap-2 py-2 px-3 rounded text-xs font-bold transition-all cursor-pointer {$locale === 'id' ? 'bg-accent text-accent-text shadow-neobrutal-sm' : 'text-muted hover:text-foreground'}"
      onclick={() => selectLanguage('id')}
    >
      <span>{$LL.appearance.languageIndonesian()}</span>
      {#if $locale === 'id'}
        <Check class="w-3.5 h-3.5" />
      {/if}
    </button>
  </div>
</div>

<!-- Section 1b: Accent Color (all themes) -->
<div class="space-y-1.5">
  <span class="text-[11px] font-bold uppercase text-muted tracking-wider flex items-center gap-1.5">
    <Palette class="w-3.5 h-3.5 text-accent" />
    {$LL.appearance.accentColor()}
  </span>
  <div class="p-2.5 bg-card-sub border border-border rounded-lg space-y-2.5">
    <div class="flex items-center gap-3">
      <!-- Native color picker (swatch preview) -->
      <label
        class="relative shrink-0 w-10 h-10 rounded-lg border-2 border-border overflow-hidden cursor-pointer"
        style="background-color: {effectiveAccent};"
        title={$LL.appearance.pickAccent()}
      >
        <input
          type="color"
          value={effectiveAccent}
          oninput={(e) => themeStore.setCustomAccent((e.target as HTMLInputElement).value)}
          class="absolute inset-0 w-full h-full opacity-0 cursor-pointer"
          aria-label={$LL.appearance.pickAccent()}
        />
      </label>
      <div class="min-w-0 flex-1">
        <div class="text-xs font-bold text-foreground">
          {themeStore.customAccent ? $LL.appearance.customAccent() : $LL.appearance.themeDefaultAccent()}
        </div>
        <p class="text-[10px] text-muted">
          {themeStore.customAccent
            ? $LL.appearance.customAccentNote()
            : $LL.appearance.defaultAccentNote()}
        </p>
      </div>
      <span class="font-mono text-xs font-bold text-accent uppercase">{effectiveAccent}</span>
      {#if themeStore.customAccent}
        <button
          type="button"
          class="inline-flex items-center gap-1 text-[10px] font-bold py-1 px-2 rounded bg-card hover:bg-card-sub text-muted hover:text-foreground border border-border transition-colors cursor-pointer"
          title={$LL.appearance.resetAccentTitle()}
          onclick={() => themeStore.setCustomAccent(null)}
        >
          <RotateCcw class="w-2.5 h-2.5" />
          <span>{$LL.common.reset()}</span>
        </button>
      {/if}
    </div>
    <!-- Preset swatches -->
    <div class="flex items-center gap-1.5">
      {#each ACCENT_PRESETS as preset}
        <button
          type="button"
          class="w-7 h-7 rounded-full border-2 cursor-pointer transition-transform hover:scale-110 {themeStore.customAccent === preset.hex
            ? 'border-foreground scale-110'
            : 'border-black/20'}"
          style="background-color: {preset.hex};"
          title={preset.name}
          aria-label={$LL.appearance.accentPresetAria({ name: preset.name })}
          onclick={() => themeStore.setCustomAccent(preset.hex)}
        ></button>
      {/each}
    </div>
  </div>
</div>
