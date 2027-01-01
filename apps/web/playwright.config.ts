import { defineConfig, devices } from "@playwright/test";
import { appPort, realApiPort } from "./e2e/ports";

export default defineConfig({
  testDir: "e2e",
  forbidOnly: Boolean(process.env.CI),
  reporter: "list",
  use: { baseURL: `http://localhost:${appPort}` },
  projects: [{ name: "chromium", use: devices["Desktop Chrome"] }],
  globalSetup: "./e2e/start-api.ts",
  webServer: {
    command: `pnpm build && pnpm start --hostname localhost --port ${appPort}`,
    env: { API_URL: `http://127.0.0.1:${realApiPort}` },
    // Not `url`: that overlooks another program that answers 404 or 500.
    port: appPort,
    reuseExistingServer: false,
    stdout: "pipe", // shows which file broke the build
    timeout: 120_000, // includes the build
  },
});
