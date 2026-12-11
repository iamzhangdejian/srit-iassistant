<template>
  <!--
    SettingsConfigBundle — OEM addition (v3.47).

    目的只有一个：把「一台机器手工配好的模型 + 少量运维设置」搬到另外 29 台。
    没有这个页面时，交付现场是一台一台敲 Base URL / API Key / 维度，30 台要 3 天。

    两个刻意的设计：
    1. 导出默认**不含密钥**。含密钥必须勾选并设口令（≥8 位），口令只用于
       加密、不落盘；包里 api_key 只以密文形式出现。
    2. 导入分两步：先「预览」看将发生什么，再「应用」。预览是 dry-run，
       不写任何东西——现场不会因为点错而把好配置覆盖掉。
  -->
  <div class="config-bundle-settings">
    <div class="section-header">
      <h2>{{ $t('settings.configBundle.title') }}</h2>
      <p class="section-description">{{ $t('settings.configBundle.description') }}</p>
    </div>

    <!-- 导出 -->
    <t-card :title="$t('settings.configBundle.exportTitle')" class="bundle-card">
      <p class="card-hint">{{ $t('settings.configBundle.exportHint') }}</p>

      <t-checkbox v-model="includeSecrets" :disabled="busy">
        {{ $t('settings.configBundle.includeSecrets') }}
      </t-checkbox>
      <p class="card-hint">{{ $t('settings.configBundle.includeSecretsHint') }}</p>

      <div v-if="includeSecrets" class="field-block">
        <t-input
          v-model="exportPassword"
          type="password"
          clearable
          :placeholder="$t('settings.configBundle.passwordPlaceholder')"
          class="password-input"
        />
        <p class="card-hint">{{ $t('settings.configBundle.passwordHint') }}</p>
      </div>

      <div class="actions">
        <t-button theme="primary" :loading="exporting" :disabled="busy" @click="handleExport">
          {{ $t('settings.configBundle.exportButton') }}
        </t-button>
      </div>
    </t-card>

    <!-- 导入 -->
    <t-card :title="$t('settings.configBundle.importTitle')" class="bundle-card">
      <p class="card-hint">{{ $t('settings.configBundle.importHint') }}</p>

      <div class="file-row">
        <input
          ref="fileInput"
          type="file"
          accept=".json,application/json"
          class="file-input"
          @change="handleFileChange"
        />
        <t-button variant="outline" :disabled="busy" @click="pickFile">
          {{ $t('settings.configBundle.chooseFile') }}
        </t-button>
        <span class="file-name">{{ importedFile?.name || $t('settings.configBundle.noFile') }}</span>
      </div>

      <div v-if="parsedSummary" class="parsed-summary">
        <t-tag variant="light">{{ parsedSummary }}</t-tag>
        <t-tag v-if="bundleHasSecrets" theme="warning" variant="light">
          {{ $t('settings.configBundle.encryptedTag') }}
        </t-tag>
      </div>

      <div v-if="bundleHasSecrets" class="field-block">
        <t-input
          v-model="importPassword"
          type="password"
          clearable
          :placeholder="$t('settings.configBundle.importPasswordPlaceholder')"
          class="password-input"
        />
      </div>

      <div class="actions">
        <t-button
          variant="outline"
          :loading="previewing"
          :disabled="!parsedBundle || busy"
          @click="handlePreview"
        >
          {{ $t('settings.configBundle.previewButton') }}
        </t-button>
        <t-button
          theme="primary"
          :loading="applying"
          :disabled="!report || !!report.dry_run || busy"
          @click="handleApply"
        >
          {{ $t('settings.configBundle.applyButton') }}
        </t-button>
      </div>

      <div v-if="report" class="report-block">
        <div class="report-title">
          {{ report.dry_run ? $t('settings.configBundle.previewTitle') : $t('settings.configBundle.appliedTitle') }}
        </div>
        <t-alert
          v-for="(warning, index) in report.warnings || []"
          :key="`warn-${index}`"
          theme="warning"
          :message="warning"
          class="report-warning"
        />
        <t-table
          v-if="report.models.length"
          row-key="name"
          size="small"
          :data="report.models"
          :columns="modelColumns"
          class="report-table"
        />
        <t-table
          v-if="report.settings.length"
          row-key="name"
          size="small"
          :data="report.settings"
          :columns="settingColumns"
          class="report-table"
        />
        <p v-if="!report.models.length && !report.settings.length" class="card-hint">
          {{ $t('settings.configBundle.nothingToDo') }}
        </p>
      </div>
    </t-card>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'
import {
  exportConfigBundle,
  importConfigBundle,
  type ConfigBundle,
  type ConfigBundleImportReport,
} from '@/api/settingsBundle'

const { t } = useI18n()

const includeSecrets = ref(false)
const exportPassword = ref('')
const exporting = ref(false)

const fileInput = ref<HTMLInputElement | null>(null)
const importedFile = ref<File | null>(null)
const parsedBundle = ref<ConfigBundle | null>(null)
const importPassword = ref('')
const previewing = ref(false)
const applying = ref(false)
const report = ref<ConfigBundleImportReport | null>(null)

const busy = computed(() => exporting.value || previewing.value || applying.value)
const bundleHasSecrets = computed(() => Boolean(parsedBundle.value?.secrets))
const parsedSummary = computed(() => {
  const bundle = parsedBundle.value
  if (!bundle) return ''
  const exported = bundle.exported_at
    ? new Date(bundle.exported_at).toLocaleString()
    : ''
  return t('settings.configBundle.parsedSummary', {
    count: bundle.models.length,
    host: bundle.source?.hostname || '-',
    time: exported,
  })
})

const actionLabel = (action: string) => {
  const key = `settings.configBundle.actions.${action}`
  const label = t(key)
  return label === key ? action : label
}
const modelColumns = computed(() => [
  { colKey: 'name', title: t('settings.configBundle.columns.model'), ellipsis: true },
  { colKey: 'type', title: t('settings.configBundle.columns.type'), width: 140 },
  {
    colKey: 'action',
    title: t('settings.configBundle.columns.action'),
    width: 110,
    cell: (_h: unknown, { row }: { row: { action: string } }) => actionLabel(row.action),
  },
  { colKey: 'note', title: t('settings.configBundle.columns.note'), ellipsis: true },
])
const settingColumns = computed(() => [
  { colKey: 'name', title: t('settings.configBundle.columns.setting'), ellipsis: true },
  {
    colKey: 'action',
    title: t('settings.configBundle.columns.action'),
    width: 110,
    cell: (_h: unknown, { row }: { row: { action: string } }) => actionLabel(row.action),
  },
  { colKey: 'note', title: t('settings.configBundle.columns.note'), ellipsis: true },
])

function pickFile() {
  fileInput.value?.click()
}

function handleFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  importedFile.value = file
  report.value = null

  const reader = new FileReader()
  reader.onload = () => {
    try {
      const parsed = JSON.parse(String(reader.result)) as ConfigBundle
      if (parsed?.format !== 'weknora-config-bundle') {
        MessagePlugin.error(t('settings.configBundle.notABundle'))
        parsedBundle.value = null
        return
      }
      parsedBundle.value = parsed
    } catch {
      MessagePlugin.error(t('settings.configBundle.parseFailed'))
      parsedBundle.value = null
    }
  }
  reader.readAsText(file)
}

async function handleExport() {
  if (includeSecrets.value && exportPassword.value.trim().length < 8) {
    MessagePlugin.warning(t('settings.configBundle.passwordTooShort'))
    return
  }
  exporting.value = true
  try {
    const bundle = await exportConfigBundle(includeSecrets.value, exportPassword.value)
    const blob = new Blob([JSON.stringify(bundle, null, 2)], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    const stamp = new Date().toISOString().slice(0, 16).replace(/[:T]/g, '-')
    link.href = url
    link.download = `srit-config-bundle-${stamp}.json`
    link.click()
    URL.revokeObjectURL(url)
    MessagePlugin.success(t('settings.configBundle.exported'))
  } catch (err) {
    MessagePlugin.error(err instanceof Error ? err.message : String(err))
  } finally {
    exporting.value = false
  }
}

async function handlePreview() {
  if (!parsedBundle.value) return
  previewing.value = true
  try {
    report.value = await importConfigBundle(parsedBundle.value, importPassword.value, true)
  } catch (err) {
    MessagePlugin.error(err instanceof Error ? err.message : String(err))
  } finally {
    previewing.value = false
  }
}

async function handleApply() {
  if (!parsedBundle.value) return
  applying.value = true
  try {
    report.value = await importConfigBundle(parsedBundle.value, importPassword.value, false)
    const failed = report.value.models.filter((item) => item.action === 'failed').length
      + report.value.settings.filter((item) => item.action === 'failed').length
    if (failed > 0) {
      MessagePlugin.warning(t('settings.configBundle.appliedWithFailures', { count: failed }))
    } else {
      MessagePlugin.success(t('settings.configBundle.applied'))
    }
  } catch (err) {
    MessagePlugin.error(err instanceof Error ? err.message : String(err))
  } finally {
    applying.value = false
  }
}
</script>

<style scoped>
.config-bundle-settings {
  padding: 0 4px;
}
.section-header h2 {
  margin: 0 0 6px;
  font-size: 18px;
  font-weight: 600;
}
.section-description,
.card-hint {
  color: var(--td-text-color-secondary);
  font-size: 13px;
  line-height: 1.6;
}
.bundle-card {
  margin-top: 16px;
}
.field-block {
  margin-top: 12px;
}
.password-input {
  max-width: 420px;
}
.actions {
  display: flex;
  gap: 12px;
  margin-top: 16px;
}
.file-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 8px;
}
.file-input {
  display: none;
}
.file-name {
  color: var(--td-text-color-secondary);
  font-size: 13px;
  word-break: break-all;
}
.parsed-summary {
  display: flex;
  gap: 8px;
  margin-top: 12px;
}
.report-block {
  margin-top: 20px;
}
.report-title {
  font-weight: 600;
  margin-bottom: 8px;
}
.report-warning {
  margin-bottom: 8px;
}
.report-table {
  margin-top: 8px;
}
</style>