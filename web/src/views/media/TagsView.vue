<script setup>
import { computed, onMounted, ref, shallowRef, watch } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/api/client'
import { toastError } from '@/stores/toast'
import { fmtNum } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'
import PageControls from '@/components/media/PageControls.vue'

const router = useRouter()

const loading = ref(true)
const error = ref('')
const facets = shallowRef({ genres: [], tags: [], counts: { genres: 0, tags: 0 } })
const filter = ref('')
const pageSize = 60
const genrePage = ref(1)
const tagPage = ref(1)
watch(filter, () => { genrePage.value = tagPage.value = 1 })

const genres = computed(() => {
  const q = filter.value.trim().toLowerCase()
  const list = facets.value.genres || []
  return q ? list.filter((it) => String(it.name || '').toLowerCase().includes(q)) : list
})
const tags = computed(() => {
  const q = filter.value.trim().toLowerCase()
  const list = facets.value.tags || []
  return q ? list.filter((it) => String(it.name || '').toLowerCase().includes(q)) : list
})
const hasAny = computed(() => genres.value.length > 0 || tags.value.length > 0)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const data = await api('/EmbyNext/Facets?Limit=1')
    facets.value = {
      genres: (data && data.genres) || [],
      tags: (data && data.tags) || [],
      counts: (data && data.counts) || { genres: 0, tags: 0 },
    }
  } catch (err) {
    if (err && !err.handled) toastError(err)
    error.value = (err && err.message) || '加载失败'
  } finally {
    loading.value = false
  }
}

function openGenre(name) {
  router.push({ name: 'movies', query: { genre: name } })
}

function openTag(name) {
  router.push({ name: 'search', query: { q: name } })
}

onMounted(load)
</script>

<template>
  <div class="mc-page">
    <header class="mc-page-head">
      <div>
        <div class="mc-eyebrow">分类索引</div>
        <h1 class="mc-page-title">标签</h1>
      </div>
      <div v-if="!loading" class="mc-head-count">
        <span class="mc-head-count-num">{{ fmtNum(facets.counts.genres + facets.counts.tags) }}</span>
        <span class="mc-head-count-label">个分类</span>
      </div>
    </header>

    <div class="mc-toolbar">
      <div class="mc-toolbar-row">
        <div class="mc-inline-search">
          <AppIcon name="search" size="sm" />
          <input
            v-model="filter"
            type="search"
            placeholder="过滤类型或标签名称"
            aria-label="过滤类型或标签"
            autocomplete="off"
          />
        </div>
        <span class="mc-toolbar-spacer" />
        <button v-if="filter" class="mc-link-btn" type="button" @click="filter = ''">清除过滤</button>
      </div>
    </div>

    <div v-if="loading" class="mc-facet-skeleton" aria-hidden="true">
      <div v-for="i in 12" :key="i" class="mc-skeleton-chip" />
    </div>

    <div v-else-if="error" class="mc-empty">
      <div class="mc-empty-icon"><AppIcon name="alert" size="lg" /></div>
      <div class="mc-empty-title">加载失败</div>
      <div class="mc-empty-desc">{{ error }}</div>
      <button class="mc-btn primary" type="button" @click="load">重新加载</button>
    </div>

    <div v-else-if="!hasAny" class="mc-empty">
      <div class="mc-empty-icon"><AppIcon name="bookmark" size="lg" /></div>
      <div class="mc-empty-title">{{ filter ? '没有匹配的分类' : '暂无分类数据' }}</div>
      <div class="mc-empty-desc">{{ filter ? '尝试更换过滤关键字。' : '导入带类型与标签的 NFO 元数据后，会在这里汇总显示。' }}</div>
      <button v-if="filter" class="mc-btn" type="button" @click="filter = ''">清除过滤</button>
    </div>

    <template v-else>
      <section v-if="genres.length" class="mc-facet-section">
        <div class="mc-section-head">
          <h2>类型 <span class="mc-facet-head-count">{{ fmtNum(genres.length) }}</span></h2>
          <p>点击类型查看该类型下的全部影片</p>
        </div>
        <div class="mc-facet-grid">
          <button
            v-for="g in genres.slice((genrePage - 1) * pageSize, genrePage * pageSize)"
            :key="g.name"
            class="mc-facet-pill"
            type="button"
            @click="openGenre(g.name)"
          >
            <span class="mc-facet-name">{{ g.name }}</span>
            <span class="mc-facet-count">{{ fmtNum(g.count) }}</span>
          </button>
        </div>
        <PageControls :page="genrePage" :pages="Math.ceil(genres.length / pageSize)" @page="genrePage = $event" />
      </section>

      <section v-if="tags.length" class="mc-facet-section">
        <div class="mc-section-head">
          <h2>标签 <span class="mc-facet-head-count">{{ fmtNum(tags.length) }}</span></h2>
          <p>点击标签检索包含该标签的影片</p>
        </div>
        <div class="mc-facet-grid">
          <button
            v-for="t in tags.slice((tagPage - 1) * pageSize, tagPage * pageSize)"
            :key="t.name"
            class="mc-facet-pill"
            type="button"
            @click="openTag(t.name)"
          >
            <span class="mc-facet-name">{{ t.name }}</span>
            <span class="mc-facet-count">{{ fmtNum(t.count) }}</span>
          </button>
        </div>
        <PageControls :page="tagPage" :pages="Math.ceil(tags.length / pageSize)" @page="tagPage = $event" />
      </section>
    </template>
  </div>
</template>
