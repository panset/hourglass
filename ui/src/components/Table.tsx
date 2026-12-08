// SPDX-License-Identifier: MIT
import type { ReactNode } from "react";
import styles from "./Table.module.css";

export interface Column<T> {
  key: string;
  /** Header text. Leave "" for an action column; it is then announced as `actionLabel`. */
  header: string;
  render: (row: T) => ReactNode;
  align?: "left" | "right";
  /** Keep the cell on one line (names, times); long text is cut with an ellipsis, see `Clip`. */
  nowrap?: boolean;
  /** A CSS width for the column ("176px"). Columns without one share what is left; content that is wider still widens the column. */
  width?: string;
  /** Makes the header a button that sorts by this column. `direction` is the current state of this column only. */
  sort?: { direction: "ascending" | "descending" | "none"; onSort: () => void };
}

export interface TableProps<T> {
  /** Accessible name of the table (every table has one). */
  label: string;
  columns: Column<T>[];
  rows: readonly T[];
  rowKey: (row: T) => string | number;
  /** Shown instead of rows when there are none. */
  emptyMessage?: ReactNode;
  /** Screen-reader name for blank-header columns. */
  actionLabel?: string;
  /** Pin the header row to the top of the viewport while the page scrolls (wide screens only; see Table.module.css). */
  stickyHeader?: boolean;
}

/** Data table inside a horizontal scroller; shows an empty state when `rows` is empty. */
export function Table<T>({
  label,
  columns,
  rows,
  rowKey,
  emptyMessage = "Nothing to show.",
  actionLabel = "Actions",
  stickyHeader = false,
}: TableProps<T>) {
  return (
    <div className={stickyHeader ? `${styles.scroller} ${styles.stickyHead}` : styles.scroller} data-sticky-header={stickyHeader ? "true" : undefined}>
      <table className={styles.table} aria-label={label}>
        <thead>
          <tr>
            {columns.map((c) => (
              <th
                key={c.key}
                scope="col"
                className={c.align === "right" ? styles.right : undefined}
                style={c.width ? { width: c.width } : undefined}
                aria-sort={c.sort?.direction}
              >
                {c.sort ? (
                  <button type="button" className={styles.sortButton} onClick={c.sort.onSort}>
                    {c.header}
                    <span className={styles.sortMark} aria-hidden="true">
                      {c.sort.direction === "ascending" ? "▲" : c.sort.direction === "descending" ? "▼" : ""}
                    </span>
                  </button>
                ) : c.header === "" ? (
                  <span className="sr-only">{actionLabel}</span>
                ) : (
                  c.header
                )}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.length === 0 ? (
            <tr>
              <td className={styles.empty} colSpan={columns.length}>
                {emptyMessage}
              </td>
            </tr>
          ) : (
            rows.map((row) => (
              <tr key={rowKey(row)}>
                {columns.map((c) => (
                  <td key={c.key} className={[c.align === "right" ? styles.right : "", c.nowrap ? styles.nowrap : ""].join(" ").trim() || undefined}>
                    {c.render(row)}
                  </td>
                ))}
              </tr>
            ))
          )}
        </tbody>
      </table>
    </div>
  );
}

/** One-line text cut with an ellipsis when it is too long; the full text is the tooltip. */
export function Clip({ text, max = 28 }: { text: string; max?: number }) {
  return (
    <span className={styles.clip} style={{ maxWidth: `${max}ch` }} title={text}>
      {text}
    </span>
  );
}
