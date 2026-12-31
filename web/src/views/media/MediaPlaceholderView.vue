<script setup>
import '@/styles/media.css'
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '@/components/common/AppIcon.vue'

const route = useRoute()
const notFound = computed(() => route.name === 'not-found')
const message = computed(() => (route.meta && route.meta.placeholder) || '该页面暂不可用。')
</script>

<template>
  <div class="app-media mc-placeholder-page">
    <div class="mc-page">
      <div class="mc-empty">
        <div class="mc-empty-icon"><AppIcon :name="notFound ? 'film' : 'tv'" size="lg" /></div>
        <div class="mc-empty-title">{{ notFound ? '页面不存在' : (route.meta.title || '即将支持') }}</div>
        <div class="mc-empty-desc">{{ message }}</div>
        <router-link class="mc-btn primary" to="/">
          <AppIcon name="home" size="sm" /> 返回媒体中心
        </router-link>
      </div>
    </div>
  </div>
</template>
