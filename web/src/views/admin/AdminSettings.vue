<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { NInput, NInputNumber, NSwitch } from 'naive-ui'
import { api, session } from '@/api/client'
import { toast, toastError } from '@/stores/toast'
import { fmtBytes, fmtNum } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const loading = ref(true)
const loadError = ref('')
const saving = ref(false)
const data = ref(null)

const form = reactive({
  serverName: '',
  imageCacheLimitMB: 256,
  scanOnStart: false,
})

const baseline = computed(() => {
  const d = data.value
  if (!d) return null
  return {
    serverName: d.serverName || '',
    imageCacheLimitMB: Number(d.imageCacheLimitMB || 0),
    scanOnStart: !!d.scanOnStart,
  }
})

const dirty = computed(() => {
  const b = baseline.value
  if (!b) return false
  return (
    form.serverName !== b.serverName ||
    Number(form.imageCacheLimitMB) !== b.imageCacheLimitMB ||
    !!form.scanOnStart !== b.scanOnStart
  )
})

function fill() {
  if (baseline.value) Object.assign(form, baseline.value)
}

function canDiscard() {
  return !dirty.value || window.confirm('有未保存的设置，确定放弃这些修改吗？')
}

onBeforeRouteLeave(to => to.name === 'login' || canDiscard())

async function load() {
  if (!canDiscard()) return
  loading.value = true
  loadError.value = ''
  try {
    const resp = await api('/EmbyNext/Admin/Settings')
    data.value = resp
    fill()
  } catch (err) {
    if (err && !err.handled) toastError(err)
    loadError.value = (err && err.message) || '加载失败'
    data.value = null
  } finally {
    loading.value = false
  }
}

function resetForm() {
  fill()
}

async function save() {
  if (!dirty.value || saving.value || !data.value) return
  const serverName = form.serverName.trim()
  if (!serverName) { toast('服务名称不能为空', 'error'); return }
  if (serverName.length > 80) { toast('服务名称不能超过 80 个字符', 'error'); return }
  const limit = Number(form.imageCacheLimitMB)
  if (!Number.isInteger(limit) || limit < 8 || limit > 16384) {
    toast('图片缓存上限需为 8–16384 之间的整数（MiB）', 'error')
    return
  }
  saving.value = true
  try {
    const resp = await api('/EmbyNext/Admin/Settings', {
      method: 'PUT',
      body: {
        serverName,
        imageCacheLimitMB: limit,
        scanOnStart: !!form.scanOnStart,
      },
    })
    data.value = resp
    fill()
    if (session.server) session.server = { ...session.server, ServerName: resp.serverName }
    toast('设置已保存', 'success')
  } catch (err) {
    toastError(err)
  } finally {
    saving.value = false
  }
}

const systemRows = computed(() => {
  const s = (data.value && data.value.system) || {}
  if (!data.value) return []
  return [
    ['服务 ID', s.serverId || '—'],
    ['版本', s.version || '—'],
    ['监听地址', s.address || '—'],
    ['数据目录', s.dataDir || '—'],
    ['日志级别', s.logLevel || '—'],
    ['图片缓存上限', fmtBytes(s.imageCacheLimitBytes)],
    ['缩略图最大边长', `${s.imageCacheMaxDimension || 0} px`],
    ['内存软限制', s.memLimitBytes ? fmtBytes(s.memLimitBytes) : '未设置'],
    ['扫描批量大小', fmtNum(s.scanBatchSize)],
    ['媒体库数量', fmtNum(s.libraryCount)],
  ]
})

onMounted(load)
</script>

<template>
  <div class="ad-page">
    <header class="ad-page-head">
      <div>
        <h1>系统设置</h1>
        <p>管理服务名称、图片缓存和启动扫描</p>
      </div>
      <div class="ad-head-actions">
        <span v-if="dirty" class="ad-tag warn">有未保存的修改</span>
        <button class="ad-btn" type="button" :disabled="loading || saving" @click="load">
          <AppIcon name="activity" size="sm" /> 重新加载
        </button>
      </div>
    </header>

    <div v-if="loadError" class="ad-error-block">
      <AppIcon name="alert" size="lg" />
      <div><strong>加载失败</strong><p>{{ loadError }}</p></div>
      <button class="ad-btn" type="button" @click="load">重试</button>
    </div>

    <div v-else-if="loading && !data" class="ad-panel ad-loading-panel">
      <span class="spinner" /> 正在加载设置…
    </div>

    <template v-else-if="data">
      <section class="ad-panel">
        <div class="ad-panel-head">
          <h2><AppIcon name="settings" size="sm" /> 运行时设置</h2>
          <span class="ad-dim">保存后立即写入数据库并运行生效</span>
        </div>

        <div class="ad-settings-form">
          <div class="ad-setting-row">
            <div class="ad-setting-copy">
              <label class="ad-setting-label" for="set-server-name">服务名称</label>
              <p class="ad-setting-desc">
                显示在媒体中心标题、Emby 客户端识别名称（<code class="mono">/System/Info/Public</code>）中，1–80 个字符，立即生效并持久化。
              </p>
            </div>
            <div class="ad-setting-control">
              <n-input
                id="set-server-name"
                v-model:value="form.serverName"
                size="small"
                maxlength="80"
                show-count
                placeholder="例如：我的影院"
              />
            </div>
          </div>

          <div class="ad-setting-row">
            <div class="ad-setting-copy">
              <label class="ad-setting-label" for="set-cache-limit">图片缓存上限（MiB）</label>
              <p class="ad-setting-desc">
                缩略图磁盘缓存的最大占用，8–16384 MiB。调小后立即按最近访问时间淘汰超额缩略图，不影响影片索引。
              </p>
            </div>
            <div class="ad-setting-control">
              <n-input-number
                v-model:value="form.imageCacheLimitMB"
                size="small"
                :min="8"
                :max="16384"
                :step="64"
                :show-button="false"
                placeholder="8–16384"
              />
              <span class="ad-setting-hint">当前 {{ fmtBytes(data.imageCacheLimitBytes) }}</span>
            </div>
          </div>

          <div class="ad-setting-row">
            <div class="ad-setting-copy">
              <span class="ad-setting-label">启动时自动扫描</span>
              <p class="ad-setting-desc">
                开启后服务下次启动时自动触发一次全库扫描，优先于环境变量 <code class="mono">EMBYNEXT_SCAN_ON_START</code>。
              </p>
            </div>
            <div class="ad-setting-control inline">
              <n-switch v-model:value="form.scanOnStart" size="small" aria-label="启动时自动扫描" />
              <span class="ad-setting-hint">{{ form.scanOnStart ? '已开启（下次启动生效）' : '已关闭' }}</span>
            </div>
          </div>
        </div>

        <div class="ad-panel-foot ad-settings-foot">
          <span class="ad-dim">可编辑字段：{{ (data.editable || []).join(' / ') }}</span>
          <span class="ad-toolbar-spacer" />
          <button class="ad-btn" type="button" :disabled="!dirty || saving" @click="resetForm">恢复当前值</button>
          <button class="ad-btn primary" type="button" :disabled="saving || !dirty" @click="save">
            <span v-if="saving" class="spinner" />
            {{ saving ? '保存中…' : '保存设置' }}
          </button>
        </div>
      </section>

      <section class="ad-panel ad-mt">
        <div class="ad-panel-head">
          <h2><AppIcon name="terminal" size="sm" /> 启动配置（只读）</h2>
          <span class="ad-dim">由启动参数 / 环境变量决定</span>
        </div>
        <dl class="ad-kv-grid">
          <div v-for="[k, v] in systemRows" :key="k" class="ad-kv" :class="{ wide: k === '数据目录' || k === '服务 ID' }">
            <dt>{{ k }}</dt>
            <dd class="mono">{{ v }}</dd>
          </div>
        </dl>
        <div class="ad-panel-foot">
          监听地址、数据目录、内存软限制（GOMEMLIMIT）、扫描批量与媒体库根目录由服务启动参数 / 环境变量控制，不在后台修改；修改后重启服务生效。
        </div>
      </section>
    </template>
  </div>
</template>
