// @vitest-environment node
import { NextRequest } from "next/server";
import { afterEach, expect, test, vi } from "vitest";
import { proxy } from "@/proxy";

const defaultApi = "http://127.0.0.1:8080";

afterEach(() => {
  vi.unstubAllEnvs();
});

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

test.each([
  ["/api/readyz", "/readyz"],
  ["/api/readyz?x=1&y=%20", "/readyz?x=1&y=%20"],
  ["/api", "/"],
  ["/api/", "/"],
])("sends %s to %s of the API, by default on this computer", (address, target) => {
  vi.stubEnv("API_URL", "");

  expect(targetOf(address)).toBe(`${defaultApi}${target}`);
});

test.each([
  "//example.com/x",
  "///example.com/x",
  "/\\example.com/x",
  "/%5Cexample.com/x",
  "/@example.com/x",
  "@example.com/x",
  ":80@example.com/x",
  "/http://example.com/x",
  "?x=//example.com",
  "/%2F%2Fexample.com",
])("never sends /api%s to another server", (rest) => {
  vi.stubEnv("API_URL", "http://backend.test:9000");

  const { origin } = new URL(targetOf(`/api${rest}`) ?? "");

  expect(["http://backend.test:9000", "http://localhost"]).toContain(origin);
});

test("treats only /api and what is below it as the API", () => {
  expect(targetOf("/apix")).toBe("http://localhost/vi/apix");
  expect(targetOf("/API/readyz")).toBe("http://localhost/vi/API/readyz");
  expect(targetOf("/api/../x")).toBe("http://localhost/vi/x");
});

test("reads the address of the API on each request, and ignores a path in it", () => {
  vi.stubEnv("API_URL", "http://first.test:1/path?x=1");
  expect(targetOf("/api/readyz")).toBe("http://first.test:1/readyz");

  vi.stubEnv("API_URL", "https://second.test");
  expect(targetOf("/api/readyz")).toBe("https://second.test/readyz");
});

test("uses the local default when API_URL is not set", () => {
  vi.stubEnv("API_URL", undefined);

  expect(targetOf("/api/readyz")).toBe(`${defaultApi}/readyz`);
});

test.each(["nonsense", "localhost:8080"])("still opens pages with API_URL=%s", (value) => {
  vi.stubEnv("API_URL", value);

  expect(targetOf("/")).toBe("http://localhost/vi");
});

test("lets no cache keep an answer of the API", () => {
  expect(proxy(request("/api/readyz")).headers.get("cache-control")).toBe("private, no-store");
});

function targetOf(address: string) {
  return proxy(request(address)).headers.get("x-middleware-rewrite");
}

function request(address: string, headers: Record<string, string> = {}) {
  return new NextRequest(`http://localhost${address}`, { headers });
}
