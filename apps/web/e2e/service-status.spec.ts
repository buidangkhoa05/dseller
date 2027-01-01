import { expect, test, type Page } from "@playwright/test";
import { failingAppPort } from "./ports";
import {
  cutOffBody,
  databaseStopped,
  endlessBody,
  json,
  noAnswer,
  ready,
  startReplaceableApi,
  text,
  type Answer,
  type ReplaceableApi,
} from "./replaceable-api";

// Failures of the API, through the real forwarding. The tests here share one port for their API, so
// they run one after another. With `--repeat-each` they do not: then add `--workers=1`.

const checking = "Đang kiểm tra kết nối…";
const available = "DSeller đang hoạt động bình thường.";
const unavailable = "DSeller tạm thời gián đoạn. Vui lòng thử lại sau ít phút.";
const unreachable =
  "Không kết nối được với DSeller. Vui lòng kiểm tra mạng, hoặc thử lại sau ít phút.";
const general = "Đã có lỗi xảy ra. Vui lòng thử lại.";

let api: ReplaceableApi | undefined;

test.use({ baseURL: `http://localhost:${failingAppPort}` });

test.afterEach(async () => {
  await api?.stop();
  api = undefined;
});

test("finds the API again with 'try again', without a reload", async ({ page }) => {
  await page.goto("/");
  await expectStatus(page, unreachable);
  await page.evaluate(() => document.body.setAttribute("data-same-page", ""));

  api = await startReplaceableApi(ready);
  await tryAgain(page).click();
  await expectStatus(page, available);

  await expect(tryAgain(page)).toHaveCount(0);
  await expect(page.locator("[data-same-page]")).toHaveCount(1);
});

test("tells a stopped database apart from a stopped API", async ({ page }) => {
  api = await startReplaceableApi(databaseStopped);
  await page.goto("/");
  await expectStatus(page, unavailable);

  await api.stop();
  await tryAgain(page).click();
  await expectStatus(page, unreachable);
});

const answers: Record<string, { answer: Answer; expected: string }> = {
  "500 in the error shape": { answer: errorWith("internal"), expected: general },
  "a code like a built-in name": { answer: errorWith("toString"), expected: general },
  "an empty code": { answer: errorWith(""), expected: general },
  "a plain-text 500": { answer: text(500, "text/plain", "Oops"), expected: unreachable },
  "HTML with status 200": { answer: text(200, "text/html", "<p>Hi</p>"), expected: unreachable },
  "an empty body": { answer: text(200, "application/json", ""), expected: unreachable },
  null: { answer: json(200, null), expected: unreachable },
  "another field": { answer: json(200, { state: "ok" }), expected: unreachable },
  "another value": { answer: json(200, { status: "no" }), expected: unreachable },
  "the error shape with status 200": {
    answer: json(200, { error: { code: "unavailable", message: "Only for developers" } }),
    expected: unreachable,
  },
  "an error without a code": {
    answer: json(503, { error: { message: "Only for developers" } }),
    expected: unreachable,
  },
  "an error without a message": {
    answer: json(503, { error: { code: "unavailable" } }),
    expected: unreachable,
  },
  "an answer that is cut off": { answer: cutOffBody, expected: unreachable },
};

for (const [name, { answer, expected }] of Object.entries(answers)) {
  test(`explains ${name} without technical details`, async ({ page }) => {
    api = await startReplaceableApi(answer);

    await page.goto("/");

    await expectStatus(page, expected);
    await expect(page.locator("body")).not.toContainText("Only for developers");
  });
}

test("gives up after 10 seconds without an answer, or with a body that never ends", async ({
  page,
  context,
}) => {
  const pageWithEndlessBody = await context.newPage();

  api = await startReplaceableApi(noAnswer);
  const firstRequest = await openAndWaitForRequest(page);
  await expect.poll(() => api?.requestCount()).toBe(1);
  api.answerWith(endlessBody);
  const secondRequest = await openAndWaitForRequest(pageWithEndlessBody);

  for (const [opened, requestedAt] of [
    [page, firstRequest],
    [pageWithEndlessBody, secondRequest],
  ] as const) {
    await opened.waitForTimeout(requestedAt + 9_000 - Date.now());
    expect(await status(opened).textContent()).toBe(checking);
  }
  await Promise.all([
    expectStatus(page, unreachable, { before: firstRequest + 12_000 }),
    expectStatus(pageWithEndlessBody, unreachable, { before: secondRequest + 12_000 }),
  ]);
});

test("sends one request for a double click, and shows for 1 second that it checks", async ({
  page,
}) => {
  api = await startReplaceableApi(databaseStopped);
  await page.goto("/");
  await expectStatus(page, unavailable);

  const pressedAt = Date.now();
  await tryAgain(page).dblclick();
  await expectStatus(page, checking);
  await expect(tryAgain(page)).toHaveAttribute("aria-disabled", "true");
  await expectStatus(page, unavailable);

  expect(Date.now() - pressedAt).toBeGreaterThanOrEqual(1_000);
  expect(api.requestCount()).toBe(2);
});

test("keeps the focus for a seller who uses the keyboard", async ({ page }) => {
  api = await startReplaceableApi(databaseStopped);
  await page.goto("/");
  await tryAgain(page).focus();

  await page.keyboard.press("Enter");
  await expectStatus(page, checking);
  await expect(tryAgain(page)).toBeFocused();
  await expectStatus(page, unavailable);
  await expect(tryAgain(page)).toBeFocused();

  api.answerWith(ready);
  await page.keyboard.press("Enter");
  await expectStatus(page, available);
  await expect(status(page)).toBeFocused();
});

test("works again when the browser's own connection is back", async ({ page, context }) => {
  api = await startReplaceableApi(databaseStopped);
  await page.goto("/");
  await expectStatus(page, unavailable);
  api.answerWith(ready);

  await context.setOffline(true);
  await tryAgain(page).click();
  await expectStatus(page, unreachable);

  await context.setOffline(false);
  await tryAgain(page).click();
  await expectStatus(page, available);
});

test("checks again in the new language when the seller switches while checking", async ({
  page,
}) => {
  const shownTexts: string[] = [];
  await page.exposeFunction("reportStatus", (shown: string) => shownTexts.push(shown));
  await page.addInitScript(reportEveryStatus);
  api = await startReplaceableApi(noAnswer);
  await openAndWaitForRequest(page);
  await expect.poll(() => api?.requestCount()).toBe(1);

  api.answerWith(ready);
  await page.getByRole("button", { name: "EN", exact: true }).click();
  await expectStatus(page, "DSeller is available.");

  expect(new Set(shownTexts)).toEqual(
    new Set([checking, "Checking the connection…", "DSeller is available."]),
  );
});

test("checks again after Back", async ({ page }) => {
  await page.goto("/");
  await expectStatus(page, unreachable);
  await page.goto("/khong-co");

  api = await startReplaceableApi(ready);
  await page.goBack();

  await expectStatus(page, available);
});

function errorWith(code: string) {
  return json(500, { error: { code, message: "Only for developers" } });
}

function status(page: Page) {
  return page.getByRole("status");
}

function tryAgain(page: Page) {
  return page.getByRole("button", { name: "Thử lại" });
}

async function expectStatus(page: Page, expected: string, { before = Date.now() + 5_000 } = {}) {
  await expect(status(page)).toHaveText(expected, { timeout: before - Date.now() });
}

/** Returns when the browser asked the API, because its time limit counts from there. */
async function openAndWaitForRequest(page: Page) {
  const request = page.waitForRequest("**/api/readyz");
  await page.goto("/");
  await request;

  return Date.now();
}

/** Runs in the browser, in every document. */
function reportEveryStatus() {
  const { reportStatus } = window as unknown as { reportStatus: (shown: string) => void };

  new MutationObserver(() => {
    const shown = document.querySelector("[role='status']")?.textContent;
    if (shown) reportStatus(shown);
  }).observe(document, { childList: true, characterData: true, subtree: true });
}
