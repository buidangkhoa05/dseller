import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, expect, test } from "vitest";
import { AppShell } from "@/components/app-shell/app-shell";
import { LanguageProvider } from "@/i18n/language-provider";
import { messagesFor } from "@/i18n/messages";

// The CSS is not loaded here, so the browser tests check what is visible.
beforeEach(() => {
  render(
    <LanguageProvider language="vi" messages={messagesFor("vi")}>
      <AppShell>
        <p>Nội dung</p>
        <button type="button">Lưu</button>
      </AppShell>
    </LanguageProvider>,
  );
});

test("puts the page in the main area that the skip link points to", () => {
  const main = screen.getByRole("main");

  expect(main.contains(screen.getByText("Nội dung"))).toBe(true);
  expect(
    screen.getByRole("link", { name: "Chuyển đến nội dung" }).getAttribute("href"),
  ).toBe(`#${main.id}`);
});

test("tells on the button whether the menu is open", () => {
  expect(isExpanded()).toBe("false");
  expect(menuButton().getAttribute("aria-controls")).toBe(
    screen.getByRole("navigation", { name: "Menu chính" }).id,
  );

  fireEvent.click(menuButton());
  expect(isExpanded()).toBe("true");

  fireEvent.click(menuButton());
  expect(isExpanded()).toBe("false");
});

test("closes the open menu with Escape and focuses the button", () => {
  fireEvent.click(menuButton());
  fireEvent.keyDown(document.body, { key: "Escape" });

  expect(isExpanded()).toBe("false");
  expect(document.activeElement).toBe(menuButton());
});

test("keeps the menu open for other keys", () => {
  fireEvent.click(menuButton());
  fireEvent.keyDown(document.body, { key: "a" });

  expect(isExpanded()).toBe("true");
});

test("leaves focus alone on Escape while the menu is closed", () => {
  const save = screen.getByRole("button", { name: "Lưu" });
  save.focus();

  fireEvent.keyDown(save, { key: "Escape" });

  expect(document.activeElement).toBe(save);
});

test("marks the current page in the menu", () => {
  const home = screen.getByRole("link", { name: "Trang chủ" });

  expect(home.getAttribute("aria-current")).toBe("page");
});

function menuButton() {
  return screen.getByRole("button", { name: "Menu" });
}

function isExpanded() {
  return menuButton().getAttribute("aria-expanded");
}
