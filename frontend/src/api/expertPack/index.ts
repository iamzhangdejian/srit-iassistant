import { get, post, put, del } from '@/utils/request'

/**
 * 对话页只读列表（v3.48 起）：内置包与界面新建包合并，最小视图。
 * 老版本后端没有这个端点时静默回退到「只有默认助手」。
 */
export interface ExpertPack {
  id: string
  name: string
  description: string
  avatar: string
}

export async function listExpertPacks(): Promise<ExpertPack[]> {
  try {
    const res = (await get('/api/v1/expert-packs')) as unknown as { data: ExpertPack[] }
    return Array.isArray(res?.data) ? res.data : []
  } catch {
    return []
  }
}

/**
 * 岗位专家包管理（v3.60）。
 *
 * 对话页读的是 `GET /api/v1/expert-packs`（最小视图）；这里只给管理员用，
 * 返回完整提示词与检索参数。内置包保存后写的是覆盖行，删除即恢复默认。
 */

export interface ExpertPackAdmin {
  id: string
  name: string
  description: string
  avatar: string
  system_prompt: string
  /** null = 运行时使用默认工具集；[] = 一个都不注册。 */
  allowed_tools: string[] | null
  kb_selection_mode: 'all' | 'selected' | 'none' | ''
  temperature: number
  embedding_top_k: number
  keyword_threshold: number
  vector_threshold: number
  rerank_top_k: number
  rerank_threshold: number
  enabled: boolean
  position: number
  is_builtin: boolean
  is_custom: boolean
  is_overridden: boolean
  knowledge_bases?: string[]
  updated_at?: string
}

export interface ExpertPackInput {
  name: string
  description: string
  avatar: string
  system_prompt: string
  /** null 表示沿用运行时默认工具集；空数组表示不注册任何工具。 */
  allowed_tools: string[] | null
  kb_selection_mode: string
  temperature: number
  embedding_top_k: number
  keyword_threshold: number
  vector_threshold: number
  rerank_top_k: number
  rerank_threshold: number
  enabled: boolean
  position: number
  /** 仅 kSelectionMode=selected 时下发；后端在其它模式下忽略。 */
  knowledge_bases?: string[]
}

export async function listExpertPacksAdmin(): Promise<ExpertPackAdmin[]> {
  const res = await get('/api/v1/expert-packs/admin') as unknown as { success: boolean; data: ExpertPackAdmin[] }
  return res.data || []
}

export async function getExpertPackAdmin(id: string): Promise<ExpertPackAdmin> {
  const res = await get(`/api/v1/expert-packs/admin/${id}`) as unknown as { success: boolean; data: ExpertPackAdmin }
  return res.data
}

export async function createExpertPack(input: ExpertPackInput): Promise<ExpertPackAdmin> {
  const res = await post('/api/v1/expert-packs/admin', input) as unknown as { success: boolean; data: ExpertPackAdmin }
  return res.data
}

export async function updateExpertPack(id: string, input: ExpertPackInput): Promise<ExpertPackAdmin> {
  const res = await put(`/api/v1/expert-packs/admin/${id}`, input) as unknown as { success: boolean; data: ExpertPackAdmin }
  return res.data
}

export async function deleteExpertPack(id: string): Promise<void> {
  await del(`/api/v1/expert-packs/admin/${id}`)
}
