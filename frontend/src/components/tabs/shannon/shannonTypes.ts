// Shared TypeScript interfaces and static band definitions for Shannon modem UI.

export interface ShannonStatus {
  is_shannon: boolean
  device_model: string
  soc: string
  modem_type?: string
  router_available: boolean
  dm_available: boolean
  active_slot: number
  mode: string // 'both' | 'sa' | 'nsa' | 'lte_only'
  lte_manual_enabled: boolean
  active_lte_bands: number[]
  sa_manual_enabled: boolean
  active_sa_bands: number[]
  nsa_manual_enabled: boolean
  active_nsa_bands: number[]
  wcdma_manual_enabled: boolean
  active_wcdma_bands: number[]
  gsm_manual_enabled: boolean
  active_gsm_bands: number[]
  active_rats: string[]
  vonr_state: number
  supported_lte: number[]
  supported_sa: number[]
  supported_wcdma: number[]
  supported_gsm: number[]
  nsg_running: boolean
  status_message?: string
}

export const availableLTEBands = [
  { band: 1, label: 'B1', name: '2100 MHz FDD' },
  { band: 2, label: 'B2', name: '1900 MHz PCS' },
  { band: 3, label: 'B3', name: '1800 MHz FDD' },
  { band: 4, label: 'B4', name: '1700/2100 AWS' },
  { band: 5, label: 'B5', name: '850 MHz FDD' },
  { band: 7, label: 'B7', name: '2600 MHz FDD' },
  { band: 8, label: 'B8', name: '900 MHz FDD' },
  { band: 12, label: 'B12', name: '700 MHz Lower' },
  { band: 13, label: 'B13', name: '700 MHz Upper' },
  { band: 14, label: 'B14', name: '700 MHz FirstNet' },
  { band: 17, label: 'B17', name: '700 MHz Lower' },
  { band: 18, label: 'B18', name: '800 MHz Japan' },
  { band: 19, label: 'B19', name: '800 MHz Japan' },
  { band: 20, label: 'B20', name: '800 MHz EU' },
  { band: 25, label: 'B25', name: '1900 MHz Ext' },
  { band: 26, label: 'B26', name: '850 MHz Ext' },
  { band: 28, label: 'B28', name: '700 MHz APT' },
  { band: 29, label: 'B29', name: '700 MHz SDL' },
  { band: 30, label: 'B30', name: '2300 MHz WCS' },
  { band: 32, label: 'B32', name: '1500 MHz L-Band' },
  { band: 38, label: 'B38', name: '2600 MHz TDD' },
  { band: 39, label: 'B39', name: '1900 MHz TDD' },
  { band: 40, label: 'B40', name: '2300 MHz TDD' },
  { band: 41, label: 'B41', name: '2500 MHz TDD' },
  { band: 46, label: 'B46', name: '5200 MHz LAA' },
  { band: 48, label: 'B48', name: '3600 MHz CBRS' },
  { band: 66, label: 'B66', name: '1700/2100 Ext' },
  { band: 71, label: 'B71', name: '600 MHz US' },
]

export const availableNRBands = [
  { band: 1, label: 'n1', name: '2100 MHz Sub-6' },
  { band: 2, label: 'n2', name: '1900 MHz PCS' },
  { band: 3, label: 'n3', name: '1800 MHz Sub-6' },
  { band: 5, label: 'n5', name: '850 MHz Sub-6' },
  { band: 7, label: 'n7', name: '2600 MHz Sub-6' },
  { band: 8, label: 'n8', name: '900 MHz Sub-6' },
  { band: 12, label: 'n12', name: '700 MHz Sub-6' },
  { band: 20, label: 'n20', name: '800 MHz Sub-6' },
  { band: 25, label: 'n25', name: '1900 MHz Sub-6' },
  { band: 26, label: 'n26', name: '850 MHz Sub-6' },
  { band: 28, label: 'n28', name: '700 MHz Sub-6' },
  { band: 29, label: 'n29', name: '700 MHz SDL' },
  { band: 30, label: 'n30', name: '2300 MHz WCS' },
  { band: 38, label: 'n38', name: '2600 MHz Sub-6' },
  { band: 40, label: 'n40', name: '2300 MHz Sub-6' },
  { band: 41, label: 'n41', name: '2500 MHz Sub-6' },
  { band: 48, label: 'n48', name: '3600 MHz CBRS' },
  { band: 66, label: 'n66', name: '1700/2100 Sub-6' },
  { band: 70, label: 'n70', name: 'AWS-4' },
  { band: 71, label: 'n71', name: '600 MHz Sub-6' },
  { band: 75, label: 'n75', name: '1500 MHz SDL' },
  { band: 77, label: 'n77', name: '3700 MHz C-Band' },
  { band: 78, label: 'n78', name: '3500 MHz Mid-Band' },
  { band: 79, label: 'n79', name: '4700 MHz Sub-6' },
  { band: 257, label: 'n257', name: '28 GHz mmWave' },
  { band: 258, label: 'n258', name: '26 GHz mmWave' },
  { band: 260, label: 'n260', name: '39 GHz mmWave' },
  { band: 261, label: 'n261', name: '28 GHz mmWave' },
]

export const availableWCDMABands = [
  { band: 1, label: 'B1', name: '2100 MHz IMT' },
  { band: 2, label: 'B2', name: '1900 MHz PCS' },
  { band: 4, label: 'B4', name: '1700/2100 AWS' },
  { band: 5, label: 'B5', name: '850 MHz CLR' },
  { band: 8, label: 'B8', name: '900 MHz GSM' },
]

export const availableGSMBands = [
  { band: 850, label: 'GSM 850', name: '850 MHz Cellular' },
  { band: 900, label: 'GSM 900', name: '900 MHz E-GSM' },
  { band: 1800, label: 'DCS 1800', name: '1800 MHz DCS' },
  { band: 1900, label: 'PCS 1900', name: '1900 MHz PCS' },
]

// --- LTE CA TYPES ---
export interface Component {
  band: number
  bwClassMimoDl: number
  bwClassMimoUl: number
  dl_class: string
  dl_mimo: number
  ul_class: string
}

export interface Combo {
  components: Component[]
  bcs: number
  configMaskLow: number
  configMaskHigh: number
  conf_ids: number[]
  combo_string: string
  total_streams: number
}

export interface CAEditorStatus {
  supported_device: boolean
  device_model: string
  tensor_gen: string
  detected_paths: string[]
  active_file_path?: string
  combo_count: number
  version: number
  bitmask: number
  warning_message?: string
}

export interface ValidationResult {
  valid: boolean
  error_count: number
  warning_count: number
  issues: string[]
}

// --- 5G NR & EN-DC TYPES ---
export interface NRComponent {
  band: number
  is_nr: boolean
  is_fr2: boolean
  bw_class_dl: string
  bw_class_ul: string
  mimo_dl: number
  mimo_ul: number
  modulation_dl: string
  modulation_ul: string
  max_scs: number
  max_bw_dl: number
  max_bw_ul: number
  bw_90mhz_supported: boolean
  srs_tx_switch?: string
}

export interface NRCombo {
  type: 'ENDC' | 'NRCA' | 'NRDC' | string
  components_lte: NRComponent[]
  components_nr: NRComponent[]
  bcs_nr: number
  bcs_eutra: number
  bcs_intra_endc: number
  sku_bitmask: number
  power_class: string
  combo_string: string
  total_dl_streams: number
}

export interface NREditorStatus {
  supported_device: boolean
  device_model: string
  tensor_gen: string
  detected_paths: string[]
  active_file_path?: string
  total_combos: number
  endc_count: number
  nrca_count: number
  nrdc_count: number
  version: number
  id: number
  warning_message?: string
}
