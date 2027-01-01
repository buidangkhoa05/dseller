import { NextResponse, type NextRequest } from "next/server";
import { languageCookie, languages } from "@/i18n/languages";

const oneYearInSeconds = 365 * 24 * 60 * 60;

/** Stores the chosen language, as in `POST /language?value=en`. */
export function POST(request: NextRequest): NextResponse {
  const value = request.nextUrl.searchParams.get("value");
  const language = languages.find((known) => known === value);
  if (!language) return new NextResponse(null, { status: 400 });

  const response = new NextResponse(null, { status: 204 });
  // Set here and not by a script: Safari deletes a script's cookies after 7 days without a visit.
  response.cookies.set(languageCookie, language, {
    path: "/",
    maxAge: oneYearInSeconds,
    sameSite: "lax",
    httpOnly: true,
  });

  return response;
}
