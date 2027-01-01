import { NextResponse, type NextRequest } from "next/server";
import { languageCookie, toLanguage } from "@/i18n/languages";

/**
 * Sends every address to the page that is prepared in the seller's language: `/` becomes `/vi` or
 * `/en`, without changing the address in the browser. A typed `/en` becomes `/en/en`, which does
 * not exist, so each page has one address.
 */
export function proxy(request: NextRequest): NextResponse {
  if (storesLanguage(request)) return NextResponse.next();

  const url = request.nextUrl.clone();
  const language = toLanguage(request.cookies.get(languageCookie)?.value);
  url.pathname = `/${language}${url.pathname}`;

  const response = NextResponse.rewrite(url);
  // Next.js would allow caches to keep the page, and they do not know the language.
  response.headers.set("Cache-Control", "private, no-store");

  return response;
}

function storesLanguage(request: NextRequest): boolean {
  return request.method === "POST" && request.nextUrl.pathname === "/language";
}

export const config = { matcher: ["/((?!_next/).*)"] };
