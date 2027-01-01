import type { Metadata } from "next";
import { RootDocument } from "@/components/root-document";
import { getLanguage, getMessages } from "@/i18n/current-language";
import { languages } from "@/i18n/languages";

export function generateStaticParams() {
  return languages.map((language) => ({ language }));
}

export async function generateMetadata(): Promise<Metadata> {
  const { home } = await getMessages();

  return { title: "DSeller", description: home.summary };
}

export default async function RootLayout({ children }: LayoutProps<"/[language]">) {
  return <RootDocument language={await getLanguage()}>{children}</RootDocument>;
}
