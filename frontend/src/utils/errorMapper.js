export function mapDlsiteError(err) {
  if (!err) return '未知错误'
  const msg = typeof err === 'string' ? err : (err.message || String(err))
  if (/DLsite 获取失败/i.test(msg)) return msg
  if (/429|Rate.?Limit|过于频繁/i.test(msg)) return '请求过于频繁，请稍后再试'
  if (msg.length > 120) return msg.slice(0, 120) + '…'
  return msg
}
