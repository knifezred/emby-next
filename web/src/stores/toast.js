import { reactive } from 'vue'

export const toastState = reactive({ items: [] })
let seq = 0
const timers = new Map()

export function dismissToast(id) {
  const i = toastState.items.findIndex((t) => t.id === id)
  if (i >= 0) toastState.items.splice(i, 1)
  const timer = timers.get(id)
  if (timer) { clearTimeout(timer); timers.delete(id) }
}

export function toast(message, type = 'info') {
  if (!message) return
  const id = ++seq
  toastState.items.push({ id, message: String(message), type })
  if (toastState.items.length > 4) toastState.items.shift()
  timers.set(id, setTimeout(() => dismissToast(id), 3400))
  return id
}

export function toastError(err) {
  if (err && err.handled) return
  toast((err && err.message) || '操作失败', 'error')
}
