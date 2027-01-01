import { expect, test } from "@playwright/test";

// The real backend and PostgreSQL answer here, see start-api.ts.

test("forwards /api to the backend, which reaches its database", async ({ request }) => {
  const response = await request.get("/api/readyz");

  expect(response.status()).toBe(200);
  expect(await response.json()).toEqual({ status: "ok" });
});

test("gives the backend's own answer for an unknown address below /api", async ({ request }) => {
  const response = await request.get("/api/khong-co");

  expect(response.status()).toBe(404);
  expect(await response.json()).toEqual({
    error: { code: expect.any(String), message: expect.any(String) },
  });
});
