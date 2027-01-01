<script setup>
import { nextTick, ref, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: '请确认' },
  message: { type: String, default: '' },
  danger: { type: Boolean, default: false },
})

const emit = defineEmits(['confirm', 'cancel'])
const dialog = ref(null)
const confirmBtn = ref(null)

watch(() => props.open, async (on) => {
  if (!on) return
  await nextTick()
  confirmBtn.value?.focus()
})

function trapTab(e) {
  if (e.key !== 'Tab' || !dialog.value) return
  const nodes = [...dialog.value.querySelectorAll('button')]
  if (!nodes.length) return
  const first = nodes[0]
  const last = nodes[nodes.length - 1]
  if (e.shiftKey && document.activeElement === first) {
    e.preventDefault()
    last.focus()
  } else if (!e.shiftKey && document.activeElement === last) {
    e.preventDefault()
    first.focus()
  }
}
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="modal-backdrop" @click.self="emit('cancel')" @keydown.esc="emit('cancel')">
      <div ref="dialog" class="modal" role="dialog" aria-modal="true" @keydown="trapTab" @keydown.esc="emit('cancel')">
        <header class="modal-head">
          <h3>{{ title }}</h3>
          <button type="button" class="close-btn" aria-label="关闭" @click="emit('cancel')">×</button>
        </header>
        <p class="modal-body">{{ message }}</p>
        <footer class="modal-foot">
          <button type="button" class="btn" @click="emit('cancel')">取消</button>
          <button ref="confirmBtn" type="button" class="btn" :class="danger ? 'danger' : 'primary'" @click="emit('confirm')">
            确认
          </button>
        </footer>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.45);
  display: grid;
  place-items: center;
  z-index: 1900;
}
.modal {
  width: min(440px, 92vw);
  max-height: min(82vh, 100%);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: var(--surface);
  border-radius: 12px;
  box-shadow: var(--shadow);
  border: 1px solid var(--border);
}
.modal-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 18px 8px;
}
.modal-head h3 { font-size: 16px; }
.close-btn { font-size: 22px; line-height: 1; opacity: 0.6; }
.modal-body {
  padding: 0 18px 16px;
  font-size: 13px;
  color: var(--muted);
  line-height: 1.6;
  white-space: pre-wrap;
  overflow-y: auto;
  min-height: 0;
}
.modal-foot {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 14px 18px;
  border-top: 1px solid var(--border);
}</style>
