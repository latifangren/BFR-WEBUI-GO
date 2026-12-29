export interface ShortcutItem {
  id: string
  title?: string
  name?: string
  url: string
  icon_url?: string
  icon?: string
  category?: string
  description?: string
  created_at?: number
}

export function formatBytes(bytes: number): string {
  if (!bytes || bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return `${(bytes / Math.pow(k, i)).toFixed(1)} ${sizes[i]}`
}

export function formatUptime(seconds: number): string {
  if (!seconds || seconds <= 0) return '0m'
  const d = Math.floor(seconds / (3600 * 24))
  const h = Math.floor((seconds % (3600 * 24)) / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const parts = []
  if (d > 0) parts.push(`${d}d`)
  if (h > 0) parts.push(`${h}h`)
  parts.push(`${m}m`)
  return parts.join(' ')
}

export function formatUrlDomain(urlStr: string): string {
  try {
    const parsed = new URL(urlStr)
    return parsed.host || urlStr
  } catch {
    return urlStr.replace(/^https?:\/\//i, '').split('/')[0] || urlStr
  }
}

export function isImageUrl(val?: string): boolean {
  if (!val) return false
  return /^https?:\/\//i.test(val) || /^data:image/i.test(val) || /\.(png|jpe?g|svg|webp|ico)(\?.*)?$/i.test(val)
}

export function isEmoji(val?: string): boolean {
  if (!val) return false
  const trimmed = val.trim()
  return trimmed.length <= 4 && !/^[a-zA-Z0-9_\-\.]+$/.test(trimmed)
}
