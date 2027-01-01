// @vitest-environment node
import { join } from "node:path";
import { describe, expect, test } from "vitest";
import { findAccentedText, findAccentedTextInFolder } from "./accent-rules";
import { useTemporaryFolder } from "./temporary-folder";

test("src has no interface text in style, image and data files", () => {
  expect(findAccentedTextInFolder(join(import.meta.dirname, "../src"))).toEqual([]);
});

describe("reports", () => {
  test.each([
    ["a.css", 'a::before { content: "Mới"; }'],
    ["a.css", "@apply before:content-['Mới'];"],
    ["a.css", '@counter-style steps { suffix: " bước"; }'],
    ["a.css", `a::before { content: "${"Mới".normalize("NFD")}"; }`],
    ["a.css", '/* Nhãn */ a::before { content: "Mới"; }'],
    ["a.svg", "<title>Mới</title>"],
    ["a.json", '{ "status": "Mới" }'],
  ])("in %s: %s", (file, line) => {
    expect(findAccentedText(file, `\n${line}\n`)).toEqual([`${file}:2 ${line}`]);
  });

  test("the right line after a comment of several lines", () => {
    expect(findAccentedText("a.css", '/* Mới\nMới */\n\n  content: "Mới";\r\n')).toEqual([
      'a.css:4 content: "Mới";',
    ]);
  });
});

describe("accepts", () => {
  test.each([
    ["a.css", "/* Nhãn cho\nsản phẩm mới */"],
    ["a.css", '--font-sans: "Be Vietnam Pro";'],
    ["a.css", 'content: "\\201C";'],
    ["a.svg", "<!-- Mũi tên\nsang phải --><path />"],
  ])("in %s: %s", (file, text) => {
    expect(findAccentedText(file, text)).toEqual([]);
  });
});

describe("in a folder", () => {
  const folder = useTemporaryFolder();

  test("reads every text file except scripts and the two message files", () => {
    for (const file of ["i18n/vi.json", "i18n/en.json", "page.tsx", "tool.mjs"]) {
      folder.write(file, "Mới");
    }
    folder.write("other/vi.json", "Mới");
    folder.write("new/deep/note.md", "Mới");

    expect(findAccentedTextInFolder(folder.path()).sort()).toEqual([
      "new/deep/note.md:1 Mới",
      "other/vi.json:1 Mới",
    ]);
  });

  test("fails when there is nothing to read", () => {
    folder.write("page.tsx", "Mới");

    expect(() => findAccentedTextInFolder(folder.path())).toThrow("No files to check");
  });
});
