import type { Language } from "@/i18n/languages";
import en from "@/i18n/en.json";
import vi from "@/i18n/vi.json";

/** Vietnamese decides which keys exist, so TypeScript also rejects one that `en.json` misses. */
export type Messages = typeof vi;

const messages: Record<Language, Messages> = { vi, en };

export function messagesFor(language: Language): Messages {
  return messages[language];
}
