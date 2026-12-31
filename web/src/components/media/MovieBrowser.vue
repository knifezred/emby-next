<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, currentUserId, movieQuery } from '@/api/client'
import { on } from '@/stores/events'
import { toast, toastError } from '@/stores/toast'
import AppIcon from '@/components/common/AppIcon.vue'
import PosterCard from './PosterCard.vue'
import MovieRow from './MovieRow.vue'
import BrowseFilters from './BrowseFilters.vue'
import { useMovieWindow } from '@/composables/useMovieWindow'
import { deferScroll } from '@/utils/scroll'
import { fmtNum } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const uid = computed(() => currentUserId.value)
const mode = computed(() => route.name)

const fixedFilter = computed(() => (mode.value === 'favorites' ? 'IsFavorite' : mode.value === 'watched' ? 'IsPlayed' : ''))
const chipFilter = ref('')
const effectiveFilter = computed(() => fixedFilter.value || chipFilter.value)

const localSearch = ref('')
const searchLabel = ref('')
const sortBy = ref('SortName')
const order = ref('Ascending')
const activeGenre = ref('')
const year = ref('')
const viewMode = ref(typeof localStorage !== 'undefined' && localStorage.getItem('embynext_view') === 'list' ? 'list' : 'poster')
const selectMode = ref(false)
const selectedIds = ref(new Set())
const batching = ref(false)
const processed = ref(0)

const libraryName = ref(String(route.query.name || ''))
const libraryId = ref('')
const views = ref([])
const showLibraryPills = computed(() => mode.value === 'movies')
const showFilterChips = computed(() => !fixedFilter.value)

const {
  container, metrics, total, geometry, range, visible, error: loadError, loading,
  seen, loadedCount, findItem, reload, retry,
} = useMovieWindow(viewMode, (start, limit, signal) => {
  const query = movieQuery({
    Recursive: true, IncludeItemTypes: 'Movie', StartIndex: start, Limit: limit,
    SortBy: sortBy.value, SortOrder: order.value, ParentId: libraryId.value,
    PersonIds: mode.value === 'person' ? route.params.personId : '',
    SearchTerm: searchLabel.value, Genres: activeGenre.value, Years: year.value,
    Filters: effectiveFilter.value,
  })
  return api('/Users/' + uid.value + '/Items?' + query, { signal })
})

const ready = deferScroll()
watch([total, loadError], ready, { once: true, flush: 'post' })
onBeforeUnmount(ready)
const allSelected = computed(() => loadedCount.value > 0 && selectedIds.value.size === loadedCount.value)
const statusText = computed(() => {
  if (total.value === null) return loading.value ? '正在加载…' : ''
  return total.value ? fmtNum(loadedCount.value) + ' / ' + fmtNum(total.value) + ' 部' : '共 0 部'
})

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

const chips = [
  { value: '', label: '全部' },
  { value: 'IsFavorite', label: '收藏' },
  { value: 'IsPlayed', label: '已看' },
  { value: 'IsUnplayed', label: '未看' },
]

function readQuery() {
  searchLabel.value = localSearch.value = String(route.query.q || '').trim()
  libraryId.value = mode.value === 'library' ? String(route.params.id) :
    mode.value === 'movies' ? String(route.query.library || '') : ''
  chipFilter.value = chips.find(c => c.value === route.query.filter)?.value || ''
  activeGenre.value = String(route.query.genre || '')
  year.value = String(route.query.year || '')
  sortBy.value = String(route.query.sort || 'SortName')
  order.value = route.query.order === 'Descending' ? 'Descending' : 'Ascending'
}

readQuery()
const queryPath = () => router.resolve({
  path: route.path,
  query: {
    name: route.query.name, q: searchLabel.value || undefined,
    genre: activeGenre.value || undefined, year: year.value || undefined,
    library: showLibraryPills.value && libraryId.value || undefined,
    filter: chipFilter.value || undefined,
    sort: sortBy.value === 'SortName' ? undefined : sortBy.value,
    order: order.value === 'Descending' ? order.value : undefined,
  },
}).fullPath

watch(() => route.query, () => {
  if (route.fullPath === queryPath()) return
  readQuery()
  selectedIds.value.clear()
  reload()
})

function applySearch() {
  searchLabel.value = localSearch.value.trim()
  selectedIds.value.clear()
  reload()
  const next = queryPath()
  if (next !== route.fullPath) router.replace(next)
}

function setFacets(genre, nextYear) {
  activeGenre.value = genre
  year.value = nextYear
  applySearch()
}

function resetFilters() {
  localSearch.value = chipFilter.value = ''
  if (showLibraryPills.value) libraryId.value = ''
  setFacets('', '')
}

function backToTop() {
  window.scrollTo(0, 0)
}

function setView(v) {
  viewMode.value = v
  try { localStorage.setItem('embynext_view', v) } catch (e) { /* ignore */ }
}

function toggleSelectMode() {
  if (batching.value) return
  selectMode.value = !selectMode.value
  selectedIds.value = new Set()
}

function toggleSelect(id) {
  if (batching.value) return
  if (selectedIds.value.has(id)) selectedIds.value.delete(id)
  else selectedIds.value.add(id)
}

function toggleSelectAll() {
  if (batching.value) return
  if (allSelected.value) selectedIds.value = new Set()
  else selectedIds.value = new Set(seen)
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
    if (effectiveFilter.value && !matchesFilter(item)) invalidate()
  } catch (err) { toastError(err) }
}

async function togglePlayed(item) {
  const on_ = !!(item.UserData && item.UserData.Played)
  try {
    const data = await api(`/Users/${uid.value}/PlayedItems/${item.Id}`, { method: on_ ? 'DELETE' : 'POST' })
    applyUserData(item, data)
    if (effectiveFilter.value && !matchesFilter(item)) invalidate()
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
  const owner = uid.value
  let cursor = 0
  processed.value = 0
  batching.value = true
  let ok = 0
  let failed = 0
  const worker = async () => {
    while (cursor < queue.length && uid.value === owner) {
      const id = queue[cursor++]
      try {
        const data = await api(def.path(id), { method: def.method })
        const item = findItem(id)
        if (item) applyUserData(item, data)
        ok++
      } catch (err) {
        failed++
        if (err.handled) break
      } finally {
        processed.value++
      }
    }
  }
  await Promise.all(Array.from({ length: Math.min(4, queue.length) }, worker))
  if (owner !== uid.value) return
  batching.value = false
  selectMode.value = false
  selectedIds.value = new Set()
  toast(failed ? `已更新 ${ok} 部，${failed} 部失败` : `已更新 ${ok} 部影片`, failed ? 'error' : 'success')
  if (refreshPending || actionAffectsFilter(action, effectiveFilter.value)) invalidate()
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

let offUserData
let refreshPending = false
let refreshQueued = false
let disposed = false

// A single server message can describe many changed items. Coalesce those
// changes and keep the current offset when membership needs rechecking.
function invalidate() {
  if (disposed || refreshQueued) return
  refreshPending = true
  if (batching.value) return
  refreshQueued = true
  queueMicrotask(() => {
    refreshQueued = false
    if (disposed || !refreshPending || batching.value) return
    refreshPending = false
    selectedIds.value.clear()
    reload(true)
  })
}

onMounted(() => {
  offUserData = on('user-data', change => {
    const id = String(change.ItemId)
    const item = findItem(id)
    const match = membershipMatch(change)
    if (item) applyUserData(item, change)
    if (match === null) return
    const uncertain = !item && (loading.value || seen.has(id) || total.value > loadedCount.value)
    if (uncertain || !!item !== match) invalidate()
  })
  if (showLibraryPills.value || mode.value === 'library') loadViews()
})

onBeforeUnmount(() => {
  disposed = true
  offUserData?.()
})
</script>

<template>
  <div class="mc-page browse-page">
    <header class="mc-page-head">
      <div>
        <h1 class="mc-page-title">{{ title }}</h1>
      </div>
      <div v-if="total !== null" class="mc-head-count">
        <span class="mc-head-count-num">{{ total.toLocaleString('zh-CN') }}</span>
        <span class="mc-head-count-label">部影片</span>
      </div>
    </header>

    <div class="mc-toolbar">
      <div v-if="showLibraryPills && views.length" class="mc-lib-pills" role="tablist" aria-label="媒体库">
        <button
          class="mc-lib-pill"
          :class="{ active: !libraryId }"
          type="button"
          role="tab"
          :aria-selected="!libraryId"
          @click="libraryId = ''; applySearch()"
        >全部</button>
        <button
          v-for="lib in views"
          :key="lib.Id"
          class="mc-lib-pill"
          :class="{ active: libraryId === String(lib.Id) }"
          type="button"
          role="tab"
          :aria-selected="libraryId === String(lib.Id)"
          @click="libraryId = String(lib.Id); applySearch()"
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
            placeholder="标题、番号、演员或标签"
            type="search"
            aria-label="在当前列表内搜索"
            autocomplete="off"
          />
          <button class="mc-search-apply" type="submit">搜索</button>
        </form>

        <BrowseFilters :genre="activeGenre" :year="year" @change="setFacets" />

        <div v-if="showFilterChips" class="mc-chip-group" role="group" aria-label="筛选">
          <button
            v-for="chip in chips"
            :key="chip.value"
            class="mc-chip"
            :class="{ active: chipFilter === chip.value }"
            type="button"
            :aria-pressed="chipFilter === chip.value"
            @click="chipFilter = chip.value; applySearch()"
          >{{ chip.label }}</button>
        </div>

        <span class="mc-toolbar-spacer" />

        <div class="mc-sort-group">
          <label class="sr-only" for="mc-sort-by">排序字段</label>
          <select id="mc-sort-by" class="mc-select" v-model="sortBy" @change="applySearch">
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
            @click="order = order === 'Ascending' ? 'Descending' : 'Ascending'; applySearch()"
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
          :disabled="batching"
          class="mc-select-toggle"
          :aria-pressed="selectMode"
          :class="{ active: selectMode }"
          type="button"
          @click="toggleSelectMode"
        >
          <AppIcon :name="selectMode ? 'check' : 'checkCircle'" size="sm" />
          {{ selectMode ? '完成' : '批量管理' }}
        </button>
      </div>
    </div>

    <div class="mc-result-line">
      <span class="mc-result-status">{{ statusText }}</span>
      <span v-if="loading && total" class="mc-result-loading"><span class="spinner" /> 加载中</span>
      <button v-else-if="year || activeGenre || chipFilter || searchLabel || (showLibraryPills && libraryId)"
        class="mc-link-btn" @click="resetFilters">清除筛选</button>
    </div>

    <div ref="container" class="mc-window" :style="{ height: total ? geometry.height + 'px' : undefined }"
      :aria-busy="loading">
      <div v-if="total" class="mc-window-grid" :style="{
        top: 'calc(' + range.top + 'px - var(--shift, 0px))',
        gridTemplateColumns: 'repeat(' + metrics.columns + ', minmax(0, 1fr))',
        gridAutoRows: metrics.stride + 'px', columnGap: metrics.gap + 'px',
      }">
        <div v-for="{ index, item } in visible" :key="index" class="mc-slot">
          <component
            :is="viewMode === 'poster' ? PosterCard : MovieRow"
            v-if="item"
            :key="item.Id"
            :item="item"
            :quick-actions="viewMode === 'poster' || undefined"
            :selectable="selectMode"
            :selected="selectedIds.has(String(item.Id))"
            @select="toggleSelect(String(item.Id))"
            @toggle-favorite="toggleFavorite(item)"
            @toggle-played="togglePlayed(item)"
          />
          <div v-else-if="viewMode === 'poster'" class="mc-skeleton-poster" />
          <div v-else class="mc-skeleton-line" />
        </div>
      </div>
      <div v-else-if="loading" class="mc-poster-grid" aria-hidden="true">
        <div v-for="i in 12" :key="i" class="mc-skeleton-card">
          <div class="mc-skeleton-poster" />
          <div class="mc-skeleton-line" />
        </div>
      </div>
      <div v-else-if="total === 0" class="mc-empty">
        <div class="mc-empty-icon"><AppIcon name="film" size="lg" /></div>
        <div class="mc-empty-title">没有找到影片</div>
        <div class="mc-empty-desc">尝试更换筛选条件或搜索关键词。</div>
      </div>
      <div v-if="loadError" class="mc-window-error" role="alert">
        <AppIcon name="alert" /> {{ loadError }}
        <button class="mc-link-btn" type="button" @click="retry">重新加载</button>
      </div>
    </div>
    <button v-if="range.anchor > 0 && !selectMode" class="mc-return" aria-label="回到顶部" @click="backToTop">
      <AppIcon name="arrowLeft" />
    </button>

    <Transition name="bulk">
      <div v-if="selectMode" class="mc-bulk-bar">
        <div class="mc-bulk-info">
          <span class="mc-bulk-count">{{ batching ? '处理中 ' + processed + ' /' : '已选' }} {{ selectedIds.size }} 部</span>
          <button class="mc-link-btn" type="button" :disabled="batching" @click="toggleSelectAll">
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
