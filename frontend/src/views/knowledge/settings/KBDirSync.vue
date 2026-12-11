<script setup lang="ts">
/**
 * 知识库「目录同步」（v3.45，P1「知识进不来、更新不了」）。
 *
 * 界面只做三件事：绑定目录、看上次扫描结果、手动触发一次扫描。
 * 判定逻辑（改名不重复、删除可撤销）全在后端，这里不重复实现。
 */
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'
import {
  createSyncDir,
  deleteSyncDir,
  listSyncDirs,
  scanSyncDir,
  type SyncDir,
} from '@/api/dirsync'
import { pickHostProjectDir } from '@/utils/desktopProjectDir'

const props = defineProps<{ kbId: string }>()
const { t } = useI18n()

const dirs = ref<SyncDir[]>([])
const newPath = ref('')
const loading = ref(false)
const binding = ref(false)
const busy = ref<Record<string, boolean>>({})
let timer: ReturnType<typeof setInterval> | null = null

async function load() {
  loading.value = true
  try {
    const res = await listSyncDirs(props.kbId)
    dirs.value = res.data || []
  } catch (err: any) {
    MessagePlugin.error(err?.message || t('knowledgeEditor.dirsync.loadFail'))
  } finally {
    loading.value = false
  }
}

function anyScanning(): boolean {
  return dirs.value.some((d) => d.status === 'scanning')
}

async function browse() {
  try {
    const dir = await pickHostProjectDir()
    if (dir) newPath.value = dir
  } catch (err: any) {
    MessagePlugin.error(err?.message || t('knowledgeEditor.dirsync.pickFail'))
  }
}

async function bind() {
  const path = newPath.value.trim()
  if (!path) return
  binding.value = true
  try {
    await createSyncDir(props.kbId, path)
    newPath.value = ''
    MessagePlugin.success(t('knowledgeEditor.dirsync.bound'))
    await load()
  } catch (err: any) {
    MessagePlugin.error(err?.message || t('knowledgeEditor.dirsync.bindFail'))
  } finally {
    binding.value = false
  }
}

async function scan(dir: SyncDir) {
  busy.value = { ...busy.value, [dir.id]: true }
  try {
    await scanSyncDir(props.kbId, dir.id)
    MessagePlugin.success(t('knowledgeEditor.dirsync.scanDone'))
    await load()
  } catch (err: any) {
    MessagePlugin.error(err?.message || t('knowledgeEditor.dirsync.scanFail'))
  } finally {
    const next = { ...busy.value }
    delete next[dir.id]
    busy.value = next
  }
}

async function unbind(dir: SyncDir) {
  busy.value = { ...busy.value, [dir.id]: true }
  try {
    await deleteSyncDir(props.kbId, dir.id)
    MessagePlugin.success(t('knowledgeEditor.dirsync.unbound'))
    await load()
  } catch (err: any) {
    MessagePlugin.error(err?.message || t('knowledgeEditor.dirsync.unbindFail'))
  } finally {
    const next = { ...busy.value }
    delete next[dir.id]
    busy.value = next
  }
}

function statusText(dir: SyncDir): string {
  if (dir.status === 'scanning') return t('knowledgeEditor.dirsync.statusScanning')
  if (dir.status === 'error') return t('knowledgeEditor.dirsync.statusError')
  return t('knowledgeEditor.dirsync.statusIdle')
}

function statusTheme(dir: SyncDir): 'success' | 'warning' | 'danger' | 'default' {
  if (dir.status === 'scanning') return 'warning'
  if (dir.status === 'error') return 'danger'
  if (dir.last_scan_at) return 'success'
  return 'default'
}

function lastScanText(dir: SyncDir): string {
  if (!dir.last_scan_at) return t('knowledgeEditor.dirsync.neverScanned')
  return t('knowledgeEditor.dirsync.lastScan', {
    files: dir.last_scan_files,
    added: dir.last_scan_added,
    updated: dir.last_scan_updated,
    deleted: dir.last_scan_deleted,
  })
}

onMounted(async () => {
  await load()
  // 扫描是后台任务：有目录在扫时每 3 秒刷新一次状态，扫完自动停。
  timer = setInterval(() => {
    if (anyScanning()) void load()
  }, 3000)
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <div class="kb-dirsync">
    <h3 class="kb-dirsync__title">{{ t('knowledgeEditor.dirsync.title') }}</h3>
    <p class="kb-dirsync__desc">{{ t('knowledgeEditor.dirsync.desc') }}</p>

    <div class="kb-dirsync__add">
      <t-input
        v-model="newPath"
        :placeholder="t('knowledgeEditor.dirsync.pathPlaceholder')"
        clearable
        @enter="bind"
      />
      <t-button variant="outline" @click="browse">{{ t('knowledgeEditor.dirsync.browse') }}</t-button>
      <t-button theme="primary" :loading="binding" :disabled="!newPath.trim()" @click="bind">
        {{ t('knowledgeEditor.dirsync.bind') }}
      </t-button>
    </div>

    <t-loading :loading="loading" size="small">
      <div v-if="!dirs.length" class="kb-dirsync__empty">{{ t('knowledgeEditor.dirsync.empty') }}</div>
      <div v-for="dir in dirs" :key="dir.id" class="kb-dirsync__row">
        <div class="kb-dirsync__row-main">
          <div class="kb-dirsync__path" :title="dir.path">{{ dir.path }}</div>
          <div class="kb-dirsync__meta">
            <t-tag :theme="statusTheme(dir)" size="small" variant="light">{{ statusText(dir) }}</t-tag>
            <span class="kb-dirsync__stats">{{ lastScanText(dir) }}</span>
          </div>
          <div v-if="dir.last_error" class="kb-dirsync__error">{{ dir.last_error }}</div>
        </div>
        <div class="kb-dirsync__actions">
          <t-button
            size="small"
            variant="outline"
            :loading="!!busy[dir.id] || dir.status === 'scanning'"
            @click="scan(dir)"
          >
            {{ t('knowledgeEditor.dirsync.scanNow') }}
          </t-button>
          <t-button size="small" theme="danger" variant="text" :disabled="!!busy[dir.id]" @click="unbind(dir)">
            {{ t('knowledgeEditor.dirsync.unbind') }}
          </t-button>
        </div>
      </div>
    </t-loading>
  </div>
</template>

<style scoped>
.kb-dirsync {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.kb-dirsync__title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}

.kb-dirsync__desc {
  margin: 0;
  font-size: 13px;
  color: var(--td-text-color-secondary);
  line-height: 1.6;
}

.kb-dirsync__add {
  display: flex;
  gap: 8px;
}

.kb-dirsync__add :deep(.t-input) {
  flex: 1;
}

.kb-dirsync__empty {
  padding: 16px 0;
  font-size: 13px;
  color: var(--td-text-color-placeholder);
}

.kb-dirsync__row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
}

.kb-dirsync__row-main {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.kb-dirsync__path {
  font-size: 13px;
  word-break: break-all;
}

.kb-dirsync__meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.kb-dirsync__stats {
  font-size: 12px;
  color: var(--td-text-color-secondary);
}

.kb-dirsync__error {
  font-size: 12px;
  color: var(--td-error-color);
  word-break: break-all;
}

.kb-dirsync__actions {
  display: flex;
  gap: 4px;
  flex-shrink: 0;
}
</style>