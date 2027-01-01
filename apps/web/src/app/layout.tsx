import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "DSeller",
  description: "Chuẩn bị sản phẩm một lần, đăng bán trên nhiều sàn.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="vi">
      <body>{children}</body>
    </html>
  );
}
