import { posix } from "node:path";
import { listFiles } from "./text-files";

/** The language is added by the proxy, and a folder in round brackets is only a group. */
const notInAddress = /^(?:\[language\]|\(.*\))$/;

/**
 * The pages below `src/app`, such as "/" and "/san-pham/[id]". Also finds a page outside
 * `[language]`, which no address would open.
 */
export function findPages(folder: string): string[] {
  return listFiles(folder)
    .filter((file) => /^page\.[jt]sx?$/.test(posix.basename(file)))
    .map((file) => {
      const folders = file.split("/").slice(0, -1);

      return `/${folders.filter((name) => !notInAddress.test(name)).join("/")}`;
    });
}
