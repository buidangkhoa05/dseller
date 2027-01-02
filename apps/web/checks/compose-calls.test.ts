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

describe("package.json", () => {
  test.each(["package.json", "apps/api/package.json", "apps/web/package.json"])(
    "%s calls Docker only through compose.cjs, which checks the worktree first",
    (file) => {
      for (const command of Object.values(scriptsOf(file))) {
        expect(command).not.toMatch(/\bdocker\b/);
      }
    },
  );

  test("the test command checks the worktree first, because the web tests would hide the message", () => {
    expect(scriptsOf("package.json").test).toMatch(/^node scripts\/worktree\.cjs && /);
  });

  test.each(["dev", "start"])("the web command %s uses the ports of the worktree", (name) => {
    expect(scriptsOf("apps/web/package.json")[name]).toMatch(/^node run-next\.mjs /);
  });
});

function scriptsOf(file: string): Record<string, string> {
  return JSON.parse(readFileSync(join(root, file), "utf8")).scripts;
}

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
