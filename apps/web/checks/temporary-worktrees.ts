import { execFileSync, spawnSync } from "node:child_process";
import { cpSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { beforeEach } from "vitest";
import { useTemporaryFolder } from "./temporary-folder";

const scripts = join(import.meta.dirname, "../../../scripts");
// Git's own variables would lead the tests to another repository, for example in `git rebase --exec`.
const removedFromShell = /^(GIT_|COMPOSE_|DSELLER_WORKTREE$|PORT$|API_URL$)/i;
const cleanShell = Object.fromEntries(
  Object.entries({ ...process.env, LC_ALL: "C" }) // messages of git in English
    .filter(([name]) => !removedFromShell.test(name)),
) as NodeJS.ProcessEnv;
// Also works without a git name and email, as in CI.
const gitSettings = ["user.name=Test", "user.email=test@example.com", "commit.gpgsign=false"];

/** Values of the shell, in addition to a clean one. */
type Shell = Record<string, string>;
type Options = { args?: string[]; shell?: Shell };

/** Gives each test its own repository with a copy of `scripts/`, in the folder `main`. */
export function useTemporaryRepository() {
  const folder = useTemporaryFolder();
  const main = () => join(folder.path(), "main");

  beforeEach(() => {
    cpSync(scripts, join(main(), "scripts"), { recursive: true });
    git(main(), "init", "--quiet");
    git(main(), "add", ".");
    git(main(), "commit", "--quiet", "--message", "Scripts");
  });

  function addWorktree(name: string) {
    const path = join(folder.path(), name);
    git(main(), "worktree", "add", "--quiet", "--detach", path);

    return path;
  }

  return {
    main,
    write: folder.write,
    path: (name: string) => join(folder.path(), name),
    addWorktree,
    /** Adds a worktree that is set up. */
    addReadyWorktree(name: string) {
      const worktree = addWorktree(name);
      const { status, output } = setUp(worktree);
      if (status !== 0) throw new Error(output);

      return worktree;
    },
  };
}

/** Runs `pnpm worktree:setup` in the checkout. */
export function setUp(checkout: string) {
  return runScript(checkout, "worktree-setup.cjs");
}

export function git(folder: string, ...args: string[]) {
  const settings = gitSettings.flatMap((setting) => ["-c", setting]);
  // "pipe" keeps the output of a command that works out of the test report.
  execFileSync("git", [...settings, ...args], { cwd: folder, env: cleanShell, stdio: "pipe" });
}

/** Runs a file of `scripts/` in the checkout. */
export function runScript(checkout: string, script: string, { args = [], shell = {} }: Options = {}) {
  return runNode([join(checkout, "scripts", script), ...args], shell);
}

/** The settings that a program in the checkout has after `loadSettings()`. */
export function loadSettings(checkout: string, shell: Shell = {}) {
  const file = JSON.stringify(join(checkout, "scripts/worktree.cjs"));
  const program = `require(${file}).loadSettings(); console.log(JSON.stringify(process.env))`;
  const { status, stdout, output } = runNode(["--eval", program], shell);
  if (status !== 0) throw new Error(output);

  const { DSELLER_WORKTREE, COMPOSE_PROJECT_NAME, COMPOSE_FILE, PORT, API_URL } = JSON.parse(stdout);

  return { DSELLER_WORKTREE, COMPOSE_PROJECT_NAME, COMPOSE_FILE, PORT, API_URL };
}

export function readSettingsFile(checkout: string) {
  return readFileSync(join(checkout, ".env"), "utf8");
}

/** `stdout` is what the program itself prints. `output` also has errors, and warnings of Node. */
function runNode(args: string[], shell: Shell) {
  const { status, stdout, stderr } = spawnSync(process.execPath, args, {
    env: { ...cleanShell, ...shell },
    encoding: "utf8",
  });

  return { status, stdout, output: stdout + stderr };
}
