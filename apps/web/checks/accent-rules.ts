import { extname } from "node:path";
import { hasAccentedLetter } from "./accented-letters.mjs";
import { messageFiles } from "./message-rules";
import { scriptExtensions } from "./no-interface-text.mjs";
import { readTextFiles } from "./text-files";

const comment = /\/\*[\s\S]*?\*\/|<!--[\s\S]*?-->/g;

/** Lists every line with an accented letter outside a comment, as "file:line text". */
export function findAccentedText(file: string, text: string): string[] {
  // Keeps the line breaks, so that the line numbers stay right.
  const withoutComments = text.replace(comment, (found) => found.replace(/[^\n]/g, ""));
  const lines = text.split(/\r?\n/);

  return withoutComments
    .split(/\r?\n/)
    .flatMap((line, index) =>
      hasAccentedLetter(line) ? [`${file}:${index + 1} ${lines[index].trim()}`] : [],
    );
}

/** Checks the files below the folder that ESLint does not read, such as `.css` and `.svg`. */
export function findAccentedTextInFolder(folder: string): string[] {
  const files = readTextFiles(
    folder,
    (file) => !isScript(file) && !messageFiles.includes(file),
  );

  return files.flatMap(({ file, text }) => findAccentedText(file, text));
}

function isScript(file: string): boolean {
  return scriptExtensions.includes(extname(file).slice(1));
}
