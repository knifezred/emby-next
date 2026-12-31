<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NInput, NPagination } from 'naive-ui'
import { api, movieQuery } from '@/api/client'
import { toastError } from '@/stores/toast'
import { fmtBytes, fmtNum } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const tail = ref(300)
const level = ref('')
const query = ref('')
const auto = ref(false)
const data = ref(null)
const loading = ref(false)
const loadError = ref('')

const tailOptions = [100, 300, 500, 1000, 2000]
const levelOptions = [
  { label: '全部级别', value: '' },
  { label: 'DEBUG', value: 'debug' },
  { label: 'INFO', value: 'info' },
  { label: 'WARN', value: 'warn' },
  { label: 'ERROR', value: 'error' },
]

let loadSeq = 0
let debounceTimer = null
let autoTimer = null

const lines = computed(() => (data.value && data.value.lines) || [])
const logPage = ref(1)
const pageSize = 100
const logStart = computed(() => (logPage.value - 1) * pageSize)
const visibleLines = computed(() => lines.value.slice(logStart.value, logStart.value + pageSize))
const hasFilter = computed(() => !!(level.value || query.value.trim()))

function lineLevel(line) {
  const m = /level=(DEBUG|INFO|WARN|ERROR)/i.exec(line)
  return m ? m[1].toLowerCase() : 'info'
}

async function load() {
  const mySeq = ++loadSeq
  loading.value = true
  loadError.value = ''
  try {
    const qs = movieQuery({
      tail: tail.value,
      level: level.value,
      q: query.value.trim(),
    })
    const res = await api(`/EmbyNext/Admin/Logs?${qs}`)
    if (mySeq !== loadSeq) return
    const lastPage = Math.max(1, Math.ceil(lines.value.length / pageSize))
    const follow = logPage.value === lastPage
    data.value = res
    const count = Math.max(1, Math.ceil(lines.value.length / pageSize))
    logPage.value = follow ? count : Math.min(count, logPage.value)
  } catch (err) {
    if (mySeq !== loadSeq) return
    if (err && !err.handled) toastError(err)
    loadError.value = (err && err.message) || '加载失败'
  } finally {
    if (mySeq === loadSeq) loading.value = false
  }
}

watch([tail, level], load)
watch(query, () => {
  clearTimeout(debounceTimer)
  debounceTimer = setTimeout(load, 300)
})
watch(auto, (on) => {
  clearInterval(autoTimer)
  autoTimer = null
  if (on) {
    load()
    autoTimer = setInterval(() => {
      if (!document.hidden && !loading.value) load()
    }, 5000)
  }
})

onMounted(load)
onBeforeUnmount(() => {
  clearTimeout(debounceTimer)
  clearInterval(autoTimer)
  loadSeq++
})
</script>

<template>
  <div class="ad-page">
    <header class="ad-page-head">
      <div>
        <h1>日志</h1>
        <p>查看服务运行与扫描日志尾部（只读末尾 2 MiB，支持级别与关键词过滤）</p>
      </div>
      <div class="ad-head-actions">
        <label class="ad-check">
          <input v-model="auto" type="checkbox" />
          <span>每 5 秒自动刷新</span>
        </label>
        <button class="ad-btn" type="button" :disabled="loading" @click="load">
          <AppIcon name="activity" size="sm" /> 刷新
        </button>
      </div>
    </header>

    <div class="ad-toolbar">
      <select v-model.number="tail" class="ad-native-select" aria-label="显示行数">
        <option v-for="n in tailOptions" :key="n" :value="n">最后 {{ n }} 行</option>
      </select>
      <select v-model="level" class="ad-native-select" aria-label="按日志级别筛选">
        <option v-for="opt in levelOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
      </select>
      <n-input
        v-model:value="query"
        clearable
        size="small"
        placeholder="关键词过滤（如 scan / error）"
        class="ad-search-input"
        aria-label="日志关键词过滤"
      >
        <template #prefix><AppIcon name="search" size="sm" /></template>
      </n-input>
      <span class="ad-toolbar-spacer" />
      <span class="ad-result-meta">
        <template v-if="loading && !data"><span class="spinner" /> 加载中…</template>
        <template v-else-if="data">
          匹配 {{ fmtNum(data.matched) }} 行 · 显示 {{ fmtNum(lines.length) }} 行
          <template v-if="hasFilter">（过滤条件生效）</template>
        </template>
      </span>
    </div>

    <div v-if="loadError" class="ad-error-block">
      <AppIcon name="alert" size="lg" />
      <div><strong>日志加载失败</strong><p>{{ loadError }}</p></div>
      <button class="ad-btn" type="button" @click="load">重试</button>
    </div>

    <template v-else-if="data">
      <div class="ad-note">
        <AppIcon name="info" size="sm" />
        <span>
          日志文件 <code class="mono">{{ data.path || '—' }}</code> · 大小 {{ fmtBytes(data.sizeBytes) }} · 已读取 {{ fmtBytes(data.scannedBytes) }}
          <template v-if="data.truncated"> · 文件超过 2 MiB，仅读取末尾部分</template>
        </span>
      </div>

      <section class="ad-panel ad-log-panel">
        <div class="ad-panel-head">
          <h2><AppIcon name="terminal" size="sm" /> 日志输出</h2>
          <span class="ad-dim">按时间正序 · 最新在底部</span>
        </div>

        <div v-if="loading && !lines.length" class="ad-drawer-loading">
          <span class="spinner" /> 正在读取日志…
        </div>

        <div v-else-if="!lines.length" class="ad-empty-panel compact">
          <div class="ad-empty-icon"><AppIcon name="terminal" size="lg" /></div>
          <div class="ad-empty-title">{{ hasFilter ? '没有匹配的日志行' : '暂无日志记录' }}</div>
          <div class="ad-empty-desc">{{ hasFilter ? '尝试调整级别或关键词。' : '日志文件为空或尚未生成。' }}</div>
        </div>

        <div v-else class="ad-log-list" role="log" aria-live="off">
          <div v-for="(line, idx) in visibleLines" :key="idx" class="ad-log-line" :class="'lv-' + lineLevel(line)">
            <span class="ad-log-no mono">{{ logStart + idx + 1 }}</span>
            <span class="ad-log-text mono">{{ line }}</span>
          </div>
        </div>
        <n-pagination v-if="lines.length > pageSize" v-model:page="logPage" :page-size="pageSize"
          :item-count="lines.length" :page-slot="5" size="small" />
      </section>
    </template>
  </div>
</template>
