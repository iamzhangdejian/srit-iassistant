/**
 * 首启向导的判定与「跳过」记忆。
 *
 * 产品口径（v3.73）：
 *   - 本机没有任何模型配置 → 就一直引导（每次启动/导航都会重新判定）；
 *   - 用户显式点「跳过」→ 永久不再出现（桌面端落盘到 desktop-prefs.json，
 *     浏览器 / wails dev 形态退回 localStorage）；
 *   - 探测失败一律不拦截、也不记「已完成」：下次导航/启动再判。
 */
import { listModels } from '@/api/model'

const SKIPPED_KEY = 'oem_first_run_skipped_v1'

type DesktopBridge = {
  IsFirstRunSkipped?: () => Promise<boolean>
  SkipFirstRun?: () => Promise<void>
}

function desktopBridge(): DesktopBridge | null {
  try {
    const w = window as any
    return w?.go?.main?.App ?? null
  } catch {
    return null
  }
}

function skippedLocally(): boolean {
  try {
    return localStorage.getItem(SKIPPED_KEY) === '1'
  } catch {
    return false
  }
}

function markSkippedLocally(): void {
  try {
    localStorage.setItem(SKIPPED_KEY, '1')
  } catch {
    // 隐私模式写不进去只影响本地缓存；桌面端还有 prefs 文件兜底。
  }
}

/** 是否已被用户显式跳过（桌面端持久化在 desktop-prefs.json）。 */
export async function isFirstRunSkipped(): Promise<boolean> {
  if (skippedLocally()) return true
  const bridge = desktopBridge()
  if (bridge?.IsFirstRunSkipped) {
    try {
      if (await bridge.IsFirstRunSkipped()) {
        markSkippedLocally()
        return true
      }
    } catch {
      // 桌面桥异常按未跳过处理，由模型检查决定是否引导。
    }
  }
  return false
}

/** 用户点「跳过」：永久记住，不再进入首启向导。 */
export async function skipFirstRun(): Promise<void> {
  markSkippedLocally()
  const bridge = desktopBridge()
  if (bridge?.SkipFirstRun) {
    try {
      await bridge.SkipFirstRun()
    } catch {
      // 落盘失败不阻塞用户离开向导；本地 key 仍在。
    }
  }
}

/**
 * 是否需要展示首启向导：未显式跳过 && 本机还没有任何模型。
 * 有模型（或已跳过）则不展示；查询异常时放行，避免把用户困在向导里。
 */
export async function shouldShowFirstRun(): Promise<boolean> {
  if (await isFirstRunSkipped()) return false
  try {
    const models = await listModels()
    if (!Array.isArray(models)) return false
    return models.length === 0
  } catch {
    return false
  }
}
