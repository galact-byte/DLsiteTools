import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

const ROOT = resolve(process.cwd(), 'src')
const read = (rel) => readFileSync(resolve(ROOT, rel), 'utf8')

test('DLsite 列表加载仅展示当前阶段状态并忽略写缓存提示', () => {
  const view = read('components/DlsiteView.vue')
  const shell = read('components/ToolShell.vue')
  assert.match(view, /EventsOn\('dlsite-list-progress'/)
  assert.match(view, /正在拉取页面…/)
  assert.match(view, /正在补全资料…/)
  assert.match(view, /if \(stage === 'cache'\) return/)
  assert.match(view, /:loading-text="loadText"/)
  assert.match(view, /:refresh-text="loadText"/)
  assert.doesNotMatch(view, /→/)
  assert.doesNotMatch(view, /写入缓存/)
  assert.match(shell, /refreshText/)
  assert.match(shell, /refreshText \|\| '正在刷新最新数据…'/)
})
