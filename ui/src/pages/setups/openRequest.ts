// SPDX-License-Identifier: MIT
// What an open request means for the hold's badge, for Transfer and for Release. Setups and My usage share it, so that the
// two pages never say different things (DEP-7, DEP-19, DEP-20; UX 8).
import { formatDateTimeZone } from "../../components";
import type { Hold, Setup } from "../usage/holdApi";
import type { RowRequest } from "./deploymentApi";

export type OpenRequest = NonNullable<Hold["open_request"]>;

/** The request on a Setups row while it is open. */
export function openRequestOf(r: RowRequest | null | undefined): OpenRequest | undefined {
  return r && (r.phase === "scheduled" || r.phase === "due" || r.phase === "in_progress") ? { action: r.action, phase: r.phase, run_at: r.run_at } : undefined;
}
export const openRequestOfSetup = (s: Setup | undefined) => openRequestOf(s?.automation?.request);

/** A deploy that is due (starting or overdue) or in progress: automation may be at work on the setup. */
export const isDeploying = (r: OpenRequest | undefined): boolean => r?.action === "deploy" && r.phase !== "scheduled";

/**
 * The badge of a held setup that is not deployed. "deploying" is said only while automation deploys when the viewer has
 * automated deployment or an open request there (`automated`); everywhere else it is as it always was.
 */
export const acquiredText = (automated: boolean, r: OpenRequest | undefined): string =>
  !automated || isDeploying(r) ? "Acquired · deploying" : "Acquired";

/** In the owner's Transfer dialog: what becomes of the request (UX 8.1). */
export function transferNote(setup: string, r: OpenRequest): string {
  switch (r.phase) {
    case "scheduled":
      return `${setup} is scheduled to ${r.action} ${formatDateTimeZone(r.run_at ?? "")}. If the transfer is accepted first, that request is cancelled. If not, it still runs at its time.`;
    case "due":
      return `${r.action === "deploy" ? "A deployment" : "An undeploy"} of ${setup} is starting. The request is cancelled when the transfer is accepted.`;
    case "in_progress":
      return `Automation is ${r.action}ing ${setup} now. The request is closed when the transfer is accepted, but automation may still finish it.`;
  }
}

/** The toast after a release: what happened to the hold and to its open request (UX 8.2). */
export function releasedText(setup: string, pending: boolean, r: OpenRequest | undefined): string {
  if (pending) {
    const text = `Release requested for ${setup}. It completes when the setup is torn down.`;
    return r && r.phase !== "in_progress" ? `${text} Its request was cancelled.` : text; // one in progress runs on
  }
  if (!r) return `Released ${setup}.`;
  return r.phase === "scheduled"
    ? `Released ${setup}. Its request was cancelled.`
    : `Released ${setup}. Its request was closed. Automation may still finish it.`;
}
