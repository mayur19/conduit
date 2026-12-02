// Thin client for the Conduit HTTP API (docs/SPEC.md §10).

export interface Diagnostic {
  code: string;
  phase: string;
  line: number;
  col: number;
  message: string;
}

export interface CheckResponse {
  ok: boolean;
  diagnostics: Diagnostic[];
  blocked?: { task: string; message: string };
  elapsedMs: number;
}

export interface RunSummary {
  id: string;
  flow: string;
  startedAt: string;
  messages: number;
  ratePerSec: number;
  peakRssBytes: number;
  state: "running" | "done" | "failed";
}

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string, public task?: string) {
    super(message);
  }
}

async function parse<T>(resp: Response): Promise<T> {
  const body = await resp.json();
  if (!resp.ok) {
    const e = body?.error ?? {};
    throw new ApiError(resp.status, e.code ?? "HTTP", e.message ?? resp.statusText, e.task);
  }
  return body as T;
}

export async function check(source: string, signal?: AbortSignal): Promise<CheckResponse> {
  const resp = await fetch("/api/check", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ source }),
    signal,
  });
  return parse<CheckResponse>(resp);
}

export async function listRuns(): Promise<RunSummary[]> {
  return parse<RunSummary[]>(await fetch("/api/runs"));
}
