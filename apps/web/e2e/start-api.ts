import { spawnSync } from "node:child_process";
import { setTimeout as sleep } from "node:timers/promises";
import { realApiPort } from "./ports";

const container = "dseller-e2e-api";
const publishedPort = `127.0.0.1:${realApiPort}:8080`;
const maxWaitMs = 120_000; // includes compiling the backend with an empty build cache

/**
 * Starts the real backend before the browser tests, and returns the function that removes it after
 * them. It is the service `api` of `compose.yaml`, in a container of its own, so a running
 * `pnpm dev` is left alone. Docker also starts what the service depends on, and that stays.
 *
 * Not a `webServer` in the Playwright configuration: Playwright would stop the Docker command, and
 * the container would stay.
 */
export default async function startApi() {
  removeContainer(); // one may be left from an interrupted run

  try {
    docker("compose", "run", "--detach", "--name", container, "--publish", publishedPort, "api");
    await waitUntilReady();
  } catch (error) {
    // Also when `run` itself fails: with a taken port, Docker leaves a container.
    removeContainer();
    throw error;
  }

  return removeContainer;
}

async function waitUntilReady() {
  const deadline = Date.now() + maxWaitMs;

  while (Date.now() < deadline) {
    if (await isReady()) return;
    await sleep(500);
  }

  docker("logs", container);
  throw new Error(`The backend was not ready after ${maxWaitMs / 1000} seconds. Its log is above.`);
}

async function isReady() {
  try {
    const response = await fetch(`http://127.0.0.1:${realApiPort}/readyz`, {
      signal: AbortSignal.timeout(5_000),
    });

    return response.ok;
  } catch {
    return false;
  }
}

/** Succeeds without a container, too, but Docker then prints that there is none. */
function removeContainer() {
  docker("rm", "--force", container);
}

/** Shows everything that Docker prints. A list of arguments, so that no shell changes them. */
function docker(...args: string[]) {
  const { status, error } = spawnSync("docker", args, { stdio: "inherit" });

  if (error) throw error;
  if (status !== 0) throw new Error(`"docker ${args.join(" ")}" failed. Its output is above.`);
}
