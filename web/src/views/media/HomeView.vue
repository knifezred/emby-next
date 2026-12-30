<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api, currentUserId, imageURL } from '@/api/client'
import { on } from '@/stores/events'
import { toastError } from '@/stores/toast'
import { fmtNum, fmtRuntime } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'
import PosterCard from '@/components/media/PosterCard.vue'

const uid = computed(() => currentUserId.value)
const loading = ref(true)
const loadError = ref('')
const views = ref([])
const latest = ref([])
const heroIndex = ref(0)
const backdropError = ref(false)

const libraries = computed(() => views.value.filter((v) => v.CollectionType !== 'boxsets'))
const collectionsView = computed(() => views.value.find((v) => v.CollectionType === 'boxsets'))
const totalMovies = computed(() => libraries.value.reduce((sum, v) => sum + Number(v.RecursiveItemCount || 0), 0))

const featured = computed(() => {
  const withBackdrop = latest.value.filter((it) => (it.BackdropImageTags || []).length > 0)
  const list = withBackdrop.length ? withBackdrop : latest.value
  return list.slice(0, 5)
})
const hero = computed(() => featured.value[Math.min(heroIndex.value, Math.max(featured.value.length - 1, 0))] || null)
const heroHasBackdrop = computed(() => !!(hero.value && (hero.value.BackdropImageTags || []).length))
const heroBackdrop = computed(() => (hero.value ? imageURL(hero.value.Id, 'Backdrop', 1600, 0) : ''))
const heroFavorite = computed(() => !!(hero.value && hero.value.UserData && hero.value.UserData.IsFavorite))

watch(heroIndex, () => { backdropError.value = false })

async function toggleHeroFavorite() {
  if (!hero.value) return
  const item = hero.value
  try {
    const data = await api(`/Users/${uid.value}/FavoriteItems/${item.Id}`, { method: heroFavorite.value ? 'DELETE' : 'POST' })
    item.UserData = { ...(item.UserData || {}), ...data }
  } catch (err) { toastError(err) }
}

function heroMeta(item) {
  if (!item) return []
  const out = []
  if (item.ProductionYear) out.push(String(item.ProductionYear))
  if (item.PremiereDate) out.push(String(item.PremiereDate).slice(0, 10))
  if (item.RunTimeTicks) out.push(fmtRuntime(item.RunTimeTicks))
  if (item.CommunityRating) out.push(`★ ${Number(item.CommunityRating).toFixed(1)}`)
  return out
}

let offUserData = null

onMounted(async () => {
  offUserData = on('user-data', (change) => {
    const id = String(change.ItemId)
    const item = latest.value.find((it) => String(it.Id) === id)
    if (!item) return
    if (!item.UserData) item.UserData = {}
    if (typeof change.IsFavorite === 'boolean') item.UserData.IsFavorite = change.IsFavorite
    if (typeof change.Played === 'boolean') item.UserData.Played = change.Played
  })
  try {
    const [viewsRes, latestRes] = await Promise.all([
      api(`/Users/${uid.value}/Views`),
      api(`/Users/${uid.value}/Items/Latest?Limit=18&Fields=Overview`),
    ])
    views.value = (viewsRes && viewsRes.Items) || []
    latest.value = Array.isArray(latestRes) ? latestRes : []
  } catch (err) {
    if (err && !err.handled) toastError(err)
    loadError.value = (err && err.message) || '加载失败'
  }
  loading.value = false
})

onBeforeUnmount(() => { if (offUserData) offUserData() })
</script>

<template>
  <div class="home-page">
    <div v-if="loading" class="mc-hero mc-hero-skeleton">
      <div class="mc-hero-inner">
        <div class="mc-hero-copy">
          <div class="mc-skeleton-line w120" />
          <div class="mc-skeleton-title" />
          <div class="mc-skeleton-line" />
          <div class="mc-skeleton-line short" />
        </div>
      </div>
    </div>

    <section v-else-if="hero" class="mc-hero">
      <div class="mc-hero-bg">
        <Transition name="hero-fade">
          <img
            v-if="heroHasBackdrop && !backdropError"
            :key="hero.Id"
            class="mc-hero-img"
            :src="heroBackdrop"
            alt=""
            decoding="async"
            @error="backdropError = true"
          />
        </Transition>
        <div class="mc-hero-vignette" />
        <div class="mc-hero-glow" />
      </div>
      <div class="mc-hero-inner">
        <div class="mc-hero-copy">
          <div class="mc-hero-eyebrow"><span class="mc-live-dot" /> 最近入库 · 精选</div>
          <Transition name="hero-fade" mode="out-in">
            <div :key="hero.Id">
              <h1 class="mc-hero-title">{{ hero.Name }}</h1>
              <div class="mc-hero-meta">
                <span v-for="(m, i) in heroMeta(hero)" :key="i" class="mc-meta-pill">{{ m }}</span>
                <span v-for="g in (hero.Genres || []).slice(0, 3)" :key="g" class="mc-meta-pill ghost">{{ g }}</span>
              </div>
              <p v-if="hero.Overview" class="mc-hero-overview">{{ hero.Overview }}</p>
            </div>
          </Transition>
          <div class="mc-hero-actions">
            <router-link class="mc-btn primary lg" :to="`/item/${hero.Id}`">
              <AppIcon name="play" size="sm" /> 查看详情
            </router-link>
            <button class="mc-btn glass lg" :class="{ active: heroFavorite }" type="button" @click="toggleHeroFavorite">
              <AppIcon name="heart" size="sm" /> {{ heroFavorite ? '已收藏' : '收藏' }}
            </button>
            <router-link class="mc-btn ghost lg" to="/movies">
              浏览全部电影 <AppIcon name="arrowRight" size="sm" />
            </router-link>
          </div>
        </div>

        <aside v-if="featured.length > 1 || libraries.length" class="mc-hero-side">
          <div v-if="featured.length > 1" class="mc-hero-picks" aria-label="精选影片">
            <button
              v-for="(it, i) in featured"
              :key="it.Id"
              class="mc-hero-pick"
              :class="{ active: i === heroIndex }"
              type="button"
              :aria-label="`切换到 ${it.Name}`"
              @click="heroIndex = i"
            >
              <span class="mc-hero-pick-bar" />
              <span class="mc-hero-pick-text">
                <span class="mc-hero-pick-name">{{ it.Name }}</span>
                <span class="mc-hero-pick-sub">{{ it.ProductionYear || '' }}</span>
              </span>
            </button>
          </div>
          <div class="mc-hero-stats">
            <div class="mc-hero-stat">
              <span class="num">{{ fmtNum(libraries.length) }}</span>
              <span class="lbl">媒体库</span>
            </div>
            <div class="mc-hero-stat">
              <span class="num">{{ fmtNum(totalMovies) }}</span>
              <span class="lbl">部影片</span>
            </div>
          </div>
        </aside>
      </div>
    </section>

    <div class="mc-page home-content">
      <div v-if="loadError" class="mc-empty">
        <div class="mc-empty-icon"><AppIcon name="alert" size="lg" /></div>
        <div class="mc-empty-title">首页加载失败</div>
        <div class="mc-empty-desc">{{ loadError }}</div>
        <button class="mc-btn" type="button" @click="$router.go(0)">重新加载</button>
      </div>

      <template v-else>
        <div v-if="!loading && !hero && !libraries.length" class="mc-empty">
          <div class="mc-empty-icon"><AppIcon name="film" size="lg" /></div>
          <div class="mc-empty-title">媒体库尚未索引影片</div>
          <div class="mc-empty-desc">扫描媒体库后，影片海报、最近入库与合集会展示在这里。</div>
        </div>

        <section v-if="libraries.length || collectionsView" class="mc-section">
          <div class="mc-section-head">
            <div>
              <h2>我的媒体库</h2>
              <p>按目录整理的影片集合</p>
            </div>
          </div>
          <div class="mc-library-grid">
            <router-link
              v-for="lib in libraries"
              :key="lib.Id"
              class="mc-library-card"
              :to="`/library/${encodeURIComponent(lib.Id)}?name=${encodeURIComponent(lib.Name)}`"
            >
              <span class="mc-library-icon"><AppIcon name="film" /></span>
              <span class="mc-library-copy">
                <span class="mc-library-name">{{ lib.Name }}</span>
                <span class="mc-library-meta">{{ fmtNum(lib.RecursiveItemCount) }} 部影片</span>
              </span>
              <AppIcon name="chevronRight" size="sm" class="mc-library-arrow" />
            </router-link>
            <router-link v-if="collectionsView" class="mc-library-card" to="/collections">
              <span class="mc-library-icon alt"><AppIcon name="layers" /></span>
              <span class="mc-library-copy">
                <span class="mc-library-name">{{ collectionsView.Name || '合集' }}</span>
                <span class="mc-library-meta">{{ fmtNum(collectionsView.ChildCount) }} 个合集</span>
              </span>
              <AppIcon name="chevronRight" size="sm" class="mc-library-arrow" />
            </router-link>
          </div>
        </section>

        <section v-if="loading" class="mc-section">
          <div class="mc-section-head">
            <div><h2>最近入库</h2></div>
          </div>
          <div class="mc-poster-grid">
            <div v-for="i in 6" :key="i" class="mc-skeleton-card">
              <div class="mc-skeleton-poster" />
              <div class="mc-skeleton-line" />
              <div class="mc-skeleton-line short" />
            </div>
          </div>
        </section>

        <section v-else-if="latest.length" class="mc-section">
          <div class="mc-section-head">
            <div>
              <h2>最近入库</h2>
              <p>最新加入索引的影片</p>
            </div>
            <router-link class="mc-text-link" to="/movies">查看全部 <AppIcon name="arrowRight" size="sm" /></router-link>
          </div>
          <div class="mc-poster-grid">
            <PosterCard v-for="item in latest" :key="item.Id" :item="item" />
          </div>
        </section>
      </template>
    </div>
  </div>
</template>
