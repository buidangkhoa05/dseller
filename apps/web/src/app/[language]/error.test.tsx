import { fireEvent, render, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import ErrorPage from "@/app/[language]/error";
import { LanguageProvider } from "@/i18n/language-provider";
import { messagesFor } from "@/i18n/messages";

test.each([
  {
    language: "vi" as const,
    title: "Trang này đang gặp lỗi",
    explanation: "Bạn không làm gì sai. Vui lòng thử lại, hoặc quay lại sau ít phút.",
    tryAgain: "Thử lại",
  },
  {
    language: "en" as const,
    title: "This page has a problem",
    explanation: "You did nothing wrong. Please try again, or come back in a few minutes.",
    tryAgain: "Try again",
  },
])("explains the problem and tries again, $language", (expected) => {
  const retry = vi.fn<() => void>();
  render(
    <LanguageProvider language={expected.language} messages={messagesFor(expected.language)}>
      <ErrorPage error={new Error("Secret detail")} retry={retry} />
    </LanguageProvider>,
  );

  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe(expected.title);
  expect(screen.getByRole("alert").textContent).toBe(
    expected.title + expected.explanation + expected.tryAgain,
  );

  fireEvent.click(screen.getByRole("button", { name: expected.tryAgain }));
  expect(retry).toHaveBeenCalledOnce();
});
