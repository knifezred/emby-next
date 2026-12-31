<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, currentUserId, movieQuery } from '@/api/client'
import { on } from '@/stores/events'
import { toast, toastError } from '@/stores/toast'
import AppIcon from '@/components/common/AppIcon.vue'
import PosterCard from './PosterCard.vue'
import MovieRow from './MovieRow.vue'

const LIMIT = 60
const route = useRoute()
const router = useRouter()
const uid = computed(() => currentUserId.value)
const mode = computed(() => route.name)

const fixedFilter = computed(() => (mode.value === 'favorites' ? 'IsFavorite' : mode.value === 'watched' ? 'IsPlayed' : ''))
const chipFilter = ref('')
const effectiveFilter = computed(() => fixedFilter.value || chipFilter.value)

const localSearch = ref(mode.value === 'search' ? String(route.query.q || '') : '')
const searchLabel = ref(mode.value === 'search' ? String(route.query.q || '') : '')
const sortBy = ref('SortName')
const order = ref('Ascending')
const viewMode = ref(typeof localStorage !== 'undefined' && localStorage.getItem('embynext_view') === 'list' ? 'list' : 'poster')
const selectMode = ref(false)
const selectedIds = ref(new Set())
const batching = ref(false)

const state = reactive({ items: [], total: null, start: 0, loading: false, done: false })
const loadError = ref('')
const sentinel = ref(null)
const libraryName = ref(String(route.query.name || ''))
const libraryId = ref(mode.value === 'library' ? String(route.params.id) : mode.value === 'movies' ? String(route.query.library || '') : '')
const views = ref([])

let observer = null
let seq = 0
let request = null
let retryTimer = null

const showLibraryPills = computed(() => mode.value === 'movies')
const showFilterChips = computed(() => !fixedFilter.value)
const showControls = computed(() => mode.value !== 'collection')
const showBatch = computed(() => ['movies', 'library', 'search', 'favorites', 'watched', 'person'].includes(mode.value))
const activeGenre = computed(() => (mode.value === 'movies' ? String(route.query.genre || '').trim() : ''))

const title = computed(() => {
  switch (mode.value) {
    case 'movies': return activeGenre.value || '电影'
    case 'library': return libraryName.value || '媒体库'
    case 'search': return searchLabel.value ? `“${searchLabel.value}”` : '搜索'
    case 'favorites': return '我的收藏'
    case 'watched': return '已看过'
    case 'person': return route.query.name ? `${route.query.name} 的作品` : '演员作品'
    default: return '影片'
  }
})

const eyebrow = computed(() => ({
  movies: activeGenre.value ? '类型' : '媒体库',
  library: '媒体库',
  search: '全局搜索',
  favorites: '个人片单',
  watched: '观看记录',
  person: '影人',
}[mode.value] || '影片'))

const subtitle = computed(() => ({
  movies: activeGenre.value
    ? `类型「${activeGenre.value}」下的全部影片，可按媒体库二次筛选`
    : '按标题、入库时间、年份、评分与时长排序，支持筛选与批量操作',
  library: '当前媒体库的全部影片',
  search: '跨全部媒体库搜索标题、番号、演员与标签',
  favorites: '当前账号收藏的影片，跨设备实时同步',
  watched: '当前账号标记为已看的影片，跨设备实时同步',
  person: '该演员参与的全部影片',
}[mode.value] || ''))

const chips = [
  { value: '', label: '全部' },
  { value: 'IsFavorite', label: '收藏' },
  { value: 'IsPlayed', label: '已看' },
  { value: 'IsUnplayed', label: '未看' },
]

const initialLoading = computed(() => state.total === null && state.loading && !loadError.value)
const allSelected = computed(() => state.items.length > 0 && selectedIds.value.size === state.items.length)

const statusText = computed(() => {
  if (state.total === null) return state.loading ? '正在加载…' : ''
  if (state.total === 0) return '共 0 部'
  if (state.done) return `已全部加载 ${state.items.length} / ${state.total} 部`
  return `已加载 ${state.items.length} / ${state.total} 部，继续下滑加载更多`
})

function buildQuery() {
  const p = {
    Recursive: 'true',
    IncludeItemTypes: 'Movie',
    StartIndex: state.start,
    Limit: LIMIT,
    SortBy: sortBy.value,
    SortOrder: order.value,
  }
  if (mode.value === 'library') p.ParentId = libraryId.value
  else if (mode.value === 'movies' && libraryId.value) p.ParentId = libraryId.value
  if (mode.value === 'person' && route.params.personId) p.PersonIds = String(route.params.personId)
  if (activeGenre.value) p.Genres = activeGenre.value
  const term = localSearch.value.trim()
  if (term) p.SearchTerm = term
  if (effectiveFilter.value) p.Filters = effectiveFilter.value
  return movieQuery(p)
}

function disconnectObserver() {
  if (observer) {
    observer.disconnect()
    observer = null
  }
}

function startObserver() {
  disconnectObserver()
  if (!sentinel.value || typeof IntersectionObserver === 'undefined') return
  observer = new IntersectionObserver((entries) => {
    for (const entry of entries) {
      if (entry.isIntersecting) loadMore()
    }
  }, { rootMargin: '600px 0px' })
  observer.observe(sentinel.value)
}

async function loadMore() {
  if (state.loading || state.done) return
  const mySeq = seq
  const ctrl = new AbortController()
  request = ctrl
  state.loading = true
  loadError.value = ''
  try {
    const res = await api(`/Users/${uid.value}/Items?${buildQuery()}`, { signal: ctrl.signal })
    if (mySeq !== seq) return
    const list = res.Items || []
    state.total = res.TotalRecordCount
    if (list.length) state.items.push(...list)
    state.start += list.length
    if (!list.length || state.start >= state.total || list.length < LIMIT) state.done = true
    if (!state.done) {
      await nextTick()
      if (mySeq !== seq) return
      const el = sentinel.value
      if (el && typeof el.getBoundingClientRect === 'function' && el.getBoundingClientRect().top < (window.innerHeight + 600)) {
        clearTimeout(retryTimer)
        retryTimer = setTimeout(() => { if (mySeq === seq) loadMore() }, 30)
      }
    }
  } catch (err) {
    if (mySeq !== seq || ctrl.signal.aborted) return
    if (err && !err.handled) toastError(err)
    loadError.value = (err && err.message) || '加载失败'
  } finally {
    if (request === ctrl) {
      request = null
      state.loading = false
    }
  }
}

function reload() {
  if (request) {
    try { request.abort() } catch (e) { /* ignore */ }
    request = null
  }
  clearTimeout(retryTimer)
  seq++
  state.items = []
  state.total = null
  state.start = 0
  state.done = false
  state.loading = false
  loadError.value = ''
  selectedIds.value = new Set()
  loadMore()
}

function applySearch() {
  const q = localSearch.value.trim()
  if (mode.value === 'search') searchLabel.value = q
  reload()
}

function setChip(value) {
  if (chipFilter.value === value) return
  chipFilter.value = value
  reload()
}

function setSort(value) {
  if (sortBy.value === value) return
  sortBy.value = value
  reload()
}

function toggleOrder() {
  order.value = order.value === 'Ascending' ? 'Descending' : 'Ascending'
  reload()
}

function setView(v) {
  viewMode.value = v
  try { localStorage.setItem('embynext_view', v) } catch (e) { /* ignore */ }
}

function clearGenre() {
  router.push({ name: 'movies' })
}

function pickLibrary(id) {
  if (libraryId.value === id) return
  libraryId.value = id
  reload()
}

function toggleSelectMode() {
  selectMode.value = !selectMode.value
  selectedIds.value = new Set()
}

function toggleSelect(id) {
  const next = new Set(selectedIds.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selectedIds.value = next
}

function toggleSelectAll() {
  if (allSelected.value) selectedIds.value = new Set()
  else selectedIds.value = new Set(state.items.map((it) => String(it.Id)))
}

function applyUserData(item, data) {
  item.UserData = { ...(item.UserData || {}), ...(data || {}) }
}

function matchesFilter(item) {
  const ud = item.UserData || {}
  switch (effectiveFilter.value) {
    case 'IsFavorite': return !!ud.IsFavorite
    case 'IsPlayed': return !!ud.Played
    case 'IsUnplayed': return !ud.Played
    default: return true
  }
}

function membershipMatch(change) {
  switch (effectiveFilter.value) {
    case 'IsFavorite':
      return typeof change.IsFavorite === 'boolean' ? change.IsFavorite : null
    case 'IsPlayed':
      return typeof change.Played === 'boolean' ? change.Played : null
    case 'IsUnplayed':
      return typeof change.Played === 'boolean' ? !change.Played : null
    default:
      return null
  }
}

async function toggleFavorite(item) {
  const on_ = !!(item.UserData && item.UserData.IsFavorite)
  try {
    const data = await api(`/Users/${uid.value}/FavoriteItems/${item.Id}`, { method: on_ ? 'DELETE' : 'POST' })
    applyUserData(item, data)
    if (effectiveFilter.value && !matchesFilter(item)) reload()
  } catch (err) { toastError(err) }
}

async function togglePlayed(item) {
  const on_ = !!(item.UserData && item.UserData.Played)
  try {
    const data = await api(`/Users/${uid.value}/PlayedItems/${item.Id}`, { method: on_ ? 'DELETE' : 'POST' })
    applyUserData(item, data)
    if (effectiveFilter.value && !matchesFilter(item)) reload()
  } catch (err) { toastError(err) }
}

const ACTIONS = {
  favorite: { path: (id) => `/Users/${uid.value}/FavoriteItems/${id}`, method: 'POST' },
  unfavorite: { path: (id) => `/Users/${uid.value}/FavoriteItems/${id}`, method: 'DELETE' },
  played: { path: (id) => `/Users/${uid.value}/PlayedItems/${id}`, method: 'POST' },
  unplayed: { path: (id) => `/Users/${uid.value}/PlayedItems/${id}`, method: 'DELETE' },
}

function actionAffectsFilter(action, filter) {
  if (filter === 'IsFavorite') return action === 'favorite' || action === 'unfavorite'
  if (filter === 'IsPlayed' || filter === 'IsUnplayed') return action === 'played' || action === 'unplayed'
  return false
}

async function applyBulk(action) {
  if (batching.value || !selectedIds.value.size) return
  const def = ACTIONS[action]
  const queue = Array.from(selectedIds.value)
  batching.value = true
  let ok = 0
  let failed = 0
  const worker = async () => {
    while (queue.length) {
      const id = queue.shift()
      try {
        const data = await api(def.path(id), { method: def.method })
        const item = state.items.find((it) => String(it.Id) === id)
        if (item) applyUserData(item, data)
        ok++
      } catch (err) {
        failed++
        if (err && !err.handled) toastError(err)
      }
    }
  }
  await Promise.all(Array.from({ length: Math.min(4, queue.length) }, worker))
  batching.value = false
  selectMode.value = false
  selectedIds.value = new Set()
  toast(failed ? `已更新 ${ok} 部，${failed} 部失败` : `已更新 ${ok} 部影片`, failed ? 'error' : 'success')
  if (effectiveFilter.value && actionAffectsFilter(action, effectiveFilter.value)) reload()
}

async function loadViews() {
  try {
    const res = await api(`/Users/${uid.value}/Views`)
    views.value = (res.Items || []).filter((v) => v.CollectionType !== 'boxsets')
    if (mode.value === 'library' && !libraryName.value) {
      const found = views.value.find((v) => String(v.Id) === String(route.params.id))
      if (found) libraryName.value = found.Name
    }
  } catch (e) { /* library pills are optional */ }
}

let offUserData = null

onMounted(() => {
  offUserData = on('user-data', (change) => {
    const id = String(change.ItemId)
    const item = state.items.find((it) => String(it.Id) === id)
    if (item) {
      if (!item.UserData) item.UserData = {}
      if (typeof change.IsFavorite === 'boolean') item.UserData.IsFavorite = change.IsFavorite
      if (typeof change.Played === 'boolean') item.UserData.Played = change.Played
    }
    const match = membershipMatch(change)
    if (match === null) return
    const listed = state.items.some((it) => String(it.Id) === id)
    if (state.loading || !state.done || listed !== match) reload()
  })
  if (mode.value === 'movies' || mode.value === 'library') loadViews()
  startObserver()
  loadMore()
})

onBeforeUnmount(() => {
  seq++
  clearTimeout(retryTimer)
  if (request) { try { request.abort() } catch (e) { /* ignore */ } }
  disconnectObserver()
  if (offUserData) offUserData()
})
</script>

<template>
  <div class="mc-page browse-page">
    <header class="mc-page-head">
      <div>
        <div class="mc-eyebrow">{{ eyebrow }}</div>
        <h1 class="mc-page-title">{{ title }}</h1>
        <p class="mc-page-sub">{{ subtitle }}</p>
      </div>
      <div v-if="state.total !== null" class="mc-head-count">
        <span class="mc-head-count-num">{{ state.total.toLocaleString('zh-CN') }}</span>
        <span class="mc-head-count-label">部影片</span>
      </div>
    </header>

    <div v-if="showControls" class="mc-toolbar">
      <div v-if="showLibraryPills && views.length" class="mc-lib-pills" role="tablist" aria-label="媒体库">
        <button
          class="mc-lib-pill"
          :class="{ active: !libraryId }"
          type="button"
          role="tab"
          :aria-selected="!libraryId"
          @click="pickLibrary('')"
        >全部</button>
        <button
          v-for="lib in views"
          :key="lib.Id"
          class="mc-lib-pill"
          :class="{ active: libraryId === String(lib.Id) }"
          type="button"
          role="tab"
          :aria-selected="libraryId === String(lib.Id)"
          @click="pickLibrary(String(lib.Id))"
        >
          {{ lib.Name }}
          <span class="mc-lib-pill-count">{{ Number(lib.RecursiveItemCount || 0).toLocaleString('zh-CN') }}</span>
        </button>
      </div>

      <div class="mc-toolbar-row">
        <form class="mc-inline-search" role="search" @submit.prevent="applySearch">
          <AppIcon name="search" size="sm" />
          <input
            v-model="localSearch"
            type="search"
            :placeholder="mode === 'search' ? '在当前搜索中继续筛选' : '在当前列表内搜索标题 / 番号 / 演员'"
            aria-label="在当前列表内搜索"
            autocomplete="off"
          />
          <button class="mc-search-apply" type="submit">搜索</button>
        </form>

        <button v-if="activeGenre" class="mc-chip active" type="button" title="清除类型筛选" @click="clearGenre">
          类型：{{ activeGenre }} ×
        </button>

        <div v-if="showFilterChips" class="mc-chip-group" role="group" aria-label="筛选">
          <button
            v-for="chip in chips"
            :key="chip.value"
            class="mc-chip"
            :class="{ active: chipFilter === chip.value }"
            type="button"
            @click="setChip(chip.value)"
          >{{ chip.label }}</button>
        </div>

        <span class="mc-toolbar-spacer" />

        <div class="mc-sort-group">
          <label class="sr-only" for="mc-sort-by">排序字段</label>
          <select id="mc-sort-by" class="mc-select" :value="sortBy" @change="setSort($event.target.value)">
            <option value="SortName">按标题</option>
            <option value="DateCreated">按入库时间</option>
            <option value="ProductionYear">按年份</option>
            <option value="CommunityRating">按评分</option>
            <option value="Runtime">按时长</option>
          </select>
          <button
            class="mc-icon-btn bordered"
            type="button"
            :title="order === 'Ascending' ? '当前升序，点击切换为降序' : '当前降序，点击切换为升序'"
            :aria-label="order === 'Ascending' ? '切换为降序' : '切换为升序'"
            @click="toggleOrder"
          >
            <AppIcon name="sort" size="sm" :class="order === 'Descending' ? 'flip' : ''" />
          </button>
        </div>

        <div class="mc-view-toggle" role="group" aria-label="视图">
          <button
            class="mc-view-btn"
            :class="{ active: viewMode === 'poster' }"
            type="button"
            title="海报墙"
            aria-label="海报墙"
            @click="setView('poster')"
          ><AppIcon name="grid" size="sm" /></button>
          <button
            class="mc-view-btn"
            :class="{ active: viewMode === 'list' }"
            type="button"
            title="列表"
            aria-label="列表"
            @click="setView('list')"
          ><AppIcon name="list" size="sm" /></button>
        </div>

        <button
          v-if="showBatch"
          class="mc-select-toggle"
          :class="{ active: selectMode }"
          type="button"
          @click="toggleSelectMode"
        >
          <AppIcon :name="selectMode ? 'check' : 'filter'" size="sm" />
          {{ selectMode ? '完成' : '批量管理' }}
        </button>
      </div>
    </div>

    <div class="mc-result-line">
      <span class="mc-result-status">
        <span v-if="state.loading && state.total === null" class="spinner" />
        {{ statusText }}
      </span>
      <span v-if="state.loading && state.total !== null" class="mc-result-loading">
        <span class="spinner" /> 加载中
      </span>
    </div>

    <div v-if="initialLoading" class="mc-poster-grid" aria-hidden="true">
      <div v-for="i in 12" :key="i" class="mc-skeleton-card">
        <div class="mc-skeleton-poster" />
        <div class="mc-skeleton-line" />
        <div class="mc-skeleton-line short" />
      </div>
    </div>

    <template v-else-if="state.items.length">
      <div v-if="viewMode === 'poster'" class="mc-poster-grid">
        <PosterCard
          v-for="item in state.items"
          :key="item.Id"
          :item="item"
          :selectable="selectMode"
          :selected="selectedIds.has(String(item.Id))"
          @select="toggleSelect(String(item.Id))"
        />
      </div>
      <div v-else class="mc-list">
        <MovieRow
          v-for="item in state.items"
          :key="item.Id"
          :item="item"
          :selectable="selectMode"
          :selected="selectedIds.has(String(item.Id))"
          @select="toggleSelect(String(item.Id))"
          @toggle-favorite="toggleFavorite(item)"
          @toggle-played="togglePlayed(item)"
        />
      </div>
      <div v-if="loadError" class="mc-inline-error">
        <span>{{ loadError }}</span>
        <button class="mc-link-btn" type="button" @click="loadMore">重试</button>
      </div>
    </template>

    <div v-else-if="loadError" class="mc-empty">
      <div class="mc-empty-icon"><AppIcon name="alert" size="lg" /></div>
      <div class="mc-empty-title">加载失败</div>
      <div class="mc-empty-desc">{{ loadError }}</div>
      <button class="mc-btn primary" type="button" @click="reload">重新加载</button>
    </div>

    <div v-else-if="state.total === 0 && !state.loading" class="mc-empty">
      <div class="mc-empty-icon"><AppIcon name="film" size="lg" /></div>
      <div class="mc-empty-title">没有找到影片</div>
      <div class="mc-empty-desc">尝试更换筛选条件或搜索关键词。</div>
      <button
        v-if="effectiveFilter || localSearch"
        class="mc-btn"
        type="button"
        @click="chipFilter = ''; localSearch = ''; reload()"
      >清除筛选</button>
    </div>

    <div ref="sentinel" class="mc-sentinel" aria-hidden="true" />

    <Transition name="bulk">
      <div v-if="selectMode" class="mc-bulk-bar">
        <div class="mc-bulk-info">
          <span class="mc-bulk-count">已选 {{ selectedIds.size }} 部</span>
          <button class="mc-link-btn" type="button" @click="toggleSelectAll">
            {{ allSelected ? '取消全选' : '全选已加载' }}
          </button>
        </div>
        <div class="mc-bulk-actions">
          <button class="mc-bulk-btn" type="button" :disabled="!selectedIds.size || batching" @click="applyBulk('favorite')">
            <AppIcon name="heart" size="sm" /> 收藏
          </button>
          <button class="mc-bulk-btn" type="button" :disabled="!selectedIds.size || batching" @click="applyBulk('unfavorite')">
            取消收藏
          </button>
          <button class="mc-bulk-btn" type="button" :disabled="!selectedIds.size || batching" @click="applyBulk('played')">
            <AppIcon name="checkCircle" size="sm" /> 标记已看
          </button>
          <button class="mc-bulk-btn" type="button" :disabled="!selectedIds.size || batching" @click="applyBulk('unplayed')">
            取消已看
          </button>
          <button class="mc-bulk-close" type="button" aria-label="退出批量操作" @click="toggleSelectMode">
            <AppIcon name="x" size="sm" />
          </button>
        </div>
      </div>
    </Transition>
  </div>
</template>
