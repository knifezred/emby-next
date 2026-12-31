import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, shallowReactive, shallowRef, watch } from 'vue'

const PAGE_SIZE = 60
const CACHE_PAGES = 5
// Very tall absolute offsets can leave rows in the DOM but outside the
// browser's paintable range. Compress scrollbar travel, never card height.
const MAX_HEIGHT = 6000000

export function scrollGeometry(metrics, total, viewport) {
  const logical = Math.ceil(total / metrics.columns) * metrics.stride
  const height = Math.min(MAX_HEIGHT, logical)
  const travel = Math.max(1, height - viewport)
  return { height, travel, excess: logical - height }
}

export function scrollShift(geometry, offset) {
  return Math.round(geometry.excess * Math.min(1, Math.max(0, offset) / geometry.travel))
}

// The container represents the complete result height. Only its visible rows
// and a small margin above and below are actually mounted.
export function gridMetrics(width, list) {
  if (list) return { columns: 1, stride: 118, gap: 0 }
  const gap = width < 720 ? 12 : 18
  const min = width < 720 ? 124 : 166
  const columns = Math.max(2, Math.floor((width + gap) / (min + gap)))
  const posterWidth = (width - gap * (columns - 1)) / columns
  return { columns, stride: Math.ceil(posterWidth * 1.5) + 78, gap }
}

export function visibleRange({ columns, stride }, total, offset, height) {
  const rows = Math.ceil(total / columns)
  const row = Math.min(Math.max(0, rows - 1), Math.floor(Math.max(0, offset) / stride))
  const start = Math.max(0, row - 2)
  const end = Math.min(rows, row + Math.ceil(height / stride) + 3, start + Math.floor(120 / columns))
  return {
    first: start * columns, end: Math.min(total, end * columns),
    top: start * stride, anchor: row * columns,
  }
}

export function useMovieWindow(viewMode, fetchPage) {
  const container = ref(null)
  const metrics = shallowRef(gridMetrics(1024, viewMode.value === 'list'))
  const total = ref(null)
  const pages = shallowReactive(new Map())
  const pending = shallowReactive(new Map())
  const failures = shallowReactive(new Map())
  // Only the ids survive eviction, preserving “select all loaded” across pages.
  const seen = new Set()
  const byId = new Map()
  const loadedCount = ref(0)
  const firstRow = ref(0)
  const height = ref(window.innerHeight)
  const geometry = computed(() => scrollGeometry(metrics.value, total.value || 0, height.value))
  // Scroll pixels within the same row must not invalidate any Vue render.
  const range = computed(() => visibleRange(metrics.value, total.value || 0, firstRow.value * metrics.value.stride, height.value))
  const needed = computed(() => {
    if (total.value === null) return [0]
    const result = []
    for (let p = Math.floor(range.value.first / PAGE_SIZE); p * PAGE_SIZE < range.value.end; p++) result.push(p)
    return result
  })
  const visible = computed(() => {
    const items = []
    for (let i = range.value.first; i < range.value.end; i++) {
      items.push({ index: i, item: pages.get(Math.floor(i / PAGE_SIZE))?.[i % PAGE_SIZE] })
    }
    return items
  })
  const error = computed(() => needed.value.map(p => failures.get(p)).find(Boolean))
  const loading = computed(() => pending.size > 0)

  function findItem(id) {
    return byId.get(id)
  }

  async function load(page) {
    const request = new AbortController()
    pending.set(page, request)
    try {
      const result = await fetchPage(page * PAGE_SIZE, PAGE_SIZE, request.signal)
      if (request.signal.aborted) return
      const list = result.Items || []
      total.value = Number(result.TotalRecordCount ?? list.length)
      if (list.length === 0 && total.value > page * PAGE_SIZE) throw new Error('未返回本页数据')
      const items = reactive(list)
      for (const item of items) {
        const id = String(item.Id)
        seen.add(id)
        byId.set(id, item)
      }
      loadedCount.value = seen.size
      pages.set(page, items)
      if (pages.size > CACHE_PAGES) {
        const oldest = [...pages.keys()].find(p => !needed.value.includes(p))
        for (const item of pages.get(oldest)) {
          const id = String(item.Id)
          if (byId.get(id) === item) byId.delete(id)
        }
        pages.delete(oldest)
      }
    } catch (err) {
      if (!request.signal.aborted) failures.set(page, err.message || '加载失败')
    } finally {
      if (pending.get(page) === request) pending.delete(page)
    }
  }

  function sync() {
    for (const [page, request] of pending) {
      if (!needed.value.includes(page)) {
        request.abort()
        pending.delete(page)
      }
    }
    for (const page of failures.keys()) {
      if (!needed.value.includes(page)) failures.delete(page)
    }
    for (const page of needed.value) {
      if (!pages.has(page) && !pending.has(page) && !failures.has(page)) load(page)
    }
  }

  function clear() {
    for (const request of pending.values()) request.abort()
    pending.clear()
    pages.clear()
    failures.clear()
    seen.clear()
    byId.clear()
    loadedCount.value = 0
  }

  function reload(keepPosition = false) {
    clear()
    if (!keepPosition) {
      total.value = null
      firstRow.value = 0
      container.value?.style.removeProperty('--shift')
    } else if (!total.value) total.value = null
    sync()
  }

  function retry() {
    failures.clear()
    sync()
  }

  let frame = 0
  let observer
  function measure() {
    frame = 0
    if (!container.value) return
    const rect = container.value.getBoundingClientRect()
    height.value = window.innerHeight
    const offset = Math.max(0, -rect.top)
    const shift = scrollShift(geometry.value, offset)
    if (shift || container.value.style.getPropertyValue('--shift')) {
      container.value.style.setProperty('--shift', shift + 'px')
    }
    firstRow.value = Math.floor((offset + shift) / metrics.value.stride)
    const next = gridMetrics(rect.width || 1024, viewMode.value === 'list')
    if (next.columns !== metrics.value.columns || next.stride !== metrics.value.stride) {
      const anchor = range.value.anchor
      metrics.value = next
      if (anchor && rect.top < 0) {
        firstRow.value = Math.floor(anchor / next.columns)
        const { travel, excess } = geometry.value
        const top = Math.round(firstRow.value * next.stride * travel / (travel + excess))
        nextTick(() => {
          if (container.value) window.scrollBy(0, container.value.getBoundingClientRect().top + top)
        })
      }
    }
  }

  function schedule() {
    if (!frame) frame = window.requestAnimationFrame(measure)
  }

  watch(() => needed.value.join(','), sync)
  watch(viewMode, measure, { flush: 'post' })
  onMounted(() => {
    measure()
    sync()
    window.addEventListener('scroll', schedule, { passive: true })
    window.addEventListener('resize', schedule)
    if (typeof ResizeObserver !== 'undefined') {
      observer = new ResizeObserver(schedule)
      observer.observe(container.value)
    }
  })
  onBeforeUnmount(() => {
    window.removeEventListener('scroll', schedule)
    window.removeEventListener('resize', schedule)
    observer?.disconnect()
    if (frame) window.cancelAnimationFrame(frame)
    clear()
  })
  return { container, metrics, total, geometry, range, visible, loading, error, seen, loadedCount, findItem, reload, retry }
}
