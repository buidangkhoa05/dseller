import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { afterEach, beforeEach } from "vitest";

/** Gives each test of a group its own empty folder. */
export function useTemporaryFolder() {
  let path = "";

  beforeEach(() => {
    path = mkdtempSync(join(tmpdir(), "dseller-checks-"));
  });

  afterEach(() => {
    rmSync(path, { recursive: true });
  });

  return {
    path: () => path,
    write(file: string, text: string) {
      mkdirSync(dirname(join(path, file)), { recursive: true });
      writeFileSync(join(path, file), text);
    },
  };
}
