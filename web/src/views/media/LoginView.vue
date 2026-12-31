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
const reveal = ref(false)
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
  <main class="login">
    <img class="artwork" src="@/assets/horizon.webp" alt="" fetchpriority="high" />
    <header><img width="36" height="36" src="@/assets/mark.svg" alt="" />{{ serverName }}</header>
    <form @submit.prevent="submit">
      <h1>欢迎回来</h1>
      <p>登录你的影视媒体中心</p>
      <label for="login-user">用户名</label>
      <div class="field">
        <AppIcon name="user" />
        <input id="login-user" v-model="username" autocomplete="username" placeholder="输入用户名" required autofocus />
      </div>
      <label for="login-pass">密码</label>
      <div class="field">
        <AppIcon name="lock" />
        <input id="login-pass" v-model="password" :type="reveal ? 'text' : 'password'"
          autocomplete="current-password" placeholder="输入密码" required />
        <button type="button" :aria-label="reveal ? '隐藏密码' : '显示密码'" @click="reveal = !reveal">
          <AppIcon :name="reveal ? 'eyeOff' : 'eye'" />
        </button>
      </div>
      <div v-if="error" role="alert">{{ error }}</div>
      <button class="submit" type="submit" :disabled="loading">
        {{ loading ? '正在登录…' : '登录' }}
        <span v-if="loading" class="spinner" />
        <AppIcon v-else name="arrowRight" />
      </button>
    </form>
    <footer><AppIcon name="shield" size="sm" /> 本机账号认证</footer>
  </main>
</template>

<style scoped>
.login {
  min-height: 100vh;
  min-height: 100svh;
  position: relative;
  isolation: isolate;
  padding: clamp(28px, 5vh, 66px) clamp(32px, 7vw, 160px);
  display: grid;
  grid-template-rows: auto 1fr auto;
  align-items: center;
  gap: 40px;
  background: #080b0c;
}
.artwork, .login::before {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: 65% center;
  z-index: -2;
}
.login::before {
  content: "";
  background: linear-gradient(90deg, #05090af5, #06090baa 30%, transparent 65%);
  z-index: -1;
}
header, footer, button, .field { display: flex; align-items: center; gap: 10px; }
header { font-size: 23px; font-weight: 700; letter-spacing: -.03em; overflow-wrap: anywhere; }
form { width: min(360px, 100%); min-width: 0; }
h1 { font-size: 36px; line-height: 1.25; letter-spacing: -.02em; }
p, footer { color: #b0b9bd; }
p { margin: 10px 0 36px; font-size: 15px; }
label { display: block; margin: 20px 0 9px; font-size: 14px; font-weight: 500; }
.field {
  height: 50px;
  padding: 0 6px 0 16px;
  border: 1px solid #ffffff2b;
  border-radius: 12px;
  background: #ffffff0e;
  backdrop-filter: blur(16px);
  color: #acb4bb;
}
.field:focus-within { border-color: #79e8cc; box-shadow: 0 0 0 3px #79e8cc18; }
input { min-width: 0; flex: 1; height: 100%; outline: 0; background: none; border: none; color: white; font-size: 16px; }
input::placeholder { color: #939ca3; font-size: 14px; }
button { border: none; justify-content: center; background: none; padding: 10px; }
.field button:hover { color: white; }
.submit { width: 100%; height: 50px; background: #83ecd1; color: #08291f; border-radius: 12px; margin-top: 30px; font-size: 16px; font-weight: 650; }
.submit:hover { background: #9df4de; }
.submit:disabled { opacity: .7; }
[role="alert"] { color: #ffb4aa; margin-top: 12px; }
footer { font-size: 12px; }
@media (max-width: 720px) {
  .login { padding: 24px; gap: 24px; justify-items: center; }
  header { justify-self: start; font-size: 20px; }
  h1 { font-size: 28px; }
  p { margin-bottom: 22px; }
  .artwork { object-position: 78% 40%; height: 56%; }
  .login::before { background: linear-gradient(180deg, #05070888, transparent 13%, #080b0cbb 31%, #080b0c 55%); }
  form { margin-top: 20svh; }
}
</style>
