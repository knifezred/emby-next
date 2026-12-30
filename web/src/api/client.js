import { computed, reactive } from 'vue'
import { emit } from '../stores/events'

const TOKEN_KEY = 'embynext_token'
const USER_KEY = 'embynext_user'
const DEVICE_KEY = 'embynext_device_id'

function readStoredUser() {
  try { return JSON.parse(localStorage.getItem(USER_KEY) || 'null') } catch (e) { return null }
}

export const session = reactive({
  token: localStorage.getItem(TOKEN_KEY) || '',
  user: readStoredUser(),
  server: null,
  ws: null,
  wsTimer: null,
  booted: false,
})

export const isAdmin = computed(() => !!(session.user && session.user.Policy && session.user.Policy.IsAdministrator))
export const currentUserId = computed(() => (session.user ? String(session.user.Id) : ''))

let unauthorizedHandler = null
export function setUnauthorizedHandler(fn) {
  unauthorizedHandler = fn
}

export async function api(path, opts = {}) {
  const headers = { Accept: 'application/json', ...(opts.headers || {}) }
  if (session.token) headers['X-Emby-Token'] = session.token
  let body = opts.body
  if (body && typeof body !== 'string') {
    headers['Content-Type'] = 'application/json'
    body = JSON.stringify(body)
  }
  const res = await fetch(path, {
    method: opts.method || 'GET',
    headers,
    body,
    signal: opts.signal,
  })
  const text = await res.text()
  let data = null
  if (text) {
    try { data = JSON.parse(text) } catch (e) { data = text }
  }
  if (res.status === 401 && session.token && !opts.noAuthRedirect) {
    clearSession()
    if (unauthorizedHandler) unauthorizedHandler()
    const err = new Error('登录已失效，请重新登录')
    err.status = 401
    err.handled = true
    throw err
  }
  if (!res.ok) {
    const msg = (data && (data.Message || data.Error)) || `请求失败 (${res.status})`
    const err = new Error(msg)
    err.status = res.status
    throw err
  }
  return data
}

export function clearSession() {
  session.token = ''
  session.user = null
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_KEY)
  if (session.ws) {
    try { session.ws.close() } catch (e) { /* ignore */ }
    session.ws = null
  }
  clearInterval(session.wsTimer)
}

export function saveSession(auth) {
  session.token = auth.AccessToken
  session.user = auth.User
  localStorage.setItem(TOKEN_KEY, session.token)
  localStorage.setItem(USER_KEY, JSON.stringify(session.user))
  connectWS()
}

export function deviceId() {
  let id = localStorage.getItem(DEVICE_KEY)
  if (!id) {
    id = 'web-' + Math.random().toString(36).slice(2) + Date.now().toString(36)
    localStorage.setItem(DEVICE_KEY, id)
  }
  return id
}

export async function bootSession() {
  try {
    session.server = await api('/System/Info/Public', { noAuthRedirect: true })
  } catch (e) {
    session.server = null
  }
  if (session.token) {
    try {
      const me = await api('/Users/Me', { noAuthRedirect: true })
      session.user = me
      localStorage.setItem(USER_KEY, JSON.stringify(me))
      connectWS()
    } catch (e) {
      clearSession()
    }
  }
  session.booted = true
}

export async function logout() {
  try { await api('/Sessions/Logout', { method: 'POST', noAuthRedirect: true }) } catch (e) { /* ignore */ }
  clearSession()
}

export function connectWS() {
  if (!session.token || session.ws) return
  if (typeof WebSocket === 'undefined') return
  try {
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(`${proto}//${location.host}/embywebsocket?api_key=${encodeURIComponent(session.token)}`)
    session.ws = ws
    ws.onopen = () => {
      clearInterval(session.wsTimer)
      session.wsTimer = setInterval(() => {
        try { ws.send('KeepAlive') } catch (e) { /* ignore */ }
      }, 30000)
    }
    ws.onmessage = ({ data }) => {
      if (session.ws !== ws || typeof data !== 'string' || !data.startsWith('{')) return
      let event
      try { event = JSON.parse(data) } catch (e) { return }
      if (event.MessageType === 'UserDataChanged' && String(event.Data && event.Data.UserId) === currentUserId.value) {
        const list = (event.Data && event.Data.UserDataList) || []
        for (const change of list) {
          const id = String(change.ItemId)
          if (!/^\d+$/.test(id)) continue
          emit('user-data', change)
        }
        emit('user-data-list', list)
      } else if (event.MessageType === 'LibraryChanged') {
        emit('library-changed', event.Data || {})
      }
    }
    ws.onclose = () => {
      clearInterval(session.wsTimer)
      if (session.ws === ws) session.ws = null
      if (session.token) setTimeout(connectWS, 5000)
    }
    ws.onerror = () => {
      try { ws.close() } catch (e) { /* ignore */ }
    }
  } catch (e) {
    /* WebSocket is an enhancement; browsing still works without it. */
  }
}

export function imageURL(id, type = 'Primary', width = 320, index = null) {
  const idx = index == null ? '' : `/${index}`
  return `/Items/${encodeURIComponent(id)}/Images/${encodeURIComponent(type)}${idx}?maxWidth=${width}&api_key=${encodeURIComponent(session.token)}`
}

export function movieQuery(params) {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(params || {})) {
    if (v === undefined || v === null || v === '') continue
    q.set(k, String(v))
  }
  return q.toString()
}
