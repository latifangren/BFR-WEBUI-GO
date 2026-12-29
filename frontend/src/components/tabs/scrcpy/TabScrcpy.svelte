<script lang="ts">
  import { onMount } from 'svelte'
  import {
    Smartphone,
    Play,
    Square,
    Camera,
    Maximize2,
    Minimize2,
    SlidersHorizontal,
    Keyboard,
    ArrowLeft,
    Home,
    Menu,
    Power,
    Volume1,
    Volume2,
    VolumeX,
    Eye,
    EyeOff,
    Send,
    Activity,
    Zap,
    Cpu,
    Monitor,
    RefreshCw,
    Sparkles,
    Check,
  } from '@lucide/svelte'
  import Card from '../../ui/Card.svelte'
  import Button from '../../ui/Button.svelte'
  import Badge from '../../ui/Badge.svelte'
  import Input from '../../ui/Input.svelte'
  import { WebSocketClient } from '../../../ws/socket'
  import { toastStore } from '../../../stores/toast.svelte'
  import ScrcpySettingsCard from './ScrcpySettingsCard.svelte'
  import ScrcpyDiagnosticsCard from './ScrcpyDiagnosticsCard.svelte'
  import { LL } from '../../../i18n/i18n-svelte'
  import type { StreamEngine } from './types'
  import {
    buildScrcpyWsPath,
    isJpegData,
    isStatusMessage,
    isValidMetadata,
    parseBinaryPacket,
  } from './protocol'
  import { ScrcpyDecoder } from './decoder'
  import {
    getCanvasCoordinates,
    ImeDeduplicator,
    KEYBOARD_KEYCODE_MAP,
  } from './input'

  const RECONNECT_BACKOFF_MS = [1500, 3000, 5000]

  // --- Runtime Streaming & Device State ---
  let isMirroring = $state(false)
  let isConnecting = $state(false)
  let fps = $state(0)
  let totalFrames = $state(0)
  let streamEngine = $state<StreamEngine>('idle')
  // Frame (stream) dimensions: drive the stage aspect ratio only. The stream
  // is capped by the resolution limit, so these are NOT touch coordinates.
  let detectedWidth = $state(1080)
  let detectedHeight = $state(2400)
  let streamWidth = $state(1080)
  let streamHeight = $state(2400)
  // Physical display dimensions from stream metadata: touch injection works
  // in this coordinate space.
  let deviceWidth = $state(1080)
  let deviceHeight = $state(2400)
  let codecName = $state('avc1.640033')
  let hardwareEncoderName = $state('Qualcomm c2.qti.avc (Hardware GPU/VPU)')

  // --- Stream Customization Configurations ---
  let maxSize = $state(1280) // Native (0), 1440p (2560), 1080p (1920), 720p (1280), 540p (960)
  let bitRate = $state(8000000) // 2M, 4M, 8M, 16M, 24M, 32M or custom
  let customBitrateMbps = $state(8)
  let maxFps = $state(60) // 30 FPS vs 60 FPS
  let displayId = $state(0) // Main (0) vs Cover (1) vs Virtual (2, own-content display)
  let turnScreenOff = $state(false)
  let stayAwake = $state(true)
  let settingsChanged = $state(false)

  // --- Interactive Control States ---
  let isPhysicalScreenOff = $state(false)
  let isKeyboardActive = $state(false)
  let isFullscreen = $state(false)
  let showSettings = $state(true)
  let textInput = $state('')

  // --- DOM & Engine References ---
  let canvasEl: HTMLCanvasElement | null = $state(null)
  let phoneStageEl: HTMLDivElement | null = $state(null)
  // Hidden textarea that owns PC keyboard capture while it is active. IME
  // composition (e.g. Vietnamese Telex) needs a real text surface: composed
  // characters arrive via compositionend/input here, not as plain keydowns
  // on window.
  let captureEl: HTMLTextAreaElement | null = $state(null)

  let wsClient: WebSocketClient | null = null
  let fpsInterval: ReturnType<typeof setInterval> | null = null
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null
  let reconnectAttempts = 0
  let isManualStop = false
  let isComponentDestroyed = false
  let statusTerminalHandled = false
  let frameCounter = 0
  let lastMoveTime = 0

  const imeDeduplicator = new ImeDeduplicator(50)
  const decoder = new ScrcpyDecoder({
    onFrame: renderVideoFrame,
    onCodecChange: (codec) => {
      codecName = codec
    },
    onNeedKeyframe: () => {
      requestKeyframe()
    },
  })

  // Dynamic Aspect Ratio calculated from stream resolution
  let aspectRatio = $derived(
    detectedWidth > 0 && detectedHeight > 0
      ? `${detectedWidth} / ${detectedHeight}`
      : '9 / 19.5'
  )

  // Landscape streams need a wide stage; the portrait max-width would
  // shrink them to a short strip.
  let isLandscape = $derived(detectedWidth > detectedHeight)

  onMount(() => {
    window.addEventListener('keydown', handleGlobalKeyDown)
    document.addEventListener('fullscreenchange', handleFullscreenChange)
    document.addEventListener('visibilitychange', handleVisibilityChange)

    return () => {
      cleanup()
    }
  })

  function cleanup() {
    isComponentDestroyed = true
    window.removeEventListener('keydown', handleGlobalKeyDown)
    document.removeEventListener('fullscreenchange', handleFullscreenChange)
    document.removeEventListener('visibilitychange', handleVisibilityChange)
    stopMirroring()
    decoder.destroy()
  }

  function handleFullscreenChange() {
    isFullscreen = !!document.fullscreenElement
  }

  function handleVisibilityChange() {
    if (document.visibilityState === 'visible' && isMirroring) {
      requestKeyframe()
    }
  }

  function requestKeyframe() {
    sendEvent({ action: 'request_keyframe' })
  }

  // Render decoded video frame to canvas
  function renderVideoFrame(frame: any) {
    try {
      if (canvasEl) {
        const frameW = frame.displayWidth || frame.codedWidth || streamWidth
        const frameH = frame.displayHeight || frame.codedHeight || streamHeight

        if (canvasEl.width !== frameW || canvasEl.height !== frameH) {
          canvasEl.width = frameW
          canvasEl.height = frameH
        }
        // Always sync detected dims: metadata presets the canvas to the
        // video size, so the first frame often matches the canvas while
        // detectedWidth/Height still hold the 1080x2400 defaults. On a
        // cover display that left the stage portrait and touch mapping
        // swapped (center tap landed at quarter-x, bottom-y).
        detectedWidth = frameW
        detectedHeight = frameH

        const ctx = canvasEl.getContext('2d', { alpha: false, desynchronized: true })
        if (ctx) {
          ctx.drawImage(frame, 0, 0, frameW, frameH)
        }
      }
      frameCounter++
      totalFrames++
      if (isConnecting) {
        isConnecting = false
      }
    } catch (e) {
      console.error('[Scrcpy] Frame render error:', e)
    } finally {
      try {
        frame.close()
      } catch {}
    }
  }

  function cancelReconnect() {
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
  }

  function scheduleReconnect() {
    if (isManualStop || isComponentDestroyed || reconnectTimer !== null) {
      return
    }
    if (reconnectAttempts >= RECONNECT_BACKOFF_MS.length) {
      reconnectAttempts = 0
      isPhysicalScreenOff = false
      toastStore.error($LL.scrcpy.toasts.lost(), $LL.scrcpy.toasts.lostTitle())
      return
    }

    const delay = RECONNECT_BACKOFF_MS[reconnectAttempts]
    reconnectAttempts++
    isConnecting = true
    console.info(`[Scrcpy] Reconnecting in ${delay}ms (attempt ${reconnectAttempts}/${RECONNECT_BACKOFF_MS.length})`)

    reconnectTimer = setTimeout(() => {
      reconnectTimer = null
      if (!isManualStop && !isComponentDestroyed) {
        startMirroring()
      }
    }, delay)
  }

  function teardownSession() {
    if (wsClient) {
      wsClient.disconnect()
      wsClient = null
    }

    decoder.reset()

    if (fpsInterval) {
      clearInterval(fpsInterval)
      fpsInterval = null
    }

    imeDeduplicator.reset()
    isMirroring = false
    isConnecting = false
    fps = 0
    streamEngine = 'idle'
  }

  // --- WebSocket Stream Lifecycle ---
  function startMirroring() {
    if (
      wsClient &&
      (wsClient.readyState === WebSocket.OPEN ||
        wsClient.readyState === WebSocket.CONNECTING)
    ) {
      return
    }

    cancelReconnect()
    isManualStop = false
    statusTerminalHandled = false
    teardownSession()

    isConnecting = true
    totalFrames = 0
    frameCounter = 0
    fps = 0
    settingsChanged = false

    const path = buildScrcpyWsPath({
      maxSize,
      bitRate,
      maxFps,
      displayId,
      stayAwake,
      turnScreenOff,
    })

    try {
      wsClient = new WebSocketClient({
        path,
        autoReconnect: false,
        binaryType: 'arraybuffer',
        onOpen: () => {
          reconnectAttempts = 0
          isConnecting = false
          isMirroring = true
          streamEngine = 'webcodecs'
          isPhysicalScreenOff = turnScreenOff

          // Start 1-second FPS ticker
          if (fpsInterval) clearInterval(fpsInterval)
          fpsInterval = setInterval(() => {
            fps = frameCounter
            frameCounter = 0
          }, 1000)

          toastStore.success($LL.scrcpy.toasts.connected(), $LL.scrcpy.toasts.connectedTitle())
        },
        onMessage: (data) => {
          handleIncomingMessage(data)
        },
        onClose: () => {
          if (statusTerminalHandled) {
            statusTerminalHandled = false
            return
          }
          teardownSession()
          if (!isManualStop && !isComponentDestroyed) {
            scheduleReconnect()
          } else {
            isPhysicalScreenOff = false
          }
        },
        onError: (err) => {
          console.warn('[Scrcpy] WebSocket error:', err)
        },
      })

      wsClient.connect()
    } catch (err) {
      console.error('[Scrcpy] Connect failed:', err)
      teardownSession()
      if (!isManualStop && !isComponentDestroyed) {
        scheduleReconnect()
      }
    }
  }

  function stopMirroring() {
    isManualStop = true
    cancelReconnect()
    reconnectAttempts = 0
    statusTerminalHandled = false
    teardownSession()
    isPhysicalScreenOff = false
  }

  function restartMirroring() {
    stopMirroring()
    startMirroring()
  }

  function handleIncomingMessage(data: string | ArrayBuffer | Blob) {
    // 1. Text Message: Metadata or Status JSON
    if (typeof data === 'string') {
      try {
        const parsed: unknown = JSON.parse(data)
        if (isValidMetadata(parsed)) {
          if (parsed.width) deviceWidth = parsed.width
          if (parsed.height) deviceHeight = parsed.height
          if (parsed.videoWidth) streamWidth = parsed.videoWidth
          if (parsed.videoHeight) streamHeight = parsed.videoHeight
          streamEngine = parsed.engine === 'mjpeg' ? 'mjpeg' : 'webcodecs'
          if (parsed.codec) {
            codecName = parsed.codec
            decoder.setCodecName(parsed.codec)
          }
          if (parsed.encoder) {
            hardwareEncoderName = parsed.encoder
          }
          if (canvasEl) {
            canvasEl.width = parsed.videoWidth || parsed.width || canvasEl.width
            canvasEl.height = parsed.videoHeight || parsed.height || canvasEl.height
          }
          if (parsed.videoWidth) detectedWidth = parsed.videoWidth
          if (parsed.videoHeight) detectedHeight = parsed.videoHeight
        } else if (isStatusMessage(parsed)) {
          if (parsed.state === 'replaced') {
            statusTerminalHandled = true
            stopMirroring()
            toastStore.warning(
              parsed.reason || 'Stream session was replaced by another browser tab.',
              $LL.scrcpy.title()
            )
          } else if (parsed.state === 'stopped' || parsed.state === 'error') {
            statusTerminalHandled = true
            teardownSession()
            if (!isManualStop && !isComponentDestroyed) {
              scheduleReconnect()
            } else {
              isPhysicalScreenOff = false
            }
          }
        }
      } catch (err) {
        console.warn('[Scrcpy] Malformed control JSON:', err)
      }
      return
    }

    // 2. Binary Message: WebCodecs Annex-B H.264 or Fallback MJPEG
    if (data instanceof ArrayBuffer) {
      const u8 = new Uint8Array(data)
      if (u8.length === 0) return

      if (streamEngine === 'mjpeg' || isJpegData(u8)) {
        streamEngine = 'mjpeg'
        renderJpegFallback(data)
        return
      }

      const packet = parseBinaryPacket(data)
      if (!packet) return

      if (packet.flag === 2) {
        decoder.handleConfig(packet.nalData)
      } else if (packet.flag === 0 || packet.flag === 1) {
        decoder.handleFrame(packet.flag, packet.pts, packet.nalData)
      }
    } else if (data instanceof Blob) {
      renderJpegFallback(data)
    }
  }

  function renderJpegFallback(source: ArrayBuffer | Blob) {
    const blob = source instanceof Blob ? source : new Blob([source], { type: 'image/jpeg' })
    if (typeof createImageBitmap === 'function') {
      createImageBitmap(blob)
        .then((bmp) => {
          if (canvasEl) {
            if (canvasEl.width !== bmp.width || canvasEl.height !== bmp.height) {
              canvasEl.width = bmp.width
              canvasEl.height = bmp.height
              detectedWidth = bmp.width
              detectedHeight = bmp.height
            }
            const ctx = canvasEl.getContext('2d', { alpha: false })
            if (ctx) {
              ctx.drawImage(bmp, 0, 0)
            }
          }
          bmp.close()
          frameCounter++
          totalFrames++
        })
        .catch(() => {})
    }
  }

  // --- Remote Input & Control Events ---
  function sendEvent(evt: Record<string, unknown>) {
    if (wsClient && wsClient.readyState === WebSocket.OPEN) {
      wsClient.send(JSON.stringify(evt))
    }
  }

  function sendNavKey(action: string, keycode = 0) {
    sendEvent({ action, keycode })
  }

  function sendText() {
    if (!textInput.trim()) return
    sendEvent({ action: 'text', text: textInput })
    textInput = ''
    toastStore.success($LL.scrcpy.toasts.textSent(), $LL.scrcpy.toasts.textSentTitle())
  }

  function sendQuickText(str: string) {
    sendEvent({ action: 'text', text: str })
    toastStore.success($LL.scrcpy.toasts.quickSent({ text: str }), $LL.scrcpy.toasts.quickSentTitle())
  }

  function getPointerCoords(e: PointerEvent): { x: number; y: number } {
    return getCanvasCoordinates(
      e,
      canvasEl,
      deviceWidth,
      deviceHeight,
      detectedWidth,
      detectedHeight
    )
  }

  function handlePointerDown(e: PointerEvent) {
    if (!isMirroring || !canvasEl) return
    try {
      canvasEl.setPointerCapture(e.pointerId)
    } catch {}
    const { x, y } = getPointerCoords(e)
    sendEvent({ action: 'down', x, y, pointerId: e.pointerId })
    // Canvas clicks steal focus from the capture textarea; take it back so
    // IME composition keeps working after tapping the screen.
    focusCapture()
  }

  function handlePointerMove(e: PointerEvent) {
    if (!isMirroring || !canvasEl) return
    if (e.buttons === 0 && e.pointerType === 'mouse') return

    const now = performance.now()
    if (now - lastMoveTime < 14) return // Rate-limit to ~70Hz for smooth WS transfer
    lastMoveTime = now

    const { x, y } = getPointerCoords(e)
    sendEvent({ action: 'move', x, y, pointerId: e.pointerId })
  }

  function handlePointerUp(e: PointerEvent) {
    if (!isMirroring || !canvasEl) return
    try {
      if (canvasEl.hasPointerCapture(e.pointerId)) {
        canvasEl.releasePointerCapture(e.pointerId)
      }
    } catch {}
    const { x, y } = getPointerCoords(e)
    sendEvent({ action: 'up', x, y, pointerId: e.pointerId })
  }

  function handlePointerCancel(e: PointerEvent) {
    if (!isMirroring || !canvasEl) return
    try {
      if (canvasEl.hasPointerCapture(e.pointerId)) {
        canvasEl.releasePointerCapture(e.pointerId)
      }
    } catch {}
    const { x, y } = getPointerCoords(e)
    sendEvent({ action: 'cancel', x, y, pointerId: e.pointerId })
  }

  // --- Physical Keyboard Interceptor ---
  function handleGlobalKeyDown(e: KeyboardEvent) {
    if (!isMirroring || !isKeyboardActive) return
    // Let the user type normally in the webui text box (ignore the hidden capture textarea).
    const active = document.activeElement
    if (
      active &&
      active !== captureEl &&
      (active.tagName === 'INPUT' || active.tagName === 'TEXTAREA')
    ) {
      return
    }
    // Wait for IME composition to commit before handling keys like Enter/Backspace.
    if (e.isComposing || e.keyCode === 229) return

    // Skip modifiers alone
    if (['Shift', 'Control', 'Alt', 'Meta', 'CapsLock'].includes(e.key)) return

    if (e.ctrlKey && e.key.toLowerCase() === 'c') {
      return // Allow copy
    }

    const mappedKey = KEYBOARD_KEYCODE_MAP[e.key]
    if (mappedKey) {
      e.preventDefault()
      sendNavKey('key', mappedKey)
      return
    }

    // Printable characters flow through the hidden capture textarea so IME
    // composition works; only handle them here if it lost focus.
    if (e.key.length === 1 && !e.ctrlKey && !e.metaKey) {
      if (active === captureEl) return
      e.preventDefault()
      sendEvent({ action: 'text', text: e.key })
    }
  }

  function handleCaptureCompositionEnd(e: CompositionEvent) {
    const el = e.target as HTMLTextAreaElement
    const text = e.data
    el.value = ''
    if (text && isMirroring && isKeyboardActive) {
      imeDeduplicator.recordCompositionEnd(text)
      sendEvent({ action: 'text', text })
    }
  }

  function handleCaptureInput(e: Event) {
    if (!isMirroring || !isKeyboardActive) return
    if (!(e instanceof InputEvent) || e.isComposing) return
    const el = e.target as HTMLTextAreaElement
    const text = e.data || el.value
    el.value = ''
    if (text && !imeDeduplicator.shouldSkipInput(text)) {
      sendEvent({ action: 'text', text })
    }
  }

  function focusCapture() {
    if (isKeyboardActive && captureEl) {
      captureEl.focus({ preventScroll: true })
    }
  }

  // --- Screen Power Toggle ---
  function togglePhysicalScreen() {
    isPhysicalScreenOff = !isPhysicalScreenOff
    sendEvent({ action: 'screen_power', on: !isPhysicalScreenOff })
    if (isPhysicalScreenOff) {
      toastStore.info($LL.scrcpy.toasts.screenOff(), $LL.scrcpy.toasts.displayPowerTitle())
    } else {
      toastStore.info($LL.scrcpy.toasts.screenOn(), $LL.scrcpy.toasts.displayPowerTitle())
    }
  }

  // --- Screenshot Capture ---
  function captureScreenshot() {
    if (!canvasEl || !isMirroring) {
      toastStore.warning($LL.scrcpy.toasts.screenshotFirst(), $LL.scrcpy.toasts.screenshotTitle())
      return
    }

    try {
      const dataUrl = canvasEl.toDataURL('image/png')
      const a = document.createElement('a')
      const timestamp = new Date().toISOString().replace(/[:.]/g, '-').slice(0, 19)
      a.href = dataUrl
      a.download = `scrcpy-${detectedWidth}x${detectedHeight}-${timestamp}.png`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      toastStore.success($LL.scrcpy.toasts.screenshotSaved(), $LL.scrcpy.toasts.screenshotSavedTitle())
    } catch (err) {
      console.error('Screenshot error:', err)
      toastStore.error($LL.scrcpy.toasts.screenshotFailed(), $LL.scrcpy.toasts.screenshotErrorTitle())
    }
  }

  // --- Fullscreen Toggle ---
  function toggleFullscreen() {
    if (!phoneStageEl) return
    if (!document.fullscreenElement) {
      phoneStageEl
        .requestFullscreen()
        .then(() => {
          isFullscreen = true
        })
        .catch(() => {})
    } else {
      document
        .exitFullscreen()
        .then(() => {
          isFullscreen = false
        })
        .catch(() => {})
    }
  }

  // Parameter update helper
  function onSettingModified() {
    if (isMirroring) {
      settingsChanged = true
    }
  }
</script>

<div class="space-y-3 sm:space-y-6">
  <!-- Top Bar Controls (Header) -->
  <div class="neo-card bg-card p-4 rounded-xl border-2 border-border shadow-neobrutal">
    <div class="flex flex-col md:flex-row items-start md:items-center justify-between gap-4">
      <!-- Title & Live Badges -->
      <div class="flex flex-wrap items-center gap-2.5">
        <div class="w-9 h-9 rounded-lg bg-accent/20 border-2 border-accent/40 flex items-center justify-center text-accent">
          <Smartphone class="w-5 h-5" />
        </div>
        <div>
          <div class="flex items-center gap-2">
            <h2 class="text-base sm:text-lg font-mono font-bold uppercase tracking-wider text-foreground">
              {$LL.scrcpy.title()}
            </h2>
            {#if isMirroring}
              <Badge variant="success" class="flex items-center gap-1.5 animate-pulse">
                <span class="w-2 h-2 rounded-full bg-emerald-400"></span>
                <span>{fps > 0 ? $LL.scrcpy.liveFps({ fps }) : $LL.scrcpy.liveIdle()}</span>
              </Badge>
            {:else if isConnecting}
              <Badge variant="warning" class="flex items-center gap-1.5 animate-pulse">
                <RefreshCw class="w-3 h-3 animate-spin" />
                <span>{$LL.scrcpy.connectingBadge()}</span>
              </Badge>
            {:else}
              <Badge variant="default">{$LL.scrcpy.offline()}</Badge>
            {/if}
          </div>
          <p class="text-xs text-muted font-mono mt-0.5">
            {$LL.scrcpy.subtitle()}
          </p>
        </div>
      </div>

      <!-- Action Buttons -->
      <div class="flex items-center flex-wrap gap-2 w-full md:w-auto justify-end">
        <!-- Settings Toggle (Mobile focus) -->
        <Button
          variant={showSettings ? 'secondary' : 'outline'}
          size="sm"
          onclick={() => (showSettings = !showSettings)}
          title={$LL.scrcpy.settingsTitle()}
        >
          <SlidersHorizontal class="w-3.5 h-3.5 mr-1" />
          <span class="hidden sm:inline">{$LL.common.settings()}</span>
        </Button>

        <!-- Screenshot Button -->
        <Button
          variant="outline"
          size="sm"
          disabled={!isMirroring}
          onclick={captureScreenshot}
          title={$LL.scrcpy.snapTitle()}
        >
          <Camera class="w-3.5 h-3.5 mr-1 text-cyan-400" />
          <span class="hidden sm:inline">{$LL.scrcpy.snap()}</span>
        </Button>

        <!-- Fullscreen Button -->
        <Button
          variant="outline"
          size="sm"
          onclick={toggleFullscreen}
          title={$LL.scrcpy.fullscreenTitle()}
        >
          {#if isFullscreen}
            <Minimize2 class="w-3.5 h-3.5 mr-1" />
            <span class="hidden sm:inline">{$LL.scrcpy.exitFullscreen()}</span>
          {:else}
            <Maximize2 class="w-3.5 h-3.5 mr-1" />
            <span class="hidden sm:inline">{$LL.scrcpy.enterFullscreen()}</span>
          {/if}
        </Button>

        <!-- Start / Stop Stream Main CTA -->
        {#if isMirroring}
          <Button variant="danger" size="sm" onclick={stopMirroring}>
            <Square class="w-3.5 h-3.5 mr-1 fill-current" />
            <span>{$LL.scrcpy.stopStream()}</span>
          </Button>
        {:else}
          <Button
            variant="primary"
            size="sm"
            disabled={isConnecting}
            onclick={startMirroring}
          >
            {#if isConnecting}
              <RefreshCw class="w-3.5 h-3.5 mr-1 animate-spin" />
              <span>{$LL.scrcpy.starting()}</span>
            {:else}
              <Play class="w-3.5 h-3.5 mr-1 fill-current" />
              <span>{$LL.scrcpy.startMirroring()}</span>
            {/if}
          </Button>
        {/if}
      </div>
    </div>

    <!-- Parameter Changed Alert if modified on the fly -->
    {#if settingsChanged && isMirroring}
      <div class="mt-3 pt-3 border-t border-border/80 flex items-center justify-between gap-2 text-xs font-mono bg-amber-950/30 border border-amber-800/60 text-amber-300 px-3 py-2 rounded-lg">
        <div class="flex items-center gap-2">
          <Zap class="w-4 h-4 text-amber-400 shrink-0" />
          <span>{$LL.scrcpy.settingsChanged()}</span>
        </div>
        <Button variant="outline" size="sm" class="border-amber-700 hover:bg-amber-900/40 text-amber-200" onclick={restartMirroring}>
          <RefreshCw class="w-3 h-3 mr-1" />
          <span>{$LL.scrcpy.restart()}</span>
        </Button>
      </div>
    {/if}
  </div>

  <!-- Screen View & Remote Controls Layout -->
  <!-- Landscape (DeX/virtual) breaks out of the app max-w-7xl container on
       desktop so the stage uses the empty side space. -->
  <div class="grid grid-cols-1 {showSettings ? 'lg:grid-cols-12' : ''} gap-3 sm:gap-6 items-start {isLandscape && isMirroring ? 'lg:relative lg:left-1/2 lg:-translate-x-1/2 lg:w-[min(96vw,1800px)]' : ''}">
    <!-- Left/Main Stage: Phone Screen Frame -->
    <div class="{showSettings ? (isLandscape ? 'lg:col-span-8 xl:col-span-9' : 'lg:col-span-7 xl:col-span-8') : 'w-full'} flex flex-col items-center">
      <div
        bind:this={phoneStageEl}
        class="neo-card bg-card border-2 border-border shadow-neobrutal rounded-2xl p-2.5 sm:p-4 flex flex-col items-center w-full {isLandscape ? 'max-w-none' : 'max-w-sm sm:max-w-lg'} transition-all relative {isFullscreen ? 'fixed inset-0 z-50 max-w-none rounded-none justify-center bg-black border-none' : ''}"
      >
        <!-- Phone Speaker & Camera Notch Top Accent -->
        <div class="w-full flex items-center justify-between font-mono text-[10px] text-muted pb-1.5 sm:pb-2 mb-1.5 sm:mb-2 border-b border-border">
          <div class="flex items-center gap-2">
            <span class="inline-block w-2 h-2 rounded-full {isMirroring ? 'bg-emerald-500' : 'bg-zinc-600'}"></span>
            <span class="font-bold tracking-widest text-foreground">BFR-DEV</span>
          </div>

          <!-- Front bezel speaker notch -->
          <div class="flex items-center gap-1.5 px-3 py-0.5 rounded-full bg-card-sub border border-border/60">
            <div class="w-8 h-1 bg-border rounded-full"></div>
            <div class="w-2 h-2 rounded-full bg-black border border-border/80"></div>
          </div>

          <div class="flex items-center gap-1.5">
            {#if isMirroring}
              <span class="text-emerald-400 font-bold">{detectedWidth}x{detectedHeight}</span>
            {:else}
              <span>{$LL.scrcpy.offline()}</span>
            {/if}
          </div>
        </div>

        <!-- Hidden IME capture surface for PC keyboard capture -->
        <textarea
          bind:this={captureEl}
          oninput={handleCaptureInput}
          oncompositionend={handleCaptureCompositionEnd}
          class="absolute opacity-0 pointer-events-none w-px h-px -z-10"
          aria-hidden="true"
          tabindex="-1"
          autocomplete="off"
          autocapitalize="off"
          spellcheck="false"
        ></textarea>

        <!-- Phone Screen Surface Area -->
        <div
          class="relative w-full bg-black rounded-xl overflow-hidden border-2 border-border flex items-center justify-center select-none shadow-inner"
          style="aspect-ratio: {aspectRatio}; touch-action: none;"
        >
          <!-- Canvas rendering element -->
          <canvas
            bind:this={canvasEl}
            class="w-full h-full object-contain cursor-crosshair {isMirroring ? 'block' : 'hidden'}"
            onpointerdown={handlePointerDown}
            onpointermove={handlePointerMove}
            onpointerup={handlePointerUp}
            onpointercancel={handlePointerCancel}
            onpointerleave={handlePointerCancel}
          ></canvas>

          <!-- Empty / Offline Backdrop Overlay -->
          {#if !isMirroring}
            <div class="absolute inset-0 flex flex-col items-center justify-center p-6 text-center bg-gradient-to-b from-card/90 via-card/95 to-black font-mono space-y-4">
              <!-- Geometric Grid Ambient Accent -->
              <div class="w-16 h-16 rounded-2xl bg-card-sub border-2 border-border flex items-center justify-center shadow-neobrutal">
                <Smartphone class="w-8 h-8 text-accent animate-pulse" />
              </div>

              <div>
                <h3 class="text-sm sm:text-base font-bold text-foreground uppercase tracking-wider">
                  {$LL.scrcpy.offlineOverlay.title()}
                </h3>
                <p class="text-xs text-muted mt-1 max-w-xs">
                  {$LL.scrcpy.offlineOverlay.body()}
                </p>
              </div>

              <div class="flex flex-wrap justify-center gap-1.5 max-w-xs text-[10px]">
                <Badge variant="info">WebCodecs H.264</Badge>
                <Badge variant="default">&lt;15ms Latency</Badge>
                <Badge variant="default">Zero ADB Lag</Badge>
                <Badge variant="default">{$LL.scrcpy.offlineOverlay.hardwareTouch()}</Badge>
              </div>

              <div class="pt-2">
                <Button
                  variant="primary"
                  size="md"
                  disabled={isConnecting}
                  onclick={startMirroring}
                  class="shadow-neobrutal"
                >
                  {#if isConnecting}
                    <RefreshCw class="w-4 h-4 mr-1.5 animate-spin" />
                    <span>{$LL.scrcpy.connecting()}</span>
                  {:else}
                    <Play class="w-4 h-4 mr-1.5 fill-current" />
                    <span>{$LL.scrcpy.startMirroring()}</span>
                  {/if}
                </Button>
              </div>
            </div>
          {/if}

          <!-- Floating Keyboard Overlay Indicator when active -->
          {#if isMirroring && isKeyboardActive}
            <div class="absolute top-2 left-2 pointer-events-none bg-emerald-950/90 text-emerald-300 border border-emerald-700/80 px-2 py-1 rounded text-[10px] font-mono flex items-center gap-1.5 shadow-md">
              <span class="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-ping"></span>
              <span>{$LL.scrcpy.keyboardCaptured()}</span>
            </div>
          {/if}
        </div>

        <!-- Android Virtual Navigation & Hardware Control Dock -->
        <div class="w-full mt-2 sm:mt-3 pt-2 sm:pt-3 border-t-2 border-border flex flex-col gap-1.5 sm:gap-2">
          <!-- Main Android Navigation Bar -->
          <div class="grid grid-cols-3 gap-1.5 sm:gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={!isMirroring}
              onclick={() => sendNavKey('back', 4)}
              title={$LL.scrcpy.nav.backTitle()}
              class="hover:bg-card-sub py-1.5 sm:py-2 px-1.5 sm:px-3 text-[11px] sm:text-xs"
            >
              <ArrowLeft class="w-3.5 h-3.5 sm:w-4 sm:h-4 mr-1" />
              <span>{$LL.common.back()}</span>
            </Button>

            <Button
              variant="outline"
              size="sm"
              disabled={!isMirroring}
              onclick={() => sendNavKey('home', 3)}
              title={$LL.scrcpy.nav.homeTitle()}
              class="hover:bg-card-sub py-1.5 sm:py-2 px-1.5 sm:px-3 text-[11px] sm:text-xs"
            >
              <Home class="w-3.5 h-3.5 sm:w-4 sm:h-4 mr-1" />
              <span>{$LL.scrcpy.nav.home()}</span>
            </Button>

            <Button
              variant="outline"
              size="sm"
              disabled={!isMirroring}
              onclick={() => sendNavKey('recents', 187)}
              title={$LL.scrcpy.nav.recentsTitle()}
              class="hover:bg-card-sub py-1.5 sm:py-2 px-1.5 sm:px-3 text-[11px] sm:text-xs"
            >
              <Menu class="w-3.5 h-3.5 sm:w-4 sm:h-4 mr-1" />
              <span>{$LL.scrcpy.nav.recents()}</span>
            </Button>
          </div>

          <!-- Extended Quick Hardware Dock -->
          <div class="grid grid-cols-5 gap-1 sm:gap-1.5 font-mono text-xs">
            <Button
              variant="outline"
              size="sm"
              disabled={!isMirroring}
              onclick={() => sendNavKey('vol_down', 25)}
              title={$LL.scrcpy.nav.volDownTitle()}
              class="py-1.5 sm:py-2 px-1 sm:px-1.5 flex justify-center items-center"
            >
              <Volume1 class="w-3.5 h-3.5 text-amber-400" />
            </Button>

            <Button
              variant="outline"
              size="sm"
              disabled={!isMirroring}
              onclick={() => sendNavKey('vol_up', 24)}
              title={$LL.scrcpy.nav.volUpTitle()}
              class="py-1.5 sm:py-2 px-1 sm:px-1.5 flex justify-center items-center"
            >
              <Volume2 class="w-3.5 h-3.5 text-emerald-400" />
            </Button>

            <Button
              variant="outline"
              size="sm"
              disabled={!isMirroring}
              onclick={() => sendNavKey('power', 26)}
              title={$LL.scrcpy.nav.powerTitle()}
              class="py-1.5 sm:py-2 px-1 sm:px-1.5 flex justify-center items-center"
            >
              <Power class="w-3.5 h-3.5 text-red-400" />
            </Button>

            <!-- Toggle Physical Device Screen Power -->
            <Button
              variant={isPhysicalScreenOff ? 'secondary' : 'outline'}
              size="sm"
              disabled={!isMirroring}
              onclick={togglePhysicalScreen}
              title={isPhysicalScreenOff ? $LL.scrcpy.nav.screenOnTitle() : $LL.scrcpy.nav.screenOffTitle()}
              class="py-1.5 sm:py-2 px-1 sm:px-1.5 flex justify-center items-center {isPhysicalScreenOff ? 'border-accent bg-accent/20 text-accent' : ''}"
            >
              {#if isPhysicalScreenOff}
                <EyeOff class="w-3.5 h-3.5 text-accent" />
              {:else}
                <Eye class="w-3.5 h-3.5 text-muted hover:text-foreground" />
              {/if}
            </Button>

            <!-- Direct PC Keyboard Capture Toggle -->
            <Button
              variant={isKeyboardActive ? 'primary' : 'outline'}
              size="sm"
              disabled={!isMirroring}
              onclick={() => {
                isKeyboardActive = !isKeyboardActive
                if (isKeyboardActive) {
                  focusCapture()
                  toastStore.info($LL.scrcpy.toasts.keyboardOn(), $LL.scrcpy.toasts.keyboardOnTitle())
                } else {
                  captureEl?.blur()
                }
              }}
              title={isKeyboardActive ? $LL.scrcpy.nav.keyboardOffTitle() : $LL.scrcpy.nav.keyboardOnTitle()}
              class="py-1.5 sm:py-2 px-1 sm:px-1.5 flex justify-center items-center"
            >
              <Keyboard class="w-3.5 h-3.5" />
            </Button>
          </div>
        </div>
      </div>
    </div>

    <!-- Right Column: Stream Customization & Diagnostics Card -->
    {#if showSettings}
      <div class="{isLandscape ? 'lg:col-span-4 xl:col-span-3' : 'lg:col-span-5 xl:col-span-4'} space-y-4">
        <!-- 1. Stream Customization Card -->
        <ScrcpySettingsCard
          bind:maxSize
          bind:bitRate
          bind:customBitrateMbps
          bind:maxFps
          bind:displayId
          bind:turnScreenOff
          bind:stayAwake
          {onSettingModified}
        />

        <!-- 2. Real-Time Diagnostics Card -->
        <ScrcpyDiagnosticsCard
          {fps}
          {isMirroring}
          {streamEngine}
          {totalFrames}
          {hardwareEncoderName}
          {detectedWidth}
          {detectedHeight}
          {codecName}
          {bitRate}
        />

        <!-- 3. Direct Text Injection & Quick URL Bar -->
        <Card title={$LL.scrcpy.injection.title()} subtitle={$LL.scrcpy.injection.subtitle()}>
          <form
            onsubmit={(e) => {
              e.preventDefault()
              sendText()
            }}
            class="space-y-3 font-mono text-xs"
          >
            <div class="flex items-center gap-2">
              <Input
                placeholder={$LL.scrcpy.injection.placeholder()}
                bind:value={textInput}
                disabled={!isMirroring}
                class="text-xs"
              />
              <Button
                type="submit"
                variant="primary"
                size="md"
                disabled={!isMirroring || !textInput.trim()}
                title={$LL.scrcpy.injection.sendTitle()}
              >
                <Send class="w-3.5 h-3.5" />
              </Button>
            </div>

            <!-- Quick Paste Presets -->
            <div class="flex items-center flex-wrap gap-1.5 pt-1">
              <span class="text-[10px] text-muted uppercase font-bold mr-1">{$LL.scrcpy.injection.quick()}</span>
              <button
                type="button"
                disabled={!isMirroring}
                class="px-2 py-0.5 rounded bg-card-sub hover:bg-card border border-border text-[10px] text-foreground disabled:opacity-50 cursor-pointer"
                onclick={() => sendQuickText('https://')}
              >
                https://
              </button>
              <button
                type="button"
                disabled={!isMirroring}
                class="px-2 py-0.5 rounded bg-card-sub hover:bg-card border border-border text-[10px] text-foreground disabled:opacity-50 cursor-pointer"
                onclick={() => sendQuickText('www.')}
              >
                www.
              </button>
              <button
                type="button"
                disabled={!isMirroring}
                class="px-2 py-0.5 rounded bg-card-sub hover:bg-card border border-border text-[10px] text-foreground disabled:opacity-50 cursor-pointer"
                onclick={() => sendNavKey('key', 66)}
              >
                [Enter]
              </button>
              <button
                type="button"
                disabled={!isMirroring}
                class="px-2 py-0.5 rounded bg-card-sub hover:bg-card border border-border text-[10px] text-foreground disabled:opacity-50 cursor-pointer"
                onclick={() => sendNavKey('key', 67)}
              >
                [Del]
              </button>
            </div>
          </form>
        </Card>
      </div>
    {/if}
  </div>
</div>
