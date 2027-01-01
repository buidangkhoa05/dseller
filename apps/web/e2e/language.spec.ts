import { expect, test, type APIResponse } from "@playwright/test";
import { storeLanguage } from "./shell";

const vietnamese = {
  language: "vi",
  description: "Chuẩn bị sản phẩm một lần, đăng bán trên nhiều sàn.",
  skipLink: "Chuyển đến nội dung",
  menuName: "Menu chính",
  menuEntry: "Trang chủ",
  notFoundTitle: "Không tìm thấy trang",
  notFoundText: "Địa chỉ này không đúng hoặc trang không còn nữa.",
};
const english = {
  language: "en",
  description: "Prepare a product once, list it on several marketplaces.",
  skipLink: "Skip to content",
  menuName: "Main menu",
  menuEntry: "Home",
  notFoundTitle: "Page not found",
  notFoundText: "This address is wrong, or the page no longer exists.",
};

test.describe("in the first HTML, without running scripts", () => {
  test.use({ javaScriptEnabled: false, locale: "en-US" });

  for (const { stored, expected } of [
    { stored: undefined, expected: vietnamese },
    { stored: "vi", expected: vietnamese },
    { stored: "en", expected: english },
  ]) {
    for (const { address, status, title, text } of [
      { address: "/", status: 200, title: "DSeller", text: expected.description },
      {
        address: "/khong-co",
        status: 404,
        title: `${expected.notFoundTitle} - DSeller`,
        text: expected.notFoundText,
      },
    ]) {
      test(`${address} is complete when "${stored}" is stored`, async ({ page, context }) => {
        if (stored) await storeLanguage(context, stored);

        const response = await page.goto(address);

        expect(response?.status()).toBe(status);
        await expect(page).toHaveTitle(title);
        await expect(page.locator("html")).toHaveAttribute("lang", expected.language);
        await expect(page.locator("meta[name='description']")).toHaveAttribute(
          "content",
          expected.description,
        );
        await expect(page.getByText(text, { exact: true })).toBeVisible();
        await expect(page.getByRole("link", { name: expected.skipLink })).toBeAttached();
        await expect(
          page
            .getByRole("navigation", { name: expected.menuName })
            .getByRole("link", { name: expected.menuEntry }),
        ).toBeVisible();
      });
    }
  }
});

test("stays Vietnamese after loading when the browser prefers English", async ({ browser }) => {
  const context = await browser.newContext({ locale: "en-US" });
  const page = await context.newPage();

  await page.goto("/", { waitUntil: "networkidle" });

  await expect(page.locator("html")).toHaveAttribute("lang", "vi");
  await expect(page.getByText(vietnamese.description, { exact: true })).toBeVisible();
  await context.close();
});

const damagedValues = {
  empty: "",
  capitals: "EN",
  quotes: '"en"',
  path: "../en",
  "a broken code": "%E0%A4%A",
  "a built-in name": "__proto__",
  "3000 characters": "x".repeat(3000),
};

for (const [name, value] of Object.entries(damagedValues)) {
  test(`shows Vietnamese for a damaged stored language: ${name}`, async ({ request }) => {
    const response = await request.get("/", { headers: { cookie: `dseller-language=${value}` } });

    expect(response.status()).toBe(200);
    expect(await languageOf(response)).toBe("vi");
  });
}

for (const address of [
  "/vi",
  "/en",
  "/EN",
  "/en/khong-co",
  "/a/b/c",
  "/language",
  "/favicon.ico",
  "/%E0%A4%A",
]) {
  test(`${address} is an unknown address`, async ({ request }) => {
    for (const { language, notFoundTitle } of [vietnamese, english]) {
      const response = await request.get(address, {
        headers: { cookie: `dseller-language=${language}` },
      });

      expect(response.status()).toBe(404);
      expect(await languageOf(response)).toBe(language);
      expect(await response.text()).toContain(`<title>${notFoundTitle} - DSeller</title>`);
    }
  });
}

test("no cache may keep a page", async ({ request }) => {
  for (const address of ["/", "/khong-co"]) {
    const cacheControl = (await request.get(address)).headers()["cache-control"];

    expect(cacheControl).toContain("private");
    expect(cacheControl).toContain("no-store");
  }
});

async function languageOf(response: APIResponse) {
  return /<html lang="(\w+)"/.exec(await response.text())?.[1];
}
