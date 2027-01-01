export type MenuEntry = {
  label: string;
  href: string;
  /** Name of the folder directly under `src/app`; null for the home page. */
  segment: string | null;
};

/** Add an entry together with its page, so that the menu never links to a missing page. */
export const menuEntries: MenuEntry[] = [{ label: "Trang chủ", href: "/", segment: null }];
