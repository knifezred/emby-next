<script setup>
import { computed, ref, watch } from 'vue'
import { imageURL } from '@/api/client'
import { fmtRuntime } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const props = defineProps({
  item: { type: Object, required: true },
  selectable: { type: Boolean, default: false },
  selected: { type: Boolean, default: false },
})
const emit = defineEmits(['select'])

const imgError = ref(false)
watch(() => props.item.Id, () => { imgError.value = false })

const poster = computed(() => imageURL(props.item.Id, 'Primary', 360))
const ud = computed(() => props.item.UserData || {})
const sub = computed(() => {
  const out = []
  if (props.item.ProductionYear) out.push(String(props.item.ProductionYear))
  if (props.item.RunTimeTicks) out.push(fmtRuntime(props.item.RunTimeTicks))
  return out
})

function onCardClick(navigate) {
  if (props.selectable) emit('select')
  else navigate()
}
</script>

<template>
  <RouterLink :to="`/item/${item.Id}`" custom v-slot="{ navigate }">
    <article
      class="mc-card"
      :class="{ selectable, selected }"
      tabindex="0"
      @click="onCardClick(navigate)"
      @keydown.enter.prevent="onCardClick(navigate)"
    >
      <div class="mc-poster">
        <img
          v-if="!imgError"
          :src="poster"
          loading="lazy"
          decoding="async"
          alt=""
          @error="imgError = true"
        />
        <div v-else class="mc-poster-ph">
          <AppIcon name="film" size="lg" />
          <span>暂无海报</span>
        </div>
        <div class="mc-poster-shade" />
        <div class="mc-badges">
          <span v-if="ud.IsFavorite" class="mc-badge fav"><AppIcon name="heart" size="sm" /> 收藏</span>
          <span v-if="ud.Played" class="mc-badge ok"><AppIcon name="check" size="sm" /> 已看</span>
        </div>
        <span v-if="selectable" class="mc-select-mark" :class="{ on: selected }">
          <AppIcon v-if="selected" name="check" size="sm" />
        </span>
      </div>
      <div class="mc-card-meta">
        <div class="mc-card-title" :title="item.Name">{{ item.Name }}</div>
        <div class="mc-card-sub">
          <span v-for="(s, i) in sub" :key="i">{{ s }}</span>
        </div>
      </div>
    </article>
  </RouterLink>
</template>
