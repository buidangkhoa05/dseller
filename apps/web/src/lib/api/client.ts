import type {
  ErrorDetail,
  ErrorResponse,
  GetReadinessData,
  GetReadinessResponse,
} from "@/lib/api/generated";
import type { ApiProblem } from "@/lib/api/problem";

const maxWaitMs = 10_000;

export type ApiResult<Data> = { ok: true; data: Data } | { ok: false; problem: ApiProblem };

/** Asks whether the backend works and reaches its database. */
export function getReadiness(): Promise<ApiResult<GetReadinessResponse>> {
  const path: GetReadinessData["url"] = "/readyz";

  return callApi(path, isReadiness);
}

/**
 * Gets a path of the API contract. Never throws: every failure becomes a problem. The generated
 * types are gone when the app runs, so `isExpected` checks the answer.
 */
async function callApi<Data>(
  path: string,
  isExpected: (body: unknown) => body is Data,
): Promise<ApiResult<Data>> {
  try {
    const response = await fetch(`/api${path}`, {
      cache: "no-store",
      signal: AbortSignal.timeout(maxWaitMs), // also ends reading the body
    });
    const body: unknown = await response.json();

    if (response.ok && isExpected(body)) return { ok: true, data: body };
    if (!response.ok && isErrorResponse(body)) {
      return { ok: false, problem: { kind: "refused", code: body.error.code } };
    }
  } catch {
    // No connection, no answer in time, or no JSON: the same as an unexpected answer.
  }

  return { ok: false, problem: { kind: "unreachable" } };
}

// The guards read the body as a generated type, so that a field renamed in the contract does not
// compile here.

function isReadiness(body: unknown): body is GetReadinessResponse {
  const readiness = body as Partial<GetReadinessResponse> | null;

  return readiness?.status === "ok";
}

function isErrorResponse(body: unknown): body is ErrorResponse {
  const error = (body as Partial<ErrorResponse> | null)?.error as Partial<ErrorDetail> | null;

  return typeof error?.code === "string" && typeof error.message === "string";
}
