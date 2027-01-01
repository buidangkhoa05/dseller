import { expect, test } from "vitest";
import { messageKeyFor } from "@/lib/api/problem";

test("has its own text for an API that cannot be reached", () => {
  expect(messageKeyFor({ kind: "unreachable" })).toBe("unreachable");
});

test.each([
  ["unavailable", "unavailable"],
  ["internal", "general"],
  ["toString", "general"],
  ["__proto__", "general"],
  ["", "general"],
  ["unreachable", "general"], // our own kind, so a code may not claim it
])("turns the code '%s' into the message '%s'", (code, key) => {
  expect(messageKeyFor({ kind: "refused", code })).toBe(key);
});
