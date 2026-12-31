import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { api, movieQuery } from '@/api/client'
import { pager } from '@/utils/labels'

// Directory and admin pages hold just one server page. Superseded requests
// cannot publish results, including during the search debounce interval.
export function usePagedList(fetchPage, { size = 50, search, filters = [], immediate = true } = {}) {
  const page = ref(1)
  const total = ref(0)
  const rows = shallowRef([])
  const loading = ref(true)
  const loadError = ref('')
  const totalPages = computed(() => Math.max(1, Math.ceil(total.value / size)))
  let timer
  let request
  let disposed = false

  function cancel() {
    clearTimeout(timer)
    request?.abort()
  }

  async function load() {
    if (disposed) return
    cancel()
    request = new AbortController()
    const { signal } = request
    loading.value = true
    loadError.value = ''
    try {
      const start = (page.value - 1) * size
      const result = await fetchPage({ StartIndex: start, Limit: size }, signal)
      if (signal.aborted) return
      rows.value = result.items ?? result.Items ?? []
      total.value = Number(result.totalRecordCount ?? result.TotalRecordCount ?? result.total ?? rows.value.length)
      if (page.value > totalPages.value) {
        page.value = totalPages.value
        return load()
      }
    } catch (err) {
      if (signal.aborted) return
      loadError.value = err.message || '加载失败'
      rows.value = []
    } finally {
      if (!signal.aborted) loading.value = false
    }
  }

  function onPage(next) {
    if (!Number.isInteger(next) || next < 1 || next > totalPages.value || next === page.value) return
    page.value = next
    if (immediate && window.scrollY > 0) window.scrollTo(0, 0)
    load()
  }

  watch([search || (() => null), ...filters], (values, previous) => {
    cancel()
    page.value = 1
    loading.value = true
    if (values[0] !== previous[0]) timer = setTimeout(load, 300)
    else load()
  })

  if (immediate) onMounted(load)
  onBeforeUnmount(() => {
    disposed = true
    cancel()
  })
  return { page, total, totalPages, rows, loading, loadError, load, onPage }
}

export function useAdminTable(resource, search, filters, params) {
  const size = 50
  const result = usePagedList((paging, signal) => {
    const query = movieQuery({ ...paging, Q: search.value.trim(), ...params() })
    return api(`/EmbyNext/Admin/${resource}?${query}`, { signal })
  }, { size, search, filters })
  const pagination = computed(() => pager(result.page.value, size, result.total.value))
  return { ...result, pagination }
}
