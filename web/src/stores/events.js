// Minimal pub/sub used to decouple WebSocket pushes from views.
const listeners = new Map()

export function on(event, fn) {
  if (!listeners.has(event)) listeners.set(event, new Set())
  listeners.get(event).add(fn)
  return () => {
    const set = listeners.get(event)
    if (!set) return
    set.delete(fn)
    if (!set.size) listeners.delete(event)
  }
}

export function emit(event, payload) {
  const set = listeners.get(event)
  if (!set) return
  for (const fn of Array.from(set)) {
    try { fn(payload) } catch (e) { /* listener errors must not break dispatch */ }
  }
}
