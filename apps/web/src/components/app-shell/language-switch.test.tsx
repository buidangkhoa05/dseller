import { act, createEvent, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { LanguageSwitch } from "@/components/app-shell/language-switch";
import { LanguageProvider } from "@/i18n/language-provider";
import { messagesFor } from "@/i18n/messages";

const fetchMock = vi.fn<typeof fetch>();
const reload = vi.fn<() => void>();

beforeEach(() => {
  fetchMock.mockReset().mockImplementation(async () => new Response(null, { status: 204 }));
  reload.mockReset();
  vi.stubGlobal("fetch", fetchMock);
  vi.spyOn(location, "reload").mockImplementation(reload);

  render(
    <LanguageProvider language="vi" messages={messagesFor("vi")}>
      <LanguageSwitch />
    </LanguageProvider>,
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

test("tells which language is selected", () => {
  expect(screen.getByRole("group", { name: "Ngôn ngữ" })).toBeDefined();
  expect(button("VI").getAttribute("aria-pressed")).toBe("true");
  expect(button("EN").getAttribute("aria-pressed")).toBe("false");
});

test("stores the other language, then reloads the page", async () => {
  await press("EN");

  expect(fetchMock).toHaveBeenCalledExactlyOnceWith(
    "/language?value=en",
    expect.objectContaining({ method: "POST", keepalive: true }),
  );
  expect(reload).toHaveBeenCalledOnce();
});

test("stores the selected language again, without a reload", async () => {
  await press("VI");
  await press("VI");

  expect(fetchMock.mock.calls.map(([address]) => address)).toEqual([
    "/language?value=vi",
    "/language?value=vi",
  ]);
  expect(reload).not.toHaveBeenCalled();
});

test.each([
  ["there is no connection", () => Promise.reject(new TypeError("No connection"))],
  ["the server fails", () => Promise.resolve(new Response(null, { status: 500 }))],
])("leaves the page alone when %s, and works again at once", async (_, answer) => {
  fetchMock.mockImplementationOnce(answer);

  await press("EN");
  expect(reload).not.toHaveBeenCalled();

  await press("EN");
  expect(reload).toHaveBeenCalledOnce();
});

test("gives up when the server does not answer for 10 seconds", async () => {
  const timeout = new AbortController();
  const startTimeout = vi.spyOn(AbortSignal, "timeout").mockReturnValue(timeout.signal);
  fetchMock.mockImplementationOnce(answerNever);

  await press("EN");
  await press("VI");
  expect(startTimeout).toHaveBeenCalledExactlyOnceWith(10_000);
  expect(fetchMock).toHaveBeenCalledOnce();

  await act(async () => timeout.abort());
  expect(reload).not.toHaveBeenCalled();

  await press("EN");
  expect(reload).toHaveBeenCalledOnce();
});

test("works again after 10 seconds when the seller stopped the reload", async () => {
  await press("EN", { at: 5_000 });

  await press("EN", { at: 14_999 });
  expect(fetchMock).toHaveBeenCalledOnce();

  await press("EN", { at: 15_000 });
  expect(fetchMock).toHaveBeenCalledTimes(2);
  expect(reload).toHaveBeenCalledTimes(2);
});

function button(name: string) {
  return screen.getByRole("button", { name });
}

/** Fake timers do not change the time of an event in happy-dom, so the test sets it. */
async function press(name: string, { at = 1_000 } = {}) {
  const click = createEvent.click(button(name));
  Object.defineProperty(click, "timeStamp", { value: at });

  await act(async () => {
    fireEvent(button(name), click);
  });
}

const answerNever: typeof fetch = (_, init) =>
  new Promise((_, reject) => {
    init?.signal?.addEventListener("abort", () => reject(new Error("Timed out")));
  });
