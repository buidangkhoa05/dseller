import { AxeBuilder } from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { languages } from "../src/i18n/languages";
import { pages } from "./pages";
import { computer, menuButton, phone, storeLanguage, unknownAddress } from "./shell";

// WCAG 2.1 levels A and AA.
const wcagTags = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"];

for (const language of languages) {
  for (const address of [...Object.values(pages), unknownAddress]) {
    test(`${address} has no accessibility violation on a computer, ${language}`, async ({
      page,
      context,
    }) => {
      await storeLanguage(context, language);
      await page.setViewportSize(computer);
      await page.goto(address);

      await expectNoViolations(page);
    });

    test(`${address} has no accessibility violation on a phone, ${language}`, async ({
      page,
      context,
    }) => {
      await storeLanguage(context, language);
      await page.setViewportSize(phone);
      await page.goto(address);
      await expectNoViolations(page);

      await menuButton(page).click();
      await expect(page.getByRole("navigation")).toBeVisible();
      await expectNoViolations(page);
    });
  }
}

async function expectNoViolations(page: Page) {
  const { violations } = await new AxeBuilder({ page }).withTags(wcagTags).analyze();

  expect(violations).toEqual([]);
}
