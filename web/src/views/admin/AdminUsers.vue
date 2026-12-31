<script setup>
import { computed, h, onMounted, reactive, ref } from 'vue'
import { NDataTable, NInput, NModal } from 'naive-ui'
import { api } from '@/api/client'
import { toast, toastError } from '@/stores/toast'
import { fmtTime } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const loading = ref(true)
const loadError = ref('')
const users = ref([])

const modal = reactive({
  open: false,
  type: 'create',
  user: null,
  name: '',
  password: '',
  isAdmin: false,
  busy: false,
})

const modalTitle = computed(() => ({ create: '新增账号', password: '重置密码', delete: '删除用户' }[modal.type] || ''))
const modalConfirm = computed(() => ({ create: '创建账号', password: '重置密码', delete: '删除用户' }[modal.type] || '确定'))

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const data = await api('/EmbyNext/Admin/Users')
    users.value = Array.isArray(data) ? data : []
  } catch (err) {
    if (err && !err.handled) toastError(err)
    loadError.value = (err && err.message) || '加载失败'
  } finally {
    loading.value = false
  }
}

function openCreate() {
  Object.assign(modal, { open: true, type: 'create', user: null, name: '', password: '', isAdmin: false, busy: false })
}

function openReset(row) {
  Object.assign(modal, { open: true, type: 'password', user: row, name: '', password: '', isAdmin: false, busy: false })
}

function openDelete(row) {
  Object.assign(modal, { open: true, type: 'delete', user: row, name: '', password: '', isAdmin: false, busy: false })
}

function closeModal() {
  if (modal.busy) return
  modal.open = false
}

async function submitModal() {
  if (modal.busy) return
  if (modal.type === 'create') {
    const name = modal.name.trim()
    if (!name || !modal.password) { toast('请输入用户名和密码', 'error'); return }
    if (modal.password.length < 8) { toast('密码至少 8 位', 'error'); return }
    modal.busy = true
    try {
      await api('/EmbyNext/Admin/Users', {
        method: 'POST',
        body: { Name: name, Password: modal.password, IsAdmin: modal.isAdmin },
      })
      toast('账号已创建', 'success')
      modal.open = false
      await load()
    } catch (err) {
      toastError(err)
    } finally {
      modal.busy = false
    }
    return
  }
  if (modal.type === 'password') {
    if (!modal.password) { toast('请输入新密码', 'error'); return }
    if (modal.password.length < 8) { toast('新密码至少 8 位', 'error'); return }
    modal.busy = true
    try {
      await api(`/EmbyNext/Admin/Users/${modal.user.id}/Password`, {
        method: 'POST',
        body: { Password: modal.password },
      })
      toast('密码已更新，已撤销其旧会话', 'success')
      modal.open = false
      await load()
    } catch (err) {
      toastError(err)
    } finally {
      modal.busy = false
    }
    return
  }
  if (modal.type === 'delete') {
    modal.busy = true
    try {
      await api(`/EmbyNext/Admin/Users/${modal.user.id}`, { method: 'DELETE' })
      toast('用户已删除', 'success')
      modal.open = false
      await load()
    } catch (err) {
      toastError(err)
    } finally {
      modal.busy = false
    }
  }
}

const columns = computed(() => [
  { title: 'ID', key: 'id', width: 70, render: (row) => h('span', { class: 'mono' }, row.id) },
  { title: '用户名', key: 'name', minWidth: 140, render: (row) => h('span', { class: 'ad-cell-strong' }, row.name) },
  {
    title: '角色',
    key: 'isAdmin',
    width: 104,
    render: (row) => h('span', { class: ['ad-tag', row.isAdmin ? 'accent' : 'plain'] }, row.isAdmin ? '管理员' : '普通成员'),
  },
  { title: '创建时间', key: 'createdAt', width: 160, render: (row) => h('span', { class: 'mono ad-dim' }, fmtTime(row.createdAt) || '—') },
  { title: '最近登录', key: 'lastLoginAt', width: 160, render: (row) => h('span', { class: 'mono ad-dim' }, fmtTime(row.lastLoginAt) || '—') },
  {
    title: '操作',
    key: 'actions',
    width: 190,
    render: (row) => h('div', { class: 'ad-row-actions' }, [
      h('button', { class: 'ad-btn tiny', type: 'button', onClick: () => openReset(row) }, '重置密码'),
      h('button', { class: 'ad-btn tiny danger', type: 'button', onClick: () => openDelete(row) }, '删除'),
    ]),
  },
])

onMounted(load)
</script>

<template>
  <div class="ad-page">
    <header class="ad-page-head">
      <div>
        <h1>账号管理</h1>
        <p>媒体中心与后台共用账号；仅管理员可访问媒体管理中心</p>
      </div>
      <div class="ad-head-actions">
        <button class="ad-btn primary" type="button" @click="openCreate">
          <AppIcon name="plus" size="sm" /> 新增账号
        </button>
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

    <div v-else class="ad-panel">
      <n-data-table
        :columns="columns"
        :data="users"
        :pagination="users.length > 40 ? { pageSize: 40, pageSlot: 5 } : false"
        :loading="loading"
        :bordered="false"
        :single-line="true"
        :scroll-x="880"
        :row-key="(row) => row.id"
        size="small"
      />
      <div class="ad-panel-foot">
        重置密码、删除账号会立即撤销该账号的全部旧会话；删除账号同时移除其收藏与已看记录。
      </div>
    </div>

    <n-modal
      v-model:show="modal.open"
      preset="card"
      :title="modalTitle"
      :bordered="false"
      :mask-closable="!modal.busy"
      :closable="!modal.busy"
      :style="{ width: 'min(420px, calc(100vw - 32px))' }"
      @mask-click="closeModal"
    >
      <div class="ad-modal-form">
        <template v-if="modal.type === 'create'">
          <label class="ad-field">
            <span>用户名</span>
            <n-input v-model:value="modal.name" placeholder="输入用户名" autocomplete="off" />
          </label>
          <label class="ad-field">
            <span>密码</span>
            <n-input
              v-model:value="modal.password"
              type="password"
              show-password-on="click"
              placeholder="输入初始密码"
              autocomplete="new-password"
              @keydown.enter="submitModal"
            />
          </label>
          <label class="ad-check">
            <input v-model="modal.isAdmin" type="checkbox" />
            <span>管理员（可访问媒体管理中心）</span>
          </label>
        </template>

        <template v-else-if="modal.type === 'password'">
          <p class="ad-modal-desc">为账号「{{ modal.user && modal.user.name }}」设置新密码，保存后该账号所有旧会话将被注销。</p>
          <label class="ad-field">
            <span>新密码</span>
            <n-input
              v-model:value="modal.password"
              type="password"
              show-password-on="click"
              placeholder="输入新密码"
              autocomplete="new-password"
              @keydown.enter="submitModal"
            />
          </label>
        </template>

        <template v-else>
          <p class="ad-modal-desc">确定删除用户「{{ modal.user && modal.user.name }}」？其收藏与已看记录将一并移除，且无法恢复。</p>
        </template>
      </div>

      <template #footer>
        <div class="ad-modal-actions">
          <button class="ad-btn" type="button" :disabled="modal.busy" @click="closeModal">取消</button>
          <button class="ad-btn" :class="modal.type === 'delete' ? 'danger-solid' : 'primary'" type="button" :disabled="modal.busy" @click="submitModal">
            <span v-if="modal.busy" class="spinner" />
            {{ modal.busy ? '处理中…' : modalConfirm }}
          </button>
        </div>
      </template>
    </n-modal>
  </div>
</template>
