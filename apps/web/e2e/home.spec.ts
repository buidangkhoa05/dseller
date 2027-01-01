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

test("keeps nothing from the Next.js starter page", async ({ page }) => {
  await page.goto("/");

  await expect(page.getByRole("main")).toBeVisible();
  await expect(page.locator("body")).not.toContainText(/next\.js|vercel|to get started/i, {
    useInnerText: true,
  });
  await expect(page.locator("a[href*='nextjs.org'], a[href*='vercel.com']")).toHaveCount(0);
  await expect(page.locator("img[src*='next.svg'], img[src*='vercel.svg']")).toHaveCount(0);
});

test("has no tab icon until DSeller has its own", async ({ page, request }) => {
  await page.goto("/");

  await expect(page.locator("link[rel~='icon']")).toHaveCount(0);
  expect((await request.get("/favicon.ico")).status()).toBe(404);
});
