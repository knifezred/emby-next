import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import { bootSession, setUnauthorizedHandler } from './api/client'
import './styles/tokens.css'
import './styles/media.css'

setUnauthorizedHandler(() => {
  const current = router.currentRoute.value
  if (current.name !== 'login') {
    router.replace({ name: 'login', query: { next: current.fullPath } })
  }
})

async function start() {
  await bootSession()
  const app = createApp(App)
  app.use(router)
  // The Go server exposes the SPA shell at /admin as well; map it to the admin hash route.
  const path = typeof location !== 'undefined' ? location.pathname : ''
  const atAdminPath = path === '/admin' || path === '/admin/'
  const hash = typeof location !== 'undefined' ? location.hash : ''
  if (atAdminPath && (!hash || hash === '#/' || hash === '#')) {
    await router.replace('/admin/overview')
  }
  await router.isReady()
  app.mount('#app')
}

start()
