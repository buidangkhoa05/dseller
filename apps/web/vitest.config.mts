import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react()],
  resolve: { tsconfigPaths: true },
  test: {
    environment: "happy-dom",
    include: ["src/**/*.test.{ts,tsx}", "checks/**/*.test.ts"],
    setupFiles: ["vitest.setup.ts"],
    coverage: {
      // Counts files that no test imports, too.
      include: ["src/**/*.{ts,tsx}"],
      // SonarQube runs from the repository root, so paths must start there.
      reporter: ["text", ["lcovonly", { projectRoot: "../.." }]],
    },
  },
});
