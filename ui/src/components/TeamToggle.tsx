// SPDX-License-Identifier: MIT
import { plural, possessive } from "../lib/team";
import styles from "./TeamToggle.module.css";

export interface TeamToggleProps {
  /** The manager's display name. */
  name: string;
  open: boolean;
  /** People directly under the manager; the control is for a manager with at least one. */
  directReports: number;
  onToggle: () => void;
}

/** Opens or closes one manager's tree: a bordered chevron box plus "3 direct reports", one button. Shared by My team and Teams. */
export function TeamToggle({ name, open, directReports, onToggle }: TeamToggleProps) {
  const label = `${open ? "Hide" : "Show"} ${possessive(name)} team`;
  return (
    <button type="button" className={styles.toggle} aria-expanded={open} aria-label={label} title={label} onClick={onToggle}>
      <span className={styles.box} aria-hidden="true">
        <svg className={`${styles.chevron} ${open ? styles.open : ""}`} width="16" height="16" viewBox="0 0 16 16" focusable="false">
          <path d="M5.5 3 10.5 8 5.5 13" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
      </span>
      <span className={styles.count}>{plural(directReports, "direct report")}</span>
    </button>
  );
}
