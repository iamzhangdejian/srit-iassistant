/**
 * 岗位专家包（v3.48）。
 *
 * 与 /api/v1/agents 不同：智能体管理在 OEM 交付里被整组裁掉（FeatCutAgents），
 * 但「选一个岗位专家来干活」是产品能力。这里只读内置包，不带任何增删改。
 */
import { get } from '@/utils/request'

export interface ExpertPack {
  id: string
  name: string
  description: string
  avatar: string
}

interface ListExpertPacksResponse {
  success: boolean
  data: ExpertPack[]
  expert_packs_available?: boolean
}

export async function listExpertPacks(): Promise<ExpertPack[]> {
  try {
    const res = (await get('/api/v1/expert-packs')) as unknown as ListExpertPacksResponse
    return Array.isArray(res?.data) ? res.data : []
  } catch {
    // 老版本后端没有这个端点：静默回退到「只有默认助手」，不打扰对话页。
    return []
  }
}