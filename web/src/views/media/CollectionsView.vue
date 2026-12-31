<script setup>
import { computed, reactive, ref } from 'vue'
import { api, movieQuery } from '@/api/client'
import { toast, toastError } from '@/stores/toast'
import { fmtDate, fmtNum } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'
import AppModal from '@/components/common/AppModal.vue'
import PageControls from '@/components/media/PageControls.vue'
import { usePagedList } from '@/composables/usePagedList'

const search = ref('')
const { rows: collections, load, loading, loadError, page, totalPages, onPage } = usePagedList(
  (paging, signal) => api('/Collections?' + movieQuery({ ...paging, SearchTerm: search.value.trim() }), { signal }),
  { size: 36, search },
)
const modal = reactive({ open: false, type: '', target: null, value: '', busy: false })

const modalTitle = computed(() => ({ create: '新建合集', rename: '重命名合集', delete: '删除合集' }[modal.type] || ''))
const modalDesc = computed(() => {
  if (modal.type === 'delete' && modal.target) {
    return `确定删除合集「${modal.target.Name}」？合集内的 ${modal.target.ChildCount || 0} 部影片不会被删除。`
  }
  if (modal.type === 'rename' && modal.target) return `为合集「${modal.target.Name}」设置新的名称。`
  if (modal.type === 'create') return '合集用于把相关影片整理成主题片单，可随时调整成员。'
  return ''
})
const modalConfirm = computed(() => ({ create: '创建', rename: '保存', delete: '删除' }[modal.type] || '确定'))

function openModal(type, target = null) {
  modal.type = type
  modal.target = target
  modal.value = type === 'rename' && target ? target.Name : ''
  modal.busy = false
  modal.open = true
}

function closeModal() {
  if (modal.busy) return
  modal.open = false
}

async function submitModal() {
  if (modal.busy) return
  if (modal.type === 'delete') {
    if (!modal.target) return
    modal.busy = true
    try {
      await api(`/Collections/${encodeURIComponent(modal.target.Id)}`, { method: 'DELETE' })
      toast('合集已删除')
      modal.open = false
      await load()
    } catch (err) {
      toastError(err)
    } finally {
      modal.busy = false
    }
    return
  }
  const name = modal.value.trim()
  if (!name) { toast('请输入合集名称', 'error'); return }
  modal.busy = true
  try {
    if (modal.type === 'create') {
      await api('/Collections?Name=' + encodeURIComponent(name), { method: 'POST' })
      toast('合集已创建')
    } else {
      await api(`/Collections/${encodeURIComponent(modal.target.Id)}?Name=` + encodeURIComponent(name), { method: 'POST' })
      toast('已重命名')
    }
    modal.open = false
    await load()
  } catch (err) {
    toastError(err)
  } finally {
    modal.busy = false
  }
}

</script>

<template>
  <div class="mc-page">
    <header class="mc-page-head">
      <div>
        <div class="mc-eyebrow">主题片单</div>
        <h1 class="mc-page-title">合集</h1>
        <p class="mc-page-sub">把相关影片整理成主题片单，可随时重命名、调整成员或删除</p>
      </div>
      <div class="mc-head-actions">
        <button class="mc-btn primary" type="button" @click="openModal('create')">
          <AppIcon name="plus" size="sm" /> 新建合集
        </button>
      </div>
    </header>

    <div class="mc-inline-search mc-collection-search">
      <AppIcon name="search" size="sm" />
      <input v-model="search" type="search" placeholder="搜索合集" aria-label="搜索合集" />
    </div>

    <div v-if="loading" class="mc-poster-grid" aria-hidden="true">
      <div v-for="i in 6" :key="i" class="mc-skeleton-card">
        <div class="mc-skeleton-poster" />
        <div class="mc-skeleton-line" />
        <div class="mc-skeleton-line short" />
      </div>
    </div>

    <div v-else-if="loadError" class="mc-empty">
      <div class="mc-empty-icon"><AppIcon name="alert" size="lg" /></div>
      <div class="mc-empty-title">加载失败</div>
      <div class="mc-empty-desc">{{ loadError }}</div>
      <button class="mc-btn" type="button" @click="load">重试</button>
    </div>

    <div v-else-if="!collections.length" class="mc-empty">
      <div class="mc-empty-icon"><AppIcon name="layers" size="lg" /></div>
      <div class="mc-empty-title">{{ search ? '没有匹配的合集' : '还没有合集' }}</div>
      <div class="mc-empty-desc">创建第一个合集，把喜欢的影片整理成主题片单。</div>
      <button class="mc-btn primary" type="button" @click="openModal('create')">
        <AppIcon name="plus" size="sm" /> 新建合集
      </button>
    </div>

    <div v-else class="mc-collection-list">
      <article v-for="c in collections" :key="c.Id" class="mc-collection-card">
        <router-link class="mc-collection-main" :to="`/collection/${encodeURIComponent(c.Id)}`">
          <span class="mc-collection-tile"><AppIcon name="layers" /></span>
          <span class="mc-collection-copy">
            <span class="mc-collection-name">{{ c.Name }}</span>
            <span class="mc-collection-meta">
              {{ fmtNum(c.ChildCount) }} 部影片<template v-if="c.DateCreated"> · 创建于 {{ fmtDate(c.DateCreated) }}</template>
            </span>
          </span>
        </router-link>
        <div class="mc-collection-actions">
          <router-link class="mc-icon-btn bordered" :to="`/collection/${encodeURIComponent(c.Id)}`" title="打开合集" aria-label="打开合集">
            <AppIcon name="arrowRight" size="sm" />
          </router-link>
          <button class="mc-icon-btn bordered" type="button" title="重命名" aria-label="重命名合集" @click="openModal('rename', c)">
            <AppIcon name="edit" size="sm" />
          </button>
          <button class="mc-icon-btn bordered danger" type="button" title="删除" aria-label="删除合集" @click="openModal('delete', c)">
            <AppIcon name="trash" size="sm" />
          </button>
        </div>
      </article>
    </div>

    <PageControls :page="page" :pages="totalPages" :loading="loading" @page="onPage" />

    <AppModal
      :open="modal.open"
      :title="modalTitle"
      :desc="modalDesc"
      :confirm-text="modalConfirm"
      :danger="modal.type === 'delete'"
      :busy="modal.busy"
      @cancel="closeModal"
      @confirm="submitModal"
    >
      <input
        v-if="modal.type !== 'delete'"
        v-model="modal.value"
        class="mc-input"
        type="text"
        :placeholder="modal.type === 'rename' ? '新的合集名称' : '合集名称'"
        maxlength="80"
        @keyup.enter="submitModal"
      />
    </AppModal>
  </div>
</template>
