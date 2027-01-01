import { expect, type Page } from "@playwright/test";
import type { Language } from "../src/i18n/languages";
import { messagesFor, type Messages } from "../src/i18n/messages";
import { breakMessages } from "./broken-messages";
import { storeLanguage } from "./shell";

type PageState = {
  name: string;
  /** Makes the page come into this state when it opens. */
  prepare?: (page: Page) => Promise<unknown>;
  /** The text that shows that the page is in this state. */
  expectedText: (messages: Messages) => string;
  /**
   * The page for a failing layout: always in Vietnamese, and the description of the failed page,
   * which no seller sees, stays in the chosen language.
   */
  replacesLayout?: boolean;
};

/**
 * States that a page reaches only when something happens, such as an error. Add each new one here:
 * the browser tests then check its texts, its accessibility and its width on a small phone.
 */
export const pageStates: PageState[] = [
  {
    name: "checking",
    prepare: (page) => page.route("**/api/readyz", () => {}), // never answers
    expectedText: ({ serviceStatus }) => serviceStatus.checking,
  },
  {
    name: "available",
    expectedText: ({ serviceStatus }) => serviceStatus.available,
  },
  {
    name: "unavailable",
    prepare: (page) => refuseWith(page, "unavailable"),
    expectedText: ({ apiProblem }) => apiProblem.unavailable,
  },
  {
    name: "unreachable",
    prepare: (page) => page.route("**/api/readyz", (route) => route.abort()),
    expectedText: ({ apiProblem }) => apiProblem.unreachable,
  },
  {
    name: "general problem",
    prepare: (page) => refuseWith(page, "internal"),
    expectedText: ({ apiProblem }) => apiProblem.general,
  },
  {
    name: "error page",
    prepare: (page) => breakMessages(page, "serviceStatus"),
    expectedText: ({ errorPage }) => errorPage.title,
  },
  {
    name: "global error page",
    prepare: (page) => breakMessages(page, "shell"),
    expectedText: ({ errorPage }) => errorPage.title,
    replacesLayout: true,
  },
];

/** Opens the home page in this state and returns the messages that its texts come from. */
export async function openInState(page: Page, state: PageState, language: Language) {
  const messages = messagesFor(state.replacesLayout ? "vi" : language);

  await storeLanguage(page.context(), language);
  await state.prepare?.(page);
  await page.goto("/");
  await expect(page.getByText(state.expectedText(messages), { exact: true })).toBeVisible();

  return messages;
}

function refuseWith(page: Page, code: string) {
  return page.route("**/api/readyz", (route) =>
    route.fulfill({ status: 503, json: { error: { code, message: "Only for developers" } } }),
  );
}
