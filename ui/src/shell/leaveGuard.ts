// SPDX-License-Identifier: MIT
// A page with changes that are not saved asks before a link of the top bar, or one of its own, drops them. Links call
// `askBeforeLeaving`; there is no router blocker, so the browser's Back button and Sign out do not ask.
import { useEffect, type MouseEvent } from "react";

let ask: ((to: string) => void) | undefined;

/** While `active`, a click on a guarded link calls `onAsk` with its path instead of following it. Closing or reloading the tab gives the browser's own warning. */
export function useLeaveGuard(active: boolean, onAsk: (to: string) => void): void {
  useEffect(() => {
    if (!active) return;
    ask = onAsk;
    const warn = (e: BeforeUnloadEvent) => {
      e.preventDefault();
      e.returnValue = ""; // browsers before 2024 go by this
    };
    window.addEventListener("beforeunload", warn);
    return () => {
      if (ask === onAsk) ask = undefined;
      window.removeEventListener("beforeunload", warn);
    };
  }, [active, onAsk]);
}

/** The click handler of a guarded link. A click that opens another tab leaves nothing, so it does not ask. */
export function askBeforeLeaving(e: MouseEvent, to: string): void {
  if (!ask || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
  e.preventDefault();
  ask(to);
}
