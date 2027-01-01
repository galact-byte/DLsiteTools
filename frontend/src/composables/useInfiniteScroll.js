import { ref, watch, onMounted, onUnmounted, onActivated, nextTick, unref } from 'vue'

/**
 * Observe a sentinel at the list bottom and call loadMore when it enters view.
 * hasMore / busy / disabled may be refs or computeds.
 */
function scrollRoot(el) {
  let n = el?.parentElement
  let fallback = null
  while (n && n !== document.body && n !== document.documentElement) {
    const oy = getComputedStyle(n).overflowY
    if (oy === 'auto' || oy === 'scroll' || oy === 'overlay') {
      if (n.scrollHeight > n.clientHeight + 2) return n
      if (!fallback) fallback = n
    }
    n = n.parentElement
  }
  return fallback
}

function waitFrame() {
  return new Promise(resolve => {
    if (typeof requestAnimationFrame === 'function') {
      let settled = false
      const done = () => {
        if (settled) return
        settled = true
        resolve()
      }
      requestAnimationFrame(done)
      setTimeout(done, 50)
    } else {
      setTimeout(resolve, 16)
    }
  })
}

function waitMs(ms) {
  return new Promise(resolve => setTimeout(resolve, ms))
}

function getListSignature(el) {
  const prev = el?.previousElementSibling
  if (!prev) return null
  // Cards often sit inside a nested grid, so the sibling's child count never changes.
  // Count descendants so a real append is visible.
  return {
    container: prev,
    first: prev.firstElementChild || null,
    count: prev.querySelectorAll('*').length,
  }
}

export function useInfiniteScroll(loadMore, options = {}) {
  const sentinel = ref(null)
  const rootMargin = options.rootMargin || '160px'
  let observer = null
  let observedEl = null
  let observedRoot = null
  let mutationObserver = null
  let lastSig = null
  let inflight = false
  let inRange = false
  let pendingCheck = true
  let checkSeq = 0

  function isBusy() {
    return inflight || Boolean(options.busy != null && unref(options.busy))
  }

  function isDisabled() {
    return Boolean(options.disabled != null && unref(options.disabled))
  }

  function enabled() {
    if (options.hasMore != null && !unref(options.hasMore)) return false
    if (isBusy()) return false
    if (isDisabled()) return false
    return true
  }

  function isLaidOut() {
    const el = sentinel.value
    if (!el || !el.isConnected) return false
    const r = el.getBoundingClientRect()
    if (r.width <= 0 && r.height <= 0 && r.top === 0 && r.bottom === 0) return false
    const root = scrollRoot(el)
    if (root) {
      const box = root.getBoundingClientRect()
      if (box.width <= 0 || box.height <= 0) return false
    }
    return true
  }

  function nearSentinel() {
    const el = sentinel.value
    if (!isLaidOut()) return false
    const root = scrollRoot(el)
    const box = root ? root.getBoundingClientRect() : { top: 0, bottom: window.innerHeight }
    const r = el.getBoundingClientRect()
    return r.top < box.bottom + 160 && r.bottom > box.top - 40
  }

  async function tryLoad() {
    if (!enabled() || inRange) return
    inRange = true
    pendingCheck = false
    checkSeq++
    inflight = true
    const before = getListSignature(sentinel.value)?.count || 0
    try {
      await loadMore()
    } finally {
      await nextTick()
      await waitFrame()
      const afterSig = getListSignature(sentinel.value)
      const after = afterSig?.count || 0
      lastSig = afterSig
      ensureObserver()
      inflight = false
      if (!isBusy() && isLaidOut()) {
        const grown = after > before
        if (!nearSentinel()) {
          inRange = false
        } else if (grown && enabled()) {
          // Sentinel is still on screen and the list actually grew: fetch the next page.
          // An unchanged list keeps inRange so an empty or duplicate page cannot spin.
          inRange = false
          schedulePostLayoutCheck()
        }
      }
    }
  }

  function onIntersect(entries) {
    if (isBusy() || isDisabled() || !isLaidOut()) return
    const intersecting = entries.some(e => e.isIntersecting)
    if (!intersecting || !nearSentinel()) {
      if (!nearSentinel()) inRange = false
      return
    }
    if (!inRange) {
      tryLoad()
    }
  }

  function onScroll() {
    if (isBusy() || isDisabled() || !isLaidOut()) return
    if (!nearSentinel()) {
      inRange = false
      return
    }
    if (!inRange) {
      tryLoad()
    }
  }

  function ensureObserver() {
    const el = sentinel.value
    if (!el || !el.isConnected) return
    const root = scrollRoot(el)
    if (observer && observedEl === el && observedRoot === root) return
    observer?.disconnect()
    observedEl = el
    observedRoot = root
    observer = new IntersectionObserver(onIntersect, { root, rootMargin, threshold: 0 })
    observer.observe(el)
  }

  function checkAfterLayout() {
    if (!sentinel.value || !enabled() || !isLaidOut()) return false
    pendingCheck = false
    if (!nearSentinel()) {
      inRange = false
      return true
    }
    if (!inRange) {
      tryLoad()
    }
    return true
  }

  async function schedulePostLayoutCheck() {
    const seq = ++checkSeq
    await nextTick()
    if (seq !== checkSeq) return
    ensureObserver()
    await waitFrame()
    if (seq !== checkSeq) return
    if (checkAfterLayout() && inRange) return
    await waitFrame()
    if (seq !== checkSeq) return
    if (checkAfterLayout() && inRange) return
    await waitMs(80)
    if (seq !== checkSeq) return
    checkAfterLayout()
  }

  function onMutate() {
    const el = sentinel.value
    if (!el) return
    // Don't record the grown list as already handled while a request is in flight.
    if (isBusy() || isDisabled()) return
    const sig = getListSignature(el)
    if (!lastSig) {
      lastSig = sig
      return
    }
    const changed =
      sig?.container !== lastSig?.container ||
      sig?.first !== lastSig?.first ||
      sig?.count !== lastSig?.count
    if (changed) {
      lastSig = sig
      inRange = false
      pendingCheck = true
      schedulePostLayoutCheck()
    }
  }

  function detach() {
    checkSeq++
    observer?.disconnect()
    observer = null
    observedEl = null
    observedRoot = null
    mutationObserver?.disconnect()
    mutationObserver = null
    window.removeEventListener('scroll', onScroll, true)
    window.removeEventListener('resize', onScroll)
  }

  function bind(el) {
    detach()
    inRange = false
    pendingCheck = true
    lastSig = null
    if (!el) return
    nextTick(() => {
      if (sentinel.value !== el) return
      lastSig = getListSignature(el)
      ensureObserver()
      if (el.parentElement && typeof MutationObserver !== 'undefined') {
        mutationObserver = new MutationObserver(onMutate)
        mutationObserver.observe(el.parentElement, { childList: true, subtree: true })
      }
      window.addEventListener('scroll', onScroll, true)
      window.addEventListener('resize', onScroll)
      schedulePostLayoutCheck()
    })
  }

  onMounted(() => bind(sentinel.value))
  onActivated(() => {
    if (!sentinel.value) return
    inRange = false
    pendingCheck = true
    schedulePostLayoutCheck()
  })
  onUnmounted(detach)
  watch(sentinel, el => bind(el))
  watch(
    () => [
      options.hasMore != null ? Boolean(unref(options.hasMore)) : true,
      options.busy != null ? Boolean(unref(options.busy)) : false,
      isDisabled(),
    ],
    ([hasMoreVal, busy, disabled], [prevHasMore, prevBusy, prevDisabled] = []) => {
      if (disabled) {
        inRange = false
        pendingCheck = true
        return
      }
      if (prevDisabled && !disabled) {
        inRange = false
        pendingCheck = true
        schedulePostLayoutCheck()
        return
      }
      if (!prevHasMore && hasMoreVal && !busy && !inflight) {
        inRange = false
        pendingCheck = true
        schedulePostLayoutCheck()
        return
      }
      if (prevBusy && !busy) {
        nextTick(() => {
          waitFrame().then(() => {
            if (!isBusy() && isLaidOut() && !nearSentinel()) {
              inRange = false
            }
          })
        })
      }
      if (pendingCheck && hasMoreVal && !busy && !inflight) {
        schedulePostLayoutCheck()
      }
    },
  )

  return { sentinel }
}
