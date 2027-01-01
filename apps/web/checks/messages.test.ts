// @vitest-environment node
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, test } from "vitest";
import { languages } from "@/i18n/languages";
import { findMessageProblems } from "./message-rules";

test("every message exists in every language", () => {
  const files = languages.map((language) => [
    language,
    readFileSync(join(import.meta.dirname, `../src/i18n/${language}.json`), "utf8"),
  ]);

  expect(findMessageProblems(Object.fromEntries(files))).toEqual([]);
});

describe("names key and language for", () => {
  test.each([
    ["a key missing in en", { a: "x", b: "y" }, { a: "x" }, ["en: b is missing or empty"]],
    ["a key missing in vi", { a: "x" }, { a: "x", b: "y" }, ["vi: b is missing or empty"]],
    [
      "a key missing in a group",
      { g: { a: "x", b: "y" } },
      { g: { a: "x" } },
      ["en: g.b is missing or empty"],
    ],
    ["a missing group", { a: "x", g: { b: "y" } }, { a: "x" }, ["en: g.b is missing or empty"]],
    ["an empty text", { a: "x" }, { a: "" }, ["en: a is missing or empty"]],
    ["a space", { a: "x" }, { a: " " }, ["en: a is missing or empty"]],
    ["null", { a: "x" }, { a: null }, ["en: a is missing or empty"]],
    ["a list", { a: "x" }, { a: ["x"] }, ["en: a is missing or empty"]],
    [
      "an empty group",
      { a: { b: "x" } },
      { a: {} },
      ["vi: a is missing or empty", "en: a.b is missing or empty", "en: a is missing or empty"],
    ],
    [
      "a text instead of a group",
      { a: { b: "x" } },
      { a: "x" },
      ["en: a.b is missing or empty", "vi: a is missing or empty"],
    ],
    ["an empty file", { a: "x" }, {}, ["en: a is missing or empty"]],
  ])("%s", (_, vi, en, problems) => {
    const found = findMessageProblems({ vi: JSON.stringify(vi), en: JSON.stringify(en) });

    expect(found).toEqual(expect.arrayContaining(problems));
  });

  test.each([[""], [" "], [null], [["x"]], [{}]])("%j in both files", (value) => {
    const file = JSON.stringify({ a: value });

    expect(findMessageProblems({ vi: file, en: file })).toEqual([
      "vi: a is missing or empty",
      "en: a is missing or empty",
    ]);
  });

  test("a Vietnamese text in en", () => {
    const file = JSON.stringify({ menu: { home: "Trang chủ" } });

    expect(findMessageProblems({ vi: file, en: file })).toEqual([
      "en: menu.home has a letter outside a to z",
    ]);
  });

  test("accents typed as separate characters", () => {
    const vi = JSON.stringify({ a: { b: "Mới".normalize("NFD") } });

    expect(findMessageProblems({ vi, en: '{ "a": { "b": "New" } }' })).toEqual([
      "vi: a.b is not in Unicode form NFC",
    ]);
  });
});

test.each(['{ "a": "x", "a": "y" }', '{ "a": { "b": "x" }, "a": { "b": "y" } }'])(
  "names the language when a key is there twice: %s",
  (en) => {
    const vi = en.replace(/, "a".*/, " }");

    expect(findMessageProblems({ vi, en })).toEqual(["en: a key is there twice"]);
  },
);

test.each([
  '{ "a": "x" }\n',
  '{\r\n  "a": "x"\r\n}\r\n',
  '{ "404": "x" }',
  '{ "a": "x\\u00a0y" }',
  '{ "a": "says \\"b\\": c" }',
  '{ "a": { "title": "x" }, "b": { "title": "x" } }',
])("accepts %j", (file) => {
  expect(findMessageProblems({ vi: file, en: file })).toEqual([]);
});
