<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import AppIcon from '@/components/common/AppIcon.vue'

const props = defineProps({ groups: Array })
const router = useRouter()
const dialog = ref(null)
const query = ref('')
const active = ref(0)
const input = ref(null)
const matches = computed(() => {
  const q = query.value.trim()
  const links = props.groups.flatMap(group => group.items).filter(it =>
    it.title.includes(q) || it.path.includes(q.toLowerCase()))
  if (q) {
    for (const [path, label] of [['resources', '媒体'], ['files', '文件']]) {
      links.push({ icon: 'search', title: '搜索' + label + '「' + q + '」', path: { name: 'admin-' + path, query: { q } } })
    }
  }
  return links
})
watch(query, () => { active.value = 0 })

function open() {
  query.value = ''
  active.value = 0
  dialog.value.showModal()
  input.value.focus()
}
function move(delta) {
  const count = matches.value.length
  active.value = (active.value + delta + count) % count
  nextTick(() => dialog.value.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' }))
}
function select(item) {
  dialog.value.close()
  router.push(item.path)
}
defineExpose({ open })
</script>

<template>
  <dialog ref="dialog" aria-label="跳转到后台页面或搜索" @click.self="dialog.close()">
    <div class="palette">
      <div class="command-input">
        <AppIcon name="search" />
        <input ref="input" v-model="query" placeholder="跳转到页面，或搜索媒体和文件" autocomplete="off"
          role="combobox" aria-controls="commands" aria-expanded="true" :aria-activedescendant="'cmd-' + active"
          @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)"
          @keydown.enter.prevent="!$event.isComposing && select(matches[active])" />
        <button class="ad-btn tiny" @click="dialog.close()">Esc</button>
      </div>
      <div id="commands" role="listbox">
        <button v-for="(item, index) in matches" :id="'cmd-' + index" :key="index" type="button" tabindex="-1"
          role="option" :aria-selected="index === active" @click="select(item)" @pointermove="active = index">
          <AppIcon :name="item.icon" /> {{ item.title }}
        </button>
      </div>
    </div>
  </dialog>
</template>

<style scoped>
dialog { width: min(540px, 94vw); margin: 14vh auto 0; border-radius: 14px; border: 1px solid var(--ad-border-strong); background: var(--ad-panel); color: var(--ad-text); padding: 0; box-shadow: 0 22px 96px #000a; }
dialog::backdrop { background: #06060a99; backdrop-filter: blur(4px); }
.command-input, [role="option"] { display: flex; align-items: center; gap: 12px; }
.command-input { padding: 16px; border-bottom: 1px solid var(--ad-border); }
input { flex: 1; min-width: 0; background: transparent; outline: none; border: none; font-size: 15px; }
#commands { padding: 6px; max-height: 48vh; overflow: auto; }
[role="option"] { text-align: left; padding: 10px 12px; width: 100%; background: transparent; border: none; border-radius: 7px; color: var(--ad-text-2); overflow-wrap: anywhere; }
[aria-selected=true] { background: var(--ad-accent-soft); color: white; }
.ic { color: var(--ad-text-3); }
</style>
