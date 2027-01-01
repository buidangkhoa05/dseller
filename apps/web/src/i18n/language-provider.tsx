"use client";

import { createContext, useContext, type ReactNode } from "react";
import type { Language } from "@/i18n/languages";
import type { Messages } from "@/i18n/messages";

type LanguageContextValue = {
  language: Language;
  messages: Messages;
};

const LanguageContext = createContext<LanguageContextValue | null>(null);

type LanguageProviderProps = LanguageContextValue & { children: ReactNode };

/** Gets the messages from the server, so that the browser loads only the chosen language. */
export function LanguageProvider({ language, messages, children }: LanguageProviderProps) {
  return <LanguageContext value={{ language, messages }}>{children}</LanguageContext>;
}

/** The language and its messages, for client components. */
export function useLanguage(): LanguageContextValue {
  const value = useContext(LanguageContext);
  if (!value) throw new Error("useLanguage needs a LanguageProvider");

  return value;
}
