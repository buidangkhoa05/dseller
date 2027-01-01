"use client";

import { beVietnamPro } from "@/app/font";
import "@/app/globals.css";
import { ErrorMessage } from "@/components/error-message";
import { errorPage } from "@/i18n/vi.json";

/**
 * Replaces the whole document when the layout fails. Always in Vietnamese and without the language
 * provider, because finding the language may be what failed.
 */
export default function GlobalError() {
  return (
    <html lang="vi" className={beVietnamPro.variable}>
      <body>
        <title>{`${errorPage.title} - DSeller`}</title>
        <main className="p-4 lg:p-6">
          <ErrorMessage messages={errorPage} onTryAgain={() => location.reload()} />
        </main>
      </body>
    </html>
  );
}
