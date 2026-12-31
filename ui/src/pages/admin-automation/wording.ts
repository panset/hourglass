// SPDX-License-Identifier: MIT
// The words of the Automation page (UX 9 and 10.6), apart from the drawing.
import type { BadgeTone } from "../../components";
import type { AutomationCall, AutomationRequest, AutomationStatus } from "./api";

export type Reason = NonNullable<AutomationCall["reason"]>;

const REASONS: Record<Reason, { text: string; advice: string }> = {
  unreachable: { text: "Could not connect.", advice: "Check the URL in the config file and that automation is running." },
  timeout: { text: "No answer within 30 seconds.", advice: "Automation must answer first and do the work afterwards." },
  certificate: { text: "The certificate was not accepted.", advice: "Check the certificate at the receiver's URL." },
  status: { text: "It answered with {status}.", advice: "Check automation's log." },
  invalid_reply: { text: "It answered, but not with a decision.", advice: "The answer must be the JSON in the integration guide." },
};

/** Why a call was not delivered and what to do. `status` is "HTTP 502" or the like. */
export function notDelivered(reason: Reason | null, status: string | null): { text: string; advice: string } {
  const r = REASONS[reason ?? "unreachable"];
  return { text: r.text.replace("{status}", status ?? "an error"), advice: r.advice };
}

/** What the setting needs before it can leave Off, and the test request before it can be sent; undefined when nothing is missing. */
export function missingText(s: Pick<AutomationStatus, "form" | "receiver">): string | undefined {
  if (!s.form.saved && !s.receiver.configured) return "Save a form and configure a receiver first.";
  if (!s.form.saved) return "Save a form first.";
  return s.receiver.configured ? undefined : "Configure a receiver first.";
}

export const seconds = (ms: number): string => `${(ms / 1000).toFixed(1)} s`;

export function callName(c: AutomationCall): string {
  if (c.kind === "test") return "Test";
  if (c.kind === "change") return `Change ${c.action}`;
  return c.action === "deploy" ? "Deploy" : "Undeploy";
}

export function callOutcome(c: AutomationCall): string {
  if (c.outcome === "accepted") return `Accepted in ${seconds(c.duration_ms)}`;
  if (c.outcome === "refused") return c.message ? `Refused: ${c.message}` : "Refused";
  const text = notDelivered(c.reason, c.message).text.replace(/\.$/, "");
  return `Not delivered: ${text.charAt(0).toLowerCase()}${text.slice(1)}`;
}

// What needs an admin comes first (UX 9.5).
const STATUSES = ["Overdue", "Failed", "In progress", "Starting", "Scheduled", "Succeeded", "Cancelled"] as const;
export type RequestStatus = (typeof STATUSES)[number];

export function requestStatus(r: AutomationRequest): RequestStatus {
  switch (r.phase) {
    case "due":
      return r.overdue ? "Overdue" : "Starting";
    case "scheduled":
      return "Scheduled";
    case "in_progress":
      return "In progress";
    case "succeeded":
      return "Succeeded";
    case "failed":
      return "Failed";
    case "cancelled":
      return "Cancelled";
  }
}
export const statusRank = (r: AutomationRequest): number => STATUSES.indexOf(requestStatus(r));
export const statusTone = (s: RequestStatus): BadgeTone => (s === "Overdue" ? "amber" : s === "Failed" ? "red" : "grey");

/** Who or why, under a Cancelled badge. Nothing for a request that a change replaced. */
export function cancelledBy(r: AutomationRequest): string | undefined {
  switch (r.end_reason) {
    case "holder":
      return "By the holder";
    case "admin":
      return r.end_note ? `By an admin: ${r.end_note}` : "By an admin";
    case "hold_released":
      return "The hold was released";
    case "hold_transferred":
      return "The hold was transferred";
    case "hold_releasing":
      return "A release was requested";
    default:
      return undefined;
  }
}

/** The time the table shows, and whether its age follows. */
export function requestTime(r: AutomationRequest): { iso: string; age: boolean } {
  if (r.phase === "scheduled") return { iso: r.run_at ?? r.updated_at, age: false };
  if (r.phase === "due") return { iso: r.due_at ?? r.updated_at, age: true };
  return { iso: r.updated_at, age: r.phase !== "cancelled" };
}
