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
const confirmOpen = ref(false)
const clearing = ref(false)

const cacheFiles = computed(() => (status.value && status.value.cacheFiles) || 0)
const cacheBytes = computed(() => (status.value && status.value.cacheBytes) || 0)
const cacheLimit = computed(() => (status.value && status.value.cacheLimitBytes) || 0)
const cachePercent = computed(() => {
  if (!cacheLimit.value) return 0
  return Math.min(100, Math.round((cacheBytes.value / cacheLimit.value) * 100))
})
const mem = computed(() => (status.value && status.value.memory) || {})
const libraries = computed(() => (status.value && status.value.libraries) || [])

const tiles = computed(() => [
  { label: '图片缓存占用', value: fmtBytes(cacheBytes.value), hint: `上限 ${fmtBytes(cacheLimit.value)}`, accent: true },
  { label: '缓存文件数', value: fmtNum(cacheFiles.value), hint: '个缩略图文件' },
  { label: '内存分配', value: fmtBytes(mem.value.allocBytes), hint: `堆 ${fmtBytes(mem.value.heapInuseBytes)}` },
  { label: '内存软限制', value: fmtBytes(mem.value.memLimitBytes), hint: 'GOMEMLIMIT 目标' },
  { label: 'GC 次数', value: fmtNum(mem.value.numGc), hint: '运行时垃圾回收' },
  { label: '系统内存', value: fmtBytes(mem.value.sysBytes), hint: 'Go 运行时向系统申请' },
])

const memRows = computed(() => [
  ['内存分配（Alloc）', fmtBytes(mem.value.allocBytes)],
  ['堆占用（HeapInuse）', fmtBytes(mem.value.heapInuseBytes)],
  ['系统内存（Sys）', fmtBytes(mem.value.sysBytes)],
  ['内存软限制', fmtBytes(mem.value.memLimitBytes)],
  ['GC 次数', fmtNum(mem.value.numGc)],
  ['协程数', fmtNum(status.value && status.value.goroutines)],
  ['WebSocket 连接', fmtNum(status.value && status.value.wsConnections)],
  ['采集时间', fmtTime(status.value && status.value.time)],
])

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    status.value = await api('/EmbyNext/Admin/Status')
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
        <p>图片缩略图缓存、运行时内存与媒体库挂载状态</p>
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

    <template v-else>
      <div class="ad-stat-grid">
        <div v-for="t in tiles" :key="t.label" class="ad-stat" :class="{ accent: t.accent }">
          <div class="ad-stat-label">{{ t.label }}</div>
          <div class="ad-stat-value">{{ loading && !status ? '—' : t.value }}</div>
          <div class="ad-stat-hint">{{ t.hint }}</div>
        </div>
      </div>

      <div class="ad-overview-grid">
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
          <h2><AppIcon name="folder" size="sm" /> 媒体库挂载状态</h2>
          <router-link class="ad-link" to="/admin/libraries">查看媒体库 <AppIcon name="arrowRight" size="sm" /></router-link>
        </div>
        <div class="ad-table-wrap">
          <table class="ad-table">
            <thead><tr><th>名称</th><th>挂载路径</th><th>影片数</th><th>状态</th></tr></thead>
            <tbody>
              <tr v-for="l in libraries" :key="l.id">
                <td class="ad-cell-strong">{{ l.name }}</td>
                <td class="mono">{{ l.path }}</td>
                <td class="mono">{{ fmtNum(l.movies) }}</td>
                <td><span class="ad-tag" :class="l.exists ? 'ok' : 'bad'">{{ l.exists ? '在线' : '不可达（已保留索引）' }}</span></td>
              </tr>
              <tr v-if="!libraries.length"><td colspan="4" class="ad-table-empty">未配置媒体库</td></tr>
            </tbody>
          </table>
        </div>
      </section>

      <div class="ad-note">
        <AppIcon name="info" size="sm" />
        <span>磁盘容量、各媒体库实际占用与扫描产生的孤儿文件统计需要后端存储统计接口（GET /EmbyNext/Admin/Storage），当前版本暂未提供。</span>
      </div>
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
