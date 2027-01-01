import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { getReadiness } from "@/lib/api/client";

const fetchMock = vi.fn<typeof fetch>();
const unreachable = { ok: false, problem: { kind: "unreachable" } };

beforeEach(() => {
  fetchMock.mockReset();
  vi.stubGlobal("fetch", fetchMock);
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

test("gives the data of an answer that matches the contract", async () => {
  answerWith(200, '{"status":"ok"}');

  expect(await getReadiness()).toEqual({ ok: true, data: { status: "ok" } });
  expect(fetchMock).toHaveBeenCalledExactlyOnceWith(
    "/api/readyz",
    expect.objectContaining({ cache: "no-store" }),
  );
});

test.each([
  [503, "unavailable"],
  [500, "internal"],
  [404, "toString"],
  [400, ""],
])("gives the code of an error with status %i and the code '%s'", async (status, code) => {
  answerWith(status, JSON.stringify({ error: { code, message: "For people" } }));

  expect(await getReadiness()).toEqual({ ok: false, problem: { kind: "refused", code } });
});

test.each([
  ["a plain text", 500, "Internal Server Error"],
  ["HTML with status 200", 200, "<!DOCTYPE html><p>Hello</p>"],
  ["nothing", 200, ""],
  ["null", 200, "null"],
  ["null as an error", 500, "null"],
  ["another field", 200, '{"state":"ok"}'],
  ["another value", 200, '{"status":"no"}'],
  ["a cut-off answer", 200, '{"status":"o'],
  ["the error shape with status 200", 200, '{"error":{"code":"a","message":"b"}}'],
  ["the data with status 500", 500, '{"status":"ok"}'],
  ["an error that is null", 500, '{"error":null}'],
  ["an error that is a text", 500, '{"error":"a"}'],
  ["an error without a code", 500, '{"error":{"message":"b"}}'],
  ["an error without a message", 500, '{"error":{"code":"a"}}'],
  ["an error with a number as code", 500, '{"error":{"code":1,"message":"b"}}'],
])("counts %s as unreachable", async (_, status, body) => {
  answerWith(status, body);

  expect(await getReadiness()).toEqual(unreachable);
});

test("counts a missing connection as unreachable", async () => {
  fetchMock.mockRejectedValue(new TypeError("No connection"));

  expect(await getReadiness()).toEqual(unreachable);
});

test.each([
  ["an answer that never starts", answerNever],
  ["a body that never ends", answerWithEndlessBody],
])("gives up after 10 seconds on %s", async (_, answer) => {
  const timeout = new AbortController();
  const startTimeout = vi.spyOn(AbortSignal, "timeout").mockReturnValue(timeout.signal);
  fetchMock.mockImplementation(answer);

  const result = getReadiness();
  timeout.abort();

  expect(await result).toEqual(unreachable);
  expect(startTimeout).toHaveBeenCalledExactlyOnceWith(10_000);
});

function answerWith(status: number, body: string) {
  fetchMock.mockResolvedValue(new Response(body, { status }));
}

function answerNever(_: unknown, init?: RequestInit) {
  return new Promise<Response>((_resolve, reject) => {
    init?.signal?.addEventListener("abort", () => reject(new Error("Timed out")));
  });
}

async function answerWithEndlessBody(_: unknown, init?: RequestInit) {
  const body = new ReadableStream({
    start(controller) {
      controller.enqueue(new TextEncoder().encode('{"status":'));
      init?.signal?.addEventListener("abort", () => controller.error(new Error("Timed out")));
    },
  });

  return new Response(body);
}
