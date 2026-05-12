export function formatPoints(value?: number | null) {
  return Number(value || 0).toLocaleString('zh-CN')
}

export function formatDateTime(value?: string | null) {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  return date.toLocaleString('zh-CN', { hour12: false })
}

export function compactId(value: string, head = 8, tail = 6) {
  if (!value || value.length <= head + tail + 3) return value || '-'
  return `${value.slice(0, head)}...${value.slice(-tail)}`
}

export function prettyJson(raw?: unknown) {
  if (!raw) return '-'
  if (typeof raw !== 'string') {
    return JSON.stringify(raw, null, 2)
  }
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}
