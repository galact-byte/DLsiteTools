import aliases from './lucideAliases.json'

// 图标正文来自 lucide 的单个文件，文件名就是官网用的英文名。
// lucideAliases.json 由 scripts/gen-lucide-aliases.mjs 生成，把旧名字指到现用文件。
const modules = import.meta.glob('../../node_modules/lucide/dist/esm/icons/*.js', { eager: true })

const nodes = new Map()
for (const [path, mod] of Object.entries(modules)) {
  const file = path.split(/[/\\]/).pop().replace(/\.js$/, '')
  const node = mod && (mod.default || mod)
  if (file && Array.isArray(node)) nodes.set(file, node)
}

const aliasToFile = new Map()
const fileAliases = new Map()
for (const [alias, file] of Object.entries(aliases)) {
  if (!nodes.has(file)) continue
  aliasToFile.set(alias, file)
  const list = fileAliases.get(file)
  if (list) list.push(alias)
  else fileAliases.set(file, [alias])
}

const htmlCache = new Map()

const POPULAR = [
  'house', 'layout-dashboard', 'circle-user', 'gamepad-2', 'layers', 'chart-column',
  'heart', 'newspaper', 'trophy', 'gift', 'tag', 'percent', 'key-round', 'users',
  'settings', 'sliders-vertical', 'library', 'star', 'search', 'bell', 'bookmark',
  'folder', 'image', 'music', 'film', 'compass', 'rocket', 'zap', 'flame', 'crown',
  'gem', 'puzzle', 'swords', 'sparkles', 'book-open', 'wallet', 'shopping-bag',
  'list', 'layout-grid', 'clock', 'history', 'refresh-cw', 'arrow-left-right',
  'package', 'store', 'ticket', 'palette', 'globe', 'mail', 'camera', 'headphones',
  'download', 'link', 'eye', 'lock', 'plus', 'info', 'activity', 'award', 'target',
  'flag', 'boxes', 'clapperboard', 'bot', 'cpu', 'database', 'calendar', 'shield',
]

export function lucideCanonical(name) {
  const key = String(name || '').trim().toLowerCase()
  if (!key) return ''
  if (nodes.has(key)) return key
  const file = aliasToFile.get(key)
  return file && nodes.has(file) ? file : ''
}

export function hasLucideIcon(name) {
  return lucideCanonical(name) !== ''
}

export function lucideInner(name) {
  const file = lucideCanonical(name)
  if (!file) return ''
  let html = htmlCache.get(file)
  if (html == null) {
    html = nodeToInner(nodes.get(file))
    htmlCache.set(file, html)
  }
  return html
}

export function searchLucideIcons(query, limit = 180) {
  const q = String(query || '').trim().toLowerCase()
  const source = q ? [...nodes.keys()].sort() : POPULAR.filter(name => nodes.has(name))
  const items = []
  let more = false
  for (const name of source) {
    if (q) {
      const extra = fileAliases.get(name) || []
      if (!name.includes(q) && !extra.some(alias => alias.includes(q))) continue
    }
    if (items.length >= limit) {
      more = true
      break
    }
    items.push(name)
  }
  return { items, more }
}

export function lucideIconCount() {
  return nodes.size
}

function nodeToInner(node) {
  return node.map(([tag, attrs]) => {
    const parts = []
    for (const [key, value] of Object.entries(attrs || {})) {
      if (value == null || key === 'key') continue
      const name = key.replace(/[A-Z]/g, ch => '-' + ch.toLowerCase())
      const text = String(value).replace(/&/g, '&amp;').replace(/"/g, '&quot;')
      parts.push(`${name}="${text}"`)
    }
    return `<${tag} ${parts.join(' ')}></${tag}>`
  }).join('')
}
