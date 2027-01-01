/**
 * Every page of the app, with an address that opens it, such as
 * `"/san-pham/[id]": "/san-pham/5"`. The browser tests open each one, and `pnpm test` fails when a
 * page is missing here. Vitest reads this file too, so it must not import Playwright.
 */
export const pages: Record<string, string> = {
  "/": "/",
};
