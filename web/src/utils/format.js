export function fmtBytes(n) {
  n = Number(n || 0)
  if (n > 1 << 30) return (n / (1 << 30)).toFixed(2) + ' GiB'
  if (n > 1 << 20) return (n / (1 << 20)).toFixed(1) + ' MiB'
  if (n > 1 << 10) return (n / (1 << 10)).toFixed(0) + ' KiB'
  return n + ' B'
}

export function fmtNum(n) {
  return Number(n || 0).toLocaleString('zh-CN')
}

export function fmtRuntime(ticks) {
  if (!ticks) return ''
  const mins = Math.round(ticks / 600000000)
  if (mins < 60) return mins + ' 分钟'
  return Math.floor(mins / 60) + ' 小时 ' + (mins % 60) + ' 分'
}

export function fmtTime(s) {
  if (!s) return ''
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return s
  const p = (x) => String(x).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}

export function fmtDate(s) {
  if (!s) return ''
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return String(s).slice(0, 10)
  const p = (x) => String(x).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

export function initialOf(name) {
  return String(name || '?').trim().slice(0, 1).toUpperCase() || '?'
}

export function clampText(s, max) {
  const str = String(s || '')
  return str.length > max ? str.slice(0, max) + '…' : str
}
