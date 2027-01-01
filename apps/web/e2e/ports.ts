// Not 3000 and 8080, so a running `pnpm dev` is left alone.

/** The web app in front of the real backend. */
export const appPort = 3100;
/** The same build of the web app, in front of the replaceable API. */
export const failingAppPort = 3101;
/** The real backend, see start-api.ts. */
export const realApiPort = 3102;
/** Nothing, or the replaceable API of service-status.spec.ts. */
export const replaceableApiPort = 3103;
