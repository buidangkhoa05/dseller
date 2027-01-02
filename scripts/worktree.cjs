// Keeps the git worktrees on one computer apart: each has its own Compose project and ports.
// See docs/development/local-environment.md. CommonJS, because Playwright loads it, too.
const { createHash } = require("node:crypto");
const { existsSync, readFileSync, realpathSync, statSync } = require("node:fs");
const { basename, join } = require("node:path");
const { parseEnv } = require("node:util");

// As the disk spells it, so that capitals or links in the typed path do not matter.
const root = realpathSync.native(join(__dirname, ".."));

/**
 * Puts the project and the ports of this checkout into `process.env`, for this process and the
 * programs it starts. Ends the process when a worktree is not set up.
 */
function loadSettings() {
  if (isWorktree()) {
    loadWorktreeSettings();
  } else {
    checkShell();
  }

  const number = process.env.DSELLER_WORKTREE;
  if (number) {
    // A value from the shell wins: the browser tests start the web app with their own.
    process.env.PORT ||= `${number}3000`;
    process.env.API_URL ||= `http://127.0.0.1:${number}8080`;
  }
}

/** Replaces the values of the shell, which could lead to the containers of another checkout. */
function loadWorktreeSettings() {
  const settings = readSettings(root);
  if (!belongsToThisFolder(settings)) {
    stop("This git worktree is not set up, or its .env was made for another folder. Run: pnpm worktree:setup");
  }

  process.env.DSELLER_WORKTREE = settings.DSELLER_WORKTREE;
  process.env.COMPOSE_PROJECT_NAME = settings.COMPOSE_PROJECT_NAME;
  process.env.COMPOSE_FILE = join(root, "compose.yaml");
}

/** Only for the main checkout and clones, where a number moves the ports of a second project. */
function checkShell() {
  const { DSELLER_WORKTREE: number, COMPOSE_PROJECT_NAME: project } = process.env;
  if (number && !(isNumber(number) && project)) {
    stop("DSELLER_WORKTREE must be 1 to 4, and needs a COMPOSE_PROJECT_NAME. Set both or none.");
  }
}

function isWorktree() {
  const gitFile = join(root, ".git");

  return (
    Boolean(statSync(gitFile, { throwIfNoEntry: false })?.isFile()) &&
    readFileSync(gitFile, "utf8").includes("/worktrees/")
  );
}

/** The settings in the `.env` of a checkout. Empty without the file. */
function readSettings(folder) {
  const file = join(folder, ".env");

  return existsSync(file) ? parseEnv(readFileSync(file, "utf8")) : {};
}

function belongsToThisFolder({ DSELLER_WORKTREE, COMPOSE_PROJECT_NAME }) {
  return isNumber(DSELLER_WORKTREE) && COMPOSE_PROJECT_NAME === projectName();
}

/** From 1 to 4: with a higher number, the ports would be in the range that Windows uses itself. */
function isNumber(value) {
  return /^[1-4]$/.test(value);
}

/** The hash of the full path keeps worktrees with the same folder name apart. */
function projectName() {
  const folder = basename(root).toLowerCase().replaceAll(/[^a-z0-9]/g, "").slice(0, 30);
  const hash = createHash("sha256").update(root).digest("hex").slice(0, 8);

  return folder ? `dseller-${folder}-${hash}` : `dseller-${hash}`;
}

function stop(message) {
  console.error(message);
  process.exit(1);
}

module.exports = {
  root,
  loadSettings,
  isWorktree,
  readSettings,
  belongsToThisFolder,
  projectName,
  stop,
};

// As a program, it only makes the check.
if (require.main === module) loadSettings();
