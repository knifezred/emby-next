<script setup>
import { onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { api } from '@/api/client'
import AppIcon from '@/components/common/AppIcon.vue'

const props = defineProps({ genre: String, year: String })
const emit = defineEmits(['change'])
const open = ref(!!(props.genre || props.year))
const facets = shallowRef(null)
const error = ref('')
let pending = false
const request = new AbortController()

async function load() {
  if (pending) return
  pending = true
  error.value = ''
  try {
    facets.value = await api('/EmbyNext/Facets?Limit=1', { signal: request.signal })
  } catch (err) {
    if (!request.signal.aborted) error.value = err.message
  } finally { pending = false }
}
watch(open, value => {
  if (value && !facets.value) load()
}, { immediate: true })
onBeforeUnmount(() => request.abort())
</script>

<template>
  <button class="mc-select-toggle" :class="{ active: open || genre || year }" type="button"
    :aria-expanded="open" @click="open = !open">
    <AppIcon name="filter" size="sm" /> 筛选{{ genre || year ? ' · ' + [genre, year].filter(Boolean).length : '' }}
  </button>
  <div v-if="open" class="mc-filter-panel">
    <template v-if="facets">
      <select aria-label="影片类型" class="mc-select" :value="genre" @change="emit('change', $event.target.value, year)">
        <option value="">全部类型</option>
        <option v-for="g in facets.genres" :key="g.name" :value="g.name">{{ g.name }}</option>
      </select>
      <select aria-label="上映年份" class="mc-select" :value="year" @change="emit('change', genre, $event.target.value)">
        <option value="">全部年份</option>
        <option v-for="y in facets.years" :key="y.year" :value="String(y.year)">{{ y.year }}</option>
      </select>
    </template>
    <button v-else-if="error" class="mc-link-btn" @click="load">加载失败，重试</button>
    <span v-else class="spinner" />
    <button v-if="year || genre" class="mc-link-btn" @click="emit('change', '', '')">清除类型与年份</button>
  </div>
</template>
