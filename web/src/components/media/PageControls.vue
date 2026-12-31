<script setup>
import AppIcon from '@/components/common/AppIcon.vue'

const props = defineProps({ page: Number, pages: Number, loading: Boolean })
const emit = defineEmits(['page'])
function jump(event) {
  const n = Math.min(props.pages, Math.max(1, Math.trunc(Number(event.target.value) || props.page)))
  event.target.value = n
  emit('page', n)
}
</script>

<template>
  <nav v-if="pages > 1" class="page-controls" aria-label="分页">
    <button class="mc-icon-btn bordered" aria-label="上一页" :disabled="loading || page === 1" @click="emit('page', page - 1)">
      <AppIcon name="chevronLeft" />
    </button>
    <input type="number" :value="page" :disabled="loading" min="1" :max="pages" aria-label="跳转到第几页"
      @change="jump" @keydown.enter.prevent="$event.target.blur()" />
    <span>/ {{ pages }}</span>
    <button class="mc-icon-btn bordered" aria-label="下一页" :disabled="loading || page >= pages" @click="emit('page', page + 1)">
      <AppIcon name="chevronRight" />
    </button>
  </nav>
</template>

<style scoped>
.page-controls { display: flex; align-items: center; gap: 10px; justify-content: center; margin: 22px 0; color: var(--m-text-2); }
input { width: 76px; height: 34px; background: var(--m-surface); border: 1px solid var(--m-border); border-radius: 8px; text-align: center; }
button:disabled { opacity: .35; cursor: default; }
</style>
