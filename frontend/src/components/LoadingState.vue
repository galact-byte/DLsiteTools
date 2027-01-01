<script setup>
defineProps({
  variant: {
    type: String,
    default: 'rows',
  },
  count: {
    type: Number,
    default: 6,
  },
  message: {
    type: String,
    default: '正在加载数据…',
  },
  hideHeader: {
    type: Boolean,
    default: false,
  },
})
</script>

<template>
  <!-- 顶部轻提示刷新条（已有数据时的后台/手动刷新） -->
  <div v-if="variant === 'refresh'" class="refresh-banner" role="status" aria-live="polite">
    <span class="indeterminate-line" aria-hidden="true" />
    <span class="mini-orbit" aria-hidden="true" />
    <span class="refresh-text">{{ message || '正在刷新最新数据…' }}</span>
  </div>

  <!-- 统一居中精致双环轨道加载动画 -->
  <div
    v-else
    class="center-loader"
    :class="{ compact: hideHeader }"
    role="status"
    aria-live="polite"
  >
    <div class="loader-stage">
      <div class="orbit-wrap" aria-hidden="true">
        <span class="orbit-glow" />
        <span class="orbit-ring outer" />
        <span class="orbit-ring inner" />
        <span class="orbit-core" />
      </div>
      <p v-if="!hideHeader" class="loader-text">
        {{ message || (variant === 'page' ? '正在切换页面…' : '正在加载数据…') }}
      </p>
    </div>
  </div>
</template>

<style scoped>
/* 顶部刷新提示条 */
.refresh-banner {
  position: relative;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  font-size: 12px;
  font-weight: 500;
  color: var(--accent);
  background: color-mix(in srgb, var(--accent) 7%, var(--surface));
  border-bottom: 1px solid color-mix(in srgb, var(--accent) 20%, var(--border));
  overflow: hidden;
  flex-shrink: 0;
}

.indeterminate-line {
  position: absolute;
  left: 0;
  right: 0;
  top: 0;
  height: 2px;
  background: color-mix(in srgb, var(--accent) 18%, transparent);
  overflow: hidden;
}

.indeterminate-line::after {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  width: 38%;
  border-radius: 999px;
  background: linear-gradient(
    90deg,
    transparent,
    var(--accent),
    color-mix(in srgb, var(--accent) 65%, #ffffff),
    transparent
  );
  animation: line-sweep 1.35s cubic-bezier(0.4, 0, 0.2, 1) infinite;
}

.mini-orbit {
  position: relative;
  width: 15px;
  height: 15px;
  flex: 0 0 auto;
  border-radius: 50%;
  border: 2px solid color-mix(in srgb, var(--accent) 22%, transparent);
  border-top-color: var(--accent);
  animation: orbit-spin 0.78s linear infinite;
}

.refresh-text {
  line-height: 1.4;
}

/* 统一居中双环加载动画 */
.center-loader {
  flex: 1;
  min-height: 260px;
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
  animation: fade-in 0.22s ease both;
}

.center-loader.compact {
  min-height: 140px;
  padding: 24px 16px;
}

.loader-stage {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
  padding: 22px 32px;
  border-radius: var(--radius-lg);
}

.orbit-wrap {
  position: relative;
  width: 52px;
  height: 52px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.orbit-glow {
  position: absolute;
  inset: -8px;
  border-radius: 50%;
  background: radial-gradient(
    circle,
    color-mix(in srgb, var(--accent) 24%, transparent) 0%,
    transparent 70%
  );
  animation: glow-pulse 2s ease-in-out infinite;
}

.orbit-ring {
  position: absolute;
  border-radius: 50%;
}

.orbit-ring.outer {
  inset: 0;
  border: 2.5px solid color-mix(in srgb, var(--accent) 16%, transparent);
  border-top-color: var(--accent);
  border-right-color: color-mix(in srgb, var(--accent) 50%, transparent);
  animation: orbit-spin 1s cubic-bezier(0.55, 0.15, 0.45, 0.85) infinite;
}

.orbit-ring.inner {
  inset: 10px;
  border: 2px solid color-mix(in srgb, var(--accent) 12%, transparent);
  border-bottom-color: color-mix(in srgb, var(--accent) 82%, #6b69d6);
  animation: orbit-spin-rev 0.82s linear infinite;
}

.orbit-core {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 12px color-mix(in srgb, var(--accent) 65%, transparent);
  animation: core-pulse 1.5s ease-in-out infinite;
}

.loader-text {
  margin: 0;
  font-size: 13px;
  font-weight: 500;
  letter-spacing: 0.02em;
  color: var(--muted);
}

/* 壁纸玻璃模式适配 */
:global(html.has-wallpaper) .loader-stage {
  background: color-mix(in srgb, var(--surface) calc(var(--wp-panel) * 20% + 72%), transparent);
  border: 1px solid color-mix(in srgb, var(--border) 60%, transparent);
  box-shadow: 0 8px 28px rgba(0, 0, 0, 0.08);
}

:global(html.has-wallpaper) .loader-text {
  color: var(--text);
  opacity: 0.88;
}

:global(html.has-wallpaper) .refresh-banner {
  background: color-mix(in srgb, var(--accent) 12%, color-mix(in srgb, var(--surface) 75%, transparent));
}

@keyframes orbit-spin {
  to { transform: rotate(360deg); }
}

@keyframes orbit-spin-rev {
  to { transform: rotate(-360deg); }
}

@keyframes core-pulse {
  0%, 100% { transform: scale(0.84); opacity: 0.72; }
  50% { transform: scale(1.16); opacity: 1; }
}

@keyframes glow-pulse {
  0%, 100% { transform: scale(0.92); opacity: 0.55; }
  50% { transform: scale(1.08); opacity: 0.95; }
}

@keyframes line-sweep {
  0% { left: -40%; }
  100% { left: 105%; }
}

@keyframes fade-in {
  from { opacity: 0; }
  to { opacity: 1; }
}

@media (prefers-reduced-motion: reduce) {
  .mini-orbit,
  .orbit-ring,
  .orbit-core,
  .orbit-glow,
  .indeterminate-line::after {
    animation: none !important;
  }
}
</style>
