// Calls `next` with the same arguments, on the port and with the API of this checkout.
// Not `node --env-file`: Next.js hands that option on in NODE_OPTIONS, where Node refuses it.
import { loadSettings } from "../../scripts/worktree.cjs";

loadSettings();
await import("next/dist/bin/next"); // only now, because Next.js reads the settings at once
