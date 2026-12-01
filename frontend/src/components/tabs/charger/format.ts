export function formatCurrent(ma: number): string {
  if (Math.abs(ma) < 1) return '0 mA'
  const sign = ma > 0 ? '+' : ''
  return `${sign}${Math.round(ma)} mA`
}
