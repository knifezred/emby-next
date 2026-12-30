<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, currentUserId, imageURL } from '@/api/client'
import { toast, toastError } from '@/stores/toast'
import { fmtDate } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'
import AppModal from '@/components/common/AppModal.vue'
import PosterCard from '@/components/media/PosterCard.vue'

const route = useRoute()
const router = useRouter()
const uid = computed(() => currentUserId.value)
const cid = computed(() => String(route.params.id))

const loading = ref(true)
const loadError = ref('')
const col = ref(null)
const members = ref([])
const searchTerm = ref('')
const searching = ref(false)
const searchDone = ref(false)
const results = ref([])
const addingId = ref('')
const deleteOpen = ref(false)
const deleting = ref(false)

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const [collection, list] = await Promise.all([
      api(`/Users/${uid.value}/Items/${encodeURIComponent(cid.value)}`),
      api(`/Collections/${encodeURIComponent(cid.value)}/Items?Limit=500`),
    ])
    col.value = collection
    members.value = (list && list.Items) || []
  } catch (err) {
    if (err && !err.handled) toastError(err)
    loadError.value = (err && err.message) || '加载失败'
  } finally {
    loading.value = false
  }
}

async function loadMembers() {
  const list = await api(`/Collections/${encodeURIComponent(cid.value)}/Items?Limit=500`)
  members.value = (list && list.Items) || []
}

async function searchMovies() {
  const q = searchTerm.value.trim()
  if (!q) return
  searching.value = true
  searchDone.value = false
  try {
    const res = await api(`/Users/${uid.value}/Items?SearchTerm=${encodeURIComponent(q)}&Recursive=true&IncludeItemTypes=Movie&Limit=12`)
    results.value = (res && res.Items) || []
    searchDone.value = true
  } catch (err) {
    toastError(err)
  } finally {
    searching.value = false
  }
}

async function addMovie(item) {
  addingId.value = String(item.Id)
  try {
    await api(`/Collections/${encodeURIComponent(cid.value)}/Items?Ids=${encodeURIComponent(item.Id)}`, { method: 'POST' })
    toast('已加入合集')
    await loadMembers()
  } catch (err) {
    toastError(err)
  } finally {
    addingId.value = ''
  }
}

async function removeMovie(item) {
  try {
    await api(`/Collections/${encodeURIComponent(cid.value)}/Items?Ids=${encodeURIComponent(item.Id)}`, { method: 'DELETE' })
    toast('已移出合集')
    await loadMembers()
  } catch (err) {
    toastError(err)
  }
}

async function confirmDelete() {
  if (deleting.value) return
  deleting.value = true
  try {
    await api(`/Collections/${encodeURIComponent(cid.value)}`, { method: 'DELETE' })
    toast('合集已删除')
    router.replace('/collections')
  } catch (err) {
    toastError(err)
  } finally {
    deleting.value = false
    deleteOpen.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="mc-page">
    <div class="mc-collection-top">
      <router-link class="mc-back-btn" to="/collections">
        <AppIcon name="arrowLeft" size="sm" /> 合集列表
      </router-link>
    </div>

    <div v-if="loading" class="detail-loading"><span class="spinner" /><span>加载合集…</span></div>

    <div v-else-if="loadError || !col" class="mc-empty">
      <div class="mc-empty-icon"><AppIcon name="alert" size="lg" /></div>
      <div class="mc-empty-title">合集加载失败</div>
      <div class="mc-empty-desc">{{ loadError || '未找到该合集' }}</div>
      <button class="mc-btn" type="button" @click="load">重试</button>
    </div>

    <template v-else>
      <section class="mc-collection-hero">
        <span class="mc-collection-hero-icon"><AppIcon name="layers" size="lg" /></span>
        <div class="mc-collection-hero-copy">
          <div class="mc-eyebrow">合集</div>
          <h1>{{ col.Name }}</h1>
          <p>{{ members.length }} 部影片<template v-if="col.DateCreated"> · 创建于 {{ fmtDate(col.DateCreated) }}</template></p>
        </div>
        <button class="mc-btn danger-outline" type="button" @click="deleteOpen = true">
          <AppIcon name="trash" size="sm" /> 删除合集
        </button>
      </section>

      <div class="mc-toolbar collection-add-bar">
        <form class="mc-inline-search" role="search" @submit.prevent="searchMovies">
          <AppIcon name="search" size="sm" />
          <input
            v-model="searchTerm"
            type="search"
            placeholder="搜索影片标题 / 番号 / 演员以加入"
            aria-label="搜索要加入合集的影片"
            autocomplete="off"
          />
          <button class="mc-search-apply" type="submit">{{ searching ? '搜索中…' : '搜索添加' }}</button>
        </form>
        <span class="mc-toolbar-spacer" />
        <span class="mc-result-status">{{ members.length }} 部影片</span>
      </div>

      <div v-if="searchDone" class="mc-add-results">
        <div v-if="!results.length" class="mc-add-empty">没有匹配的影片</div>
        <div v-for="it in results" :key="it.Id" class="mc-add-row">
          <div class="mc-add-thumb">
            <img :src="imageURL(it.Id, 'Primary', 96)" loading="lazy" decoding="async" alt="" />
          </div>
          <div class="mc-add-copy">
            <div class="mc-add-title">{{ it.Name }}</div>
            <div class="mc-add-sub">{{ [it.ProductionYear, it.PremiereDate ? String(it.PremiereDate).slice(0, 10) : ''].filter(Boolean).join(' · ') }}</div>
          </div>
          <button
            class="mc-btn small primary"
            type="button"
            :disabled="addingId === String(it.Id)"
            @click="addMovie(it)"
          >
            <AppIcon name="plus" size="sm" /> {{ addingId === String(it.Id) ? '加入中…' : '加入合集' }}
          </button>
        </div>
      </div>

      <div v-if="!members.length" class="mc-empty">
        <div class="mc-empty-icon"><AppIcon name="film" size="lg" /></div>
        <div class="mc-empty-title">合集里还没有影片</div>
        <div class="mc-empty-desc">在上方搜索影片并加入这个合集。</div>
      </div>

      <div v-else class="mc-poster-grid">
        <div v-for="it in members" :key="it.Id" class="mc-collection-member">
          <PosterCard :item="it" />
          <button class="mc-member-remove" type="button" @click="removeMovie(it)">
            <AppIcon name="x" size="sm" /> 移出合集
          </button>
        </div>
      </div>
    </template>

    <AppModal
      :open="deleteOpen"
      title="删除合集"
      :desc="col ? `确定删除合集「${col.Name}」？影片本身不会被删除。` : ''"
      confirm-text="删除"
      danger
      :busy="deleting"
      @cancel="deleteOpen = false"
      @confirm="confirmDelete"
    />
  </div>
</template>
