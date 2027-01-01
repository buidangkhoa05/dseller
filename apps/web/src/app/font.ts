import { Be_Vietnam_Pro } from "next/font/google";

/** Its own file, because the page for a failing layout needs the font without the layout. */
export const beVietnamPro = Be_Vietnam_Pro({
  subsets: ["latin", "vietnamese"],
  weight: ["400", "600"],
  variable: "--font-be-vietnam-pro",
});
