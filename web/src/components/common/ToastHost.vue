<script setup>
import { toastState, dismissToast } from '@/stores/toast'
</script>

<template>
  <div class="en-toast-host" aria-live="polite">
    <TransitionGroup name="toast">
      <div
        v-for="t in toastState.items"
        :key="t.id"
        class="en-toast"
        :class="t.type"
        role="status"
        @click="dismissToast(t.id)"
      >
        {{ t.message }}
      </div>
    </TransitionGroup>
  </div>
</template>

<style scoped>
.en-toast-host {
  position: fixed;
  left: 50%;
  bottom: 32px;
  transform: translateX(-50%);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  z-index: 4000;
  pointer-events: none;
}
.en-toast {
  pointer-events: auto;
  max-width: min(480px, calc(100vw - 32px));
  padding: 10px 18px;
  border-radius: 999px;
  background: rgba(18, 22, 33, 0.94);
  border: 1px solid rgba(255, 255, 255, 0.12);
  color: #eef2fb;
  font-size: 13px;
  line-height: 1.5;
  box-shadow: 0 12px 34px rgba(0, 0, 0, 0.45);
  backdrop-filter: blur(14px);
  cursor: pointer;
}
.en-toast.error {
  border-color: rgba(255, 107, 107, 0.5);
  color: #ffd7d7;
  background: rgba(46, 18, 20, 0.94);
}
.en-toast.success {
  border-color: rgba(90, 209, 255, 0.4);
}
.toast-enter-active,
.toast-leave-active {
  transition: opacity 180ms var(--ease-out), transform 180ms var(--ease-out);
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(8px) scale(0.97);
}
</style>
