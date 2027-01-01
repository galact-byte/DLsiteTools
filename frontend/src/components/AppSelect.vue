<script setup>
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { useEscapeTick } from '../composables/useAppConfirm.js'
import Icon from './Icon.vue'

const props = defineProps({
  modelValue: { type: [String, Number, Boolean], default: '' },
  options: { type: Array, default: () => [] },
  placeholder: { type: String, default: '请选择' },
  disabled: { type: Boolean, default: false },
  size: { type: String, default: 'md' }, // 'sm' | 'md' | 'lg'
  block: { type: Boolean, default: false },
  searchable: { type: Boolean, default: null }, // auto if null (shown when > 25 items)
  ariaLabel: { type: String, default: '' },
  title: { type: String, default: '' },
})

const emit = defineEmits(['update:modelValue', 'change'])

const open = ref(false)
const rootRef = ref(null)
const triggerRef = ref(null)
const panelRef = ref(null)
const searchInputRef = ref(null)
const searchQuery = ref('')
const panelStyle = ref({})
const highlightedIndex = ref(-1)
const escapeTick = useEscapeTick()

function normalizeOption(opt) {
  if (opt == null) return { value: '', label: '', disabled: false }
  if (typeof opt !== 'object') {
    return { value: opt, label: String(opt), disabled: false, raw: opt }
  }
  const value = opt.value !== undefined ? opt.value
    : opt.code !== undefined ? opt.code
    : opt.id !== undefined ? opt.id
    : opt.appId !== undefined ? opt.appId
    : ''
  const label = opt.label !== undefined ? opt.label
    : opt.name !== undefined ? opt.name
    : opt.title !== undefined ? opt.title
    : String(value)
  return {
    value,
    label: String(label ?? ''),
    disabled: !!opt.disabled,
    raw: opt,
  }
}

const normalizedOptions = computed(() => props.options.map(normalizeOption))

const isMatching = (valA, valB) => {
  if (valA === valB) return true
  if (valA != null && valB != null && String(valA) === String(valB)) return true
  return false
}

const selectedOption = computed(() => {
  return normalizedOptions.value.find(o => isMatching(o.value, props.modelValue)) || null
})

const displayLabel = computed(() => {
  if (selectedOption.value) return selectedOption.value.label
  return props.placeholder || ''
})

const showSearch = computed(() => {
  if (props.searchable === true) return true
  if (props.searchable === false) return false
  return normalizedOptions.value.length > 25
})

const visibleOptions = computed(() => {
  if (!showSearch.value || !searchQuery.value.trim()) {
    return normalizedOptions.value
  }
  const q = searchQuery.value.trim().toLowerCase()
  return normalizedOptions.value.filter(o =>
    o.label.toLowerCase().includes(q) || String(o.value).toLowerCase().includes(q)
  )
})

function placePanel() {
  const el = triggerRef.value
  if (!el) return
  const r = el.getBoundingClientRect()
  const gap = 4
  const viewportH = window.innerHeight
  const viewportW = window.innerWidth

  const spaceBelow = viewportH - r.bottom
  const spaceAbove = r.top
  const panelMaxH = Math.min(320, viewportH * 0.45)
  const openUp = spaceBelow < 170 && spaceAbove > spaceBelow

  const minW = Math.max(r.width, 100)
  const maxW = Math.min(520, viewportW - 16)
  const clampedW = Math.min(Math.max(minW, 110), maxW)

  let left = r.left
  if (left + clampedW > viewportW - 8) {
    left = Math.max(8, viewportW - 8 - clampedW)
  }
  if (left < 8) left = 8

  let topStyle = {}
  if (openUp) {
    topStyle = {
      bottom: `${viewportH - r.top + gap}px`,
      maxHeight: `${Math.min(panelMaxH, spaceAbove - gap - 8)}px`,
    }
  } else {
    topStyle = {
      top: `${r.bottom + gap}px`,
      maxHeight: `${Math.min(panelMaxH, spaceBelow - gap - 8)}px`,
    }
  }

  panelStyle.value = {
    left: `${left}px`,
    minWidth: `${r.width}px`,
    width: `${clampedW}px`,
    zIndex: 3000,
    ...topStyle,
  }
}

function toggle() {
  if (props.disabled) return
  open.value = !open.value
}

function select(opt) {
  if (!opt || opt.disabled) return
  emit('update:modelValue', opt.value)
  emit('change', opt.value)
  open.value = false
}

function onDocDown(e) {
  if (!open.value) return
  const t = e.target
  if (rootRef.value?.contains(t)) return
  if (panelRef.value?.contains(t)) return
  open.value = false
}

function onWin() {
  if (open.value) placePanel()
}

function onKeyDown(e) {
  if (props.disabled) return
  if (!open.value) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp' || e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      open.value = true
    }
    return
  }

  if (e.key === 'Escape') {
    e.preventDefault()
    e.stopPropagation()
    open.value = false
    return
  }

  if (e.key === 'Tab') {
    open.value = false
    return
  }

  const list = visibleOptions.value
  if (!list.length) return

  if (e.key === 'ArrowDown') {
    e.preventDefault()
    highlightedIndex.value = (highlightedIndex.value + 1) % list.length
    scrollHighlightedIntoView()
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    highlightedIndex.value = (highlightedIndex.value - 1 + list.length) % list.length
    scrollHighlightedIntoView()
  } else if (e.key === 'Enter' || (e.key === ' ' && !searchQuery.value)) {
    e.preventDefault()
    if (highlightedIndex.value >= 0 && highlightedIndex.value < list.length) {
      select(list[highlightedIndex.value])
    }
  }
}

function scrollHighlightedIntoView() {
  nextTick(() => {
    const el = panelRef.value?.querySelector(`.app-select-option[data-idx="${highlightedIndex.value}"]`)
    el?.scrollIntoView({ block: 'nearest' })
  })
}

watch(escapeTick, () => {
  if (open.value) open.value = false
})

watch(open, (v) => {
  if (v) {
    searchQuery.value = ''
    const idx = visibleOptions.value.findIndex(o => isMatching(o.value, props.modelValue))
    highlightedIndex.value = idx >= 0 ? idx : 0
    nextTick(() => {
      placePanel()
      if (showSearch.value && searchInputRef.value) {
        searchInputRef.value.focus()
      } else {
        const sel = panelRef.value?.querySelector('.app-select-option.selected')
        sel?.scrollIntoView({ block: 'nearest' })
      }
    })
  }
})

onMounted(() => {
  document.addEventListener('mousedown', onDocDown)
  window.addEventListener('resize', onWin)
  window.addEventListener('scroll', onWin, true)
})

onUnmounted(() => {
  document.removeEventListener('mousedown', onDocDown)
  window.removeEventListener('resize', onWin)
  window.removeEventListener('scroll', onWin, true)
})
</script>

<template>
  <div
    ref="rootRef"
    class="app-select"
    :class="[
      props.size,
      { open, disabled, block }
    ]"
  >
    <button
      ref="triggerRef"
      type="button"
      class="app-select-trigger"
      :class="[
        props.size,
        { open, disabled, 'has-value': !!selectedOption }
      ]"
      :disabled="disabled"
      :title="title || displayLabel"
      :aria-label="ariaLabel || title || displayLabel"
      :aria-expanded="open"
      aria-haspopup="listbox"
      @click="toggle"
      @keydown="onKeyDown"
    >
      <span class="app-select-label" :class="{ 'is-placeholder': !selectedOption }">
        {{ displayLabel }}
      </span>
      <span class="app-select-caret">
        <Icon name="chevron-down" :size="size === 'sm' ? 12 : 14" :stroke="2" />
      </span>
    </button>

    <Teleport to="body">
      <div
        v-if="open"
        ref="panelRef"
        class="app-select-panel"
        :class="props.size"
        :style="panelStyle"
        role="listbox"
        :aria-label="ariaLabel || title"
        @keydown="onKeyDown"
      >
        <div v-if="showSearch" class="app-select-search-wrap" @click.stop @mousedown.stop>
          <input
            ref="searchInputRef"
            v-model="searchQuery"
            type="search"
            class="app-select-search"
            placeholder="筛选..."
            @keydown.stop="onKeyDown"
          />
        </div>

        <ul class="app-select-list">
          <li
            v-for="(opt, idx) in visibleOptions"
            :key="opt.value + '_' + idx"
            class="app-select-option"
            :class="{
              selected: isMatching(opt.value, modelValue),
              highlighted: idx === highlightedIndex,
              disabled: opt.disabled,
            }"
            :data-idx="idx"
            role="option"
            :aria-selected="isMatching(opt.value, modelValue)"
            :title="opt.label"
            @click="select(opt)"
            @mouseenter="highlightedIndex = idx"
          >
            <span class="app-select-opt-text">{{ opt.label }}</span>
            <span v-if="isMatching(opt.value, modelValue)" class="app-select-check">
              <Icon name="check" :size="13" :stroke="2.5" />
            </span>
          </li>
          <li v-if="!visibleOptions.length" class="app-select-empty">
            无匹配选项
          </li>
        </ul>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.app-select {
  position: relative;
  display: inline-flex;
  vertical-align: middle;
  min-width: 0;
  flex-shrink: 0;
}

.app-select.block {
  display: flex;
  width: 100%;
}

.app-select-trigger {
  display: inline-flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
  height: var(--control-h);
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--surface);
  color: var(--text);
  font-family: inherit;
  font-size: var(--fs-base);
  font-weight: 500;
  line-height: 1;
  text-align: left;
  cursor: pointer;
  user-select: none;
  box-sizing: border-box;
  transition: border-color 0.15s ease, background-color 0.15s ease, box-shadow 0.15s ease;
  white-space: nowrap;
}

.app-select-trigger:hover:not(:disabled) {
  border-color: var(--border-strong);
  background: var(--surface-2);
}

.app-select-trigger:focus-visible,
.app-select-trigger.open {
  outline: none;
  border-color: var(--accent);
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.app-select-trigger:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

/* 尺寸调节 */
.app-select.sm,
.app-select.sm .app-select-trigger,
.app-select-trigger.sm {
  height: var(--control-h-sm);
  padding: 0 8px;
  font-size: var(--fs-sm);
  border-radius: var(--radius-sm);
}

.app-select.lg,
.app-select.lg .app-select-trigger,
.app-select-trigger.lg {
  height: var(--control-h-lg);
  padding: 0 12px;
  font-size: var(--fs-md);
}

.app-select-label {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.app-select-label.is-placeholder {
  color: var(--muted);
}

.app-select-caret {
  flex-shrink: 0;
  color: var(--muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: transform 0.2s cubic-bezier(0.2, 0, 0, 1), color 0.15s ease;
}

.app-select-trigger.open .app-select-caret {
  transform: rotate(180deg);
  color: var(--accent);
}

/* 浮层面板 */
.app-select-panel {
  position: fixed;
  z-index: var(--z-dropdown, 3000);
  margin: 0;
  padding: 4px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.12), 0 1px 3px rgba(0, 0, 0, 0.08);
  overflow-y: auto;
  overflow-x: hidden;
  box-sizing: border-box;
  animation: select-in 0.12s cubic-bezier(0.16, 1, 0.3, 1);
}

[data-theme="dark"] .app-select-panel {
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.4), 0 2px 6px rgba(0, 0, 0, 0.25);
  border-color: var(--border-strong);
}

@keyframes select-in {
  from { opacity: 0; transform: translateY(-3px) scale(0.98); }
  to { opacity: 1; transform: translateY(0) scale(1); }
}

.app-select-search-wrap {
  padding: 2px 4px 6px 4px;
  position: sticky;
  top: 0;
  background: var(--surface);
  z-index: 2;
  border-bottom: 1px solid var(--border);
  margin-bottom: 4px;
}

.app-select-search {
  width: 100%;
  height: 26px;
  padding: 0 8px;
  font-size: 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface-2);
  color: var(--text);
  box-sizing: border-box;
}

.app-select-search:focus {
  outline: none;
  border-color: var(--accent);
}

.app-select-list {
  list-style: none;
  margin: 0;
  padding: 0;
}

.app-select-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-height: 28px;
  padding: 5px 8px;
  border-radius: var(--radius-sm);
  font-size: var(--fs-sm);
  color: var(--text);
  cursor: pointer;
  user-select: none;
  transition: background-color 0.1s ease, color 0.1s ease;
}

.app-select-panel.sm .app-select-option {
  min-height: 24px;
  padding: 3px 6px;
  font-size: var(--fs-xs);
}

.app-select-option:hover:not(.disabled),
.app-select-option.highlighted:not(.disabled) {
  background: var(--row-hover);
}

.app-select-option.selected {
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 600;
}

.app-select-option.disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.app-select-opt-text {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.app-select-check {
  color: var(--accent);
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
}

.app-select-empty {
  padding: 12px;
  text-align: center;
  color: var(--muted);
  font-size: var(--fs-xs);
}
</style>
