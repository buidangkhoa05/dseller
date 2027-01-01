import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import NotFound from "@/app/not-found";

test("explains the problem and links to the home page", () => {
  render(<NotFound />);

  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Không tìm thấy trang");
  expect(screen.getByText("Địa chỉ này không đúng hoặc trang không còn nữa.")).toBeDefined();
  expect(screen.getByRole("link", { name: "Về trang chủ" }).getAttribute("href")).toBe("/");
});
