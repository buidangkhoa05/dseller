import { act, fireEvent, render, screen } from "@testing-library/react";
import { Activity } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { ServiceStatus } from "@/components/service-status";
import { LanguageProvider } from "@/i18n/language-provider";
import { messagesFor } from "@/i18n/messages";

const checking = "Đang kiểm tra kết nối…";
const available = "DSeller đang hoạt động bình thường.";
const unavailable = "DSeller tạm thời gián đoạn. Vui lòng thử lại sau ít phút.";
const unreachable =
  "Không kết nối được với DSeller. Vui lòng kiểm tra mạng, hoặc thử lại sau ít phút.";
const general = "Đã có lỗi xảy ra. Vui lòng thử lại.";

const ready = { status: 200, body: { status: "ok" } };
const databaseStopped = errorWith("unavailable");

const fetchMock = vi.fn<typeof fetch>();

beforeEach(() => {
  vi.useFakeTimers();
  fetchMock.mockReset();
  vi.stubGlobal("fetch", fetchMock);
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

test("says first that it is checking, then that DSeller is available", async () => {
  answerWith(ready);

  await show();
  expect(shownText()).toBe(checking);
  expect(tryAgainButton()).toBeNull();

  await waitMs(0);
  expect(shownText()).toBe(available);
  expect(tryAgainButton()).toBeNull();
});

test.each([
  ["the database is stopped", databaseStopped, unavailable],
  ["the answer does not match the contract", { status: 200, body: null }, unreachable],
  ["the code is unknown", errorWith("toString"), general],
])("explains the problem and offers to try again when %s", async (_, answer, text) => {
  answerWith(answer);

  await show();
  await waitMs(0);

  expect(shownText()).toBe(text);
  expect(tryAgainButton()?.getAttribute("aria-disabled")).toBe("false");
  expect(document.body.textContent).not.toContain("For people");
});

test("keeps the button and the focus while checking again, for at least 1 second", async () => {
  answerWith(databaseStopped);
  await show();
  await waitMs(0);
  tryAgainButton()?.focus();

  await press();
  await waitMs(999);
  expect(shownText()).toBe(checking);
  expect(tryAgainButton()?.getAttribute("aria-disabled")).toBe("true");

  await waitMs(1);
  expect(shownText()).toBe(unavailable);
  expect(document.activeElement).toBe(tryAgainButton());
  expect(tryAgainButton()?.getAttribute("aria-disabled")).toBe("false");
});

test("adds nothing to an answer that takes longer than 1 second", async () => {
  answerWith(databaseStopped);
  await show();
  await waitMs(0);

  answerWith(ready, { after: 1_400 });
  await press();
  await waitMs(1_399);
  expect(shownText()).toBe(checking);

  await waitMs(1);
  expect(shownText()).toBe(available);
});

test("sends one request for presses without a pause", async () => {
  answerWith(databaseStopped);
  await show();
  await waitMs(0);

  await act(async () => {
    for (let count = 0; count < 3; count++) tryAgainButton()?.click();
  });
  await press();

  expect(fetchMock).toHaveBeenCalledTimes(2);
});

test("moves the focus from the button to the text after a success", async () => {
  await showFailureThenPress({ hasFocus: true });

  expect(document.activeElement).toBe(screen.getByRole("status"));
});

test("leaves the focus alone after a success when it is elsewhere", async () => {
  await showFailureThenPress({ hasFocus: false });

  expect(document.activeElement).toBe(document.body);
});

test("ignores an old answer after the seller left and came back", async () => {
  answerWith(databaseStopped, { after: 500 });
  const view = await show();

  view.rerender(page({ isShown: false }));
  answerWith(ready, { after: 1_000 });
  view.rerender(page({ isShown: true }));
  await waitMs(500);
  expect(shownText()).toBe(checking);

  await waitMs(500);
  expect(shownText()).toBe(available);
});

test("starts with a first check again when the seller comes back to the page", async () => {
  const view = await showFailureThenPress({ hasFocus: true });
  expect(shownText()).toBe(available);

  view.rerender(page({ isShown: false }));
  fetchMock.mockClear();
  answerWith(ready, { after: 10 });
  view.rerender(page({ isShown: true }));

  expect(shownText()).toBe(checking);
  expect(tryAgainButton()).toBeNull();

  await waitMs(10);
  expect(shownText()).toBe(available);
  await waitMs(5_000);
  expect(fetchMock).toHaveBeenCalledOnce();
});

async function showFailureThenPress({ hasFocus }: { hasFocus: boolean }) {
  answerWith(databaseStopped);
  const view = await show();
  await waitMs(0);

  answerWith(ready);
  if (hasFocus) tryAgainButton()?.focus();
  await press();
  await waitMs(1_000);

  return view;
}

async function show() {
  const view = render(page({ isShown: true }));
  await act(async () => {}); // the request is sent, the answer is still missing

  return view;
}

/** Next.js hides a page with `<Activity>` and may show it again later. */
function page({ isShown }: { isShown: boolean }) {
  return (
    <LanguageProvider language="vi" messages={messagesFor("vi")}>
      <Activity mode={isShown ? "visible" : "hidden"}>
        <ServiceStatus />
      </Activity>
    </LanguageProvider>
  );
}

type Answer = { status: number; body: unknown };

function errorWith(code: string): Answer {
  return { status: 503, body: { error: { code, message: "For people" } } };
}

function answerWith({ status, body }: Answer, { after = 0 } = {}) {
  fetchMock.mockImplementation(async () => {
    await new Promise((resolve) => setTimeout(resolve, after));

    return Response.json(body, { status });
  });
}

function waitMs(ms: number) {
  return act(() => vi.advanceTimersByTimeAsync(ms));
}

function press() {
  return act(async () => {
    const button = tryAgainButton();
    if (button) fireEvent.click(button);
  });
}

function shownText() {
  return screen.getByRole("status").textContent;
}

function tryAgainButton() {
  return screen.queryByRole("button", { name: "Thử lại" });
}
