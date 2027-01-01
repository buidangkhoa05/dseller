import { defineConfig, devices } from "@playwright/test";

// Not 3000, so a running `pnpm dev` is left alone.
const port = 3100;

export default defineConfig({
  testDir: "e2e",
  forbidOnly: Boolean(process.env.CI),
  reporter: "list",
  use: { baseURL: `http://localhost:${port}` },
  projects: [{ name: "chromium", use: devices["Desktop Chrome"] }],
  webServer: {
    command: `pnpm build && pnpm start --hostname localhost --port ${port}`,
    // Not `url`: that overlooks another program that answers 404 or 500.
    port,
    reuseExistingServer: false,
    stdout: "pipe", // shows which file broke the build
    timeout: 120_000, // includes the build
  },
});
