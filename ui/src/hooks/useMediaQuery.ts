// SPDX-License-Identifier: MIT
import { useEffect, useState } from "react";

const query = (q: string) => (typeof window.matchMedia === "function" ? window.matchMedia(q) : undefined);

/**
 * Whether the media query matches, kept current as the window changes. False where matchMedia does
 * not exist. For what CSS cannot do alone: leaving an element out of the page, so that, for
 * example, an image a narrow screen never shows is never downloaded either.
 */
export function useMediaQuery(q: string): boolean {
  const [matches, setMatches] = useState(() => query(q)?.matches ?? false);
  useEffect(() => {
    const mq = query(q);
    if (!mq) return;
    const update = () => setMatches(mq.matches);
    update();
    mq.addEventListener("change", update);
    return () => mq.removeEventListener("change", update);
  }, [q]);
  return matches;
}
