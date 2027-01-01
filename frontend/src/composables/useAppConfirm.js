import { inject, provide, ref } from 'vue'

const CONFIRM_KEY = 'dlsite-tools-confirm'
const ESCAPE_KEY = 'dlsite-tools-escape'
const QUERY_KEY = 'dlsite-tools-query-hotkey'

export function createConfirmState() {
  const state = ref({ open: false, title: '', message: '', danger: false })
  let resolveFn = null

  function confirm(opts = {}) {
    state.value = {
      open: true,
      title: opts.title || '请确认',
      message: opts.message || '',
      danger: !!opts.danger,
    }
    return new Promise((resolve) => { resolveFn = resolve })
  }

  function settle(ok) {
    state.value = { ...state.value, open: false }
    if (resolveFn) resolveFn(!!ok)
    resolveFn = null
  }

  return { state, confirm, settle }
}

export function provideAppServices({ confirm, escapeTick, queryTick }) {
  provide(CONFIRM_KEY, confirm)
  provide(ESCAPE_KEY, escapeTick)
  provide(QUERY_KEY, queryTick)
}

export function useAppConfirm() {
  const confirm = inject(CONFIRM_KEY, async (opts) => window.confirm(opts?.message || '确定？'))
  return { confirm }
}

export function useEscapeTick() {
  return inject(ESCAPE_KEY, ref(0))
}

export function useQueryHotkey() {
  return inject(QUERY_KEY, ref(0))
}
