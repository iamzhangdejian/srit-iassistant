import { get, post, put } from '../../utils/request';

/**
 * 知识库检索质量评测 API（v3.44）。
 *
 * 与后端 internal/handler/knowledge_eval.go 一一对应：questions 是整表替换，
 * run 是异步的（POST 返回 running 记录，前端轮询 GET /runs/:id）。
 */

export interface EvalQuestion {
  id?: string;
  question: string;
  gold_answer: string;
  gold_chunk_ids: string[];
  gold_knowledge_ids: string[];
  note: string;
}

export interface EvalRun {
  id: string;
  tenant_id: number;
  kb_id: string;
  status: 'running' | 'done' | 'failed';
  top_k: number;
  total: number;
  hits: number;
  mrr: number;
  error: string;
  started_at: string;
  finished_at: string | null;
}

export interface EvalItem {
  id: string;
  run_id: string;
  question_id: string;
  question: string;
  hit: number;
  rank: number;
  matched_chunk_id: string;
  matched_title: string;
  top_titles: string;
  error: string;
}

const base = (kbId: string) => `/knowledge-bases/${kbId}/eval`;

export async function listEvalQuestions(kbId: string): Promise<EvalQuestion[]> {
  const res = await get<{ data: EvalQuestion[] }>(`${base(kbId)}/questions`);
  return (res as any)?.data ?? [];
}

export async function replaceEvalQuestions(
  kbId: string,
  questions: Omit<EvalQuestion, 'id'>[],
): Promise<EvalQuestion[]> {
  const res = await put<{ data: EvalQuestion[] }>(`${base(kbId)}/questions`, { questions });
  return (res as any)?.data ?? [];
}

export async function startEvalRun(kbId: string, topK = 5): Promise<EvalRun> {
  const res = await post<{ data: EvalRun }>(`${base(kbId)}/runs`, { top_k: topK });
  return (res as any)?.data;
}

export async function listEvalRuns(kbId: string): Promise<EvalRun[]> {
  const res = await get<{ data: EvalRun[] }>(`${base(kbId)}/runs`);
  return (res as any)?.data ?? [];
}

export async function getEvalRun(
  kbId: string,
  runId: string,
): Promise<{ run: EvalRun; items: EvalItem[] }> {
  const res = await get<{ data: { run: EvalRun; items: EvalItem[] } }>(
    `${base(kbId)}/runs/${runId}`,
  );
  return (res as any)?.data;
}

export function evalRunExportUrl(kbId: string, runId: string): string {
  return `${base(kbId)}/runs/${runId}/export`;
}