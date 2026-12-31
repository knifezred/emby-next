import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { ref } from 'vue'
import MovieBrowser from '@/components/media/MovieBrowser.vue'
import { gridMetrics, scrollGeometry, scrollShift, visibleRange } from '@/composables/useMovieWindow'
import { useAdminTable } from '@/composables/usePagedList'
import { session } from '@/api/client'

const response = data => ({ status: 200, ok: true, text: async () => JSON.stringify(data) })
let wrapper

beforeEach(() => {
  localStorage.clear()
  session.token = 'test'
  session.user = { Id: '1' }
})

afterEach(() => {
  wrapper?.unmount()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

describe('large libraries', () => {
  it.each([[354, false], [1308, false], [1308, true]])('bounds the window at width %i (list %s)', (width, list) => {
    const metrics = gridMetrics(width, list)
    for (const total of [0, 1, 59, 60, 61, 100000]) {
      const first = visibleRange(metrics, total, 0, 900)
      const geometry = scrollGeometry(metrics, total, 900)
      const offset = Math.max(0, geometry.height - 900)
      const shift = scrollShift(geometry, offset)
      const last = visibleRange(metrics, total, offset + shift, 900)
      expect(geometry.height).toBeLessThanOrEqual(6000000)
      expect(last.top - shift).toBeLessThanOrEqual(offset)
      expect(last.top - shift + Math.ceil((last.end - last.first) / metrics.columns) * metrics.stride).toEqual(geometry.height)
      expect(first.first).toBe(0)
      expect(first.end).toBeLessThanOrEqual(120)
      expect(last.end).toBe(total)
      expect(last.end - last.first).toBeLessThanOrEqual(120)
      expect(last.first % metrics.columns).toBe(0)
    }
  })

  it('jumps to deep offsets without walking intermediate pages and preserves selection after eviction', async () => {
    const starts = []
    vi.stubGlobal('fetch', vi.fn(async url => {
      const params = new URL(url, 'http://localhost').searchParams
      const start = Number(params.get('StartIndex'))
      starts.push(start)
      expect(params.get('Limit')).toBe('60')
      return response({
        TotalRecordCount: 100000,
        Items: Array.from({ length: Math.min(60, 100000 - start) }, (_, i) => ({
          Id: String(start + i), Name: 'Movie ' + (start + i),
        })),
      })
    }))
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/search', name: 'search', component: MovieBrowser },
        { path: '/item/:id', component: { template: '<div/>' } },
      ],
    })
    await router.push('/search?q=Movie')
    let top = 0
    let frame
    vi.stubGlobal('requestAnimationFrame', callback => { frame = callback; return 1 })
    vi.stubGlobal('cancelAnimationFrame', () => {})
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(() => ({ top, width: 1308 }))
    wrapper = mount(MovieBrowser, { global: { plugins: [router] } })
    await flushPromises()
    const scroll = async y => {
      top = -y
      window.dispatchEvent(new Event('scroll'))
      frame()
      await flushPromises()
      expect(wrapper.findAll('.mc-card').length).toBeLessThanOrEqual(120)
    }
    await wrapper.find('.mc-select-toggle[aria-pressed]').trigger('click')
    await wrapper.find('.mc-card-link').trigger('click')
    await scroll(10000000)
    expect(starts).toEqual([0, 99960])
    expect(wrapper.text()).toContain('Movie 99999')
    for (let i = 1; i <= 6; i++) await scroll(i * 100000)
    await scroll(0)
    expect(starts.filter(n => n === 0)).toHaveLength(2)
    expect(wrapper.find('.mc-card').classes()).toContain('selected')
    expect(wrapper.text()).toContain('已选 1 部')
  })

  it('cancels superseded admin requests and coalesces filter changes', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    const pending = []
    vi.stubGlobal('fetch', vi.fn((url, { signal }) => new Promise(resolve => pending.push({ url, signal, resolve }))))
    const search = ref('')
    const order = ref('Ascending')
    let table
    wrapper = mount({
      setup() {
        table = useAdminTable('Files', search, [order], () => ({ SortOrder: order.value }))
        return () => null
      },
    })
    search.value = 'test'
    order.value = 'Descending'
    await wrapper.vm.$nextTick()
    expect(pending[0].signal.aborted).toBe(true)
    expect(pending).toHaveLength(1)
    await vi.advanceTimersByTimeAsync(300)
    expect(pending).toHaveLength(2)
    expect(pending[1].url).toContain('SortOrder=Descending')
    pending[1].resolve(response({ items: [{ id: 2 }], totalRecordCount: 100000 }))
    pending[0].resolve(response({ items: [{ id: 1 }], totalRecordCount: 1 }))
    await flushPromises()
    expect(table.rows.value).toEqual([{ id: 2 }])
    table.onPage(2000)
    expect(pending[2].url).toContain('StartIndex=99950')
    expect(pending[2].url).toContain('Limit=50')
  })
})
