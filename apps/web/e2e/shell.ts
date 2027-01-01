import type { BrowserContext, Page } from "@playwright/test";
import { languageCookie } from "../src/i18n/languages";

export const phone = { width: 375, height: 700 };
/** Opens the not-found page, which is not in `pages.ts` because it has no page file. */
export const unknownAddress = "/khong-co";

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

/** How far the page can scroll sideways, in pixels. */
export function sidewaysScroll(page: Page) {
  return page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
}

/** Stores the value as if the seller had chosen a language before. */
export function storeLanguage(context: BrowserContext, value: string) {
  return context.addCookies([{ name: languageCookie, value, domain: "localhost", path: "/" }]);
}
