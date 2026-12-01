// SPDX-License-Identifier: MIT
import type { ReactNode } from "react";
import styles from "./SplitPage.module.css";

/**
 * The two-column public page (docs/design/login-page-ux.md, section 1): the controls in a 400 px
 * block on the left, which is the page's main landmark, and a decorative panel on the right from
 * 960 px up. Below that it is one column and the panel is not drawn. It knows nothing about
 * sign-in, so another public page can use it later.
 */
export function SplitPage({ art, children }: { art: ReactNode; children: ReactNode }) {
  return (
    <div className={styles.split}>
      <main className={styles.side}>
        <div className={styles.content}>{children}</div>
      </main>
      <div className={styles.art} aria-hidden="true">
        <div className={styles.box}>{art}</div>
      </div>
    </div>
  );
}

/** The width from which SplitPage has two columns. Keep in step with the media query in SplitPage.module.css. */
export const SPLIT_QUERY = "(min-width: 960px)";
