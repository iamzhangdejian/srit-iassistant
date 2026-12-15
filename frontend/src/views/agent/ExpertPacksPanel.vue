<template>
  <!--
    ExpertPacksPanel — 岗位专家包列表（v3.73 起与「自建智能体」共用同一套版式）。

    板块头（标题 / 说明 / 排序 / 两个创建按钮）由 AgentList.vue 统一渲染——
    两个页签同处一页，按钮位置和助手创建入口必须一模一样，所以不放这里。
    本组件只负责：卡片栅格、卡片结构、空状态与编辑器弹窗。
  -->
  <div class="expert-packs">
    <t-loading :loading="loading" size="small">
      <EmptyState
        v-if="!packs.length && !loading"
        :title="$t('settings.expertPacks.emptyTitle')"
        :description="$t('settings.expertPacks.empty')"
      >
        <template #icon><ResourceIcon type="agent" :size="32" /></template>
        <t-button theme="primary" class="agent-create-btn" @click="openCreate">
          <template #icon><t-icon name="add" size="18px" /></template>
          <span>{{ $t('settings.expertPacks.create') }}</span>
        </t-button>
      </EmptyState>

      <div v-else class="expert-pack-card-wrap">
        <div
          v-for="pack in sortedPacks"
          :key="pack.id"
          class="expert-pack-card"
          :class="{ 'is-disabled': !pack.enabled }"
          role="button"
          tabindex="0"
          @keydown.enter.self.prevent="openEdit(pack)"
          @keydown.space.self.prevent="openEdit(pack)"
          @click="openEdit(pack)"
        >
          <div class="card-header">
            <div class="card-header-left">
              <span class="expert-pack-card__avatar">{{ pack.avatar || '🤖' }}</span>
              <span class="card-title" :title="pack.name">{{ pack.name }}</span>
            </div>
            <t-popup
              :visible="openMoreId === pack.id"
              trigger="click"
              placement="bottom-right"
              destroy-on-close
              @update:visible="(v: boolean) => { openMoreId = v ? pack.id : null }"
            >
              <button
                type="button"
                class="more-wrap expert-pack-card__more"
                :class="{ 'active-more': openMoreId === pack.id }"
                :aria-label="$t('common.expand')"
                :aria-expanded="openMoreId === pack.id"
                aria-haspopup="true"
                @click.stop
              >
                <t-icon name="ellipsis" size="16px" aria-hidden="true" />
              </button>
              <template #content>
                <div class="popup-menu">
                  <div class="popup-menu-item" @click="openEdit(pack)">
                    <t-icon class="menu-icon" name="edit" /><span>{{ $t('common.edit') }}</span>
                  </div>
                  <div v-if="pack.is_custom" class="popup-menu-item delete" @click="removePack(pack)">
                    <t-icon class="menu-icon" name="delete" /><span>{{ $t('common.delete') }}</span>
                  </div>
                  <div v-else-if="pack.is_overridden" class="popup-menu-item" @click="resetPack(pack)">
                    <t-icon class="menu-icon" name="rollback" /><span>{{ $t('settings.expertPacks.reset') }}</span>
                  </div>
                </div>
              </template>
            </t-popup>
          </div>

          <div class="card-content">
            <div
              class="card-description"
              :class="{ 'is-empty': !pack.description }"
              :title="pack.description || $t('settings.expertPacks.noDescription')"
            >
              {{ pack.description || $t('settings.expertPacks.noDescription') }}
            </div>
          </div>

          <div class="card-bottom">
            <div class="bottom-left">
              <div class="feature-badges">
                <span v-if="pack.is_builtin" class="builtin-badge">{{ $t('settings.expertPacks.badgeBuiltin') }}</span>
                <span v-if="pack.is_custom" class="builtin-badge is-custom">{{ $t('settings.expertPacks.badgeCustom') }}</span>
                <span v-if="!pack.enabled" class="builtin-badge is-disabled">{{ $t('settings.expertPacks.disabled') }}</span>
                <t-tooltip v-if="pack.is_overridden && pack.is_builtin" :content="$t('settings.expertPacks.badgeOverridden')" placement="top">
                  <span class="feature-badge" aria-hidden="true"><t-icon name="edit-1" size="14px" /></span>
                </t-tooltip>
                <t-tooltip :content="kbModeLabel(pack.kb_selection_mode)" placement="top">
                  <span class="feature-badge" aria-hidden="true"><t-icon name="folder" size="14px" /></span>
                </t-tooltip>
                <t-tooltip :content="$t('settings.expertPacks.toolsCount', { count: pack.allowed_tools?.length || 0 })" placement="top">
                  <span class="feature-badge" aria-hidden="true"><t-icon name="tools" size="14px" /></span>
                </t-tooltip>
              </div>
            </div>
            <span class="expert-pack-card__id" :title="pack.id">{{ pack.id }}</span>
          </div>
        </div>
      </div>
    </t-loading>

    <ExpertPackEditorModal
      v-model:visible="editorVisible"
      :pack="editingPack"
      :tools="toolOptions"
      @saved="loadPacks"
    />

  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'

import ExpertPackEditorModal from './ExpertPackEditorModal.vue'
import EmptyState from '@/components/EmptyState.vue'
import ResourceIcon from '@/components/icons/ResourceIcon.vue'
import {
  deleteExpertPack,
  listExpertPacksAdmin,
  type ExpertPackAdmin,
} from '@/api/expertPack'
import { getAgentTools } from '@/api/agent'

const props = withDefaults(defineProps<{ sort?: string }>(), { sort: 'updated' })

const emit = defineEmits<{ (e: 'change'): void }>()

const { t } = useI18n()

const packs = ref<ExpertPackAdmin[]>([])
const loading = ref(false)
const editorVisible = ref(false)
/** 编辑中的包；新建时为 null。弹窗自己负责表单与保存。 */
const editingPack = ref<ExpertPackAdmin | null>(null)
const restoring = ref(false)
const openMoreId = ref<string | null>(null)

const toolOptions = ref<Array<{ name: string; label?: string; description?: string; group?: string; danger?: boolean }>>([])

/**
 * 与 AgentList 的排序控件共用一套取值：updated / name / created。
 * 专家包没有创建时间字段，`created` 退化为按 id——保持选项完整，不额外报错。
 */
const sortedPacks = computed(() => {
  const list = [...packs.value]
  switch (props.sort) {
    case 'name':
      return list.sort((a, b) => a.name.localeCompare(b.name, 'zh-Hans-CN'))
    case 'created':
      return list.sort((a, b) => a.id.localeCompare(b.id))
    default:
      return list.sort((a, b) => (a.position ?? 100) - (b.position ?? 100) || a.name.localeCompare(b.name, 'zh-Hans-CN'))
  }
})

function kbModeLabel(mode?: string) {
  switch (mode) {
    case 'selected':
      return t('settings.expertPacks.kbSelected')
    case 'none':
      return t('settings.expertPacks.kbNone')
    default:
      return t('settings.expertPacks.kbAll')
  }
}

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
    const catalog = (res as any)?.data
    toolOptions.value = (catalog?.tools || []).map((tool: any) => ({
      name: tool.name,
      label: tool.label || tool.name,
      description: tool.description,
      group: tool.group || 'base',
      danger: !!tool.danger,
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
  openMoreId.value = null
  editingPack.value = pack
  editorVisible.value = true
}

async function removePack(pack: ExpertPackAdmin) {
  openMoreId.value = null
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
    emit('change')
  } catch {
    MessagePlugin.error(t('settings.expertPacks.deleteFailed'))
  }
}

async function resetPack(pack: ExpertPackAdmin) {
  openMoreId.value = null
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
    emit('change')
  } catch {
    MessagePlugin.error(t('settings.expertPacks.deleteFailed'))
  } finally {
    restoring.value = false
  }
}

onMounted(() => {
  loadPacks()
  loadTools()
})

defineExpose({ openCreate })
</script>

<style lang="less" scoped>
@import '@/components/css/resource-card.less';

/* 卡片栅格与「自建智能体」完全一致：同一个 mixin，同一列宽、同一间距。 */
.expert-pack-card-wrap {
  .resource-card-grid();
}

.expert-pack-card {
  .resource-card();

  .card-header {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    min-height: 28px;
    padding-right: 28px;
    margin-bottom: 6px;
  }

  .card-header-left {
    display: flex;
    align-items: center;
    gap: 8px;
    flex: 1;
    min-width: 0;
  }

  .card-title {
    display: block;
    flex: 1;
    min-width: 0;
    color: var(--td-text-color-primary);
    font-size: var(--app-text-base);
    font-weight: 600;
    line-height: 20px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .card-content {
    flex: 1;
    min-width: 0;
    min-height: 36px;
    margin-bottom: 8px;
    overflow: hidden;
  }

  .card-description {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    color: var(--td-text-color-secondary);
    font-size: var(--app-text-sm);
    line-height: 18px;
    overflow: hidden;

    &.is-empty {
      color: var(--td-text-color-placeholder);
    }
  }

  .card-bottom {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    min-width: 0;
    margin-top: auto;
    padding-top: 6px;
    border-top: 1px solid color-mix(in srgb, var(--td-component-stroke) 60%, transparent);
  }

  .feature-badges {
    display: flex;
    align-items: center;
    gap: 5px;
    flex-wrap: wrap;
  }

  .builtin-badge {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    padding: 2px 8px;
    border-radius: var(--app-radius-lg);
    background: var(--td-bg-color-container-hover);
    color: var(--td-text-color-secondary);
    font-size: var(--app-text-xs);
    font-weight: 500;
    flex-shrink: 0;

    &.is-custom {
      color: var(--td-brand-color);
    }

    &.is-disabled {
      color: var(--td-text-color-disabled);
    }
  }

  .feature-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 22px;
    height: 22px;
    border-radius: var(--app-radius-sm);
    color: var(--td-text-color-secondary);
    background: transparent;

    & + & {
      margin-left: 2px;
    }
  }

  &.is-disabled {
    .card-title,
    .expert-pack-card__avatar {
      opacity: 0.55;
    }
  }
}

.expert-pack-card__avatar {
  flex-shrink: 0;
  width: 28px;
  height: 28px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-secondarycontainer);
  font-size: 16px;
  line-height: 1;
}

/* 「更多」按钮落在卡片右上角，与智能体卡片同位置同尺寸。 */
.expert-pack-card__more {
  position: absolute;
  right: 8px;
  top: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 0;
  border-radius: var(--app-radius-sm);
  background: transparent;
  color: var(--td-text-color-secondary);
  cursor: pointer;

  &:hover,
  &.active-more {
    background: var(--td-bg-color-secondarycontainer);
  }

  &:focus-visible {
    outline: 2px solid var(--td-brand-color);
    outline-offset: 1px;
  }
}

.expert-pack-card__id {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: var(--td-font-family-mono, ui-monospace, monospace);
  font-size: 11px;
  color: var(--td-text-color-placeholder);
}

/* 与 AgentList 的卡片更多菜单同款 */
:deep(.card-more-popup .popup-menu),
:global(.card-more-popup .popup-menu) {
  min-width: 132px;
  padding: 4px;
}

:global(.card-more-popup .popup-menu-item) {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  border-radius: var(--app-radius-sm);
  font-size: var(--app-text-sm);
  color: var(--td-text-color-primary);
  cursor: pointer;

  &:hover {
    background: var(--td-bg-color-container-hover);
  }

  &.delete {
    color: var(--td-error-color);
  }
}
</style>
