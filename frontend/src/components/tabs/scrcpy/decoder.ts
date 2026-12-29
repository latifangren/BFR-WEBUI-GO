import { parseH264Sps } from './protocol'

const ACCEL_TIERS = ['prefer-hardware', 'no-preference', 'prefer-software'] as const
const DEFAULT_CODEC = 'avc1.640033'

export interface ScrcpyDecoderOptions {
  onFrame: (frame: any) => void
  onCodecChange?: (codec: string) => void
  onNeedKeyframe?: () => void
}

/**
 * Wraps WebCodecs VideoDecoder with:
 * - Strictly serialized async configuration (prevents parallel isConfigSupported
 *   probes and decoding into a closing decoder).
 * - Acceleration tier fallback (prefer-hardware -> no-preference -> prefer-software).
 * - Latest-keyframe buffering & replay for static screens.
 * - Generation guarding so stale async work or errors cannot corrupt a new session.
 */
export class ScrcpyDecoder {
  private decoder: any = null
  private cachedSpsPps: Uint8Array | null = null
  private isConfigured = false
  private configuredCodec = ''
  private codecName = DEFAULT_CODEC
  private accelTier = 0
  private generation = 0
  private awaitingKeyframe = false
  private pendingKeyframe: { data: Uint8Array; pts: number } | null = null
  private configChain: Promise<boolean> = Promise.resolve(false)
  private isConfiguring = false
  private destroyed = false

  private readonly onFrame: (frame: any) => void
  private readonly onCodecChange?: (codec: string) => void
  private readonly onNeedKeyframe?: () => void

  constructor(options: ScrcpyDecoderOptions) {
    this.onFrame = options.onFrame
    this.onCodecChange = options.onCodecChange
    this.onNeedKeyframe = options.onNeedKeyframe
  }

  public getCodecName(): string {
    return this.codecName
  }

  public setCodecName(codec: string): void {
    const next = codec || DEFAULT_CODEC
    if (next !== this.codecName) {
      this.codecName = next
      // A keyframe buffered from a previous codec/shape is stale.
      this.pendingKeyframe = null
    }
  }

  public handleConfig(nalData: Uint8Array): void {
    if (this.destroyed) return
    this.cachedSpsPps = nalData.slice()
    const detectedCodec = parseH264Sps(nalData)
    if (detectedCodec && detectedCodec !== this.codecName) {
      this.codecName = detectedCodec
      this.pendingKeyframe = null
      this.onCodecChange?.(detectedCodec)
    }
    void this.configure(this.codecName)
  }

  public handleFrame(flag: number, pts: number, nalData: Uint8Array): void {
    if (this.destroyed) return

    // Assemble NAL chunk. Prepend cached SPS/PPS on IDR keyframes.
    let chunkData: Uint8Array
    if (flag === 1 && this.cachedSpsPps && this.cachedSpsPps.length > 0) {
      chunkData = new Uint8Array(this.cachedSpsPps.length + nalData.length)
      chunkData.set(this.cachedSpsPps, 0)
      chunkData.set(nalData, this.cachedSpsPps.length)
    } else {
      chunkData = nalData
    }

    if (
      !this.decoder ||
      this.decoder.state !== 'configured' ||
      this.isConfiguring
    ) {
      if (flag === 1) {
        this.pendingKeyframe = { data: chunkData.slice(), pts }
      }
      if (!this.isConfiguring) {
        void this.configure(this.codecName)
      }
      return
    }

    if (this.awaitingKeyframe && flag !== 1) {
      return
    }

    if (flag === 1) {
      this.awaitingKeyframe = false
      // Keep the latest keyframe so a tier step-down retry can restart
      // immediately without waiting for another IDR.
      this.pendingKeyframe = { data: chunkData.slice(), pts }
    }

    this.decodeChunk(flag === 1 ? 'key' : 'delta', pts, chunkData)
  }

  /**
   * Serialized configure entry point. Concurrent callers queue behind the
   * in-flight probe/configuration so only one decoder lifecycle transition runs
   * at a time.
   */
  public configure(codec: string): Promise<boolean> {
    if (this.destroyed) return Promise.resolve(false)
    const targetCodec = codec || DEFAULT_CODEC
    const run = async (): Promise<boolean> => {
      if (this.destroyed) return false
      return this.configureInternal(targetCodec)
    }
    this.configChain = this.configChain.then(run, run)
    return this.configChain
  }

  private async configureInternal(targetCodec: string): Promise<boolean> {
    if (typeof window === 'undefined' || !('VideoDecoder' in window)) {
      console.warn('[Scrcpy] Browser does not support WebCodecs VideoDecoder. Using fallback.')
      return false
    }

    if (
      this.isConfigured &&
      this.configuredCodec === targetCodec &&
      this.decoder?.state === 'configured'
    ) {
      return true
    }

    const activeGen = ++this.generation
    this.isConfiguring = true

    try {
      let chosen: (typeof ACCEL_TIERS)[number] | null = null
      for (let tier = this.accelTier; tier < ACCEL_TIERS.length; tier++) {
        try {
          // @ts-ignore - VideoDecoder global
          const support = await VideoDecoder.isConfigSupported({
            codec: targetCodec,
            optimizeForLatency: true,
            hardwareAcceleration: ACCEL_TIERS[tier],
          })
          if (this.destroyed || activeGen !== this.generation) {
            return false
          }
          if (support?.supported) {
            chosen = ACCEL_TIERS[tier]
            this.accelTier = tier
            break
          }
        } catch {
          // Probe failure counts as unsupported; try the next tier.
        }
      }

      if (this.destroyed || activeGen !== this.generation) {
        return false
      }

      if (!chosen) {
        chosen = 'prefer-software'
        this.accelTier = ACCEL_TIERS.length - 1
      }

      if (!this.decoder || this.decoder.state === 'closed') {
        const decoderGen = activeGen
        // @ts-ignore - VideoDecoder global
        this.decoder = new VideoDecoder({
          output: (frame: any) => {
            if (this.destroyed) {
              try {
                frame.close()
              } catch {}
              return
            }
            this.onFrame(frame)
          },
          error: (err: any) => {
            if (this.destroyed || decoderGen !== this.generation) return
            console.error('[WebCodecs] Decoder error:', err)
            this.handleFailure(decoderGen)
          },
        })
      } else if (this.decoder.state === 'configured') {
        this.decoder.reset()
      }

      if (this.decoder.state === 'closed') {
        return false
      }

      this.decoder.configure({
        codec: targetCodec,
        optimizeForLatency: true,
        hardwareAcceleration: chosen,
      })

      this.isConfigured = true
      this.configuredCodec = targetCodec
      this.awaitingKeyframe = true

      if (this.pendingKeyframe) {
        const { data, pts } = this.pendingKeyframe
        this.pendingKeyframe = null
        if (this.decoder && this.decoder.state === 'configured') {
          try {
            // @ts-ignore - EncodedVideoChunk global
            this.decoder.decode(
              new EncodedVideoChunk({ type: 'key', timestamp: pts, data })
            )
            this.awaitingKeyframe = false
          } catch (err) {
            console.warn('[WebCodecs] Buffered keyframe decode failed:', err)
          }
        }
      }

      // If still waiting for a keyframe after configure, ask the server for one.
      if (this.awaitingKeyframe) {
        queueMicrotask(() => {
          if (!this.destroyed && activeGen === this.generation && this.awaitingKeyframe) {
            this.onNeedKeyframe?.()
          }
        })
      }

      console.info(`[WebCodecs] Decoder configured: ${targetCodec} (${chosen})`)
      return true
    } catch (err) {
      console.warn('[WebCodecs] Configuration error:', err)
      if (!this.destroyed && activeGen === this.generation) {
        this.handleFailure(activeGen)
      }
      return false
    } finally {
      if (activeGen === this.generation) {
        this.isConfiguring = false
      }
    }
  }

  private decodeChunk(type: 'key' | 'delta', timestamp: number, data: Uint8Array): void {
    const decoder = this.decoder
    if (!decoder || decoder.state !== 'configured' || this.destroyed) {
      return
    }
    try {
      // @ts-ignore - EncodedVideoChunk global
      const chunk = new EncodedVideoChunk({ type, timestamp, data })
      if (this.decoder === decoder && decoder.state === 'configured') {
        decoder.decode(chunk)
      }
    } catch (err) {
      console.warn('[WebCodecs] Error decoding chunk:', err)
    }
  }

  private handleFailure(failedGen: number): void {
    if (this.destroyed || failedGen !== this.generation) return

    this.isConfigured = false
    this.configuredCodec = ''
    this.awaitingKeyframe = true
    this.closeDecoderInstance()

    if (this.accelTier < ACCEL_TIERS.length - 1) {
      this.accelTier++
      console.warn(`[WebCodecs] Retrying decoder with ${ACCEL_TIERS[this.accelTier]}`)
      this.onNeedKeyframe?.()
      void this.configure(this.codecName)
    } else {
      console.error('[WebCodecs] All decoder acceleration tiers failed.')
    }
  }

  private closeDecoderInstance(): void {
    if (this.decoder) {
      try {
        if (this.decoder.state !== 'closed') {
          this.decoder.close()
        }
      } catch {}
      this.decoder = null
    }
  }

  /**
   * Reset decoder state for a fresh stream while keeping the instance usable.
   */
  public reset(): void {
    this.generation++
    this.isConfiguring = false
    this.isConfigured = false
    this.configuredCodec = ''
    this.codecName = DEFAULT_CODEC
    this.accelTier = 0
    this.awaitingKeyframe = false
    this.pendingKeyframe = null
    this.cachedSpsPps = null
    this.closeDecoderInstance()
  }

  /**
   * Permanently tear down the decoder instance.
   */
  public destroy(): void {
    this.destroyed = true
    this.reset()
  }
}
