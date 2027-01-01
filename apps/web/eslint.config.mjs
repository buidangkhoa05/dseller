import { defineConfig, globalIgnores } from "eslint/config";
import nextVitals from "eslint-config-next/core-web-vitals";
import nextTs from "eslint-config-next/typescript";
import { noInterfaceText, scriptExtensions } from "./checks/no-interface-text.mjs";

const eslintConfig = defineConfig([
  ...nextVitals,
  ...nextTs,
  {
    files: [`src/**/*.{${scriptExtensions.join(",")}}`],
    ignores: ["**/*.test.*"],
    plugins: { dseller: { rules: { "no-interface-text": noInterfaceText } } },
    rules: { "dseller/no-interface-text": "error" },
  },
  // Override default ignores of eslint-config-next.
  globalIgnores([
    // Default ignores of eslint-config-next:
    ".next/**",
    "out/**",
    "build/**",
    "next-env.d.ts",
    "coverage/**",
    "test-results/**",
    "playwright-report/**",
    // Generated from the API contract:
    "src/lib/api/generated/**",
  ]),
]);

export default eslintConfig;
