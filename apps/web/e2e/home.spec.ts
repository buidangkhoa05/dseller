import { expect, test } from "@playwright/test";

test("shows DSeller in Vietnamese", async ({ page }) => {
  await page.goto("/");

  await expect(page).toHaveTitle("DSeller");
  await expect(page.locator("html")).toHaveAttribute("lang", "vi");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("DSeller");
  await expect(
    page.getByText("Chuẩn bị sản phẩm một lần, đăng bán trên nhiều sàn.", { exact: true }),
  ).toBeVisible();
});

test("has no tab icon until DSeller has its own", async ({ page, request }) => {
  await page.goto("/");

  await expect(page.locator("link[rel~='icon']")).toHaveCount(0);
  expect((await request.get("/favicon.ico")).status()).toBe(404);
});
