<script setup>
import { h, onMounted, ref } from 'vue'
import { NDataTable } from 'naive-ui'
import { api } from '@/api/client'
import { toastError } from '@/stores/toast'
import { fmtNum } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const loading = ref(true)
const loadError = ref('')
const libraries = ref([])

const columns = [
  { title: '名称', key: 'name', width: 170, render: (row) => h('span', { class: 'ad-cell-strong' }, row.name) },
  { title: '根路径', key: 'path', render: (row) => h('span', { class: 'mono ad-wrap' }, row.path) },
  { title: '类型', key: 'type', width: 90 },
  { title: '影片数', key: 'movies', width: 110, render: (row) => h('span', { class: 'mono' }, fmtNum(row.movies)) },
  {
    title: '状态',
    key: 'exists',
    width: 190,
    render: (row) => h('span', { class: ['ad-tag', row.exists ? 'ok' : 'bad'] }, row.exists ? '在线' : '不可达（已保留索引）'),
  },
]

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const data = await api('/EmbyNext/Admin/Libraries')
    libraries.value = Array.isArray(data) ? data : []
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
        <h1>媒体库</h1>
        <p>由启动配置登记的媒体库根目录与索引状态（只读）</p>
      </div>
      <div class="ad-head-actions">
        <router-link class="ad-btn" to="/admin/scans">
          <AppIcon name="refresh" size="sm" /> 扫描任务
        </router-link>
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

    <div class="ad-panel">
      <n-data-table
        :columns="columns"
        :data="libraries"
        :pagination="libraries.length > 40 ? { pageSize: 40, pageSlot: 5 } : false"
        :loading="loading"
        :bordered="false"
        :single-line="true"
        :row-key="(row) => row.id"
        size="small"
      />
      <div class="ad-panel-foot">
        媒体库根路径由服务启动参数或环境变量配置；后台首期不提供新增 / 修改媒体库根目录，配置变更后重启并扫描即可生效。
      </div>
    </div>
  </div>
</template>
