<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api, currentUserId, imageURL, isAdmin } from '@/api/client'
import { on } from '@/stores/events'
import { toastError } from '@/stores/toast'
import { fmtNum, fmtRuntime } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'
import PosterCard from '@/components/media/PosterCard.vue'
import horizon from '@/assets/horizon.webp'

const loading = ref(true)
const loadError = ref('')
const views = ref([])
const latest = ref([])
const heroIndex = ref(0)
const imageFailed = ref(false)
const saving = ref(false)
const shelf = ref(null)
const atStart = ref(true)
const atEnd = ref(false)
const libraries = computed(() => views.value.filter(v => v.CollectionType !== 'boxsets'))
const total = computed(() => libraries.value.reduce((n, v) => n + Number(v.RecursiveItemCount || 0), 0))
const featured = computed(() => {
  const backdrops = latest.value.filter(it => it.BackdropImageTags?.length)
  return (backdrops.length ? backdrops : latest.value).slice(0, 5)
})
const hero = computed(() => featured.value[heroIndex.value])
const artwork = computed(() => {
  const item = hero.value
  if (imageFailed.value || !item) return horizon
  if (item.BackdropImageTags?.length) return imageURL(item.Id, 'Backdrop', 1600, 0)
  if (item.ImageTags?.Thumb) return imageURL(item.Id, 'Thumb', 1280)
  if (item.ImageTags?.Primary) return imageURL(item.Id, 'Primary', 720)
  return horizon
})
const portrait = computed(() => artwork.value !== horizon && !hero.value.BackdropImageTags?.length && !hero.value.ImageTags?.Thumb)
const favorite = computed(() => !!hero.value?.UserData?.IsFavorite)
const meta = computed(() => {
  const item = hero.value
  if (!item) return []
  return [item.ProductionYear || item.PremiereDate?.slice(0, 4),
    item.RunTimeTicks && fmtRuntime(item.RunTimeTicks), item.Genres?.slice(0, 3).join(' / ')].filter(Boolean)
})

watch(hero, () => { imageFailed.value = false })
function step(delta) {
  heroIndex.value = (heroIndex.value + delta + featured.value.length) % featured.value.length
}

async function toggleFavorite() {
  if (saving.value || !hero.value) return
  const item = hero.value
  saving.value = true
  try {
    const data = await api(`/Users/${currentUserId.value}/FavoriteItems/${item.Id}`, { method: favorite.value ? 'DELETE' : 'POST' })
    item.UserData = { ...item.UserData, ...data }
  } catch (err) { toastError(err) }
  finally { saving.value = false }
}

function measureShelf() {
  const el = shelf.value
  if (!el) return
  atStart.value = el.scrollLeft < 2
  atEnd.value = el.scrollWidth - el.scrollLeft - el.clientWidth < 2
}
function slide(direction) {
  shelf.value.scrollBy({ left: direction * shelf.value.clientWidth * 0.9 })
}

const request = new AbortController()
async function load() {
  loading.value = true
  loadError.value = ''
  const prefix = '/Users/' + currentUserId.value
  const options = { signal: request.signal }
  try {
    const [libraryData, recent] = await Promise.all([
      api(prefix + '/Views', options),
      api(prefix + '/Items/Latest?Limit=18&Fields=Overview', options),
    ])
    views.value = libraryData?.Items || []
    latest.value = Array.isArray(recent) ? recent : []
  } catch (err) {
    if (!request.signal.aborted) loadError.value = err.message || '加载失败'
  } finally { loading.value = false }
}

const unsubscribe = on('user-data', change => {
  const item = latest.value.find(it => String(it.Id) === String(change.ItemId))
  if (item) item.UserData = { ...item.UserData, ...change }
})
watch(shelf, measureShelf, { flush: 'post' })
onMounted(() => {
  load()
  window.addEventListener('resize', measureShelf)
})
onBeforeUnmount(() => {
  request.abort()
  unsubscribe()
  window.removeEventListener('resize', measureShelf)
})
</script>

<template>
  <div class="home-page">
    <section class="spotlight" aria-label="精选影片">
      <Transition name="hero-fade">
        <img v-if="!loading" :key="artwork" class="spotlight-art" :class="{ portrait }"
          :src="artwork" fetchpriority="high" alt="" @error="imageFailed = true" />
      </Transition>
      <div class="spotlight-content">
        <div v-if="loading" class="spotlight-copy" aria-label="正在载入">
          <div class="mc-skeleton-line w120" /><div class="mc-skeleton-title" /><div class="mc-skeleton-line" />
        </div>
        <div v-else-if="hero" :key="hero.Id" class="spotlight-copy" aria-live="polite">
          <div class="spotlight-kicker">入库精选</div>
          <h1 :title="hero.Name">{{ hero.Name }}</h1>
          <div v-if="hero.CommunityRating || meta.length" class="spotlight-meta">
            <strong v-if="hero.CommunityRating"><AppIcon name="star" size="sm" /> {{ Number(hero.CommunityRating).toFixed(1) }}</strong>
            <span v-for="value in meta" :key="value">{{ value }}</span>
          </div>
          <p v-if="hero.Overview">{{ hero.Overview }}</p>
          <div class="spotlight-actions">
            <router-link class="mc-btn primary lg" :to="'/item/' + hero.Id">
              <AppIcon name="info" /> 查看详情
            </router-link>
            <button class="mc-btn glass lg" :class="{ active: favorite }" :aria-pressed="favorite" :disabled="saving" @click="toggleFavorite">
              <AppIcon name="heart" /> {{ favorite ? '已收藏' : '收藏' }}
            </button>
          </div>
        </div>
        <div v-else class="spotlight-copy">
          <h1>{{ loadError ? '无法加载媒体库' : '媒体库暂无影片' }}</h1>
          <p>{{ loadError || (isAdmin ? '扫描媒体库后，你的影片会出现在这里。' : '请联系管理员添加影片。') }}</p>
          <div class="spotlight-actions">
            <button v-if="loadError" class="mc-btn primary lg" @click="load">重新加载</button>
            <router-link v-else-if="isAdmin" class="mc-btn primary lg" to="/admin/scans">前往扫描任务 <AppIcon name="arrowRight" /></router-link>
          </div>
        </div>
        <div v-if="featured.length > 1" class="spotlight-controls">
          <div class="spotlight-pages">
            <button v-for="(it, index) in featured" :key="it.Id" :aria-pressed="index === heroIndex"
              :aria-label="'切换到 ' + it.Name" @click="heroIndex = index" />
          </div>
          <button class="mc-icon-btn bordered" aria-label="上一部精选" @click="step(-1)"><AppIcon name="chevronLeft" /></button>
          <button class="mc-icon-btn bordered" aria-label="下一部精选" @click="step(1)"><AppIcon name="chevronRight" /></button>
        </div>
      </div>
    </section>

    <div class="mc-page home-content">
      <section v-if="loading || latest.length" class="mc-section">
        <div class="mc-section-head">
          <router-link to="/movies?sort=DateCreated&order=Descending" class="shelf-title">
            <h2>最近入库</h2><AppIcon name="chevronRight" />
          </router-link>
          <div v-if="!atStart || !atEnd" class="shelf-nav">
            <button class="mc-icon-btn" :disabled="atStart" aria-label="向左浏览" @click="slide(-1)"><AppIcon name="chevronLeft" /></button>
            <button class="mc-icon-btn" :disabled="atEnd" aria-label="向右浏览" @click="slide(1)"><AppIcon name="chevronRight" /></button>
          </div>
        </div>
        <div v-if="loading" class="poster-shelf" aria-hidden="true">
          <div v-for="i in 8" :key="i" class="mc-skeleton-poster" />
        </div>
        <div v-else ref="shelf" class="poster-shelf" @scroll.passive="measureShelf">
          <PosterCard v-for="item in latest" :key="item.Id" :item="item" />
        </div>
      </section>

      <section v-if="views.length" class="mc-section">
        <div class="mc-section-head">
          <h2>我的媒体库</h2>
          <router-link class="mc-text-link" to="/movies">全部 {{ fmtNum(total) }} 部影片 <AppIcon name="arrowRight" size="sm" /></router-link>
        </div>
        <div class="mc-library-grid">
          <router-link v-for="lib in views" :key="lib.Id" class="mc-library-card"
            :to="lib.CollectionType === 'boxsets' ? '/collections' : { name: 'library', params: { id: lib.Id }, query: { name: lib.Name } }">
            <span class="mc-library-icon"><AppIcon :name="lib.CollectionType === 'boxsets' ? 'layers' : 'film'" /></span>
            <span class="mc-library-copy">
              <span class="mc-library-name">{{ lib.Name }}</span>
              <span class="mc-library-meta">{{ lib.CollectionType === 'boxsets' ? fmtNum(lib.ChildCount) + ' 个合集' : fmtNum(lib.RecursiveItemCount) + ' 部影片' }}</span>
            </span>
            <AppIcon name="chevronRight" size="sm" class="mc-library-arrow" />
          </router-link>
        </div>
      </section>
    </div>
  </div>
</template>

<style src="@/styles/home.css"></style>
