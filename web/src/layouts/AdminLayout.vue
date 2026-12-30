<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NConfigProvider, darkTheme, zhCN, dateZhCN } from 'naive-ui'
import { logout, session } from '@/api/client'
import { initialOf } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'
import '@/styles/admin.css'

const route = useRoute()
const router = useRouter()

const userOpen = ref(false)
const userEl = ref(null)
const quickSearch = ref('')
const searchEl = ref(null)
const mobileOpen = ref(false)

const groups = [
  {
    label: '总览',
    items: [{ name: 'admin-overview', path: '/admin/overview', title: '概览', icon: 'activity' }],
  },
  {
    label: '媒体',
    items: [
      { name: 'admin-libraries', path: '/admin/libraries', title: '媒体库', icon: 'folder' },
      { name: 'admin-scans', path: '/admin/scans', title: '扫描任务', icon: 'refresh' },
      { name: 'admin-resources', path: '/admin/resources', title: '媒体资源', icon: 'film' },
      { name: 'admin-issues', path: '/admin/issues', title: '异常与兼容', icon: 'alert' },
    ],
  },
  {
    label: '规划中',
    items: [
      { name: 'admin-files', path: '/admin/files', title: '文件管理', icon: 'hardDrive', planned: true },
      { name: 'admin-duplicates', path: '/admin/duplicates', title: '重复文件', icon: 'layers', planned: true },
      { name: 'admin-metadata', path: '/admin/metadata', title: '元数据维护', icon: 'edit', planned: true },
      { name: 'admin-people', path: '/admin/people', title: '演员与标签', icon: 'users', planned: true },
    ],
  },
  {
    label: '系统',
    items: [
      { name: 'admin-storage', path: '/admin/storage', title: '存储与缓存', icon: 'database' },
      { name: 'admin-users', path: '/admin/users', title: '账号管理', icon: 'shield' },
      { name: 'admin-settings', path: '/admin/settings', title: '系统设置', icon: 'settings', planned: true },
      { name: 'admin-logs', path: '/admin/logs', title: '日志', icon: 'terminal', planned: true },
    ],
  },
]

const themeOverrides = {
  common: {
    primaryColor: '#6ea8ff',
    primaryColorHover: '#8ab8ff',
    primaryColorPressed: '#4f8ff0',
    primaryColorSuppl: '#6ea8ff',
    borderRadius: '8px',
    borderRadiusSmall: '6px',
    fontSize: '13px',
    fontSizeSmall: '12px',
    fontFamily: 'var(--font-sans)',
    bodyColor: '#0b0d12',
    cardColor: '#11141b',
    modalColor: '#12151d',
    popoverColor: '#151922',
    tableColor: '#0f1218',
    tableHeaderColor: '#0c0f14',
    borderColor: 'rgba(255, 255, 255, 0.09)',
    dividerColor: 'rgba(255, 255, 255, 0.07)',
    textColorBase: '#e8ecf4',
    textColor1: '#f2f5fa',
    textColor2: '#c3cad6',
    textColor3: '#8b93a3',
    hoverColor: 'rgba(255, 255, 255, 0.05)',
  },
  DataTable: {
    thColor: '#0c0f14',
    thTextColor: '#8b93a3',
    tdColor: '#0f1218',
    tdColorHover: 'rgba(255, 255, 255, 0.03)',
    borderColor: 'rgba(255, 255, 255, 0.06)',
    thFontWeight: '600',
    fontSizeSmall: '12px',
    thPaddingSmall: '8px 10px',
    tdPaddingSmall: '8px 10px',
  },
  Input: {
    color: '#0e1118',
    colorFocus: '#0e1118',
    border: '1px solid rgba(255, 255, 255, 0.11)',
    borderHover: '1px solid rgba(110, 168, 255, 0.45)',
    borderFocus: '1px solid rgba(110, 168, 255, 0.65)',
    boxShadowFocus: '0 0 0 2px rgba(110, 168, 255, 0.14)',
    borderRadius: '8px',
  },
  Drawer: {
    color: '#0f1218',
    headerBorderBottom: '1px solid rgba(255, 255, 255, 0.07)',
  },
  Modal: {
    color: '#12151d',
  },
  Pagination: {
    itemColor: 'transparent',
    itemColorHover: 'rgba(255, 255, 255, 0.06)',
    itemColorActive: 'rgba(110, 168, 255, 0.18)',
    itemColorActiveHover: 'rgba(110, 168, 255, 0.24)',
    itemBorder: '1px solid rgba(255, 255, 255, 0.09)',
    itemBorderActive: '1px solid rgba(110, 168, 255, 0.5)',
    itemTextColor: '#c3cad6',
    itemTextColorActive: '#e8ecf4',
  },
}

const pageTitle = computed(() => (route.meta && route.meta.title) || '')
const groupName = computed(() => (route.meta && route.meta.group) || '')
const userName = computed(() => (session.user && session.user.Name) || '')
const serverName = computed(() => (session.server && session.server.ServerName) || 'EmbyNext')

function isActive(item) {
  return route.name === item.name
}

function onDocClick(e) {
  if (userEl.value && !userEl.value.contains(e.target)) userOpen.value = false
}

function onKeydown(e) {
  if (e.key === 'Escape') {
    if (userOpen.value) { userOpen.value = false; return }
    if (mobileOpen.value) { mobileOpen.value = false; return }
  }
  if (e.key === '/' && !e.ctrlKey && !e.metaKey && !e.altKey) {
    const t = e.target
    const typing = t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.tagName === 'SELECT' || t.isContentEditable)
    if (typing) return
    e.preventDefault()
    if (searchEl.value) {
      const input = searchEl.value.querySelector ? searchEl.value.querySelector('input') : searchEl.value
      if (input && input.focus) input.focus()
    }
  }
}

function goSearch() {
  const q = quickSearch.value.trim()
  if (!q) return
  router.push({ name: 'admin-resources', query: { q } })
  if (searchEl.value && searchEl.value.blur) searchEl.value.blur()
}

async function doLogout() {
  userOpen.value = false
  mobileOpen.value = false
  try { await logout() } catch (e) { /* ignore */ }
  router.replace({ name: 'login' })
}

watch(() => route.fullPath, () => {
  mobileOpen.value = false
  userOpen.value = false
})

watch(mobileOpen, (open) => {
  if (typeof document === 'undefined') return
  document.body.style.overflow = open ? 'hidden' : ''
})

onMounted(() => {
  document.addEventListener('click', onDocClick)
  document.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('keydown', onKeydown)
  if (typeof document !== 'undefined') document.body.style.overflow = ''
})
</script>

<template>
  <n-config-provider :theme="darkTheme" :theme-overrides="themeOverrides" :locale="zhCN" :date-locale="dateZhCN">
    <div class="app-admin">
      <div class="ad-shell">
        <aside class="ad-sidebar">
          <router-link class="ad-brand" to="/admin/overview">
            <span class="ad-brand-mark"><AppIcon name="sliders" size="sm" /></span>
            <span class="ad-brand-copy">
              <span class="ad-brand-name">媒体管理中心</span>
              <span class="ad-brand-sub">MEDIA ADMIN</span>
            </span>
          </router-link>

          <nav class="ad-nav" aria-label="后台导航">
            <template v-for="group in groups" :key="group.label">
              <div class="ad-nav-label">{{ group.label }}</div>
              <router-link
                v-for="item in group.items"
                :key="item.name"
                class="ad-nav-link"
                :class="{ active: isActive(item), planned: item.planned }"
                :to="item.path"
              >
                <AppIcon :name="item.icon" size="sm" />
                <span class="ad-nav-text">{{ item.title }}</span>
                <span v-if="item.planned" class="ad-nav-badge">规划</span>
              </router-link>
            </template>
          </nav>

          <div class="ad-sidebar-foot">
            <div class="ad-env">
              <span class="ad-status-dot" />
              <div class="ad-env-copy">
                <span class="ad-env-title">服务在线</span>
                <span class="ad-env-sub">{{ serverName }} · 本地索引</span>
              </div>
            </div>
            <router-link class="ad-back-media" to="/">
              <AppIcon name="arrowLeft" size="sm" /> 返回媒体中心
            </router-link>
          </div>
        </aside>

        <div class="ad-main">
          <header class="ad-topbar">
            <button class="ad-icon-btn ad-mobile-btn" type="button" aria-label="打开后台导航" @click="mobileOpen = true">
              <AppIcon name="menu" size="sm" />
            </button>
            <div class="ad-crumb">
              <span class="ad-crumb-group">{{ groupName }}</span>
              <AppIcon name="chevronRight" size="sm" />
              <span class="ad-crumb-title">{{ pageTitle }}</span>
            </div>
            <div class="ad-topbar-right">
              <form ref="searchEl" class="ad-quick-search" role="search" @submit.prevent="goSearch">
                <AppIcon name="search" size="sm" />
                <input
                  v-model="quickSearch"
                  type="search"
                  placeholder="搜索媒体资源标题 / 番号 / 演员"
                  aria-label="搜索媒体资源"
                  autocomplete="off"
                />
                <kbd>/</kbd>
              </form>
              <div ref="userEl" class="ad-user">
                <button class="ad-user-btn" type="button" aria-haspopup="menu" :aria-expanded="userOpen" @click.stop="userOpen = !userOpen">
                  <span class="ad-avatar">{{ initialOf(userName) }}</span>
                  <span class="ad-user-name">{{ userName }}</span>
                  <AppIcon name="chevronDown" size="sm" />
                </button>
                <Transition name="ad-pop">
                  <div v-if="userOpen" class="ad-user-menu" role="menu">
                    <div class="ad-user-menu-head">
                      <span class="ad-avatar">{{ initialOf(userName) }}</span>
                      <div>
                        <div class="ad-user-menu-name">{{ userName }}</div>
                        <div class="ad-user-menu-role">管理员</div>
                      </div>
                    </div>
                    <div class="ad-user-menu-sep" />
                    <router-link class="ad-user-item" to="/" role="menuitem" @click="userOpen = false">
                      <AppIcon name="film" size="sm" /> 打开媒体中心
                    </router-link>
                    <button class="ad-user-item danger" type="button" role="menuitem" @click="doLogout">
                      <AppIcon name="logout" size="sm" /> 退出登录
                    </button>
                  </div>
                </Transition>
              </div>
            </div>
          </header>

          <main class="ad-content">
            <router-view v-slot="{ Component }">
              <Transition name="ad-fade" mode="out-in">
                <component :is="Component" :key="route.name" />
              </Transition>
            </router-view>
          </main>
        </div>
      </div>

      <Transition name="fade">
        <div v-if="mobileOpen" class="ad-mobile-scrim" @click="mobileOpen = false" />
      </Transition>
      <Transition name="ad-slide-left">
        <aside v-if="mobileOpen" class="ad-mobile-nav" aria-label="后台移动导航">
          <div class="ad-mobile-head">
            <router-link class="ad-brand" to="/admin/overview" @click="mobileOpen = false">
              <span class="ad-brand-mark"><AppIcon name="sliders" size="sm" /></span>
              <span class="ad-brand-copy">
                <span class="ad-brand-name">媒体管理中心</span>
                <span class="ad-brand-sub">MEDIA ADMIN</span>
              </span>
            </router-link>
            <button class="ad-icon-btn" type="button" aria-label="关闭导航" @click="mobileOpen = false">
              <AppIcon name="x" size="sm" />
            </button>
          </div>
          <nav class="ad-nav">
            <template v-for="group in groups" :key="group.label">
              <div class="ad-nav-label">{{ group.label }}</div>
              <router-link
                v-for="item in group.items"
                :key="item.name"
                class="ad-nav-link"
                :class="{ active: isActive(item), planned: item.planned }"
                :to="item.path"
                @click="mobileOpen = false"
              >
                <AppIcon :name="item.icon" size="sm" />
                <span class="ad-nav-text">{{ item.title }}</span>
                <span v-if="item.planned" class="ad-nav-badge">规划</span>
              </router-link>
            </template>
          </nav>
          <div class="ad-sidebar-foot">
            <router-link class="ad-back-media" to="/" @click="mobileOpen = false">
              <AppIcon name="arrowLeft" size="sm" /> 返回媒体中心
            </router-link>
          </div>
        </aside>
      </Transition>
    </div>
  </n-config-provider>
</template>
