<script setup>
import { computed, h, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NDataTable, NDrawer, NDrawerContent, NInput, NSelect, NSpin } from 'naive-ui'
import { api, movieQuery } from '@/api/client'
import { toastError } from '@/stores/toast'
import { fmtBytes, fmtNum } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const PAGE_SIZE = 50

const search = ref('')
const libraryId = ref(0)
const status = ref('')
const segmented = ref('')
const sortBy = ref('movie')
const order = ref('Ascending')
const page = ref(1)
const total = ref(0)
const rows = ref([])
const loading = ref(false)
const loadError = ref('')
const libraries = ref([])

const libraryOptions = computed(() => [
  { label: '全部媒体库', value: 0 },
  ...libraries.value.map((l) => ({ label: l.name, value: l.id })),
])
const statusOptions = [
  { label: '全部状态', value: '' },
  { label: '正常', value: 'ok' },
  { label: '待核对', value: 'needs_review' },
]
const segmentedOptions = [
  { label: '全部资源', value: '' },
  { label: '完整资源', value: 'false' },
  { label: 'CD 分段', value: 'true' },
]
const sortOptions = [
  { label: '按影片', value: 'movie' },
  { label: '按文件名', value: 'fileName' },
  { label: '按路径', value: 'path' },
  { label: '按大小', value: 'size' },
  { label: '按 ID', value: 'id' },
]

let loadSeq = 0
let debounceTimer = null
let drawerSeq = 0

const pagination = computed(() => ({
  page: page.value,
  pageSize: PAGE_SIZE,
  itemCount: total.value,
  showSizePicker: false,
  pageSlot: 7,
}))
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / PAGE_SIZE)))

async function loadLibraries() {
  try {
    const data = await api('/EmbyNext/Admin/Libraries')
    libraries.value = Array.isArray(data) ? data : []
  } catch (e) {
    /* library filter is optional; list still works without it */
  }
}

async function load() {
  const mySeq = ++loadSeq
  loading.value = true
  loadError.value = ''
  try {
    const qs = movieQuery({
      Q: search.value.trim(),
      LibraryId: libraryId.value || '',
      Status: status.value,
      Segmented: segmented.value,
      SortBy: sortBy.value,
      SortOrder: order.value,
      StartIndex: (page.value - 1) * PAGE_SIZE,
      Limit: PAGE_SIZE,
    })
    const res = await api(`/EmbyNext/Admin/Files?${qs}`)
    if (mySeq !== loadSeq) return
    rows.value = (res && res.items) || []
    total.value = (res && res.totalRecordCount) || 0
  } catch (err) {
    if (mySeq !== loadSeq) return
    if (err && !err.handled) toastError(err)
    loadError.value = (err && err.message) || '加载失败'
    rows.value = []
    total.value = 0
  } finally {
    if (mySeq === loadSeq) loading.value = false
  }
}

watch(search, () => {
  clearTimeout(debounceTimer)
  page.value = 1
  debounceTimer = setTimeout(load, 300)
})
watch([libraryId, status, segmented, sortBy], () => {
  page.value = 1
  load()
})

function onPage(p) {
  if (p === page.value) return
  page.value = p
  load()
}

function toggleOrder() {
  order.value = order.value === 'Ascending' ? 'Descending' : 'Ascending'
  page.value = 1
  load()
}

function resetFilters() {
  search.value = ''
  libraryId.value = 0
  status.value = ''
  segmented.value = ''
  page.value = 1
  load()
}

function versionText(name) {
  return !name || name === 'Default' ? '默认版本' : name
}

function resourceText(label) {
  return !label || label === 'Default' ? '默认' : label
}

function statusText(status) {
  if (status === 'ok') return '正常'
  if (status === 'needs_review') return '待核对'
  return status || '未知'
}

/* File detail drawer */
const drawerOpen = ref(false)
const drawerRow = ref(null)
const drawerLoading = ref(false)
const drawerError = ref('')
const fileDetail = ref(null)

const detail = computed(() => fileDetail.value || drawerRow.value || {})
const detailRows = computed(() => {
  const f = detail.value
  if (!f) return []
  return [
    ['文件 ID', `#${f.id}`],
    ['文件名', f.fileName || '—'],
    ['相对路径', f.relativePath || '—'],
    ['完整路径', f.path || '—'],
    ['大小', fmtBytes(f.sizeBytes)],
    ['CD 分段', f.segment ? `CD${f.segment}` : (f.segmented ? '分段资源' : '完整资源')],
    ['版本', versionText(f.versionName)],
    ['资源', resourceText(f.resourceLabel)],
    ['资源状态', statusText(f.resourceStatus)],
    ['媒体库', f.libraryName || '—'],
    ['番号', f.code || '—'],
  ]
})

async function openFile(row) {
  const mySeq = ++drawerSeq
  drawerRow.value = row
  drawerOpen.value = true
  drawerLoading.value = true
  drawerError.value = ''
  fileDetail.value = null
  try {
    const data = await api(`/EmbyNext/Admin/Files/${encodeURIComponent(row.id)}`)
    if (mySeq !== drawerSeq) return
    fileDetail.value = data
  } catch (err) {
    if (mySeq !== drawerSeq) return
    if (err && !err.handled) toastError(err)
    drawerError.value = (err && err.message) || '加载失败'
  } finally {
    if (mySeq === drawerSeq) drawerLoading.value = false
  }
}

function closeDrawer() {
  drawerOpen.value = false
  drawerSeq++
  drawerLoading.value = false
}

function stop(fn) {
  return (e) => {
    e.stopPropagation()
    fn()
  }
}

const columns = computed(() => [
  {
    title: '文件',
    key: 'fileName',
    minWidth: 280,
    render: (row) => h('div', { class: 'ad-cell-title' }, [
      h('div', { class: 'ad-cell-title-main' }, [
        row.segment ? h('span', { class: 'ad-tag plain tiny' }, `CD${row.segment}`) : null,
        h('span', { class: 'ad-cell-strong' }, row.fileName || `文件 #${row.id}`),
        row.resourceStatus && row.resourceStatus !== 'ok' ? h('span', { class: 'ad-tag warn tiny' }, '待核对') : null,
      ]),
      h('div', { class: 'ad-cell-sub' }, [
        h('span', { class: 'mono' }, `#${row.id}`),
        h('span', { class: 'ad-cell-path', title: row.relativePath }, row.relativePath || '—'),
      ]),
    ]),
  },
  {
    title: '所属影片',
    key: 'movieTitle',
    minWidth: 190,
    render: (row) => h('div', { class: 'ad-cell-title' }, [
      h('a', {
        class: 'ad-link ad-cell-strong',
        href: `#/item/${row.movieId}`,
        target: '_blank',
        rel: 'noopener',
        onClick: (e) => e.stopPropagation(),
      }, row.movieTitle || `影片 #${row.movieId}`),
      h('div', { class: 'ad-cell-sub' }, [
        row.code ? h('span', { class: 'mono' }, row.code) : null,
        h('span', null, row.libraryName || ''),
      ]),
    ]),
  },
  {
    title: '版本 / 资源',
    key: 'resourceLabel',
    width: 150,
    render: (row) => h('div', { class: 'ad-cell-title' }, [
      h('span', null, versionText(row.versionName)),
      h('span', { class: 'ad-cell-sub mono' }, resourceText(row.resourceLabel)),
    ]),
  },
  {
    title: '状态',
    key: 'resourceStatus',
    width: 116,
    render: (row) => h('span', {
      class: ['ad-tag', row.resourceStatus === 'ok' ? 'ok' : 'warn'],
      title: row.anomalyReason || '',
    }, statusText(row.resourceStatus)),
  },
  {
    title: '大小',
    key: 'sizeBytes',
    width: 96,
    render: (row) => h('span', { class: 'mono' }, fmtBytes(row.sizeBytes)),
  },
])

const rowProps = (row) => ({
  style: 'cursor: pointer;',
  onClick: () => openFile(row),
})

onMounted(() => {
  loadLibraries()
  load()
})
onBeforeUnmount(() => {
  clearTimeout(debounceTimer)
  loadSeq++
  drawerSeq++
})
</script>

<template>
  <div class="ad-page">
    <header class="ad-page-head">
      <div>
        <h1>文件管理</h1>
        <p>按 STRM 文件维度浏览路径、分段状态与所属影片，点击任意行查看文件详情</p>
      </div>
      <div class="ad-head-actions">
        <button class="ad-btn" type="button" :disabled="loading" @click="load">
          <AppIcon name="activity" size="sm" /> 刷新
        </button>
      </div>
    </header>

    <div class="ad-toolbar">
      <n-input
        v-model:value="search"
        clearable
        size="small"
        placeholder="搜索文件名 / 路径 / 影片 / 番号"
        class="ad-search-input"
        aria-label="搜索文件"
      >
        <template #prefix><AppIcon name="search" size="sm" /></template>
      </n-input>
      <n-select
        v-model:value="libraryId"
        :options="libraryOptions"
        size="small"
        class="ad-filter-select"
        aria-label="按媒体库筛选"
      />
      <n-select
        v-model:value="status"
        :options="statusOptions"
        size="small"
        class="ad-filter-select narrow"
        aria-label="按资源状态筛选"
      />
      <n-select
        v-model:value="segmented"
        :options="segmentedOptions"
        size="small"
        class="ad-filter-select narrow"
        aria-label="按分段筛选"
      />
      <n-select
        v-model:value="sortBy"
        :options="sortOptions"
        size="small"
        class="ad-sort-select"
        aria-label="排序字段"
      />
      <button
        class="ad-btn"
        type="button"
        :title="order === 'Ascending' ? '当前升序，点击切换为降序' : '当前降序，点击切换为升序'"
        @click="toggleOrder"
      >
        <AppIcon name="sort" size="sm" :class="order === 'Descending' ? 'flip' : ''" />
        {{ order === 'Ascending' ? '升序' : '降序' }}
      </button>
      <button class="ad-btn ghost" type="button" @click="resetFilters">重置</button>
      <span class="ad-toolbar-spacer" />
      <span class="ad-result-meta">
        <template v-if="loading && !rows.length"><span class="spinner" /> 加载中…</template>
        <template v-else>共 {{ fmtNum(total) }} 个文件 · 第 {{ page }} / {{ totalPages }} 页</template>
      </span>
    </div>

    <div v-if="loadError" class="ad-error-block">
      <AppIcon name="alert" size="lg" />
      <div><strong>加载失败</strong><p>{{ loadError }}</p></div>
      <button class="ad-btn" type="button" @click="load">重试</button>
    </div>

    <div v-else class="ad-panel ad-table-panel">
      <n-data-table
        :columns="columns"
        :data="rows"
        :loading="loading"
        :pagination="pagination"
        :row-key="(row) => row.id"
        :row-props="rowProps"
        remote
        :bordered="false"
        :single-line="true"
        :scroll-x="960"
        size="small"
        @update:page="onPage"
      />
      <div v-if="!loading && !rows.length" class="ad-empty-note">没有符合条件的文件</div>
    </div>

    <n-drawer :show="drawerOpen" :width="560" placement="right" @update:show="(v) => { if (!v) closeDrawer() }">
      <n-drawer-content :title="detail.fileName || '文件详情'" closable :native-scrollbar="false">
        <template v-if="drawerRow">
          <div class="ad-res-head">
            <div class="ad-res-head-meta">
              <span class="ad-tag plain mono">#{{ detail.id }}</span>
              <span class="ad-tag plain">{{ versionText(detail.versionName) }} · {{ resourceText(detail.resourceLabel) }}</span>
              <span class="ad-tag" :class="detail.resourceStatus === 'ok' ? 'ok' : 'warn'">
                {{ statusText(detail.resourceStatus) }}
              </span>
              <span v-if="detail.segmented" class="ad-tag plain">CD 分段</span>
            </div>
            <div class="ad-res-head-actions">
              <a class="ad-btn tiny" :href="`#/item/${detail.movieId}`" target="_blank" rel="noopener">
                <AppIcon name="external" size="sm" /> 媒体中心详情
              </a>
            </div>
          </div>

          <div v-if="drawerLoading" class="ad-drawer-loading">
            <n-spin size="small" />
            <span>正在加载文件详情…</span>
          </div>

          <div v-else-if="drawerError" class="ad-error-block compact">
            <AppIcon name="alert" size="lg" />
            <div><strong>详情加载失败</strong><p>{{ drawerError }}</p></div>
            <button class="ad-btn" type="button" @click="openFile(drawerRow)">重试</button>
          </div>

          <template v-else>
            <div v-if="detail.anomalyReason" class="ad-res-anomaly">
              <AppIcon name="alert" size="sm" /> {{ detail.anomalyReason }}
            </div>
            <dl class="ad-kv-grid ad-detail-kv">
              <div v-for="[k, v] in detailRows" :key="k" class="ad-kv" :class="{ wide: k === '完整路径' || k === '相对路径' || k === '文件名' }">
                <dt>{{ k }}</dt>
                <dd class="mono">{{ v }}</dd>
              </div>
            </dl>
            <div class="ad-panel ad-mt">
              <div class="ad-panel-head">
                <h2><AppIcon name="film" size="sm" /> 所属影片</h2>
              </div>
              <dl class="ad-kv-grid">
                <div class="ad-kv">
                  <dt>影片</dt>
                  <dd>
                    <a class="ad-link" :href="`#/item/${detail.movieId}`" target="_blank" rel="noopener">
                      {{ detail.movieTitle || `影片 #${detail.movieId}` }}
                    </a>
                  </dd>
                </div>
                <div class="ad-kv"><dt>番号</dt><dd class="mono">{{ detail.code || '—' }}</dd></div>
                <div class="ad-kv"><dt>媒体库</dt><dd>{{ detail.libraryName || '—' }}</dd></div>
              </dl>
              <div class="ad-panel-foot">
                文件路径来自扫描索引，STRM 文件本身不包含媒体内容；同影片的其他版本与资源可在
                <router-link class="ad-link" to="/admin/resources">媒体资源</router-link> 中查看。
              </div>
            </div>
          </template>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>
