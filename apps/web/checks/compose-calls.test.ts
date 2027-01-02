// @vitest-environment node
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, test } from "vitest";

const root = join(import.meta.dirname, "../../..");

describe("compose.yaml", () => {
  // Git on Windows may have written the file with its own line endings.
  const text = readFileSync(join(root, "compose.yaml"), "utf8").replaceAll("\r\n", "\n");

  test("publishes every port on this computer only, with the number of the worktree", () => {
    const ports = publishedPorts(text);

    expect(ports).toHaveLength(4);
    for (const port of ports) {
      expect(port).toMatch(/^"127\.0\.0\.1:\$\{DSELLER_WORKTREE:-\}\d{4}:\d{4}"$/);
    }
  });

  test("gives the browser the storage address with the number of the worktree", () => {
    expect(text).toContain("S3_PUBLIC_ENDPOINT: http://127.0.0.1:${DSELLER_WORKTREE:-}9000\n");
  });

  test("sets no name that two worktrees would share", () => {
    expect(text).not.toMatch(/^name:/m);
    expect(text).not.toMatch(/^\s*container_name:/m);
  });
});

/** The entries of all `ports:` lists, without the comment behind them. */
function publishedPorts(composeFile: string): string[] {
  const lists = composeFile.matchAll(/^ *ports:.*\n((?: *- .*\n)+)/gm);

  return [...lists].flatMap(([, list]) =>
    list
      .trimEnd()
      .split("\n")
      .map((line) => line.replace(/^ *- /, "").replace(/ +#.*$/, "")),
  );
}
