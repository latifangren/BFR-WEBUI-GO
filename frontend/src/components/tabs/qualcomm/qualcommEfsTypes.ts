export interface EfsEntry {
  name: string
  path: string
  type: 'dir' | 'file' | 'link' | 'item' | 'unknown'
  mode: number
  size: number
  target?: string
  mtime?: string
}

export interface StatFSInfo {
  path: string
  block_size: number
  total_blocks: number
  free_blocks: number
  total_bytes: number
  free_bytes: number
  used_bytes: number
  used_percent: number
}

export interface EfsStatus {
  connected: boolean
  is_qualcomm: boolean
  readonly: boolean
  transport: string
  subsys: number
  unlocked_spc: boolean
  statfs?: StatFSInfo
  error?: string
}

export interface CarrierPolicyComponent {
  band: number
  dl_class: string
  dl_mimo: string
  dl_streams: number
  ul_class: string
}

export interface CarrierPolicyCombo {
  raw_combo_string: string
  components: CarrierPolicyComponent[]
  bcs: string
  total_streams: number
  combo_string: string
}

export interface CarrierPolicyParseResult {
  total_combos: number
  policy_name?: string
  policy_ver?: string
  max_streams: number
  bands_supported: number[]
  combos: CarrierPolicyCombo[]
}

export interface FileContent {
  path: string
  size: number
  is_binary: boolean
  text_content?: string
  data_hex?: string
  data_base64?: string
  carrier_policy?: CarrierPolicyParseResult
}

export interface NVItemResult {
  item: number
  index: number
  data_hex: string
  status: number
  status_str: string
}

export const SAMPLE_CARRIER_POLICY = `<ca_band_combos string="4A2A-2A2-mAll;4A2-2A2A-mAll;5A2A-2A2-mAll;5A2-2A2A-mAll;66A2A-2A2-mAll;66A2-2A2A-mAll;4A2A-4A2-mAll;5A2A-4A2-mAll;5A2-4A2A-mAll;66A2A-5A2-mAll;66A2-5A2A-mAll;26A2A-25A2-mAll;26A2-25A2A-mAll;41A2A-41A2-mAll;66A2A-66A2-mAll;1C22A-mAll;66C22A-mAll;5A2A-4A2-2A2-mAll;5A2-4A2A-2A2-mAll;5A2-4A2-2A2A-mAll;66A2A-5A2-2A2-mAll;66A2-5A2A-2A2-mAll;66A2-5A2-2A2A-mAll;66A2A-66A2-2A2-mAll;66A2-66A2-2A2A-mAll;5A2A-4A2-4A2-mAll;5A2-4A2A-4A2-mAll;66A2A-66C22-mAll;66A2-66C22A-mAll;66A2A-66A2-5A2-mAll;66A2-66A2-5A2A-mAll;66C22A-5A2-mAll;66C22-5A2A-mAll;41A2A-41C22-mAll;41A2-41C22A-mAll;41D222A-mAll;46C22-2A2A-mAll;46C22-4A2A-mAll;66A2A-46C22-mAll;" />`

export function formatEfsBytes(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return `${(bytes / Math.pow(k, i)).toFixed(1)} ${sizes[i]}`
}
