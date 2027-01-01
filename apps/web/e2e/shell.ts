import type { BrowserContext, Page } from "@playwright/test";
import { languageCookie } from "../src/i18n/languages";

export const phone = { width: 375, height: 700 };
export const computer = { width: 1280, height: 700 };

export function menu(page: Page) {
  return page.getByRole("navigation", { name: "Menu chính" });
}

export function menuLink(page: Page) {
  return menu(page).getByRole("link", { name: "Trang chủ" });
}

export function menuButton(page: Page) {
  return page.getByRole("button", { name: "Menu" });
}

/** Stores the value as if the seller had chosen a language before. */
export function storeLanguage(context: BrowserContext, value: string) {
  return context.addCookies([{ name: languageCookie, value, domain: "localhost", path: "/" }]);
}
