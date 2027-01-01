import { language } from "next/root-params";
import { toLanguage, type Language } from "@/i18n/languages";
import { messagesFor, type Messages } from "@/i18n/messages";

/** The language of the page being prepared. Only for server components: others use `useLanguage()`. */
export async function getLanguage(): Promise<Language> {
  return toLanguage(await language());
}

export async function getMessages(): Promise<Messages> {
  return messagesFor(await getLanguage());
}
