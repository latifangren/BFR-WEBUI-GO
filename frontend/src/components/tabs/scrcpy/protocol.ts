import type {
  ParsedH264Packet,
  ScrcpySettings,
  StreamMetadata,
  StreamStatusMessage,
} from './types'

/**
 * Parse H.264 SPS NAL unit (type 7) into an RFC 6381 codec string (e.g. avc1.640033).
 */
export function parseH264Sps(nalData: Uint8Array): string | null {
  let i = 0
  while (i < nalData.length - 4) {
    const is3ByteStart = nalData[i] === 0 && nalData[i + 1] === 0 && nalData[i + 2] === 1
    const is4ByteStart =
      nalData[i] === 0 &&
      nalData[i + 1] === 0 &&
      nalData[i + 2] === 0 &&
      nalData[i + 3] === 1

    if (is3ByteStart || is4ByteStart) {
      const offset = is3ByteStart ? i + 3 : i + 4
      const nalType = nalData[offset] & 0x1f
      if (nalType === 7 && offset + 3 < nalData.length) {
        const profileIdc = nalData[offset + 1]
        const constraintFlags = nalData[offset + 2]
        const levelIdc = nalData[offset + 3]
        const toHex = (n: number) => n.toString(16).padStart(2, '0')
        return `avc1.${toHex(profileIdc)}${toHex(constraintFlags)}${toHex(levelIdc)}`
      }
    }
    i++
  }
  return null
}

/**
 * Extract 64-bit big-endian PTS from a packet header DataView (offset 1..8).
 */
export function parsePts(view: DataView): number {
  try {
    return Number(view.getBigUint64(1, false))
  } catch {
    const hi = view.getUint32(1, false)
    const lo = view.getUint32(5, false)
    return hi * 4294967296 + lo
  }
}

/**
 * Parse a WebCodecs H.264 binary packet:
 *   [0]    flag (2 = Config SPS/PPS, 1 = Keyframe, 0 = Delta)
 *   [1..8] PTS  (uint64 big-endian)
 *   [9..]  NAL bytes
 */
export function parseBinaryPacket(buffer: ArrayBuffer): ParsedH264Packet | null {
  if (buffer.byteLength < 9) return null
  const u8 = new Uint8Array(buffer)
  const view = new DataView(buffer)
  return {
    flag: u8[0],
    pts: parsePts(view),
    nalData: u8.subarray(9),
  }
}

/**
 * Detect JPEG SOI magic bytes (0xFF, 0xD8).
 */
export function isJpegData(u8: Uint8Array): boolean {
  return u8.length > 2 && u8[0] === 0xff && u8[1] === 0xd8
}

/**
 * Build the WebSocket endpoint path from the current stream settings.
 */
export function buildScrcpyWsPath(settings: ScrcpySettings): string {
  const queryParams = new URLSearchParams({
    max_size: settings.maxSize.toString(),
    bit_rate: settings.bitRate.toString(),
    max_fps: settings.maxFps.toString(),
    display_id: settings.displayId.toString(),
    stay_awake: settings.stayAwake ? 'true' : 'false',
    screen_off: settings.turnScreenOff ? 'true' : 'false',
  })
  return `/api/scrcpy/ws?${queryParams.toString()}`
}

/**
 * Type guard validating incoming metadata JSON payloads.
 */
export function isValidMetadata(msg: unknown): msg is StreamMetadata {
  if (!msg || typeof msg !== 'object') return false
  return (msg as { type?: unknown }).type === 'metadata'
}

/**
 * Type guard validating incoming stream status JSON payloads.
 */
export function isStatusMessage(msg: unknown): msg is StreamStatusMessage {
  if (!msg || typeof msg !== 'object') return false
  const candidate = msg as { type?: unknown; state?: unknown }
  return candidate.type === 'status' && typeof candidate.state === 'string'
}
