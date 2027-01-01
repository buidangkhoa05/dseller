import { NextResponse, type NextRequest } from "next/server";
import { languageCookie, toLanguage } from "@/i18n/languages";

const defaultApiUrl = "http://127.0.0.1:8080";
const apiPrefix = "/api";

/**
 * Forwards `/api` to the backend, and sends every other address to the page that is prepared in
 * the seller's language: `/` becomes `/vi` or `/en`, without changing the address in the browser. A
 * typed `/en` becomes `/en/en`, which does not exist, so each page has one address.
 */
export function proxy(request: NextRequest): NextResponse {
  if (storesLanguage(request)) return NextResponse.next();

  const target = isForApi(request) ? apiAddress(request) : pageAddress(request);
  const response = NextResponse.rewrite(target);
  // Next.js would allow caches to keep the page, and they do not know the language.
  response.headers.set("Cache-Control", "private, no-store");

  return response;
}

function storesLanguage(request: NextRequest): boolean {
  return request.method === "POST" && request.nextUrl.pathname === "/language";
}

function isForApi({ nextUrl: { pathname } }: NextRequest): boolean {
  return pathname === apiPrefix || pathname.startsWith(`${apiPrefix}/`);
}

/** `/api/readyz` becomes `/readyz` on the backend. Throws when `API_URL` is no address. */
function apiAddress({ nextUrl }: NextRequest): URL {
  // `||`, because an empty setting means the default, too.
  const target = new URL(process.env.API_URL || defaultApiUrl);
  // Set as parts: in `new URL(path, base)`, a path such as `//example.com` chooses another server.
  target.pathname = nextUrl.pathname.slice(apiPrefix.length);
  target.search = nextUrl.search;

  return target;
}

function pageAddress(request: NextRequest): URL {
  const target = request.nextUrl.clone();
  const language = toLanguage(request.cookies.get(languageCookie)?.value);
  target.pathname = `/${language}${target.pathname}`;

  return target;
}

export const config = { matcher: ["/((?!_next/).*)"] };
