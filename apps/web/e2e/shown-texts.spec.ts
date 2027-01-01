import { expect, test, type Page } from "@playwright/test";
import { languages } from "../src/i18n/languages";
import { messagesFor, type Messages } from "../src/i18n/messages";
import { openInState, pageStates } from "./page-states";
import { pages } from "./pages";
import { storeLanguage, unknownAddress } from "./shell";

const sameInEveryLanguage = ["DSeller", "VI", "EN"];

const shownAttributes = [
  "alt",
  "title",
  "placeholder",
  "aria-label",
  "aria-description",
  "aria-placeholder",
  "aria-roledescription",
  "aria-valuetext",
];

const openedPages = [
  ...Object.values(pages).map((address) => ({ address, status: 200 })),
  { address: unknownAddress, status: 404 },
];

for (const language of languages) {
  for (const { address, status } of openedPages) {
    test(`${address} shows only texts from ${language}.json`, async ({ page, context }) => {
      await storeLanguage(context, language);

      const response = await page.goto(address, { waitUntil: "networkidle" });
      expect(response?.status(), "a wrong address in pages.ts?").toBe(status);
      await expect(page).toHaveURL(address);

      const messages = messagesFor(language);
      const shownTexts = await findShownTexts(page);
      expect(shownTexts).toContain(messages.shell.skipToContent); // the search finds something

      expect(unknownTexts(shownTexts, messages)).toEqual([]);
    });
  }

  for (const state of pageStates) {
    test(`the state "${state.name}" shows only known texts, ${language}`, async ({ page }) => {
      const messages = await openInState(page, state, language);

      const shownTexts = await findShownTexts(page, { withDescription: !state.replacesLayout });
      expect(shownTexts).toContain(state.expectedText(messages)); // the search finds something

      expect(unknownTexts(shownTexts, messages)).toEqual([]);
    });
  }
}

function unknownTexts(shownTexts: string[], messages: Messages): string[] {
  const knownTexts = new Set([...listTexts(messages), ...sameInEveryLanguage]);

  return shownTexts.filter((text) => !knownTexts.has(text));
}

type MessageGroup = { [key: string]: string | MessageGroup };

function listTexts(group: MessageGroup): string[] {
  return Object.values(group).flatMap((value) =>
    typeof value === "string" ? [value] : listTexts(value),
  );
}

/** Every text that a reader or assistive technology can get, also from a closed menu. */
async function findShownTexts(page: Page, { withDescription = true } = {}) {
  const texts = await findTextsInBody(page);
  texts.push((await page.title()).replace(/ - DSeller$/, ""));
  if (withDescription) {
    const description = page.locator("meta[name='description']");
    texts.push((await description.getAttribute("content")) ?? "");
  }

  return texts.flatMap((text) => text.trim() || []);
}

function findTextsInBody(page: Page) {
  return page.evaluate((attributes) => {
    const texts: string[] = [];

    const textNodes = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    while (textNodes.nextNode()) {
      const { parentElement, textContent } = textNodes.currentNode;
      if (!parentElement?.closest("script, style")) texts.push(textContent ?? "");
    }

    for (const element of document.querySelectorAll("body *")) {
      for (const attribute of attributes) {
        texts.push(element.getAttribute(attribute) ?? "");
      }
    }

    return texts;
  }, shownAttributes);
}
