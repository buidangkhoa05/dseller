// @vitest-environment node
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { ESLint, Linter } from "eslint";
import nextTs from "eslint-config-next/typescript";
import { describe, expect, test } from "vitest";
import { noInterfaceText } from "./no-interface-text.mjs";

const webFolder = join(import.meta.dirname, "..");
const ruleName = "dseller/no-interface-text";

// Reported whatever the text is. TEXT stands for it. A missed place is one more line here.
const placesThatShowText = [
  "<p>TEXT</p>",
  "<p>\n  TEXT\n</p>",
  "<><b>1</b> TEXT</>",
  '<p>{"TEXT"}</p>',
  "<p>{`TEXT`}</p>",
  "<p>{`${n} TEXT`}</p>",
  "<p>{`TEXT ${n}`}</p>",
  "<p>{`${a} TEXT ${b}`}</p>",
  '<p>{on ? "TEXT" : null}</p>',
  '<p>{on && "TEXT"}</p>',
  '<p>{name ?? "TEXT"}</p>',
  '<p>{name || "TEXT"}</p>',
  '<p>{"TEXT" as string}</p>',
  '<p>{n + " TEXT"}</p>',
  '<p>{["TEXT", x]}</p>',
  '<a aria-label="TEXT" />',
  '<a aria-label={"TEXT"} />',
  "<a aria-label={`TEXT ${n}`} />",
  '<a aria-label={on ? "TEXT" : x} />',
  '<img alt="TEXT" />',
  '<a title="TEXT" />',
  '<input placeholder="TEXT" />',
  '<option label="TEXT" />',
  '<p aria-description="TEXT" />',
  '<p aria-roledescription="TEXT" />',
  '<p aria-valuetext="TEXT" />',
  '<Card heading="TEXT" />',
  '<Card message={on ? "TEXT" : y} />',
  '<Field helperText="TEXT" />',
  '<Dialog confirmLabel="TEXT" />',
  '<Card subtitle="TEXT" />',
  '<p children="TEXT" />',
  "<svg><title>TEXT</title></svg>",
  "<svg><text>TEXT</text></svg>",
];

// Reported when the text starts with a capital letter or has an accent.
const namesThatShowText = [
  'const metadata = { title: "TEXT" };',
  'const metadata = { title: { default: "TEXT", template: "%s" } };',
  'const metadata = { openGraph: { description: "TEXT" } };',
  'const label = "TEXT";',
  'const entries = [{ label: "TEXT", href: "/" }];',
  'function F({ label = "TEXT" }) {}',
  'class A { label = "TEXT" }',
  'document.title = "TEXT";',
  'element.textContent = "TEXT";',
  'label = "TEXT"',
  '<p {...{ "aria-label": "TEXT" }} />',
  '<p dangerouslySetInnerHTML={{ __html: "TEXT" }} />',
];

// Reported when the text is a phrase or has an accent.
const otherPlaces = [
  '<Card other="TEXT" />',
  '<input type="submit" value="TEXT" />',
  '<VariantPicker sizes={["TEXT"]} />',
  'const x = "TEXT";',
  'const list = ["TEXT"];',
  'const names = { save: "TEXT" };',
  'const names = { "TEXT": 1 };',
  'function f() { return "TEXT"; }',
  'const f = () => "TEXT";',
  'product.style = "TEXT"',
  'alert("TEXT")',
  "toast(`TEXT ${n}`)",
  '<p>{f("TEXT")}</p>',
  '<p>{items.map(() => "TEXT")}</p>',
  'class A { x = "TEXT" }',
  'enum E { A = "TEXT" }',
  'export default "TEXT"',
  'const m = new Map([["a", "TEXT"]]);',
  'x ??= "TEXT"',
  'type T = "TEXT"',
  'if (x === "TEXT") f();',
];

// Only a developer reads these, so only an accent is reported.
const placesForDevelopers = [
  'new Error("TEXT")',
  'new ApiError("TEXT")',
  'new DOMException("TEXT")',
  "class B extends Error { constructor() { super('TEXT'); } }",
  'console.error("TEXT")',
];

const allPlaces = [
  ...placesThatShowText,
  ...namesThatShowText,
  ...otherPlaces,
  ...placesForDevelopers,
];

describe("reports once", () => {
  test.each(allPlaces)("text with an accent in %s", (place) => {
    for (const text of ["lưu", "Lưu sản phẩm", "Mới".normalize("NFD")]) {
      expect(reportedLines(place, text), text).toEqual([lineOfText(place)]);
    }
  });

  test.each([...placesThatShowText, ...namesThatShowText, ...otherPlaces])(
    "a phrase in %s",
    (place) => {
      expect(reportedLines(place, "Save product")).toEqual([lineOfText(place)]);
    },
  );

  test.each([...placesThatShowText, ...namesThatShowText])("one capital word in %s", (place) => {
    expect(reportedLines(place, "Save")).toEqual([lineOfText(place)]);
  });

  test.each(placesThatShowText)("any text in %s", (place) => {
    expect(reportedLines(place, "save")).toEqual([lineOfText(place)]);
  });

  test.each([
    "const r = /Lưu/;",
    "const Mới = 1;",
    "const c = { Đã: 1 };",
    "<Mới />",
    "const s = `${n} sản phẩm`;",
    "type T = `Mới ${string}`;",
    "class A { #tên = 1 }",
    'show("A new product")',
    'show("I agree")',
    "<p className=\"before:content-['Mới']\" />",
    "toast(`Saved ${n} products`)",
    'const s = "Size M";',
    'import x from "./ảnh";',
    "<p>DSeller helps</p>",
  ])("%s", (code) => {
    expect(lint(code)).toHaveLength(1);
  });

  test("the text and its line", () => {
    expect(lint("const a = 1;\nconst b = <p>Saved</p>;")).toEqual([
      expect.objectContaining({
        line: 2,
        ruleId: ruleName,
        message: 'Interface text "Saved" belongs in the message files',
      }),
    ]);
  });
});

describe("accepts", () => {
  test.each([
    "<p>DSeller</p>",
    "<b>VI</b>",
    '<b>{"EN"}</b>',
    'const metadata = { title: "DSeller", template: "%s - DSeller" };',
    "const title = `${notFound.title} - DSeller`;",
    "<p>&nbsp;</p>",
    "<p>{1} · {x}</p>",
    "<p>{messages.home.title}</p>",
    "<Link title={messages.home.title} />",
    "// Lưu sản phẩm",
    "<p>{/* Lưu sản phẩm */}</p>",
    '<p>{formatDate(d, "short")}</p>',
    '<p>{names.join(", ")}</p>',
    '<p>{on === "New" ? x : y}</p>',
    '"use client";',
    'import x from "@/components/card";',
    'const base = "flex p-2";',
    '<p className={cn("flex p-2", on && "text-primary p-1")} />',
    "<p className={`${on ? 'block' : 'hidden'} border-b`} />",
    'const c = { title: "text-lg", label: "font-bold" };',
    '<path d="M4 6h16M4 12h16" />',
    '<path d="M 4 6 L 5 7 Z" />',
    '<svg viewBox="0 0 24 24" preserveAspectRatio="xMidYMid meet" />',
    '<input accept="image/jpeg, image/png" />',
    'if (event.key !== "Escape") f();',
    'const keys = ["Escape", "Enter"];',
    'type Side = "Left" | "Right";',
    'new Error("No files")',
    'class B extends Error { constructor() { super("API answered 500"); } }',
    'console.error("No files")',
    'const h = { "Content-Type": "a/b" };',
    'f({ method: "PUT", authorization: `Bearer ${t}` })',
    'const code = "PRODUCT_NOT_FOUND";',
    'const formats = ["VND", "Asia/Ho_Chi_Minh", "HH:mm"];',
    'matchMedia("(min-width: 768px)")',
    "const w = `calc(100% - ${x}px)`;",
  ])("%s", (code) => {
    expect(lint(code)).toEqual([]);
  });

  test("an ordinary client component that calls an API", () => {
    const code = readFileSync(join(import.meta.dirname, "examples/api-client.txt"), "utf8");

    expect(lint(code)).toEqual([]);
  });
});

test("code that cannot be read does not pass as free of text", () => {
  expect(lint("const = <")).toEqual([expect.objectContaining({ fatal: true })]);
});

describe("pnpm lint", () => {
  const eslint = new ESLint({ cwd: webFolder });

  test.each([
    ["src/app/page.tsx", true],
    ["src/deep/er/script.js", true],
    ["src/tool.mts", true],
    ["src/app/page.test.tsx", false],
    ["e2e/home.spec.ts", false],
  ])("uses the rule for %s: %s", async (file, isUsed) => {
    const config = await eslint.calculateConfigForFile(join(webFolder, file));

    expect(config?.rules?.[ruleName]?.[0] === 2).toBe(isUsed);
  });
});

function lint(code: string) {
  const parser = nextTs.find((config) => config.languageOptions?.parser)?.languageOptions?.parser;

  return new Linter().verify(
    code,
    {
      files: ["**/*.tsx"],
      languageOptions: { parser },
      plugins: { dseller: { rules: { "no-interface-text": noInterfaceText } } },
      rules: { [ruleName]: "error" },
    },
    "example.tsx",
  );
}

/** The lines of this rule's reports, or the parser's error instead. */
function reportedLines(place: string, text: string) {
  return lint(place.replace("TEXT", text)).map(({ ruleId, line, message }) =>
    ruleId === ruleName ? line : message,
  );
}

function lineOfText(place: string) {
  return place.slice(0, place.indexOf("TEXT")).split("\n").length;
}
