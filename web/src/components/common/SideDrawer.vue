<script setup>
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: '' },
  width: { type: Number, default: 440 },
})
const emit = defineEmits(['close'])

const panel = ref(null)
let previousFocus

function onKeydown(e) {
  if (e.key === 'Tab' && panel.value) {
    const focusable = panel.value.querySelectorAll('button:enabled, input:enabled, a[href]')
    const first = focusable[0]
    const last = focusable[focusable.length - 1]
    if (e.shiftKey && document.activeElement === first) {
      e.preventDefault()
      last?.focus()
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault()
      first?.focus()
    }
  }
  if (e.key === 'Escape') {
    e.stopPropagation()
    emit('close')
  }
}

function lockScroll(lock) {
  if (typeof document === 'undefined') return
  document.body.style.overflow = lock ? 'hidden' : ''
  if (lock) document.addEventListener('keydown', onKeydown)
  else document.removeEventListener('keydown', onKeydown)
}

watch(() => props.open, async open => {
  lockScroll(open)
  if (open) {
    previousFocus = document.activeElement
    await nextTick()
    panel.value?.querySelector('input[type="search"], button')?.focus()
  } else {
    previousFocus?.focus({ preventScroll: true })
  }
})
onBeforeUnmount(() => {
  if (typeof document !== 'undefined') {
    document.removeEventListener('keydown', onKeydown)
    document.body.style.overflow = ''
  }
})
</script>

<template>
  <Teleport to="body">
    <Transition name="en-drawer">
      <div v-if="open" class="en-drawer-wrap">
        <div class="en-drawer-scrim" @click="emit('close')" />
        <aside
          ref="panel"
          class="en-drawer-panel"
          :aria-label="title"
          role="dialog"
          aria-modal="true"
          :style="{ width: `min(${width}px, 100vw)` }"
        >
          <header class="en-drawer-head">
            <div class="en-drawer-title">{{ title }}</div>
            <button class="en-drawer-x" type="button" aria-label="关闭" @click="emit('close')">
              <AppIcon name="x" size="sm" />
            </button>
          </header>
          <div class="en-drawer-body">
            <slot />
          </div>
          <footer v-if="$slots.footer" class="en-drawer-foot">
            <slot name="footer" />
          </footer>
        </aside>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.en-drawer-wrap { position: fixed; inset: 0; z-index: 3050; }
.en-drawer-scrim {
  position: absolute;
  inset: 0;
  background: rgba(2, 4, 9, 0.62);
  backdrop-filter: blur(4px);
}
.en-drawer-panel {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  display: flex;
  flex-direction: column;
  background: linear-gradient(180deg, rgba(22, 27, 42, 0.985), rgba(12, 15, 24, 0.99));
  border-left: 1px solid rgba(255, 255, 255, 0.09);
  box-shadow: -30px 0 80px rgba(0, 0, 0, 0.55);
}
.en-drawer-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 20px 22px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.07);
}
.en-drawer-title {
  font-size: 16px;
  font-weight: 650;
  letter-spacing: -0.01em;
}
.en-drawer-x {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  border: 0;
  background: rgba(255, 255, 255, 0.05);
  color: rgba(235, 241, 255, 0.7);
  transition: background var(--dur-fast), color var(--dur-fast);
}
.en-drawer-x:hover { background: rgba(255, 255, 255, 0.12); color: #fff; }
.en-drawer-body {
  flex: 1;
  overflow-y: auto;
  padding: 20px 22px 28px;
}
.en-drawer-foot {
  padding: 16px 22px;
  border-top: 1px solid rgba(255, 255, 255, 0.07);
}
.en-drawer-enter-active,
.en-drawer-leave-active { transition: opacity 200ms var(--ease-out); }
.en-drawer-enter-active .en-drawer-panel,
.en-drawer-leave-active .en-drawer-panel {
  transition: transform 240ms var(--ease-out);
}
.en-drawer-enter-from,
.en-drawer-leave-to { opacity: 0; }
.en-drawer-enter-from .en-drawer-panel,
.en-drawer-leave-to .en-drawer-panel { transform: translateX(100%); }
</style>
