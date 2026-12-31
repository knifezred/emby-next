<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NConfigProvider, darkTheme, zhCN, dateZhCN } from 'naive-ui'
import { logout, session } from '@/api/client'
import { initialOf } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'
import CommandMenu from '@/components/admin/CommandMenu.vue'
import '@/styles/admin.css'

const route = useRoute()
const router = useRouter()

const userOpen = ref(false)
const userEl = ref(null)
const quickSearch = ref('')
const searchEl = ref(null)
const mobileOpen = ref(false)

const commands = ref(null)
const groups = []
for (const child of router.options.routes.find(route => route.path === '/admin').children) {
  const { group: label, icon, title } = child.meta
  let group = groups.find(entry => entry.label === label)
  if (!group) {
    group = { label, items: [] }
    groups.push(group)
  }
  group.items.push({ name: child.name, path: '/admin/' + child.path, icon, title })
}

const themeOverrides = {
  common: {
    primaryColor: '#aba5ff',
    primaryColorHover: '#c2bdff',
    primaryColorPressed: '#635bcc',
    primaryColorSuppl: '#aba5ff',
    borderRadius: '8px',
    borderRadiusSmall: '6px',
    fontSize: '13px',
    fontSizeSmall: '12px',
    fontFamily: 'var(--font-sans)',
    bodyColor: '#111113',
    cardColor: '#19191d',
    modalColor: '#1e1e22',
    popoverColor: '#24242a',
    tableColor: '#19191d',
    tableHeaderColor: '#151518',
    borderColor: 'rgba(255, 255, 255, 0.09)',
    dividerColor: 'rgba(255, 255, 255, 0.07)',
    textColorBase: '#e8ecf4',
    textColor1: '#f2f5fa',
    textColor2: '#c3cad6',
    textColor3: '#a3a3ae',
    hoverColor: 'rgba(255, 255, 255, 0.05)',
  },
  DataTable: {
    thColor: '#151518',
    thTextColor: '#a3a3ae',
    tdColor: '#19191d',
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
    borderHover: '1px solid rgba(157, 149, 255, 0.45)',
    borderFocus: '1px solid rgba(157, 149, 255, 0.65)',
    boxShadowFocus: '0 0 0 2px rgba(157, 149, 255, 0.14)',
    borderRadius: '8px',
  },
  Drawer: {
    color: '#19191d',
    headerBorderBottom: '1px solid rgba(255, 255, 255, 0.07)',
  },
  Modal: {
    color: '#1e1e22',
  },
  Pagination: {
    itemColor: 'transparent',
    itemColorHover: 'rgba(255, 255, 255, 0.06)',
    itemColorActive: 'rgba(157, 149, 255, 0.18)',
    itemColorActiveHover: 'rgba(157, 149, 255, 0.24)',
    itemBorder: '1px solid rgba(255, 255, 255, 0.09)',
    itemBorderActive: '1px solid rgba(157, 149, 255, 0.5)',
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
  if (e.isComposing || e.defaultPrevented || document.querySelector('dialog[open], [role="dialog"]')) return
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    if (!e.repeat) commands.value.open()
    return
  }
  if (e.key === '/' && !e.ctrlKey && !e.metaKey && !e.altKey) {
    const t = e.target
    const typing = t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.tagName === 'SELECT' || t.isContentEditable)
    if (typing) return
    e.preventDefault()
    if (!searchEl.value?.offsetWidth) commands.value.open()
    else {
      const input = searchEl.value.querySelector ? searchEl.value.querySelector('input') : searchEl.value
      if (input && input.focus) input.focus()
    }
  }
}

function goSearch() {
  const q = quickSearch.value.trim()
  if (!q) return
  router.push({ name: 'admin-resources', query: { q } })
  searchEl.value?.querySelector('input')?.blur()
  quickSearch.value = ''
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
      <CommandMenu ref="commands" :groups="groups" />
      <div class="ad-shell">
        <aside class="ad-sidebar">
          <router-link class="ad-brand" to="/admin/overview">
            <img width="27" height="27" src="@/assets/mark.svg" alt="" />
            <span class="ad-brand-copy">
              <span class="ad-brand-name">EmbyNext</span>
              <span class="ad-brand-sub">管理控制台</span>
            </span>
          </router-link>

          <nav class="ad-nav" aria-label="后台导航">
            <template v-for="group in groups" :key="group.label">
              <div class="ad-nav-label">{{ group.label }}</div>
              <router-link
                v-for="item in group.items"
                :key="item.name"
                class="ad-nav-link"
                :class="{ active: isActive(item) }"
                :to="item.path"
              >
                <AppIcon :name="item.icon" size="sm" />
                <span class="ad-nav-text">{{ item.title }}</span>
              </router-link>
            </template>
          </nav>

          <div class="ad-sidebar-foot">
            <div class="ad-env">
              <AppIcon name="database" size="sm" />
              <div class="ad-env-copy">
                <span class="ad-env-title">索引服务</span>
                <span class="ad-env-sub">{{ serverName }}</span>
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
              <button class="ad-command" type="button" aria-label="快速跳转和搜索" @click="commands.open()">
                <AppIcon name="grid" size="sm" /> <span>快速跳转</span> <kbd>Ctrl K</kbd>
              </button>
              <form ref="searchEl" class="ad-quick-search" role="search" @submit.prevent="goSearch">
                <AppIcon name="search" size="sm" />
                <input
                  v-model="quickSearch"
                  type="search"
                  placeholder="搜索媒体资源"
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
            <router-view />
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
              <img width="27" height="27" src="@/assets/mark.svg" alt="" />
              <span class="ad-brand-copy">
                <span class="ad-brand-name">EmbyNext</span>
                <span class="ad-brand-sub">管理控制台</span>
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
                :class="{ active: isActive(item) }"
                :to="item.path"
                @click="mobileOpen = false"
              >
                <AppIcon :name="item.icon" size="sm" />
                <span class="ad-nav-text">{{ item.title }}</span>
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
