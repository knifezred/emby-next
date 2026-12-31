<script setup>
import { computed, onMounted, ref } from 'vue'
import { NModal } from 'naive-ui'
import { api } from '@/api/client'
import { toast, toastError } from '@/stores/toast'
import { fmtBytes, fmtNum, fmtTime } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const loading = ref(true)
const loadError = ref('')
const status = ref(null)
const storage = ref(null)
const confirmOpen = ref(false)
const clearing = ref(false)

const cache = computed(() => (storage.value && storage.value.cache) || { dir: '', files: 0, bytes: 0, limitBytes: 0 })
const database = computed(() => (storage.value && storage.value.database) || { path: '', bytes: 0, walBytes: 0, shmBytes: 0 })
const logs = computed(() => (storage.value && storage.value.logs) || { dir: '', files: 0, bytes: 0 })
const totals = computed(() => (storage.value && storage.value.totals) || {})
const libraries = computed(() => (storage.value && storage.value.libraries) || [])
const mem = computed(() => (status.value && status.value.memory) || {})

const cacheFiles = computed(() => Number(cache.value.files || 0))
const cacheBytes = computed(() => Number(cache.value.bytes || 0))
const cacheLimit = computed(() => Number(cache.value.limitBytes || 0))
const cachePercent = computed(() => {
  if (!cacheLimit.value) return 0
  return Math.min(100, Math.round((cacheBytes.value / cacheLimit.value) * 100))
})

const dbTotalBytes = computed(() => Number(database.value.bytes || 0) + Number(database.value.walBytes || 0) + Number(database.value.shmBytes || 0))

const diskTotals = computed(() => {
  let total = 0
  let free = 0
  let used = 0
  let count = 0
  let failed = 0
  for (const l of libraries.value) {
    if (l.disk && !l.disk.error && l.disk.totalBytes > 0) {
      total += Number(l.disk.totalBytes || 0)
      free += Number(l.disk.freeBytes || 0)
      used += Number(l.disk.usedBytes || 0)
      count++
    } else if (l.exists) {
      failed++
    }
  }
  return { total, free, used, count, failed }
})

const tiles = computed(() => [
  {
    label: '索引影片',
    value: fmtNum(totals.value.movies),
    hint: `版本 ${fmtNum(totals.value.versions)} · 资源 ${fmtNum(totals.value.resources)}`,
  },
  {
    label: '索引文件',
    value: fmtNum(totals.value.files),
    hint: `索引体积 ${fmtBytes(totals.value.indexedFileBytes)}`,
  },
  {
    label: '媒体库磁盘总量',
    value: diskTotals.value.count ? fmtBytes(diskTotals.value.total) : '—',
    hint: diskTotals.value.count
      ? `可用 ${fmtBytes(diskTotals.value.free)}`
      : (libraries.value.length ? '磁盘信息不可用' : '未配置媒体库'),
  },
  {
    label: '图片缓存占用',
    value: fmtBytes(cacheBytes.value),
    hint: `上限 ${fmtBytes(cacheLimit.value)} · ${cachePercent.value}%`,
    accent: true,
  },
  {
    label: '数据库占用',
    value: fmtBytes(dbTotalBytes.value),
    hint: `主库 ${fmtBytes(database.value.bytes)} · WAL ${fmtBytes(database.value.walBytes)}`,
  },
  {
    label: '日志目录',
    value: fmtBytes(logs.value.bytes),
    hint: `${fmtNum(logs.value.files)} 个文件`,
  },
  {
    label: '内存分配',
    value: fmtBytes(mem.value.allocBytes),
    hint: `堆 ${fmtBytes(mem.value.heapInuseBytes)} · 软限制 ${fmtBytes(mem.value.memLimitBytes)}`,
  },
])

const memRows = computed(() => [
  ['内存分配（Alloc）', fmtBytes(mem.value.allocBytes)],
  ['堆占用（HeapInuse）', fmtBytes(mem.value.heapInuseBytes)],
  ['系统内存（Sys）', fmtBytes(mem.value.sysBytes)],
  ['内存软限制', fmtBytes(mem.value.memLimitBytes)],
  ['GC 次数', fmtNum(mem.value.numGc)],
  ['协程数', fmtNum(status.value && status.value.goroutines)],
  ['WebSocket 连接', fmtNum(status.value && status.value.wsConnections)],
  ['采集时间', fmtTime(storage.value && storage.value.time)],
])

const storageRows = computed(() => [
  ['数据库路径', database.value.path || '—'],
  ['主库 / WAL / SHM', `${fmtBytes(database.value.bytes)} / ${fmtBytes(database.value.walBytes)} / ${fmtBytes(database.value.shmBytes)}`],
  ['日志目录', logs.value.dir || '—'],
  ['日志占用', `${fmtNum(logs.value.files)} 个文件 · ${fmtBytes(logs.value.bytes)}`],
  ['图片缓存目录', cache.value.dir || '—'],
  ['图片缓存', `${fmtNum(cacheFiles.value)} 个文件 · ${fmtBytes(cacheBytes.value)}`],
])

function diskPercent(l) {
  const d = l && l.disk
  if (!d || d.error || !d.totalBytes) return 0
  return Math.min(100, Math.round((Number(d.usedBytes || 0) / Number(d.totalBytes || 1)) * 100))
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const [st, sg] = await Promise.all([
      api('/EmbyNext/Admin/Status'),
      api('/EmbyNext/Admin/Storage'),
    ])
    status.value = st
    storage.value = sg
  } catch (err) {
    if (err && !err.handled) toastError(err)
    loadError.value = (err && err.message) || '加载失败'
  } finally {
    loading.value = false
  }
}

async function clearCache() {
  if (clearing.value) return
  clearing.value = true
  try {
    await api('/EmbyNext/Admin/Cache/Clear', { method: 'POST' })
    toast('图片缓存已清空', 'success')
    confirmOpen.value = false
    await load()
  } catch (err) {
    toastError(err)
  } finally {
    clearing.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="ad-page">
    <header class="ad-page-head">
      <div>
        <h1>存储与缓存</h1>
        <p>媒体库磁盘容量、索引计数、图片缓存、数据库与日志目录占用</p>
      </div>
      <div class="ad-head-actions">
        <button class="ad-btn" type="button" :disabled="loading" @click="load">
          <AppIcon name="activity" size="sm" /> 刷新
        </button>
      </div>
    </header>

    <div v-if="loadError" class="ad-error-block">
      <AppIcon name="alert" size="lg" />
      <div><strong>加载失败</strong><p>{{ loadError }}</p></div>
      <button class="ad-btn" type="button" @click="load">重试</button>
    </div>

    <div v-else-if="loading && !storage" class="ad-panel ad-loading-panel">
      <span class="spinner" /> 正在读取存储统计…
    </div>

    <template v-else-if="storage">
      <div class="ad-stat-grid">
        <div v-for="t in tiles" :key="t.label" class="ad-stat" :class="{ accent: t.accent }">
          <div class="ad-stat-label">{{ t.label }}</div>
          <div class="ad-stat-value">{{ t.value }}</div>
          <div class="ad-stat-hint" :title="t.hint">{{ t.hint }}</div>
        </div>
      </div>

      <section class="ad-panel ad-mt">
        <div class="ad-panel-head">
          <h2><AppIcon name="folder" size="sm" /> 媒体库磁盘与索引</h2>
          <span class="ad-dim">{{ fmtNum(libraries.length) }} 个媒体库</span>
        </div>
        <div class="ad-table-wrap">
          <table class="ad-table">
            <thead>
              <tr>
                <th>名称</th>
                <th>挂载路径</th>
                <th>状态</th>
                <th>磁盘使用</th>
                <th>可用</th>
                <th>影片</th>
                <th>版本 / 资源</th>
                <th>文件</th>
                <th>索引体积</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="l in libraries" :key="l.id">
                <td class="ad-cell-strong">{{ l.name }}</td>
                <td class="mono ad-wrap">{{ l.path }}</td>
                <td>
                  <span class="ad-tag" :class="l.exists ? 'ok' : 'bad'">{{ l.exists ? '在线' : '不可达' }}</span>
                </td>
                <td>
                  <template v-if="l.disk && !l.disk.error && l.disk.totalBytes">
                    <div class="ad-disk-cell">
                      <div class="ad-meter compact" role="progressbar" :aria-valuenow="diskPercent(l)" aria-valuemin="0" aria-valuemax="100">
                        <div class="ad-meter-fill" :class="{ warn: diskPercent(l) >= 85 }" :style="{ width: diskPercent(l) + '%' }" />
                      </div>
                      <span class="mono">{{ fmtBytes(l.disk.usedBytes) }} / {{ fmtBytes(l.disk.totalBytes) }}</span>
                    </div>
                  </template>
                  <span v-else class="ad-dim" :title="(l.disk && l.disk.error) || '媒体库路径不可达'">
                    {{ l.disk && l.disk.error ? '采集失败' : '—' }}
                  </span>
                </td>
                <td class="mono">{{ l.disk && !l.disk.error ? fmtBytes(l.disk.freeBytes) : '—' }}</td>
                <td class="mono">{{ fmtNum(l.movies) }}</td>
                <td class="mono">{{ fmtNum(l.versions) }} / {{ fmtNum(l.resources) }}</td>
                <td class="mono">{{ fmtNum(l.files) }}</td>
                <td class="mono">{{ fmtBytes(l.indexedFileBytes) }}</td>
              </tr>
              <tr v-if="!libraries.length"><td colspan="9" class="ad-table-empty">未配置媒体库</td></tr>
            </tbody>
          </table>
        </div>
        <div class="ad-panel-foot">
          磁盘容量来自媒体库挂载路径所在文件系统（Linux statfs / Windows GetDiskFreeSpaceEx）；索引体积为已索引文件（主要是 STRM 文本）的大小之和，不代表远端实际媒体体积。
          <template v-if="diskTotals.failed"> 有 {{ diskTotals.failed }} 个在线媒体库未能采集磁盘容量。</template>
        </div>
      </section>

      <div class="ad-overview-grid ad-mt">
        <section class="ad-panel">
          <div class="ad-panel-head">
            <h2><AppIcon name="image" size="sm" /> 图片缓存</h2>
            <span class="ad-dim">{{ fmtNum(cacheFiles) }} 个文件</span>
          </div>
          <p class="ad-panel-desc">
            缩略图按需生成并写入磁盘缓存，超出上限时按最近访问时间淘汰。清空后首次访问会重新生成，不影响媒体库索引。
          </p>
          <div class="ad-meter" role="progressbar" :aria-valuenow="cachePercent" aria-valuemin="0" aria-valuemax="100">
            <div class="ad-meter-fill" :style="{ width: cachePercent + '%' }" />
          </div>
          <div class="ad-meter-meta">
            <span>已使用 {{ fmtBytes(cacheBytes) }}（{{ cachePercent }}%）</span>
            <span>上限 {{ fmtBytes(cacheLimit) }}</span>
          </div>
          <div class="ad-panel-actions">
            <button class="ad-btn danger-outline" type="button" :disabled="!cacheFiles" @click="confirmOpen = true">
              <AppIcon name="trash" size="sm" /> 清空图片缓存
            </button>
            <router-link class="ad-btn" to="/admin/settings">
              <AppIcon name="settings" size="sm" /> 调整缓存上限
            </router-link>
          </div>
        </section>

        <section class="ad-panel">
          <div class="ad-panel-head">
            <h2><AppIcon name="activity" size="sm" /> 运行内存</h2>
          </div>
          <dl class="ad-kv-grid">
            <div v-for="[k, v] in memRows" :key="k" class="ad-kv">
              <dt>{{ k }}</dt>
              <dd class="mono">{{ v }}</dd>
            </div>
          </dl>
        </section>
      </div>

      <section class="ad-panel ad-mt">
        <div class="ad-panel-head">
          <h2><AppIcon name="database" size="sm" /> 存储位置</h2>
          <span class="ad-dim">数据库、日志与缓存目录</span>
        </div>
        <dl class="ad-kv-grid">
          <div v-for="[k, v] in storageRows" :key="k" class="ad-kv" :class="{ wide: k.includes('路径') || k.includes('目录') || k.includes('主库') }">
            <dt>{{ k }}</dt>
            <dd class="mono">{{ v }}</dd>
          </div>
        </dl>
        <div class="ad-panel-foot">
          数据目录由启动参数或环境变量配置；缓存上限与启动扫描设置可在
          <router-link class="ad-link" to="/admin/settings">系统设置</router-link> 中调整。
        </div>
      </section>
    </template>

    <n-modal
      v-model:show="confirmOpen"
      preset="card"
      title="清空图片缓存"
      :bordered="false"
      :mask-closable="!clearing"
      :style="{ width: 'min(420px, calc(100vw - 32px))' }"
    >
      <p class="ad-modal-desc">
        确定清空全部 {{ fmtNum(cacheFiles) }} 个缩略图缓存文件（{{ fmtBytes(cacheBytes) }}）？影片索引与用户数据不受影响，后续访问会按需重新生成缩略图。
      </p>
      <template #footer>
        <div class="ad-modal-actions">
          <button class="ad-btn" type="button" :disabled="clearing" @click="confirmOpen = false">取消</button>
          <button class="ad-btn danger-solid" type="button" :disabled="clearing" @click="clearCache">
            <span v-if="clearing" class="spinner" />
            {{ clearing ? '清空中…' : '清空缓存' }}
          </button>
        </div>
      </template>
    </n-modal>
  </div>
</template>
