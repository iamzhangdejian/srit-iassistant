/**
 * 首启向导的判定与记忆（v3.43）。
 *
 * 判定只做一件事：本机还没有任何模型配置时，把用户带到三屏向导。
 * 「有没有模型」比「有没有知识库」更接近真实起点——模型是知识库和对话的
 * 前置条件，而知识库允许用户自己先建。
 *
 * 探测失败一律放行：向导是引路，不是闸门，后端不可用时反而应该让用户
 * 先用现有界面自己排查。
 */
import { listModels } from '@/api/model'

const DONE_KEY = 'oem_first_run_done_v1'

/** 同一会话内只问后端一次，避免每次路由跳转都打 /models。 */
let cachedDecision: boolean | null = null

export function firstRunDone(): boolean {
  try {
    return localStorage.getItem(DONE_KEY) === '1'
  } catch {
    return false
  }
}

export function markFirstRunDone(): void {
  try {
    localStorage.setItem(DONE_KEY, '1')
  } catch {
    // 隐私模式写不进去就只影响本次会话的记忆，不影响功能。
  }
  cachedDecision = false
}

/** 供向导页自己判断「已经是老用户」——老机器升级后不该被拦一次。 */
export async function shouldShowFirstRun(): Promise<boolean> {
  if (firstRunDone()) return false
  if (cachedDecision !== null) return cachedDecision
  try {
    const models = await listModels()
    if (Array.isArray(models) && models.length > 0) {
      markFirstRunDone()
      return false
    }
    cachedDecision = true
    return true
  } catch {
    return false
  }
}