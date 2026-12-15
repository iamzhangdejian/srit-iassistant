<template>
  <!--
    ExpertPacksPanel — OEM addition (v3.60, v3.71 从系统设置迁到助手/智能体页).

    岗位专家包原先只存在于随包分发的 builtin_agents.yaml 里，改一个提示词要
    改 YAML、重新打包、换机器重装。这个页面把「改包」变成一个表单动作：
    - 内置包：保存写入覆盖行（提示词/工具/检索参数整体覆盖），删除即恢复默认；
    - 新建包：存在库里，对话页的「岗位专家包」分组立刻能看到。
    对话页仍只拿最小视图（名字/说明/图标），提示词与工具只在这里下发。
  -->
  <div class="expert-pack-settings">
    <div class="section-header">
      <div class="section-header__text">
        <h2>{{ $t('settings.expertPacks.title') }}</h2>
        <p class="section-description">{{ $t('settings.expertPacks.description') }}</p>
      </div>
      <t-button theme="primary" @click="openCreate">
        <template #icon><t-icon name="add" /></template>
        {{ $t('settings.expertPacks.create') }}
      </t-button>
    </div>

    <t-loading :loading="loading" size="small">
      <div v-if="!packs.length && !loading" class="empty-state">
        <t-icon name="folder" size="32px" />
        <p>{{ $t('settings.expertPacks.empty') }}</p>
      </div>

      <div v-else class="pack-list">
        <div v-for="pack in packs" :key="pack.id" class="pack-row" :class="{ 'is-disabled': !pack.enabled }">
          <div class="pack-avatar">{{ pack.avatar || '🤖' }}</div>
          <div class="pack-main">
            <div class="pack-title">
              <span class="pack-name">{{ pack.name }}</span>
              <t-tag v-if="pack.is_builtin" size="small" variant="light">{{ $t('settings.expertPacks.badgeBuiltin') }}</t-tag>
              <t-tag v-if="pack.is_custom" size="small" theme="primary" variant="light">{{ $t('settings.expertPacks.badgeCustom') }}</t-tag>
              <t-tag v-if="pack.is_overridden && pack.is_builtin" size="small" theme="warning" variant="light">
                {{ $t('settings.expertPacks.badgeOverridden') }}
              </t-tag>
              <t-tag v-if="!pack.enabled" size="small" theme="default" variant="light">{{ $t('settings.expertPacks.disabled') }}</t-tag>
            </div>
            <p class="pack-desc">{{ pack.description || $t('settings.expertPacks.noDescription') }}</p>
            <p class="pack-id">{{ pack.id }}</p>
          </div>
          <div class="pack-actions">
            <t-button variant="text" size="small" @click="openEdit(pack)">
              {{ $t('common.edit') }}
            </t-button>
            <t-button
              v-if="pack.is_custom"
              variant="text"
              size="small"
              theme="danger"
              @click="removePack(pack)"
            >
              {{ $t('common.delete') }}
            </t-button>
            <t-button
              v-else-if="pack.is_overridden"
              variant="text"
              size="small"
              @click="resetPack(pack)"
            >
              {{ $t('settings.expertPacks.reset') }}
            </t-button>
          </div>
        </div>
      </div>
    </t-loading>

    <!-- 编辑 / 新建 -->
    <t-dialog
      v-model:visible="editorVisible"
      :header="editingId ? $t('settings.expertPacks.editTitle') : $t('settings.expertPacks.createTitle')"
      width="720px"
      :confirm-btn="{ content: $t('common.save'), loading: saving, theme: 'primary' }"
      :cancel-btn="{ content: $t('common.cancel') }"
      :close-on-overlay-click="false"
      @confirm="handleSave"
    >
      <t-form label-align="top" class="pack-form">
        <div class="form-row">
          <t-form-item :label="$t('settings.expertPacks.fieldName')" class="form-item--name">
            <t-input v-model="form.name" :maxlength="100" :placeholder="$t('settings.expertPacks.fieldNamePlaceholder')" />
          </t-form-item>
          <t-form-item :label="$t('settings.expertPacks.fieldAvatar')" class="form-item--avatar">
            <t-input v-model="form.avatar" :maxlength="8" placeholder="📋" />
          </t-form-item>
          <t-form-item :label="$t('settings.expertPacks.fieldPosition')" class="form-item--position">
            <t-input-number v-model="form.position" :min="0" :max="999" theme="normal" />
          </t-form-item>
        </div>

        <t-form-item :label="$t('settings.expertPacks.fieldDescription')">
          <t-textarea v-model="form.description" :maxlength="500" :autosize="{ minRows: 2, maxRows: 4 }" />
        </t-form-item>

        <t-form-item :label="$t('settings.expertPacks.fieldPrompt')" :help="$t('settings.expertPacks.fieldPromptHelp')">
          <t-textarea v-model="form.system_prompt" :autosize="{ minRows: 6, maxRows: 16 }" class="prompt-textarea" />
        </t-form-item>

        <t-form-item :label="$t('settings.expertPacks.fieldTools')" :help="$t('settings.expertPacks.fieldToolsHelp')">
          <div class="tool-grid">
            <t-checkbox
              v-for="tool in toolOptions"
              :key="tool.name"
              :checked="form.allowed_tools.includes(tool.name)"
              @change="toggleTool(tool.name, $event)"
            >
              {{ tool.label || tool.name }}
            </t-checkbox>
          </div>
        </t-form-item>

        <div class="form-row">
          <t-form-item :label="$t('settings.expertPacks.fieldKBMode')">
            <t-radio-group v-model="form.kb_selection_mode">
              <t-radio value="all">{{ $t('settings.expertPacks.kbAll') }}</t-radio>
              <t-radio value="selected">{{ $t('settings.expertPacks.kbSelected') }}</t-radio>
              <t-radio value="none">{{ $t('settings.expertPacks.kbNone') }}</t-radio>
            </t-radio-group>
          </t-form-item>
          <t-form-item :label="$t('settings.expertPacks.fieldEnabled')">
            <t-switch v-model="form.enabled" />
          </t-form-item>
        </div>

        <t-collapse class="retrieval-collapse">
          <t-collapse-panel value="adv" :header="$t('settings.expertPacks.advanced')">
            <div class="adv-grid">
              <t-form-item :label="$t('settings.expertPacks.fieldTemperature')">
                <t-input-number v-model="form.temperature" :min="0" :max="2" :step="0.1" theme="normal" />
              </t-form-item>
              <t-form-item :label="$t('settings.expertPacks.fieldTopK')">
                <t-input-number v-model="form.embedding_top_k" :min="0" :max="100" theme="normal" />
              </t-form-item>
              <t-form-item :label="$t('settings.expertPacks.fieldKeywordThreshold')">
                <t-input-number v-model="form.keyword_threshold" :min="0" :max="1" :step="0.05" theme="normal" />
              </t-form-item>
              <t-form-item :label="$t('settings.expertPacks.fieldVectorThreshold')">
                <t-input-number v-model="form.vector_threshold" :min="0" :max="1" :step="0.05" theme="normal" />
              </t-form-item>
              <t-form-item :label="$t('settings.expertPacks.fieldRerankTopK')">
                <t-input-number v-model="form.rerank_top_k" :min="0" :max="100" theme="normal" />
              </t-form-item>
              <t-form-item :label="$t('settings.expertPacks.fieldRerankThreshold')">
                <t-input-number v-model="form.rerank_threshold" :min="0" :max="1" :step="0.05" theme="normal" />
              </t-form-item>
            </div>
            <p class="adv-hint">{{ $t('settings.expertPacks.advancedHint') }}</p>
          </t-collapse-panel>
        </t-collapse>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'

import {
  createExpertPack,
  deleteExpertPack,
  listExpertPacksAdmin,
  updateExpertPack,
  type ExpertPackAdmin,
  type ExpertPackInput,
} from '@/api/expertPack'
import { getAgentTools } from '@/api/agent'

const { t } = useI18n()

const packs = ref<ExpertPackAdmin[]>([])
const loading = ref(false)
const saving = ref(false)
const editorVisible = ref(false)
const editingId = ref('')
const restoring = ref(false)

const toolOptions = ref<Array<{ name: string; label: string }>>([])

const emptyForm = (): ExpertPackInput => ({
  name: '',
  description: '',
  avatar: '🤖',
  system_prompt: '',
  allowed_tools: [],
  kb_selection_mode: 'all',
  temperature: 0.3,
  embedding_top_k: 10,
  keyword_threshold: 0.3,
  vector_threshold: 0.5,
  rerank_top_k: 0,
  rerank_threshold: 0,
  enabled: true,
  position: 100,
})

const form = reactive<ExpertPackInput>(emptyForm())

async function loadPacks() {
  loading.value = true
  try {
    packs.value = await listExpertPacksAdmin()
  } catch (e) {
    MessagePlugin.error(t('settings.expertPacks.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function loadTools() {
  try {
    const res = await getAgentTools()
    const catalog = res?.data
    toolOptions.value = (catalog?.tools || []).map(tool => ({
      name: tool.name,
      label: tool.label || tool.name,
    }))
  } catch {
    // 工具目录拿不到时不阻塞编辑：已选中的工具仍会随 allowed_tools 原样保存。
    toolOptions.value = []
  }
}

function applyForm(pack: ExpertPackAdmin) {
  Object.assign(form, emptyForm(), {
    name: pack.name || '',
    description: pack.description || '',
    avatar: pack.avatar || '🤖',
    system_prompt: pack.system_prompt || '',
    allowed_tools: [...(pack.allowed_tools || [])],
    kb_selection_mode: pack.kb_selection_mode || 'all',
    temperature: pack.temperature ?? 0.3,
    embedding_top_k: pack.embedding_top_k ?? 10,
    keyword_threshold: pack.keyword_threshold || 0.3,
    vector_threshold: pack.vector_threshold || 0.5,
    rerank_top_k: pack.rerank_top_k || 0,
    rerank_threshold: pack.rerank_threshold || 0,
    enabled: pack.enabled,
    position: pack.position ?? 100,
  })
}

function openCreate() {
  editingId.value = ''
  Object.assign(form, emptyForm())
  editorVisible.value = true
}

function openEdit(pack: ExpertPackAdmin) {
  editingId.value = pack.id
  applyForm(pack)
  editorVisible.value = true
}

function toggleTool(name: string, checked: boolean | string | number) {
  const on = Boolean(checked)
  const set = new Set(form.allowed_tools)
  if (on) set.add(name)
  else set.delete(name)
  form.allowed_tools = Array.from(set)
}

async function handleSave() {
  if (!form.name.trim()) {
    MessagePlugin.warning(t('settings.expertPacks.nameRequired'))
    return
  }
  if (!form.system_prompt.trim()) {
    MessagePlugin.warning(t('settings.expertPacks.promptRequired'))
    return
  }
  saving.value = true
  try {
    const payload: ExpertPackInput = { ...form, allowed_tools: [...form.allowed_tools] }
    if (editingId.value) {
      await updateExpertPack(editingId.value, payload)
    } else {
      await createExpertPack(payload)
    }
    MessagePlugin.success(t('settings.expertPacks.saved'))
    editorVisible.value = false
    await loadPacks()
  } catch (e: any) {
    MessagePlugin.error(e?.response?.data?.error?.message || t('settings.expertPacks.saveFailed'))
  } finally {
    saving.value = false
  }
}

async function removePack(pack: ExpertPackAdmin) {
  const confirmed = await MessagePlugin.confirm({
    header: t('settings.expertPacks.deleteConfirmTitle'),
    body: t('settings.expertPacks.deleteConfirmBody', { name: pack.name }),
    confirmBtn: t('common.delete'),
    cancelBtn: t('common.cancel'),
    theme: 'danger',
  })
  if (!confirmed) return
  try {
    await deleteExpertPack(pack.id)
    MessagePlugin.success(t('settings.expertPacks.deleted'))
    await loadPacks()
  } catch {
    MessagePlugin.error(t('settings.expertPacks.deleteFailed'))
  }
}

async function resetPack(pack: ExpertPackAdmin) {
  const confirmed = await MessagePlugin.confirm({
    header: t('settings.expertPacks.resetConfirmTitle'),
    body: t('settings.expertPacks.resetConfirmBody', { name: pack.name }),
    confirmBtn: t('settings.expertPacks.reset'),
    cancelBtn: t('common.cancel'),
  })
  if (!confirmed) return
  restoring.value = true
  try {
    await deleteExpertPack(pack.id)
    MessagePlugin.success(t('settings.expertPacks.resetDone'))
    await loadPacks()
  } catch {
    MessagePlugin.error(t('settings.expertPacks.deleteFailed'))
  } finally {
    restoring.value = false
  }
}

onMounted(async () => {
  await Promise.all([loadPacks(), loadTools()])
})
</script>

<style scoped>
.expert-pack-settings {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.section-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.section-header__text h2 {
  margin: 0 0 4px;
  font-size: 18px;
  font-weight: 600;
}

.section-description {
  margin: 0;
  color: var(--td-text-color-secondary);
  font-size: 13px;
}

.empty-state {
  padding: 48px 0;
  text-align: center;
  color: var(--td-text-color-placeholder);
}

.pack-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.pack-row {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 14px 16px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 10px;
  background: var(--td-bg-color-container);
}

.pack-row.is-disabled {
  opacity: 0.65;
}

.pack-avatar {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  background: var(--td-bg-color-secondarycontainer);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 22px;
  flex-shrink: 0;
}

.pack-main {
  flex: 1;
  min-width: 0;
}

.pack-title {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.pack-name {
  font-size: 15px;
  font-weight: 600;
}

.pack-desc {
  margin: 4px 0 2px;
  color: var(--td-text-color-secondary);
  font-size: 13px;
  line-height: 1.5;
}

.pack-id {
  margin: 0;
  color: var(--td-text-color-placeholder);
  font-size: 12px;
  font-family: var(--td-font-family-mono, ui-monospace, monospace);
}

.pack-actions {
  display: flex;
  gap: 4px;
  flex-shrink: 0;
}

.pack-form :deep(.t-form__item) {
  margin-bottom: 12px;
}

.form-row {
  display: flex;
  gap: 12px;
}

.form-item--name {
  flex: 1;
}

.form-item--avatar {
  width: 96px;
}

.form-item--position {
  width: 120px;
}

.prompt-textarea :deep(textarea) {
  font-family: var(--td-font-family-mono, ui-monospace, monospace);
  font-size: 12px;
  line-height: 1.6;
}

.tool-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 4px 12px;
  max-height: 180px;
  overflow-y: auto;
  width: 100%;
}

.adv-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.adv-hint {
  margin: 0;
  color: var(--td-text-color-placeholder);
  font-size: 12px;
}
</style>
