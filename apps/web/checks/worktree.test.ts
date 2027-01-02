// @vitest-environment node
import { existsSync, renameSync, rmSync, symlinkSync, unlinkSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, test } from "vitest";
import {
  git,
  loadSettings,
  readSettingsFile,
  runScript,
  setUp,
  useTemporaryRepository,
} from "./temporary-worktrees";

const setUpCommand = "pnpm worktree:setup";
const unchanged = {
  DSELLER_WORKTREE: undefined,
  COMPOSE_PROJECT_NAME: undefined,
  COMPOSE_FILE: undefined,
  PORT: undefined,
  API_URL: undefined,
};

function projectOf(worktree: string) {
  return loadSettings(worktree).COMPOSE_PROJECT_NAME;
}

describe("the main checkout", () => {
  const repository = useTemporaryRepository();

  test("keeps its settings, and its .env is not read", () => {
    repository.write("main/.env", "DSELLER_WORKTREE=1\nCOMPOSE_PROJECT_NAME=other\nPORT=1\n");

    expect(loadSettings(repository.main())).toEqual(unchanged);
  });

  test("is also a clone whose .git is a file", () => {
    const clone = repository.path("clone");
    git(repository.main(), "clone", "--quiet", "--separate-git-dir", `${clone}.git`, ".", clone);

    expect(loadSettings(clone)).toEqual(unchanged);
  });

  test("can use a project of its own with a number", () => {
    const shell = { DSELLER_WORKTREE: "4", COMPOSE_PROJECT_NAME: "dseller-story" };

    expect(loadSettings(repository.main(), shell)).toEqual({
      ...unchanged,
      ...shell,
      PORT: "43000",
      API_URL: "http://127.0.0.1:48080",
    });
  });

  test.each([
    ["no project name", { DSELLER_WORKTREE: "4" }],
    ["an empty project name", { DSELLER_WORKTREE: "4", COMPOSE_PROJECT_NAME: "" }],
    ["number 0", { DSELLER_WORKTREE: "0", COMPOSE_PROJECT_NAME: "dseller-story" }],
    ["number 5", { DSELLER_WORKTREE: "5", COMPOSE_PROJECT_NAME: "dseller-story" }],
    ["number 01", { DSELLER_WORKTREE: "01", COMPOSE_PROJECT_NAME: "dseller-story" }],
  ])("stops with %s", (_, shell) => {
    const { status, output } = runScript(repository.main(), "worktree.cjs", { shell });

    expect(status).toBe(1);
    expect(output).toContain("DSELLER_WORKTREE");
  });
});

describe("a worktree that is set up", () => {
  const repository = useTemporaryRepository();

  test("uses its own project, ports and compose.yaml, whatever the shell says", () => {
    const worktree = repository.addReadyWorktree("dseller");
    const own = {
      DSELLER_WORKTREE: "1",
      COMPOSE_PROJECT_NAME: expect.stringMatching(/^dseller-dseller-[0-9a-f]{8}$/),
      COMPOSE_FILE: join(worktree, "compose.yaml"),
      PORT: "13000",
      API_URL: "http://127.0.0.1:18080",
    };

    expect(loadSettings(worktree)).toEqual(own);

    const empty = Object.fromEntries(Object.keys(own).map((name) => [name, ""]));
    expect(loadSettings(worktree, empty)).toEqual(own);

    const ofMainCheckout = {
      DSELLER_WORKTREE: "3",
      COMPOSE_PROJECT_NAME: "dseller",
      COMPOSE_FILE: join(repository.main(), "compose.yaml"),
    };
    expect(loadSettings(worktree, ofMainCheckout)).toEqual(own);
  });

  test("takes PORT and API_URL from the shell", () => {
    const shell = { PORT: "3200", API_URL: "http://127.0.0.1:3102" };

    expect(loadSettings(repository.addReadyWorktree("s012"), shell)).toMatchObject(shell);
  });

  test("is the same one when it is opened through a link", () => {
    const worktree = repository.addReadyWorktree("s012");
    const link = repository.path("link");
    symlinkSync(worktree, link, "junction");

    try {
      expect(loadSettings(link)).toEqual(loadSettings(worktree));
    } finally {
      unlinkSync(link);
    }
  });

  // On other systems, other capitals are another folder.
  test.runIf(process.platform === "win32")("is the same one with other capitals in the path", () => {
    const worktree = repository.addReadyWorktree("s012");

    expect(loadSettings(worktree.toUpperCase())).toEqual(loadSettings(worktree));
  });
});

describe("a worktree that is not set up", () => {
  const repository = useTemporaryRepository();

  test("stops without .env, also in a folder called dseller", () => {
    expectToStop(repository.addWorktree("dseller"));
  });

  test("does not call Docker", () => {
    const { status, output } = runScript(repository.addWorktree("dseller"), "compose.cjs", {
      args: ["version"],
      shell: { DOCKER_HOST: "tcp://127.0.0.1:1" }, // nothing answers there, if the check fails
    });

    expect(status).toBe(1);
    expect(output).toContain(setUpCommand);
    expect(output).not.toContain("Docker Compose");
  });

  test.each([
    ["without a number", (own: string) => own.replace("DSELLER_WORKTREE=1\n", "")],
    ["with an empty number", (own: string) => own.replace("=1\n", "=\n")],
    ["with number 5", (own: string) => own.replace("=1\n", "=5\n")],
    ["without a project name", () => "DSELLER_WORKTREE=1\n"],
    ["with an empty project name", () => "DSELLER_WORKTREE=1\nCOMPOSE_PROJECT_NAME=\n"],
    ["with the main checkout's project", () => "DSELLER_WORKTREE=1\nCOMPOSE_PROJECT_NAME=dseller\n"],
  ])("stops %s in .env", (_, change) => {
    const worktree = repository.addReadyWorktree("s012");
    repository.write("s012/.env", change(readSettingsFile(worktree)));

    expectToStop(worktree);
  });

  test("stops with the .env of another worktree, and the set-up refuses it", () => {
    const copied = readSettingsFile(repository.addReadyWorktree("a/s012"));
    const worktree = repository.addWorktree("b/s012");
    repository.write("b/s012/.env", copied);

    expectToStop(worktree);
    expectSetUpToRefuse(worktree, copied);
  });

  test("stops after it was moved", () => {
    const moved = repository.path("moved");
    renameSync(repository.addReadyWorktree("s012"), moved);

    expectToStop(moved);
  });

  function expectToStop(worktree: string) {
    // The values of the shell do not replace the set-up.
    const shell = { DSELLER_WORKTREE: "1", COMPOSE_PROJECT_NAME: "dseller" };
    const { status, output } = runScript(worktree, "worktree.cjs", { shell });

    expect(status).toBe(1);
    expect(output).toContain(setUpCommand);
  }
});

describe("the set-up", () => {
  const repository = useTemporaryRepository();

  test("writes the settings, and prints the addresses and how to delete the data", () => {
    const worktree = repository.addWorktree("s012");
    const { status, output } = setUp(worktree);
    const project = projectOf(worktree);

    expect(status).toBe(0);
    expect(readSettingsFile(worktree)).toBe(`DSELLER_WORKTREE=1\nCOMPOSE_PROJECT_NAME=${project}\n`);
    expect(output).toContain("http://localhost:13000");
    expect(output).toContain(`docker compose -p ${project} down --volumes`);
  });

  test("changes nothing when it runs again", () => {
    const worktree = repository.addWorktree("s012");
    const first = setUp(worktree);
    const settings = readSettingsFile(worktree);

    const second = setUp(worktree);
    expect(second.status).toBe(0);
    expect(second.stdout).toBe(first.stdout);
    expect(readSettingsFile(worktree)).toBe(settings);
  });

  test("takes the lowest free number, and stops when all four are used", () => {
    const [first, second] = ["a", "b", "c", "d"].map(repository.addReadyWorktree);
    const fifth = repository.addWorktree("e");

    const { status, output } = setUp(fifth);
    expect(status).toBe(1);
    expect(output).toContain("1 to 4");
    expect(existsSync(join(fifth, ".env"))).toBe(false);

    rmSync(second, { recursive: true }); // deleted by hand, so git still lists it
    expect(setUp(fifth).status).toBe(0);
    expect(loadSettings(first).DSELLER_WORKTREE).toBe("1");
    expect(loadSettings(fifth).DSELLER_WORKTREE).toBe("2");
  });

  test.each([
    ["Bán hàng S012", /^dseller-bnhngs012-[0-9a-f]{8}$/],
    ["日本", /^dseller-[0-9a-f]{8}$/],
    ["a".repeat(100), /^dseller-a{30}-[0-9a-f]{8}$/],
  ])("gives the folder %s a valid project name", (folder, name) => {
    expect(projectOf(repository.addReadyWorktree(folder))).toMatch(name);
  });

  test.each([
    ["the same folder name", "a/dseller", "b/dseller"],
    ["folder names that become equal", "sửa", "sữa"],
  ])("gives two worktrees with %s different projects", (_, one, other) => {
    expect(projectOf(repository.addReadyWorktree(one))).not.toBe(projectOf(repository.addReadyWorktree(other)));
  });

  test("leaves a .env that it did not write", () => {
    const own = "SOMETHING=else\n";
    const worktree = repository.addWorktree("s012");
    repository.write("s012/.env", own);

    expectSetUpToRefuse(worktree, own);
  });

  test("refuses the main checkout", () => {
    const { status, output } = setUp(repository.main());

    expect(status).toBe(1);
    expect(output).toContain("main checkout");
    expect(existsSync(join(repository.main(), ".env"))).toBe(false);
  });

  test("shows git's error when the main checkout was moved, and ready worktrees still work", () => {
    const ready = repository.addReadyWorktree("ready");
    const fresh = repository.addWorktree("fresh");
    renameSync(repository.main(), repository.path("moved"));

    const { status, output } = setUp(fresh);
    expect(status).not.toBe(0);
    expect(output).toContain("fatal:"); // the words after it depend on the version of git
    expect(existsSync(join(fresh, ".env"))).toBe(false);
    expect(loadSettings(ready).DSELLER_WORKTREE).toBe("1");
  });
});

function expectSetUpToRefuse(worktree: string, settings: string) {
  const { status, output } = setUp(worktree);

  expect(status).toBe(1);
  expect(output).toContain("Delete it");
  expect(readSettingsFile(worktree)).toBe(settings);
}
