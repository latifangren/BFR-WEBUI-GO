<script lang="ts">
  import Card from '../../ui/Card.svelte'
  import SakugaCheckbox from '../../ui/SakugaCheckbox.svelte'
  import { themeStore } from '../../../stores/theme.svelte'
  import { LL } from '../../../i18n/i18n-svelte'

  interface Props {
    maxSize: number
    bitRate: number
    customBitrateMbps: number
    maxFps: number
    displayId: number
    turnScreenOff: boolean
    stayAwake: boolean
    onSettingModified: () => void
  }

  let {
    maxSize = $bindable(),
    bitRate = $bindable(),
    customBitrateMbps = $bindable(),
    maxFps = $bindable(),
    displayId = $bindable(),
    turnScreenOff = $bindable(),
    stayAwake = $bindable(),
    onSettingModified,
  }: Props = $props()

  // Resolution options
  const resolutionOptions = $derived([
    { label: 'Native 1:1', value: 0, desc: $LL.scrcpy.stream.nativeDesc() },
    { label: '1440p', value: 2560, desc: 'Ultra (2560)' },
    { label: '1080p', value: 1920, desc: 'FHD (1920)' },
    { label: '720p', value: 1280, desc: 'HD (1280)' },
    { label: '540p', value: 960, desc: $LL.scrcpy.stream.fastDesc() },
  ])

  // Bitrate options
  const bitrateOptions = $derived([
    { label: '2M', value: 2000000, desc: $LL.scrcpy.stream.bitrateLow() },
    { label: '4M', value: 4000000, desc: $LL.scrcpy.stream.bitrateBalanced() },
    { label: '8M', value: 8000000, desc: $LL.scrcpy.stream.bitrateHigh() },
    { label: '16M', value: 16000000, desc: $LL.scrcpy.stream.bitrateVeryHigh() },
    { label: '24M', value: 24000000, desc: 'Ultra' },
    { label: '32M', value: 32000000, desc: $LL.scrcpy.stream.bitrateNearLossless() },
  ])
</script>

<Card title={$LL.scrcpy.stream.title()} subtitle={$LL.scrcpy.stream.subtitle()}>
  <div class="space-y-4 font-mono text-xs">
    <!-- Resolution Selector -->
    <div>
      <div class="block text-[11px] font-bold text-muted uppercase tracking-wider mb-1.5">
        {$LL.scrcpy.stream.resolutionLimit()}
      </div>
      <div class="grid grid-cols-2 gap-1.5">
        {#each resolutionOptions as opt}
          <button
            type="button"
            class="px-2 py-2 rounded-lg border text-left transition-all cursor-pointer {maxSize === opt.value ? 'bg-accent text-accent-text border-accent font-bold shadow-sm' : 'bg-card-sub border-border text-foreground hover:bg-card hover:border-accent/40'}"
            onclick={() => {
              maxSize = opt.value
              onSettingModified()
            }}
          >
            <div class="text-xs font-bold">{opt.label}</div>
            <div class="text-[10px] opacity-75">{opt.desc}</div>
          </button>
        {/each}
      </div>
    </div>

    <!-- Bitrate Selector & Custom Input -->
    <div>
      <div class="flex items-center justify-between mb-1.5">
        <span class="text-[11px] font-bold text-muted uppercase tracking-wider">
          {$LL.scrcpy.stream.bitrate()}
        </span>
        <span class="text-[11px] font-mono text-accent font-bold">
          {(bitRate / 1000000).toFixed(0)} Mbps
        </span>
      </div>

      <!-- Presets Grid -->
      <div class="grid grid-cols-3 sm:grid-cols-6 gap-1.5 mb-2">
        {#each bitrateOptions as b}
          <button
            type="button"
            class="py-1.5 px-1 text-center rounded-md border text-xs transition-all cursor-pointer {bitRate === b.value ? 'bg-accent text-accent-text border-accent font-bold shadow-sm' : 'bg-card-sub border-border text-foreground hover:bg-card'}"
            onclick={() => {
              bitRate = b.value
              customBitrateMbps = Math.round(b.value / 1000000)
              onSettingModified()
            }}
          >
            {b.label}
          </button>
        {/each}
      </div>

      <!-- Custom Bitrate Input -->
      <div class="flex items-center gap-2 p-2 bg-card-sub rounded-lg border border-border">
        <span class="text-[11px] text-muted whitespace-nowrap font-bold">{$LL.scrcpy.stream.custom()}</span>
        <input
          type="number"
          min="1"
          max="100"
          bind:value={customBitrateMbps}
          onchange={() => {
            const mbps = Math.max(1, Math.min(100, Number(customBitrateMbps) || 8))
            customBitrateMbps = mbps
            bitRate = mbps * 1000000
            onSettingModified()
          }}
          class="w-20 px-2 py-1 bg-card border border-border rounded text-xs text-foreground font-mono focus:outline-none focus:border-accent"
          placeholder="Mbps"
        />
        <span class="text-xs text-muted font-mono">Mbps</span>
        <button
          type="button"
          class="ml-auto px-2.5 py-1 text-[11px] bg-accent text-accent-text font-bold rounded border border-accent hover:opacity-90 transition-opacity cursor-pointer"
          onclick={() => {
            const mbps = Math.max(1, Math.min(100, Number(customBitrateMbps) || 8))
            customBitrateMbps = mbps
            bitRate = mbps * 1000000
            onSettingModified()
          }}
        >
          {$LL.scrcpy.stream.apply()}
        </button>
      </div>
    </div>

    <!-- Framerate & Display Selectors -->
    <div class="grid grid-cols-2 gap-3">
      <div>
        <div class="block text-[11px] font-bold text-muted uppercase tracking-wider mb-1.5">
          {$LL.scrcpy.stream.targetFps()}
        </div>
        <div class="grid grid-cols-2 gap-1.5">
          <button
            type="button"
            class="py-1.5 text-center rounded border cursor-pointer {maxFps === 30 ? 'bg-accent text-accent-text border-accent font-bold' : 'bg-card-sub border-border'}"
            onclick={() => {
              maxFps = 30
              onSettingModified()
            }}
          >
            30 FPS
          </button>
          <button
            type="button"
            class="py-1.5 text-center rounded border cursor-pointer {maxFps === 60 ? 'bg-accent text-accent-text border-accent font-bold' : 'bg-card-sub border-border'}"
            onclick={() => {
              maxFps = 60
              onSettingModified()
            }}
          >
            60 FPS
          </button>
        </div>
      </div>

      <div>
        <div class="block text-[11px] font-bold text-muted uppercase tracking-wider mb-1.5">
          {$LL.scrcpy.stream.targetDisplay()}
        </div>
        <div class="grid grid-cols-3 gap-1.5">
          <button
            type="button"
            class="py-1.5 text-center rounded border cursor-pointer {displayId === 0 ? 'bg-accent text-accent-text border-accent font-bold' : 'bg-card-sub border-border'}"
            onclick={() => {
              displayId = 0
              onSettingModified()
            }}
          >
            {$LL.scrcpy.stream.mainDisplay()}
          </button>
          <button
            type="button"
            class="py-1.5 text-center rounded border cursor-pointer {displayId === 1 ? 'bg-accent text-accent-text border-accent font-bold' : 'bg-card-sub border-border'}"
            onclick={() => {
              displayId = 1
              onSettingModified()
            }}
          >
            {$LL.scrcpy.stream.coverDisplay()}
          </button>
          <button
            type="button"
            class="py-1.5 text-center rounded border cursor-pointer {displayId === 2 ? 'bg-accent text-accent-text border-accent font-bold' : 'bg-card-sub border-border'}"
            onclick={() => {
              displayId = 2
              onSettingModified()
            }}
          >
            Virtual
          </button>
        </div>
      </div>
    </div>

    <!-- Device Behavior Checkboxes -->
    <div class="pt-2 border-t border-border/80 space-y-2">
      <label class="flex items-center gap-2.5 cursor-pointer select-none">
        {#if themeStore.useSakugaControls()}
          <SakugaCheckbox bind:checked={turnScreenOff} onchange={onSettingModified} />
        {:else}
        <input
          type="checkbox"
          bind:checked={turnScreenOff}
          onchange={onSettingModified}
          class="rounded border-border text-accent focus:ring-accent bg-card-sub w-4 h-4 cursor-pointer"
        />
        {/if}
        <span class="text-xs text-foreground">{$LL.scrcpy.stream.turnScreenOff()}</span>
      </label>

      <label class="flex items-center gap-2.5 cursor-pointer select-none">
        {#if themeStore.useSakugaControls()}
          <SakugaCheckbox bind:checked={stayAwake} onchange={onSettingModified} />
        {:else}
        <input
          type="checkbox"
          bind:checked={stayAwake}
          onchange={onSettingModified}
          class="rounded border-border text-accent focus:ring-accent bg-card-sub w-4 h-4 cursor-pointer"
        />
        {/if}
        <span class="text-xs text-foreground">{$LL.scrcpy.stream.stayAwake()}</span>
      </label>
    </div>
  </div>
</Card>
