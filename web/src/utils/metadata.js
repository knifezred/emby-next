// Pure metadata patch builder shared by the admin editor and unit tests.

export function splitList(text) {
  const seen = new Set()
  const out = []
  for (const raw of String(text || '').split(/[,，、\n]/)) {
    const v = raw.trim()
    if (!v) continue
    const key = v.toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    out.push(v)
  }
  return out
}

export function normalizePeople(list) {
  return (list || [])
    .map((p) => ({
      name: String((p && p.name) || '').trim(),
      role: String((p && p.role) || '').trim(),
      type: String((p && p.type) || 'Actor').trim() || 'Actor',
    }))
    .filter((p) => p.name)
}

// buildMetadataPatch compares the editor form with the server metadata and
// returns either { error } or { patch } containing only changed fields.
export function buildMetadataPatch(form, md) {
  if (!md) return { error: '未加载元数据' }
  const patch = {}

  const title = String(form.title || '').trim()
  if (!title) return { error: '标题不能为空' }
  if (title.length > 300) return { error: '标题不能超过 300 个字符' }
  if (title !== (md.title || '')) patch.title = title

  const originalTitle = String(form.originalTitle || '').trim()
  if (originalTitle.length > 300) return { error: '原标题不能超过 300 个字符' }
  if (originalTitle !== (md.originalTitle || '')) patch.originalTitle = originalTitle

  const sortTitle = String(form.sortTitle || '').trim()
  if (sortTitle.length > 300) return { error: '排序标题不能超过 300 个字符' }
  if (sortTitle !== (md.sortTitle || '')) patch.sortTitle = sortTitle

  const overview = String(form.overview || '').trim()
  if (overview.length > 20000) return { error: '简介不能超过 20000 个字符' }
  if (overview !== (md.overview || '')) patch.overview = overview

  const year = form.year == null || form.year === '' ? 0 : Math.trunc(Number(form.year))
  if (!Number.isFinite(year) || (year !== 0 && (year < 1800 || year > 2200))) return { error: '年份需为 1800–2200，留空表示清除' }
  if (year !== Number(md.year || 0)) patch.year = year

  const premiered = String(form.premiered || '').trim()
  if (premiered && !/^\d{4}-\d{2}-\d{2}$/.test(premiered)) return { error: '发行日期格式应为 YYYY-MM-DD' }
  if (premiered !== (md.premiered || '')) patch.premiered = premiered

  const runtime = form.runtimeMinutes == null || form.runtimeMinutes === '' ? 0 : Math.trunc(Number(form.runtimeMinutes))
  if (!Number.isFinite(runtime) || runtime < 0 || runtime > 100000) return { error: '时长需为 0–100000 分钟' }
  if (runtime !== Number(md.runtimeMinutes || 0)) patch.runtimeMinutes = runtime

  const rating = form.rating == null || form.rating === '' ? 0 : Number(form.rating)
  if (!Number.isFinite(rating) || rating < 0 || rating > 10) return { error: '评分需为 0–10，留空表示清除' }
  if (rating !== Number(md.rating || 0)) patch.rating = rating

  const officialRating = String(form.officialRating || '').trim()
  if (officialRating.length > 300) return { error: '分级不能超过 300 个字符' }
  if (officialRating !== (md.officialRating || '')) patch.officialRating = officialRating

  const studio = String(form.studio || '').trim()
  if (studio.length > 300) return { error: '片商不能超过 300 个字符' }
  if (studio !== (md.studio || '')) patch.studio = studio

  const genres = splitList(form.genresText)
  if (genres.length > 100 || genres.some((v) => v.length > 100)) return { error: '类型最多 100 项，单项不超过 100 个字符' }
  if (JSON.stringify(genres) !== JSON.stringify(md.genres || [])) patch.genres = genres

  const tags = splitList(form.tagsText)
  if (tags.length > 100 || tags.some((v) => v.length > 100)) return { error: '标签最多 100 项，单项不超过 100 个字符' }
  if (JSON.stringify(tags) !== JSON.stringify(md.tags || [])) patch.tags = tags

  const typedPeople = (form.people || []).filter((p) => String(p.name || '').trim() !== '')
  if (typedPeople.length > 300) return { error: '演职人员最多 300 条' }
  const people = normalizePeople(typedPeople)
  const originalPeople = normalizePeople(md.people || [])
  if (JSON.stringify(people) !== JSON.stringify(originalPeople)) patch.people = people

  return { patch }
}
