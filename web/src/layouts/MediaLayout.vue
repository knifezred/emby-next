<script setup>
import '@/styles/media.css'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { isAdmin, logout, session } from '@/api/client'
import { initialOf } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const route = useRoute()
const router = useRouter()

const scrolled = ref(false)
const mobileOpen = ref(false)
const userMenuOpen = ref(false)
const searchOpen = ref(false)
const searchTerm = ref('')
const overlayTerm = ref('')
const userMenuEl = ref(null)
const searchInput = ref(null)
const overlayInput = ref(null)

const serverName = computed(() => (session.server && session.server.ServerName) || 'EmbyNext')
const userName = computed(() => (session.user && session.user.Name) || '')
const admin = computed(() => isAdmin.value)

const navItems = [
  { key: 'home', label: '首页', to: '/' },
  { key: 'movies', label: '电影', to: '/movies' },
  { key: 'people', label: '演员', to: '/people' },
  { key: 'tags', label: '标签', to: '/tags' },
  { key: 'collections', label: '合集', to: '/collections' },
  { key: 'favorites', label: '收藏', to: '/favorites' },
  { key: 'watched', label: '已看', to: '/watched' },
]

function isActive(item) {
  const name = route.name
  if (item.key === 'home') return name === 'home'
  if (item.key === 'movies') return ['movies', 'library', 'person', 'search'].includes(name)
  if (item.key === 'collections') return ['collections', 'collection'].includes(name)
  return name === item.key
}

function onScroll() {
  scrolled.value = (typeof window !== 'undefined' ? window.scrollY : 0) > 24
}

function onDocClick(e) {
  if (userMenuEl.value && !userMenuEl.value.contains(e.target)) userMenuOpen.value = false
}

function onKeydown(e) {
  if (e.key === 'Escape') {
    if (searchOpen.value) { searchOpen.value = false; return }
    if (userMenuOpen.value) { userMenuOpen.value = false; return }
    if (mobileOpen.value) { mobileOpen.value = false; return }
  }
  if (e.isComposing || e.defaultPrevented || document.querySelector('dialog[open], [role="dialog"]')) return
  if ((e.key === '/' && !e.ctrlKey && !e.metaKey && !e.altKey) || ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k')) {
    const t = e.target
    const typing = t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.tagName === 'SELECT' || t.isContentEditable)
    if (typing) return
    e.preventDefault()
    if (searchInput.value && searchInput.value.offsetParent !== null) {
      searchInput.value.focus()
    } else {
      openSearchOverlay()
    }
  }
}

function submitSearch() {
  const q = searchTerm.value.trim()
  if (!q) return
  router.push({ name: 'search', query: { q } })
  if (searchInput.value) searchInput.value.blur()
}

function openSearchOverlay() {
  overlayTerm.value = searchTerm.value
  searchOpen.value = true
  nextTick(() => { if (overlayInput.value) overlayInput.value.focus() })
}

function submitOverlay() {
  const q = overlayTerm.value.trim()
  if (!q) return
  searchTerm.value = q
  searchOpen.value = false
  router.push({ name: 'search', query: { q } })
}

async function doLogout() {
  userMenuOpen.value = false
  mobileOpen.value = false
  try { await logout() } catch (e) { /* ignore */ }
  router.replace({ name: 'login' })
}

watch(() => route.fullPath, () => {
  searchTerm.value = route.name === 'search' ? String(route.query.q || '') : ''
  mobileOpen.value = false
  userMenuOpen.value = false
  searchOpen.value = false
}, { immediate: true })

watch(() => mobileOpen.value || searchOpen.value, (open) => {
  if (typeof document === 'undefined') return
  document.body.style.overflow = open ? 'hidden' : ''
})

onMounted(() => {
  onScroll()
  window.addEventListener('scroll', onScroll, { passive: true })
  document.addEventListener('click', onDocClick)
  document.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('keydown', onKeydown)
  if (typeof document !== 'undefined') document.body.style.overflow = ''
})
</script>

<template>
  <div class="app-media">
    <header class="mc-nav" :class="{ scrolled: scrolled, open: mobileOpen }">
      <div class="mc-nav-inner">
        <router-link class="mc-brand" to="/" aria-label="返回首页">
          <img class="mc-logo" src="@/assets/mark.svg" alt="" />
          <span class="mc-brand-copy">
            <span class="mc-brand-name">{{ serverName }}</span>

          </span>
        </router-link>

        <nav class="mc-links" aria-label="主导航">
          <router-link
            v-for="item in navItems"
            :key="item.key"
            class="mc-link"
            :class="{ active: isActive(item) }"
            :to="item.to"
          >{{ item.label }}</router-link>
        </nav>

        <div class="mc-nav-right">
          <form class="mc-search" role="search" @submit.prevent="submitSearch">
            <AppIcon name="search" size="sm" />
            <input
              ref="searchInput"
              v-model="searchTerm"
              type="search"
              placeholder="搜索影片、演员、标签"
              aria-label="搜索影片"
              autocomplete="off"
            />
            <kbd>/</kbd>
          </form>
          <button class="mc-icon-btn mc-search-mobile" type="button" aria-label="搜索" @click="openSearchOverlay">
            <AppIcon name="search" />
          </button>

          <div ref="userMenuEl" class="mc-user">
            <button
              class="mc-user-btn"
              :aria-label="userName + ' 的账号菜单'"
              type="button"
              aria-haspopup="menu"
              :aria-expanded="userMenuOpen"
              @click.stop="userMenuOpen = !userMenuOpen"
            >
              <span class="mc-avatar">{{ initialOf(userName) }}</span>
              <span class="mc-user-name">{{ userName }}</span>
              <AppIcon name="chevronDown" size="sm" />
            </button>
            <Transition name="pop">
              <div v-if="userMenuOpen" class="mc-user-menu" role="menu">
                <div class="mc-user-menu-head">
                  <span class="mc-avatar">{{ initialOf(userName) }}</span>
                  <div>
                    <div class="mc-user-menu-name">{{ userName }}</div>
                    <div class="mc-user-menu-role">{{ admin ? '管理员' : '普通成员' }}</div>
                  </div>
                </div>
                <div class="mc-user-menu-sep" />
                <router-link
                  v-if="admin"
                  class="mc-user-item"
                  to="/admin/overview"
                  role="menuitem"
                  @click="userMenuOpen = false"
                >
                  <AppIcon name="sliders" size="sm" /> 媒体管理后台
                </router-link>
                <button class="mc-user-item danger" type="button" role="menuitem" @click="doLogout">
                  <AppIcon name="logout" size="sm" /> 退出登录
                </button>
              </div>
            </Transition>
          </div>

          <button class="mc-icon-btn mc-menu-btn" type="button" aria-label="打开导航" @click="mobileOpen = true">
            <AppIcon name="menu" />
          </button>
        </div>
      </div>
    </header>

    <Transition name="fade">
      <div v-if="mobileOpen" class="mc-mobile-scrim" @click="mobileOpen = false" />
    </Transition>
    <Transition name="nav-slide">
      <aside v-if="mobileOpen" class="mc-mobile-nav" aria-label="移动端导航">
        <div class="mc-mobile-head">
          <router-link class="mc-brand" to="/" @click="mobileOpen = false">
            <img class="mc-logo" src="@/assets/mark.svg" alt="" />
            <span class="mc-brand-copy">
              <span class="mc-brand-name">{{ serverName }}</span>

            </span>
          </router-link>
          <button class="mc-icon-btn" type="button" aria-label="关闭导航" @click="mobileOpen = false">
            <AppIcon name="x" />
          </button>
        </div>
        <nav class="mc-mobile-links">
          <router-link
            v-for="item in navItems"
            :key="item.key"
            class="mc-mobile-link"
            :class="{ active: isActive(item) }"
            :to="item.to"
            @click="mobileOpen = false"
          >
            <AppIcon :name="{ home: 'home', movies: 'film', people: 'users', tags: 'bookmark', collections: 'layers', favorites: 'heart', watched: 'checkCircle' }[item.key]" />
            {{ item.label }}
          </router-link>
        </nav>
        <div class="mc-mobile-foot">
          <router-link v-if="admin" class="mc-mobile-link" to="/admin/overview" @click="mobileOpen = false">
            <AppIcon name="sliders" /> 媒体管理后台
          </router-link>
          <button class="mc-mobile-link danger" type="button" @click="doLogout">
            <AppIcon name="logout" /> 退出登录
          </button>
        </div>
      </aside>
    </Transition>

    <main class="mc-main">
      <router-view v-slot="{ Component }">
        <component :is="Component" :key="route.path" />
      </router-view>
    </main>

    <Teleport to="body">
      <Transition name="search-fade">
        <div v-if="searchOpen" class="mc-search-overlay" @click.self="searchOpen = false">
          <form class="mc-search-overlay-card" @submit.prevent="submitOverlay">
            <AppIcon name="search" />
            <input
              ref="overlayInput"
              v-model="overlayTerm"
              type="search"
              placeholder="搜索影片、演员、标签"
              aria-label="搜索影片"
              autocomplete="off"
            />
            <button class="mc-search-close" type="button" aria-label="关闭搜索" @click="searchOpen = false">
              <AppIcon name="x" size="sm" />
            </button>
          </form>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>
