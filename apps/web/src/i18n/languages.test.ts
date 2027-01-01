import { expect, test } from "vitest";
import { toLanguage } from "@/i18n/languages";

test.each(["vi", "en"])("accepts %s", (value) => {
  expect(toLanguage(value)).toBe(value);
});

test.each([undefined, "", "EN", '"en"', "../en", "%E0%A4%A", "__proto__", "en".repeat(20)])(
  "turns %j into Vietnamese",
  (value) => {
    expect(toLanguage(value)).toBe("vi");
  },
);
