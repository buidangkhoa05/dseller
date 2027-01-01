import type { Metadata } from "next";
import { Be_Vietnam_Pro } from "next/font/google";
import { AppShell } from "@/components/app-shell/app-shell";
import "./globals.css";

const beVietnamPro = Be_Vietnam_Pro({
  subsets: ["latin", "vietnamese"],
  weight: ["400", "600"],
  variable: "--font-be-vietnam-pro",
});

export const metadata: Metadata = {
  title: "DSeller",
  description: "Chuẩn bị sản phẩm một lần, đăng bán trên nhiều sàn.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="vi" className={beVietnamPro.variable}>
      <body>
        <AppShell>{children}</AppShell>
      </body>
    </html>
  );
}
