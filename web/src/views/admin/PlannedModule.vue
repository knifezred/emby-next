<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '@/components/common/AppIcon.vue'

const route = useRoute()
const title = computed(() => (route.meta && route.meta.title) || '规划中')
const plan = computed(() => (route.meta && route.meta.planned) || { desc: '', apis: [] })

const shortcuts = [
  { label: '媒体资源', to: '/admin/resources', icon: 'film' },
  { label: '媒体库', to: '/admin/libraries', icon: 'folder' },
  { label: '扫描任务', to: '/admin/scans', icon: 'refresh' },
  { label: '异常与兼容', to: '/admin/issues', icon: 'alert' },
  { label: '存储与缓存', to: '/admin/storage', icon: 'database' },
]
</script>

<template>
  <div class="ad-page">
    <header class="ad-page-head">
      <div>
        <h1>{{ title }}</h1>
        <p>该模块依赖尚未提供的后端接口，当前为架构占位页面</p>
      </div>
      <div class="ad-head-actions">
        <span class="ad-tag warn">规划中</span>
      </div>
    </header>

    <div class="ad-planned">
      <section class="ad-panel">
        <div class="ad-panel-head">
          <h2><AppIcon name="layers" size="sm" /> 模块目标</h2>
        </div>
        <p class="ad-planned-desc">{{ plan.desc }}</p>
      </section>

      <section class="ad-panel">
        <div class="ad-panel-head">
          <h2><AppIcon name="terminal" size="sm" /> 所需后端接口</h2>
          <span class="ad-dim">{{ (plan.apis || []).length }} 项</span>
        </div>
        <ul class="ad-api-list">
          <li v-for="api in plan.apis" :key="api" class="mono">{{ api }}</li>
        </ul>
        <div class="ad-panel-foot">
          为遵守「不修改后端接口与数据库」的约束，本模块不会被前端伪造数据填充；接口确认后可直接在当前框架内接入。
        </div>
      </section>
    </div>

    <section class="ad-panel ad-mt">
      <div class="ad-panel-head">
        <h2><AppIcon name="film" size="sm" /> 现有可用入口</h2>
      </div>
      <div class="ad-shortcuts">
        <router-link v-for="s in shortcuts" :key="s.to" class="ad-shortcut" :to="s.to">
          <AppIcon :name="s.icon" size="sm" /> {{ s.label }}
          <AppIcon name="arrowRight" size="sm" />
        </router-link>
      </div>
    </section>
  </div>
</template>
