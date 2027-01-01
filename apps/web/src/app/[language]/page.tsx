import { ServiceStatus } from "@/components/service-status";
import { getMessages } from "@/i18n/current-language";

export default async function Home() {
  const { home } = await getMessages();

  return (
    <>
      <h1 className="text-xl font-semibold">DSeller</h1>
      <p className="mt-2">{home.summary}</p>
      <ServiceStatus />
    </>
  );
}
