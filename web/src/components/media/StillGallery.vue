<script setup>
import { ref } from 'vue'
import { imageURL } from '@/api/client'
import AppIcon from '@/components/common/AppIcon.vue'

const props = defineProps({ id: String, count: Number })
const dialog = ref(null)
const index = ref(null)
function url(i, width) {
  return imageURL(props.id, 'Backdrop', width, i)
}
function step(delta) {
  index.value = (index.value + delta + props.count) % props.count
}
function open(i) {
  index.value = i
  dialog.value.showModal()
}
</script>

<template>
  <section id="stills" class="mc-section">
    <div class="mc-section-head">
      <h2>剧照 <span class="mc-facet-head-count">{{ count }}</span></h2>
      <button v-if="count > 8" class="mc-link-btn" @click="open(0)">浏览全部</button>
    </div>
    <div class="mc-stills-grid">
      <a v-for="i in Math.min(count, 8)" :key="i" class="mc-still" :href="url(i - 1, 1600)"
        target="_blank" rel="noopener" @click.exact.prevent="open(i - 1)">
        <img :src="url(i - 1, 480)" loading="lazy" decoding="async" :alt="'剧照 ' + i" />
      </a>
    </div>
    <dialog ref="dialog" aria-label="剧照预览" @click.self="dialog.close()" @close="index = null"
      @keydown.left.prevent="step(-1)" @keydown.right.prevent="step(1)">
      <template v-if="index !== null">
        <img :src="url(index, 1600)" :alt="'剧照 ' + (index + 1)" />
        <div class="controls">
          <button v-if="count > 1" class="mc-icon-btn" aria-label="上一张" @click="step(-1)"><AppIcon name="chevronLeft" /></button>
          {{ index + 1 }} / {{ count }}
          <button v-if="count > 1" class="mc-icon-btn" aria-label="下一张" @click="step(1)"><AppIcon name="chevronRight" /></button>
          <a class="mc-icon-btn" :href="url(index, 1600)" aria-label="在新标签页打开" target="_blank" rel="noopener"><AppIcon name="external" /></a>
          <button class="mc-icon-btn" aria-label="关闭" autofocus @click="dialog.close()"><AppIcon name="x" /></button>
        </div>
      </template>
    </dialog>
  </section>
</template>

<style scoped>
dialog {
  border: none;
  padding: 0;
  background: none;
  color: white;
  max-width: 94vw;
  max-height: 96dvh;
}
dialog::backdrop { background: #06070af5; }
dialog img { max-height: 84dvh; object-fit: contain; border-radius: 8px; }
.controls { display: flex; align-items: center; justify-content: center; gap: 12px; margin-top: 12px; }
</style>
