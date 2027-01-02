import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import Home from "@/app/page";

test("shows the product name as the main heading", () => {
  render(<Home />);

  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("DSeller");
});

test("says in Vietnamese what DSeller does", () => {
  render(<Home />);

  expect(
    screen.getByText("Chuẩn bị sản phẩm một lần, đăng bán trên nhiều sàn."),
  ).toBeDefined();
});
