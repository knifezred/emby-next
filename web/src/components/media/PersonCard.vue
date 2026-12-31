<script setup>
import { computed } from 'vue'
import { personKindLabel } from '@/utils/labels'
import { initialOf } from '@/utils/format'
import AppIcon from '@/components/common/AppIcon.vue'

const props = defineProps({
  person: { type: Object, required: true },
})
const linkId = computed(() => {
  const id = props.person && props.person.Id ? String(props.person.Id) : ''
  return id.startsWith('p') ? id : ''
})
const sub = computed(() => {
  const p = props.person || {}
  const parts = []
  if (p.Role) parts.push(p.Role)
  if (p.Type && p.Type !== 'Actor') parts.push(personKindLabel(p.Type))
  return parts.join(' · ')
})
</script>

<template>
  <component
    :is="linkId ? 'router-link' : 'div'"
    class="mc-person"
    :class="{ clickable: !!linkId }"
    :to="linkId ? { name: 'person', params: { personId: linkId }, query: { name: person.Name } } : undefined"
  >
    <span class="mc-person-avatar">{{ initialOf(person.Name) }}</span>
    <span class="mc-person-copy">
      <span class="mc-person-name">{{ person.Name }}</span>
      <span class="mc-person-role">{{ sub || personKindLabel(person.Type) || '演员' }}</span>
    </span>
    <AppIcon v-if="linkId" name="chevronRight" size="sm" class="mc-person-arrow" />
  </component>
</template>
