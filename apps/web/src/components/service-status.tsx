"use client";

import { useEffect, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { TryAgainButton } from "@/components/try-again-button";
import { useLanguage } from "@/i18n/language-provider";
import type { Messages } from "@/i18n/messages";
import { getReadiness, type ApiResult } from "@/lib/api/client";
import { messageKeyFor } from "@/lib/api/problem";

/** Otherwise nobody notices that "try again" did something when it fails again at once. */
const minRepeatedCheckMs = 1_000;

type Result = ApiResult<unknown>;

/** Tells whether DSeller is available, and lets the seller check again after a failure. */
export function ServiceStatus() {
  const { messages } = useLanguage();
  const [result, setResult] = useState<Result | null>(null); // null while checking
  const [attempt, setAttempt] = useState(1);
  const textRef = useRef<HTMLParagraphElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    let isCurrent = true;

    async function check() {
      const minWaitMs = attempt > 1 ? minRepeatedCheckMs : 0;
      const [answer] = await Promise.all([getReadiness(), wait(minWaitMs)]);
      if (!isCurrent) return;

      const button = buttonRef.current;
      const hadFocus = button !== null && button === document.activeElement;
      // Draws at once, so that the text already tells the result when it gets the focus.
      flushSync(() => setResult(answer));
      if (answer.ok && hadFocus) textRef.current?.focus();
    }

    void check();

    return () => {
      isCurrent = false;
      setResult(null);
    };
  }, [attempt]);

  // Next.js can hide a page and show it again. That is a first check, not a repeated one.
  useEffect(() => () => setAttempt(1), []);

  function checkAgain() {
    if (!result) return;

    // Here, not only in the cleanup above: that runs too late for a quick second press.
    setResult(null);
    // Not `(n) => n + 1`: presses before the next drawing count as one.
    setAttempt(attempt + 1);
  }

  const hasButton = result ? !result.ok : attempt > 1;

  return (
    <div className="mt-4 flex flex-col items-start gap-2">
      <p ref={textRef} role="status" tabIndex={-1} className={colourOf(result)}>
        {textOf(result, messages)}
      </p>
      {hasButton && (
        <TryAgainButton
          ref={buttonRef}
          label={messages.serviceStatus.tryAgain}
          isBusy={!result}
          onPress={checkAgain}
        />
      )}
    </div>
  );
}

function textOf(result: Result | null, messages: Messages): string {
  if (!result) return messages.serviceStatus.checking;
  if (result.ok) return messages.serviceStatus.available;

  return messages.apiProblem[messageKeyFor(result.problem)];
}

function colourOf(result: Result | null): string {
  if (!result) return "text-text-muted";
  if (result.ok) return "text-success";

  return messageKeyFor(result.problem) === "unavailable" ? "text-warning" : "text-danger";
}

function wait(ms: number) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}
