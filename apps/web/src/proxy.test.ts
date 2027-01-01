// @vitest-environment node
import { NextRequest } from "next/server";
import { expect, test } from "vitest";
import { proxy } from "@/proxy";

test.each([
  ["/", "", "/vi"],
  ["/", "language=en", "/vi"],
  ["/", "dseller-language=en", "/en"],
  ["/", "dseller-language=fr", "/vi"],
  ["/san-pham/5?sort=name", "dseller-language=en", "/en/san-pham/5?sort=name"],
  ["/en", "dseller-language=en", "/en/en"],
  ["/language", "", "/vi/language"],
])("sends %s with the cookie '%s' to %s", (address, cookie, target) => {
  const response = proxy(request(address, { cookie, "accept-language": "en" }));

  expect(response.headers.get("x-middleware-rewrite")).toBe(`http://localhost${target}`);
});

test("lets no cache keep a page", () => {
  expect(proxy(request("/")).headers.get("cache-control")).toBe("private, no-store");
});

test("leaves the request that stores the language alone", () => {
  const response = proxy(new NextRequest("http://localhost/language?value=en", { method: "POST" }));

  expect(response.headers.get("x-middleware-next")).toBe("1");
});

function request(address: string, headers: Record<string, string> = {}) {
  return new NextRequest(`http://localhost${address}`, { headers });
}
