<script setup>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, deviceId, saveSession, session } from '@/api/client'
import { safeNext } from '@/router'
import AppIcon from '@/components/common/AppIcon.vue'

const route = useRoute()
const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

const serverName = computed(() => (session.server && session.server.ServerName) || 'EmbyNext')

async function submit() {
  if (loading.value) return
  error.value = ''
  if (!username.value.trim() || !password.value) {
    error.value = '请输入用户名和密码'
    return
  }
  loading.value = true
  try {
    const auth = await api('/Users/AuthenticateByName', {
      method: 'POST',
      noAuthRedirect: true,
      headers: {
        'X-Emby-Authorization': `Emby Client="EmbyNext Web", Device="Browser", DeviceId="${deviceId()}", Version="1.0"`,
      },
      body: { Username: username.value.trim(), Pw: password.value },
    })
    saveSession(auth)
    const next = safeNext(route.query.next)
    router.replace(next || '/')
  } catch (err) {
    error.value = (err && err.message) || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="app-media mc-login-page">
    <div class="mc-login-ambient" aria-hidden="true">
      <span class="glow a" />
      <span class="glow b" />
      <span class="grain" />
    </div>
    <div class="mc-login-wrap">
      <div class="mc-login-card">
        <div class="mc-login-brand">
          <span class="mc-logo lg"><AppIcon name="play" /></span>
          <div>
            <h1>{{ serverName }}</h1>
            <p>影视媒体中心</p>
          </div>
        </div>
        <p class="mc-login-lead">登录后浏览影片海报、最近入库、合集与个人收藏。</p>
        <form class="mc-login-form" @submit.prevent="submit">
          <label class="mc-field" for="login-user">
            <span>用户名</span>
            <input
              id="login-user"
              v-model="username"
              type="text"
              autocomplete="username"
              placeholder="输入用户名"
              required
              autofocus
            />
          </label>
          <label class="mc-field" for="login-pass">
            <span>密码</span>
            <input
              id="login-pass"
              v-model="password"
              type="password"
              autocomplete="current-password"
              placeholder="输入密码"
              required
            />
          </label>
          <div v-if="error" class="mc-login-error" role="alert">{{ error }}</div>
          <button class="mc-btn primary lg wide" type="submit" :disabled="loading">
            <span v-if="loading" class="spinner" />
            {{ loading ? '正在登录…' : '登录' }}
          </button>
        </form>
        <div class="mc-login-foot">
          <span><AppIcon name="shield" size="sm" /> 本机账号认证</span>
          <span>Emby 兼容</span>
        </div>
      </div>
    </div>
  </div>
</template>
