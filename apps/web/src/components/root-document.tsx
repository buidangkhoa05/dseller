import { Be_Vietnam_Pro } from "next/font/google";
import type { ReactNode } from "react";
import "@/app/globals.css";
import { AppShell } from "@/components/app-shell/app-shell";
import { LanguageProvider } from "@/i18n/language-provider";
import type { Language } from "@/i18n/languages";
import { messagesFor } from "@/i18n/messages";

const beVietnamPro = Be_Vietnam_Pro({
  subsets: ["latin", "vietnamese"],
  weight: ["400", "600"],
  variable: "--font-be-vietnam-pro",
});

type RootDocumentProps = {
  language: Language;
  children: ReactNode;
};

/** The whole document around a page. The not-found page needs it too, because it has no layout. */
export function RootDocument({ language, children }: RootDocumentProps) {
  return (
    <html lang={language} className={beVietnamPro.variable}>
      <body>
        <LanguageProvider language={language} messages={messagesFor(language)}>
          <AppShell>{children}</AppShell>
        </LanguageProvider>
      </body>
    </html>
  );
}
