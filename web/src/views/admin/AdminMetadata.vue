<script setup>
import { computed, h, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { NDataTable, NDrawer, NDrawerContent, NInput, NInputNumber, NModal, NSelect, NSpin } from 'naive-ui'
import { api, movieQuery } from '@/api/client'
import { toast, toastError } from '@/stores/toast'
import { fmtNum, fmtTime } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const PAGE_SIZE = 50

const search = ref('')
const page = ref(1)
const total = ref(0)
const rows = ref([])
const loading = ref(false)
const loadError = ref('')

let loadSeq = 0
let debounceTimer = null
let metaSeq = 0

const pagination = computed(() => ({
  page: page.value,
  pageSize: PAGE_SIZE,
  itemCount: total.value,
  showSizePicker: false,
  pageSlot: 7,
}))
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / PAGE_SIZE)))

async function load() {
  const mySeq = ++loadSeq
  loading.value = true
  loadError.value = ''
  try {
    const qs = movieQuery({
      Q: search.value.trim(),
      SortBy: 'title',
      SortOrder: 'Ascending',
      StartIndex: (page.value - 1) * PAGE_SIZE,
      Limit: PAGE_SIZE,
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

function onPage(p) {
  if (p === page.value) return
  page.value = p
  load()
}

/* Editor drawer */
const drawerOpen = ref(false)
const targetId = ref(0)
const meta = ref(null)
const metaLoading = ref(false)
const metaError = ref('')
const saving = ref(false)
const writeOpen = ref(false)
const writing = ref(false)
const writeRescan = ref(true)

const form = reactive({
  title: '',
  originalTitle: '',
  sortTitle: '',
  overview: '',
  year: null,
  premiered: '',
  runtimeMinutes: null,
  rating: null,
  officialRating: '',
  studio: '',
  genresText: '',
  tagsText: '',
  people: [],
})

const personTypeOptions = [
  { label: '演员', value: 'Actor' },
  { label: '导演', value: 'Director' },
  { label: '编剧', value: 'Writer' },
]

function splitList(text) {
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

function normalizePeople(list) {
  return (list || [])
    .map((p) => ({
      name: String((p && p.name) || '').trim(),
      role: String((p && p.role) || '').trim(),
      type: String((p && p.type) || 'Actor').trim() || 'Actor',
    }))
    .filter((p) => p.name)
}

function fillForm(md) {
  form.title = md.title || ''
  form.originalTitle = md.originalTitle || ''
  form.sortTitle = md.sortTitle || ''
  form.overview = md.overview || ''
  form.year = md.year == null ? null : Number(md.year)
  form.premiered = md.premiered || ''
  form.runtimeMinutes = md.runtimeMinutes == null ? null : Number(md.runtimeMinutes)
  form.rating = md.rating == null ? null : Number(md.rating)
  form.officialRating = md.officialRating || ''
  form.studio = md.studio || ''
  form.genresText = (md.genres || []).join('，')
  form.tagsText = (md.tags || []).join('，')
  form.people = (md.people || []).map((p) => ({
    name: p.name || '',
    role: p.role || '',
    type: p.type || 'Actor',
  }))
}

async function openEditor(row) {
  const mySeq = ++metaSeq
  targetId.value = row.id
  drawerOpen.value = true
  metaLoading.value = true
  metaError.value = ''
  meta.value = null
  try {
    const data = await api(`/EmbyNext/Admin/Metadata/${encodeURIComponent(row.id)}`)
    if (mySeq !== metaSeq) return
    meta.value = data
    fillForm(data)
  } catch (err) {
    if (mySeq !== metaSeq) return
    if (err && !err.handled) toastError(err)
    metaError.value = (err && err.message) || '加载失败'
  } finally {
    if (mySeq === metaSeq) metaLoading.value = false
  }
}

function closeDrawer() {
  if (saving.value || writing.value) return
  drawerOpen.value = false
  metaSeq++
  metaLoading.value = false
  writeOpen.value = false
}

function addPerson() {
  form.people.push({ name: '', role: '', type: 'Actor' })
}

function removePerson(idx) {
  form.people.splice(idx, 1)
}

function buildPatch() {
  const md = meta.value
  if (!md) return null
  const patch = {}

  const title = form.title.trim()
  if (!title) return { error: '标题不能为空' }
  if (title.length > 300) return { error: '标题不能超过 300 个字符' }
  if (title !== (md.title || '')) patch.title = title

  const originalTitle = form.originalTitle.trim()
  if (originalTitle.length > 300) return { error: '原标题不能超过 300 个字符' }
  if (originalTitle !== (md.originalTitle || '')) patch.originalTitle = originalTitle

  const sortTitle = form.sortTitle.trim()
  if (sortTitle.length > 300) return { error: '排序标题不能超过 300 个字符' }
  if (sortTitle !== (md.sortTitle || '')) patch.sortTitle = sortTitle

  const overview = form.overview.trim()
  if (overview.length > 20000) return { error: '简介不能超过 20000 个字符' }
  if (overview !== (md.overview || '')) patch.overview = overview

  const year = form.year == null || form.year === '' ? 0 : Math.trunc(Number(form.year))
  if (!Number.isFinite(year) || (year !== 0 && (year < 1800 || year > 2200))) return { error: '年份需为 1800–2200，留空表示清除' }
  if (year !== Number(md.year || 0)) patch.year = year

  const premiered = form.premiered.trim()
  if (premiered && !/^\d{4}-\d{2}-\d{2}$/.test(premiered)) return { error: '发行日期格式应为 YYYY-MM-DD' }
  if (premiered !== (md.premiered || '')) patch.premiered = premiered

  const runtime = form.runtimeMinutes == null || form.runtimeMinutes === '' ? 0 : Math.trunc(Number(form.runtimeMinutes))
  if (!Number.isFinite(runtime) || runtime < 0 || runtime > 100000) return { error: '时长需为 0–100000 分钟' }
  if (runtime !== Number(md.runtimeMinutes || 0)) patch.runtimeMinutes = runtime

  const rating = form.rating == null || form.rating === '' ? 0 : Number(form.rating)
  if (!Number.isFinite(rating) || rating < 0 || rating > 10) return { error: '评分需为 0–10，留空表示清除' }
  if (rating !== Number(md.rating || 0)) patch.rating = rating

  const officialRating = form.officialRating.trim()
  if (officialRating.length > 300) return { error: '分级不能超过 300 个字符' }
  if (officialRating !== (md.officialRating || '')) patch.officialRating = officialRating

  const studio = form.studio.trim()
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

const dirty = computed(() => {
  if (!meta.value) return false
  // buildPatch performs validation without side effects; invalid input counts as dirty.
  const res = buildPatch()
  return !!res.error || Object.keys(res.patch).length > 0
})

async function save() {
  if (saving.value) return false
  const id = targetId.value
  if (!id || !meta.value) return false
  const { patch, error } = buildPatch()
  if (error) {
    toast(error, 'error')
    return false
  }
  if (!Object.keys(patch).length) {
    toast('没有需要保存的修改')
    return true
  }
  saving.value = true
  try {
    const data = await api(`/EmbyNext/Items/${encodeURIComponent(id)}`, { method: 'PATCH', body: patch })
    meta.value = data
    fillForm(data)
    toast('元数据已保存到数据库', 'success')
    load()
    return true
  } catch (err) {
    toastError(err)
    return false
  } finally {
    saving.value = false
  }
}

function askWriteNfo() {
  if (!meta.value) return
  writeRescan.value = true
  writeOpen.value = true
}

async function confirmWriteNfo() {
  if (writing.value || !meta.value) return
  const id = targetId.value
  const { patch, error } = buildPatch()
  if (error) {
    toast(error, 'error')
    return
  }
  writing.value = true
  try {
    if (Object.keys(patch).length) {
      const updated = await api(`/EmbyNext/Items/${encodeURIComponent(id)}`, { method: 'PATCH', body: patch })
      meta.value = updated
      fillForm(updated)
    }
    const res = await api('/EmbyNext/Admin/Metadata/WriteNFO', {
      method: 'POST',
      body: { movieId: id, rescan: writeRescan.value },
    })
    if (meta.value) meta.value.hasNfo = true
    const parts = [`已写入 ${res.path || 'movie.nfo'}（${res.bytes || 0} 字节）`]
    if (writeRescan.value) parts.push(res.rescanStarted ? '并已触发增量扫描' : '扫描器忙碌，未触发重扫')
    toast(parts.join('，'), 'success')
    writeOpen.value = false
    load()
  } catch (err) {
    toastError(err)
  } finally {
    writing.value = false
  }
}

const providerText = computed(() => {
  const ids = (meta.value && meta.value.providerIds) || {}
  const entries = Object.entries(ids)
  return entries.length ? entries.map(([k, v]) => `${k}:${v}`).join(' · ') : '—'
})

const columns = computed(() => [
  {
    title: '影片',
    key: 'title',
    minWidth: 280,
    render: (row) => h('div', { class: 'ad-cell-title' }, [
      h('div', { class: 'ad-cell-title-main' }, [
        h('span', { class: 'ad-cell-strong' }, row.title || `影片 #${row.id}`),
        row.hasPoster ? null : h('span', { class: 'ad-tag warn tiny' }, '缺海报'),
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
    width: 130,
    render: (row) => h('span', { class: 'mono' }, row.code || '—'),
  },
  {
    title: '年份',
    key: 'year',
    width: 76,
    render: (row) => h('span', { class: 'mono' }, row.year || '—'),
  },
  {
    title: '媒体库',
    key: 'libraryName',
    width: 130,
    render: (row) => row.libraryName || '—',
  },
  {
    title: 'NFO',
    key: 'hasNfo',
    width: 96,
    render: (row) => h('span', { class: ['ad-tag', row.hasNfo ? 'ok' : 'warn'] }, row.hasNfo ? '已导入' : '缺失'),
  },
  {
    title: '操作',
    key: 'actions',
    width: 118,
    render: (row) => h('div', { class: 'ad-row-actions' }, [
      h('button', { class: 'ad-btn tiny primary', type: 'button', onClick: stop(() => openEditor(row)) }, '编辑'),
    ]),
  },
])

function stop(fn) {
  return (e) => {
    e.stopPropagation()
    fn()
  }
}

const rowProps = (row) => ({
  style: 'cursor: pointer;',
  onClick: () => openEditor(row),
})

onMounted(load)
onBeforeUnmount(() => {
  clearTimeout(debounceTimer)
  loadSeq++
  metaSeq++
})
</script>

<template>
  <div class="ad-page">
    <header class="ad-page-head">
      <div>
        <h1>元数据维护</h1>
        <p>编辑影片标题、简介、分类与演职人员，可选择写回 movie.nfo 并触发增量重扫</p>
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
        aria-label="搜索待维护影片"
      >
        <template #prefix><AppIcon name="search" size="sm" /></template>
      </n-input>
      <span class="ad-toolbar-spacer" />
      <span class="ad-result-meta">
        <template v-if="loading && !rows.length"><span class="spinner" /> 加载中…</template>
        <template v-else>共 {{ fmtNum(total) }} 部 · 第 {{ page }} / {{ totalPages }} 页</template>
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
        :scroll-x="860"
        size="small"
        @update:page="onPage"
      />
      <div class="ad-panel-foot">
        元数据修改保存在数据库索引中；写回 movie.nfo 为覆盖式写入（仅包含索引建模字段），并会按设置触发增量重扫。
      </div>
    </div>

    <n-drawer :show="drawerOpen" :width="640" placement="right" @update:show="(v) => { if (!v) closeDrawer() }">
      <n-drawer-content :title="meta ? (meta.title || `影片 #${meta.id}`) : '编辑元数据'" closable :native-scrollbar="false">
        <div v-if="metaLoading" class="ad-drawer-loading">
          <n-spin size="small" />
          <span>正在加载元数据…</span>
        </div>

        <div v-else-if="metaError" class="ad-error-block compact">
          <AppIcon name="alert" size="lg" />
          <div><strong>元数据加载失败</strong><p>{{ metaError }}</p></div>
          <button class="ad-btn" type="button" @click="openEditor({ id: targetId })">重试</button>
        </div>

        <template v-else-if="meta">
          <div class="ad-res-head">
            <div class="ad-res-head-meta">
              <span class="ad-tag plain mono">#{{ meta.id }}</span>
              <span v-if="meta.code" class="ad-tag plain mono">{{ meta.code }}</span>
              <span v-if="meta.libraryName" class="ad-tag plain">{{ meta.libraryName }}</span>
              <span class="ad-tag" :class="meta.hasNfo ? 'ok' : 'warn'">{{ meta.hasNfo ? '已有 movie.nfo' : '缺少 movie.nfo' }}</span>
            </div>
            <div class="ad-res-head-actions">
              <a class="ad-btn tiny" :href="`#/item/${meta.id}`" target="_blank" rel="noopener">
                <AppIcon name="external" size="sm" /> 媒体中心详情
              </a>
            </div>
          </div>

          <dl class="ad-kv-grid ad-meta-summary">
            <div class="ad-kv wide"><dt>目录</dt><dd class="mono">{{ meta.dirPath || '—' }}</dd></div>
            <div class="ad-kv wide"><dt>NFO 路径</dt><dd class="mono">{{ meta.nfoPath || '—' }}</dd></div>
            <div class="ad-kv"><dt>外部 ID</dt><dd class="mono">{{ providerText }}</dd></div>
            <div class="ad-kv"><dt>最近更新</dt><dd class="mono">{{ fmtTime(meta.updatedAt) || '—' }}</dd></div>
          </dl>

          <section class="ad-panel ad-mt">
            <div class="ad-panel-head">
              <h2><AppIcon name="edit" size="sm" /> 基础信息</h2>
              <span v-if="dirty" class="ad-tag warn">有未保存的修改</span>
            </div>
            <div class="ad-form-grid">
              <label class="ad-field ad-span-2">
                <span>标题 *</span>
                <n-input v-model:value="form.title" size="small" maxlength="300" placeholder="影片标题" />
              </label>
              <label class="ad-field">
                <span>原标题</span>
                <n-input v-model:value="form.originalTitle" size="small" maxlength="300" placeholder="Original Title" />
              </label>
              <label class="ad-field">
                <span>排序标题</span>
                <n-input v-model:value="form.sortTitle" size="small" maxlength="300" placeholder="默认同步标题小写" />
              </label>
              <label class="ad-field">
                <span>年份</span>
                <n-input-number
                  v-model:value="form.year"
                  size="small"
                  :show-button="false"
                  :min="0"
                  :max="2200"
                  clearable
                  placeholder="如 2024（留空清除）"
                />
              </label>
              <label class="ad-field">
                <span>发行日期</span>
                <n-input v-model:value="form.premiered" size="small" placeholder="YYYY-MM-DD" />
              </label>
              <label class="ad-field">
                <span>时长（分钟）</span>
                <n-input-number
                  v-model:value="form.runtimeMinutes"
                  size="small"
                  :show-button="false"
                  :min="0"
                  :max="100000"
                  clearable
                  placeholder="留空清除"
                />
              </label>
              <label class="ad-field">
                <span>评分（0–10）</span>
                <n-input-number
                  v-model:value="form.rating"
                  size="small"
                  :show-button="false"
                  :min="0"
                  :max="10"
                  :step="0.1"
                  clearable
                  placeholder="留空清除"
                />
              </label>
              <label class="ad-field">
                <span>分级</span>
                <n-input v-model:value="form.officialRating" size="small" maxlength="300" placeholder="如 PG-13" />
              </label>
              <label class="ad-field">
                <span>片商 / 制作公司</span>
                <n-input v-model:value="form.studio" size="small" maxlength="300" />
              </label>
              <label class="ad-field ad-span-2">
                <span>简介</span>
                <n-input
                  v-model:value="form.overview"
                  type="textarea"
                  size="small"
                  :autosize="{ minRows: 4, maxRows: 10 }"
                  maxlength="20000"
                  placeholder="影片简介"
                />
              </label>
              <label class="ad-field">
                <span>类型</span>
                <n-input
                  v-model:value="form.genresText"
                  type="textarea"
                  size="small"
                  :autosize="{ minRows: 2, maxRows: 4 }"
                  placeholder="用中文或英文逗号分隔，如：剧情，爱情"
                />
              </label>
              <label class="ad-field">
                <span>标签</span>
                <n-input
                  v-model:value="form.tagsText"
                  type="textarea"
                  size="small"
                  :autosize="{ minRows: 2, maxRows: 4 }"
                  placeholder="用中文或英文逗号分隔，如：高清，中文字幕"
                />
              </label>
            </div>
          </section>

          <section class="ad-panel ad-mt">
            <div class="ad-panel-head">
              <h2><AppIcon name="users" size="sm" /> 演职人员</h2>
              <span class="ad-dim">{{ form.people.length }} 条</span>
            </div>
            <div class="ad-people-editor">
              <div v-for="(p, idx) in form.people" :key="idx" class="ad-people-row">
                <n-input v-model:value="p.name" size="small" placeholder="姓名" class="ad-people-name" />
                <n-input v-model:value="p.role" size="small" placeholder="角色 / 备注" class="ad-people-role" />
                <n-select
                  v-model:value="p.type"
                  :options="personTypeOptions"
                  size="small"
                  class="ad-people-type"
                  aria-label="人员类型"
                />
                <button class="ad-icon-btn danger" type="button" aria-label="移除该人员" @click="removePerson(idx)">
                  <AppIcon name="trash" size="sm" />
                </button>
              </div>
              <div v-if="!form.people.length" class="ad-empty-note">还没有演职人员记录</div>
              <button class="ad-btn tiny" type="button" @click="addPerson">
                <AppIcon name="plus" size="sm" /> 添加演职人员
              </button>
            </div>
            <div class="ad-panel-foot">
              替换演职人员时，同名同类型原有记录的外部 ID 会被保留；列表为整表替换，保存后会移除未出现在列表中的旧记录。
            </div>
          </section>
        </template>

        <template v-if="meta && !metaLoading && !metaError" #footer>
          <div class="ad-drawer-foot">
            <button class="ad-btn" type="button" :disabled="saving || writing" @click="closeDrawer">取消</button>
            <span class="ad-toolbar-spacer" />
            <button class="ad-btn" type="button" :disabled="saving || writing" @click="askWriteNfo">
              <AppIcon name="terminal" size="sm" /> 写入 movie.nfo
            </button>
            <button class="ad-btn primary" type="button" :disabled="saving || writing" @click="save">
              <span v-if="saving" class="spinner" />
              {{ saving ? '保存中…' : '保存修改' }}
            </button>
          </div>
        </template>
      </n-drawer-content>
    </n-drawer>

    <n-modal
      v-model:show="writeOpen"
      preset="card"
      title="写入 movie.nfo"
      :bordered="false"
      :mask-closable="!writing"
      :style="{ width: 'min(460px, calc(100vw - 32px))' }"
    >
      <div class="ad-modal-form">
        <p class="ad-modal-desc">
          将当前元数据{{ dirty ? '（包含尚未保存的修改，将先写入数据库）' : '' }}覆盖写入
          <code class="mono">{{ (meta && meta.nfoPath) || 'movie.nfo' }}</code>。
        </p>
        <div class="ad-banner info compact">
          <AppIcon name="alert" size="sm" />
          <span>写入为覆盖式：已有 NFO 中未被索引模型覆盖的字段不会保留；目录只读或不存在时会写入失败。</span>
        </div>
        <label class="ad-check">
          <input v-model="writeRescan" type="checkbox" />
          <span>写入后触发一次增量重扫（扫描器忙碌时不触发）</span>
        </label>
      </div>
      <template #footer>
        <div class="ad-modal-actions">
          <button class="ad-btn" type="button" :disabled="writing" @click="writeOpen = false">取消</button>
          <button class="ad-btn primary" type="button" :disabled="writing" @click="confirmWriteNfo">
            <span v-if="writing" class="spinner" />
            {{ writing ? '写入中…' : '确认写入' }}
          </button>
        </div>
      </template>
    </n-modal>
  </div>
</template>
