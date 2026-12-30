import { createRouter, createWebHashHistory } from 'vue-router'
import { session, isAdmin } from '@/api/client'
import MediaLayout from '@/layouts/MediaLayout.vue'

const planned = (title, group, desc, apis) => ({
  title,
  group,
  planned: { desc, apis },
})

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
    component: MediaLayout,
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
        component: () => import('@/views/media/MediaPlaceholderView.vue'),
        meta: {
          title: '演员',
          nav: '',
          placeholder: '演员目录需要后端提供演员枚举接口（例如 /EmbyNext/Facets）。目前可以从任意影片详情点击演员卡片查看其全部作品。',
        },
      },
      {
        path: 'tags',
        name: 'tags',
        component: () => import('@/views/media/MediaPlaceholderView.vue'),
        meta: {
          title: '标签',
          nav: '',
          placeholder: '类型与标签目录需要后端提供聚合枚举接口。目前可在影片详情查看类型与标签，并通过搜索框按关键词检索。',
        },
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
        component: () => import('@/views/admin/PlannedModule.vue'),
        meta: {
          admin: true,
          icon: 'hardDrive',
          ...planned('文件管理', '规划中', '按文件维度浏览 STRM 文件、路径、资源归属与分段状态，支持筛选与定位所属影片。', [
            'GET /EmbyNext/Admin/Files（分页、媒体库、状态、关键词筛选）',
            'GET /EmbyNext/Admin/Files/{id}（归属影片 / 版本 / 资源 / 异常）',
          ]),
        },
      },
      {
        path: 'duplicates',
        name: 'admin-duplicates',
        component: () => import('@/views/admin/PlannedModule.vue'),
        meta: {
          admin: true,
          icon: 'layers',
          ...planned('重复文件管理', '规划中', '检测番号重复、同标题多版本、相同文件大小或路径相似的媒体文件，并给出人工核对视图。', [
            'GET /EmbyNext/Admin/Duplicates（按番号 / 大小 / 路径相似度检测）',
          ]),
        },
      },
      {
        path: 'metadata',
        name: 'admin-metadata',
        component: () => import('@/views/admin/PlannedModule.vue'),
        meta: {
          admin: true,
          icon: 'edit',
          ...planned('元数据维护', '规划中', '编辑影片标题、简介、类型、标签与演员，并安全写回 movie.nfo 后重新索引。', [
            'PATCH /EmbyNext/Items/{id}（元数据字段更新）',
            'POST /EmbyNext/Admin/Metadata/WriteNFO（写回 NFO 并重扫）',
          ]),
        },
      },
      {
        path: 'people',
        name: 'admin-people',
        component: () => import('@/views/admin/PlannedModule.vue'),
        meta: {
          admin: true,
          icon: 'users',
          ...planned('演员与标签', '规划中', '演员、类型、标签的聚合列表与维护，包括合并、重命名和作品数统计。', [
            'GET /EmbyNext/Admin/People（列表、作品数、搜索）',
            'GET /EmbyNext/Facets（类型 / 标签及计数）',
            'PATCH /EmbyNext/Admin/People/{id}（合并 / 重命名）',
          ]),
        },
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
        component: () => import('@/views/admin/PlannedModule.vue'),
        meta: {
          admin: true,
          icon: 'settings',
          ...planned('系统设置', '规划中', '配置缓存上限、扫描行为等运行参数；当前仅可在「存储与缓存」查看现有配置。', [
            'GET /EmbyNext/Admin/Settings',
            'PUT /EmbyNext/Admin/Settings（缓存上限、扫描并发等）',
          ]),
        },
      },
      {
        path: 'logs',
        name: 'admin-logs',
        component: () => import('@/views/admin/PlannedModule.vue'),
        meta: {
          admin: true,
          icon: 'terminal',
          ...planned('日志', '规划中', '查看服务运行日志、扫描日志与错误追踪。', [
            'GET /EmbyNext/Admin/Logs?tail=500（服务运行与扫描日志）',
          ]),
        },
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
    if (savedPosition) return savedPosition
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
