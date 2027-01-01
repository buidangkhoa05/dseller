import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = {
  title: "Không tìm thấy trang - DSeller",
};

export default function NotFound() {
  return (
    <>
      <h1 className="text-xl font-semibold">Không tìm thấy trang</h1>
      <p className="mt-2">Địa chỉ này không đúng hoặc trang không còn nữa.</p>
      <p className="mt-4">
        <Link href="/" className="text-primary underline hover:text-primary-hover">
          Về trang chủ
        </Link>
      </p>
    </>
  );
}
