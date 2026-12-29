export interface NVItem {
  id: number
  name: string
  category: string
  description: string
  size: number
  is_extended: boolean
  data_type: 'hex' | 'bcd' | 'ascii' | 'binary'
  read_only: boolean
}

export interface NVReadResult {
  id: number
  name: string
  category: string
  index: number
  data_hex: string
  formatted: string
  data_type: string
  size: number
  success: boolean
  error?: string
}

export interface NVBackupStats {
  current: number
  total: number
  success: number
  failed: number
  skipped: number
  done: boolean
  error?: string
}

export function isNvNotAvailableResult(readResult: NVReadResult | null): boolean {
  if (!readResult || readResult.success || !readResult.error) return false
  const err = readResult.error.toLowerCase()
  return (
    err.includes('rejected') ||
    err.includes('bad command') ||
    err.includes('bad_cmd') ||
    err.includes('0x13') ||
    err.includes('status=4') ||
    err.includes('status=5') ||
    err.includes('status=6') ||
    err.includes('status=8') ||
    err.includes('not active') ||
    err.includes('not defined') ||
    err.includes('unsupported')
  )
}

export function categoryColor(cat: string): string {
  const map: Record<string, string> = {
    Identity: 'text-cyan-400 border-cyan-500/40 bg-cyan-500/10',
    Network: 'text-blue-400 border-blue-500/40 bg-blue-500/10',
    Security: 'text-red-400 border-red-500/40 bg-red-500/10',
    Radio: 'text-purple-400 border-purple-500/40 bg-purple-500/10',
    System: 'text-orange-400 border-orange-500/40 bg-orange-500/10',
    User: 'text-green-400 border-green-500/40 bg-green-500/10',
    Advanced: 'text-yellow-400 border-yellow-500/40 bg-yellow-500/10',
  }
  return map[cat] ?? 'text-muted border-border bg-card'
}

export function dataTypeBadge(dt: string): string {
  const map: Record<string, string> = {
    bcd: 'text-emerald-400 border-emerald-500/40 bg-emerald-500/10',
    ascii: 'text-sky-400 border-sky-500/40 bg-sky-500/10',
    binary: 'text-violet-400 border-violet-500/40 bg-violet-500/10',
    hex: 'text-amber-400 border-amber-500/40 bg-amber-500/10',
  }
  return map[dt] ?? 'text-muted border-border bg-card'
}

export function fmtHex(h: string): string {
  return h.toUpperCase().match(/.{1,2}/g)?.join(' ') ?? h
}
