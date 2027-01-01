// @vitest-environment node
import { join } from "node:path";
import { describe, expect, test } from "vitest";
import { pages } from "../e2e/pages";
import { findPages } from "./page-rules";
import { useTemporaryFolder } from "./temporary-folder";

test("e2e/pages.ts lists exactly the pages of the app", () => {
  const pagesOfTheApp = findPages(join(import.meta.dirname, "../src/app"));

  expect(Object.keys(pages).sort()).toEqual(pagesOfTheApp.sort());
});

describe("finds a page", () => {
  const folder = useTemporaryFolder();

  test.each([
    ["[language]/page.tsx", "/"],
    ["[language]/san-pham/page.tsx", "/san-pham"],
    ["[language]/san-pham/[id]/page.tsx", "/san-pham/[id]"],
    ["[language]/(nhom)/san-pham/page.tsx", "/san-pham"],
    ["san-pham/page.tsx", "/san-pham"],
    ["[language]/san-pham/page.js", "/san-pham"],
  ])("in %s", (file, name) => {
    folder.write(file, "");

    expect(findPages(folder.path())).toEqual([name]);
  });

  test("twice when a second one is in the wrong place", () => {
    folder.write("page.tsx", "");
    folder.write("[language]/page.tsx", "");

    expect(findPages(folder.path())).toEqual(["/", "/"]);
  });

  test("and no other file", () => {
    folder.write("[language]/layout.tsx", "");
    folder.write("[language]/page.test.tsx", "");
    folder.write("[language]/home-page.tsx", "");

    expect(findPages(folder.path())).toEqual([]);
  });
});
