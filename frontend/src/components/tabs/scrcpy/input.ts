export const KEYBOARD_KEYCODE_MAP: Record<string, number> = {
  Backspace: 67,
  Enter: 66,
  Tab: 61,
  Escape: 4, // Back
  ArrowUp: 19,
  ArrowDown: 20,
  ArrowLeft: 21,
  ArrowRight: 22,
  Home: 3,
  Delete: 112,
}

/**
 * Map a canvas PointerEvent into physical Android display coordinates,
 * accounting for letterboxing and orientation mismatch between stream frame
 * dimensions and physical device dimensions.
 */
export function getCanvasCoordinates(
  e: PointerEvent,
  canvasEl: HTMLCanvasElement | null,
  deviceWidth: number,
  deviceHeight: number,
  frameWidth = deviceWidth,
  frameHeight = deviceHeight
): { x: number; y: number } {
  if (!canvasEl) return { x: 0, y: 0 }
  const rect = canvasEl.getBoundingClientRect()
  if (rect.width === 0 || rect.height === 0) return { x: 0, y: 0 }

  const frameW = frameWidth || 1080
  const frameH = frameHeight || 2400
  const frameLandscape = frameW > frameH
  const deviceLandscape = deviceWidth > deviceHeight
  const devW = frameLandscape === deviceLandscape ? deviceWidth : deviceHeight
  const devH = frameLandscape === deviceLandscape ? deviceHeight : deviceWidth

  const containerAspect = rect.width / rect.height
  const screenAspect = frameW / frameH

  let renderW = rect.width
  let renderH = rect.height
  let offsetX = 0
  let offsetY = 0

  if (containerAspect > screenAspect) {
    renderW = rect.height * screenAspect
    offsetX = (rect.width - renderW) / 2
  } else {
    renderH = rect.width / screenAspect
    offsetY = (rect.height - renderH) / 2
  }

  const clickX = e.clientX - rect.left - offsetX
  const clickY = e.clientY - rect.top - offsetY

  const clampedX = Math.max(0, Math.min(clickX, renderW))
  const clampedY = Math.max(0, Math.min(clickY, renderH))

  return {
    x: Math.round((clampedX / renderW) * devW),
    y: Math.round((clampedY / renderH) * devH),
  }
}

/**
 * Deduplicates trailing `input` events emitted by browsers/IMEs immediately
 * after `compositionend` with the exact same committed text.
 */
export class ImeDeduplicator {
  private lastText = ''
  private lastTime = 0
  private readonly windowMs: number

  constructor(windowMs = 50) {
    this.windowMs = windowMs
  }

  /**
   * Record text committed by `compositionend`.
   */
  public recordCompositionEnd(text: string): void {
    this.lastText = text
    this.lastTime = performance.now()
  }

  /**
   * Returns true if an `input` event duplicates the recent `compositionend`.
   */
  public shouldSkipInput(text: string): boolean {
    if (!text || text !== this.lastText) return false
    const elapsed = performance.now() - this.lastTime
    if (elapsed <= this.windowMs) {
      this.lastText = ''
      this.lastTime = 0
      return true
    }
    return false
  }

  public reset(): void {
    this.lastText = ''
    this.lastTime = 0
  }
}
