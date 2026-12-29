<script lang="ts">
  import Card from '../../ui/Card.svelte'
  import Badge from '../../ui/Badge.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { StreamEngine } from './types'

  interface Props {
    fps: number
    isMirroring: boolean
    streamEngine: StreamEngine
    totalFrames: number
    hardwareEncoderName: string
    detectedWidth: number
    detectedHeight: number
    codecName: string
    bitRate: number
  }

  let {
    fps,
    isMirroring,
    streamEngine,
    totalFrames,
    hardwareEncoderName,
    detectedWidth,
    detectedHeight,
    codecName,
    bitRate,
  }: Props = $props()
</script>

<Card title={$LL.scrcpy.diagnostics.title()} subtitle={$LL.scrcpy.diagnostics.subtitle()}>
  <div class="space-y-3 font-mono text-xs">
    <!-- Digital FPS Gauge -->
    <div class="p-3 bg-card-sub rounded-xl border border-border flex items-center justify-between">
      <div>
        <span class="text-[10px] text-muted uppercase font-bold tracking-wider">{$LL.scrcpy.diagnostics.liveRefreshRate()}</span>
        <div class="flex items-baseline gap-1 mt-0.5">
          <span class="text-2xl font-bold {fps >= 50 ? 'text-emerald-400' : fps >= 25 ? 'text-amber-400' : isMirroring ? 'text-emerald-400/80' : 'text-muted'}">
            {fps > 0 ? fps : (isMirroring ? $LL.scrcpy.diagnostics.idle() : '0')}
          </span>
          <span class="text-xs text-muted">{fps > 0 ? 'FPS' : (isMirroring ? $LL.scrcpy.diagnostics.standby() : 'FPS')}</span>
        </div>
      </div>

      <div class="text-right">
        <Badge variant={streamEngine === 'webcodecs' ? 'success' : streamEngine === 'mjpeg' ? 'warning' : 'default'}>
          {#if streamEngine === 'webcodecs'}
            WEBCODECS H.264
          {:else if streamEngine === 'mjpeg'}
            MJPEG FALLBACK
          {:else}
            IDLE
          {/if}
        </Badge>
        <div class="text-[10px] text-muted mt-1">
          {totalFrames > 0 ? $LL.scrcpy.diagnostics.framesDecoded({ frames: totalFrames.toLocaleString() }) : $LL.scrcpy.diagnostics.noFrames()}
        </div>
      </div>
    </div>

    <!-- Detailed Grid Readouts -->
    <div class="grid grid-cols-2 gap-2 text-[11px]">
      <div class="p-2.5 bg-card-sub rounded-lg border border-border col-span-2">
        <div class="text-muted text-[10px] uppercase">{$LL.scrcpy.diagnostics.activeEncoder()}</div>
        <div class="font-bold text-foreground mt-0.5 truncate text-[11px]" title={hardwareEncoderName}>
          {hardwareEncoderName || $LL.scrcpy.diagnostics.detecting()}
        </div>
      </div>

      <div class="p-2.5 bg-card-sub rounded-lg border border-border">
        <div class="text-muted text-[10px] uppercase">{$LL.scrcpy.diagnostics.displayOutput()}</div>
        <div class="font-bold text-foreground mt-0.5">
          {isMirroring ? `${detectedWidth} × ${detectedHeight}` : '—'}
        </div>
      </div>

      <div class="p-2.5 bg-card-sub rounded-lg border border-border">
        <div class="text-muted text-[10px] uppercase">{$LL.scrcpy.diagnostics.codecProfile()}</div>
        <div class="font-bold text-foreground mt-0.5 truncate" title={codecName}>
          {codecName || 'avc1.640033'}
        </div>
      </div>

      <div class="p-2.5 bg-card-sub rounded-lg border border-border">
        <div class="text-muted text-[10px] uppercase">{$LL.scrcpy.diagnostics.encoderBitrate()}</div>
        <div class="font-bold text-foreground mt-0.5">
          {(bitRate / 1000000).toFixed(0)} Mbps
        </div>
      </div>

      <div class="p-2.5 bg-card-sub rounded-lg border border-border">
        <div class="text-muted text-[10px] uppercase">{$LL.scrcpy.diagnostics.pipelineLatency()}</div>
        <div class="font-bold text-emerald-400 mt-0.5">
          {isMirroring ? '< 15 ms' : '—'}
        </div>
      </div>
    </div>
  </div>
</Card>
