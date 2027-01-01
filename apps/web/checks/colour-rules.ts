import { readdirSync, readFileSync } from "node:fs";
import { join, relative, sep } from "node:path";
import tailwindColours from "tailwindcss/colors";

/** The only file that may hold literal colours and primitive tokens. */
const tokensFile = "app/tokens.css";

/** Only ordinary text, such as "Kem tan nhanh", so colour names are allowed there. */
const messageFiles = ["i18n/vi.json", "i18n/en.json"];

const notInPalette = ["inherit", "current", "transparent", "black", "white"];
const shadedColours = Object.keys(tailwindColours)
  .filter((name) => !notInPalette.includes(name))
  .join("|");

// https://www.w3.org/TR/css-color-4/#named-colors
export const colourNames = `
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
  .split(/\s+/);

/**
 * Every name that stands as a word of its own. On purpose it does not look at the place of the
 * name, such as the property, the quotes or the end of the value: each rule that did missed a
 * normal form. These are no colours: `.red`, `/red.png`, `red-zone`, `tan(`, `red: 2`.
 */
const colourName = String.raw`(?<![a-z\d.#/-])(?:${colourNames.join("|")})(?![a-z\d.(-]|\s*:)`;

// A class writes a space as "_", so no rule may treat "_" as part of a word.
const rules = [
  {
    // Not a link to a place on the page, an SVG reference or a character entity.
    name: "hex colour",
    pattern:
      /(?<!href=["'{]*|url\(["']?|&)#(?:[\da-f]{8}|[\da-f]{6}|[\da-f]{3,4})(?![a-z\d-])/gi,
  },
  {
    name: "colour function",
    pattern: /(?<![a-z\d-])(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch|device-cmyk|color)\(/gi,
  },
  {
    name: "default palette",
    pattern: new RegExp(String.raw`[\w-]*[-.](?:${shadedColours})[-.]\d{2,3}(?![a-z\d])`, "g"),
  },
  {
    // After any prefix, so that no colour class is forgotten. font-black is a font weight.
    name: "default palette",
    pattern: /[\w-]*(?<!\bfont)-(?:black|white)(?![a-z\d])/g,
  },
  {
    name: "default palette",
    pattern: /tailwindcss\/colors/g,
  },
  {
    name: "primitive token",
    pattern: /--primitive-[\w-]*/g,
  },
];

const nameInLowercase = { name: "colour name", pattern: new RegExp(colourName, "g") };
const nameInAnyCase = { name: "colour name", pattern: new RegExp(colourName, "gi") };

/** Lists every colour that is not a semantic or component token, as "file:line rule: text". */
export function findColourProblems(file: string, text: string): string[] {
  // These files hold hardly any ordinary text, so "Red" is a colour there.
  const nameRule = /\.(?:css|svg)$/.test(file) ? nameInAnyCase : nameInLowercase;
  const fileRules = messageFiles.includes(file) ? rules : [...rules, nameRule];

  return text.split(/\r?\n/).flatMap((line, index) => {
    const decodedLine = decode(line);

    return fileRules.flatMap(({ name, pattern }) =>
      Array.from(
        decodedLine.matchAll(pattern),
        ([match]) => `${file}:${index + 1} ${name}: ${match}`,
      ),
    );
  });
}

/**
 * Turns `%23` into "#" and so on, as in an image address. Not decodeURIComponent, which throws an
 * error on a text such as `width: 50%;`.
 */
function decode(line: string): string {
  return line.replace(/%([0-7][\da-f])/gi, (_, code: string) =>
    String.fromCharCode(Number.parseInt(code, 16)),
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
