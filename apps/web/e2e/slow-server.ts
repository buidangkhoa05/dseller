import { createServer, request } from "node:http";
import type { AddressInfo } from "node:net";

/**
 * Starts a server that passes everything on to the app, but `POST /language` only after the delay.
 * Not `page.route()`: that holds a request inside the browser, which cancels it with the page.
 */
export async function startSlowServer(appAddress: string, delayMs: number) {
  const server = createServer((incoming, answer) => {
    const passOn = () => {
      const { method, headers } = incoming;
      const forwarded = request(new URL(incoming.url ?? "/", appAddress), { method, headers });
      forwarded.on("response", (response) => {
        answer.writeHead(response.statusCode ?? 502, response.headers);
        response.pipe(answer);
      });
      forwarded.on("error", () => answer.destroy());
      incoming.pipe(forwarded);
    };

    setTimeout(passOn, incoming.method === "POST" ? delayMs : 0);
  });
  await new Promise<void>((resolve) => server.listen(0, "localhost", resolve));

  return {
    address: `http://localhost:${(server.address() as AddressInfo).port}`,
    stop() {
      server.close();
      server.closeAllConnections();
    },
  };
}
