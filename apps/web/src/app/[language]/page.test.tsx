import { render, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import Home from "@/app/[language]/page";

const { language } = vi.hoisted(() => ({ language: vi.fn<() => Promise<string>>() }));
vi.mock("next/root-params", () => ({ language }));

test.each([
  ["vi", "Chuẩn bị sản phẩm một lần, đăng bán trên nhiều sàn."],
  ["en", "Prepare a product once, list it on several marketplaces."],
])("says what DSeller does in the language %s", async (chosen, summary) => {
  language.mockResolvedValue(chosen);

  render(await Home());

  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("DSeller");
  expect(screen.getByText(summary)).toBeDefined();
});
