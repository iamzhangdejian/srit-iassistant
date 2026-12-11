import { get, post } from '../../utils/request';

/**
 * 首启埋点 API（v3.44）。
 *
 * 与 internal/handler/first_run_telemetry.go 对应。写入是 fire-and-forget：
 * 调用方不 await，失败也不影响任何业务流程。
 */

export interface FirstRunEventPayload {
  install_id: string;
  event: string;
  step?: string;
  detail?: string;
  occurred_at: string;
}

export async function reportFirstRunEvents(events: FirstRunEventPayload[]): Promise<void> {
  await post('/first-run/events', { events });
}

export interface FirstRunSummary {
  installs: number;
  wizard_started: number;
  wizard_finished: number;
  wizard_skipped: number;
  first_question_sent: number;
  median_seconds_to_first_question: number;
  p90_seconds_to_first_question: number;
  step_drops: Record<string, number>;
  recent: Array<{
    install_id: string;
    event: string;
    step: string;
    occurred_at: string;
  }>;
}

export async function getFirstRunSummary(): Promise<FirstRunSummary | null> {
  const res = await get<{ data: FirstRunSummary }>('/first-run/summary');
  return (res as any)?.data ?? null;
}