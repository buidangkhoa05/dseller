// @vitest-environment node
import { join } from "node:path";
import { describe, expect, test } from "vitest";
import { colourNames, findColourProblems, findColourProblemsInFolder } from "./colour-rules";
import { useTemporaryFolder } from "./temporary-folder";

const src = join(import.meta.dirname, "../src");

test("src uses only semantic and component colour tokens", () => {
  expect(findColourProblemsInFolder(src)).toEqual([]);
});

describe("reports", () => {
  test.each([
    ["hex colour", 'fill="#4f46e5"'],
    ["hex colour", "bg-[linear-gradient(#fff_0%,#000_100%)]"],
    ["hex colour", "shadow-[0_0_4px_#f00_inset]"],
    ["hex colour", `url("data:image/svg+xml,<svg fill='%236b7280'/>")`],
    ["colour function", "rgb(0 0 0 / .5)"],
    ["colour function", "shadow-[0_1px_oklch(0.5_0.1_200)]"],
    ["colour function", "device-cmyk(0 1 1 0)"],
    ["default palette", "bg-red-500"],
    ["default palette", "bg-red-500_0%"],
    ["default palette", "hover:bg-slate-50/20"],
    ["default palette", "text-white"],
    ["default palette", "bg-white_0%"],
    ["default palette", "border-t-black/50"],
    ["default palette", "theme(colors.red.500)"],
    ["default palette", 'import colors from "tailwindcss/colors";'],
    ["primitive token", "bg-(--primitive-indigo-600)"],
  ])("%s in %s", (rule, text) => {
    expect(findColourProblems("example.tsx", `\n${text}\n`)).toContainEqual(
      expect.stringContaining(`example.tsx:2 ${rule}: `),
    );
  });

  test("every problem on a line", () => {
    expect(findColourProblems("a.css", "a { color: #fff; fill: #000 }")).toHaveLength(2);
  });

  test("every CSS colour name", () => {
    expect(new Set(colourNames).size).toBe(148);

    const missed = colourNames.filter(
      (name) => findColourProblems("a.css", `color: ${name};`).length === 0,
    );
    expect(missed).toEqual([]);
  });

  test.each(["example.css", "example.svg"])("names in any case in %s", (file) => {
    expect(findColourProblems(file, "fill: Red;")).toEqual([`${file}:1 colour name: Red`]);
  });
});

const kinds = [
  { colour: "red", rule: "colour name" },
  { colour: "#f00", rule: "hex colour" },
  { colour: "rgb(255 0 0)", rule: "colour function" },
  { colour: "var(--primitive-red-700)", rule: "primitive token" },
  { colour: "var(--color-red-500)", rule: "default palette" },
  { colour: "var(--color-white)", rule: "default palette" },
];

// COLOUR stands for each kind. A place where a colour was missed is one more line here.
const places = {
  "example.css": [
    "a { color: COLOUR; }",
    "a { border: 1px solid COLOUR }",
    "a {\n  background: linear-gradient(\n    to right,\n    COLOUR,\n    COLOUR 20%\n  );\n}",
    "box-shadow:\n  0 1px 2px COLOUR,\n  0 0 4px var(--color-border);",
    "a{box-shadow:0 0 1px COLOUR,0 0 2px COLOUR}",
    "--x: COLOUR;",
    "color: var(--x, COLOUR);",
    "filter: drop-shadow(0 0 2px COLOUR);",
    "mask-image: linear-gradient(COLOUR, transparent);",
    "color: color-mix(in oklab, COLOUR 20%, var(--x));",
    "color: light-dark(COLOUR, COLOUR);",
    "@apply bg-[COLOUR] shadow-[0_0_4px_COLOUR];",
    "@property --x { initial-value: COLOUR; }",
    "mask: url(\"data:image/svg+xml,<svg fill='COLOUR'/>\");",
    'background: url("data:image/svg+xml,%3Csvg fill=%22COLOUR%22/%3E");',
    'background: url("data:image/svg+xml,%3Csvg fill=%27COLOUR%27/%3E");',
    'background: url("data:image/svg+xml,%3Csvg style=%22fill:%20COLOUR%22/%3E");',
    "background: url(a.png) COLOUR;",
    "color: COLOUR !important;",
  ],
  "example.tsx": [
    'className="bg-[COLOUR]"',
    'className="bg-[linear-gradient(90deg,COLOUR_0%,COLOUR_100%)]"',
    'className="shadow-[0_0_4px_COLOUR_inset]"',
    'className="[box-shadow:0_0_4px_COLOUR]"',
    'className={cn("p-2", on && "text-[COLOUR]/50")}',
    "className={`p-2 ${on ? 'text-[COLOUR]' : ''}`}",
    "className=\"bg-[url('data:image/svg+xml,%3Csvg_fill=%22COLOUR%22/%3E')]\"",
    "className=\"bg-[url('data:image/svg+xml,%3Csvg_style=%22fill:%20COLOUR%22/%3E')]\"",
    'style={{ color: "COLOUR" }}',
    'style={{ color: on ? "var(--x)" : "COLOUR" }}',
    'style={{ border: isNew ? "none" : "1px solid COLOUR" }}',
    "style={{ boxShadow: `0 0 ${size}px COLOUR` }}",
    "outline: `${width}px solid COLOUR`",
    "background: 'url(\"/a.png\") COLOUR'",
    '"1px solid " + "COLOUR"',
    'style={{\n  border:\n    "1px solid COLOUR",\n}}',
    'const gradient = "linear-gradient(90deg, COLOUR 10px, transparent)"',
    "const gradient = `linear-gradient(\n  COLOUR 10px,\n  COLOUR\n)`;",
    'const tones = { danger: "COLOUR", ok: "COLOUR" };',
    'const list = ["COLOUR", "COLOUR"];',
    'type Tone = "COLOUR" | "x";',
    'tone ?? "COLOUR"',
    '<path fill="COLOUR" stroke={"COLOUR"} />',
    '<Badge tone={on ? "COLOUR" : undefined} />',
    "<style>{`a { color: COLOUR }`}</style>",
    'element.style.cssText = "color:COLOUR;top:0"',
    'element.style.setProperty("color", "COLOUR")',
    'context.fillStyle = "COLOUR";',
    'export const viewport = { themeColor: "COLOUR" };',
  ],
  "example.svg": [
    '<path fill="COLOUR"/>',
    "<path style='fill:COLOUR;stroke:COLOUR'/>",
    "<style>.a{fill:COLOUR}</style>",
    '<animate values="COLOUR;COLOUR"/>',
    "<stop\n  stop-color=\n  'COLOUR'/>",
  ],
  "example.json": ['{ "theme_color": "COLOUR" }'],
};

describe.each(Object.entries(places))("reports every kind of colour in %s", (file, templates) => {
  test.each(templates)("%s", (template) => {
    const expectedLines = template
      .split("\n")
      .flatMap((line, index) => line.split("COLOUR").slice(1).map(() => index + 1));

    for (const { colour, rule } of kinds) {
      const text = template.replaceAll("COLOUR", colour);
      // Two rules report --primitive-red-700: as a primitive and because of "-red-700".
      const found = findColourProblems(file, text)
        .filter((problem) => problem.includes(` ${rule}: `))
        .map((problem) => problem.split(" ")[0]);

      expect(found, colour).toEqual(expectedLines.map((line) => `${file}:${line}`));
    }
  });
});

describe("reports in an encoded image address", () => {
  test.each([
    ["fill=%22red%22", "colour name"],
    ["fill=%22rgb(0,0,0)%22", "colour function"],
    ["fill=%22rgb%280,0,0%29%22", "colour function"],
    ["fill=%22%23fff%22", "hex colour"],
  ])("%s", (attribute, rule) => {
    const address = `url("data:image/svg+xml,%3Csvg%20${attribute}/%3E")`;

    for (const [file, text] of [
      ["example.css", `background: ${address};`],
      ["example.tsx", `className='bg-[${address}]'`],
    ]) {
      const problems = findColourProblems(file, text);

      expect(problems).toHaveLength(1);
      expect(problems[0]).toMatch(`${file}:1 ${rule}: `);
    }
  });
});

describe("accepts", () => {
  test.each([
    'href="#content"',
    'href="#add"',
    'fill="url(#fade)"',
    "url(%23fade)",
    "fill=%22url(%23fade)%22",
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
    "<p>Red shoes</p>",
    'label: "Red shoes"',
    "<p>Áo màu đỏ</p>",
  ])("%s", (text) => {
    expect(findColourProblems("example.tsx", text)).toEqual([]);
  });
});

describe("accepts in a .css file", () => {
  test.each([
    ".red { display: block; }",
    "#red { display: block; }",
    "background: url(/img/red.png);",
    "background: url(%2Fimg%2Fred.png);",
    "mask: url(/icons/gold.svg);",
    "grid-area: red-zone;",
    "color: var(--red);",
    "--angle: calc(1px * tan(45deg));",
    "white-space: nowrap;",
    "width: 50%;",
    "background: color-mix(in oklab, var(--color-primary) 50%, transparent);",
    "outline: 3px solid var(--color-focus);",
  ])("%s", (text) => {
    expect(findColourProblems("example.css", text)).toEqual([]);
  });
});

describe("in a message file", () => {
  const texts = '"Kem tan nhanh", "a white background", "red"';

  test.each(["i18n/vi.json", "i18n/en.json"])("%s, a colour name is ordinary text", (file) => {
    expect(findColourProblems(file, texts)).toEqual([]);
  });

  test.each(kinds.filter(({ rule }) => rule !== "colour name"))(
    "$colour is still reported",
    ({ colour, rule }) => {
      expect(findColourProblems("i18n/vi.json", `"${colour}"`)).toContainEqual(
        expect.stringContaining(`i18n/vi.json:1 ${rule}: `),
      );
    },
  );

  test.each(["other/vi.json", "vi.json", "app/i18n/vi.json", "i18n/vi.ts"])(
    "%s is no message file",
    (file) => {
      expect(findColourProblems(file, '"Kem tan nhanh"')).toEqual([`${file}:1 colour name: tan`]);
    },
  );
});

describe("in a folder", () => {
  const folder = useTemporaryFolder();

  test("names the file and line, whatever the file type and subfolder", () => {
    folder.write("new/deep/card.css", ".card {\n  color: red;\n}");
    folder.write("new/icon.svg", '<svg fill="black" />');

    expect(findColourProblemsInFolder(folder.path()).sort()).toEqual([
      "new/deep/card.css:2 colour name: red",
      "new/icon.svg:1 colour name: black",
    ]);
  });

  test("allows literal colours only in app/tokens.css", () => {
    folder.write("app/tokens.css", "a { color: #fff; }");
    folder.write("other/tokens.css", "a { color: #fff; }");

    expect(findColourProblemsInFolder(folder.path())).toEqual([
      "other/tokens.css:1 hex colour: #fff",
    ]);
  });

  test("accepts a colour name in the generated API types, but not next to them", () => {
    folder.write("lib/api/generated/types.gen.ts", 'type Label = "red";');
    folder.write("lib/api/client.ts", 'const label = "red";');

    expect(findColourProblemsInFolder(folder.path())).toEqual([
      "lib/api/client.ts:1 colour name: red",
    ]);
  });

  test("skips binary files", () => {
    folder.write("photo.png", "\0 #fff");
    folder.write("page.tsx", "bg-surface");

    expect(findColourProblemsInFolder(folder.path())).toEqual([]);
  });

  test("fails when there is nothing to read", () => {
    folder.write("app/tokens.css", "a { color: #fff; }");

    expect(() => findColourProblemsInFolder(folder.path())).toThrow("No files to check");
  });
});
