import { TryAgainButton } from "@/components/try-again-button";
import type { Messages } from "@/i18n/messages";

type ErrorMessageProps = {
  messages: Messages["errorPage"];
  onTryAgain: () => void;
};

/** What both error pages say. Without the language provider, which may be what failed. */
export function ErrorMessage({ messages, onTryAgain }: ErrorMessageProps) {
  return (
    <div role="alert">
      <h1 className="text-xl font-semibold">{messages.title}</h1>
      <p className="mt-2 mb-4">{messages.explanation}</p>
      <TryAgainButton label={messages.tryAgain} onPress={onTryAgain} />
    </div>
  );
}
