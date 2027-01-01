// @vitest-environment node
import { NextRequest } from "next/server";
import { expect, test } from "vitest";
import { POST } from "@/app/language/route";

test.each(["vi", "en"])("stores %s for one year, out of reach of scripts", (language) => {
  const response = post(`?value=${language}`);

  expect(response.status).toBe(204);
  expect(response.cookies.get("dseller-language")).toMatchObject({
    value: language,
    path: "/",
    maxAge: 365 * 24 * 60 * 60,
    sameSite: "lax",
    httpOnly: true,
  });
});

test.each(["", "?value=", "?value=fr", "?value=EN", "?language=en"])(
  "refuses '%s' and stores nothing",
  (query) => {
    const response = post(query);

    expect(response.status).toBe(400);
    expect(response.headers.has("set-cookie")).toBe(false);
  },
);

function post(query: string) {
  return POST(new NextRequest(`http://localhost/language${query}`, { method: "POST" }));
}
