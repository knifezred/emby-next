<script setup>
import { h, onBeforeUnmount, onMounted, ref } from 'vue'
import { NDataTable } from 'naive-ui'
import { api } from '@/api/client'
import { toast, toastError } from '@/stores/toast'
import { fmtTime } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const loading = ref(true)
const loadError = ref('')
const runs = ref([])
const running = ref(false)
const starting = ref(false)
let pollTimer = null
let wasRunning = false
let disposed = false
let request

function runDuration(run) {
  if (!run || !run.startedAt) return '—'
  const start = new Date(run.startedAt).getTime()
  const end = run.finishedAt ? new Date(run.finishedAt).getTime() : NaN
  if (!Number.isFinite(start) || !Number.isFinite(end)) return run.status === 'running' ? '进行中' : '—'
  const sec = Math.max(0, Math.round((end - start) / 1000))
  if (sec < 60) return `${sec} 秒`
  return `${Math.floor(sec / 60)} 分 ${sec % 60} 秒`
}

const columns = [
  { title: '#', key: 'id', width: 58, render: (row) => h('span', { class: 'mono' }, row.id) },
  { title: '媒体库', key: 'libraryName', width: 140, render: (row) => row.libraryName || '—' },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (row) => h('span', {
      class: ['ad-tag', row.status === 'completed' ? 'ok' : (row.status === 'aborted' ? 'warn' : 'bad')],
    }, row.status),
  },
  { title: '开始时间', key: 'startedAt', width: 156, render: (row) => h('span', { class: 'mono' }, fmtTime(row.startedAt)) },
  { title: '耗时', key: 'duration', width: 96, render: (row) => runDuration(row) },
  { title: '新增', key: 'moviesAdded', width: 72, render: (row) => h('span', { class: 'mono' }, row.moviesAdded) },
  { title: '更新', key: 'moviesUpdated', width: 72, render: (row) => h('span', { class: 'mono' }, row.moviesUpdated) },
  { title: '移除', key: 'moviesRemoved', width: 72, render: (row) => h('span', { class: 'mono' }, row.moviesRemoved) },
  {
    title: '目录（总 / 跳过）',
    key: 'dirs',
    width: 136,
    render: (row) => h('span', { class: 'mono' }, `${row.dirsSeen} / ${row.dirsSkipped}`),
  },
  { title: '文件', key: 'filesSeen', width: 78, render: (row) => h('span', { class: 'mono' }, row.filesSeen) },
  { title: '资源', key: 'resourcesSeen', width: 78, render: (row) => h('span', { class: 'mono' }, row.resourcesSeen) },
  {
    title: '异常',
    key: 'segmentedAnomalies',
    width: 70,
    render: (row) => h('span', { class: ['mono', row.segmentedAnomalies > 0 ? 'ad-text-warn' : ''] }, row.segmentedAnomalies),
  },
  { title: '说明', key: 'errorText', minWidth: 170, ellipsis: { tooltip: true }, render: (row) => row.errorText || '—' },
]

function schedulePoll() {
  clearTimeout(pollTimer)
  if (disposed || document.hidden) return
  if (running.value) {
    wasRunning = true
    pollTimer = setTimeout(() => load(true), 5000)
  } else if (wasRunning) {
    wasRunning = false
    toast('媒体库扫描已完成', 'success')
  }
}

async function load(silent = false) {
  if (disposed) return
  clearTimeout(pollTimer)
  request?.abort()
  request = new AbortController()
  const { signal } = request
  if (!silent) loading.value = true
  try {
    const [list, status] = await Promise.all([
      api('/EmbyNext/Admin/ScanRuns', { signal }),
      api('/EmbyNext/Admin/Status', { signal }),
    ])
    runs.value = Array.isArray(list) ? list : []
    running.value = !!(status && status.scannerRunning)
    loadError.value = ''
  } catch (err) {
    if (signal.aborted) return
    if (err && !err.handled) toastError(err)
    loadError.value = (err && err.message) || '加载失败'
  } finally {
    if (!signal.aborted) {
      loading.value = false
      schedulePoll()
    }
  }
}

async function triggerScan() {
  if (starting.value || running.value) return
  starting.value = true
  try {
    await api('/EmbyNext/Admin/Scan', { method: 'POST' })
    toast('已开始扫描媒体库', 'success')
    wasRunning = true
    await load(true)
  } catch (err) {
    if (err && err.status === 409) {
      toast('扫描已在进行中', 'error')
      await load(true)
    } else if (err && !err.handled) {
      toastError(err)
    }
  } finally {
    starting.value = false
  }
}

function visibilityChanged() {
  clearTimeout(pollTimer)
  if (!document.hidden && (running.value || wasRunning)) load(true)
}

onMounted(() => {
  document.addEventListener('visibilitychange', visibilityChanged)
  load()
})
onBeforeUnmount(() => {
  disposed = true
  request?.abort()
  clearTimeout(pollTimer)
  document.removeEventListener('visibilitychange', visibilityChanged)
})
</script>

<template>
  <div class="ad-page">
    <header class="ad-page-head">
      <div>
        <h1>扫描任务</h1>
        <p>触发媒体库扫描并查看最近 50 次扫描记录</p>
      </div>
      <div class="ad-head-actions">
        <button class="ad-btn primary" type="button" :disabled="running || starting" @click="triggerScan">
          <span v-if="running || starting" class="spinner" />
          <AppIcon v-else name="refresh" size="sm" />
          {{ running ? '扫描中…' : '开始扫描' }}
        </button>
        <button class="ad-btn" type="button" :disabled="loading" @click="load()">
          <AppIcon name="activity" size="sm" /> 刷新
        </button>
      </div>
    </header>

    <div v-if="running" class="ad-banner info">
      <span class="spinner" />
      <span>扫描进行中，页面将自动刷新结果。扫描期间可继续浏览媒体中心，索引按批次更新。</span>
    </div>

    <div v-if="loadError" class="ad-error-block">
      <AppIcon name="alert" size="lg" />
      <div><strong>加载失败</strong><p>{{ loadError }}</p></div>
      <button class="ad-btn" type="button" @click="load()">重试</button>
    </div>

    <div class="ad-panel">
      <n-data-table
        :columns="columns"
        :data="runs"
        :pagination="runs.length > 40 ? { pageSize: 40, pageSlot: 5 } : false"
        :loading="loading"
        :bordered="false"
        :single-line="true"
        :scroll-x="1420"
        :row-key="(row) => row.id"
        size="small"
      />
      <div class="ad-panel-foot">
        历史按钮为空时表示尚未执行扫描；状态 <span class="ad-tag warn">aborted</span> 表示扫描被中止或保护性跳过，之前批次可能已写入索引，请以具体计数为准。
      </div>
    </div>
  </div>
</template>
