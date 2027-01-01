import { readdirSync, readFileSync } from "node:fs";
import { join, relative, sep } from "node:path";
import tailwindColours from "tailwindcss/colors";

/** The only file that may hold literal colours and primitive tokens. */
const tokensFile = "app/tokens.css";

const notInPalette = ["inherit", "current", "transparent", "black", "white"];
const shadedColours = Object.keys(tailwindColours)
  .filter((name) => !notInPalette.includes(name))
  .join("|");

// https://www.w3.org/TR/css-color-4/#named-colors
const colourNames = `
  aliceblue antiquewhite aqua aquamarine azure beige bisque black blanchedalmond blue blueviolet
  brown burlywood cadetblue chartreuse chocolate coral cornflowerblue cornsilk crimson cyan
  darkblue darkcyan darkgoldenrod darkgray darkgreen darkgrey darkkhaki darkmagenta
  darkolivegreen darkorange darkorchid darkred darksalmon darkseagreen darkslateblue
  darkslategray darkslategrey darkturquoise darkviolet deeppink deepskyblue dimgray dimgrey
  dodgerblue firebrick floralwhite forestgreen fuchsia gainsboro ghostwhite gold goldenrod gray
  green greenyellow grey honeydew hotpink indianred indigo ivory khaki lavender lavenderblush
  lawngreen lemonchiffon lightblue lightcoral lightcyan lightgoldenrodyellow lightgray
  lightgreen lightgrey lightpink lightsalmon lightseagreen lightskyblue lightslategray
  lightslategrey lightsteelblue lightyellow lime limegreen linen magenta maroon
  mediumaquamarine mediumblue mediumorchid mediumpurple mediumseagreen mediumslateblue
  mediumspringgreen mediumturquoise mediumvioletred midnightblue mintcream mistyrose moccasin
  navajowhite navy oldlace olive olivedrab orange orangered orchid palegoldenrod palegreen
  paleturquoise palevioletred papayawhip peachpuff peru pink plum powderblue purple
  rebeccapurple red rosybrown royalblue saddlebrown salmon sandybrown seagreen seashell sienna
  silver skyblue slateblue slategray slategrey snow springgreen steelblue tan teal thistle
  tomato turquoise violet wheat white whitesmoke yellow yellowgreen`
  .trim()
  .split(/\s+/)
  .join("|");

// CSS spelling and JSX spelling, such as border-top and borderTop.
const colourProperty = [
  String.raw`[\w-]*color`,
  String.raw`[\w-]*shadow`,
  String.raw`[\w-]*filter`,
  String.raw`[\w-]*mask[\w-]*`,
  String.raw`(?:background|border|outline|text-?decoration|column-?rule)[\w-]*`,
  "fill",
  "stroke",
  String.raw`--[\w-]+`,
].join("|");

// A class writes a space as "_", so no rule may treat "_" as part of a word.
const colourName = String.raw`(?<![a-z\d-])(?:${colourNames})(?![a-z\d-])`;

// Up to the closing quote, so that a text further on the line is not read as the value.
const startOfValue = String.raw`\{?[^"'\`{};<>,]*["'\`]?[^"'\`{};<>]*?`;

const rules = [
  {
    // `%23` is "#" in an encoded address.
    // Not a link to a place on the page, an SVG reference or a character entity.
    name: "hex colour",
    pattern:
      /(?<!href=["'{]*|url\(["']?|&)(?:#|%23)(?:[\da-f]{8}|[\da-f]{6}|[\da-f]{3,4})(?![a-z\d-])/gi,
  },
  {
    name: "colour function",
    pattern: /(?<![a-z\d-])(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch|device-cmyk|color)\(/gi,
  },
  {
    name: "default palette",
    pattern: new RegExp(String.raw`[\w-]*-(?:${shadedColours})-\d{2,3}(?![a-z\d])`, "g"),
  },
  {
    // After any prefix, so that no colour class is forgotten. font-black is a font weight.
    name: "default palette",
    pattern: /[\w-]*(?<!\bfont)-(?:black|white)(?![a-z\d])/g,
  },
  {
    name: "primitive token",
    pattern: /--primitive-[\w-]*/g,
  },
  {
    // As the value of a property or attribute: `color: red`, `fill="black"`.
    name: "colour name",
    pattern: new RegExp(
      String.raw`(?<![\w-])(?:${colourProperty})["']?\s*[:=]\s*${startOfValue}${colourName}`,
      "gi",
    ),
  },
  {
    // Between value marks: `"red"`, `bg-[red]`, `linear-gradient(red_0%,`. Lowercase only, so that
    // a text such as "Red" is not reported.
    name: "colour name",
    pattern: new RegExp(
      String.raw`(?<=["'\`:=(,_[]\s*)${colourName}(?=\s*(?:["'\`),;_}\]]|\d+%|$))`,
      "g",
    ),
  },
];

// CSS has no ordinary text, so a colour name is a colour on any line of a value. Not a selector
// (`.red`), a file (`red.png`), a longer name (`red-zone`) or the function `tan(`.
const cssRules = [
  ...rules,
  {
    name: "colour name",
    pattern: new RegExp(
      String.raw`(?<![a-z\d.#/-])(?:${colourNames})(?![a-z\d.(-])`,
      "gi",
    ),
  },
];

/** Lists every colour that is not a semantic or component token, as "file:line rule: text". */
export function findColourProblems(file: string, text: string): string[] {
  const fileRules = file.endsWith(".css") ? cssRules : rules;

  return text.split(/\r?\n/).flatMap((line, index) =>
    fileRules.flatMap(({ name, pattern }) =>
      Array.from(line.matchAll(pattern), ([match]) => `${file}:${index + 1} ${name}: ${match}`),
    ),
  );
}

/** Checks every text file below the folder. Fails when there is none, so a wrong path is noticed. */
export function findColourProblemsInFolder(folder: string): string[] {
  const files = listFiles(folder).filter((file) => file !== tokensFile);
  if (files.length === 0) {
    throw new Error(`No files to check in ${folder}`);
  }

  return files.flatMap((file) => {
    const text = readFileSync(join(folder, file), "utf8");

    return isBinary(text) ? [] : findColourProblems(file, text);
  });
}

function listFiles(folder: string): string[] {
  return readdirSync(folder, { recursive: true, withFileTypes: true })
    .filter((entry) => entry.isFile())
    .map((entry) => relative(folder, join(entry.parentPath, entry.name)).split(sep).join("/"));
}

function isBinary(text: string): boolean {
  return text.includes("\0");
}
