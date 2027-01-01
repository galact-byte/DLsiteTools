export function formatUpdatedAgo(iso) {
  if (!iso) return ''
  const ts = new Date(iso).getTime()
  if (Number.isNaN(ts)) return ''
  const mins = Math.max(0, Math.round((Date.now() - ts) / 60000))
  if (mins < 1) return '数据更新于刚刚'
  if (mins < 60) return `数据更新于 ${mins} 分钟前`
  const hours = Math.round(mins / 60)
  if (hours < 24) return `数据更新于 ${hours} 小时前`
  const days = Math.max(1, Math.round(hours / 24))
  return `数据更新于 ${days} 天前`
}
