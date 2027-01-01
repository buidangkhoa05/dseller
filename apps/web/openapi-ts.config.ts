import { defineConfig } from "@hey-api/openapi-ts";

// Types only. Run with "pnpm contract:generate" from the repository root.
export default defineConfig({
  input: "../api/contract/openapi.yaml",
  output: "src/lib/api/generated",
  plugins: ["@hey-api/typescript"],
  logs: { file: false },
  interactive: false,
});
