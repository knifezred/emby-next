<script setup>
import { computed, ref, watch } from 'vue'
import { imageURL } from '@/api/client'
import { fmtRuntime } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const props = defineProps({
  item: { type: Object, required: true },
  selectable: { type: Boolean, default: false },
  selected: { type: Boolean, default: false },
  quickActions: Boolean,
})
const emit = defineEmits(['select', 'toggle-favorite', 'toggle-played'])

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

</script>

<template>
  <article class="mc-card" :class="{ selectable, selected }">
    <component
      :is="selectable ? 'button' : 'router-link'"
      class="mc-card-link"
      :type="selectable ? 'button' : undefined"
      :aria-pressed="selectable ? selected : undefined"
      :to="selectable ? undefined : '/item/' + item.Id"
      @click="selectable && emit('select')"
    >
      <div class="mc-poster">
        <img
          v-if="!imgError && (!item.ImageTags || item.ImageTags.Primary)"
          :src="poster"
          loading="lazy"
          decoding="async"
          alt=""
          @error="imgError = true"
        />
        <div v-else class="mc-poster-ph">
          <AppIcon name="film" size="lg" />
          <span>{{ item.Name }}</span>
        </div>
        <span v-if="item.CommunityRating && !selectable" class="mc-score">
          <AppIcon name="star" size="sm" /> {{ Number(item.CommunityRating).toFixed(1) }}
        </span>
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
    </component>
    <div v-if="quickActions && !selectable" class="mc-quick-actions">
      <button :aria-label="ud.IsFavorite ? '取消收藏' : '收藏'" :aria-pressed="!!ud.IsFavorite" @click="emit('toggle-favorite')">
        <AppIcon name="heart" />
      </button>
      <button :aria-label="ud.Played ? '取消已看' : '标记已看'" :aria-pressed="!!ud.Played" @click="emit('toggle-played')">
        <AppIcon name="checkCircle" />
      </button>
    </div>
  </article>
</template>
