"use client";

import { ErrorMessage } from "@/components/error-message";
import { useLanguage } from "@/i18n/language-provider";

type ErrorPageProps = {
  /** Not shown: Next.js already writes it to the server log or the browser console. */
  error: unknown;
  retry: () => void;
};

/** Replaces a page that fails, inside the layout. */
export default function ErrorPage({ retry }: ErrorPageProps) {
  const { errorPage } = useLanguage().messages;

  return <ErrorMessage messages={errorPage} onTryAgain={retry} />;
}
