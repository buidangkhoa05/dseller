import { expect, test } from "@playwright/test";
import { storeLanguage } from "./shell";

test("shows DSeller in Vietnamese", async ({ page }) => {
  await page.goto("/");

  await expect(page).toHaveTitle("DSeller");
  await expect(page.locator("html")).toHaveAttribute("lang", "vi");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("DSeller");
  await expect(
    page.getByText("Chuẩn bị sản phẩm một lần, đăng bán trên nhiều sàn.", { exact: true }),
  ).toBeVisible();
});

for (const { language, checking, available } of [
  {
    language: "vi",
    checking: "Đang kiểm tra kết nối…",
    available: "DSeller đang hoạt động bình thường.",
  },
  { language: "en", checking: "Checking the connection…", available: "DSeller is available." },
]) {
  test(`asks the real backend and says that DSeller is available, ${language}`, async ({
    page,
    context,
  }) => {
    await storeLanguage(context, language);

    const firstHtml = await (await page.goto("/"))?.text();

    expect(firstHtml).toMatch(new RegExp(`role="status"[^>]*>${checking}<`));
    await expect(page.getByRole("status")).toHaveText(available);
  });
}

test("has no tab icon until DSeller has its own", async ({ page, request }) => {
  await page.goto("/");

  await expect(page.locator("link[rel~='icon']")).toHaveCount(0);
  expect((await request.get("/favicon.ico")).status()).toBe(404);
});
