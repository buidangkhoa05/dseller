import { loadSettings } from "../../../scripts/worktree.cjs";

// Also stops the tests in a worktree that is not set up, before they touch a container.
loadSettings();

// Not 3000 and 8080, so a running `pnpm dev` is left alone.

/** The web app in front of the real backend. */
export const appPort = portOfThisCheckout(3100);
/** The same build of the web app, in front of the replaceable API. */
export const failingAppPort = portOfThisCheckout(3101);
/** The real backend, see start-api.ts. */
export const realApiPort = portOfThisCheckout(3102);
/** Nothing, or the replaceable API of service-status.spec.ts. */
export const replaceableApiPort = portOfThisCheckout(3103);

/** The container of the real backend. Each worktree has its own. */
export const apiContainer = `${process.env.COMPOSE_PROJECT_NAME || "dseller"}-e2e-api`;

/** In a worktree, its number comes before the port, as in `compose.yaml`. */
function portOfThisCheckout(port: number) {
  return Number(`${process.env.DSELLER_WORKTREE ?? ""}${port}`);
}
