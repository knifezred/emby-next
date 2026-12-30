import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import MovieBrowser from '@/components/media/MovieBrowser.vue'
import { emit } from '@/stores/events'
import { session } from '@/api/client'

const routes = [
  { path: '/search', name: 'search', component: MovieBrowser },
  { path: '/favorites', name: 'favorites', component: MovieBrowser },
  { path: '/watched', name: 'watched', component: MovieBrowser },
  { path: '/item/:id', name: 'item', component: { template: '<div />' } },
]

function jsonResponse(data) {
  return { status: 200, ok: true, text: async () => JSON.stringify(data) }
}

async function setup(path) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  await router.isReady()
  return mount(MovieBrowser, { global: { plugins: [router] } })
}

beforeEach(() => {
  session.token = 'test-token'
  session.user = { Id: 1, Name: 'admin', Policy: { IsAdministrator: true } }
  vi.stubGlobal('IntersectionObserver', class { observe() {} disconnect() {} })
  localStorage.clear()
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('MovieBrowser', () => {
  it('a delayed previous search cannot overwrite the latest selection', async () => {
    const pending = []
    vi.stubGlobal('fetch', vi.fn((url, options) => new Promise((resolve) => {
      pending.push({ url, signal: options.signal, resolve })
    })))

    const wrapper = await setup('/search?q=OLD')
    expect(pending).toHaveLength(1)
    expect(pending[0].url).toContain('SearchTerm=OLD')

    await wrapper.find('form.mc-inline-search input').setValue('NEW')
    await wrapper.find('form.mc-inline-search').trigger('submit')
    expect(pending).toHaveLength(2)
    expect(pending[0].signal.aborted).toBe(true)
    expect(pending[1].url).toContain('SearchTerm=NEW')

    pending[1].resolve(jsonResponse({ Items: [{ Id: 1, Name: 'NEW' }], TotalRecordCount: 1 }))
    await flushPromises()
    pending[0].resolve(jsonResponse({ Items: [{ Id: 2, Name: 'OLD' }], TotalRecordCount: 1 }))
    await flushPromises()

    expect(wrapper.text()).toContain('NEW')
    expect(wrapper.text()).not.toContain('OLD')
  })

  for (const [page, field] of [['favorites', 'IsFavorite'], ['watched', 'Played']]) {
    it(`${page} reflects cross-device additions and removals`, async () => {
      let member = true
      vi.stubGlobal('fetch', vi.fn(async () => jsonResponse({
        Items: member ? [{ Id: 2, Name: 'Sample', UserData: { [field]: true } }] : [],
        TotalRecordCount: member ? 1 : 0,
      })))

      const wrapper = await setup('/' + page)
      await flushPromises()
      expect(wrapper.text()).toContain('Sample')

      for (const next of [false, true]) {
        member = next
        emit('user-data', { ItemId: 2, [field]: next })
        await flushPromises()
        await flushPromises()
        if (next) {
          expect(wrapper.text()).toContain('Sample')
          expect(wrapper.find('.mc-empty').exists()).toBe(false)
          expect(wrapper.find('.mc-result-status').text()).toContain('1 / 1')
        } else {
          expect(wrapper.text()).not.toContain('Sample')
          expect(wrapper.find('.mc-empty').exists()).toBe(true)
          expect(wrapper.find('.mc-result-status').text()).toContain('共 0 部')
        }
      }
    })
  }
})
