<script setup>
import { h, onMounted, ref } from 'vue'
import { NDataTable } from 'naive-ui'
import { api } from '@/api/client'
import { toastError } from '@/stores/toast'
import { fmtTime } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const loading = ref(true)
const loadError = ref('')
const tab = ref('anomalies')
const anomalies = ref([])
const misses = ref([])

const anomalyColumns = [
  {
    title: '影片',
    key: 'title',
    minWidth: 200,
    ellipsis: { tooltip: true },
    render: (row) => h('a', {
      class: 'ad-link',
      href: `#/item/${row.movieId}`,
      target: '_blank',
      rel: 'noopener',
    }, row.title || `影片 #${row.movieId}`),
  },
  { title: '番号', key: 'code', width: 120, render: (row) => h('span', { class: 'mono' }, row.code || '—') },
  { title: '版本', key: 'version', width: 130 },
  { title: '资源', key: 'label', width: 150, render: (row) => h('span', { class: 'mono' }, row.label) },
  { title: '状态', key: 'status', width: 110, render: (row) => h('span', { class: 'ad-tag warn' }, row.status) },
  { title: '原因', key: 'reason', minWidth: 200, ellipsis: { tooltip: true } },
  { title: '文件数', key: 'files', width: 80, render: (row) => h('span', { class: 'mono' }, row.files) },
]

const missColumns = [
  { title: '时间', key: 'createdAt', width: 156, render: (row) => h('span', { class: 'mono' }, fmtTime(row.createdAt)) },
  { title: '方法', key: 'method', width: 72, render: (row) => h('span', { class: 'mono' }, row.method) },
  { title: '路径模板', key: 'pathTemplate', minWidth: 240, render: (row) => h('span', { class: 'mono ad-wrap' }, row.pathTemplate) },
  {
    title: '状态码',
    key: 'status',
    width: 86,
    render: (row) => h('span', { class: ['ad-tag', row.status === 501 ? 'warn' : 'bad'] }, row.status),
  },
  { title: '客户端', key: 'client', width: 120, render: (row) => row.client || '—' },
  { title: '版本', key: 'appVersion', width: 96, render: (row) => row.appVersion || '—' },
  { title: '查询参数', key: 'queryKeys', minWidth: 180, ellipsis: { tooltip: true }, render: (row) => row.queryKeys || '—' },
]

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const [a, m] = await Promise.all([
      api('/EmbyNext/Admin/Anomalies'),
      api('/EmbyNext/Admin/CompatMisses'),
    ])
    anomalies.value = Array.isArray(a) ? a : []
    misses.value = Array.isArray(m) ? m : []
  } catch (err) {
    if (err && !err.handled) toastError(err)
    loadError.value = (err && err.message) || '加载失败'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="ad-page">
    <header class="ad-page-head">
      <div>
        <h1>异常与兼容</h1>
        <p>分段待核对资源与未支持的 Emby 客户端请求记录</p>
      </div>
      <div class="ad-head-actions">
        <router-link class="ad-btn" to="/admin/resources">
          <AppIcon name="film" size="sm" /> 媒体资源
        </router-link>
        <button class="ad-btn" type="button" :disabled="loading" @click="load">
          <AppIcon name="activity" size="sm" /> 刷新
        </button>
      </div>
    </header>

    <div class="ad-tabs" role="tablist" aria-label="异常类型">
      <button class="ad-tab" :class="{ active: tab === 'anomalies' }" type="button" role="tab" :aria-selected="tab === 'anomalies'" @click="tab = 'anomalies'">
        <AppIcon name="alert" size="sm" /> 分段待核对
        <span class="ad-tab-count">{{ anomalies.length }}</span>
      </button>
      <button class="ad-tab" :class="{ active: tab === 'misses' }" type="button" role="tab" :aria-selected="tab === 'misses'" @click="tab = 'misses'">
        <AppIcon name="activity" size="sm" /> 兼容性缺失记录
        <span class="ad-tab-count">{{ misses.length }}</span>
      </button>
    </div>

    <div v-if="loadError" class="ad-error-block">
      <AppIcon name="alert" size="lg" />
      <div><strong>加载失败</strong><p>{{ loadError }}</p></div>
      <button class="ad-btn" type="button" @click="load">重试</button>
    </div>

    <div v-else class="ad-panel">
      <div v-if="tab === 'anomalies'">
        <n-data-table
          :columns="anomalyColumns"
          :data="anomalies"
          :pagination="anomalies.length > 40 ? { pageSize: 40, pageSlot: 5 } : false"
          :loading="loading"
          :bordered="false"
          :single-line="true"
          :scroll-x="1020"
          :row-key="(row) => `${row.movieId}-${row.resourceId}`"
          size="small"
        />
        <div class="ad-panel-foot">
          分段待核对来自 CD 分段归组：缺失分段、重复分段、命名歧义或分段编号不连续。可在媒体中心的影片详情底部「技术信息」查看完整文件清单。
        </div>
      </div>
      <div v-else>
        <n-data-table
          :columns="missColumns"
          :data="misses"
          :pagination="misses.length > 40 ? { pageSize: 40, pageSlot: 5 } : false"
          :loading="loading"
          :bordered="false"
          :single-line="true"
          :scroll-x="1120"
          :row-key="(row) => row.id"
          size="small"
        />
        <div class="ad-panel-foot">
          客户端请求了尚未实现的 Emby 接口（例如播放协商、取流）时会记录在此；当前保留最近 100 条。
        </div>
      </div>
    </div>
  </div>
</template>
