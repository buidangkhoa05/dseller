import { expect, test } from "@playwright/test";
import { menu, menuLink, phone } from "./shell";

test.beforeEach(async ({ page }) => {
  const response = await page.goto("/khong-co");

  expect(response?.status()).toBe(404);
});

test("explains an unknown address in Vietnamese, inside the layout", async ({ page }) => {
  await expect(page).toHaveTitle("Không tìm thấy trang - DSeller");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Không tìm thấy trang");
  await expect(
    page.getByText("Địa chỉ này không đúng hoặc trang không còn nữa.", { exact: true }),
  ).toBeVisible();

  await expect(menuLink(page)).toBeVisible();
  await expect(menu(page).locator("[aria-current]")).toHaveCount(0);
});

test("links to the home page", async ({ page }) => {
  await page.getByRole("link", { name: "Về trang chủ" }).click();

  await expect(page).toHaveURL("/");
  await expect(page).toHaveTitle("DSeller");
  await expect(menuLink(page)).toHaveAttribute("aria-current", "page");
});

test("keeps the light colours when the computer uses a dark theme", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "dark" });

  await expect(page.locator("body")).toHaveCSS("background-color", "rgb(247, 247, 252)");
  await expect(page.locator("body")).toHaveCSS("color", "rgb(23, 22, 58)");
});

test("does not scroll sideways on a phone", async ({ page }) => {
  await page.setViewportSize(phone);

  expect(
    await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
  ).toBe(0);
});
