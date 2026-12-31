<script setup>
import { ref } from 'vue'
import { useRoute } from 'vue-router'
import { api, movieQuery } from '@/api/client'
import { usePagedList } from '@/composables/usePagedList'
import PageControls from '@/components/media/PageControls.vue'
import { fmtNum, initialOf } from '@/utils/format'
import { personKindLabel } from '@/utils/labels'
import AppIcon from '@/components/common/AppIcon.vue'

const route = useRoute()

const q = ref(String(route.query.q || ''))
const { rows, page, totalPages, total, loading, loadError: error, load, onPage } = usePagedList(
  async (paging, signal) => {
    const query = movieQuery({ ...paging, Q: q.value.trim() })
    const data = await api('/EmbyNext/Facets?' + query, { signal })
    return data.people
  },
  { size: 60, search: q },
)

function kindText(p) {
  const kinds = (p.kinds || []).map((k) => personKindLabel(k))
  return kinds.length ? kinds.join(' / ') : '演员'
}

</script>

<template>
  <div class="mc-page">
    <header class="mc-page-head">
      <div>
        <div class="mc-eyebrow">影人目录</div>
        <h1 class="mc-page-title">演员</h1>
      </div>
      <div v-if="!loading || total" class="mc-head-count">
        <span class="mc-head-count-num">{{ fmtNum(total) }}</span>
        <span class="mc-head-count-label">位影人</span>
      </div>
    </header>

    <div class="mc-toolbar">
      <div class="mc-toolbar-row">
        <form class="mc-inline-search" role="search" @submit.prevent="load">
          <AppIcon name="search" size="sm" />
          <input v-model="q" type="search" placeholder="搜索演员姓名" aria-label="搜索演员" autocomplete="off" />
          <button class="mc-search-apply" type="submit">搜索</button>
        </form>
      </div>
    </div>

    <div v-if="loading && !rows.length" class="mc-people-grid" aria-hidden="true">
      <div v-for="i in 12" :key="i" class="mc-skeleton-person">
        <div class="mc-skeleton-avatar" />
        <div class="mc-skeleton-lines">
          <div class="mc-skeleton-line" />
          <div class="mc-skeleton-line short" />
        </div>
      </div>
    </div>

    <div v-else-if="error && !rows.length" class="mc-empty">
      <div class="mc-empty-icon"><AppIcon name="alert" size="lg" /></div>
      <div class="mc-empty-title">加载失败</div>
      <div class="mc-empty-desc">{{ error }}</div>
      <button class="mc-btn primary" type="button" @click="load">重新加载</button>
    </div>

    <div v-else-if="!rows.length && !loading" class="mc-empty">
      <div class="mc-empty-icon"><AppIcon name="users" size="lg" /></div>
      <div class="mc-empty-title">没有找到影人</div>
      <div class="mc-empty-desc">{{ q ? '尝试更换关键字，或清空搜索查看全部演员。' : '导入带演职人员信息的 NFO 后，会在这里汇总显示。' }}</div>
      <button v-if="q" class="mc-btn" type="button" @click="q = ''">清空搜索</button>
    </div>

    <template v-else>
      <div class="mc-people-grid">
        <router-link
          v-for="p in rows"
          :key="p.id"
          class="mc-person clickable"
          :to="{ name: 'person', params: { personId: 'p' + p.id }, query: { name: p.name } }"
        >
          <span class="mc-person-avatar">{{ initialOf(p.name) }}</span>
          <span class="mc-person-copy">
            <span class="mc-person-name">{{ p.name }}</span>
            <span class="mc-person-role">{{ kindText(p) }} · {{ fmtNum(p.movieCount) }} 部作品</span>
          </span>
          <AppIcon name="chevronRight" size="sm" class="mc-person-arrow" />
        </router-link>
      </div>

      <PageControls :page="page" :pages="totalPages" :loading="loading" @page="onPage" />
    </template>
  </div>
</template>
