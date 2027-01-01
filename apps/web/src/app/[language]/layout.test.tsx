import { renderToStaticMarkup } from "react-dom/server";
import { expect, test, vi } from "vitest";
import RootLayout, { generateMetadata, generateStaticParams } from "@/app/[language]/layout";

const { language } = vi.hoisted(() => ({ language: vi.fn<() => Promise<string>>() }));
vi.mock("next/root-params", () => ({ language }));
vi.mock("next/font/google", () => ({ Be_Vietnam_Pro: () => ({ variable: "our-font" }) }));

test("prepares every page in both languages", () => {
  expect(generateStaticParams()).toEqual([{ language: "vi" }, { language: "en" }]);
});

test.each([
  {
    chosen: "vi",
    description: "Chuẩn bị sản phẩm một lần, đăng bán trên nhiều sàn.",
    skipLink: "Chuyển đến nội dung",
  },
  {
    chosen: "en",
    description: "Prepare a product once, list it on several marketplaces.",
    skipLink: "Skip to content",
  },
])("declares the language $chosen and uses it around the page", async (expected) => {
  language.mockResolvedValue(expected.chosen);

  const html = renderToStaticMarkup(
    await RootLayout({
      children: <p>Nội dung</p>,
      params: Promise.resolve({ language: expected.chosen }),
    }),
  );

  expect(html).toContain(`<html lang="${expected.chosen}" class="our-font">`);
  expect(html).toContain(expected.skipLink);
  expect(html).toContain("<p>Nội dung</p>");
  expect(await generateMetadata()).toEqual({
    title: "DSeller",
    description: expected.description,
  });
});
