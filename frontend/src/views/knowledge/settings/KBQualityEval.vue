<script setup lang="ts">
/**
 * 知识库检索质量评测（v3.44，P0「效果可证明」）。
 *
 * 只测召回：每个问题跑一次 HybridSearch，看 gold 片段是否进 top-k、排第几。
 * 不调生成模型——20 题只花 20 次检索，结果可复现，报告能落到纸面。
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'
import {
  evalRunExportUrl,
  getEvalRun,
  listEvalQuestions,
  listEvalRuns,
  replaceEvalQuestions,
  startEvalRun,
  type EvalItem,
  type EvalQuestion,
  type EvalRun,
} from '@/api/eval'

const props = defineProps<{ kbId: string }>()
const { t } = useI18n()

type QuestionRow = {
  question: string
  gold_answer: string
  goldIds: string
  note: string
}

const questions = ref<QuestionRow[]>([])
const runs = ref<EvalRun[]>([])
const activeRun = ref<EvalRun | null>(null)
const items = ref<EvalItem[]>([])
const loading = ref(false)
const saving = ref(false)
const running = ref(false)
const topK = ref(5)
const importMode = ref(false)
const importText = ref('')

let pollTimer: ReturnType<typeof setTimeout> | null = null

const hitRate = computed(() => {
  const run = activeRun.value
  if (!run || !run.total) return 0
  return Math.round((run.hits / run.total) * 1000) / 10
})

const stepButtons = computed(() => [3, 5, 10])

function toRows(list: EvalQuestion[]): QuestionRow[] {
  return list.map((q) => ({
    question: q.question,
    gold_answer: q.gold_answer || '',
    goldIds: [...(q.gold_chunk_ids || []), ...(q.gold_knowledge_ids || [])].join(', '),
    note: q.note || '',
  }))
}

/** 一个逗号分隔的输入框承载两种 id：chunk id 以 ch- 开头，其余按知识库 id 处理。 */
function splitGoldIds(raw: string): { chunkIds: string[]; knowledgeIds: string[] } {
  const chunkIds: string[] = []
  const knowledgeIds: string[] = []
  raw
    .split(/[,，\s]+/)
    .map((s) => s.trim())
    .filter(Boolean)
    .forEach((id) => {
      if (id.startsWith('ch-')) chunkIds.push(id)
      else knowledgeIds.push(id)
    })
  return { chunkIds, knowledgeIds }
}

async function loadQuestions() {
  try {
    questions.value = toRows(await listEvalQuestions(props.kbId))
  } catch {
    questions.value = []
  }
}

async function loadRuns() {
  try {
    runs.value = await listEvalRuns(props.kbId)
    if (!activeRun.value && runs.value.length > 0) {
      await openRun(runs.value[0].id)
    }
  } catch {
    runs.value = []
  }
}

async function loadAll() {
  loading.value = true
  try {
    await Promise.all([loadQuestions(), loadRuns()])
  } finally {
    loading.value = false
  }
}

function addRow() {
  questions.value.push({ question: '', gold_answer: '', goldIds: '', note: '' })
}

function removeRow(index: number) {
  questions.value.splice(index, 1)
}

async function saveQuestions() {
  const payload = questions.value
    .map((row) => {
      const { chunkIds, knowledgeIds } = splitGoldIds(row.goldIds)
      return {
        question: row.question.trim(),
        gold_answer: row.gold_answer.trim(),
        gold_chunk_ids: chunkIds,
        gold_knowledge_ids: knowledgeIds,
        note: row.note.trim(),
      }
    })
    .filter((row) => row.question)
  if (payload.length === 0) {
    MessagePlugin.warning(t('knowledgeEditor.eval.noQuestions'))
    return
  }
  saving.value = true
  try {
    questions.value = toRows(await replaceEvalQuestions(props.kbId, payload))
    MessagePlugin.success(t('knowledgeEditor.eval.saved'))
  } catch (err: any) {
    MessagePlugin.error(err?.message || t('knowledgeEditor.eval.saveFailed'))
  } finally {
    saving.value = false
  }
}

function applyImport() {
  try {
    const parsed = JSON.parse(importText.value)
    if (!Array.isArray(parsed)) throw new Error('expect array')
    const rows: QuestionRow[] = parsed
      .filter((q: any) => q && typeof q.question === 'string')
      .map((q: any) => ({
        question: String(q.question),
        gold_answer: String(q.gold_answer ?? ''),
        goldIds: [
          ...(Array.isArray(q.gold_chunk_ids) ? q.gold_chunk_ids : []),
          ...(Array.isArray(q.gold_knowledge_ids) ? q.gold_knowledge_ids : []),
        ].join(', '),
        note: String(q.note ?? ''),
      }))
    if (rows.length === 0) throw new Error('empty')
    questions.value = rows
    importMode.value = false
    importText.value = ''
  } catch {
    MessagePlugin.error(t('knowledgeEditor.eval.importError'))
  }
}

function stopPolling() {
  if (pollTimer) {
    clearTimeout(pollTimer)
    pollTimer = null
  }
}

async function pollRun(runId: string) {
  try {
    const { run, items: rows } = await getEvalRun(props.kbId, runId)
    activeRun.value = run
    items.value = rows || []
    if (run.status === 'running') {
      pollTimer = setTimeout(() => void pollRun(runId), 2000)
      return
    }
    running.value = false
    stopPolling()
    await loadRuns()
    if (run.status === 'failed') {
      MessagePlugin.error(run.error || t('knowledgeEditor.eval.runFailed'))
    }
  } catch {
    running.value = false
    stopPolling()
  }
}

async function openRun(runId: string) {
  stopPolling()
  const { run, items: rows } = await getEvalRun(props.kbId, runId)
  activeRun.value = run
  items.value = rows || []
  if (run.status === 'running') {
    running.value = true
    pollTimer = setTimeout(() => void pollRun(runId), 1500)
  }
}

async function runNow() {
  if (questions.value.length === 0) {
    MessagePlugin.warning(t('knowledgeEditor.eval.noQuestions'))
    return
  }
  running.value = true
  try {
    const run = await startEvalRun(props.kbId, topK.value)
    activeRun.value = run
    items.value = []
    pollTimer = setTimeout(() => void pollRun(run.id), 800)
  } catch (err: any) {
    running.value = false
    MessagePlugin.error(err?.message || t('knowledgeEditor.eval.runFailed'))
  }
}

function exportCsv() {
  const run = activeRun.value
  if (!run) return
  const url = evalRunExportUrl(props.kbId, run.id)
  // 走 <a download>，浏览器会带上同源 Cookie/Token 之外的会话头不一定生效，
  // 因此退回 window.open 让用户在新标签页里直接拿到 CSV。
  window.open(url, '_blank')
}

function formatTime(value?: string | null) {
  if (!value) return '-'
  try {
    return new Date(value).toLocaleString()
  } catch {
    return value
  }
}

onMounted(() => {
  void loadAll()
})

onBeforeUnmount(stopPolling)

defineExpose({ loadAll })
</script>

<template>
  <div class="kb-eval">
    <div class="kb-eval__head">
      <div>
        <h3 class="kb-eval__title">{{ t('knowledgeEditor.eval.title') }}</h3>
        <p class="kb-eval__desc">{{ t('knowledgeEditor.eval.desc') }}</p>
      </div>
      <div class="kb-eval__actions">
        <t-button theme="default" variant="outline" size="small" @click="importMode = !importMode">
          {{ t('knowledgeEditor.eval.import') }}
        </t-button>
        <t-button size="small" :loading="saving" @click="saveQuestions">
          {{ t('knowledgeEditor.eval.save') }}
        </t-button>
      </div>
    </div>

    <div v-if="importMode" class="kb-eval__import">
      <textarea
        v-model="importText"
        class="kb-eval__import-area"
        :placeholder="t('knowledgeEditor.eval.importHint')"
        spellcheck="false"
      />
      <div class="kb-eval__import-actions">
        <t-button size="small" variant="outline" @click="importMode = false">
          {{ t('knowledgeEditor.eval.cancel') }}
        </t-button>
        <t-button size="small" @click="applyImport">
          {{ t('knowledgeEditor.eval.importApply') }}
        </t-button>
      </div>
    </div>

    <div v-if="!importMode" class="kb-eval__questions">
      <div v-for="(row, index) in questions" :key="index" class="kb-eval__row">
        <div class="kb-eval__row-index">{{ index + 1 }}</div>
        <input v-model="row.question" class="kb-eval__input" :placeholder="t('knowledgeEditor.eval.questionPlaceholder')" />
        <input v-model="row.gold_answer" class="kb-eval__input" :placeholder="t('knowledgeEditor.eval.answerPlaceholder')" />
        <input v-model="row.goldIds" class="kb-eval__input kb-eval__input--ids" :placeholder="t('knowledgeEditor.eval.idsPlaceholder')" />
        <button class="kb-eval__remove" :title="t('knowledgeEditor.eval.remove')" @click="removeRow(index)">×</button>
      </div>
      <button class="kb-eval__add" @click="addRow">+ {{ t('knowledgeEditor.eval.addRow') }}</button>
    </div>

    <div class="kb-eval__runbar">
      <span class="kb-eval__runbar-label">{{ t('knowledgeEditor.eval.topK') }}</span>
      <t-select v-model="topK" size="small" style="width: 80px" :disabled="running">
        <t-option v-for="k in stepButtons" :key="k" :value="k" :label="String(k)" />
      </t-select>
      <t-button theme="primary" size="small" :loading="running" @click="runNow">
        {{ running ? t('knowledgeEditor.eval.running') : t('knowledgeEditor.eval.run') }}
      </t-button>
      <t-button
        v-if="activeRun && activeRun.status === 'done'"
        size="small"
        variant="outline"
        @click="exportCsv"
      >
        {{ t('knowledgeEditor.eval.export') }}
      </t-button>
      <span v-if="running" class="kb-eval__hint">{{ t('knowledgeEditor.eval.runningHint') }}</span>
    </div>

    <div v-if="activeRun" class="kb-eval__result">
      <div class="kb-eval__metrics">
        <div class="kb-eval__metric">
          <div class="kb-eval__metric-value">{{ hitRate }}%</div>
          <div class="kb-eval__metric-label">{{ t('knowledgeEditor.eval.hitRate') }}</div>
        </div>
        <div class="kb-eval__metric">
          <div class="kb-eval__metric-value">{{ activeRun.mrr.toFixed(3) }}</div>
          <div class="kb-eval__metric-label">{{ t('knowledgeEditor.eval.mrr') }}</div>
        </div>
        <div class="kb-eval__metric">
          <div class="kb-eval__metric-value">{{ activeRun.hits }}/{{ activeRun.total }}</div>
          <div class="kb-eval__metric-label">{{ t('knowledgeEditor.eval.total') }}</div>
        </div>
        <div class="kb-eval__metric kb-eval__metric--time">
          <div class="kb-eval__metric-value kb-eval__metric-value--small">{{ formatTime(activeRun.finished_at || activeRun.started_at) }}</div>
          <div class="kb-eval__metric-label">{{ activeRun.status }}</div>
        </div>
      </div>

      <table class="kb-eval__table">
        <thead>
          <tr>
            <th style="width: 44%">{{ t('knowledgeEditor.eval.question') }}</th>
            <th style="width: 10%">{{ t('knowledgeEditor.eval.hit') }}</th>
            <th style="width: 8%">{{ t('knowledgeEditor.eval.rank') }}</th>
            <th>{{ t('knowledgeEditor.eval.retrieved') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.id">
            <td>{{ item.question }}</td>
            <td>
              <span :class="item.hit === 1 ? 'kb-eval__tag kb-eval__tag--hit' : 'kb-eval__tag kb-eval__tag--miss'">
                {{ item.hit === 1 ? t('knowledgeEditor.eval.hit') : t('knowledgeEditor.eval.miss') }}
              </span>
            </td>
            <td>{{ item.rank || '-' }}</td>
            <td class="kb-eval__cell">
              <span v-if="item.error" class="kb-eval__error">{{ item.error }}</span>
              <span v-else>{{ item.matched_title || item.top_titles || '-' }}</span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <p v-if="!loading && questions.length === 0" class="kb-eval__empty">
      {{ t('knowledgeEditor.eval.empty') }}
    </p>
  </div>
</template>

<style scoped>
.kb-eval {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.kb-eval__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}
.kb-eval__title {
  margin: 0 0 6px;
  font-size: 16px;
  font-weight: 600;
  color: #1d2129;
}
.kb-eval__desc {
  margin: 0;
  font-size: 12px;
  color: #86909c;
  max-width: 640px;
  line-height: 1.6;
}
.kb-eval__actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}
.kb-eval__import-area {
  width: 100%;
  min-height: 180px;
  padding: 12px;
  border: 1px solid #e5e6eb;
  border-radius: 6px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
  line-height: 1.6;
  resize: vertical;
}
.kb-eval__import-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 8px;
}
.kb-eval__questions {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.kb-eval__row {
  display: flex;
  align-items: center;
  gap: 8px;
}
.kb-eval__row-index {
  width: 20px;
  text-align: right;
  color: #86909c;
  font-size: 12px;
  flex-shrink: 0;
}
.kb-eval__input {
  flex: 1;
  min-width: 0;
  height: 32px;
  padding: 0 10px;
  border: 1px solid #e5e6eb;
  border-radius: 4px;
  font-size: 12px;
  outline: none;
}
.kb-eval__input:focus {
  border-color: #0052d9;
}
.kb-eval__input--ids {
  flex: 0 0 180px;
  color: #4e5969;
}
.kb-eval__remove {
  width: 24px;
  height: 24px;
  border: none;
  background: transparent;
  color: #86909c;
  cursor: pointer;
  font-size: 16px;
  border-radius: 4px;
  flex-shrink: 0;
}
.kb-eval__remove:hover {
  background: #f2f3f5;
  color: #e34d59;
}
.kb-eval__add {
  align-self: flex-start;
  border: 1px dashed #d5d8dd;
  background: transparent;
  color: #4e5969;
  font-size: 12px;
  padding: 6px 12px;
  border-radius: 4px;
  cursor: pointer;
}
.kb-eval__add:hover {
  border-color: #0052d9;
  color: #0052d9;
}
.kb-eval__runbar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  background: #f7f8fa;
  border-radius: 6px;
}
.kb-eval__runbar-label {
  font-size: 12px;
  color: #4e5969;
}
.kb-eval__hint {
  font-size: 12px;
  color: #86909c;
}
.kb-eval__metrics {
  display: flex;
  gap: 12px;
  margin-bottom: 12px;
}
.kb-eval__metric {
  flex: 1;
  padding: 12px;
  border: 1px solid #e5e6eb;
  border-radius: 6px;
}
.kb-eval__metric-value {
  font-size: 22px;
  font-weight: 600;
  color: #1d2129;
}
.kb-eval__metric-value--small {
  font-size: 12px;
  font-weight: 400;
  color: #4e5969;
  line-height: 30px;
}
.kb-eval__metric-label {
  margin-top: 2px;
  font-size: 12px;
  color: #86909c;
}
.kb-eval__table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}
.kb-eval__table th,
.kb-eval__table td {
  padding: 8px 10px;
  text-align: left;
  border-bottom: 1px solid #f2f3f5;
  vertical-align: top;
}
.kb-eval__table th {
  color: #86909c;
  font-weight: 500;
  background: #fafbfc;
}
.kb-eval__cell {
  color: #4e5969;
  word-break: break-all;
}
.kb-eval__error {
  color: #e34d59;
}
.kb-eval__tag {
  display: inline-block;
  padding: 0 8px;
  border-radius: 10px;
  font-size: 12px;
  line-height: 20px;
}
.kb-eval__tag--hit {
  background: #e8f8f2;
  color: #00875a;
}
.kb-eval__tag--miss {
  background: #fdecee;
  color: #e34d59;
}
.kb-eval__empty {
  margin: 0;
  font-size: 12px;
  color: #86909c;
}
</style>