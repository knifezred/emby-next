<script setup>
import { ref } from 'vue'
import { NModal, NInput } from 'naive-ui'
import { api, movieQuery } from '@/api/client'
import { usePagedList } from '@/composables/usePagedList'
import { toast, toastError } from '@/stores/toast'

const props = defineProps({ ids: { type: Array, required: true } })
const emit = defineEmits(['close'])
const search = ref('')
const target = ref(null)
const saving = ref(false)
const { rows, page, totalPages, onPage, loading, loadError, load } = usePagedList(
  (paging, signal) => api('/Collections?' + movieQuery({ ...paging, SearchTerm: search.value.trim() }), { signal }),
  { size: 12, search },
)

async function save() {
  if (!target.value || saving.value) return
  saving.value = true
  try {
    await api('/Collections/' + encodeURIComponent(target.value.Id) + '/Items', {
      method: 'POST', body: { Ids: props.ids },
    })
    toast('影片已加入「' + target.value.Name + '」')
    emit('close')
  } catch (err) { toastError(err) }
  finally { saving.value = false }
}
</script>

<template>
  <n-modal show preset="card" title="加入合集" style="width:min(440px, 94vw)"
    :closable="!saving" :mask-closable="!saving" :close-on-esc="!saving" @update:show="emit('close')">
    <n-input v-model:value="search" clearable placeholder="按合集名称搜索" :disabled="saving" />
    <div class="choices">
      <span v-if="loading" class="spinner" />
      <button v-else-if="loadError" class="ad-btn" @click="load">加载失败，重试</button>
      <span v-else-if="!rows.length" class="ad-dim">未找到合集，可前往媒体中心创建。</span>
      <label v-for="row in loading ? [] : rows" :key="row.Id">
        <input v-model="target" type="radio" name="collection" :value="row" :disabled="saving" />
        {{ row.Name }}
      </label>
    </div>
    <div v-if="totalPages > 1" class="ad-row-actions">
      <button class="ad-btn tiny" :disabled="page === 1 || loading" @click="onPage(page - 1)">上一页</button>
      {{ page }} / {{ totalPages }}
      <button class="ad-btn tiny" :disabled="page === totalPages || loading" @click="onPage(page + 1)">下一页</button>
    </div>
    <template #footer>
      <p>将 {{ ids.length }} 部影片加入{{ target ? '「' + target.Name + '」' : '所选合集' }}</p>
      <div class="ad-row-actions">
        <button class="ad-btn" :disabled="saving" @click="emit('close')">取消</button>
        <button class="ad-btn primary" :disabled="!target || saving" @click="save">{{ saving ? '正在添加…' : '确认加入' }}</button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.choices { margin-block: 12px; max-height: 38vh; overflow: auto; }
label { display: flex; gap: 10px; cursor: pointer; border-radius: 6px; padding: 8px; }
label:hover { background: var(--ad-panel-2); }
input { accent-color: var(--ad-accent); }
p { overflow-wrap: anywhere; margin-bottom: 12px; }
</style>
