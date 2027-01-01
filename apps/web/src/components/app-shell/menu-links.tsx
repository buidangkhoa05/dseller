"use client";

import Link from "next/link";
import { useSelectedLayoutSegment } from "next/navigation";
import { Suspense } from "react";
import { menuEntries } from "@/components/app-shell/menu-entries";
import { useLanguage } from "@/i18n/language-provider";

type MenuLinksProps = {
  onFollow: () => void;
};

/** The current page is unknown while Next.js prepares a page with a parameter in its address. */
export function MenuLinks({ onFollow }: MenuLinksProps) {
  return (
    <Suspense fallback={<MenuList onFollow={onFollow} />}>
      <MarkedMenuList onFollow={onFollow} />
    </Suspense>
  );
}

function MarkedMenuList({ onFollow }: MenuLinksProps) {
  // Not usePathname(): it shows the internal address when Next.js rewrites a request.
  const currentSegment = useSelectedLayoutSegment();

  return <MenuList onFollow={onFollow} currentSegment={currentSegment} />;
}

type MenuListProps = MenuLinksProps & {
  /** Undefined when unknown; null is the home page. */
  currentSegment?: string | null;
};

function MenuList({ onFollow, currentSegment }: MenuListProps) {
  const { menu } = useLanguage().messages;

  return (
    <ul className="p-2">
      {menuEntries.map(({ messageKey, href, segment }) => (
        <li key={href}>
          <Link
            href={href}
            onNavigate={onFollow}
            aria-current={segment === currentSegment ? "page" : undefined}
            className="flex min-h-11 items-center rounded-control px-3 hover:bg-surface-muted aria-[current=page]:bg-menu-current aria-[current=page]:font-semibold aria-[current=page]:text-menu-current-text"
          >
            {menu[messageKey]}
          </Link>
        </li>
      ))}
    </ul>
  );
}
