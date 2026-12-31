<script setup>
import { computed, h, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { NDataTable, NDrawer, NDrawerContent, NInput, NSelect, NSpin } from 'naive-ui'
import { api, imageURL, movieQuery } from '@/api/client'
import { toastError } from '@/stores/toast'
import { fmtBytes, fmtTime } from '@/utils/format'
import { pager, versionLabel, resourceLabel, resourceStatusLabel } from '@/utils/labels'
import AppIcon from '@/components/common/AppIcon.vue'

const route = useRoute()
const PAGE_SIZE = 50

const search = ref(String(route.query.q || ''))
const sortBy = ref('dateCreated')
const order = ref('Descending')
const page = ref(1)
const total = ref(0)
const rows = ref([])
const loading = ref(false)
const loadError = ref('')

const sortOptions = [
  { label: '按入库时间', value: 'dateCreated' },
  { label: '按标题', value: 'title' },
  { label: '按番号', value: 'code' },
  { label: '按年份', value: 'year' },
  { label: '按评分', value: 'rating' },
  { label: '按资源数', value: 'resources' },
  { label: '按文件数', value: 'files' },
  { label: '按异常数', value: 'anomalies' },
]

let loadSeq = 0
let debounceTimer = null
let drawerSeq = 0

const pagination = computed(() => pager(page.value, PAGE_SIZE, total.value))
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / PAGE_SIZE)))

async function load() {
  const mySeq = ++loadSeq
  loading.value = true
  loadError.value = ''
  try {
    const qs = movieQuery({
      StartIndex: (page.value - 1) * PAGE_SIZE,
      Limit: PAGE_SIZE,
      SortBy: sortBy.value,
      SortOrder: order.value,
      Q: search.value.trim(),
    })
    const res = await api(`/EmbyNext/Admin/Resources?${qs}`)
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

watch(() => route.query.q, (value) => {
  const next = String(value || '')
  if (next !== search.value) search.value = next
})

function onPage(p) {
  if (p === page.value) return
  page.value = p
  load()
}

function onSortChange(value) {
  sortBy.value = value
  page.value = 1
  load()
}

function toggleOrder() {
  order.value = order.value === 'Ascending' ? 'Descending' : 'Ascending'
  page.value = 1
  load()
}

/* Resource drawer */
const drawerOpen = ref(false)
const drawerRow = ref(null)
const drawerLoading = ref(false)
const drawerError = ref('')
const resData = ref(null)

const drawerTitle = computed(() => (drawerRow.value && drawerRow.value.title) || '资源详情')
const versions = computed(() => (resData.value && resData.value.versions) || [])
const resourceCount = computed(() => versions.value.reduce((n, v) => n + ((v.resources && v.resources.length) || 0), 0))
const fileCount = computed(() => versions.value.reduce((n, v) => n + (v.resources || []).reduce((m, r) => m + ((r.files && r.files.length) || 0), 0), 0))
const drawerMeta = computed(() => {
  const row = drawerRow.value
  if (!row) return []
  const out = []
  if (row.year) out.push(String(row.year))
  if (row.rating) out.push(`★ ${Number(row.rating).toFixed(1)}`)
  if (row.code) out.push(row.code)
  if (row.libraryName) out.push(row.libraryName)
  return out
})

async function openResource(row) {
  const mySeq = ++drawerSeq
  drawerRow.value = row
  drawerOpen.value = true
  drawerLoading.value = true
  drawerError.value = ''
  resData.value = null
  try {
    const data = await api(`/EmbyNext/Items/${encodeURIComponent(row.id)}/Resources`)
    if (mySeq !== drawerSeq) return
    resData.value = data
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
    title: '海报',
    key: 'poster',
    width: 64,
    render: (row) => h('div', { class: 'ad-thumb-wrap' }, [
      row.hasPoster
        ? h('img', { class: 'ad-thumb', src: imageURL(row.id, 'Primary', 96), loading: 'lazy', alt: '' })
        : h('span', { class: 'ad-thumb-ph' }, [h(AppIcon, { name: 'film', size: 'sm' })]),
    ]),
  },
  {
    title: '影片',
    key: 'title',
    minWidth: 240,
    render: (row) => h('div', { class: 'ad-cell-title' }, [
      h('div', { class: 'ad-cell-title-main' }, [
        h('span', { class: 'ad-cell-strong' }, row.title || `影片 #${row.id}`),
        row.hasPoster ? null : h('span', { class: 'ad-tag warn tiny' }, '缺海报'),
        row.hasNfo ? null : h('span', { class: 'ad-tag warn tiny' }, '缺 NFO'),
      ]),
      h('div', { class: 'ad-cell-sub' }, [
        h('span', { class: 'mono' }, `#${row.id}`),
        row.originalTitle ? h('span', null, row.originalTitle) : null,
      ]),
    ]),
  },
  {
    title: '番号',
    key: 'code',
    width: 120,
    render: (row) => h('span', { class: 'mono' }, row.code || '—'),
  },
  {
    title: '年份',
    key: 'year',
    width: 72,
    render: (row) => h('span', { class: 'mono' }, row.year || '—'),
  },
  {
    title: '评分',
    key: 'rating',
    width: 76,
    render: (row) => h('span', { class: 'mono' }, row.rating ? Number(row.rating).toFixed(1) : '—'),
  },
  {
    title: '版本 / 资源',
    key: 'resources',
    width: 106,
    render: (row) => h('span', { class: 'mono', title: `分段资源 ${row.segmentedResources || 0}` }, `${row.versions} / ${row.resources}`),
  },
  {
    title: '文件',
    key: 'files',
    width: 118,
    render: (row) => h('div', { class: 'ad-cell-title' }, [
      h('span', { class: 'mono' }, String(row.files)),
      h('span', { class: 'ad-cell-sub mono' }, fmtBytes(row.fileBytes)),
    ]),
  },
  {
    title: '异常',
    key: 'anomalies',
    width: 76,
    render: (row) => (row.anomalies > 0 ? h('span', { class: 'ad-tag warn' }, row.anomalies) : h('span', { class: 'ad-dim' }, '—')),
  },
  {
    title: '媒体库',
    key: 'libraryName',
    width: 110,
    render: (row) => row.libraryName || '—',
  },
  {
    title: '入库时间',
    key: 'createdAt',
    width: 154,
    render: (row) => h('span', { class: 'mono ad-dim' }, fmtTime(row.createdAt) || '—'),
  },
  {
    title: '操作',
    key: 'actions',
    width: 130,
    render: (row) => h('div', { class: 'ad-row-actions' }, [
      h('button', { class: 'ad-btn tiny primary', type: 'button', onClick: stop(() => openResource(row)) }, '资源'),
      h('a', {
        class: 'ad-btn tiny',
        href: `#/item/${row.id}`,
        target: '_blank',
        rel: 'noopener',
        onClick: (e) => e.stopPropagation(),
      }, '详情'),
    ]),
  },
])

const rowProps = (row) => ({
  style: 'cursor: pointer;',
  onClick: () => openResource(row),
})

onMounted(load)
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
        <h1>媒体资源</h1>
        <p>影片维度的资源浏览：点击任意行打开版本 / 资源 / 文件清单</p>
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
        placeholder="搜索标题 / 番号 / 演员"
        class="ad-search-input"
        aria-label="搜索媒体资源"
      >
        <template #prefix><AppIcon name="search" size="sm" /></template>
      </n-input>
      <n-select
        :value="sortBy"
        :options="sortOptions"
        size="small"
        class="ad-sort-select"
        aria-label="排序字段"
        @update:value="onSortChange"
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
      <span class="ad-toolbar-spacer" />
      <span class="ad-result-meta">
        <template v-if="loading && !rows.length"><span class="spinner" /> 加载中…</template>
        <template v-else>共 {{ total.toLocaleString('zh-CN') }} 部 · 第 {{ page }} / {{ totalPages }} 页</template>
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
        :scroll-x="1120"
        size="small"
        @update:page="onPage"
      />
      <div class="ad-panel-foot">
        资源总表来自后台资源索引接口，展示版本 / 资源 / 文件 / 缺海报 / 缺 NFO 与异常计数；点击行可查看完整资源清单。
      </div>
    </div>

    <n-drawer :show="drawerOpen" :width="560" placement="right" @update:show="(v) => { if (!v) closeDrawer() }">
      <n-drawer-content :title="drawerTitle" closable :native-scrollbar="false">
        <template v-if="drawerRow">
          <div class="ad-res-head">
            <div class="ad-res-head-meta">
              <span v-for="(m, i) in drawerMeta" :key="i" class="ad-tag plain">{{ m }}</span>
            </div>
            <div class="ad-res-head-actions">
              <a class="ad-btn tiny" :href="`#/item/${drawerRow.id}`" target="_blank" rel="noopener">
                <AppIcon name="external" size="sm" /> 媒体中心详情
              </a>
            </div>
          </div>

          <div v-if="drawerLoading" class="ad-drawer-loading">
            <n-spin size="small" />
            <span>正在加载资源清单…</span>
          </div>

          <div v-else-if="drawerError" class="ad-error-block compact">
            <AppIcon name="alert" size="lg" />
            <div><strong>资源加载失败</strong><p>{{ drawerError }}</p></div>
            <button class="ad-btn" type="button" @click="openResource(drawerRow)">重试</button>
          </div>

          <template v-else-if="resData">
            <div class="ad-res-summary">
              <div class="ad-res-summary-item"><span class="num">{{ versions.length }}</span><span class="lbl">版本</span></div>
              <div class="ad-res-summary-item"><span class="num">{{ resourceCount }}</span><span class="lbl">资源</span></div>
              <div class="ad-res-summary-item"><span class="num">{{ fileCount }}</span><span class="lbl">文件</span></div>
              <div class="ad-res-summary-item"><span class="num">{{ (resData.images && resData.images.backdrops) || 0 }}</span><span class="lbl">剧照</span></div>
            </div>

            <div v-if="versions.length" class="ad-res-versions">
              <section v-for="v in versions" :key="v.id" class="ad-res-version">
                <header class="ad-res-version-head">
                  <span class="ad-res-version-name">{{ versionLabel(v.name) }}</span>
                  <span class="ad-dim">{{ (v.resources || []).length }} 份资源</span>
                </header>
                <article v-for="r in v.resources" :key="r.id" class="ad-res-card">
                  <div class="ad-res-card-head">
                    <span class="mono ad-res-label">{{ resourceLabel(r.label) }}</span>
                    <span v-if="r.segmented" class="ad-tag plain">CD 分段 {{ (r.files || []).length }} 段</span>
                    <span v-else class="ad-tag plain">完整资源</span>
                    <span v-if="r.status && r.status !== 'ok'" class="ad-tag warn">{{ resourceStatusLabel(r.status) }}</span>
                  </div>
                  <div v-if="r.anomalyReason" class="ad-res-anomaly">
                    <AppIcon name="alert" size="sm" /> {{ r.anomalyReason }}
                  </div>
                  <div class="ad-res-files">
                    <div v-for="f in r.files" :key="f.id" class="ad-res-file">
                      <span v-if="f.segment" class="ad-seg">CD{{ f.segment }}</span>
                      <span class="ad-res-file-name">{{ f.fileName }}</span>
                      <span class="ad-res-file-path mono" :title="f.relativePath">{{ f.relativePath }}</span>
                    </div>
                    <div v-if="!(r.files || []).length" class="ad-dim ad-res-nofile">没有文件记录</div>
                  </div>
                </article>
              </section>
            </div>
            <div v-else class="ad-empty-note">该影片暂无版本与资源记录</div>
          </template>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>
