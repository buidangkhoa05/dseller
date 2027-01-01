import { createServer, type ServerResponse } from "node:http";
import { replaceableApiPort } from "./ports";

export type Answer = (response: ServerResponse) => void;

export const ready = json(200, { status: "ok" });
export const databaseStopped = json(503, {
  error: { code: "unavailable", message: "Only for developers" },
});

/** Answers every request in the way that the test chose last. Without it, nobody answers. */
export async function startReplaceableApi(firstAnswer: Answer) {
  let answer = firstAnswer;
  let requests = 0;
  const server = createServer((_, response) => {
    requests++;
    answer(response);
  });
  await new Promise<void>((resolve, reject) => {
    server.once("error", reject);
    server.listen(replaceableApiPort, "127.0.0.1", resolve);
  });

  return {
    requestCount: () => requests,
    answerWith(next: Answer) {
      answer = next;
    },
    /** Also ends requests without an answer, which would keep the port. */
    async stop() {
      const isClosed = new Promise((resolve) => server.close(resolve));
      server.closeAllConnections();
      await isClosed;
    },
  };
}

export type ReplaceableApi = Awaited<ReturnType<typeof startReplaceableApi>>;

export function json(status: number, body: unknown): Answer {
  return text(status, "application/json", JSON.stringify(body));
}

export function text(status: number, type: string, body: string): Answer {
  return (response) => response.writeHead(status, { "content-type": type }).end(body);
}

export const noAnswer: Answer = () => {};

export const endlessBody: Answer = (response) => {
  response.writeHead(200, { "content-type": "application/json" });
  response.write('{"status":');
};

export const cutOffBody: Answer = (response) => {
  // Promises more than it sends.
  response.writeHead(200, { "content-type": "application/json", "content-length": "100" });
  response.write('{"status":"ok"}', () => response.destroy());
};
