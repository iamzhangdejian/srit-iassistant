<template>
  <!--
    ExpertPackEditorModal — 岗位专家包编辑器（v3.73 起与「创建智能体」同构）。

    版式直接对齐 AgentEditorModal：SettingsModalShell + 分组导航 + .content-wrapper
    + .section / .section-header / .settings-group / .setting-row(setting-info |
    setting-control)。两处（智能体、专家包）同处一个页面，任何一处走样都会被看出来，
    所以这里的类名与度量都沿用智能体编辑器，不再自定义 .ep-* 体系。
  -->
  <SettingsModalShell
    :title="isEditing ? $t('settings.expertPacks.editTitle') : $t('settings.expertPacks.createTitle')"
    :z-index="1000"
    v-model="currentSection"
    :nav-groups="navGroups"
    :loading="saving"
    @close="requestClose"
  >
    <div class="content-wrapper">
      <!-- ============ 基本信息 ============ -->
      <div v-show="currentSection === 'basic'" class="section">
        <div class="section-header">
          <div class="section-header-title">
            <h2>{{ $t('agentEditor.sections.basic') }}</h2>
          </div>
          <p class="section-description">{{ $t('settings.expertPacks.desc.basic') }}</p>
        </div>

        <div class="settings-group">
          <div class="setting-row">
            <div class="setting-info">
              <label>{{ $t('settings.expertPacks.fieldName') }} <span class="required">*</span></label>
              <p class="desc">{{ $t('settings.expertPacks.desc.name') }}</p>
            </div>
            <div class="setting-control">
              <div class="name-input-wrapper">
                <span class="pack-avatar-preview" aria-hidden="true">{{ form.avatar || '🤖' }}</span>
                <t-input
                  v-model="form.name"
                  :placeholder="$t('settings.expertPacks.fieldNamePlaceholder')"
                  :maxlength="100"
                  class="name-input"
                />
              </div>
            </div>
          </div>

          <div class="setting-row">
            <div class="setting-info">
              <label>{{ $t('settings.expertPacks.fieldDescription') }}</label>
              <p class="desc">{{ $t('settings.expertPacks.desc.description') }}</p>
            </div>
            <div class="setting-control">
              <t-textarea
                v-model="form.description"
                :placeholder="$t('settings.expertPacks.desc.descriptionPlaceholder')"
                :autosize="{ minRows: 2, maxRows: 4 }"
                :maxlength="500"
              />
            </div>
          </div>

          <div v-if="isEditing" class="setting-row">
            <div class="setting-info">
              <label>{{ $t('settings.expertPacks.fieldId') }}</label>
              <p class="desc">{{ $t('settings.expertPacks.desc.id') }}</p>
            </div>
            <div class="setting-control">
              <div class="agent-id-field">
                <span class="agent-id-value">{{ form.id }}</span>
                <t-button size="small" variant="text" @click="copyId">
                  <template #icon><t-icon name="copy" /></template>
                  {{ $t('common.copy') }}
                </t-button>
              </div>
            </div>
          </div>

          <div class="setting-row">
            <div class="setting-info">
              <label>{{ $t('settings.expertPacks.fieldAvatar') }}</label>
              <p class="desc">{{ $t('settings.expertPacks.desc.avatar') }}</p>
            </div>
            <div class="setting-control">
              <div class="avatar-control">
                <t-input v-model="form.avatar" :maxlength="8" style="width: 96px" />
                <div class="avatar-presets">
                  <button
                    v-for="emoji in AVATAR_PRESETS"
                    :key="emoji"
                    type="button"
                    class="avatar-preset"
                    :class="{ active: form.avatar === emoji }"
                    :aria-label="emoji"
                    @click="form.avatar = emoji"
                  >{{ emoji }}</button>
                </div>
              </div>
            </div>
          </div>

          <div class="setting-row">
            <div class="setting-info">
              <label>{{ $t('settings.expertPacks.fieldEnabled') }}</label>
              <p class="desc">{{ $t('settings.expertPacks.desc.enabled') }}</p>
            </div>
            <div class="setting-control">
              <t-switch v-model="form.enabled" />
            </div>
          </div>

          <div class="setting-row">
            <div class="setting-info">
              <label>{{ $t('settings.expertPacks.fieldPosition') }}</label>
              <p class="desc">{{ $t('settings.expertPacks.desc.position') }}</p>
            </div>
            <div class="setting-control">
              <t-input-number v-model="form.position" :min="0" :max="999" :step="10" style="width: 140px" />
            </div>
          </div>
        </div>
      </div>

      <!-- ============ 提示词 ============ -->
      <div v-show="currentSection === 'prompts'" class="section">
        <div class="section-header">
          <div class="section-header-title">
            <h2>{{ $t('settings.expertPacks.fieldPrompt') }}</h2>
          </div>
          <p class="section-description">{{ $t('settings.expertPacks.fieldPromptHelp') }}</p>
        </div>

        <div class="settings-group">
          <div class="setting-row setting-row-vertical">
            <div class="setting-info">
              <label>{{ $t('settings.expertPacks.promptLabel') }} <span class="required">*</span></label>
              <p class="desc">{{ $t('settings.expertPacks.desc.prompt') }}</p>
            </div>
            <div class="setting-control setting-control-full">
              <t-textarea
                v-model="form.system_prompt"
                :placeholder="$t('settings.expertPacks.promptPlaceholder')"
                :autosize="{ minRows: 14, maxRows: 30 }"
                class="prompt-textarea"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- ============ 知识库 ============ -->
      <div v-show="currentSection === 'knowledge'" class="section">
        <div class="section-header">
          <div class="section-header-title">
            <h2>{{ $t('settings.expertPacks.fieldKBMode') }}</h2>
          </div>
          <p class="section-description">{{ $t('settings.expertPacks.desc.kbScope') }}</p>
        </div>

        <div class="settings-group">
          <div class="setting-row">
            <div class="setting-info">
              <label>{{ $t('settings.expertPacks.fieldKBMode') }}</label>
              <p class="desc">{{ $t('settings.expertPacks.kbModeDesc') }}</p>
            </div>
            <div class="setting-control">
              <t-radio-group v-model="form.kb_selection_mode" variant="default-filled">
                <t-radio-button value="all">{{ $t('settings.expertPacks.kbAll') }}</t-radio-button>
                <t-radio-button value="selected">{{ $t('settings.expertPacks.kbSelected') }}</t-radio-button>
                <t-radio-button value="none">{{ $t('settings.expertPacks.kbNone') }}</t-radio-button>
              </t-radio-group>
            </div>
          </div>

          <div v-if="form.kb_selection_mode === 'selected'" class="setting-row">
            <div class="setting-info">
              <label>{{ $t('settings.expertPacks.kbPick') }}</label>
              <p class="desc">{{ $t('settings.expertPacks.kbPickDesc') }}</p>
            </div>
            <div class="setting-control">
              <t-select
                :model-value="form.knowledge_bases"
                :options="kbOptions"
                multiple
                filterable
                clearable
                :placeholder="$t('settings.expertPacks.kbPickPlaceholder')"
                style="width: 100%"
                @update:model-value="(v: string[]) => (form.knowledge_bases = v)"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- ============ 工具配置 ============ -->
      <div v-show="currentSection === 'tools'" class="section">
        <div class="section-header">
          <div class="section-header-title">
            <h2>{{ $t('settings.expertPacks.fieldTools') }}</h2>
          </div>
          <p class="section-description">{{ $t('settings.expertPacks.fieldToolsHelp') }}</p>
        </div>

        <div class="settings-group">
          <div class="setting-row setting-row-vertical">
            <div class="setting-info">
              <label>{{ $t('settings.expertPacks.toolLabel') }}</label>
              <p class="desc">
                {{ allowedToolsUnset
                  ? $t('settings.expertPacks.toolsUnsetHint')
                  : $t('settings.expertPacks.toolsCount', { count: form.allowed_tools.length }) }}
              </p>
            </div>
            <div class="setting-control setting-control-full">
              <t-checkbox-group v-model="form.allowed_tools" class="tool-groups">
                <section v-for="group in groupedTools" :key="group.key" class="tool-group">
                  <header class="tool-group-header">
                    <span class="tool-group-bar" />
                    <span class="tool-group-title">{{ group.label }}</span>
                    <span class="tool-group-count">{{ group.tools.length }}</span>
                  </header>
                  <div class="tool-grid">
                    <t-checkbox
                      v-for="tool in group.tools"
                      :key="tool.name"
                      :value="tool.name"
                      :class="['tool-card', { 'tool-card--danger': tool.danger }]"
                    >
                      <div class="tool-card-body">
                        <div class="tool-card-head">
                          <span class="tool-card-name">{{ tool.label || tool.name }}</span>
                          <span v-if="tool.danger" class="tool-card-badge">{{ $t('settings.expertPacks.toolDanger') }}</span>
                        </div>
                        <span v-if="tool.description" class="tool-card-desc">{{ tool.description }}</span>
                      </div>
                    </t-checkbox>
                  </div>
                </section>
              </t-checkbox-group>
              <p v-if="!groupedTools.length" class="tool-empty">{{ $t('settings.expertPacks.toolsUnavailable') }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- ============ 高级设置 ============ -->
      <div v-show="currentSection === 'advanced'" class="section">
        <div class="section-header">
          <div class="section-header-title">
            <h2>{{ $t('settings.expertPacks.advanced') }}</h2>
          </div>
          <p class="section-description">{{ $t('settings.expertPacks.advancedHint') }}</p>
        </div>

        <div class="settings-group">
          <div v-for="field in numericFields" :key="field.key" class="setting-row">
            <div class="setting-info">
              <label>{{ field.label }}</label>
              <p class="desc">{{ field.desc }}</p>
            </div>
            <div class="setting-control">
              <t-input-number
                v-model="form[field.key]"
                :min="0"
                :max="field.max"
                :step="field.step"
                :decimal-places="field.decimals"
                style="width: 140px"
              />
            </div>
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <t-button variant="outline" @click="requestClose">{{ $t('common.cancel') }}</t-button>
      <t-button theme="primary" :loading="saving" @click="handleSave">{{ isEditing ? $t('common.save') : $t('settings.expertPacks.create') }}</t-button>
    </template>
  </SettingsModalShell>
</template>

<script setup lang="ts">
/**
 * 岗位专家包编辑器。
 *
 * 表单字段与后端 ExpertPackInput 一一对应；导航、分区、行布局、工具卡片全部
 * 沿用 AgentEditorModal 的类与度量（v3.73），因为两者在同一页面里并排出现。
 *
 * allowed_tools 的「未设置」有真实语义：null 时运行时用默认工具集，空数组则
 * 一个都不注册。为了让管理员能在两者之间切换，勾选组旁边给一个「使用默认工具」
 * 开关，打开时提交 null。
 */
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'

import SettingsModalShell from '@/components/SettingsModalShell.vue'
import type { SettingsModalNavGroup } from '@/components/SettingsModalShell.vue'
import { createExpertPack, updateExpertPack, type ExpertPackAdmin } from '@/api/expertPack'
import { listKnowledgeBases } from '@/api/knowledge-base'

export interface EditorToolOption {
  name: string
  label?: string
  description?: string
  group?: string
  danger?: boolean
}

const props = defineProps<{
  visible: boolean
  pack?: ExpertPackAdmin | null
  tools: EditorToolOption[]
}>()

const emit = defineEmits<{
  (e: 'update:visible', v: boolean): void
  (e: 'saved'): void
}>()

const { t } = useI18n()

const AVATAR_PRESETS = ['🤖', '📄', '⚖️', '📊', '🔍', '✍️', '💼', '🧭']

const TOOL_GROUP_ORDER = ['base', 'rag', 'wiki_read', 'wiki_edit', 'wiki_issue', 'data'] as const

const currentSection = ref('basic')
const saving = ref(false)
const kbLoading = ref(false)
const kbOptions = ref<Array<{ value: string; label: string }>>([])

interface PackForm {
  id: string
  name: string
  description: string
  avatar: string
  system_prompt: string
  allowed_tools: string[]
  kb_selection_mode: 'all' | 'selected' | 'none'
  knowledge_bases: string[]
  temperature: number
  embedding_top_k: number
  keyword_threshold: number
  vector_threshold: number
  rerank_top_k: number
  rerank_threshold: number
  enabled: boolean
  position: number
}

function emptyForm(): PackForm {
  return {
    id: '',
    name: '',
    description: '',
    avatar: AVATAR_PRESETS[0],
    system_prompt: '',
    allowed_tools: [],
    kb_selection_mode: 'all',
    knowledge_bases: [],
    temperature: 0.3,
    embedding_top_k: 10,
    keyword_threshold: 0.3,
    vector_threshold: 0.5,
    rerank_top_k: 0,
    rerank_threshold: 0,
    enabled: true,
    position: 100,
  }
}

const form = reactive<PackForm>(emptyForm())
/** 「使用默认工具」：勾选组被禁用且提交 null。 */
const allowedToolsUnset = ref(false)
const savedSnapshot = ref('')

const isEditing = computed(() => !!form.id)

const navGroups = computed<SettingsModalNavGroup[]>(() => {
  const groups: SettingsModalNavGroup[] = [
    {
      key: 'content',
      title: t('agentEditor.navGroups.content'),
      items: [
        { key: 'basic', label: t('agentEditor.sections.basic'), icon: 'info-circle' },
        { key: 'prompts', label: t('settings.expertPacks.fieldPrompt'), icon: 'file-paste' },
      ],
    },
    {
      key: 'capability',
      title: t('agentEditor.navGroups.capability'),
      items: [
        { key: 'knowledge', label: t('agentEditor.sections.knowledge'), icon: 'folder' },
        { key: 'tools', label: t('settings.expertPacks.fieldTools'), icon: 'tools' },
      ],
    },
    {
      key: 'tuning',
      title: t('settings.expertPacks.navTuning'),
      items: [{ key: 'advanced', label: t('settings.expertPacks.advancedShort'), icon: 'setting' }],
    },
  ]
  return groups.filter(group => group.items.length > 0)
})

/** 工具按后端分组切片；后端新增分组没有文案时以分组名兜底显示。 */
const groupedTools = computed(() => {
  const map: Record<string, EditorToolOption[]> = {}
  for (const tool of props.tools || []) {
    const key = tool.group || 'base'
    if (!map[key]) map[key] = []
    map[key].push(tool)
  }
  const known = TOOL_GROUP_ORDER.map(key => ({
    key,
    label: t(`agentEditor.tools.group${key.split('_').map(s => s[0].toUpperCase() + s.slice(1)).join('')}`),
  }))
  const extra = Object.keys(map)
    .filter(key => !(TOOL_GROUP_ORDER as readonly string[]).includes(key))
    .map(key => ({ key, label: key }))
  return [...known, ...extra]
    .map(group => ({ ...group, tools: map[group.key] || [] }))
    .filter(group => group.tools.length > 0)
})

const numericFields = computed(() => [
  { key: 'temperature' as const, label: t('settings.expertPacks.fieldTemperature'), desc: t('settings.expertPacks.desc.temperature'), max: 2, step: 0.1, decimals: 2 },
  { key: 'embedding_top_k' as const, label: t('settings.expertPacks.fieldTopK'), desc: t('settings.expertPacks.desc.topK'), max: 50, step: 1, decimals: 0 },
  { key: 'keyword_threshold' as const, label: t('settings.expertPacks.fieldKeywordThreshold'), desc: t('settings.expertPacks.desc.keywordThreshold'), max: 1, step: 0.05, decimals: 2 },
  { key: 'vector_threshold' as const, label: t('settings.expertPacks.fieldVectorThreshold'), desc: t('settings.expertPacks.desc.vectorThreshold'), max: 1, step: 0.05, decimals: 2 },
  { key: 'rerank_top_k' as const, label: t('settings.expertPacks.fieldRerankTopK'), desc: t('settings.expertPacks.desc.rerankTopK'), max: 50, step: 1, decimals: 0 },
  { key: 'rerank_threshold' as const, label: t('settings.expertPacks.fieldRerankThreshold'), desc: t('settings.expertPacks.desc.rerankThreshold'), max: 1, step: 0.05, decimals: 2 },
])

function snapshot(): string {
  return JSON.stringify(form)
}

async function loadKnowledgeBases() {
  if (kbOptions.value.length) return
  kbLoading.value = true
  try {
    const res: any = await listKnowledgeBases()
    const list = res?.data?.data || res?.data || []
    kbOptions.value = (Array.isArray(list) ? list : []).map((kb: any) => ({
      value: kb.id,
      label: kb.name || kb.id,
    }))
  } catch {
    // 拿不到知识库列表时只影响「选定知识库」下拉，不影响保存其它字段。
    kbOptions.value = []
  } finally {
    kbLoading.value = false
  }
}

function resetFromPack() {
  const pack = props.pack
  if (pack) {
    Object.assign(form, {
      id: pack.id,
      name: pack.name || '',
      description: pack.description || '',
      avatar: pack.avatar || AVATAR_PRESETS[0],
      system_prompt: pack.system_prompt || '',
      allowed_tools: [...(pack.allowed_tools || [])],
      kb_selection_mode: (pack.kb_selection_mode || 'all') as PackForm['kb_selection_mode'],
      knowledge_bases: [...((pack as any).knowledge_bases || [])],
      temperature: pack.temperature ?? 0.3,
      embedding_top_k: pack.embedding_top_k ?? 10,
      keyword_threshold: pack.keyword_threshold ?? 0.3,
      vector_threshold: pack.vector_threshold ?? 0.5,
      rerank_top_k: pack.rerank_top_k ?? 0,
      rerank_threshold: pack.rerank_threshold ?? 0,
      enabled: pack.enabled ?? true,
      position: pack.position ?? 100,
    })
    // 内置包与库里没有行的包：allowed_tools 为空视为「使用默认工具」。
    allowedToolsUnset.value = (pack.allowed_tools || []).length === 0
  } else {
    Object.assign(form, emptyForm())
    allowedToolsUnset.value = true
  }
  currentSection.value = 'basic'
  savedSnapshot.value = snapshot()
}

watch(
  () => props.visible,
  (visible) => {
    if (visible) {
      resetFromPack()
      loadKnowledgeBases()
    }
  },
)

async function copyId() {
  try {
    await navigator.clipboard.writeText(form.id)
    MessagePlugin.success(t('common.copied'))
  } catch {
    MessagePlugin.warning(t('common.copyFailed'))
  }
}

function requestClose() {
  if (snapshot() !== savedSnapshot.value) {
    MessagePlugin.confirm({
      header: t('settings.expertPacks.unsavedTitle'),
      body: t('settings.expertPacks.unsavedBody'),
      confirmBtn: t('settings.expertPacks.discard'),
      cancelBtn: t('common.cancel'),
      theme: 'warning',
    }).then((ok: boolean) => {
      if (ok) emit('update:visible', false)
    })
    return
  }
  emit('update:visible', false)
}

async function handleSave() {
  if (!form.name.trim()) {
    currentSection.value = 'basic'
    MessagePlugin.warning(t('settings.expertPacks.nameRequired'))
    return
  }
  if (!form.system_prompt.trim()) {
    currentSection.value = 'prompts'
    MessagePlugin.warning(t('settings.expertPacks.promptRequired'))
    return
  }
  if (form.kb_selection_mode === 'selected' && form.knowledge_bases.length === 0) {
    currentSection.value = 'knowledge'
    MessagePlugin.warning(t('settings.expertPacks.kbPickRequired'))
    return
  }

  const payload: Record<string, unknown> = {
    name: form.name.trim(),
    description: form.description.trim(),
    avatar: form.avatar,
    system_prompt: form.system_prompt,
    // null 表示运行时用默认工具集；空数组表示一个都不注册——两者不能混用。
    allowed_tools: allowedToolsUnset.value ? null : form.allowed_tools,
    kb_selection_mode: form.kb_selection_mode,
    temperature: form.temperature,
    embedding_top_k: form.embedding_top_k,
    keyword_threshold: form.keyword_threshold,
    vector_threshold: form.vector_threshold,
    rerank_top_k: form.rerank_top_k,
    rerank_threshold: form.rerank_threshold,
    enabled: form.enabled,
    position: form.position,
  }
  if (form.kb_selection_mode === 'selected') {
    payload.knowledge_bases = form.knowledge_bases
  }

  saving.value = true
  try {
    if (isEditing.value) {
      await updateExpertPack(form.id, payload)
    } else {
      await createExpertPack(payload)
    }
    savedSnapshot.value = snapshot()
    MessagePlugin.success(t('settings.expertPacks.saved'))
    emit('update:visible', false)
    emit('saved')
  } catch {
    MessagePlugin.error(t('settings.expertPacks.saveFailed'))
  } finally {
    saving.value = false
  }
}
</script>

<style lang="less" scoped>
/* 度量与 AgentEditorModal 逐项对齐：同一页面里两种编辑器不能有两种节奏。 */
.content-wrapper {
  flex: 1;
  overflow-y: auto;
  min-height: 0;
  padding: 28px 40px 48px;
  box-sizing: border-box;
  scroll-padding-bottom: 24px;

  &::-webkit-scrollbar {
    width: 6px;
  }
}

.section {
  width: 100%;
  animation: sectionFadeIn 0.25s ease;
}

@keyframes sectionFadeIn {
  from {
    opacity: 0;
    transform: translateY(6px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.section-header {
  margin-bottom: 20px;

  .section-header-title {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 6px;
  }

  h2 {
    font-size: var(--app-text-3xl);
    font-weight: 600;
    color: var(--td-text-color-primary);
    margin: 0 0 6px 0;
  }

  .section-description {
    font-size: var(--app-text-base);
    color: var(--td-text-color-secondary);
    margin: 0;
    line-height: 1.5;
  }
}

.settings-group {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.setting-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24px;
  padding: 16px 0;
  border-bottom: 1px solid var(--td-component-stroke);
  min-width: 0;

  &:last-child {
    border-bottom: none;
  }

  &-vertical {
    flex-direction: column;
    gap: 12px;
  }
}

.setting-info {
  flex: 0 0 42%;
  max-width: 42%;
  min-width: 0;

  label {
    font-size: var(--app-text-lg);
    font-weight: 500;
    color: var(--td-text-color-primary);
    display: block;
    margin-bottom: 4px;

    .required {
      color: var(--td-error-color);
      margin-left: 2px;
    }
  }

  .desc {
    font-size: var(--app-text-md);
    color: var(--td-text-color-secondary);
    margin: 0;
    line-height: 1.5;
  }
}

.setting-control {
  flex: 1 1 58%;
  min-width: 0;
  max-width: 58%;
  display: flex;
  justify-content: flex-end;
  align-items: flex-start;
  overflow: hidden;

  &-full {
    width: 100%;
    min-width: 100%;
    max-width: 100%;
    justify-content: flex-start;
  }
}

.name-input-wrapper {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;

  .name-input {
    flex: 1;
  }
}

.pack-avatar-preview {
  flex-shrink: 0;
  width: 36px;
  height: 36px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-secondarycontainer);
  font-size: 20px;
  line-height: 1;
}

.agent-id-field {
  display: flex;
  align-items: center;
  gap: 4px;
  width: 100%;
  padding: 6px 8px 6px 12px;
  background: var(--td-bg-color-secondarycontainer);
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-sm);
}

.agent-id-value {
  flex: 1;
  min-width: 0;
  font-family: var(--app-font-family-mono);
  font-size: var(--app-text-md);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.avatar-control {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  width: 100%;
}

.avatar-presets {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}

.avatar-preset {
  width: 28px;
  height: 28px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
  line-height: 1;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-sm);
  background: var(--td-bg-color-container);
  cursor: pointer;

  &:hover {
    border-color: var(--td-brand-color);
  }

  &.active {
    border-color: var(--td-brand-color);
    background: var(--td-brand-color-1);
  }
}

.prompt-textarea {
  width: 100%;

  :deep(.t-textarea__inner) {
    font-family: var(--app-font-family-mono);
    font-size: var(--app-text-md);
    line-height: 1.6;
  }
}

/* 工具卡片：与 AgentEditorModal 的 .tool-groups / .tool-card 同一套视觉。 */
.tool-groups {
  display: flex;
  flex-direction: column;
  gap: 22px;
  width: 100%;
}

.tool-group {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.tool-group-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-bottom: 2px;
}

.tool-group-bar {
  width: 3px;
  height: 14px;
  border-radius: 2px;
  background: var(--td-brand-color);
}

.tool-group-title {
  font-size: var(--app-text-md);
  font-weight: 600;
  letter-spacing: 0.2px;
}

.tool-group-count {
  min-width: 20px;
  padding: 0 6px;
  font-size: var(--app-text-xs);
  color: var(--td-text-color-secondary);
  background: var(--td-bg-color-secondarycontainer);
  border-radius: var(--app-radius-pill);
  line-height: 18px;
  text-align: center;
}

.tool-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  width: 100%;

  @media (max-width: 720px) {
    grid-template-columns: 1fr;
  }
}

.tool-card {
  margin: 0;
  padding: 12px 14px;
  background: var(--td-bg-color-container);
  border-radius: var(--app-radius-md);
  border: 1px solid var(--td-component-stroke);
  cursor: pointer;
  overflow: hidden;

  &:hover:not(.tool-card--disabled) {
    border-color: var(--td-brand-color);
    background: var(--td-brand-color-1);
  }

  :deep(.t-checkbox__label) {
    flex: 1;
    min-width: 0;
    padding-left: 10px;
  }

  &.t-is-checked {
    border-color: var(--td-brand-color);
    background: var(--td-brand-color-1);
  }
}

.tool-card-body {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.tool-card-head {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.tool-card-name {
  font-size: 13.5px;
  font-weight: 500;
  line-height: 1.4;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tool-card-desc {
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  overflow: hidden;
}

.tool-card-badge {
  font-size: 10.5px;
  padding: 3px 6px;
  color: var(--td-warning-color);
  border: 1px solid var(--td-warning-color-light);
  border-radius: var(--app-radius-xs);
  flex-shrink: 0;
}

.tool-empty {
  margin: 4px 0 0;
  font-size: var(--app-text-md);
  color: var(--td-text-color-placeholder);
}
</style>
