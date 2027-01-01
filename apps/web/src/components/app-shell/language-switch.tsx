"use client";

import { useRef } from "react";
import { useLanguage } from "@/i18n/language-provider";
import { languages, type Language } from "@/i18n/languages";

const maxWaitMs = 10_000;

/** Stores the chosen language and reloads the page, which the server then sends in that language. */
export function LanguageSwitch() {
  const { language, messages } = useLanguage();
  const busyUntil = useRef(0);

  async function choose(chosen: Language, pressedAt: number) {
    if (pressedAt < busyUntil.current) return;
    busyUntil.current = pressedAt + maxWaitMs;

    // Also for the selected language: another tab may have stored the other one.
    const isStored = await storeLanguage(chosen);

    if (isStored && chosen !== language) {
      // Stays busy until the new page replaces this one, or until the time is over.
      location.reload();
    } else {
      busyUntil.current = 0;
    }
  }

  return (
    <div role="group" aria-label={messages.shell.language} className="ml-auto flex">
      {languages.map((option) => (
        <button
          key={option}
          type="button"
          aria-pressed={option === language}
          onClick={(event) => choose(option, event.timeStamp)}
          className="size-11 rounded-control hover:bg-surface-muted aria-pressed:bg-menu-current aria-pressed:font-semibold aria-pressed:text-menu-current-text"
        >
          {option.toUpperCase()}
        </button>
      ))}
    </div>
  );
}

/** Returns false for every failure, also when the server does not answer in time. */
async function storeLanguage(language: Language): Promise<boolean> {
  try {
    const response = await fetch(`/language?value=${language}`, {
      method: "POST",
      // The browser finishes the request even when the seller follows a link before the answer.
      keepalive: true,
      signal: AbortSignal.timeout(maxWaitMs),
    });

    return response.ok;
  } catch {
    return false;
  }
}
