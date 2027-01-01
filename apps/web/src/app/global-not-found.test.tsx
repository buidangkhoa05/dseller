import { renderToStaticMarkup } from "react-dom/server";
import { expect, test, vi } from "vitest";
import GlobalNotFound, { generateMetadata } from "@/app/global-not-found";

const { cookies } = vi.hoisted(() => ({ cookies: vi.fn() }));
vi.mock("next/headers", () => ({ cookies }));
vi.mock("next/font/google", () => ({ Be_Vietnam_Pro: () => ({ variable: "our-font" }) }));

const vietnamese = {
  language: "vi",
  title: "Không tìm thấy trang",
  explanation: "Địa chỉ này không đúng hoặc trang không còn nữa.",
  homeLink: "Về trang chủ",
  description: "Chuẩn bị sản phẩm một lần, đăng bán trên nhiều sàn.",
};
const english = {
  language: "en",
  title: "Page not found",
  explanation: "This address is wrong, or the page no longer exists.",
  homeLink: "Go to the home page",
  description: "Prepare a product once, list it on several marketplaces.",
};

test.each([
  ["en", english],
  ["vi", vietnamese],
  [undefined, vietnamese],
  ["%E0%A4%A", vietnamese],
])("explains the problem with the stored language %s", async (stored, expected) => {
  const stock = stored === undefined ? [] : [["dseller-language", { value: stored }] as const];
  cookies.mockResolvedValue(new Map(stock));

  const html = renderToStaticMarkup(await GlobalNotFound());
  document.body.innerHTML = html;

  expect(html).toContain(`<html lang="${expected.language}"`);
  expect(document.querySelector("h1")?.textContent).toBe(expected.title);
  expect(document.querySelector("main")?.textContent).toContain(expected.explanation);
  expect(document.querySelector("main a[href='/']")?.textContent).toBe(expected.homeLink);
  expect(await generateMetadata()).toEqual({
    title: `${expected.title} - DSeller`,
    description: expected.description,
  });
});
