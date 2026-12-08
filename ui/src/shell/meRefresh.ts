// SPDX-License-Identifier: MIT
// The top bar reads /me every 60 s. A page that has just changed the signed-in person's figures (an assign or take-back
// from their team tokens, an admin grant or monthly-tokens change) calls `notifyMeChanged()` so the bar re-reads at once.
import { useEffect } from "react";

const listeners = new Set<() => void>();

/** Tells every mounted listener (the top bar) that /me may have changed. */
export function notifyMeChanged(): void {
  listeners.forEach((fn) => fn());
}

/** Runs `fn` whenever `notifyMeChanged` is called while the component is mounted. */
export function useOnMeChanged(fn: () => void): void {
  useEffect(() => {
    listeners.add(fn);
    return () => {
      listeners.delete(fn);
    };
  }, [fn]);
}
