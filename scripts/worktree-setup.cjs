// `pnpm worktree:setup`: gives this git worktree its own ports, containers and data.
const { execFileSync } = require("node:child_process");
const { existsSync, writeFileSync } = require("node:fs");
const { join } = require("node:path");
const {
  root,
  isWorktree,
  readSettings,
  belongsToThisFolder,
  projectName,
  stop,
} = require("./worktree.cjs");

const settingsFile = join(root, ".env");

if (!isWorktree()) {
  stop("This is the main checkout. It needs no set-up: only git worktrees do.");
}

if (!existsSync(settingsFile)) {
  writeSettings();
} else if (!belongsToThisFolder(readSettings(root))) {
  stop(`${settingsFile} was not made for this folder. Delete it and run this command again.`);
}

printSummary(readSettings(root));

function writeSettings() {
  const number = lowestFreeNumber();

  writeFileSync(
    settingsFile,
    `DSELLER_WORKTREE=${number}\nCOMPOSE_PROJECT_NAME=${projectName()}\n`,
  );
}

function lowestFreeNumber() {
  const used = worktreeFolders().map((folder) => readSettings(folder).DSELLER_WORKTREE);
  const free = ["1", "2", "3", "4"].find((number) => !used.includes(number));
  if (!free) {
    stop("Other worktrees use all numbers from 1 to 4. Remove one that is no longer needed.");
  }

  return free;
}

/** Git also lists folders that were deleted by hand. They have no settings, so they do not count. */
function worktreeFolders() {
  const list = execFileSync("git", ["worktree", "list", "--porcelain"], {
    cwd: root,
    encoding: "utf8",
  });

  return [...list.matchAll(/^worktree (.+)$/gm)].map(([, folder]) => folder);
}

function printSummary({ DSELLER_WORKTREE: number, COMPOSE_PROJECT_NAME: project }) {
  console.log(`This is worktree ${number}, with the Compose project ${project}.

  Web app          http://localhost:${number}3000
  API              http://127.0.0.1:${number}8080
  PostgreSQL       127.0.0.1:${number}5433
  Storage          http://127.0.0.1:${number}9000, console http://127.0.0.1:${number}9001
  Browser tests    ports ${number}3100 to ${number}3103

To delete its containers and data, run this outside every checkout:

  docker compose -p ${project} down --volumes`);
}
