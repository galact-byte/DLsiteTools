<script setup>
import { computed } from 'vue'

const props = defineProps({
  price: { type: String, default: '' },
  priceCents: { type: Number, default: 0 },
  currency: { type: String, default: '' },
  isFree: { type: Boolean, default: false },
  failed: { type: Boolean, default: false },
  unqueried: { type: Boolean, default: false },
  low: { type: Boolean, default: false },
})

const original = computed(() => {
  if (props.unqueried) return '未查询'
  if (props.isFree) return '免费'
  if (props.failed) return '请求失败'
  return props.price || '—'
})
</script>

<template>
  <span class="price-text" :class="{ low, fail: failed && !unqueried }">
    <template v-if="unqueried">
      <span class="muted">未查询</span>
    </template>
    <template v-else-if="isFree">免费</template>
    <template v-else-if="failed">
      <span class="fail-msg">请求失败</span>
    </template>
    <template v-else>
      <span class="now">{{ original }}</span>
    </template>
  </span>
</template>

<style scoped>
.price-text { display: inline-flex; align-items: baseline; gap: 6px; flex-wrap: wrap; }
.now { font-weight: 600; }
.low .now { color: var(--success); font-weight: 700; }
.fail-msg { font-size: 12px; color: var(--danger); font-weight: 500; }
.muted { color: var(--muted); font-weight: 400; }
</style>
