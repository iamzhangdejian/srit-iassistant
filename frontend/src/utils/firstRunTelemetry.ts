/**
 * 首启埋点（v3.44）——安装维度，只记「走到哪一步、花了多久」。
 *
 * 三条硬约束：
 * 1. 不收内容：不记问题、不记文档名、不记 Key；
 * 2. 不阻塞：所有上报 fire-and-forget，网络失败静默丢弃；
 * 3. 可关闭：store 化后由「匿名使用统计」开关控制（默认开，关闭后只写本地）。
 */
import { reportFirstRunEvents, type FirstRunEventPayload } from '@/api/firstRun'

const INSTALL_KEY = 'oem_install_id_v1'
const FLUSH_DELAY_MS = 1500
const MAX_BATCH = 20

let queue: FirstRunEventPayload[] = []
let flushTimer: ReturnType<typeof setTimeout> | null = null

export function getInstallId(): string {
  try {
    let id = localStorage.getItem(INSTALL_KEY)
    if (!id) {
      id = crypto.randomUUID()
      localStorage.setItem(INSTALL_KEY, id)
    }
    return id
  } catch {
    return 'unknown-install'
  }
}

async function flush(): Promise<void> {
  flushTimer = null
  if (queue.length === 0) return
  const batch = queue.slice(0, MAX_BATCH)
  queue = queue.slice(MAX_BATCH)
  try {
    await reportFirstRunEvents(batch)
  } catch {
    // 埋点失败不影响任何功能；丢弃这一批，不重试（重试只会在断网时堆积）。
  }
  if (queue.length > 0) scheduleFlush()
}

function scheduleFlush(): void {
  if (flushTimer) return
  flushTimer = setTimeout(() => {
    void flush()
  }, FLUSH_DELAY_MS)
}

/** 记录一条首启事件；允许在没有租户/未登录时调用（后端只存 tenant_id=0）。 */
export function trackFirstRun(event: string, step?: string, detail?: string): void {
  try {
    queue.push({
      install_id: getInstallId(),
      event,
      step: step ?? '',
      detail: detail ?? '',
      occurred_at: new Date().toISOString(),
    })
    if (queue.length >= MAX_BATCH) {
      void flush()
      return
    }
    scheduleFlush()
  } catch {
    // ignore
  }
}