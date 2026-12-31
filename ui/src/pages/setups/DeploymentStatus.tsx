// SPDX-License-Identifier: MIT
// What stands under the badge of the viewer's own hold: the table of UX 2.2 (R1 to R8) and nothing else (DEP-14).
import { formatDateTimeZone } from "../../components";
import { elapsedSince } from "../usage/holdApi";
import type { RowRequest } from "./deploymentApi";
import styles from "./setups.module.css";

interface Line {
  text: string;
  /** Read out in place of `text`. */
  spoken?: string;
  tone?: "failed" | "overdue";
  /** Written by automation: cut to one line, the full text in the tooltip. */
  message?: boolean;
}

const verb = (r: RowRequest) => (r.action === "deploy" ? "Deploy" : "Undeploy");

/** Phase and time of the last update, "Deploy failed · 2 h ago". */
const dated = (text: string, r: RowRequest, tone?: Line["tone"]): Line => {
  const ago = `${elapsedSince(r.updated_at)} ago`;
  return { text: `${text} · ${ago}`, spoken: `${text}, updated ${ago}`, tone };
};
const messageOf = (r: RowRequest): Line[] => (r.message ? [{ text: r.message, message: true }] : []);

/** The lines for the hold's latest request; none in R1 and R8. */
export function statusLines(r: RowRequest | null | undefined): Line[] {
  if (!r) return [];
  switch (r.phase) {
    case "cancelled":
      return r.end_reason === "admin" ? [{ text: `${verb(r)} cancelled by an admin` }] : [];
    case "scheduled":
      return [
        { text: `${verb(r)}s ${formatDateTimeZone(r.run_at ?? "")}` },
        ...(r.action === "undeploy" && r.release_when_deleted ? [{ text: "Then releases the setup" }] : []),
      ];
    case "due":
      if (!r.overdue) return [{ text: `${verb(r)} starting` }];
      return [
        { text: `${verb(r)} overdue`, tone: "overdue" },
        ...(r.run_at ? [{ text: `Was due ${formatDateTimeZone(r.run_at)}` }] : []),
      ];
    case "in_progress":
      return [dated(`${verb(r)} in progress`, r), ...messageOf(r)];
    case "failed":
      return [dated(`${verb(r)} failed`, r, "failed"), ...messageOf(r)];
    case "succeeded": {
      if (r.confirmed) return [];
      const first = dated(`${verb(r)}ed by automation`, r);
      if (r.action === "undeploy" && r.release_when_deleted) return [first, ...messageOf(r), { text: "Releases when the setup is gone" }];
      return [first, ...(r.message ? messageOf(r) : [{ text: "Checking the setup" }])];
    }
    default:
      return [];
  }
}

const sentence = (s: string) => (/[.!?…]$/.test(s) ? s : `${s}.`);

/** The status lines as one button that opens the details (UX 2.3); nothing when there are none. */
export function StatusLines({ request, setup, setupId, onOpen }: { request: RowRequest | null | undefined; setup: string; setupId: number; onOpen: () => void }) {
  const lines = statusLines(request);
  if (lines.length === 0) return null;
  return (
    <button type="button" className={styles.statusLines} data-status={setupId} onClick={onOpen}>
      <span aria-hidden="true">
        {lines.map((l, i) => (
          <span
            key={i}
            className={[
              i === 0 ? styles.statusFirst : "",
              l.message ? styles.statusMessage : "",
              l.tone === "failed" ? styles.statusFailed : l.tone === "overdue" ? styles.statusOverdue : "",
            ]
              .filter(Boolean)
              .join(" ")}
            title={l.message ? l.text : undefined}
          >
            {l.text}
          </span>
        ))}
      </span>
      <span className="sr-only">
        {lines.map((l) => sentence(l.spoken ?? l.text)).join(" ")} Deployment details for {setup}
      </span>
    </button>
  );
}

/** The phase as the page announces it when a refresh changed it (UX 12.5); undefined for one that is not news. */
export function phaseNews(r: RowRequest): string | undefined {
  const what = r.action;
  switch (r.phase) {
    case "due":
      return `${what} ${r.overdue ? "overdue" : "starting"}`;
    case "in_progress":
      return `${what} in progress`;
    case "succeeded":
    case "failed":
      return `${what} ${r.phase}`;
    case "cancelled":
      return r.end_reason === "admin" ? `${what} cancelled by an admin` : undefined;
    default:
      return undefined;
  }
}
