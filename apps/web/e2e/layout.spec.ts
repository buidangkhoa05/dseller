import { expect, test, type Page } from "@playwright/test";
import { languages } from "../src/i18n/languages";
import { openInState, pageStates } from "./page-states";
import {
  computer,
  menu,
  menuButton,
  menuLink,
  phone,
  sidewaysScroll,
  storeLanguage,
} from "./shell";

for (const language of languages) {
  for (const width of [320, 375, 768, 1280]) {
    test(`does not scroll sideways at ${width} px, ${language}`, async ({ page, context }) => {
      await storeLanguage(context, language);
      await page.setViewportSize({ width, height: 700 });
      await page.goto("/");
      expect(await sidewaysScroll(page)).toBe(0);

      if (await menuButton(page).isVisible()) {
        await menuButton(page).click();
        await expect(page.getByRole("navigation")).toBeVisible();
        expect(await sidewaysScroll(page)).toBe(0);
      }

      await addToContent(page, { text: "x".repeat(400) });
      expect(await sidewaysScroll(page)).toBe(0);
    });
  }

  for (const state of pageStates) {
    test(`does not scroll sideways at 320 px in the state "${state.name}", ${language}`, async ({
      page,
    }) => {
      await page.setViewportSize({ width: 320, height: 700 });
      await openInState(page, state, language);

      expect(await sidewaysScroll(page)).toBe(0);
    });
  }

  for (const [device, viewport] of Object.entries({ phone, computer })) {
    test(`writes no error to the console on a ${device}, ${language}`, async ({ page, context }) => {
      await storeLanguage(context, language);
      const errors: string[] = [];
      page.on("console", (message) => {
        if (message.type() === "error") errors.push(message.text());
      });
      page.on("pageerror", (error) => errors.push(error.message));
      await page.setViewportSize(viewport);

      await page.goto("/", { waitUntil: "networkidle" });

      expect(errors).toEqual([]);
    });
  }
}

test.describe("on a computer", () => {
  test.use({ viewport: computer });

  test("shows the menu next to the content", async ({ page }) => {
    await page.goto("/");

    await expect(menu(page)).toBeVisible();
    await expect(menuButton(page)).toBeHidden();

    const menuBox = await menu(page).boundingBox();
    const contentBox = await page.getByRole("main").boundingBox();
    expect(menuBox?.width).toBe(232);
    expect(contentBox?.x).toBe(232);
    expect(contentBox?.y).toBe(menuBox?.y);
  });

  test("marks the current page, and links only to pages that exist", async ({ page, request }) => {
    await page.goto("/");

    const current = menu(page).locator("[aria-current='page']");
    await expect(current).toHaveText("Trang chủ");
    await expect(current).toHaveCSS("background-color", "rgb(238, 242, 255)");
    await expect(current).toHaveCSS("font-weight", "600");

    const links = await menu(page).getByRole("link").all();
    expect(links.length).toBeGreaterThan(0);
    for (const link of links) {
      const address = await link.getAttribute("href");
      expect((await request.get(address ?? "")).status(), `${address}`).toBe(200);
    }
  });

  test("skips to the content, every time, without the top bar covering it", async ({ page }) => {
    await page.goto("/");
    await addToContent(page, { height: 3000 });
    const skipLink = page.getByRole("link", { name: "Chuyển đến nội dung" });

    await page.keyboard.press("Tab");
    await expect(skipLink).toBeFocused();
    await expect(skipLink).toBeInViewport();

    for (let round = 1; round <= 2; round++) {
      await page.evaluate(() => window.scrollTo(0, 1500));
      await skipLink.focus();
      await page.keyboard.press("Enter");

      await expect(page.getByRole("main")).toBeFocused();
      await expect.poll(() => contentTop(page)).toBe(56);
      await expect(page.getByRole("banner")).toBeInViewport();
    }
  });

  test("shows a focus mark on every element", async ({ page }) => {
    await page.goto("/");

    expect(await tabThroughPage(page)).toEqual([
      "Chuyển đến nội dung",
      "DSeller",
      "VI",
      "EN",
      "Trang chủ",
    ]);
  });

  test("leaves focus on a followed menu link", async ({ page }) => {
    await page.goto("/");
    await menuLink(page).click();

    await expect(menuLink(page)).toBeFocused();
  });
});

test.describe("on a phone", () => {
  test.use({ viewport: phone });

  test.beforeEach(async ({ page }) => {
    await page.goto("/");
  });

  test("hides the menu until the button opens it", async ({ page }) => {
    await expect(menu(page)).toBeHidden();

    await menuButton(page).click();
    await expect(menu(page)).toBeVisible();
    await expect(menuButton(page)).toHaveAttribute("aria-expanded", "true");

    await menuButton(page).click();
    await expect(menu(page)).toBeHidden();
    await expect(menuButton(page)).toHaveAttribute("aria-expanded", "false");
  });

  test("shows a focus mark on every element, and skips the closed menu", async ({ page }) => {
    expect(await tabThroughPage(page)).toEqual([
      "Chuyển đến nội dung",
      "Menu",
      "DSeller",
      "VI",
      "EN",
    ]);

    await page.reload(); // starts at the top again
    await menuButton(page).click();
    await menuButton(page).blur();
    expect(await tabThroughPage(page)).toContain("Trang chủ");
  });

  for (const place of ["the menu link", "the button", "nothing"]) {
    test(`closes the menu with Escape when focus is on ${place}`, async ({ page }) => {
      await menuButton(page).click();
      if (place === "the menu link") await menuLink(page).focus();
      if (place === "nothing") await menuButton(page).blur();

      await page.keyboard.press("Escape");

      await expect(menu(page)).toBeHidden();
      await expect(menuButton(page)).toBeFocused();
    });
  }

  test("keeps the menu when the window becomes wide", async ({ page }) => {
    await menuButton(page).click();
    await page.setViewportSize(computer);

    await expect(menu(page)).toBeVisible();
    await expect(menuButton(page)).toBeHidden();

    await page.keyboard.press("Escape");
    await expect(menu(page)).toBeVisible();
  });

  for (const name of ["Trang chủ", "DSeller"]) {
    test(`closes the menu and goes to the content after following "${name}"`, async ({ page }) => {
      await menuButton(page).click();
      await page.getByRole("link", { name, exact: true }).click();

      await expect(menu(page)).toBeHidden();
      await expect(page.getByRole("main")).toBeFocused();
    });
  }

  test("keeps the menu open when a link is opened in a new tab", async ({ page, context }) => {
    await menuButton(page).click();

    const newTab = context.waitForEvent("page");
    await menuLink(page).click({ modifiers: ["ControlOrMeta"] });
    await newTab;

    await expect(menu(page)).toBeVisible();
  });
});

function contentTop(page: Page) {
  return page.getByRole("main").evaluate((main) => main.getBoundingClientRect().top);
}

function addToContent(page: Page, { text = "", height }: { text?: string; height?: number }) {
  return page.getByRole("main").evaluate(
    (main, sample) => {
      const block = document.createElement("div");
      block.textContent = sample.text;
      if (sample.height) block.style.height = `${sample.height}px`;
      main.append(block);
    },
    { text, height },
  );
}

/** Presses Tab until focus leaves the page, and returns the names of the focused elements. */
async function tabThroughPage(page: Page) {
  const names: string[] = [];

  for (;;) {
    await page.keyboard.press("Tab");
    const name = await page.evaluate(() => {
      const element = document.activeElement;
      return element === document.body
        ? null
        : (element?.getAttribute("aria-label") ?? element?.textContent);
    });
    if (!name || names.includes(name)) return names;

    await expectFocusMark(page);
    names.push(name);
  }
}

async function expectFocusMark(page: Page) {
  const focused = page.locator(":focus");

  await expect(focused).toHaveCSS("outline-style", "solid");
  await expect(focused).toHaveCSS("outline-width", "3px");
  await expect(focused).toHaveCSS("outline-color", "rgb(79, 70, 229)");
}
