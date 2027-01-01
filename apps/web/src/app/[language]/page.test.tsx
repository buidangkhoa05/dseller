import { render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import Home from "@/app/[language]/page";
import { LanguageProvider } from "@/i18n/language-provider";
import type { Language } from "@/i18n/languages";
import { messagesFor } from "@/i18n/messages";

const { language } = vi.hoisted(() => ({ language: vi.fn<() => Promise<string>>() }));
vi.mock("next/root-params", () => ({ language }));

afterEach(() => {
  vi.unstubAllGlobals();
});

test.each<[Language, string, string]>([
  ["vi", "Chuẩn bị sản phẩm một lần, đăng bán trên nhiều sàn.", "Đang kiểm tra kết nối…"],
  ["en", "Prepare a product once, list it on several marketplaces.", "Checking the connection…"],
])("says what DSeller does in the language %s", async (chosen, summary, status) => {
  language.mockResolvedValue(chosen);
  vi.stubGlobal("fetch", () => new Promise(() => {})); // never answers

  render(
    <LanguageProvider language={chosen} messages={messagesFor(chosen)}>
      {await Home()}
    </LanguageProvider>,
  );

  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("DSeller");
  expect(screen.getByText(summary)).toBeDefined();
  expect(screen.getByRole("status").textContent).toBe(status);
});
