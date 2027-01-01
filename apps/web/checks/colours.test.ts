// @vitest-environment node
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { afterEach, beforeEach, describe, expect, test } from "vitest";
import { findColourProblems, findColourProblemsInFolder } from "./colour-rules";

const src = join(import.meta.dirname, "../src");

test("src uses only semantic and component colour tokens", () => {
  expect(findColourProblemsInFolder(src)).toEqual([]);
});

describe("reports", () => {
  test.each([
    ["hex colour", "color: #fff;"],
    ["hex colour", "bg-[#fff]"],
    ["hex colour", 'fill="#4f46e5"'],
    ["colour function", "rgb(0 0 0 / .5)"],
    ["colour function", "shadow-[0_1px_oklch(0.5_0.1_200)]"],
    ["default palette", "bg-red-500"],
    ["default palette", "hover:bg-slate-50/20"],
    ["default palette", "text-white"],
    ["default palette", "border-t-black/50"],
    ["default palette", "var(--color-red-500)"],
    ["default palette", "var(--color-white)"],
    ["primitive token", "bg-(--primitive-indigo-600)"],
    ["primitive token", "var(--primitive-slate-0)"],
    ["colour name", "color: red"],
    ["colour name", "border: 1px solid red;"],
    ["colour name", "background: linear-gradient(red, var(--color-bg));"],
    ["colour name", "--my-colour: tomato;"],
    ["colour name", 'style={{ color: "red" }}'],
    ["colour name", 'style={{ backgroundColor: isNew ? "red" : undefined }}'],
    ["colour name", 'fill="black"'],
    ["colour name", 'stroke={"navy"}'],
    ["colour name", "bg-[red]"],
    ["colour name", "bg-[color:red]"],
    ["colour name", "shadow-[0_0_4px_red]"],
    ["colour name", "[box-shadow:0_0_4px_red]"],
    ["hex colour", "bg-[linear-gradient(#fff_0%,#000_100%)]"],
    ["hex colour", "shadow-[0_0_4px_#f00_inset]"],
    ["hex colour", `url("data:image/svg+xml,<svg fill='%236b7280'/>")`],
    ["colour function", "device-cmyk(0 1 1 0)"],
    ["default palette", "bg-white_0%"],
    ["default palette", "bg-red-500_0%"],
    ["colour name", "bg-[linear-gradient(red_0%,blue_100%)]"],
    ["colour name", "mask-image: linear-gradient(red, transparent)"],
    ["colour name", "filter: drop-shadow(0 0 2px red)"],
    ["colour name", 'a ? "x" : "red"'],
    ["colour name", 'ctx.fillStyle = "red"'],
    ["colour name", 'setProperty("color", "red")'],
  ])("%s in %s", (rule, text) => {
    // A text may break two rules, such as bg-(--primitive-indigo-600).
    expect(findColourProblems("example.tsx", `\n${text}\n`)).toContainEqual(
      expect.stringContaining(`example.tsx:2 ${rule}: `),
    );
  });

  test("every problem on a line", () => {
    expect(findColourProblems("a.css", "a { color: #fff; fill: #000 }")).toHaveLength(2);
  });
});

describe("reports in a .css file, on the line of the colour,", () => {
  test("names on later lines of a value", () => {
    const text = "background: linear-gradient(\n  to right,\n  red,\n  blue\n);";

    expect(linesWithColourNames(text)).toEqual([3, 4]);
  });

  test("a name after other values on a later line", () => {
    const text = "box-shadow:\n  0 1px 2px red,\n  0 0 4px var(--color-border);";

    expect(linesWithColourNames(text)).toEqual([2]);
  });

  test("names in any case", () => {
    expect(linesWithColourNames("border:\n  1px solid Red;")).toEqual([2]);
  });

  /** Several rules may report the same colour, so each line is listed once. */
  function linesWithColourNames(text: string) {
    const lines = findColourProblems("example.css", text).map((problem) =>
      Number(/^example\.css:(\d+) colour name: /.exec(problem)?.[1]),
    );

    return [...new Set(lines)];
  }
});

describe("accepts in a .css file", () => {
  test.each([
    ".red { display: block; }",
    "url(/img/red.png)",
    "grid-area: red-zone",
    "var(--red)",
    "calc(1px * tan(45deg))",
    "white-space: nowrap",
  ])("%s", (text) => {
    expect(findColourProblems("example.css", text)).toEqual([]);
  });
});

describe("accepts", () => {
  test.each([
    'href="#content"',
    'href="#add"',
    'fill="url(#fade)"',
    "url(%23fade)",
    "&#169;",
    "Math.tan(x)",
    "{ red: 2 }",
    "bg-transparent",
    "currentColor",
    'stroke="currentColor"',
    "whitespace-nowrap",
    "font-black",
    "bg-primary/50",
    "text-text-muted",
    "border-b border-border bg-surface",
    "color-mix(in oklab, var(--color-primary) 50%, transparent)",
    "outline: 3px solid var(--color-focus);",
    "<p>Red shoes</p>",
    'label: "Red shoes"',
    '{ color: entry.color, label: "Red shoes" }',
    '<svg stroke="currentColor" aria-label="Red shoes">',
    '<p color={tone}>Red shoes</p>',
    "<p>Áo màu đỏ</p>",
  ])("%s", (text) => {
    expect(findColourProblems("example.tsx", text)).toEqual([]);
  });
});

describe("in a folder", () => {
  let folder: string;

  beforeEach(() => {
    folder = mkdtempSync(join(tmpdir(), "dseller-colours-"));
  });

  afterEach(() => {
    rmSync(folder, { recursive: true });
  });

  test("names the file and line, whatever the file type and subfolder", () => {
    write("new/deep/card.css", ".card {\n  color: red;\n}");
    write("new/icon.svg", '<svg fill="black" />');

    const problems = findColourProblemsInFolder(folder);

    // Several rules may report the same colour.
    expect(problems).toContain("new/deep/card.css:2 colour name: color: red");
    expect(problems).toContain('new/icon.svg:1 colour name: fill="black');
  });

  test("allows literal colours only in app/tokens.css", () => {
    write("app/tokens.css", "a { color: #fff; }");
    write("other/tokens.css", "a { color: #fff; }");

    expect(findColourProblemsInFolder(folder)).toEqual(["other/tokens.css:1 hex colour: #fff"]);
  });

  test("skips binary files", () => {
    write("photo.png", "\0 #fff");
    write("page.tsx", "bg-surface");

    expect(findColourProblemsInFolder(folder)).toEqual([]);
  });

  test("fails when there is nothing to read", () => {
    write("app/tokens.css", "a { color: #fff; }");

    expect(() => findColourProblemsInFolder(folder)).toThrow("No files to check");
  });

  function write(path: string, text: string) {
    const file = join(folder, path);
    mkdirSync(dirname(file), { recursive: true });
    writeFileSync(file, text);
  }
});
