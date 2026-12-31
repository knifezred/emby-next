<script setup>
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { imageURL } from '@/api/client'
import { clampText, fmtRuntime } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const props = defineProps({
  item: { type: Object, required: true },
  selectable: { type: Boolean, default: false },
  selected: { type: Boolean, default: false },
})
const emit = defineEmits(['select', 'toggle-favorite', 'toggle-played'])
const router = useRouter()

const imgError = ref(false)
watch(() => props.item.Id, () => { imgError.value = false })

const poster = computed(() => imageURL(props.item.Id, 'Primary', 160))
const ud = computed(() => props.item.UserData || {})
const meta = computed(() => {
  const out = []
  if (props.item.ProductionYear) out.push(String(props.item.ProductionYear))
  if (!props.item.ProductionYear && props.item.PremiereDate) out.push(String(props.item.PremiereDate).slice(0, 10))
  if (props.item.RunTimeTicks) out.push(fmtRuntime(props.item.RunTimeTicks))
  if (props.item.CommunityRating) out.push(`★ ${Number(props.item.CommunityRating).toFixed(1)}`)
  return out
})

function onClick() {
  if (props.selectable) emit('select')
  else router.push(`/item/${props.item.Id}`)
}
</script>

<template>
  <article
    class="mc-row"
    :class="{ selectable, selected }"
    tabindex="0"
    @click="onClick"
    @keydown.enter.self.prevent="onClick"
  >
    <span v-if="selectable" class="mc-select-mark static" :class="{ on: selected }">
      <AppIcon v-if="selected" name="check" size="sm" />
    </span>
    <div class="mc-row-poster">
      <img v-if="!imgError && (!item.ImageTags || item.ImageTags.Primary)" :src="poster" loading="lazy" decoding="async" alt="" @error="imgError = true" />
      <div v-else class="mc-poster-ph"><AppIcon name="film" /></div>
    </div>
    <div class="mc-row-main">
      <div class="mc-row-title">
        <span>{{ item.Name }}</span>
        <span v-if="item.OriginalTitle" class="mc-row-alt">{{ item.OriginalTitle }}</span>
      </div>
      <div class="mc-row-meta">
        <span v-for="(m, i) in meta" :key="i">{{ m }}</span>
        <span v-if="ud.IsFavorite" class="mc-badge fav"><AppIcon name="heart" size="sm" /> 收藏</span>
        <span v-if="ud.Played" class="mc-badge ok"><AppIcon name="check" size="sm" /> 已看</span>
      </div>
      <p v-if="item.Overview" class="mc-row-desc">{{ clampText(item.Overview, 150) }}</p>
    </div>
    <div v-if="!selectable" class="mc-row-actions">
      <button
        class="mc-row-act"
        :class="{ active: ud.IsFavorite, fav: ud.IsFavorite }"
        type="button"
        :title="ud.IsFavorite ? '取消收藏' : '收藏'"
        :aria-label="ud.IsFavorite ? '取消收藏' : '收藏'"
        @click.stop="emit('toggle-favorite')"
      >
        <AppIcon name="heart" size="sm" />
      </button>
      <button
        class="mc-row-act"
        :class="{ active: ud.Played }"
        type="button"
        :title="ud.Played ? '取消已看' : '标记已看'"
        :aria-label="ud.Played ? '取消已看' : '标记已看'"
        @click.stop="emit('toggle-played')"
      >
        <AppIcon name="checkCircle" size="sm" />
      </button>
    </div>
  </article>
</template>
