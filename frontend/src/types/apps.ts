export interface AppInfo {
  package_name: string
  label: string
  apk_path?: string
  is_system: boolean
  is_enabled: boolean
  is_protected: boolean
}

export interface AppsResponse {
  apps: AppInfo[]
  total: number
}

export interface StorageBreakdown {
  app_bytes: number
  data_bytes: number
  cache_bytes: number
  total_bytes: number
}

export interface AppDetail extends AppInfo {
  version_name?: string
  version_code?: number
  installer?: string
  first_install?: string
  last_update?: string
  data_dir?: string
  primary_abi?: string
  permissions?: string[]
  storage: StorageBreakdown
  cache_only_method?: string
}

export interface ProcessInfo {
  pid: number
  package_name?: string
  name: string
  uid: number
  rss_bytes: number
  cpu_percent: number
  state?: string
}

export interface ProcessesResponse {
  processes: ProcessInfo[]
  total: number
}

export interface Capabilities {
  root_available: boolean
  pm_available: boolean
  cache_only_supported: boolean
  trim_caches_supported: boolean
  android_release?: string
  android_sdk?: string
  probed_at: string
}

export interface InstallJob {
  id: string
  kind: string
  package?: string
  status: 'running' | 'done' | 'failed'
  progress?: string
  output?: string
  error?: string
  created_at: string
  done_at?: string
}
