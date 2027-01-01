import type { Messages } from "@/i18n/messages";

export type MenuEntry = {
  /** Its text, in the group "menu" of the message files. */
  messageKey: keyof Messages["menu"];
  href: string;
  /** Name of the folder directly under `src/app/[language]`; null for the home page. */
  segment: string | null;
};

/** Add an entry together with its page, so that the menu never links to a missing page. */
export const menuEntries: MenuEntry[] = [{ messageKey: "home", href: "/", segment: null }];
