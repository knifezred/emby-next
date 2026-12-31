<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { api, movieQuery } from '@/api/client'
import { toastError } from '@/stores/toast'
import { fmtBytes, fmtNum, fmtTime } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const loading = ref(true)
const loadError = ref('')
const data = ref(null)
const limit = ref(20)
const tab = ref('code')
const filter = ref('')

const limitOptions = [20, 50, 100]
const tabs = [
  { key: 'code', label: '番号重复' },
  { key: 'title', label: '标题 + 年份重复' },
  { key: 'file', label: '同文件名 + 大小' },
]

const sections = computed(() => ({
  code: (data.value && data.value.code) || { totalGroups: 0, groups: [] },
  title: (data.value && data.value.title) || { totalGroups: 0, groups: [] },
  file: (data.value && data.value.file) || { totalGroups: 0, groups: [] },
}))
const current = computed(() => sections.value[tab.value] || { totalGroups: 0, groups: [] })

const grouped = computed(() => {
  const list = current.value.groups || []
  const q = filter.value.trim().toLowerCase()
  if (!q) return list
  return list.filter((g) => {
    if (String(g.key || '').toLowerCase().includes(q)) return true
    return (g.items || []).some((it) => {
      const fields = [it.title, it.code, it.fileName, it.relativePath, it.libraryName, it.version, it.resource]
      return fields.some((v) => String(v || '').toLowerCase().includes(q))
    })
  })
})

const hiddenGroups = computed(() => Math.max(0, (current.value.totalGroups || 0) - (current.value.groups || []).length))

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    data.value = await api(`/EmbyNext/Admin/Duplicates?${movieQuery({ Limit: limit.value })}`)
  } catch (err) {
    if (err && !err.handled) toastError(err)
    loadError.value = (err && err.message) || '加载失败'
    data.value = null
  } finally {
    loading.value = false
  }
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

watch(limit, load)
watch(tab, () => { filter.value = '' })

onMounted(load)
</script>

<template>
  <div class="ad-page">
    <header class="ad-page-head">
      <div>
        <h1>重复文件管理</h1>
        <p>基于索引元数据检测重复番号、重复标题与同文件名同大小的跨资源文件，仅供人工核对</p>
      </div>
      <div class="ad-head-actions">
        <button class="ad-btn" type="button" :disabled="loading" @click="load">
          <AppIcon name="activity" size="sm" /> 重新检测
        </button>
      </div>
    </header>

    <div class="ad-toolbar">
      <div class="ad-tabs ad-tabs-inline" role="tablist">
        <button
          v-for="t in tabs"
          :key="t.key"
          class="ad-tab"
          :class="{ active: tab === t.key }"
          type="button"
          role="tab"
          :aria-selected="tab === t.key"
          @click="tab = t.key"
        >
          {{ t.label }}
          <span class="ad-tab-count">{{ fmtNum(sections[t.key].totalGroups) }}</span>
        </button>
      </div>
      <span class="ad-toolbar-spacer" />
      <label class="ad-inline-field">
        <span>每类显示分组</span>
        <select v-model.number="limit" class="ad-native-select" aria-label="每类显示分组上限">
          <option v-for="n in limitOptions" :key="n" :value="n">{{ n }} 组</option>
        </select>
      </label>
      <input
        v-model="filter"
        type="search"
        class="ad-native-input"
        placeholder="在当前分类内过滤…"
        aria-label="过滤重复分组"
      />
    </div>

    <div v-if="loadError" class="ad-error-block">
      <AppIcon name="alert" size="lg" />
      <div><strong>检测失败</strong><p>{{ loadError }}</p></div>
      <button class="ad-btn" type="button" @click="load">重试</button>
    </div>

    <div v-else-if="loading && !data" class="ad-panel ad-loading-panel">
      <span class="spinner" /> 正在检测重复项…
    </div>

    <template v-else-if="data">
      <div class="ad-note">
        <AppIcon name="info" size="sm" />
        <span>
          检测时间 {{ fmtTime(data.generatedAt) }} · 每类最多返回 {{ data.limit }} 个分组
          <template v-if="hiddenGroups > 0"> · 另有 {{ fmtNum(hiddenGroups) }} 组未展示，可调大显示上限</template>
          · 检测不读取 STRM 正文，文件分组按同文件名 + 同大小且分属不同资源判定
        </span>
      </div>

      <div v-if="!grouped.length" class="ad-panel ad-empty-panel">
        <div class="ad-empty-icon"><AppIcon name="layers" size="lg" /></div>
        <div class="ad-empty-title">
          {{ filter ? '没有匹配当前过滤条件的分组' : '该分类下未发现重复项' }}
        </div>
        <div class="ad-empty-desc">
          {{ tab === 'code' ? '所有影片的番号均唯一。' : tab === 'title' ? '没有标题与年份都相同的影片。' : '没有同名同大小且分属不同资源的文件。' }}
        </div>
      </div>

      <div v-else class="ad-dup-list">
        <article v-for="g in grouped" :key="g.key" class="ad-dup-group">
          <header class="ad-dup-head">
            <div class="ad-dup-key">
              <span class="mono ad-dup-key-text">{{ g.key }}</span>
              <span class="ad-tag warn">{{ g.count }} 条记录</span>
              <span v-if="g.year" class="ad-tag plain">{{ g.year }}</span>
            </div>
            <span class="ad-dim">共 {{ g.items ? g.items.length : 0 }} 条明细</span>
          </header>

          <div v-if="tab !== 'file'" class="ad-table-wrap">
            <table class="ad-table">
              <thead>
                <tr><th>影片</th><th>番号</th><th>年份</th><th>媒体库</th><th>目录</th></tr>
              </thead>
              <tbody>
                <tr v-for="it in g.items" :key="it.movieId">
                  <td>
                    <a class="ad-link ad-cell-strong" :href="`#/item/${it.movieId}`" target="_blank" rel="noopener">
                      {{ it.title || `影片 #${it.movieId}` }}
                    </a>
                    <span class="ad-dim mono"> · #{{ it.movieId }}</span>
                  </td>
                  <td class="mono">{{ it.code || '—' }}</td>
                  <td class="mono">{{ it.year || '—' }}</td>
                  <td>{{ it.libraryName || '—' }}</td>
                  <td class="mono ad-wrap">{{ it.path || '—' }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-else class="ad-table-wrap">
            <table class="ad-table">
              <thead>
                <tr><th>文件</th><th>影片</th><th>版本 / 资源</th><th>状态</th><th>大小</th><th>路径</th></tr>
              </thead>
              <tbody>
                <tr v-for="it in g.items" :key="it.fileId">
                  <td>
                    <span v-if="it.segment" class="ad-tag plain tiny">CD{{ it.segment }}</span>
                    <span class="ad-cell-strong">{{ it.fileName }}</span>
                  </td>
                  <td>
                    <a class="ad-link" :href="`#/item/${it.movieId}`" target="_blank" rel="noopener">
                      {{ it.title || `影片 #${it.movieId}` }}
                    </a>
                    <span v-if="it.code" class="ad-dim mono"> · {{ it.code }}</span>
                  </td>
                  <td>{{ versionText(it.version) }} <span class="ad-dim mono">{{ resourceText(it.resource) }}</span></td>
                  <td>
                    <span class="ad-tag" :class="it.resourceStatus === 'ok' ? 'ok' : 'warn'">
                      {{ statusText(it.resourceStatus) }}
                    </span>
                  </td>
                  <td class="mono">{{ fmtBytes(it.sizeBytes) }}</td>
                  <td class="mono ad-wrap">{{ it.path || it.relativePath || '—' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </article>
      </div>
    </template>
  </div>
</template>
