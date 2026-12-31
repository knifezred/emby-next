<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { toast, toastError } from '@/stores/toast'
import { fmtBytes, fmtNum, fmtTime } from '@/utils/format'
import { scanStatusLabel } from '@/utils/labels'
import AppIcon from '@/components/common/AppIcon.vue'

const loading = ref(true)
const loadError = ref('')
const status = ref(null)
const starting = ref(false)
let pollTimer = null
let wasRunning = false
let disposed = false
let request

const s = computed(() => (status.value && status.value.stats) || {})
const mem = computed(() => (status.value && status.value.memory) || {})
const running = computed(() => !!(status.value && status.value.scannerRunning))
const recentRuns = computed(() => ((status.value && status.value.scanRuns) || []).slice(0, 6))
const anomaliesCount = computed(() => Number(s.value.segmentedAnomalies || 0))
const missesCount = computed(() => Number((status.value && status.value.compatMisses) || 0))

const uptime = computed(() => {
  const sec = Number((status.value && status.value.uptimeSeconds) || 0)
  if (sec >= 3600) return `${Math.floor(sec / 3600)} 小时 ${Math.floor((sec % 3600) / 60)} 分钟`
  return `${Math.floor(sec / 60)} 分钟`
})

const metrics = computed(() => [
  ['影片', s.value.movies, 'film', 'resources'],
  ['版本', s.value.versions, 'layers', 'resources'],
  ['资源', s.value.resources, 'database', 'resources'],
  ['STRM 文件', s.value.files, 'hardDrive', 'files'],
])

const coverage = computed(() => [
  ['海报', s.value.missingPoster],
  ['NFO 文件', s.value.missingNfo],
].map(([label, missing]) => {
  const total = Number(s.value.movies || 0)
  return { label, missing, percent: total ? Math.max(0, (total - missing) / total * 100) : 0 }
}))

const kv = computed(() => [
  ['扫描状态', running.value ? '扫描进行中' : '空闲'],
  ['运行时长', uptime.value],
  ['服务版本', (status.value && status.value.version) || '-'],
  ['WebSocket 连接', fmtNum(status.value && status.value.wsConnections)],
  ['图片缓存', `${fmtNum(status.value?.cacheFiles)} 文件 · ${fmtBytes(status.value && status.value.cacheBytes)}`],
  ['内存分配', fmtBytes(mem.value.allocBytes)],
  ['堆占用', fmtBytes(mem.value.heapInuseBytes)],
  ['内存软限制', fmtBytes(mem.value.memLimitBytes)],
  ['协程', fmtNum(status.value && status.value.goroutines)],
  ['缓存上限', fmtBytes(status.value && status.value.cacheLimitBytes)],
  ['服务时间', fmtTime(status.value && status.value.time)],
  ['服务器 ID', (status.value && status.value.serverId) || '-'],
])

function runDuration(run) {
  if (!run || !run.startedAt) return '—'
  const start = new Date(run.startedAt).getTime()
  const end = run.finishedAt ? new Date(run.finishedAt).getTime() : NaN
  if (!Number.isFinite(start) || !Number.isFinite(end)) return run.status === 'running' ? '进行中' : '—'
  const sec = Math.max(0, Math.round((end - start) / 1000))
  if (sec < 60) return `${sec} 秒`
  return `${Math.floor(sec / 60)} 分 ${sec % 60} 秒`
}

function schedulePoll() {
  clearTimeout(pollTimer)
  if (disposed || document.hidden) return
  if (running.value) {
    wasRunning = true
    pollTimer = setTimeout(async () => {
      await load(true)
    }, 5000)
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
    status.value = await api('/EmbyNext/Admin/Status', { signal })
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
        <h1>服务概览</h1>
        <p v-if="status">{{ status.version }} · 已运行 {{ uptime }}</p>
        <p v-else>媒体索引与运行状态</p>
      </div>
      <div class="ad-head-actions">
        <button class="ad-btn primary" type="button" :disabled="running || starting" @click="triggerScan">
          <span v-if="running || starting" class="spinner" />
          <AppIcon v-else name="refresh" size="sm" />
          {{ running ? '扫描中…' : '扫描媒体库' }}
        </button>
        <button class="ad-btn" type="button" :disabled="loading" @click="load()">
          <AppIcon name="activity" size="sm" /> 刷新
        </button>
      </div>
    </header>

    <div v-if="loadError && !status" class="ad-error-block">
      <AppIcon name="alert" size="lg" />
      <div>
        <strong>无法加载服务状态</strong>
        <p>{{ loadError }}</p>
      </div>
      <button class="ad-btn" type="button" @click="load()">重试</button>
    </div>

    <template v-else>
      <div v-if="running" class="ad-banner info">
        <span class="spinner" />
        <span>媒体库扫描进行中，数据将在完成后自动刷新。</span>
      </div>

      <div v-if="anomaliesCount > 0 || missesCount > 0" class="ad-attention-grid">
        <router-link v-if="anomaliesCount > 0" class="ad-attention warn" to="/admin/issues">
          <span class="ad-attention-icon"><AppIcon name="alert" size="sm" /></span>
          <span class="ad-attention-copy">
            <strong>{{ fmtNum(anomaliesCount) }} 项分段资源待核对</strong>
            <span>存在缺失分段、重复分段或命名歧义</span>
          </span>
          <AppIcon name="arrowRight" size="sm" />
        </router-link>
        <router-link v-if="missesCount > 0" class="ad-attention" to="/admin/issues">
          <span class="ad-attention-icon"><AppIcon name="activity" size="sm" /></span>
          <span class="ad-attention-copy">
            <strong>{{ fmtNum(missesCount) }} 条客户端兼容缺失记录</strong>
            <span>查看未支持的 Emby 请求与客户端信息</span>
          </span>
          <AppIcon name="arrowRight" size="sm" />
        </router-link>
      </div>

      <div class="ad-metrics">
        <router-link v-for="[label, value, icon, path] in metrics" :key="label" :to="'/admin/' + path">
          <span><AppIcon :name="icon" size="sm" /> {{ label }} <AppIcon name="chevronRight" size="sm" /></span>
          <strong>{{ loading && !status ? '—' : fmtNum(value) }}</strong>
        </router-link>
      </div>
      <section class="ad-panel ad-quality">
        <div class="ad-panel-head">
          <h2><AppIcon name="layers" size="sm" /> 索引质量</h2>
          <router-link class="ad-link" to="/admin/metadata">维护元数据 <AppIcon name="arrowRight" size="sm" /></router-link>
        </div>
        <div class="ad-coverage">
          <div v-for="row in coverage" :key="row.label">
            <p>{{ row.label }}覆盖率 <strong>{{ s.movies ? row.percent.toFixed(1) + '%' : '—' }}</strong></p>
            <div class="ad-meter"><div class="ad-meter-fill" :style="{ width: row.percent + '%' }" /></div>
            <span>缺少 {{ row.label }} 的影片 {{ fmtNum(row.missing) }} 部</span>
          </div>
          <div>
            <p>CD 分段资源 <strong>{{ fmtNum(s.segmentedResources) }} 份</strong></p>
            <router-link to="/admin/issues" class="ad-link">分段异常 {{ fmtNum(anomaliesCount) }} 项 · 兼容缺失 {{ fmtNum(missesCount) }} 条</router-link>
          </div>
        </div>
      </section>

      <div class="ad-overview-grid">
        <section class="ad-panel">
          <div class="ad-panel-head">
            <h2><AppIcon name="activity" size="sm" /> 运行状态</h2>
            <span v-if="status" class="ad-dim">{{ fmtTime(status.time) }}</span>
          </div>
          <dl class="ad-kv-grid">
            <div v-for="[k, v] in kv" :key="k" class="ad-kv">
              <dt>{{ k }}</dt>
              <dd :class="{ mono: k === '服务器 ID' }">{{ v }}</dd>
            </div>
          </dl>
        </section>

        <section class="ad-panel">
          <div class="ad-panel-head">
            <h2><AppIcon name="refresh" size="sm" /> 近期扫描</h2>
            <router-link class="ad-link" to="/admin/scans">全部扫描记录 <AppIcon name="arrowRight" size="sm" /></router-link>
          </div>
          <div class="ad-table-wrap">
            <table class="ad-table">
              <thead>
                <tr><th>#</th><th>媒体库</th><th>状态</th><th>开始</th><th>耗时</th><th>新增</th><th>更新</th><th>移除</th><th>异常</th></tr>
              </thead>
              <tbody>
                <tr v-for="r in recentRuns" :key="r.id">
                  <td class="mono">{{ r.id }}</td>
                  <td>{{ r.libraryName || '—' }}</td>
                  <td><span class="ad-tag" :class="r.status === 'completed' ? 'ok' : (r.status === 'aborted' ? 'warn' : 'bad')">{{ scanStatusLabel(r.status) }}</span></td>
                  <td class="mono">{{ fmtTime(r.startedAt) }}</td>
                  <td>{{ runDuration(r) }}</td>
                  <td class="mono">{{ r.moviesAdded }}</td>
                  <td class="mono">{{ r.moviesUpdated }}</td>
                  <td class="mono">{{ r.moviesRemoved }}</td>
                  <td><span :class="{ 'ad-text-warn': r.segmentedAnomalies > 0 }">{{ r.segmentedAnomalies }}</span></td>
                </tr>
                <tr v-if="!recentRuns.length">
                  <td colspan="9" class="ad-table-empty">暂无扫描记录</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </template>
  </div>
</template>
