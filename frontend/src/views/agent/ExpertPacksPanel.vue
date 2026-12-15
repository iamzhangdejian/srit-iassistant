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

  </div>

  <!-- 新建 / 编辑：改用全屏分区块弹窗，与「创建智能体」同一范式 -->
  <ExpertPackEditorModal
    v-model:visible="editorVisible"
    :pack="editingPack"
    :tools="toolOptions"
    @saved="loadPacks"
  />
</template>


<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'

import ExpertPackEditorModal from './ExpertPackEditorModal.vue'
import {
  deleteExpertPack,
  listExpertPacksAdmin,
  type ExpertPackAdmin,
} from '@/api/expertPack'
import { getAgentTools } from '@/api/agent'

const { t } = useI18n()

const packs = ref<ExpertPackAdmin[]>([])
const loading = ref(false)
const editorVisible = ref(false)
/** 编辑中的包；新建时为 null。弹窗自己负责表单与保存。 */
const editingPack = ref<ExpertPackAdmin | null>(null)
const restoring = ref(false)

const toolOptions = ref<Array<{ name: string; label?: string; category?: string }>>([])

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
      category: (tool as { category?: string }).category,
    }))
  } catch {
    // 工具目录拿不到时不阻塞编辑：已选中的工具仍会随 allowed_tools 原样保存。
    toolOptions.value = []
  }
}

function openCreate() {
  editingPack.value = null
  editorVisible.value = true
}

function openEdit(pack: ExpertPackAdmin) {
  editingPack.value = pack
  editorVisible.value = true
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

</style>
