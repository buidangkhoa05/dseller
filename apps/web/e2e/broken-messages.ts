import type { Page, Request, Route } from "@playwright/test";
import type { Messages } from "../src/i18n/messages";

/**
 * Makes the page fail, without shipping one that fails on purpose: takes away a group of its
 * messages on the way to the browser. Without "serviceStatus" the home page fails, and without
 * "shell" the layout.
 *
 * Normally only the document is changed, so "try again" gets correct data. With `alsoData`, the
 * cause stays. `page.unroute("**")` ends it.
 */
export async function breakMessages(
  page: Page,
  group: keyof Messages,
  { alsoData = false } = {},
) {
  await page.route("**", async (route) => {
    const request = route.request();
    const isDocument = request.resourceType() === "document";
    const isData = "rsc" in request.headers();

    if (isDocument || (alsoData && isData)) await renameGroup(route, group);
    else await route.fallback();
  });
}

/** Next.js also loads parts of linked pages early, and not each part has the messages. */
export function isPrefetch(request: Request) {
  return "next-router-prefetch" in request.headers();
}

async function renameGroup(route: Route, group: string) {
  const request = route.request();
  const response = await route.fetch();
  const text = await response.text();
  // The quotes are escaped in a document, and not in the data.
  const changed = text.replaceAll(new RegExp(`(\\\\?")${group}(\\\\?":)`, "g"), "$1broken$2");
  if (changed === text && !isPrefetch(request)) {
    throw new Error(`No message group "${group}" in ${request.url()}`);
  }

  await route.fulfill({ response, body: changed });
}
