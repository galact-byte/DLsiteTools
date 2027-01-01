const ZERO_DEC = new Set(['JPY', 'KRW', 'VND', 'CLP', 'ISK'])

export function parseDisplayCents(text, currency) {
  let s = String(text || '')
  if (!s) return 0
  s = s.replace(/[^\d.,]/g, '')
  if (!s) return 0
  const lastComma = s.lastIndexOf(',')
  const lastDot = s.lastIndexOf('.')
  if (lastComma >= 0 && lastDot >= 0) {
    if (lastComma > lastDot) {
      s = s.slice(0, lastComma).replace(/[.,]/g, '') + '.' + s.slice(lastComma + 1)
    } else {
      s = s.replace(/,/g, '')
    }
  } else if (lastComma >= 0) {
    const after = s.slice(lastComma + 1)
    s = after.length <= 2
      ? s.slice(0, lastComma).replace(/,/g, '') + '.' + after
      : s.replace(/,/g, '')
  } else if (lastDot >= 0) {
    const first = s.indexOf('.')
    if (first !== lastDot) {
      s = s.slice(0, lastDot).replace(/\./g, '') + '.' + s.slice(lastDot + 1)
    } else if (s.slice(lastDot + 1).length === 3 && !ZERO_DEC.has(String(currency || '').toUpperCase())) {
      s = s.replace(/\./g, '')
    }
  }
  const n = Number(s)
  if (!n) return 0
  const zero = ZERO_DEC.has(String(currency || '').toUpperCase())
  return zero ? Math.round(n) : Math.round(n * 100)
}

export function fxPriceProps(text, currency) {
  const price = String(text || '').trim()
  const isFree = /免费|free to play|^free$/i.test(price)
  const cur = String(currency || '').toUpperCase()
  return {
    price,
    priceCents: isFree ? 0 : parseDisplayCents(price, cur),
    currency: cur,
    isFree,
  }
}

export function dlsitePriceProps(price) {
  const raw = String(price || '').trim()
  const currency = /RMB|CNY/i.test(raw) ? 'CNY' : 'JPY'
  return fxPriceProps(raw, currency)
}
