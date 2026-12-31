import { describe, expect, it } from 'vitest'
import { buildMetadataPatch, normalizePeople, splitList } from '@/utils/metadata'

const baseMeta = {
  title: '示例影片',
  originalTitle: 'Sample',
  sortTitle: '示例影片',
  overview: '简介',
  year: 2024,
  premiered: '2024-03-15',
  runtimeMinutes: 120,
  rating: 7.5,
  officialRating: 'PG-13',
  studio: '片商',
  genres: ['剧情', '爱情'],
  tags: ['高清'],
  people: [
    { id: 1, name: '演员甲', role: '角色A', type: 'Actor', externalIds: { imdb: 'nm1' } },
    { id: 2, name: '演员乙', role: '角色B', type: 'Actor' },
  ],
}

function formFrom(meta) {
  return {
    title: meta.title,
    originalTitle: meta.originalTitle,
    sortTitle: meta.sortTitle,
    overview: meta.overview,
    year: meta.year,
    premiered: meta.premiere || meta.premiered,
    runtimeMinutes: meta.runtimeMinutes,
    rating: meta.rating,
    officialRating: meta.officialRating,
    studio: meta.studio,
    genresText: (meta.genres || []).join('，'),
    tagsText: (meta.tags || []).join('，'),
    people: (meta.people || []).map((p) => ({ name: p.name, role: p.role, type: p.type })),
  }
}

describe('buildMetadataPatch', () => {
  it('returns an empty patch when nothing changed', () => {
    const res = buildMetadataPatch(formFrom(baseMeta), baseMeta)
    expect(res.error).toBeUndefined()
    expect(res.patch).toEqual({})
  })

  it('only includes changed fields and normalizes cleared numbers to 0', () => {
    const form = formFrom(baseMeta)
    form.title = ' 新标题 '
    form.year = null
    form.rating = null
    form.runtimeMinutes = ''
    const res = buildMetadataPatch(form, baseMeta)
    expect(res.error).toBeUndefined()
    expect(res.patch).toEqual({ title: '新标题', year: 0, rating: 0, runtimeMinutes: 0 })
  })

  it('deduplicates genres/tags and rebuilds people without external IDs', () => {
    const form = formFrom(baseMeta)
    form.genresText = '剧情, 爱情，剧情、 新类型 '
    form.tagsText = '高清,高清'
    form.people = [
      { name: '演员甲', role: '角色A', type: 'Actor' },
      { name: ' 导演丙 ', role: ' ', type: 'Director' },
      { name: '   ', role: 'ignored', type: 'Actor' },
    ]
    const res = buildMetadataPatch(form, baseMeta)
    expect(res.error).toBeUndefined()
    expect(res.patch).toEqual({
      genres: ['剧情', '爱情', '新类型'],
      people: [
        { name: '演员甲', role: '角色A', type: 'Actor' },
        { name: '导演丙', role: '', type: 'Director' },
      ],
    })
  })

  it('validates required and ranged fields', () => {
    const blank = formFrom(baseMeta)
    blank.title = '   '
    expect(buildMetadataPatch(blank, baseMeta).error).toBe('标题不能为空')

    const badYear = formFrom(baseMeta)
    badYear.year = 1700
    expect(buildMetadataPatch(badYear, baseMeta).error).toContain('年份')

    const badDate = formFrom(baseMeta)
    badDate.premiered = '2024/03/15'
    expect(buildMetadataPatch(badDate, baseMeta).error).toContain('YYYY-MM-DD')

    const badRating = formFrom(baseMeta)
    badRating.rating = 11
    expect(buildMetadataPatch(badRating, baseMeta).error).toContain('评分')
  })

  it('utility helpers trim and deduplicate case-insensitively', () => {
    expect(splitList(' HD, hd ,中字\n剧情')).toEqual(['HD', '中字', '剧情'])
    expect(normalizePeople([{ name: ' A ', role: '', type: '' }, { name: '  ' }])).toEqual([{ name: 'A', role: '', type: 'Actor' }])
  })
})
