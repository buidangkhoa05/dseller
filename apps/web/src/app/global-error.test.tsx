import { fireEvent, render, screen } from "@testing-library/react";
import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, expect, test, vi } from "vitest";
import GlobalError from "@/app/global-error";

vi.mock("next/font/google", () => ({ Be_Vietnam_Pro: () => ({ variable: "our-font" }) }));

afterEach(() => {
  vi.restoreAllMocks();
});

test("is a whole document in Vietnamese, without the layout", () => {
  const html = renderToStaticMarkup(<GlobalError />);

  expect(html).toContain('<html lang="vi" class="our-font">');
  expect(html).toContain("<title>Trang này đang gặp lỗi - DSeller</title>");
});

test("explains the problem and reloads the page", () => {
  const reload = vi.spyOn(location, "reload").mockImplementation(() => {});
  render(<GlobalError />, { container: document });

  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Trang này đang gặp lỗi");
  expect(screen.getByRole("main").contains(screen.getByRole("alert"))).toBe(true);

  fireEvent.click(screen.getByRole("button", { name: "Thử lại" }));
  expect(reload).toHaveBeenCalledOnce();
});
