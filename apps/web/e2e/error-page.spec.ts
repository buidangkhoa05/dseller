import { expect, test, type Page } from "@playwright/test";
import { breakMessages, isPrefetch } from "./broken-messages";
import { menuLink, storeLanguage } from "./shell";

const vietnamese = {
  language: "vi",
  title: "Trang này đang gặp lỗi",
  explanation: "Bạn không làm gì sai. Vui lòng thử lại, hoặc quay lại sau ít phút.",
  tryAgain: "Thử lại",
  available: "DSeller đang hoạt động bình thường.",
};
const english = {
  language: "en",
  title: "This page has a problem",
  explanation: "You did nothing wrong. Please try again, or come back in a few minutes.",
  tryAgain: "Try again",
  available: "DSeller is available.",
};

test.use({ colorScheme: "dark" });

for (const expected of [vietnamese, english]) {
  test(`a failing page keeps the layout and recovers, ${expected.language}`, async ({
    page,
    context,
  }) => {
    await storeLanguage(context, expected.language);
    await breakMessages(page, "serviceStatus");

    await page.goto("/");

    await expectErrorPage(page, expected);
    await expect(page.getByRole("navigation")).toBeVisible();

    await pressTryAgain(page);
    await expect(page.getByRole("status")).toHaveText(expected.available);
  });

  test(`a failing layout shows a Vietnamese page and recovers, ${expected.language}`, async ({
    page,
    context,
  }) => {
    await storeLanguage(context, expected.language);
    await breakMessages(page, "shell");

    await page.goto("/");

    await expectErrorPage(page, vietnamese);
    await expect(page).toHaveTitle("Trang này đang gặp lỗi - DSeller");
    await expect(page.getByRole("navigation")).toHaveCount(0);

    await page.unroute("**"); // the reload asks for the document again
    await pressTryAgain(page);
    await expect(page.getByRole("status")).toHaveText(expected.available);
  });
}

test("the menu and the language switch still work on a failing page", async ({ page }) => {
  await breakMessages(page, "serviceStatus");
  await page.goto("/");
  await expectErrorPage(page, vietnamese);
  await expect(menuLink(page)).toBeVisible();

  await page.getByRole("button", { name: "EN", exact: true }).click();

  await expectErrorPage(page, english);
});

test("a page that fails again shows the error page again", async ({ page }) => {
  await breakMessages(page, "serviceStatus", { alsoData: true });
  await page.goto("/");
  await expectErrorPage(page, vietnamese);

  const newData = page.waitForResponse((response) => {
    const request = response.request();

    return "rsc" in request.headers() && !isPrefetch(request);
  });
  await pressTryAgain(page);
  await (await newData).finished();
  await expectErrorPage(page, vietnamese);

  await page.unroute("**");
  await pressTryAgain(page);
  await expect(page.getByRole("status")).toHaveText(vietnamese.available);
});

test("a layout that fails again shows the error page again", async ({ page }) => {
  await breakMessages(page, "shell");
  await page.goto("/");
  await expectErrorPage(page, vietnamese);

  const reloaded = page.waitForEvent("load");
  await pressTryAgain(page);
  await reloaded;

  await expectErrorPage(page, vietnamese);
});

/** The whole error page in this language, light on a dark computer theme, without details. */
async function expectErrorPage(page: Page, expected: typeof vietnamese) {
  await expect(page.getByRole("heading", { level: 1 })).toHaveText([expected.title]);
  await expect(page.getByRole("alert").filter({ hasText: expected.title })).toHaveText(
    expected.title + expected.explanation + expected.tryAgain,
  );
  await expect(page.locator("html")).toHaveAttribute("lang", expected.language);

  const body = page.locator("body");
  await expect(body).toHaveCSS("background-color", "rgb(247, 247, 252)");
  await expect(body).toHaveCSS("color", "rgb(23, 22, 58)");
  await expect(body).toHaveCSS("font-family", /Be Vietnam Pro/);
  await expect(body).not.toContainText(/undefined|TypeError/);
}

function pressTryAgain(page: Page) {
  return page.getByRole("main").getByRole("button").click();
}
