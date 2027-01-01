import { AxeBuilder } from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { computer, menu, menuButton, phone } from "./shell";

// WCAG 2.1 levels A and AA.
const wcagTags = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"];

for (const address of ["/", "/khong-co"]) {
  test(`${address} has no accessibility violation on a computer`, async ({ page }) => {
    await page.setViewportSize(computer);
    await page.goto(address);

    await expectNoViolations(page);
  });

  test(`${address} has no accessibility violation on a phone`, async ({ page }) => {
    await page.setViewportSize(phone);
    await page.goto(address);
    await expectNoViolations(page);

    await menuButton(page).click();
    await expect(menu(page)).toBeVisible();
    await expectNoViolations(page);
  });
}

async function expectNoViolations(page: Page) {
  const { violations } = await new AxeBuilder({ page }).withTags(wcagTags).analyze();

  expect(violations).toEqual([]);
}
