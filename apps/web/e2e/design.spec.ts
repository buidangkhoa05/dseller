import { expect, test, type Page } from "@playwright/test";

const accentedText = "Sữa rửa mặt dịu nhẹ, giá tốt nhất ở đây";

test("uses the DSeller primary colour and text size", async ({ page }) => {
  await page.goto("/");

  expect(await resolvedColour(page, "--color-primary")).toBe("rgb(79, 70, 229)");
  await expect(page.locator("body")).toHaveCSS("font-size", "14px");
});

test("keeps the light colours when the computer uses a dark theme", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "dark" });
  await page.goto("/");

  await expect(page.locator("body")).toHaveCSS("background-color", "rgb(247, 247, 252)");
  await expect(page.locator("body")).toHaveCSS("color", "rgb(23, 22, 58)");
});

for (const { weight, family } of [
  { weight: 400, family: "Be Vietnam Pro" },
  { weight: 600, family: "Be Vietnam Pro SemiBold" },
]) {
  test(`draws accented text and the dong sign in our font, weight ${weight}`, async ({ page }) => {
    await page.goto("/");

    const fonts = await fontsUsedFor(page, `${accentedText} 1.000 ₫`, weight);

    expect(fonts.map((font) => [font.familyName, font.isCustomFont])).toEqual([[family, true]]);
  });
}

test("asks no other server for anything", async ({ page, baseURL }) => {
  const origins = new Set<string>();
  page.on("request", (request) => origins.add(new URL(request.url()).origin));

  await page.goto("/", { waitUntil: "networkidle" });

  expect([...origins]).toEqual([baseURL]);
});

function resolvedColour(page: Page, token: string) {
  return page.evaluate((name) => {
    const sample = document.createElement("span");
    sample.style.color = `var(${name})`;
    document.body.append(sample);

    return getComputedStyle(sample).color;
  }, token);
}

/** Adds the text to the page and asks Chromium which fonts it really drew it with. */
async function fontsUsedFor(page: Page, text: string, weight: number) {
  await page.getByRole("main").evaluate(
    async (main, sample) => {
      const paragraph = document.createElement("p");
      paragraph.id = "font-sample";
      paragraph.textContent = sample.text;
      paragraph.style.fontWeight = String(sample.weight);
      main.append(paragraph);

      paragraph.getBoundingClientRect(); // starts the font download
      await document.fonts.ready;
    },
    { text, weight },
  );

  const session = await page.context().newCDPSession(page);
  await session.send("DOM.enable");
  await session.send("CSS.enable");
  const { root } = await session.send("DOM.getDocument");
  const { nodeId } = await session.send("DOM.querySelector", {
    nodeId: root.nodeId,
    selector: "#font-sample",
  });

  return (await session.send("CSS.getPlatformFontsForNode", { nodeId })).fonts;
}
