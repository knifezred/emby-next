import { describe, expect, it } from 'vitest'
import { resolveGuard, safeNext } from '@/router'

const adminTarget = {
  name: 'admin-overview',
  fullPath: '/admin/overview',
  query: {},
  meta: { admin: true },
  matched: [{ meta: { admin: true } }],
}
const mediaTarget = {
  name: 'movies',
  fullPath: '/movies',
  query: {},
  meta: {},
  matched: [{ meta: {} }],
}
const loginTarget = {
  name: 'login',
  fullPath: '/login?next=/admin/overview',
  query: { next: '/admin/overview' },
  meta: { public: true },
  matched: [{ meta: { public: true } }],
}

describe('router guard', () => {
  it('redirects unauthenticated visitors to login with the intended route', () => {
    expect(resolveGuard(adminTarget, { token: '', admin: false })).toEqual({
      name: 'login',
      query: { next: '/admin/overview' },
    })
    expect(resolveGuard(mediaTarget, { token: '', admin: false })).toEqual({
      name: 'login',
      query: { next: '/movies' },
    })
  })

  it('blocks non-admin accounts from every admin route', () => {
    expect(resolveGuard(adminTarget, { token: 't', admin: false })).toEqual({
      name: 'forbidden',
      query: { from: '/admin/overview' },
    })
    expect(resolveGuard(mediaTarget, { token: 't', admin: false })).toBe(true)
  })

  it('allows administrators into the admin area', () => {
    expect(resolveGuard(adminTarget, { token: 't', admin: true })).toBe(true)
  })

  it('sends logged-in accounts away from login, honoring only safe next paths', () => {
    expect(resolveGuard(loginTarget, { token: 't', admin: true })).toBe('/admin/overview')
    expect(resolveGuard({ ...loginTarget, query: { next: '//evil.example' } }, { token: 't', admin: true })).toEqual({ name: 'home' })
    expect(resolveGuard(loginTarget, { token: '', admin: false })).toBe(true)
  })

  it('rejects unsafe redirect targets', () => {
    expect(safeNext('//evil.example')).toBe('')
    expect(safeNext('https://evil.example')).toBe('')
    expect(safeNext('/login?next=/x')).toBe('')
    expect(safeNext('/admin/overview')).toBe('/admin/overview')
  })
})
