import { defineConfig, devices } from "@playwright/test";
import { appPort, failingAppPort, realApiPort, replaceableApiPort } from "./e2e/ports";

export default defineConfig({
  testDir: "e2e",
  forbidOnly: Boolean(process.env.CI),
  reporter: "list",
  use: { baseURL: `http://localhost:${appPort}` },
  projects: [{ name: "chromium", use: devices["Desktop Chrome"] }],
  globalSetup: "./e2e/start-api.ts",
  // Started one after the other, so the second one finds the build of the first one.
  webServer: [
    webApp({ command: "pnpm build && pnpm start", port: appPort, apiPort: realApiPort }),
    webApp({ command: "pnpm start", port: failingAppPort, apiPort: replaceableApiPort }),
  ],
});

type WebApp = { command: string; port: number; apiPort: number };

function webApp({ command, port, apiPort }: WebApp) {
  return {
    command: `${command} --hostname localhost --port ${port}`,
    env: { API_URL: `http://127.0.0.1:${apiPort}` },
    // Not `url`: that overlooks another program that answers 404 or 500.
    port,
    reuseExistingServer: false,
    stdout: "pipe" as const, // shows which file broke the build
    timeout: 120_000, // includes the build
  };
}
