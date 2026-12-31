<script setup>
import { computed, ref, watch } from 'vue'
import { toast } from '@/stores/toast'
import AppIcon from '@/components/common/AppIcon.vue'
import CollectionPicker from './CollectionPicker.vue'

const props = defineProps({ rows: { type: Array, required: true }, files: Boolean, loading: Boolean })
const selected = defineModel({ type: Array, required: true })
const choosing = ref(false)
const items = computed(() => {
  const ids = new Set(selected.value)
  return props.rows.filter(it => ids.has(it.id))
})
const movieIds = computed(() => [...new Set(items.value.map(it => props.files ? it.movieId : it.id))])

watch([() => props.loading, () => props.rows], () => {
  selected.value = []
  choosing.value = false
})

async function copy() {
  const lines = items.value.map(it => props.files ? it.path || it.relativePath : it.title)
  try {
    await navigator.clipboard.writeText(lines.join('\n'))
    toast('已复制 ' + lines.length + ' 条记录')
  } catch {
    toast('无法访问剪贴板，请使用导出清单', 'error')
  }
}

function download() {
  const blob = new Blob([JSON.stringify(items.value, null, 2)], { type: 'application/json' })
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = props.files ? 'files.json' : 'movies.json'
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}
</script>

<template>
  <div v-if="!loading && items.length" class="ad-batch">
    <strong>本页已选 {{ items.length }} 项</strong>
    <button class="ad-btn primary" @click="choosing = true"><AppIcon name="layers" size="sm" /> 加入合集</button>
    <button class="ad-btn" @click="copy"><AppIcon name="copy" size="sm" /> 复制{{ files ? '路径' : '片名' }}</button>
    <button class="ad-btn" @click="download">导出清单</button>
    <button class="ad-btn ghost" @click="selected = []">取消选择</button>
    <CollectionPicker v-if="choosing" :ids="movieIds" @close="choosing = false" />
  </div>
</template>
