<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api, movieQuery } from '@/api/client'
import { toastError } from '@/stores/toast'
import { fmtNum, initialOf } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const LIMIT = 60
const route = useRoute()

const q = ref(String(route.query.q || ''))
const loading = ref(false)
const error = ref('')
const state = reactive({ items: [], total: null, start: 0, done: false })

let seq = 0
let debounceTimer = null

const initialLoading = computed(() => state.total === null && loading.value && !error.value)
const kindLabels = { actor: '演员', director: '导演', writer: '编剧' }

function kindText(p) {
  const kinds = (p.kinds || []).map((k) => kindLabels[String(k).toLowerCase()] || k)
  return kinds.length ? kinds.join(' / ') : '演员'
}

function clearTimer() {
  clearTimeout(debounceTimer)
  debounceTimer = null
}

async function loadMore() {
  if (loading.value || state.done) return
  const mySeq = seq
  loading.value = true
  error.value = ''
  try {
    const qs = movieQuery({
      Q: q.value.trim(),
      StartIndex: state.start,
      Limit: LIMIT,
    })
    const res = await api(`/EmbyNext/Facets?${qs}`)
    if (mySeq !== seq) return
    const page = (res && res.people) || { items: [], total: 0 }
    const list = page.items || []
    state.total = Number(page.total || 0)
    if (list.length) state.items.push(...list)
    state.start += list.length
    if (!list.length || state.start >= state.total || list.length < LIMIT) state.done = true
  } catch (err) {
    if (mySeq !== seq) return
    if (err && !err.handled) toastError(err)
    error.value = (err && err.message) || '加载失败'
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

function reload() {
  clearTimer()
  seq++
  state.items = []
  state.total = null
  state.start = 0
  state.done = false
  loading.value = false
  error.value = ''
  loadMore()
}

function submitSearch() {
  reload()
}

function clearSearch() {
  q.value = ''
  reload()
}

watch(q, () => {
  clearTimer()
  debounceTimer = setTimeout(reload, 350)
})

onMounted(loadMore)
onBeforeUnmount(() => {
  clearTimer()
  seq++
})
</script>

<template>
  <div class="mc-page">
    <header class="mc-page-head">
      <div>
        <div class="mc-eyebrow">影人目录</div>
        <h1 class="mc-page-title">演员</h1>
        <p class="mc-page-sub">按作品数量浏览演职人员，点击任意影人查看其全部作品</p>
      </div>
      <div v-if="state.total !== null" class="mc-head-count">
        <span class="mc-head-count-num">{{ fmtNum(state.total) }}</span>
        <span class="mc-head-count-label">位影人</span>
      </div>
    </header>

    <div class="mc-toolbar">
      <div class="mc-toolbar-row">
        <form class="mc-inline-search" role="search" @submit.prevent="submitSearch">
          <AppIcon name="search" size="sm" />
          <input v-model="q" type="search" placeholder="搜索演员姓名" aria-label="搜索演员" autocomplete="off" />
          <button class="mc-search-apply" type="submit">搜索</button>
        </form>
        <span class="mc-toolbar-spacer" />
        <span class="mc-result-status">
          <template v-if="state.total !== null">
            已加载 {{ fmtNum(state.items.length) }} / {{ fmtNum(state.total) }}
          </template>
        </span>
      </div>
    </div>

    <div v-if="initialLoading" class="mc-people-grid" aria-hidden="true">
      <div v-for="i in 12" :key="i" class="mc-skeleton-person">
        <div class="mc-skeleton-avatar" />
        <div class="mc-skeleton-lines">
          <div class="mc-skeleton-line" />
          <div class="mc-skeleton-line short" />
        </div>
      </div>
    </div>

    <div v-else-if="error && !state.items.length" class="mc-empty">
      <div class="mc-empty-icon"><AppIcon name="alert" size="lg" /></div>
      <div class="mc-empty-title">加载失败</div>
      <div class="mc-empty-desc">{{ error }}</div>
      <button class="mc-btn primary" type="button" @click="reload">重新加载</button>
    </div>

    <div v-else-if="!state.items.length && !loading" class="mc-empty">
      <div class="mc-empty-icon"><AppIcon name="users" size="lg" /></div>
      <div class="mc-empty-title">没有找到影人</div>
      <div class="mc-empty-desc">{{ q ? '尝试更换关键字，或清空搜索查看全部演员。' : '导入带演职人员信息的 NFO 后，会在这里汇总显示。' }}</div>
      <button v-if="q" class="mc-btn" type="button" @click="clearSearch">清空搜索</button>
    </div>

    <template v-else>
      <div class="mc-people-grid">
        <router-link
          v-for="p in state.items"
          :key="p.id"
          class="mc-person clickable"
          :to="{ name: 'person', params: { personId: 'p' + p.id }, query: { name: p.name } }"
        >
          <span class="mc-person-avatar">{{ initialOf(p.name) }}</span>
          <span class="mc-person-copy">
            <span class="mc-person-name">{{ p.name }}</span>
            <span class="mc-person-role">{{ kindText(p) }} · {{ fmtNum(p.movieCount) }} 部作品</span>
          </span>
          <AppIcon name="chevronRight" size="sm" class="mc-person-arrow" />
        </router-link>
      </div>

      <div v-if="error" class="mc-inline-error">
        <span>{{ error }}</span>
        <button class="mc-link-btn" type="button" @click="loadMore">重试</button>
      </div>

      <div class="mc-more">
        <button
          v-if="!state.done"
          class="mc-btn glass"
          type="button"
          :disabled="loading"
          @click="loadMore"
        >
          <span v-if="loading" class="spinner" />
          {{ loading ? '加载中…' : '加载更多演员' }}
        </button>
        <span v-else class="mc-more-done">已显示全部 {{ fmtNum(state.total) }} 位影人</span>
      </div>
    </template>
  </div>
</template>
