import test from 'node:test'
import assert from 'node:assert/strict'
import { hasMineAgents, resolveAssistantId } from './assistantPicker'

const DEFAULT = 'builtin-main'

test('keeps a picked assistant that is present in this session', () => {
  assert.equal(resolveAssistantId('expert-a', ['expert-a', 'agent-b'], DEFAULT), 'expert-a')
  assert.equal(resolveAssistantId('agent-b', ['expert-a', 'agent-b'], DEFAULT), 'agent-b')
})

test('falls back when the stored id no longer exists', () => {
  // 用户删掉了智能体、换了机器，或 localStorage 里还留着 builtin-quick-answer。
  assert.equal(resolveAssistantId('deleted-agent', ['expert-a'], DEFAULT), DEFAULT)
  assert.equal(resolveAssistantId('builtin-quick-answer', ['expert-a'], DEFAULT), DEFAULT)
})

test('falls back for empty input instead of sending a blank agent id', () => {
  assert.equal(resolveAssistantId('', ['expert-a'], DEFAULT), DEFAULT)
  assert.equal(resolveAssistantId(null, ['expert-a'], DEFAULT), DEFAULT)
  assert.equal(resolveAssistantId(undefined, [], DEFAULT), DEFAULT)
})

test('mine group only renders when there are custom agents', () => {
  assert.equal(hasMineAgents([]), false)
  assert.equal(hasMineAgents(null), false)
  assert.equal(hasMineAgents([{ id: 'a' }]), true)
})