import { expect, test, type BrowserContext, type Page } from "@playwright/test";
import { languageCookie } from "../src/i18n/languages";
import { computer } from "./shell";
import { startSlowServer } from "./slow-server";

test("switches by keyboard and tells which language is selected", async ({ page }) => {
  await page.goto("/");
  await expectSelected(page, "VI");

  await waitForScripts(page);
  await languageButton(page, "EN").focus();
  await page.keyboard.press("Enter");
  await expectSelected(page, "EN");

  await waitForScripts(page);
  await languageButton(page, "VI").focus();
  await page.keyboard.press("Space");
  await expectSelected(page, "VI");
});

test("is 44 px in size, at the right, and marks the selected language", async ({ page }) => {
  await page.setViewportSize(computer);
  await page.goto("/");

  const box = await languageButton(page, "EN").boundingBox();
  expect(box).toMatchObject({ width: 44, height: 44 });
  expect((box?.x ?? 0) + 44).toBe(computer.width - 16);

  await expect(languageButton(page, "VI")).toHaveCSS("background-color", "rgb(238, 242, 255)");
  await expect(languageButton(page, "VI")).toHaveCSS("font-weight", "600");
  await expect(languageButton(page, "EN")).toHaveCSS("font-weight", "400");
});

test("keeps the language after a reload, a link and reopening the browser", async ({
  page,
  context,
  browser,
}) => {
  await page.goto("/khong-co");
  await press(page, "EN");
  await expectSelected(page, "EN");
  await expect(page).toHaveURL("/khong-co");
  await expect(page).toHaveTitle("Page not found - DSeller");

  await page.reload();
  await expectSelected(page, "EN");

  await page.getByRole("link", { name: "Go to the home page" }).click();
  await expect(page).toHaveURL("/");
  await expectSelected(page, "EN");

  const savedCookies = (await context.cookies()).filter(({ expires }) => expires > 0);
  const storageState = { cookies: savedCookies, origins: [] };
  const reopened = await browser.newContext({ storageState });
  const newPage = await reopened.newPage();
  await newPage.goto("/");
  await expectSelected(newPage, "EN");
  await reopened.close();
});

test("shows the chosen language after Back and Forward", async ({ page }) => {
  await page.goto("/");
  await page.goto("/khong-co"); // loads the page completely
  await press(page, "EN");
  await expectSelected(page, "EN");

  await page.goBack();
  await expect(page).toHaveURL("/");
  await expectSelected(page, "EN");

  await page.goForward();
  await expect(page).toHaveTitle("Page not found - DSeller");

  await page.getByRole("link", { name: "Go to the home page" }).click();
  await expect(page).toHaveURL("/");
  await press(page, "VI");
  await expectSelected(page, "VI");

  await page.goBack();
  await expect(page).toHaveTitle("Không tìm thấy trang - DSeller");
  await expectSelected(page, "VI");
});

test("counts the last press, also in a tab that still shows the old language", async ({
  page,
  context,
}) => {
  await page.goto("/");
  await typeText(page);

  const secondTab = await context.newPage();
  await secondTab.goto("/");
  await press(secondTab, "EN");
  await expectSelected(secondTab, "EN");
  await expectUntouched(page, "VI");

  await press(page, "VI");
  await expect.poll(() => storedLanguage(context)).toBe("vi");
  await expectUntouched(page, "VI");

  await page.reload();
  await expectSelected(page, "VI");
});

test("ends in one language after quick presses", async ({ page, context }) => {
  await page.goto("/");
  await expectSelected(page, "VI");

  await waitForScripts(page);
  const reloaded = page.waitForEvent("load");
  await page.evaluate(() => {
    const [vietnamese, english] = document.querySelectorAll<HTMLElement>("[aria-pressed]");
    for (const button of [english, vietnamese, english]) button.click();
  });
  await reloaded;

  await expectSelected(page, "EN");
  expect(await storedLanguage(context)).toBe("en");
  await page.reload();
  await expectSelected(page, "EN");
});

test("leaves the page alone without a connection, and works when it is back", async ({
  page,
  context,
}) => {
  await page.goto("/");
  await typeText(page);

  await context.setOffline(true);
  const failed = page.waitForEvent("requestfailed", (request) =>
    request.url().includes("/language?"),
  );
  await press(page, "EN");
  await failed;
  await expectUntouched(page, "VI");

  await context.setOffline(false);
  await press(page, "EN");
  await expectSelected(page, "EN");
});

// Really waits: the unit tests replace both the clock and the timeout.
test("works again after 10 seconds without an answer", async ({ page }) => {
  let requests = 0;
  await page.route("**/language?*", async (route) => {
    requests++;
    if (requests > 1) await route.continue();
  });
  await page.goto("/");
  await typeText(page);

  await press(page, "EN");
  await page.waitForTimeout(9_000);
  await press(page, "EN");
  expect(requests).toBe(1);

  await page.waitForTimeout(1_200);
  expect(requests).toBe(1);
  await expectUntouched(page, "VI");

  await press(page, "EN");
  await expectSelected(page, "EN");
  expect(requests).toBe(2);
});

test("stores the choice when the seller leaves the page before the answer", async ({
  page,
  context,
  baseURL,
}) => {
  const server = await startSlowServer(baseURL ?? "", 3_000);

  try {
    await page.goto(`${server.address}/khong-co`);
    await press(page, "EN");
    await page.getByRole("link", { name: "Về trang chủ" }).click();
    await expect(page).toHaveURL(`${server.address}/`);
    expect(await storedLanguage(context)).toBeUndefined(); // the answer is still missing

    await expect.poll(() => storedLanguage(context)).toBe("en");
    await page.reload();
    await expectSelected(page, "EN");
  } finally {
    server.stop();
  }
});

function languageButton(page: Page, name: "VI" | "EN") {
  return page.getByRole("button", { name, exact: true });
}

async function press(page: Page, name: "VI" | "EN") {
  await waitForScripts(page);
  await languageButton(page, name).click();
}

/** A press before React has taken over does nothing, and the first HTML looks the same. */
async function waitForScripts(page: Page) {
  await page.waitForFunction(() => {
    const button = document.querySelector("[aria-pressed]");

    // Internal to React, so an update of React may need another sign here.
    return button && Object.keys(button).some((key) => key.startsWith("__reactProps"));
  });
}

/** The whole page is in this language, and exactly this button is selected. */
async function expectSelected(page: Page, name: "VI" | "EN") {
  await expect(page.locator("html")).toHaveAttribute("lang", name.toLowerCase());
  await expect(page.locator("[aria-pressed='true']")).toHaveText([name]);
  await expect(page.locator("[aria-pressed='false']")).toHaveCount(1);
  await expect(
    page.getByRole("group", { name: name === "VI" ? "Ngôn ngữ" : "Language", exact: true }),
  ).toBeVisible();
}

/** No page has a form yet, so the test adds a field. A reload would remove it. */
async function typeText(page: Page) {
  await page.getByRole("main").evaluate((main) => {
    const field = document.createElement("input");
    field.id = "typed-text";
    main.append(field);
  });
  await page.locator("#typed-text").fill("Sữa rửa mặt");
}

async function expectUntouched(page: Page, name: "VI" | "EN") {
  await expectSelected(page, name);
  await expect(page.locator("#typed-text")).toHaveValue("Sữa rửa mặt");
}

async function storedLanguage(context: BrowserContext) {
  const cookies = await context.cookies();

  return cookies.find(({ name }) => name === languageCookie)?.value;
}
