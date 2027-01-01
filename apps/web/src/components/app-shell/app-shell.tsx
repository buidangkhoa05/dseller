"use client";

import Link from "next/link";
import { useEffect, useRef, useState, type ReactNode } from "react";
import { LanguageSwitch } from "@/components/app-shell/language-switch";
import { MenuLinks } from "@/components/app-shell/menu-links";
import { useLanguage } from "@/i18n/language-provider";

const contentId = "content";
const menuId = "main-menu";

/** The layout around every page. Below the `lg` width, a button opens the menu above the content. */
export function AppShell({ children }: { children: ReactNode }) {
  const { shell } = useLanguage().messages;
  const [isOpen, setIsOpen] = useState(false);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const contentRef = useRef<HTMLElement>(null);

  useEffect(() => {
    if (!isOpen) return;

    function closeOnEscape(event: KeyboardEvent) {
      if (event.key !== "Escape") return;

      setIsOpen(false);
      buttonRef.current?.focus();
    }

    document.addEventListener("keydown", closeOnEscape);

    return () => document.removeEventListener("keydown", closeOnEscape);
  }, [isOpen]);

  function goToContent() {
    if (!isOpen) return;

    setIsOpen(false);
    contentRef.current?.focus();
  }

  return (
    <div className="lg:grid lg:grid-cols-[var(--spacing-side-menu)_minmax(0,1fr)]">
      <a
        href={`#${contentId}`}
        className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-20 focus:rounded-control focus:bg-surface focus:px-3 focus:py-2"
      >
        {shell.skipToContent}
      </a>

      <header className="z-10 flex h-top-bar items-center gap-2 border-b border-border bg-surface px-4 lg:sticky lg:top-0 lg:col-span-2">
        <button
          ref={buttonRef}
          type="button"
          aria-label={shell.menuButton}
          aria-expanded={isOpen}
          aria-controls={menuId}
          onClick={() => setIsOpen(!isOpen)}
          className="-ml-3 grid size-11 place-items-center rounded-control hover:bg-surface-muted lg:hidden"
        >
          <MenuIcon />
        </button>
        <Link href="/" onNavigate={goToContent} className="text-lg font-semibold">
          DSeller
        </Link>
        <LanguageSwitch />
      </header>

      <nav
        id={menuId}
        aria-label={shell.mainMenu}
        className={`${isOpen ? "block" : "hidden"} border-b border-border bg-surface lg:sticky lg:top-top-bar lg:block lg:h-[calc(100dvh-var(--spacing-top-bar))] lg:overflow-y-auto lg:border-r lg:border-b-0`}
      >
        <MenuLinks onFollow={goToContent} />
      </nav>

      <main
        ref={contentRef}
        id={contentId}
        tabIndex={-1}
        className="min-w-0 p-4 wrap-break-word -outline-offset-3 lg:scroll-mt-top-bar lg:p-6"
      >
        {children}
      </main>
    </div>
  );
}

function MenuIcon() {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 24 24"
      className="size-5 fill-none stroke-current stroke-2"
      strokeLinecap="round"
    >
      <path d="M4 6h16M4 12h16M4 18h16" />
    </svg>
  );
}
