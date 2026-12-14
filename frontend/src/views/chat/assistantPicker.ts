/**
 * 对话页「当前助手」的解析规则（v3.56）。
 *
 * 为什么单独抽一个纯函数：落库的 localStorage 值与接口返回的列表可能不同步——
 * 用户删了智能体、换了机器、或旧版本留下 builtin-quick-answer 这种已废弃的 ID。
 * 发消息时必须再兜一层，否则请求会带着一个不存在的 agent_id 打到后端，
 * 表现为「选中的智能体回答不了，也没有任何提示」。
 */

/** 只认本次会话里真实加载到的 ID，其余一律回落到默认助手。 */
export function resolveAssistantId(
  picked: string | null | undefined,
  knownIds: Iterable<string>,
  fallbackId: string,
): string {
  if (!picked) return fallbackId
  for (const id of knownIds) {
    if (id === picked) return picked
  }
  return fallbackId
}

/** 下拉里要不要显示「我的智能体」分组：有自建智能体才显示，避免空分组。 */
export function hasMineAgents(agents: Array<{ id: string }> | null | undefined): boolean {
  return Array.isArray(agents) && agents.length > 0
}