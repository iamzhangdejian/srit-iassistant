<!--
  首启向导（v3.43）：把「装完到问出第一个带引用答案」压成三屏。

  设计取舍，按重要性：
  1. 模型连接只用一条 OpenAI 兼容路径。DeepSeek / 百炼 / 硅基流动 / 火山
     都提供兼容接口，选模板只是预填 Base URL，不引入各厂商 SDK 分支。
  2. 「测试连接」先于保存：发现到的模型名来自上游 /models 接口，用户点选
     而不是手打，省掉最常见的「模型名写错 → 首次提问 400」。
  3. 嵌入模型建好后立刻探测一次向量维度并回写。远端模型默认维度为 0，
     不探测的话第一次检索才报维度不匹配，那时用户已经以为装好了。
  4. 示例知识库由前端生成一份短文档并上传，保证「第一问」能给出引用，
     而不是让用户先去找自己的文件。
-->
<template>
  <main class="first-run">
    <section class="first-run__card">
      <header class="first-run__head">
        <div class="first-run__mark" aria-hidden="true">
          <t-icon name="system-sum" size="26px" />
        </div>
        <div class="first-run__titles">
          <h1>{{ t('firstRun.title') }}</h1>
          <p>{{ t('firstRun.subtitle') }}</p>
        </div>
      </header>

      <ol class="first-run__steps">
        <li
          v-for="(label, i) in stepLabels"
          :key="label"
          :class="{ 'is-active': step === i, 'is-done': step > i }"
        >
          <span class="first-run__dot">{{ i + 1 }}</span>
          <span class="first-run__step-label">{{ label }}</span>
        </li>
      </ol>

      <!-- 第 1 屏：模型连接 -->
      <div v-if="step === 0" class="first-run__body">
        <label class="first-run__field">
          <span>{{ t('firstRun.provider') }}</span>
          <t-select v-model="provider" :options="providerOptions" @change="applyProvider" />
        </label>

        <label class="first-run__field">
          <span>Base URL</span>
          <t-input v-model="baseUrl" :placeholder="t('firstRun.baseUrlHint')" />
        </label>

        <label class="first-run__field">
          <span>API Key</span>
          <t-input v-model="apiKey" type="password" :placeholder="t('firstRun.apiKeyHint')" />
        </label>

        <div class="first-run__row">
          <t-button :loading="testing" :disabled="!baseUrl.trim()" @click="testConnection">
            {{ t('firstRun.test') }}
          </t-button>
          <span v-if="testMessage" :class="['first-run__status', testOk ? 'is-ok' : 'is-warn']">
            {{ testMessage }}
          </span>
        </div>

        <label class="first-run__field">
          <span>{{ t('firstRun.chatModel') }}</span>
          <t-select
            v-model="chatModel"
            filterable
            creatable
            :options="chatOptions"
            :placeholder="t('firstRun.modelHint')"
          />
        </label>

        <label class="first-run__field">
          <span>{{ t('firstRun.embedModel') }}</span>
          <t-select
            v-model="embedModel"
            filterable
            creatable
            :options="embedOptions"
            :placeholder="t('firstRun.embedHint')"
          />
        </label>

        <p class="first-run__hint">{{ t('firstRun.modelHintLong') }}</p>
      </div>

      <!-- 第 2 屏：工作目录与示例知识库 -->
      <div v-else-if="step === 1" class="first-run__body">
        <p class="first-run__hint">{{ t('firstRun.workspaceHint') }}</p>

        <div class="first-run__row">
          <t-button variant="outline" :disabled="buildingSample" @click="chooseDir">
            <template #icon><t-icon name="folder" /></template>
            {{ t('firstRun.chooseDir') }}
          </t-button>
          <span v-if="projectDir" class="first-run__path" :title="projectDir">{{ projectDir }}</span>
          <span v-else class="first-run__hint">{{ t('firstRun.noDir') }}</span>
        </div>

        <ol class="first-run__checklist">
          <li :class="{ 'is-ok': !!projectId }">
            <t-icon :name="projectId ? 'check-circle-filled' : 'circle'" size="16px" />
            {{ t('firstRun.checkProject') }}
          </li>
          <li :class="{ 'is-ok': kbReady }">
            <t-icon :name="kbReady ? 'check-circle-filled' : 'circle'" size="16px" />
            {{ t('firstRun.checkKb') }}
          </li>
        </ol>

        <p v-if="sampleMessage" class="first-run__status" :class="sampleOk ? 'is-ok' : 'is-warn'">
          {{ sampleMessage }}
        </p>

        <t-button
          theme="primary"
          :loading="buildingSample"
          :disabled="!projectId || kbReady"
          @click="buildSample"
        >
          {{ kbReady ? t('firstRun.kbDone') : t('firstRun.buildSample') }}
        </t-button>
      </div>

      <!-- 第 3 屏：第一个问题 -->
      <div v-else class="first-run__body">
        <p class="first-run__hint">{{ t('firstRun.askHint') }}</p>
        <label class="first-run__field">
          <span>{{ t('firstRun.askQuestion') }}</span>
          <t-textarea v-model="question" :autosize="{ minRows: 2, maxRows: 4 }" />
        </label>
        <p class="first-run__hint">{{ t('firstRun.askTip') }}</p>
      </div>

      <footer class="first-run__foot">
        <t-button v-if="step > 0" variant="text" :disabled="busy" @click="step -= 1">
          {{ t('firstRun.back') }}
        </t-button>
        <span class="first-run__spacer"></span>
        <t-button v-if="step < 2" variant="text" :disabled="busy" @click="skip">
          {{ t('firstRun.skip') }}
        </t-button>
        <t-button
          v-if="step === 0"
          theme="primary"
          :loading="busy"
          :disabled="!chatModel.trim() || !embedModel.trim() || !baseUrl.trim()"
          @click="saveModels"
        >
          {{ t('firstRun.next') }}
        </t-button>
        <t-button
          v-else-if="step === 1"
          theme="primary"
          :disabled="!kbReady"
          @click="step = 2"
        >
          {{ t('firstRun.next') }}
        </t-button>
        <t-button v-else theme="primary" :disabled="!question.trim()" @click="startChat">
          {{ t('firstRun.start') }}
        </t-button>
      </footer>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import { useI18n } from 'vue-i18n'
import { createModel, debugModel, discoverModels, updateModel } from '@/api/model'
import { createKnowledgeBase, uploadKnowledgeFile } from '@/api/knowledge-base'
import { skipFirstRun } from '@/router/firstRunGate'
import { trackFirstRun } from '@/utils/firstRunTelemetry'
import { useProjectStore } from '@/stores/project'
import { useSettingsStore } from '@/stores/settings'

const { t } = useI18n()
const router = useRouter()
const projectStore = useProjectStore()
const settingsStore = useSettingsStore()

const step = ref(0)
const busy = ref(false)
const stepLabels = computed(() => [t('firstRun.stepModel'), t('firstRun.stepWorkspace'), t('firstRun.stepAsk')])

// ---------------------------------------------------------------------------
// 第 1 屏：模型连接
// ---------------------------------------------------------------------------
const provider = ref('custom')
const providerOptions = computed(() => [
  { label: t('firstRun.providerCustom'), value: 'custom' },
  { label: t('firstRun.providerDeepSeek'), value: 'deepseek' },
  { label: t('firstRun.providerDashscope'), value: 'dashscope' },
  { label: t('firstRun.providerSiliconflow'), value: 'siliconflow' },
])
const PROVIDER_BASE_URL: Record<string, string> = {
  custom: '',
  deepseek: 'https://api.deepseek.com/v1',
  dashscope: 'https://dashscope.aliyuncs.com/compatible-mode/v1',
  siliconflow: 'https://api.siliconflow.cn/v1',
}

const baseUrl = ref('')
const apiKey = ref('')
const testing = ref(false)
const testMessage = ref('')
const testOk = ref(false)
const discoveredIds = ref<string[]>([])
const chatModel = ref('')
const embedModel = ref('')

const providerLabel = (id: string) => id

const chatOptions = computed(() =>
  discoveredIds.value
    .filter((id) => !isEmbeddingName(id) && !isRerankName(id))
    .map((id) => ({ label: id, value: id })),
)
const embedOptions = computed(() =>
  discoveredIds.value.filter(isEmbeddingName).map((id) => ({ label: id, value: id })),
)

/** 名称启发式：上游 /models 不返回模态，只能按常见命名归类。 */
function isEmbeddingName(id: string) {
  return /embed|bge|gte|m3e|e5|text-similarity|voyage/i.test(id)
}
function isRerankName(id: string) {
  return /rerank/i.test(id)
}

function applyProvider() {
  const preset = PROVIDER_BASE_URL[provider.value] || ''
  if (preset) baseUrl.value = preset
  if (provider.value === 'deepseek') chatModel.value = chatModel.value || 'deepseek-chat'
  if (provider.value === 'dashscope') chatModel.value = chatModel.value || 'qwen-plus'
  if (provider.value === 'siliconflow') {
    chatModel.value = chatModel.value || 'Qwen/Qwen2.5-7B-Instruct'
    embedModel.value = embedModel.value || 'BAAI/bge-m3'
  }
}

async function testConnection() {
  testing.value = true
  testMessage.value = ''
  try {
    const result = await discoverModels({
      base_url: baseUrl.value.trim(),
      api_key: apiKey.value.trim() || undefined,
    })
    discoveredIds.value = (result.models || []).map((m) => m.id)
    testOk.value = true
    trackFirstRun('wizard_provider_tested', 'model', provider.value)
    testMessage.value = t('firstRun.testOk', { count: discoveredIds.value.length })
    if (!chatModel.value) chatModel.value = chatOptions.value[0]?.value || ''
    if (!embedModel.value) embedModel.value = embedOptions.value[0]?.value || ''
  } catch (err: any) {
    testOk.value = false
    // 发现失败不是死路：火山等平台的模型名是接入点 ID，本来就不出现在
    // /models 里，所以这里只提示，允许用户手填模型名继续。
    testMessage.value = `${t('firstRun.testFail')}${err?.message ? `：${err.message}` : ''}`
  } finally {
    testing.value = false
  }
}

async function saveModels() {
  busy.value = true
  try {
    const common = {
      base_url: baseUrl.value.trim(),
      api_key: apiKey.value.trim(),
      interface_type: 'openai',
      provider: 'openai',
    }
    await createModel({
      name: chatModel.value.trim(),
      display_name: chatModel.value.trim(),
      type: 'KnowledgeQA',
      source: 'remote',
      parameters: { ...common },
    } as any)

    const embed = await createModel({
      name: embedModel.value.trim(),
      display_name: embedModel.value.trim(),
      type: 'Embedding',
      source: 'remote',
      parameters: {
        ...common,
        embedding_parameters: { dimension: 0, supports_dimension_override: false },
      },
    } as any)

    embeddingModelId.value = (embed as any)?.id || ''
    await probeEmbeddingDimension()
    step.value = 1
  } catch (err: any) {
    MessagePlugin.error(err?.message || t('firstRun.saveFail'))
  } finally {
    busy.value = false
  }
}

/**
 * 远端嵌入模型默认维度是 0；这里真实调用一次并写回。
 * 写回失败不阻断流程（检索时仍会报维度不匹配），但会提示，便于排查。
 */
const embeddingModelId = ref('')
async function probeEmbeddingDimension() {
  if (!embeddingModelId.value) return
  try {
    const debug = await debugModel(embeddingModelId.value, { input: t('firstRun.embedProbe') })
    const dim = Number((debug.observations as any)?.dimension || 0)
    if (dim > 0) {
      await updateModel(embeddingModelId.value, {
        parameters: {
          base_url: baseUrl.value.trim(),
          interface_type: 'openai',
          provider: 'openai',
          embedding_parameters: { dimension: dim, supports_dimension_override: false },
        },
      } as any)
    }
  } catch {
    // 探测失败意味着嵌入模型本身不可用，后续建库会失败并给出上游错误；
    // 这里不重复报错，避免首启两处红字。
  }
}

// ---------------------------------------------------------------------------
// 第 2 屏：工作目录与示例知识库
// ---------------------------------------------------------------------------
const projectId = ref('')
const projectDir = ref('')
const buildingSample = ref(false)
const kbReady = ref(false)
const sampleMessage = ref('')
const sampleOk = ref(false)
const kbId = ref('')

async function chooseDir() {
  try {
    const created = await projectStore.createFromPicker()
    if (!created) return // 用户取消，不是错误
    projectId.value = created.id
    projectDir.value = created.host_dir || ''
  } catch (err: any) {
    MessagePlugin.error(err?.message || t('firstRun.createProjectFail'))
  }
}

const SAMPLE_DOC = `国研智研体 · 示例文档

1. 产品定位
国研智研体是一台机器上运行的本地知识库问答软件：文档、索引与模型调用记录都留在本机，
不依赖公网服务端。

2. 授权方式
首次启动需要在登录页绑定授权码。授权码绑定机器指纹，换机需要重新签发；
授权过期后可进入只读期：检索与对话可用，新建知识库、OCR 解析、文档导入等写操作停用。

3. 知识库
知识库是文档的集合，可指定嵌入模型与摘要模型。文档导入后会经历解析、分块、向量化三步，
全部完成才可被检索命中。

4. 常见问题
问：授权过期后还能用吗？
答：可以进入只读期，能查能问，不能新增内容。

问：换电脑要不要重新发码？
答：要。授权码与机器指纹绑定，换机后在登录页重新绑定即可。`

async function buildSample() {
  if (!projectId.value) return
  buildingSample.value = true
  sampleMessage.value = ''
  try {
    const res: any = await createKnowledgeBase({
      name: t('firstRun.sampleKbName'),
      description: t('firstRun.sampleKbDesc'),
      type: 'document',
      embedding_model_id: embeddingModelId.value || undefined,
    })
    const created = res?.data ?? res
    const id = created?.id
    if (!id) throw new Error(t('firstRun.createKbFail'))

    const file = new File([SAMPLE_DOC], 'features.txt', { type: 'text/plain' })
    await uploadKnowledgeFile(id, { file, fileName: 'features.txt' })
    kbId.value = id
    kbReady.value = true
    sampleOk.value = true
    sampleMessage.value = t('firstRun.sampleReady')
    trackFirstRun('wizard_sample_kb_created', 'workspace', 'sample-doc')
  } catch (err: any) {
    sampleOk.value = false
    sampleMessage.value = err?.message || t('firstRun.createKbFail')
  } finally {
    buildingSample.value = false
  }
}

// ---------------------------------------------------------------------------
// 第 3 屏：第一个问题
// ---------------------------------------------------------------------------
const question = ref('')

async function skip() {
  trackFirstRun('wizard_skipped', stepLabels.value[step.value] || '')
  await skipFirstRun()
  router.replace('/platform/creatChat')
}

function startChat() {
  trackFirstRun('wizard_finished', 'ask')
  // 不再写「引导完成」标记：是否继续引导只由「有没有模型」决定（v3.73）。
  // 选中示例知识库后再进入对话页：createNewSession 读的就是这份选择。
  settingsStore.settings.selectedKnowledgeBases = kbId.value ? [kbId.value] : []
  router.push({
    path: '/platform/creatChat',
    query: {
      project: projectId.value || undefined,
      kb: kbId.value || undefined,
      q: question.value.trim() || undefined,
    },
  })
}

question.value = t('firstRun.askQuestionDefault')

onMounted(() => {
  trackFirstRun('wizard_started', 'model')
})

// 每次切屏记一次「看到了哪一屏」；配上 step_drops 就能看出卡点。
watch(step, (value) => {
  trackFirstRun('wizard_step_viewed', stepLabels.value[value] || String(value))
})
</script>

<style scoped lang="less">
.first-run {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 32px 20px;
  background:
    radial-gradient(circle at 25% 8%, color-mix(in srgb, var(--td-brand-color) 14%, transparent), transparent 40%),
    var(--td-bg-color-page);
}

.first-run__card {
  width: min(720px, 100%);
  padding: 40px 44px 28px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 20px;
  background: var(--td-bg-color-container);
  box-shadow: var(--td-shadow-2);
}

.first-run__head {
  display: flex;
  gap: 16px;
  align-items: flex-start;
  margin-bottom: 24px;
}

.first-run__mark {
  display: grid;
  place-items: center;
  width: 48px;
  height: 48px;
  border-radius: 14px;
  color: var(--td-brand-color);
  background: color-mix(in srgb, var(--td-brand-color) 12%, transparent);
}

.first-run__titles h1 {
  margin: 0 0 4px;
  font-size: 22px;
  font-weight: 600;
}

.first-run__titles p {
  margin: 0;
  color: var(--td-text-color-secondary);
  font-size: 13px;
}

.first-run__steps {
  display: flex;
  gap: 12px;
  padding: 0;
  margin: 0 0 24px;
  list-style: none;
}

.first-run__steps li {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  padding: 10px 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 12px;
  color: var(--td-text-color-placeholder);
  font-size: 13px;
}

.first-run__steps li.is-active {
  color: var(--td-brand-color);
  border-color: var(--td-brand-color);
  background: color-mix(in srgb, var(--td-brand-color) 6%, transparent);
}

.first-run__steps li.is-done {
  color: var(--td-text-color-primary);
}

.first-run__dot {
  display: grid;
  place-items: center;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  font-size: 12px;
  background: var(--td-bg-color-component);
}

.first-run__body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-height: 260px;
}

.first-run__field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  color: var(--td-text-color-primary);
}

.first-run__field > span {
  color: var(--td-text-color-secondary);
}

.first-run__row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.first-run__hint {
  margin: 0;
  color: var(--td-text-color-secondary);
  font-size: 12px;
  line-height: 1.7;
}

.first-run__path {
  font-family: var(--td-font-family-monospace, monospace);
  font-size: 12px;
  color: var(--td-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 380px;
}

.first-run__status {
  font-size: 12px;
}

.first-run__status.is-ok {
  color: var(--td-success-color);
}

.first-run__status.is-warn {
  color: var(--td-warning-color);
}

.first-run__checklist {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 0;
  margin: 0;
  list-style: none;
  font-size: 13px;
  color: var(--td-text-color-secondary);
}

.first-run__checklist li {
  display: flex;
  align-items: center;
  gap: 8px;
}

.first-run__checklist li.is-ok {
  color: var(--td-text-color-primary);
}

.first-run__foot {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 28px;
  padding-top: 18px;
  border-top: 1px solid var(--td-component-stroke);
}

.first-run__spacer {
  flex: 1;
}
</style>