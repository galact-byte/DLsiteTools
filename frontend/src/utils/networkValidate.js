const PROXY_SCHEMES = ['http', 'https', 'socks5', 'socks5h', 'socks']

export function validateProxyUrl(raw) {
  const s = String(raw || '').trim()
  if (!s) return '请填写代理地址'
  try {
    const u = new URL(s)
    const scheme = (u.protocol || '').replace(':', '').toLowerCase()
    if (!PROXY_SCHEMES.includes(scheme)) {
      return '仅支持 http / https / socks5 代理'
    }
    if (!u.hostname) return '代理地址缺少主机'
    if (!u.port) return '代理地址请包含端口，示例 socks5://127.0.0.1:7890'
  } catch {
    return '代理地址格式无效，示例 http://127.0.0.1:7890'
  }
  return ''
}

export function clampTimeoutSec(value) {
  let timeout = Number(value) || 20
  if (timeout < 10) timeout = 10
  if (timeout > 60) timeout = 60
  return timeout
}
