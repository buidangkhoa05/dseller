import type { Page } from "@playwright/test";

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
