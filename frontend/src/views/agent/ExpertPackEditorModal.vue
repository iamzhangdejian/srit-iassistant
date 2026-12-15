<template>
  <!--
    ExpertPackEditorModal — 岗位专家包的新建 / 编辑弹窗（v3.72）。

    为什么不再用 t-dialog：原来的 720px 弹窗里塞了三行字段 + 长提示词 + 工具网格 +
    检索参数，内容一多就被视口截断，滚动条又落在对话框内部，用户看不清下面还有什么。
    这里沿用「创建智能体」的范式——SettingsModalShell 全屏分区块 + 左侧分区导航 +
    固定底栏，长内容永远在可滚动的内容列里，标题、导航和「取消 / 保存」始终可见。

    字段语义与原表单完全一致，只是重新分层：
      基本信息   名称 / 图标 / 排序 / 说明 / 启用 / 知识库范围
      提示词工具 系统提示词 + 工具集
      检索参数   temperature 与五个检索阈值（原「高级参数」折叠区）
  -->
  <SettingsModalShell
    :visible="visible"
    :title="isEdit ? $t('settings.expertPacks.editTitle') : $t('settings.expertPacks.createTitle')"
    v-model="currentSection"
    :nav-groups="navGroups"
    :z-index="1000"
    nav-guide="expert-pack-editor-sidebar"
    nav-item-guide-prefix="expert-pack-editor-nav"
    @close="modalShell.requestClose"
  >
    <div class="ep-content">
    <!-- 基本信息 -->
    <div v-show="currentSection === 'basic'" class="ep-section">
      <div class="ep-section-header">
        <h2>{{ $t('settings.expertPacks.navBasic') }}</h2>
        <p class="ep-section-desc">{{ $t('settings.expertPacks.basicIntro') }}</p>
      </div>

      <div class="ep-identity">
        <div class="ep-identity__avatar">
          <div class="ep-avatar">{{ form.avatar || '🤖' }}</div>
        </div>
        <div class="ep-identity__fields">
          <t-form-item :label="$t('settings.expertPacks.fieldName')" label-align="top" class="ep-field">
            <t-input v-model="form.name" :maxlength="100" :placeholder="$t('settings.expertPacks.fieldNamePlaceholder')" />
            <p class="ep-field-hint">{{ $t('settings.expertPacks.nameRequiredHint') }}</p>
          </t-form-item>
          <div class="ep-inline">
            <t-form-item :label="$t('settings.expertPacks.fieldAvatar')" label-align="top" class="ep-field ep-field--avatar">
              <t-input v-model="form.avatar" :maxlength="8" placeholder="📋" />
            </t-form-item>
            <t-form-item :label="$t('settings.expertPacks.fieldPosition')" label-align="top" class="ep-field ep-field--position">
              <t-input-number v-model="form.position" :min="0" :max="999" theme="normal" />
            </t-form-item>
          </div>
        </div>
      </div>

      <div class="ep-group ep-group--single">
      <t-form-item :label="$t('settings.expertPacks.fieldDescription')" label-align="top" class="ep-field">
        <t-textarea
          v-model="form.description"
          :maxlength="500"
          :autosize="{ minRows: 2, maxRows: 4 }"
          :placeholder="$t('settings.expertPacks.fieldDescriptionPlaceholder')"
        />
      </t-form-item>
      </div>

      <div class="ep-group">
        <div class="ep-row">
          <div class="ep-row__info">
            <label>{{ $t('settings.expertPacks.fieldEnabled') }}</label>
            <p class="ep-row__desc">{{ $t('settings.expertPacks.fieldEnabledHelp') }}</p>
          </div>
          <div class="ep-row__control">
            <t-switch v-model="form.enabled" />
          </div>
        </div>

        <div class="ep-row ep-row--stacked">
          <div class="ep-row__info">
            <label>{{ $t('settings.expertPacks.fieldKBMode') }}</label>
            <p class="ep-row__desc">{{ kbModeHint }}</p>
          </div>
          <div class="ep-row__control ep-row__control--full">
            <t-radio-group v-model="form.kb_selection_mode" variant="default-filled">
              <t-radio-button value="all">{{ $t('settings.expertPacks.kbAll') }}</t-radio-button>
              <t-radio-button value="selected">{{ $t('settings.expertPacks.kbSelected') }}</t-radio-button>
              <t-radio-button value="none">{{ $t('settings.expertPacks.kbNone') }}</t-radio-button>
            </t-radio-group>
          </div>
        </div>
      </div>

      <div v-if="isEdit && editingPack" class="ep-meta">
        <span class="ep-meta__label">{{ $t('settings.expertPacks.fieldId') }}</span>
        <code class="ep-meta__value" :title="editingPack.id">{{ editingPack.id }}</code>
        <t-tag v-if="editingPack.is_builtin" size="small" variant="light">{{ $t('settings.expertPacks.badgeBuiltin') }}</t-tag>
        <t-tag v-if="editingPack.is_overridden" size="small" theme="warning" variant="light">
          {{ $t('settings.expertPacks.badgeOverridden') }}
        </t-tag>
      </div>
    </div>

    <!-- 提示词与工具 -->
    <div v-show="currentSection === 'prompt'" class="ep-section">
      <div class="ep-section-header">
        <h2>{{ $t('settings.expertPacks.navPrompt') }}</h2>
        <p class="ep-section-desc">{{ $t('settings.expertPacks.fieldPromptHelp') }}</p>
      </div>

      <div class="ep-prompt-editor">
        <t-textarea
          v-model="form.system_prompt"
          :autosize="{ minRows: 14, maxRows: 30 }"
          :placeholder="$t('settings.expertPacks.fieldPromptPlaceholder')"
          class="ep-prompt-textarea"
        />
        <div class="ep-prompt-foot">
          <span v-if="!form.system_prompt.trim()" class="ep-prompt-foot__warn">
            <t-icon name="error-circle" />
            {{ $t('settings.expertPacks.promptRequired') }}
          </span>
          <span class="ep-prompt-foot__count">{{ $t('settings.expertPacks.promptCount', { count: form.system_prompt.length }) }}</span>
        </div>
      </div>

      <div class="ep-section-sub">
        <div class="ep-row__info">
          <label>{{ $t('settings.expertPacks.fieldTools') }}</label>
          <p class="ep-row__desc">{{ $t('settings.expertPacks.fieldToolsHelp') }}</p>
        </div>
      </div>

      <div v-if="toolGroups.length" class="ep-tool-groups">
        <div v-for="group in toolGroups" :key="group.key" class="ep-tool-group">
          <div class="ep-tool-group__head">
            <span class="ep-tool-group__title">{{ group.label }}</span>
            <button type="button" class="ep-tool-group__toggle" @click="toggleGroup(group)">
              {{ group.allChecked ? $t('settings.expertPacks.toolsClear') : $t('settings.expertPacks.toolsSelectAll') }}
            </button>
          </div>
          <div class="ep-tool-grid">
            <t-checkbox
              v-for="tool in group.tools"
              :key="tool.name"
              :checked="form.allowed_tools.includes(tool.name)"
              @change="toggleTool(tool.name, $event)"
            >
              {{ tool.label || tool.name }}
            </t-checkbox>
          </div>
        </div>
      </div>
      <div v-else class="ep-empty-hint">{{ $t('settings.expertPacks.toolsUnavailable') }}</div>
    </div>

    <!-- 检索参数 -->
    <div v-show="currentSection === 'advanced'" class="ep-section">
      <div class="ep-section-header">
        <h2>{{ $t('settings.expertPacks.navAdvanced') }}</h2>
        <p class="ep-section-desc">{{ $t('settings.expertPacks.advancedHint') }}</p>
      </div>

      <div class="ep-group">
        <div class="ep-row">
          <div class="ep-row__info">
            <label>{{ $t('settings.expertPacks.fieldTemperature') }}</label>
            <p class="ep-row__desc">{{ $t('settings.expertPacks.fieldTemperatureHelp') }}</p>
          </div>
          <div class="ep-row__control">
            <t-input-number v-model="form.temperature" :min="0" :max="2" :step="0.1" theme="normal" />
          </div>
        </div>

        <div class="ep-row">
          <div class="ep-row__info">
            <label>{{ $t('settings.expertPacks.fieldTopK') }}</label>
            <p class="ep-row__desc">{{ $t('settings.expertPacks.fieldTopKHelp') }}</p>
          </div>
          <div class="ep-row__control">
            <t-input-number v-model="form.embedding_top_k" :min="0" :max="100" theme="normal" />
          </div>
        </div>

        <div class="ep-row">
          <div class="ep-row__info">
            <label>{{ $t('settings.expertPacks.fieldKeywordThreshold') }}</label>
          </div>
          <div class="ep-row__control">
            <t-input-number v-model="form.keyword_threshold" :min="0" :max="1" :step="0.05" theme="normal" />
          </div>
        </div>

        <div class="ep-row">
          <div class="ep-row__info">
            <label>{{ $t('settings.expertPacks.fieldVectorThreshold') }}</label>
          </div>
          <div class="ep-row__control">
            <t-input-number v-model="form.vector_threshold" :min="0" :max="1" :step="0.05" theme="normal" />
          </div>
        </div>

        <div class="ep-row">
          <div class="ep-row__info">
            <label>{{ $t('settings.expertPacks.fieldRerankTopK') }}</label>
            <p class="ep-row__desc">{{ $t('settings.expertPacks.fieldRerankHelp') }}</p>
          </div>
          <div class="ep-row__control">
            <t-input-number v-model="form.rerank_top_k" :min="0" :max="100" theme="normal" />
          </div>
        </div>

        <div class="ep-row">
          <div class="ep-row__info">
            <label>{{ $t('settings.expertPacks.fieldRerankThreshold') }}</label>
          </div>
          <div class="ep-row__control">
            <t-input-number v-model="form.rerank_threshold" :min="0" :max="1" :step="0.05" theme="normal" />
          </div>
        </div>
      </div>
    </div>

    </div>

    <template #footer>
      <t-button variant="outline" @click="modalShell.requestClose">{{ $t('common.cancel') }}</t-button>
      <t-button theme="primary" :loading="saving" data-guide="expert-pack-save" @click="handleSave">
        {{ isEdit ? $t('common.save') : $t('settings.expertPacks.create') }}
      </t-button>
    </template>
  </SettingsModalShell>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'

import SettingsModalShell, { type SettingsModalNavGroup } from '@/components/SettingsModalShell.vue'
import { useModalShell } from '@/composables/useModalShell'
import {
  createExpertPack,
  updateExpertPack,
  type ExpertPackAdmin,
  type ExpertPackInput,
} from '@/api/expertPack'

const props = defineProps<{
  visible: boolean
  /** 编辑时传入原包；为空表示新建。 */
  pack?: ExpertPackAdmin | null
  tools: Array<{ name: string; label?: string; category?: string }>
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'saved'): void
}>()

const { t } = useI18n()

const currentSection = ref('basic')
const saving = ref(false)

const isEdit = computed(() => Boolean(props.pack?.id))
const editingPack = computed(() => props.pack || null)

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

const navGroups = computed<SettingsModalNavGroup[]>(() => [
  {
    key: 'content',
    label: t('settings.expertPacks.navGroupContent'),
    items: [
      { key: 'basic', label: t('settings.expertPacks.navBasic'), icon: 'view-list' },
      { key: 'prompt', label: t('settings.expertPacks.navPrompt'), icon: 'chat' },
    ],
  },
  {
    key: 'tuning',
    label: t('settings.expertPacks.navGroupTuning'),
    items: [{ key: 'advanced', label: t('settings.expertPacks.navAdvanced'), icon: 'setting' }],
  },
])

const kbModeHint = computed(() => {
  switch (form.kb_selection_mode) {
    case 'selected':
      return t('settings.expertPacks.kbSelectedHint')
    case 'none':
      return t('settings.expertPacks.kbNoneHint')
    default:
      return t('settings.expertPacks.kbAllHint')
  }
})

/**
 * 工具按分类分组。后端工具目录带 category（后端未必总给），
 * 没有分类的归到「未分类」，避免整块平铺变成一个长列表。
 */
const toolGroups = computed(() => {
  const buckets = new Map<string, { name: string; label: string }[]>()
  for (const tool of props.tools || []) {
    const key = tool.category || 'uncategorized'
    if (!buckets.has(key)) buckets.set(key, [])
    buckets.get(key)!.push({ name: tool.name, label: tool.label || tool.name })
  }
  return Array.from(buckets.entries())
    .map(([key, tools]) => ({
      key,
      label: key === 'uncategorized' ? t('settings.expertPacks.uncategorized') : key,
      tools,
      allChecked: tools.every(tool => form.allowed_tools.includes(tool.name)),
    }))
    .sort((a, b) => (a.key === 'uncategorized' ? 1 : b.key === 'uncategorized' ? -1 : a.key.localeCompare(b.key)))
})

watch(
  () => props.visible,
  (open) => {
    if (!open) return
    currentSection.value = 'basic'
    if (props.pack) {
      const pack = props.pack
      Object.assign(form, emptyForm(), {
        name: pack.name || '',
        description: pack.description || '',
        avatar: pack.avatar || '🤖',
        system_prompt: pack.system_prompt || '',
        allowed_tools: [...(pack.allowed_tools || [])],
        kb_selection_mode: pack.kb_selection_mode || 'all',
        temperature: pack.temperature ?? 0.3,
        embedding_top_k: pack.embedding_top_k ?? 10,
        // 阈值允许显式存 0，用 ?? 而不是 || 才不会把用户设的 0 改回默认值
        keyword_threshold: pack.keyword_threshold ?? 0.3,
        vector_threshold: pack.vector_threshold ?? 0.5,
        rerank_top_k: pack.rerank_top_k ?? 0,
        rerank_threshold: pack.rerank_threshold ?? 0,
        enabled: pack.enabled,
        position: pack.position ?? 100,
      })
    } else {
      Object.assign(form, emptyForm())
    }
  },
  { immediate: true },
)

const modalShell = useModalShell({
  visible: () => props.visible,
  loading: () => saving.value,
  close: () => emit('update:visible', false),
  snapshot: () => form,
})

function toggleTool(name: string, checked: boolean | string | number) {
  const on = Boolean(checked)
  const set = new Set(form.allowed_tools)
  if (on) set.add(name)
  else set.delete(name)
  form.allowed_tools = Array.from(set)
}

function toggleGroup(group: { tools: { name: string }[]; allChecked: boolean }) {
  const names = group.tools.map(tool => tool.name)
  const set = new Set(form.allowed_tools)
  if (group.allChecked) names.forEach(name => set.delete(name))
  else names.forEach(name => set.add(name))
  form.allowed_tools = Array.from(set)
}

async function handleSave() {
  if (!form.name.trim()) {
    currentSection.value = 'basic'
    MessagePlugin.warning(t('settings.expertPacks.nameRequired'))
    return
  }
  if (!form.system_prompt.trim()) {
    // 提示词为空是最常见的半成品：直接带到那一页，而不是只弹一条提示。
    currentSection.value = 'prompt'
    MessagePlugin.warning(t('settings.expertPacks.promptRequired'))
    return
  }
  saving.value = true
  try {
    const payload: ExpertPackInput = { ...form, allowed_tools: [...form.allowed_tools] }
    if (isEdit.value && props.pack) {
      await updateExpertPack(props.pack.id, payload)
    } else {
      await createExpertPack(payload)
    }
    modalShell.markClean()
    MessagePlugin.success(t('settings.expertPacks.saved'))
    emit('update:visible', false)
    emit('saved')
  } catch (e: any) {
    MessagePlugin.error(e?.response?.data?.error?.message || t('settings.expertPacks.saveFailed'))
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.ep-section {
  width: 100%;
  animation: epFadeIn 0.25s ease;
}

@keyframes epFadeIn {
  from {
    opacity: 0;
    transform: translateY(6px);
  }

  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.ep-section-header {
  margin-bottom: 20px;

  h2 {
    margin: 0 0 6px;
    font-size: var(--app-text-3xl, 18px);
    font-weight: 600;
    color: var(--td-text-color-primary);
  }
}

.ep-section-desc {
  margin: 0;
  font-size: var(--app-text-base, 14px);
  line-height: 1.5;
  color: var(--td-text-color-secondary);
}

/* 内容列内边距与外壳（.settings-content 无内边距）配合：
   左侧与分区导航留出 40px 呼吸位，右侧多留 8px 避开关闭按钮，
   底部留出滚动余量，避免最后一行贴死底栏。 */
.ep-content {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  padding: 28px 48px 40px 40px;
  box-sizing: border-box;
}

/* 身份区：与下面的「启用 / 知识库范围」保持同一条控件左边界。
   左列宽度固定 180px，与 .ep-row__info 的 flex-basis 一致。 */
.ep-identity {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  margin-bottom: 16px;
}

.ep-identity__avatar {
  flex: 0 0 auto;
  width: 64px;
  display: flex;
  justify-content: flex-start;
  padding-top: 26px; /* 与右侧「名称」标签基线对齐 */
}

.ep-avatar {
  width: 64px;
  height: 64px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 34px;
  line-height: 1;
  background: var(--td-bg-color-secondarycontainer);
  border: 1px solid var(--td-component-stroke);
  box-sizing: border-box;
}

.ep-identity__fields {
  flex: 1;
  min-width: 0;
}

.ep-inline {
  display: flex;
  gap: 16px;
  align-items: flex-start;
}

/* 所有输入控件统一铺满所在列，避免长短不一的输入框把右侧边界打散 */
.ep-field {
  width: 100%;
  margin-bottom: 16px;

  :deep(.t-form__item) {
    width: 100%;
  }

  :deep(.t-form__controls) {
    width: 100%;
    margin-left: 0;
  }

  :deep(.t-form__controls-content) {
    width: 100%;
  }

  :deep(.t-input),
  :deep(.t-textarea),
  :deep(.t-input__wrap) {
    width: 100%;
  }
}

.ep-field--avatar {
  flex: 0 0 140px;
  width: 140px;
}

.ep-field--position {
  flex: 0 0 140px;
  width: 140px;

  :deep(.t-input-number) {
    width: 100%;
  }
}

.ep-field-hint {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--td-text-color-placeholder);
}

.ep-group {
  margin-top: 8px;

  &--single {
    margin-top: 0;
    padding: 14px 16px 0;

    .ep-field {
      margin-bottom: 14px;
    }
  }
  border: 1px solid var(--td-component-stroke);
  border-radius: 10px;
  background: var(--td-bg-color-container);
}

.ep-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 14px 16px;
  border-bottom: 1px solid var(--td-component-stroke);

  &:last-child {
    border-bottom: none;
  }

  &--stacked {
    align-items: flex-start;
    flex-direction: column;
    gap: 10px;
  }
}

.ep-row__info {
  flex: 0 0 180px;
  min-width: 0;

  label {
    display: block;
    font-size: var(--app-text-base, 14px);
    font-weight: 500;
    color: var(--td-text-color-primary);
  }
}

.ep-row__desc {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--td-text-color-placeholder);
}

.ep-row__control {
  flex: 0 0 auto;
  display: flex;
  justify-content: flex-end;

  &--full {
    width: 100%;
    justify-content: flex-start;
  }

  :deep(.t-input-number) {
    width: 140px;
  }
}

.ep-section-sub {
  margin: 24px 0 10px;
}

.ep-prompt-editor {
  border: 1px solid var(--td-component-stroke);
  border-radius: 10px;
  overflow: hidden;
  background: var(--td-bg-color-container);
}

.ep-prompt-textarea {
  :deep(textarea) {
    font-family: var(--td-font-family-mono, ui-monospace, monospace);
    font-size: 13px;
    line-height: 1.7;
  }
}

.ep-prompt-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 6px 12px;
  border-top: 1px solid var(--td-component-stroke);
  background: var(--td-bg-color-secondarycontainer);
  font-size: 12px;
  color: var(--td-text-color-placeholder);
}

.ep-prompt-foot__warn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--td-warning-color, #d97706);
}

.ep-tool-groups {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.ep-tool-group {
  border: 1px solid var(--td-component-stroke);
  border-radius: 10px;
  padding: 12px 14px;
  background: var(--td-bg-color-container);
}

.ep-tool-group__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.ep-tool-group__title {
  font-size: 13px;
  font-weight: 600;
  color: var(--td-text-color-primary);
}

.ep-tool-group__toggle {
  border: 0;
  padding: 0;
  background: transparent;
  color: var(--td-brand-color);
  font-size: 12px;
  cursor: pointer;

  &:hover {
    text-decoration: underline;
  }
}

.ep-tool-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 6px 12px;
}

.ep-empty-hint {
  padding: 20px;
  border: 1px dashed var(--td-component-stroke);
  border-radius: 10px;
  text-align: center;
  font-size: 13px;
  color: var(--td-text-color-placeholder);
}

.ep-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px dashed var(--td-component-stroke);
  min-width: 0;
}

.ep-meta__label {
  font-size: 12px;
  color: var(--td-text-color-placeholder);
  flex: 0 0 auto;
}

.ep-meta__value {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: var(--td-font-family-mono, ui-monospace, monospace);
  font-size: 12px;
  color: var(--td-text-color-secondary);
}
</style>
