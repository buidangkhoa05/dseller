import type { Metadata } from "next";
import { cookies } from "next/headers";
import Link from "next/link";
import { RootDocument } from "@/components/root-document";
import { languageCookie, toLanguage, type Language } from "@/i18n/languages";
import { messagesFor } from "@/i18n/messages";

/** Lets this page wait for the cookie, so that the first HTML is complete. */
export const instant = false;

export async function generateMetadata(): Promise<Metadata> {
  const { home, notFound } = messagesFor(await getStoredLanguage());

  return { title: `${notFound.title} - DSeller`, description: home.summary };
}

export default async function GlobalNotFound() {
  const language = await getStoredLanguage();
  const { notFound } = messagesFor(language);

  return (
    <RootDocument language={language}>
      <h1 className="text-xl font-semibold">{notFound.title}</h1>
      <p className="mt-2">{notFound.explanation}</p>
      <p className="mt-4">
        <Link href="/" className="text-primary underline hover:text-primary-hover">
          {notFound.homeLink}
        </Link>
      </p>
    </RootDocument>
  );
}

/** Not `getLanguage()`: an unknown address has no language parameter. */
async function getStoredLanguage(): Promise<Language> {
  const storedCookies = await cookies();

  return toLanguage(storedCookies.get(languageCookie)?.value);
}
