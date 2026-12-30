<script setup>
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: '' },
  desc: { type: String, default: '' },
  confirmText: { type: String, default: '确定' },
  cancelText: { type: String, default: '取消' },
  danger: { type: Boolean, default: false },
  busy: { type: Boolean, default: false },
  hideCancel: { type: Boolean, default: false },
  width: { type: Number, default: 440 },
})
const emit = defineEmits(['confirm', 'cancel'])
const panel = ref(null)

function requestCancel() {
  if (props.busy) return
  emit('cancel')
}

function onKeydown(e) {
  if (e.key === 'Escape') {
    e.stopPropagation()
    requestCancel()
  }
}

watch(() => props.open, async (open) => {
  if (typeof document === 'undefined') return
  if (open) {
    document.addEventListener('keydown', onKeydown)
    await nextTick()
    const el = panel.value
    const focusable = el && el.querySelector('input, textarea, select, button.primary, button.danger')
    if (focusable && typeof focusable.focus === 'function') focusable.focus()
  } else {
    document.removeEventListener('keydown', onKeydown)
  }
})

onBeforeUnmount(() => {
  if (typeof document !== 'undefined') document.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <Teleport to="body">
    <Transition name="en-modal">
      <div v-if="open" class="en-modal-overlay" @click.self="requestCancel">
        <div
          ref="panel"
          class="en-modal-panel"
          role="dialog"
          aria-modal="true"
          :style="{ width: `min(${width}px, calc(100vw - 32px))` }"
        >
          <button v-if="!hideCancel" class="en-modal-x" type="button" aria-label="关闭" @click="requestCancel">
            <AppIcon name="x" size="sm" />
          </button>
          <h3 v-if="title" class="en-modal-title">{{ title }}</h3>
          <p v-if="desc" class="en-modal-desc">{{ desc }}</p>
          <div v-if="$slots.default" class="en-modal-body">
            <slot />
          </div>
          <div class="en-modal-actions">
            <button v-if="!hideCancel" class="en-btn" type="button" :disabled="busy" @click="requestCancel">{{ cancelText }}</button>
            <button
              class="en-btn"
              :class="danger ? 'danger' : 'primary'"
              type="button"
              :disabled="busy"
              @click="emit('confirm')"
            >
              {{ busy ? '处理中…' : confirmText }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.en-modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 3100;
  display: grid;
  place-items: center;
  padding: 20px;
  background: rgba(3, 5, 10, 0.66);
  backdrop-filter: blur(8px);
}
.en-modal-panel {
  position: relative;
  padding: 26px 26px 22px;
  border-radius: 20px;
  background: linear-gradient(180deg, rgba(26, 31, 46, 0.98), rgba(15, 18, 29, 0.98));
  border: 1px solid rgba(255, 255, 255, 0.1);
  box-shadow: 0 28px 80px rgba(0, 0, 0, 0.6), inset 0 1px 0 rgba(255, 255, 255, 0.05);
}
.en-modal-x {
  position: absolute;
  top: 14px;
  right: 14px;
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  border-radius: 50%;
  border: 1px solid transparent;
  background: transparent;
  color: rgba(235, 241, 255, 0.6);
  transition: background var(--dur-fast), color var(--dur-fast);
}
.en-modal-x:hover {
  background: rgba(255, 255, 255, 0.08);
  color: #fff;
}
.en-modal-title {
  font-size: 18px;
  font-weight: 650;
  letter-spacing: -0.01em;
  padding-right: 28px;
}
.en-modal-desc {
  margin-top: 8px;
  font-size: 13px;
  line-height: 1.65;
  color: rgba(232, 238, 255, 0.64);
}
.en-modal-body {
  margin-top: 16px;
}
.en-modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 22px;
}
.en-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 36px;
  padding: 0 16px;
  border-radius: 10px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  background: rgba(255, 255, 255, 0.04);
  color: #e9eefb;
  font-size: 13px;
  font-weight: 550;
  transition: background var(--dur-fast), border-color var(--dur-fast), transform var(--dur-fast);
}
.en-btn:hover:not(:disabled) { background: rgba(255, 255, 255, 0.09); }
.en-btn:active:not(:disabled) { transform: scale(0.98); }
.en-btn:disabled { opacity: 0.5; cursor: not-allowed; }
.en-btn.primary {
  border-color: transparent;
  background: linear-gradient(135deg, #7c9cff, #5ad1ff);
  color: #07101f;
  font-weight: 650;
}
.en-btn.primary:hover:not(:disabled) { filter: brightness(1.07); background: linear-gradient(135deg, #7c9cff, #5ad1ff); }
.en-btn.danger {
  border-color: rgba(255, 107, 107, 0.4);
  background: rgba(255, 107, 107, 0.16);
  color: #ffc9c9;
}
.en-btn.danger:hover:not(:disabled) { background: rgba(255, 107, 107, 0.25); }
.en-modal-enter-active,
.en-modal-leave-active {
  transition: opacity 180ms var(--ease-out);
}
.en-modal-enter-active .en-modal-panel,
.en-modal-leave-active .en-modal-panel {
  transition: transform 200ms var(--ease-spring), opacity 180ms var(--ease-out);
}
.en-modal-enter-from,
.en-modal-leave-to { opacity: 0; }
.en-modal-enter-from .en-modal-panel,
.en-modal-leave-to .en-modal-panel {
  opacity: 0;
  transform: scale(0.95) translateY(8px);
}
</style>
