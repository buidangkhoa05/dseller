export const languages = ["vi", "en"] as const;

export type Language = (typeof languages)[number];

const defaultLanguage: Language = "vi";

export const languageCookie = "dseller-language";

/** Turns anything unknown, such as a damaged cookie, into the default language. */
export function toLanguage(value: string | undefined): Language {
  return languages.find((language) => language === value) ?? defaultLanguage;
}
