import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import PeopleView from '@/views/media/PeopleView.vue'
import TagsView from '@/views/media/TagsView.vue'
import { session } from '@/api/client'

function jsonResponse(data) {
  return { status: 200, ok: true, text: async () => JSON.stringify(data) }
}

const stub = { template: '<div />' }

async function mountWith(path, component, routes) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  await router.isReady()
  const wrapper = mount(component, { global: { plugins: [router] } })
  await flushPromises()
  return { wrapper, router }
}

beforeEach(() => {
  session.token = 'test-token'
  session.user = { Id: 1, Name: 'admin', Policy: { IsAdministrator: true } }
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('media directory pages', () => {
  it('renders actors from the facets endpoint with pagination metadata', async () => {
    const fetchMock = vi.fn(async () => jsonResponse({
      genres: [],
      tags: [],
      years: [],
      people: {
        items: [
          { id: 7, name: '演员甲', movieCount: 3, creditCount: 4, kinds: ['Actor'] },
          { id: 8, name: '导演乙', movieCount: 2, creditCount: 2, kinds: ['Director'] },
        ],
        total: 2,
        start: 0,
        limit: 60,
      },
      counts: { genres: 0, tags: 0, years: 0, people: 2 },
    }))
    vi.stubGlobal('fetch', fetchMock)

    const { wrapper, router } = await mountWith('/people', PeopleView, [
      { path: '/people', name: 'people', component: PeopleView },
      { path: '/person/:personId', name: 'person', component: stub },
    ])

    expect(fetchMock.mock.calls[0][0]).toContain('/EmbyNext/Facets?')
    expect(wrapper.text()).toContain('演员甲')
    expect(wrapper.text()).toContain('演员 · 3 部作品')
    expect(wrapper.text()).toContain('导演乙')
    expect(wrapper.text()).toContain('导演 · 2 部作品')

    const href = wrapper.find('a.mc-person').attributes('href')
    expect(href).toContain('/person/p7')
    expect(href).toContain('name=')
    expect(router.resolve('/person/p7').name).toBe('person')
  })

  it('shows genres and tags and navigates to filtered browsing', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => jsonResponse({
      genres: [{ name: '剧情', count: 5 }, { name: '爱情', count: 2 }],
      tags: [{ name: '高清', count: 3 }],
      years: [],
      people: { items: [], total: 0, start: 0, limit: 1 },
      counts: { genres: 2, tags: 1, years: 0, people: 0 },
    })))

    const { wrapper, router } = await mountWith('/tags', TagsView, [
      { path: '/tags', name: 'tags', component: TagsView },
      { path: '/movies', name: 'movies', component: stub },
      { path: '/search', name: 'search', component: stub },
    ])

    expect(wrapper.text()).toContain('剧情')
    expect(wrapper.text()).toContain('高清')
    const pills = wrapper.findAll('.mc-facet-pill')
    expect(pills.length).toBe(3)

    await pills[0].trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('movies')
    expect(router.currentRoute.value.query.genre).toBe('剧情')

    await router.push('/tags')
    await flushPromises()
    const pillsAgain = wrapper.findAll('.mc-facet-pill')
    await pillsAgain[2].trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('search')
    expect(router.currentRoute.value.query.q).toBe('高清')
  })
})
