import { post } from '@/utils/request'

/**
 * 集中配置包（v3.47）。
 *
 * 导出返回整份 ConfigBundle；含密钥时凭证在 secrets 段里是密文，
 * 口令只参与前端 → 后端的一次请求，不落盘。
 */

export interface ConfigBundleModel {
  name: string
  display_name?: string
  type: string
  source: string
  description?: string
  base_url?: string
  interface_type?: string
  provider?: string
  embedding_dim?: number
  context_window?: number
  max_output_tokens?: number
  max_concurrency?: number
  supports_vision?: boolean
  custom_headers?: Record<string, string>
  extra_config?: Record<string, string>
  has_api_key: boolean
  has_cloud_credentials?: boolean
}

export interface ConfigBundle {
  format: string
  version: number
  app: string
  exported_at: string
  source: { hostname?: string; version?: string }
  models: ConfigBundleModel[]
  settings?: Record<string, unknown>
  secrets?: { alg: string; salt: string; nonce: string; data: string }
}

export interface ConfigBundleChange {
  action: 'create' | 'update' | 'unchanged' | 'skipped' | 'failed'
  name: string
  type?: string
  note?: string
}

export interface ConfigBundleImportReport {
  dry_run: boolean
  secrets_decrypted: boolean
  models: ConfigBundleChange[]
  settings: ConfigBundleChange[]
  warnings?: string[]
}

export async function exportConfigBundle(
  includeSecrets: boolean,
  password: string,
): Promise<ConfigBundle> {
  const res = await post('/api/v1/settings-bundle/export', {
    include_secrets: includeSecrets,
    password,
  }) as unknown as { success: boolean; data: ConfigBundle }
  return res.data
}

export async function importConfigBundle(
  bundle: ConfigBundle,
  password: string,
  dryRun: boolean,
): Promise<ConfigBundleImportReport> {
  const res = await post('/api/v1/settings-bundle/import', {
    bundle,
    password,
    dry_run: dryRun,
  }) as unknown as { success: boolean; data: ConfigBundleImportReport }
  return res.data
}