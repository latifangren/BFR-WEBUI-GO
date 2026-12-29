export type StreamEngine = 'webcodecs' | 'mjpeg' | 'idle'

export interface StreamMetadata {
  type: 'metadata'
  width?: number
  height?: number
  videoWidth?: number
  videoHeight?: number
  engine?: StreamEngine | string
  codec?: string
  encoder?: string
}

export interface StreamStatusMessage {
  type: 'status'
  state: 'stopped' | 'replaced' | 'error' | string
  reason?: string
}

export interface ParsedH264Packet {
  flag: number
  pts: number
  nalData: Uint8Array
}

export interface ScrcpySettings {
  maxSize: number
  bitRate: number
  maxFps: number
  displayId: number
  stayAwake: boolean
  turnScreenOff: boolean
}
