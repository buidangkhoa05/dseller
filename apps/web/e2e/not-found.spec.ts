import { expect, test } from "@playwright/test";
import { languages } from "../src/i18n/languages";
import { menu, menuLink, sidewaysScroll, storeLanguage, unknownAddress } from "./shell";

test.beforeEach(async ({ page }) => {
  const response = await page.goto(unknownAddress);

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

for (const language of languages) {
  test(`does not scroll sideways, ${language}`, async ({ page, context }) => {
    await storeLanguage(context, language);
    await page.reload();
    await expect(page.locator("html")).toHaveAttribute("lang", language);

    for (const width of [320, 375, 768, 1280]) {
      await page.setViewportSize({ width, height: 700 });

      expect(await sidewaysScroll(page), `${width} px`).toBe(0);
    }
  });
}
