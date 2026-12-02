<template>
  <!--
    NetworkAccessSettings — OEM addition (v3.27).

    桌面交付版把「系统设置」整块藏起来了（平台级开关单机用不上），但其中
    有一项是日常必须的：SSRF 白名单。不给出入口时，用户接内网模型网关
    （192.168.x.x / 10.x.x.x / 本机 vLLM）会在添加模型那步撞上
    「outbound request blocked by SSRF policy」，而唯一的解法是改启动脚本
    的环境变量——对交付现场太隐晦。这里把 ssrf.whitelist 单独摊开成一页。

    写入走 system settings 的 registry 校验：PUT /api/v1/system/admin/settings
    /ssrf.whitelist，后端 Update 后会立刻 SetSSRFWhitelistFromRaw 并清缓存，
    因此保存即生效，无需重启。
  -->
  <div class="network-access-settings">
    <div class="section-header">
      <h2>{{ $t('settings.networkAccess.title') }}</h2>
      <p class="section-description">{{ $t('settings.networkAccess.description') }}</p>
    </div>

    <t-loading :loading="loading" size="small">
      <div class="field-block">
        <div class="field-label">{{ $t('settings.networkAccess.whitelistLabel') }}</div>
        <t-tag-input
          :value="draft"
          :placeholder="$t('settings.networkAccess.placeholder')"
          clearable
          @change="onDraftChange"
        />
        <p class="field-hint">{{ $t('settings.networkAccess.formatHint') }}</p>
      </div>

      <div class="actions">
        <t-button theme="primary" :loading="saving" :disabled="!dirty || saving" @click="save">
          {{ $t('settings.networkAccess.save') }}
        </t-button>
        <t-button variant="outline" :disabled="!dirty || saving" @click="revertDraft">
          {{ $t('settings.networkAccess.revert') }}
        </t-button>
        <span v-if="dirty" class="dirty-hint">{{ $t('settings.networkAccess.unsaved') }}</span>
      </div>

      <div class="field-block">
        <div class="field-label">{{ $t('settings.networkAccess.effectiveLabel') }}</div>
        <div v-if="saved.length" class="effective-list">
          <t-tag v-for="entry in saved" :key="entry" variant="light">{{ entry }}</t-tag>
        </div>
        <p v-else class="field-hint">{{ $t('settings.networkAccess.empty') }}</p>
        <p class="field-hint">{{ $t('settings.networkAccess.envHint') }}</p>
      </div>

      <t-alert theme="warning" :message="$t('settings.networkAccess.riskTitle')">
        <template #description>{{ $t('settings.networkAccess.riskBody') }}</template>
      </t-alert>
    </t-loading>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'
import {
  SSRF_WHITELIST_KEY,
  getSsrfWhitelistEntries,
  listSystemSettings,
  updateSystemSetting,
} from '@/api/system'

const { t } = useI18n()

const loading = ref(false)
const saving = ref(false)
const saved = ref<string[]>([])
const draft = ref<string[]>([])

const dirty = computed(() => {
  const a = saved.value.map((item) => item.trim()).filter(Boolean)
  const b = draft.value.map((item) => item.trim()).filter(Boolean)
  if (a.length !== b.length) return true
  return a.some((entry, index) => entry !== b[index])
})

function onDraftChange(value: (string | number)[]) {
  draft.value = value.map((item) => String(item))
}

function revertDraft() {
  draft.value = [...saved.value]
}

async function load() {
  loading.value = true
  try {
    // listSystemSettings 一次拉全量，顺带确认该 key 在 registry 里存在；
    // 只读那一条的 value 即可，避免多一次请求。
    const items = await listSystemSettings()
    const row = items.find((item) => item.key === SSRF_WHITELIST_KEY)
    const value = row?.value
    saved.value = Array.isArray(value)
      ? value.filter((entry): entry is string => typeof entry === 'string')
      : []
    draft.value = [...saved.value]
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    MessagePlugin.error(message || t('settings.networkAccess.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function save() {
  const next = draft.value.map((entry) => entry.trim()).filter(Boolean)
  saving.value = true
  try {
    await updateSystemSetting(SSRF_WHITELIST_KEY, next)
    saved.value = next
    draft.value = [...next]
    MessagePlugin.success(t('settings.networkAccess.saved'))
  } catch (err) {
    // 后端会对非法条目（坏 CIDR、错误的通配写法）返回 400 与具体原因，
    // 原样透出比自己编一句「保存失败」有用得多。
    const message = err instanceof Error ? err.message : String(err)
    MessagePlugin.error(message || t('settings.networkAccess.saveFailed'))
    revertDraft()
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.network-access-settings {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.section-header h2 {
  margin: 0 0 6px;
  font-size: 16px;
  font-weight: 600;
}

.section-description {
  margin: 0;
  font-size: 13px;
  line-height: 1.7;
  color: var(--td-text-color-secondary);
}

.field-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 16px;
}

.field-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--td-text-color-primary);
}

.field-hint {
  margin: 0;
  font-size: 12px;
  line-height: 1.7;
  color: var(--td-text-color-placeholder);
}

.actions {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 12px 0 20px;
}

.dirty-hint {
  font-size: 12px;
  color: var(--td-warning-color);
}

.effective-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>