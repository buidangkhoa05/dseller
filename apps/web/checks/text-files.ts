import { readdirSync, readFileSync } from "node:fs";
import { join, relative, sep } from "node:path";

export type TextFile = {
  /** Path from the folder, with "/" on every computer. */
  file: string;
  text: string;
};

/** Reads the text files below the folder. Fails when there is none, so a wrong path is noticed. */
export function readTextFiles(
  folder: string,
  isIncluded: (file: string) => boolean,
): TextFile[] {
  const files = listFiles(folder).filter(isIncluded);
  if (files.length === 0) {
    throw new Error(`No files to check in ${folder}`);
  }

  return files
    .map((file) => ({ file, text: readFileSync(join(folder, file), "utf8") }))
    .filter(({ text }) => !isBinary(text));
}

export function listFiles(folder: string): string[] {
  return readdirSync(folder, { recursive: true, withFileTypes: true })
    .filter((entry) => entry.isFile())
    .map((entry) => relative(folder, join(entry.parentPath, entry.name)).split(sep).join("/"));
}

function isBinary(text: string): boolean {
  return text.includes("\0");
}
