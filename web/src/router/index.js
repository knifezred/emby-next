import { createRouter, createWebHashHistory } from 'vue-router'
import { session, isAdmin } from '@/api/client'
import { restoreScroll } from '@/utils/scroll'

const routes = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/media/LoginView.vue'),
    meta: { public: true, title: '登录' },
  },
  {
    path: '/forbidden',
    name: 'forbidden',
    component: () => import('@/views/media/ForbiddenView.vue'),
    meta: { title: '需要管理员权限' },
  },
  {
    path: '/',
    component: () => import('@/layouts/MediaLayout.vue'),
    children: [
      {
        path: '',
        name: 'home',
        component: () => import('@/views/media/HomeView.vue'),
        meta: { title: '首页', nav: 'home' },
      },
      {
        path: 'movies',
        name: 'movies',
        component: () => import('@/views/media/BrowseView.vue'),
        meta: { title: '电影', nav: 'movies' },
      },
      {
        path: 'library/:id',
        name: 'library',
        component: () => import('@/views/media/BrowseView.vue'),
        meta: { title: '媒体库', nav: 'movies' },
      },
      {
        path: 'search',
        name: 'search',
        component: () => import('@/views/media/BrowseView.vue'),
        meta: { title: '搜索', nav: 'search' },
      },
      {
        path: 'favorites',
        name: 'favorites',
        component: () => import('@/views/media/BrowseView.vue'),
        meta: { title: '收藏', nav: 'favorites' },
      },
      {
        path: 'watched',
        name: 'watched',
        component: () => import('@/views/media/BrowseView.vue'),
        meta: { title: '已看', nav: 'watched' },
      },
      {
        path: 'person/:personId',
        name: 'person',
        component: () => import('@/views/media/BrowseView.vue'),
        meta: { title: '演员作品', nav: 'movies' },
      },
      {
        path: 'item/:id',
        name: 'item',
        component: () => import('@/views/media/DetailView.vue'),
        meta: { title: '影片详情', nav: '' },
      },
      {
        path: 'collections',
        name: 'collections',
        component: () => import('@/views/media/CollectionsView.vue'),
        meta: { title: '合集', nav: 'collections' },
      },
      {
        path: 'collection/:id',
        name: 'collection',
        component: () => import('@/views/media/CollectionDetailView.vue'),
        meta: { title: '合集详情', nav: 'collections' },
      },
      {
        path: 'people',
        name: 'people',
        component: () => import('@/views/media/PeopleView.vue'),
        meta: { title: '演员', nav: 'people' },
      },
      {
        path: 'tags',
        name: 'tags',
        component: () => import('@/views/media/TagsView.vue'),
        meta: { title: '标签', nav: 'tags' },
      },
    ],
  },
  {
    path: '/admin',
    component: () => import('@/layouts/AdminLayout.vue'),
    meta: { admin: true, layout: 'admin' },
    redirect: '/admin/overview',
    children: [
      {
        path: 'overview',
        name: 'admin-overview',
        component: () => import('@/views/admin/AdminOverview.vue'),
        meta: { admin: true, title: '概览', group: '总览', icon: 'activity' },
      },
      {
        path: 'libraries',
        name: 'admin-libraries',
        component: () => import('@/views/admin/AdminLibraries.vue'),
        meta: { admin: true, title: '媒体库', group: '媒体', icon: 'folder' },
      },
      {
        path: 'scans',
        name: 'admin-scans',
        component: () => import('@/views/admin/AdminScans.vue'),
        meta: { admin: true, title: '扫描任务', group: '媒体', icon: 'refresh' },
      },
      {
        path: 'resources',
        name: 'admin-resources',
        component: () => import('@/views/admin/AdminResources.vue'),
        meta: { admin: true, title: '媒体资源', group: '媒体', icon: 'film' },
      },
      {
        path: 'issues',
        name: 'admin-issues',
        component: () => import('@/views/admin/AdminIssues.vue'),
        meta: { admin: true, title: '异常与兼容', group: '媒体', icon: 'alert' },
      },
      {
        path: 'files',
        name: 'admin-files',
        component: () => import('@/views/admin/AdminFiles.vue'),
        meta: { admin: true, title: '文件管理', group: '媒体', icon: 'hardDrive' },
      },
      {
        path: 'duplicates',
        name: 'admin-duplicates',
        component: () => import('@/views/admin/AdminDuplicates.vue'),
        meta: { admin: true, title: '重复文件', group: '媒体', icon: 'layers' },
      },
      {
        path: 'metadata',
        name: 'admin-metadata',
        component: () => import('@/views/admin/AdminMetadata.vue'),
        meta: { admin: true, title: '元数据维护', group: '资料', icon: 'edit' },
      },
      {
        path: 'people',
        name: 'admin-people',
        component: () => import('@/views/admin/AdminPeople.vue'),
        meta: { admin: true, title: '演员与标签', group: '资料', icon: 'users' },
      },
      {
        path: 'storage',
        name: 'admin-storage',
        component: () => import('@/views/admin/AdminStorage.vue'),
        meta: { admin: true, title: '存储与缓存', group: '系统', icon: 'database' },
      },
      {
        path: 'users',
        name: 'admin-users',
        component: () => import('@/views/admin/AdminUsers.vue'),
        meta: { admin: true, title: '账号管理', group: '系统', icon: 'shield' },
      },
      {
        path: 'settings',
        name: 'admin-settings',
        component: () => import('@/views/admin/AdminSettings.vue'),
        meta: { admin: true, title: '系统设置', group: '系统', icon: 'settings' },
      },
      {
        path: 'logs',
        name: 'admin-logs',
        component: () => import('@/views/admin/AdminLogs.vue'),
        meta: { admin: true, title: '日志', group: '系统', icon: 'terminal' },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/media/MediaPlaceholderView.vue'),
    meta: { title: '页面不存在', placeholder: '你访问的页面不存在或已被移动。' },
  },
]

const router = createRouter({
  history: createWebHashHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) return restoreScroll(savedPosition)
    return { top: 0 }
  },
})

export function safeNext(value) {
  const v = Array.isArray(value) ? value[0] : value
  if (typeof v !== 'string') return ''
  if (!v.startsWith('/') || v.startsWith('//')) return ''
  if (v.startsWith('/login')) return ''
  return v
}

// Pure guard so auth/permission rules can be unit-tested without a browser.
// `snapshot` defaults to the live client session.
export function resolveGuard(to, snapshot) {
  const auth = snapshot || { token: session.token, admin: isAdmin.value }
  if (to.meta && to.meta.public) {
    if (to.name === 'login' && auth.token) {
      const next = safeNext(to.query && to.query.next)
      if (next) return next
      return { name: 'home' }
    }
    return true
  }
  if (!auth.token) {
    return { name: 'login', query: { next: to.fullPath } }
  }
  if ((to.matched || []).some((r) => r.meta && r.meta.admin)) {
    if (!auth.admin) {
      return { name: 'forbidden', query: { from: to.fullPath } }
    }
  }
  return true
}

router.beforeEach((to) => resolveGuard(to))

router.afterEach((to) => {
  const meta = to.matched.reduce((acc, r) => (r.meta && r.meta.title ? r.meta : acc), {})
  const serverName = (session.server && session.server.ServerName) || 'EmbyNext'
  const isAdminRoute = to.matched.some((r) => r.meta && r.meta.admin)
  const title = meta.title || ''
  if (isAdminRoute) {
    document.title = title ? `${title} · 媒体管理中心` : '媒体管理中心'
  } else {
    document.title = title ? `${title} · ${serverName}` : serverName
  }
})

export default router
