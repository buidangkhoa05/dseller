import type { Ref } from "react";

type TryAgainButtonProps = {
  label: string;
  onPress: () => void;
  /** Looks and sounds disabled. Not `disabled`, because the button would lose the focus. */
  isBusy?: boolean;
  ref?: Ref<HTMLButtonElement>;
};

export function TryAgainButton({ label, onPress, isBusy = false, ref }: TryAgainButtonProps) {
  return (
    <button
      ref={ref}
      type="button"
      aria-disabled={isBusy}
      onClick={onPress}
      className="min-h-11 rounded-control border border-primary-border bg-surface px-4 font-semibold text-primary hover:bg-primary-soft aria-disabled:border-border aria-disabled:bg-surface-muted aria-disabled:text-text-muted"
    >
      {label}
    </button>
  );
}
