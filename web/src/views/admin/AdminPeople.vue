<script setup>
import { computed, h, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { NDataTable, NInput, NModal } from 'naive-ui'
import { api, movieQuery } from '@/api/client'
import { toast, toastError } from '@/stores/toast'
import { fmtNum } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const PAGE_SIZE = 50
const kindLabels = { actor: '演员', director: '导演', writer: '编剧' }

function kindText(k) {
  return kindLabels[String(k || '').toLowerCase()] || k
}

const tab = ref('people')

/* ---------- People ---------- */
const search = ref('')
const kind = ref('')
const sortBy = ref('movies')
const order = ref('Descending')
const page = ref(1)
const total = ref(0)
const rows = ref([])
const loading = ref(false)
const peopleError = ref('')

const kindOptions = [
  { label: '全部类型', value: '' },
  { label: '演员', value: 'Actor' },
  { label: '导演', value: 'Director' },
  { label: '编剧', value: 'Writer' },
]
const sortOptions = [
  { label: '按作品数', value: 'movies' },
  { label: '按署名数', value: 'credits' },
  { label: '按姓名', value: 'name' },
  { label: '按 ID', value: 'id' },
]

let peopleSeq = 0
let debounceTimer = null

const pagination = computed(() => ({
  page: page.value,
  pageSize: PAGE_SIZE,
  itemCount: total.value,
  showSizePicker: false,
  pageSlot: 7,
}))
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / PAGE_SIZE)))

async function loadPeople() {
  const mySeq = ++peopleSeq
  loading.value = true
  peopleError.value = ''
  try {
    const qs = movieQuery({
      Q: search.value.trim(),
      Kind: kind.value,
      SortBy: sortBy.value,
      SortOrder: order.value,
      StartIndex: (page.value - 1) * PAGE_SIZE,
      Limit: PAGE_SIZE,
    })
    const res = await api(`/EmbyNext/Admin/People?${qs}`)
    if (mySeq !== peopleSeq) return
    rows.value = (res && res.items) || []
    total.value = (res && res.totalRecordCount) || 0
  } catch (err) {
    if (mySeq !== peopleSeq) return
    if (err && !err.handled) toastError(err)
    peopleError.value = (err && err.message) || '加载失败'
    rows.value = []
    total.value = 0
  } finally {
    if (mySeq === peopleSeq) loading.value = false
  }
}

watch(search, () => {
  clearTimeout(debounceTimer)
  page.value = 1
  debounceTimer = setTimeout(loadPeople, 300)
})
watch([kind, sortBy, order], () => {
  page.value = 1
  loadPeople()
})

function onPage(p) {
  if (p === page.value) return
  page.value = p
  loadPeople()
}

function toggleOrder() {
  order.value = order.value === 'Ascending' ? 'Descending' : 'Ascending'
}

function stop(fn) {
  return (e) => {
    e.stopPropagation()
    fn()
  }
}

const columns = computed(() => [
  {
    title: '姓名',
    key: 'name',
    minWidth: 220,
    render: (row) => h('div', { class: 'ad-cell-title' }, [
      h('div', { class: 'ad-cell-title-main' }, [
        h('span', { class: 'ad-cell-strong' }, row.name),
        ...(row.kinds || []).map((k) => h('span', { class: 'ad-tag plain tiny' }, kindText(k))),
      ]),
      h('div', { class: 'ad-cell-sub' }, [h('span', { class: 'mono' }, `#${row.id}`)]),
    ]),
  },
  {
    title: '作品数',
    key: 'movieCount',
    width: 100,
    render: (row) => h('span', { class: 'mono' }, fmtNum(row.movieCount)),
  },
  {
    title: '署名数',
    key: 'creditCount',
    width: 100,
    render: (row) => h('span', { class: 'mono' }, fmtNum(row.creditCount)),
  },
  {
    title: '操作',
    key: 'actions',
    width: 230,
    render: (row) => h('div', { class: 'ad-row-actions' }, [
      h('a', {
        class: 'ad-btn tiny',
        href: `#/person/p${row.id}?name=${encodeURIComponent(row.name)}`,
        target: '_blank',
        rel: 'noopener',
        onClick: (e) => e.stopPropagation(),
      }, '作品'),
      h('button', { class: 'ad-btn tiny', type: 'button', onClick: stop(() => openRename(row)) }, '重命名'),
      h('button', { class: 'ad-btn tiny', type: 'button', onClick: stop(() => openMerge(row)) }, '合并'),
    ]),
  },
])

/* ---------- Facets (genres / tags) ---------- */
const facets = ref({ genres: [], tags: [], counts: { genres: 0, tags: 0, years: 0, people: 0 } })
const facetsLoading = ref(false)
const facetsError = ref('')
const facetFilter = ref('')
let facetsSeq = 0

const facetItems = computed(() => {
  const src = tab.value === 'genres' ? (facets.value.genres || []) : (facets.value.tags || [])
  const q = facetFilter.value.trim().toLowerCase()
  if (!q) return src
  return src.filter((it) => String(it.name || '').toLowerCase().includes(q))
})

async function loadFacets() {
  const mySeq = ++facetsSeq
  facetsLoading.value = true
  facetsError.value = ''
  try {
    const data = await api('/EmbyNext/Facets?Limit=1')
    if (mySeq !== facetsSeq) return
    facets.value = {
      genres: (data && data.genres) || [],
      tags: (data && data.tags) || [],
      counts: (data && data.counts) || { genres: 0, tags: 0, years: 0, people: 0 },
    }
  } catch (err) {
    if (mySeq !== facetsSeq) return
    if (err && !err.handled) toastError(err)
    facetsError.value = (err && err.message) || '加载失败'
  } finally {
    if (mySeq === facetsSeq) facetsLoading.value = false
  }
}

watch(tab, (value) => {
  facetFilter.value = ''
  if ((value === 'genres' || value === 'tags') && !facets.value.genres.length && !facets.value.tags.length && !facetsLoading.value) {
    loadFacets()
  }
})

/* ---------- Rename / merge / facet actions ---------- */
const dialog = reactive({
  open: false,
  type: '', // rename-person | merge-person | rename-facet | delete-facet
  target: null,
  value: '',
  busy: false,
  // merge picker
  mergeQuery: '',
  mergeOptions: [],
  mergeSelected: null,
  mergeLoading: false,
})

const dialogTitle = computed(() => ({
  'rename-person': '重命名演员',
  'merge-person': '合并演员',
  'rename-facet': tab.value === 'genres' ? '重命名类型' : '重命名标签',
  'delete-facet': tab.value === 'genres' ? '删除类型' : '删除标签',
}[dialog.type] || ''))

let mergeSeq = 0
let mergeTimer = null

function openRename(row) {
  dialog.type = 'rename-person'
  dialog.target = row
  dialog.value = row.name
  dialog.busy = false
  dialog.open = true
}

function openMerge(row) {
  dialog.type = 'merge-person'
  dialog.target = row
  dialog.value = ''
  dialog.mergeQuery = ''
  dialog.mergeOptions = []
  dialog.mergeSelected = null
  dialog.mergeLoading = false
  dialog.busy = false
  dialog.open = true
  searchMergeTargets()
}

async function searchMergeTargets() {
  const mySeq = ++mergeSeq
  dialog.mergeLoading = true
  try {
    const qs = movieQuery({ Q: dialog.mergeQuery.trim(), SortBy: 'movies', SortOrder: 'Descending', Limit: 20 })
    const res = await api(`/EmbyNext/Admin/People?${qs}`)
    if (mySeq !== mergeSeq) return
    const source = dialog.target
    dialog.mergeOptions = ((res && res.items) || []).filter((p) => !source || p.id !== source.id)
  } catch (err) {
    if (mySeq !== mergeSeq) return
    if (err && !err.handled) toastError(err)
    dialog.mergeOptions = []
  } finally {
    if (mySeq === mergeSeq) dialog.mergeLoading = false
  }
}

watch(() => dialog.mergeQuery, () => {
  if (dialog.type !== 'merge-person') return
  clearTimeout(mergeTimer)
  mergeTimer = setTimeout(searchMergeTargets, 300)
})

function pickMergeTarget(p) {
  dialog.mergeSelected = p
}

function openFacetRename(item) {
  dialog.type = 'rename-facet'
  dialog.target = item
  dialog.value = item.name
  dialog.busy = false
  dialog.open = true
}

function openFacetDelete(item) {
  dialog.type = 'delete-facet'
  dialog.target = item
  dialog.value = ''
  dialog.busy = false
  dialog.open = true
}

function closeDialog() {
  if (dialog.busy) return
  dialog.open = false
}

async function submitDialog() {
  if (dialog.busy) return
  if (dialog.type === 'rename-person') {
    const name = dialog.value.trim()
    if (!name) { toast('请输入新的姓名', 'error'); return }
    if (name === dialog.target.name) { toast('姓名未发生变化'); dialog.open = false; return }
    dialog.busy = true
    try {
      const res = await api(`/EmbyNext/Admin/People/${encodeURIComponent(dialog.target.id)}`, {
        method: 'PATCH',
        body: { name },
      })
      toast(`已重命名为「${res.name || name}」`, 'success')
      dialog.open = false
      await Promise.all([loadPeople(), loadFacets()])
    } catch (err) {
      toastError(err)
    } finally {
      dialog.busy = false
    }
    return
  }

  if (dialog.type === 'merge-person') {
    if (!dialog.mergeSelected) { toast('请选择要合并到的目标演员', 'error'); return }
    dialog.busy = true
    try {
      await api(`/EmbyNext/Admin/People/${encodeURIComponent(dialog.target.id)}`, {
        method: 'PATCH',
        body: { mergeIntoId: dialog.mergeSelected.id },
      })
      toast(`已将「${dialog.target.name}」合并到「${dialog.mergeSelected.name}」`, 'success')
      dialog.open = false
      await Promise.all([loadPeople(), loadFacets()])
    } catch (err) {
      toastError(err)
    } finally {
      dialog.busy = false
    }
    return
  }

  if (dialog.type === 'rename-facet') {
    const to = dialog.value.trim()
    if (!to) { toast('请输入新的名称', 'error'); return }
    if (to === dialog.target.name) { toast('名称未发生变化'); dialog.open = false; return }
    dialog.busy = true
    try {
      const res = await api('/EmbyNext/Admin/Facets/Rename', {
        method: 'POST',
        body: { kind: tab.value === 'genres' ? 'genre' : 'tag', from: dialog.target.name, to },
      })
      toast(`已重命名「${res.from}」为「${res.to}」，更新 ${fmtNum(res.moviesUpdated)} 部影片`, 'success')
      dialog.open = false
      await loadFacets()
    } catch (err) {
      toastError(err)
    } finally {
      dialog.busy = false
    }
    return
  }

  if (dialog.type === 'delete-facet') {
    dialog.busy = true
    try {
      const res = await api('/EmbyNext/Admin/Facets/Delete', {
        method: 'POST',
        body: { kind: tab.value === 'genres' ? 'genre' : 'tag', name: dialog.target.name },
      })
      toast(`已删除「${res.name}」，更新 ${fmtNum(res.moviesUpdated)} 部影片`, 'success')
      dialog.open = false
      await loadFacets()
    } catch (err) {
      toastError(err)
    } finally {
      dialog.busy = false
    }
  }
}

onMounted(() => {
  loadPeople()
  loadFacets()
})

onBeforeUnmount(() => {
  clearTimeout(debounceTimer)
  clearTimeout(mergeTimer)
  peopleSeq++
  facetsSeq++
  mergeSeq++
})
</script>

<template>
  <div class="ad-page">
    <header class="ad-page-head">
      <div>
        <h1>演员与标签</h1>
        <p>维护演员姓名 / 合并重复人物，以及类型与标签的全局重命名、删除</p>
      </div>
      <div class="ad-head-actions">
        <button class="ad-btn" type="button" :disabled="loading || facetsLoading" @click="tab === 'people' ? loadPeople() : loadFacets()">
          <AppIcon name="activity" size="sm" /> 刷新
        </button>
      </div>
    </header>

    <div class="ad-tabs" role="tablist">
      <button class="ad-tab" :class="{ active: tab === 'people' }" type="button" role="tab" :aria-selected="tab === 'people'" @click="tab = 'people'">
        演员 <span class="ad-tab-count">{{ fmtNum(facets.counts.people) }}</span>
      </button>
      <button class="ad-tab" :class="{ active: tab === 'genres' }" type="button" role="tab" :aria-selected="tab === 'genres'" @click="tab = 'genres'">
        类型 <span class="ad-tab-count">{{ fmtNum(facets.counts.genres) }}</span>
      </button>
      <button class="ad-tab" :class="{ active: tab === 'tags' }" type="button" role="tab" :aria-selected="tab === 'tags'" @click="tab = 'tags'">
        标签 <span class="ad-tab-count">{{ fmtNum(facets.counts.tags) }}</span>
      </button>
    </div>

    <!-- People -->
    <template v-if="tab === 'people'">
      <div class="ad-toolbar">
        <n-input
          v-model:value="search"
          clearable
          size="small"
          placeholder="搜索演员姓名"
          class="ad-search-input"
          aria-label="搜索演员"
        >
          <template #prefix><AppIcon name="search" size="sm" /></template>
        </n-input>
        <select v-model="kind" class="ad-native-select" aria-label="按类型筛选演员">
          <option v-for="opt in kindOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
        </select>
        <select v-model="sortBy" class="ad-native-select" aria-label="排序字段">
          <option v-for="opt in sortOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
        </select>
        <button
          class="ad-btn"
          type="button"
          :title="order === 'Ascending' ? '当前升序，点击切换为降序' : '当前降序，点击切换为升序'"
          @click="toggleOrder"
        >
          <AppIcon name="sort" size="sm" :class="order === 'Descending' ? 'flip' : ''" />
          {{ order === 'Ascending' ? '升序' : '降序' }}
        </button>
        <span class="ad-toolbar-spacer" />
        <span class="ad-result-meta">
          <template v-if="loading && !rows.length"><span class="spinner" /> 加载中…</template>
          <template v-else>共 {{ fmtNum(total) }} 人 · 第 {{ page }} / {{ totalPages }} 页</template>
        </span>
      </div>

      <div v-if="peopleError" class="ad-error-block">
        <AppIcon name="alert" size="lg" />
        <div><strong>加载失败</strong><p>{{ peopleError }}</p></div>
        <button class="ad-btn" type="button" @click="loadPeople">重试</button>
      </div>

      <div v-else class="ad-panel ad-table-panel">
        <n-data-table
          :columns="columns"
          :data="rows"
          :loading="loading"
          :pagination="pagination"
          :row-key="(row) => row.id"
          remote
          :bordered="false"
          :single-line="true"
          :scroll-x="680"
          size="small"
          @update:page="onPage"
        />
        <div class="ad-panel-foot">
          重命名与合并只修改数据库关联，不会自动改写磁盘 movie.nfo；需要落盘时可在「元数据维护」中逐片写入 NFO。
        </div>
      </div>
    </template>

    <!-- Genres / tags -->
    <template v-else>
      <div class="ad-toolbar">
        <n-input
          v-model:value="facetFilter"
          clearable
          size="small"
          :placeholder="tab === 'genres' ? '过滤类型名称' : '过滤标签名称'"
          class="ad-search-input"
          aria-label="过滤分类"
        >
          <template #prefix><AppIcon name="search" size="sm" /></template>
        </n-input>
        <span class="ad-toolbar-spacer" />
        <span class="ad-result-meta">显示 {{ facetItems.length }} / {{ (tab === 'genres' ? facets.genres : facets.tags).length }} 项</span>
      </div>

      <div v-if="facetsError" class="ad-error-block">
        <AppIcon name="alert" size="lg" />
        <div><strong>加载失败</strong><p>{{ facetsError }}</p></div>
        <button class="ad-btn" type="button" @click="loadFacets">重试</button>
      </div>

      <div v-else-if="facetsLoading && !facetItems.length" class="ad-panel ad-loading-panel">
        <span class="spinner" /> 正在加载分类聚合…
      </div>

      <div v-else-if="!facetItems.length" class="ad-panel ad-empty-panel">
        <div class="ad-empty-icon"><AppIcon name="bookmark" size="lg" /></div>
        <div class="ad-empty-title">{{ facetFilter ? '没有匹配的分类' : (tab === 'genres' ? '暂无类型数据' : '暂无标签数据') }}</div>
        <div class="ad-empty-desc">{{ facetFilter ? '尝试更换关键字。' : '扫描导入带 NFO 元数据的影片后会在此聚合显示。' }}</div>
      </div>

      <div v-else class="ad-facet-grid">
        <article v-for="it in facetItems" :key="it.name" class="ad-facet-card">
          <div class="ad-facet-main">
            <span class="ad-facet-name">{{ it.name }}</span>
            <span class="ad-facet-count mono">{{ fmtNum(it.count) }} 部</span>
          </div>
          <div class="ad-facet-actions">
            <button class="ad-btn tiny" type="button" @click="openFacetRename(it)">重命名</button>
            <button class="ad-btn tiny danger" type="button" @click="openFacetDelete(it)">删除</button>
          </div>
        </article>
      </div>

      <div class="ad-note">
        <AppIcon name="info" size="sm" />
        <span>
          重命名与删除作用于全部影片的数据库索引（重命名时若影片已包含目标值会自动去重）；不会自动改写磁盘 movie.nfo。
        </span>
      </div>
    </template>

    <n-modal
      v-model:show="dialog.open"
      preset="card"
      :title="dialogTitle"
      :bordered="false"
      :mask-closable="!dialog.busy"
      :style="{ width: 'min(480px, calc(100vw - 32px))' }"
      @update:show="(v) => { if (!v) closeDialog() }"
    >
      <div class="ad-modal-form">
        <template v-if="dialog.type === 'rename-person'">
          <p class="ad-modal-desc">
            为演员「{{ dialog.target && dialog.target.name }}」设置新的姓名。若新姓名与其他人冲突，操作会被拒绝。
          </p>
          <label class="ad-field">
            <span>新姓名</span>
            <n-input v-model:value="dialog.value" size="small" maxlength="200" placeholder="输入新的姓名" @keyup.enter="submitDialog" />
          </label>
        </template>

        <template v-else-if="dialog.type === 'merge-person'">
          <p class="ad-modal-desc">
            将源演员「{{ dialog.target && dialog.target.name }}」的全部影片关联迁移到目标演员，随后删除源演员。此操作不可撤销。
          </p>
          <label class="ad-field">
            <span>搜索目标演员</span>
            <n-input v-model:value="dialog.mergeQuery" size="small" placeholder="输入姓名搜索" clearable>
              <template #prefix><AppIcon name="search" size="sm" /></template>
            </n-input>
          </label>
          <div class="ad-merge-list">
            <div v-if="dialog.mergeLoading" class="ad-drawer-loading compact">
              <span class="spinner" /> 正在搜索…
            </div>
            <div v-else-if="!dialog.mergeOptions.length" class="ad-empty-note">没有可选的目标演员</div>
            <button
              v-for="p in dialog.mergeOptions"
              :key="p.id"
              class="ad-merge-option"
              :class="{ selected: dialog.mergeSelected && dialog.mergeSelected.id === p.id }"
              type="button"
              @click="pickMergeTarget(p)"
            >
              <span class="ad-merge-option-name">{{ p.name }}</span>
              <span class="ad-dim mono">#{{ p.id }} · {{ fmtNum(p.movieCount) }} 部</span>
              <AppIcon v-if="dialog.mergeSelected && dialog.mergeSelected.id === p.id" name="check" size="sm" />
            </button>
          </div>
          <div v-if="dialog.mergeSelected" class="ad-banner info compact">
            <AppIcon name="info" size="sm" />
            <span>目标：{{ dialog.mergeSelected.name }}（{{ fmtNum(dialog.mergeSelected.movieCount) }} 部影片，{{ fmtNum(dialog.mergeSelected.creditCount) }} 条署名）</span>
          </div>
        </template>

        <template v-else-if="dialog.type === 'rename-facet'">
          <p class="ad-modal-desc">
            将{{ tab === 'genres' ? '类型' : '标签' }}「{{ dialog.target && dialog.target.name }}」在全部 {{ dialog.target ? fmtNum(dialog.target.count) : 0 }} 部影片中重命名为新名称。
          </p>
          <label class="ad-field">
            <span>新名称</span>
            <n-input v-model:value="dialog.value" size="small" maxlength="100" placeholder="输入新的名称" @keyup.enter="submitDialog" />
          </label>
        </template>

        <template v-else-if="dialog.type === 'delete-facet'">
          <p class="ad-modal-desc">
            确定从全部影片中删除{{ tab === 'genres' ? '类型' : '标签' }}「{{ dialog.target && dialog.target.name }}」？
            将影响约 {{ dialog.target ? fmtNum(dialog.target.count) : 0 }} 部影片，仅修改数据库索引，不删除任何文件。
          </p>
        </template>
      </div>
      <template #footer>
        <div class="ad-modal-actions">
          <button class="ad-btn" type="button" :disabled="dialog.busy" @click="closeDialog">取消</button>
          <button
            class="ad-btn"
            :class="dialog.type === 'delete-facet' ? 'danger-solid' : 'primary'"
            type="button"
            :disabled="dialog.busy"
            @click="submitDialog"
          >
            <span v-if="dialog.busy" class="spinner" />
            {{ dialog.busy ? '处理中…' : (dialog.type === 'delete-facet' ? '确认删除' : dialog.type === 'merge-person' ? '确认合并' : '保存') }}
          </button>
        </div>
      </template>
    </n-modal>
  </div>
</template>
