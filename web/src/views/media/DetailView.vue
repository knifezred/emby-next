<script setup>
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, currentUserId, imageURL, movieQuery } from '@/api/client'
import { on } from '@/stores/events'
import { toast, toastError } from '@/stores/toast'
import { fmtRuntime, fmtTime } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'
import SideDrawer from '@/components/common/SideDrawer.vue'
import PersonCard from '@/components/media/PersonCard.vue'
import StillGallery from '@/components/media/StillGallery.vue'
import PageControls from '@/components/media/PageControls.vue'
import { usePagedList } from '@/composables/usePagedList'

const route = useRoute()
const router = useRouter()
const uid = computed(() => currentUserId.value)
const movieId = computed(() => String(route.params.id))

const loading = ref(true)
const loadError = ref('')
const item = ref(null)
const res = shallowRef(null)
const collectionSearch = ref('')
const request = new AbortController()
const memberNames = ref(new Map())
const membershipError = ref('')
const resourceError = ref('')
const membershipLoading = ref(true)
const {
  rows: allCollections, page, totalPages, load: loadCollections, loading: collectionsLoading,
  onPage, loadError: collectionsError,
} = usePagedList(
  (paging, signal) => api('/Collections?' + movieQuery({ ...paging, SearchTerm: collectionSearch.value.trim() }), { signal }),
  { size: 40, search: collectionSearch, immediate: false },
)
const memberIds = ref(new Set())
const drawerOpen = ref(false)
const newCollectionName = ref('')
const creating = ref(false)
const busyCollection = ref('')
const backdropError = ref(false)
const posterError = ref(false)
const techEl = ref(null)

const ud = computed(() => (item.value && item.value.UserData) || {})
const versions = computed(() => (res.value && res.value.versions) || [])
const resourceCount = computed(() => versions.value.reduce((n, v) => n + ((v.resources && v.resources.length) || 0), 0))
const fileCount = computed(() => versions.value.reduce((n, v) => n + (v.resources || []).reduce((m, r) => m + ((r.files && r.files.length) || 0), 0), 0))
const backdrops = computed(() => {
  if (res.value && res.value.images && typeof res.value.images.backdrops === 'number') return res.value.images.backdrops
  return (item.value && item.value.BackdropImageTags && item.value.BackdropImageTags.length) || 0
})
const hasBackdrop = computed(() => !!(item.value && item.value.BackdropImageTags && item.value.BackdropImageTags.length) || backdrops.value > 0)
const heroBackdrop = computed(() => (item.value && hasBackdrop.value ? imageURL(item.value.Id, 'Backdrop', 1600, 0) : ''))
const poster = computed(() => (item.value ? imageURL(item.value.Id, 'Primary', 480) : ''))
const people = computed(() => (item.value && item.value.People) || [])
const genres = computed(() => (item.value && item.value.Genres) || [])
const tags = computed(() => (item.value && item.value.Tags) || [])
const providerIds = computed(() => Object.entries((item.value && item.value.ProviderIds) || {}).map(([k, v]) => `${k}:${v}`))
function indexMemberNames(list) {
  for (const c of list) {
    if (memberIds.value.has(String(c.Id))) memberNames.value.set(String(c.Id), c)
  }
}

const memberCollections = computed(() => Array.from(memberNames.value.values()).filter(c => memberIds.value.has(String(c.Id))))
watch(allCollections, indexMemberNames)
watch(drawerOpen, open => {
  if (open && !allCollections.value.length) loadCollections()
})
const metaPills = computed(() => {
  const it = item.value
  if (!it) return []
  const out = []
  if (it.ProductionYear && !it.PremiereDate) out.push(String(it.ProductionYear))
  if (it.PremiereDate) out.push(String(it.PremiereDate).slice(0, 10))
  if (it.RunTimeTicks) out.push(fmtRuntime(it.RunTimeTicks))
  if (it.CommunityRating) out.push(`★ ${Number(it.CommunityRating).toFixed(1)}`)
  if (it.OfficialRating) out.push(it.OfficialRating)
  if (res.value && res.value.code) out.push(res.value.code)
  return out
})

async function loadMembership(id) {
  membershipLoading.value = true
  membershipError.value = ''
  try {
    const result = await api('/EmbyNext/Items/' + id + '/Collections', { signal: request.signal })
    memberIds.value = new Set((result.CollectionIds || []).map(String))
    if (memberIds.value.size && !drawerOpen.value) loadCollections()
    indexMemberNames(allCollections.value)
  } catch (err) {
    membershipError.value = err.message
  } finally { membershipLoading.value = false }
}

async function loadResources(id) {
  resourceError.value = ''
  try {
    res.value = await api('/EmbyNext/Items/' + id + '/Resources', { signal: request.signal })
  } catch (err) {
    resourceError.value = err.message
  }
}

async function load() {
  loading.value = true
  loadError.value = ''
  const id = encodeURIComponent(movieId.value)
  try {
    item.value = await api('/Users/' + uid.value + '/Items/' + id, { signal: request.signal })
    if (item.value && !request.signal.aborted) {
      loadResources(id)
      loadMembership(id)
    }
  } catch (err) {
    loadError.value = err.message || '加载失败'
  } finally {
    loading.value = false
  }
}

function goBack() {
  if (typeof window !== 'undefined' && window.history.state?.back) router.back()
  else router.push('/')
}

function scrollToTech() {
  if (techEl.value && typeof techEl.value.scrollIntoView === 'function') {
    techEl.value.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }
}

function scrollToStills() {
  const el = document.getElementById('stills')
  if (el && typeof el.scrollIntoView === 'function') el.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function applyUserData(data) {
  if (!item.value) return
  item.value.UserData = { ...(item.value.UserData || {}), ...(data || {}) }
}

async function toggleFavorite() {
  if (!item.value) return
  try {
    const data = await api(`/Users/${uid.value}/FavoriteItems/${item.value.Id}`, { method: ud.value.IsFavorite ? 'DELETE' : 'POST' })
    applyUserData(data)
    toast(data && data.IsFavorite ? '已收藏' : '已取消收藏')
  } catch (err) { toastError(err) }
}

async function togglePlayed() {
  if (!item.value) return
  try {
    const data = await api(`/Users/${uid.value}/PlayedItems/${item.value.Id}`, { method: ud.value.Played ? 'DELETE' : 'POST' })
    applyUserData(data)
    toast(data && data.Played ? '已标记为已看' : '已取消已看')
  } catch (err) { toastError(err) }
}

async function toggleCollection(col) {
  if (busyCollection.value || membershipLoading.value || membershipError.value) return
  const cid = String(col.Id)
  const isMember = memberIds.value.has(cid)
  busyCollection.value = cid
  try {
    await api(`/Collections/${encodeURIComponent(cid)}/Items?Ids=${encodeURIComponent(movieId.value)}`, { method: isMember ? 'DELETE' : 'POST' })
    const next = new Set(memberIds.value)
    if (isMember) next.delete(cid)
    else next.add(cid)
    memberIds.value = next
    if (!isMember) memberNames.value.set(cid, col)
    col.ChildCount = Math.max(0, (col.ChildCount || 0) + (isMember ? -1 : 1))
    toast(isMember ? '已移出合集' : '已加入合集')
  } catch (err) {
    toastError(err)
  } finally {
    busyCollection.value = ''
  }
}

async function createCollection() {
  if (creating.value) return
  const name = newCollectionName.value.trim()
  if (!name) { toast('请输入合集名称', 'error'); return }
  creating.value = true
  try {
    const box = await api('/Collections?Name=' + encodeURIComponent(name), { method: 'POST' })
    await api(`/Collections/${encodeURIComponent(box.Id)}/Items?Ids=${encodeURIComponent(movieId.value)}`, { method: 'POST' })
    newCollectionName.value = ''
    memberIds.value.add(String(box.Id))
    memberNames.value.set(String(box.Id), box)
    if (collectionSearch.value) collectionSearch.value = ''
    else if (page.value > 1) onPage(1)
    else loadCollections()
    toast('已创建合集并加入')
  } catch (err) {
    toastError(err)
  } finally {
    creating.value = false
  }
}

let offUserData = null

onMounted(() => {
  offUserData = on('user-data', (change) => {
    if (String(change.ItemId) !== movieId.value) return
    if (!item.value) return
    if (!item.value.UserData) item.value.UserData = {}
    if (typeof change.IsFavorite === 'boolean') item.value.UserData.IsFavorite = change.IsFavorite
    if (typeof change.Played === 'boolean') item.value.UserData.Played = change.Played
  })
  load()
})

onBeforeUnmount(() => {
  request.abort()
  offUserData?.()
})
</script>

<template>
  <div class="detail-page">
    <div v-if="loading" class="mc-page detail-loading">
      <div class="spinner" />
      <span>加载影片信息…</span>
    </div>

    <div v-else-if="loadError || !item" class="mc-page">
      <div class="mc-empty">
        <div class="mc-empty-icon"><AppIcon name="alert" size="lg" /></div>
        <div class="mc-empty-title">影片加载失败</div>
        <div class="mc-empty-desc">{{ loadError || '未找到该影片' }}</div>
        <button class="mc-btn primary" type="button" @click="load">重新加载</button>
        <router-link class="mc-btn" to="/movies">返回电影</router-link>
      </div>
    </div>

    <template v-else>
      <div class="mc-detail-hero">
        <div class="mc-detail-bg">
          <img
            v-if="heroBackdrop && !backdropError"
            class="mc-detail-bg-img"
            :src="heroBackdrop"
            alt=""
            decoding="async"
            @error="backdropError = true"
          />
          <div class="mc-detail-bg-fade" />
        </div>

        <div class="mc-detail-topbar">
          <button class="mc-back-btn" type="button" @click="goBack">
            <AppIcon name="arrowLeft" size="sm" /> 返回
          </button>
          <button class="mc-top-action" type="button" @click="scrollToTech">
            <AppIcon name="terminal" size="sm" /> 技术信息
          </button>
        </div>

        <div class="mc-detail-hero-inner">
          <div class="mc-detail-poster">
            <img v-if="!posterError && (!item.ImageTags || item.ImageTags.Primary)" :src="poster" alt="" decoding="async" @error="posterError = true" />
            <div v-else class="mc-poster-ph"><AppIcon name="film" size="lg" /><span>暂无海报</span></div>
          </div>

          <div class="mc-detail-copy">
            <h1 class="mc-detail-title">{{ item.Name }}</h1>
            <div v-if="item.OriginalTitle" class="mc-detail-alt">{{ item.OriginalTitle }}</div>
            <div class="mc-detail-meta">
              <span v-for="(m, i) in metaPills" :key="i" class="mc-meta-pill">{{ m }}</span>
            </div>

            <div class="mc-detail-actions">
              <button class="mc-btn primary lg" :class="{ active: ud.IsFavorite }" type="button" @click="toggleFavorite">
                <AppIcon name="heart" size="sm" /> {{ ud.IsFavorite ? '已收藏' : '收藏' }}
              </button>
              <button class="mc-btn glass lg" :class="{ active: ud.Played }" type="button" @click="togglePlayed">
                <AppIcon name="checkCircle" size="sm" /> {{ ud.Played ? '已看' : '标记已看' }}
              </button>
              <button class="mc-btn glass lg" type="button" @click="drawerOpen = true">
                <AppIcon name="layers" size="sm" /> 合集管理
              </button>
              <button v-if="backdrops" class="mc-btn ghost lg" type="button" @click="scrollToStills">
                <AppIcon name="image" size="sm" /> 剧照 {{ backdrops }}
              </button>
            </div>

            <p v-if="item.Overview" class="mc-detail-overview">{{ item.Overview }}</p>
            <p v-else class="mc-detail-overview muted">暂无简介</p>

            <div v-if="genres.length || tags.length" class="mc-detail-chips">
              <router-link v-for="g in genres" :key="'g-' + g" class="mc-chip static"
                :to="{ name: 'movies', query: { genre: g } }">{{ g }}</router-link>
              <router-link v-for="t in tags" :key="'t-' + t" class="mc-chip static ghost"
                :to="{ name: 'search', query: { q: t } }">{{ t }}</router-link>
            </div>

            <div v-if="memberIds.size" class="mc-detail-inline-cols">
              <span class="label">所属合集</span>
              <router-link
                v-for="c in memberCollections.slice(0, 8)"
                :key="c.Id"
                class="mc-collection-pill"
                :to="`/collection/${encodeURIComponent(c.Id)}`"
              >
                <AppIcon name="layers" size="sm" /> {{ c.Name }}
              </router-link>
              <button v-if="memberIds.size > Math.min(memberCollections.length, 8)" class="mc-link-btn"
                @click="drawerOpen = true">共 {{ memberIds.size }} 个合集</button>
            </div>
          </div>
        </div>
      </div>

      <div class="mc-page mc-detail-body">
        <section v-if="people.length" class="mc-section">
          <div class="mc-section-head">
            <div>
              <h2>演员与制作</h2>
              <p>{{ people.length }} 位演职人员 · 点击演员查看全部作品</p>
            </div>
          </div>
          <div class="mc-people-grid">
            <PersonCard v-for="(p, i) in people" :key="`${p.Id || p.Name}-${i}`" :person="p" />
          </div>
        </section>

        <StillGallery v-if="backdrops" :id="movieId" :count="backdrops" />

        <section ref="techEl" class="mc-section mc-tech-section">
          <div class="mc-section-head">
            <div>
              <h2>技术信息</h2>
              <p>版本、资源、文件与 CD 分段核对</p>
            </div>
            <span class="mc-tech-count">{{ versions.length }} 个版本 · {{ resourceCount }} 份资源 · {{ fileCount }} 个文件</span>
          </div>

          <div v-if="resourceError" class="mc-inline-error">
            {{ resourceError }}
            <button class="mc-link-btn" @click="loadResources(encodeURIComponent(movieId))">重试</button>
          </div>
          <div v-else-if="!res" class="mc-tech-empty"><span class="spinner" /></div>
          <div v-else-if="versions.length" class="mc-tech-list">
            <article v-for="v in versions" :key="v.id" class="mc-version-card">
              <header class="mc-version-head">
                <span class="mc-version-name">{{ v.name || '默认版本' }}</span>
                <span class="mc-version-meta">{{ (v.resources || []).length }} 份资源</span>
              </header>
              <div v-for="r in v.resources" :key="r.id" class="mc-resource-card">
                <div class="mc-resource-head">
                  <span class="mc-resource-label">{{ r.label || '默认' }}</span>
                  <span v-if="r.segmented" class="mc-badge plain">CD 分段 {{ (r.files || []).length }} 段</span>
                  <span v-else class="mc-badge plain">完整资源</span>
                  <span v-if="r.status && r.status !== 'ok'" class="mc-badge warn">待核对 · {{ r.status }}</span>
                </div>
                <div v-if="r.anomalyReason" class="mc-resource-anomaly">
                  <AppIcon name="alert" size="sm" /> {{ r.anomalyReason }}
                </div>
                <div class="mc-file-list">
                  <div v-for="f in r.files" :key="f.id" class="mc-file-row">
                    <span v-if="f.segment" class="mc-segment">CD{{ f.segment }}</span>
                    <span class="mc-file-name">{{ f.fileName }}</span>
                    <span class="mc-file-path mono" :title="f.relativePath">{{ f.relativePath }}</span>
                  </div>
                </div>
              </div>
            </article>
          </div>
          <div v-else class="mc-tech-empty">暂无版本与资源信息</div>

          <dl class="mc-tech-meta">
            <div v-if="res && res.code"><dt>番号</dt><dd class="mono">{{ res.code }}</dd></div>
            <div><dt>影片 ID</dt><dd class="mono">{{ item.Id }}</dd></div>
            <div v-if="item.Path"><dt>目录路径</dt><dd class="mono">{{ item.Path }}</dd></div>
            <div v-if="item.DateCreated"><dt>入库时间</dt><dd>{{ fmtTime(item.DateCreated) }}</dd></div>
            <div v-if="providerIds.length"><dt>外部 ID</dt><dd class="mono">{{ providerIds.join(' · ') }}</dd></div>
            <div v-if="item.Etag"><dt>ETag</dt><dd class="mono">{{ item.Etag }}</dd></div>
          </dl>
        </section>
      </div>

      <SideDrawer :open="drawerOpen" title="合集管理" @close="drawerOpen = false">
        <p class="mc-drawer-hint">勾选要加入的合集，或新建一个合集并加入当前影片。</p>
        <input v-model="collectionSearch" class="mc-input" type="search" placeholder="搜索合集" aria-label="搜索合集" />
        <div v-if="membershipError || collectionsError" class="mc-inline-error">
          {{ membershipError || collectionsError }}
          <button class="mc-link-btn" @click="membershipError ? loadMembership(encodeURIComponent(movieId)) : loadCollections()">重试</button>
        </div>
        <div v-else-if="collectionsLoading || membershipLoading" class="mc-tech-empty"><span class="spinner" /></div>
        <div v-else class="mc-collect-list">
          <label
            v-for="c in allCollections"
            :key="c.Id"
            class="mc-collect-row"
            :class="{ on: memberIds.has(String(c.Id)), busy: busyCollection === String(c.Id) }"
          >
            <input
              class="sr-only"
              type="checkbox"
              :checked="memberIds.has(String(c.Id))"
              :disabled="!!busyCollection || creating"
              @change="toggleCollection(c)"
            />
            <span class="mc-collect-check"><AppIcon v-if="memberIds.has(String(c.Id))" name="check" size="sm" /></span>
            <span class="mc-collect-copy">
              <span class="mc-collect-name">{{ c.Name }}</span>
              <span class="mc-collect-meta">{{ c.ChildCount || 0 }} 部影片</span>
            </span>
          </label>
          <div v-if="!allCollections.length" class="mc-tech-empty">{{ collectionSearch ? '没有匹配的合集' : '还没有合集，可在下方新建。' }}</div>
          <PageControls :page="page" :pages="totalPages" :loading="collectionsLoading" @page="onPage" />
        </div>
        <template #footer>
          <form class="mc-drawer-create" @submit.prevent="createCollection">
            <input v-model="newCollectionName" type="text" placeholder="新合集名称" aria-label="新合集名称" autocomplete="off" />
            <button class="mc-btn primary" type="submit" :disabled="creating || membershipLoading || !!busyCollection">{{ creating ? '创建中…' : '新建并加入' }}</button>
          </form>
        </template>
      </SideDrawer>
    </template>
  </div>
</template>
