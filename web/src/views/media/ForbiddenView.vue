<script setup>
import '@/styles/media.css'
import { useRoute, useRouter } from 'vue-router'
import { logout, session } from '@/api/client'
import { initialOf } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const route = useRoute()
const router = useRouter()

async function switchAccount() {
  try { await logout() } catch (e) { /* ignore */ }
  router.replace({ name: 'login' })
}
</script>

<template>
  <div class="app-media mc-forbidden-page">
    <div class="mc-forbidden-card">
      <span class="mc-forbidden-icon"><AppIcon name="shield" size="lg" /></span>
      <div class="mc-eyebrow">权限不足</div>
      <h1>需要管理员权限</h1>
      <p>媒体管理中心仅对管理员账号开放。当前登录账号为 <strong>{{ session.user && session.user.Name }}</strong>（{{ initialOf(session.user && session.user.Name) }}），没有后台访问权限。</p>
      <p v-if="route.query.from" class="mc-forbidden-path mono">{{ route.query.from }}</p>
      <div class="mc-forbidden-actions">
        <router-link class="mc-btn primary lg" to="/">
          <AppIcon name="home" size="sm" /> 返回媒体中心
        </router-link>
        <button class="mc-btn glass lg" type="button" @click="switchAccount">
          <AppIcon name="logout" size="sm" /> 切换账号
        </button>
      </div>
    </div>
  </div>
</template>
