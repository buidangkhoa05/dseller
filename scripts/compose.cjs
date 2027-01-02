// Calls `docker compose` with the same arguments, and with the project and ports of this checkout.
const { spawn } = require("node:child_process");
const { loadSettings, stop } = require("./worktree.cjs");

loadSettings();

const compose = spawn("docker", ["compose", ...process.argv.slice(2)], { stdio: "inherit" });

compose.on("error", (error) => stop(`Docker could not be started: ${error.message}`));
compose.on("exit", (code) => process.exit(code ?? 1)); // no code when a signal ended it

// Ctrl+C reaches Compose, too. Wait for it, because it stops the containers first.
process.on("SIGINT", () => {});
process.on("SIGTERM", () => compose.kill("SIGTERM"));
