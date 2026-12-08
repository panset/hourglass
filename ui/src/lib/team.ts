// SPDX-License-Identifier: MIT
// Manager roles: who sees what, the words of the vocabulary (UX.md section 1) and the pure helpers the team pages share.
// Nothing here computes a balance: every figure comes from the API. The two exceptions are the previews in the Assign and
// Take back dialogs (`previewAfter`), which show what the person typing is about to do and are never sent.
import type { ActorRelation, Role, Session, TeamLedgerEntry, TeamTokens } from "../api/types";
import { formatMonthStart, formatTokens } from "./format";

const has = (roles: readonly Role[], r: Role) => roles.includes(r);

/** Developer or admin: the people who have tokens of their own (T1, R2). A manager on its own has none. */
export const hasOwnTokenRole = (roles: readonly Role[]): boolean => has(roles, "developer") || has(roles, "admin");
export const hasManagerRole = (roles: readonly Role[]): boolean => has(roles, "manager");

export const sessionHasOwnTokens = (s: Pick<Session, "roles">): boolean => hasOwnTokenRole(s.roles);
export const sessionIsManager = (s: Pick<Session, "roles">): boolean => hasManagerRole(s.roles);

/** Where "/" goes (V4): admin to Setups; else anyone with own tokens to My usage; else a manager-only person to My team. */
export function landingPath(s: Pick<Session, "roles">): string {
  if (has(s.roles, "admin")) return "/setups";
  if (hasOwnTokenRole(s.roles)) return "/usage";
  if (hasManagerRole(s.roles)) return "/team";
  return "/usage";
}

export const plural = (n: number, one: string, many = `${one}s`): string => `${n} ${n === 1 ? one : many}`;

/** "Ana Lead's": a name in the possessive. */
export const possessive = (name: string): string => `${name}'s`;

const MINUS = "−";

/** The last day of a period, from the API's exclusive end instant: "Nov 30" for an end of Dec 1 00:00. */
export function lastDayOf(periodEndsAt: string): string {
  const t = Date.parse(periodEndsAt);
  // The month start's calendar date (formatMonthStart), less one day.
  return Number.isNaN(t) ? "" : formatMonthStart(new Date(t - 24 * 3600_000).toISOString());
}

export type AmountError = "empty" | "nonpositive" | "decimals";

/** Parses what a person typed into an amount of tokens (up to three decimals, above 0, or 0 or more with `allowZero`). */
export function parseAmount(text: string, opts: { allowZero?: boolean } = {}): { ok: true; value: number } | { ok: false; error: AmountError } {
  const t = text.trim().replace(/,/g, "");
  if (!/^-?(\d+\.?\d*|\.\d+)$/.test(t)) return { ok: false, error: "empty" };
  const n = Number(t);
  if (!Number.isFinite(n)) return { ok: false, error: "empty" };
  if (n < 0 || (n === 0 && !opts.allowZero)) return { ok: false, error: "nonpositive" };
  const frac = t.split(".")[1] ?? "";
  if (frac.length > 3) return { ok: false, error: "decimals" };
  return { ok: true, value: n };
}

/** A person's figure after the typed amount, rounded to the three decimals tokens have (display only, never sent). */
export const previewAfter = (left: number, delta: number): number => Math.round((left + delta) * 1000) / 1000;

/** Display fix for a number the API sent with a sign that must read the other way ("taken back" is positive). */
const abs = (n: number) => Math.abs(n);

/**
 * The Team tokens left breakdown (UX 3.1): every non-zero part in a fixed order, "monthly" always, so the parts add up to the value.
 * Returns plain text; each part is one API field.
 */
export function teamBreakdown(parts: TeamTokens["parts"]): string {
  const out: string[] = [`${formatTokens(parts.monthly_tokens)} monthly`];
  const add = (sign: "+" | "−", n: number, label: string) => {
    if (n !== 0) out.push(`${sign} ${formatTokens(abs(n))} ${label}`);
  };
  add("+", parts.assigned_to_owner_tokens, "assigned to you");
  if (parts.granted_tokens !== 0) out.push(`${parts.granted_tokens < 0 ? MINUS : "+"} ${formatTokens(abs(parts.granted_tokens))} granted`);
  add("−", parts.assigned_by_owner_tokens, "you assigned");
  add("+", parts.taken_back_by_owner_tokens, "you took back");
  add("−", parts.taken_back_from_owner_tokens, "taken back from you");
  add("−", parts.expired_tokens, "expired when the manager role was removed");
  return out.join(" ");
}

/** True when every part but the monthly amount is 0. */
export const onlyMonthly = (parts: TeamTokens["parts"]): boolean =>
  parts.assigned_to_owner_tokens === 0 &&
  parts.granted_tokens === 0 &&
  parts.assigned_by_owner_tokens === 0 &&
  parts.taken_back_by_owner_tokens === 0 &&
  parts.taken_back_from_owner_tokens === 0 &&
  parts.expired_tokens === 0;

/**
 * Whose side a team ledger is read from: the signed-in manager ("You assigned") or, on the admin's Manager details,
 * the manager whose ledger it is ("Ana Lead assigned").
 */
export type LedgerSide = { kind: "viewer" } | { kind: "owner"; name: string };

const sideWord = (side: LedgerSide, you: string, third: string) => (side.kind === "viewer" ? you : `${side.name} ${third}`);

/** The Type cell of a team ledger row (UX 3.6 and 5.7, wording from 10-api RESULT "For the UI task"). */
export function teamLedgerType(e: TeamLedgerEntry, side: LedgerSide): string {
  switch (e.type) {
    case "monthly":
      return "Monthly team tokens";
    case "grant":
      return "Granted";
    case "expiry":
      return "Expired";
    case "assignment":
      return e.direction === "out" ? sideWord(side, "You assigned", "assigned") : side.kind === "viewer" ? "Assigned to you" : `Assigned to ${side.name}`;
    case "takeback":
      return e.direction === "in" ? sideWord(side, "You took back", "took back") : side.kind === "viewer" ? "Taken back from you" : `Taken back from ${side.name}`;
  }
}

/** The Detail cell of a team ledger row. */
export function teamLedgerDetail(e: TeamLedgerEntry): string {
  const reason = e.reason ? `: ${e.reason}` : "";
  const who = e.counterpart?.display_name ?? "";
  switch (e.type) {
    case "monthly":
      return e.first_amount ? `first amount, set by ${e.actor_name ?? "an admin"}` : "";
    case "grant":
      return `${e.actor_name ?? "An admin"}${reason}`;
    case "expiry":
      return e.expiry_cause === "role_removed" ? "manager role removed" : "unassigned team tokens at month end";
    case "assignment":
      if (e.direction === "out") return `to ${who}${e.kind === "team" ? " (team tokens)" : ""}${reason}`;
      return `${who}${reason}`;
    case "takeback":
      if (e.direction === "in") return `from ${who}${reason}`;
      return `${who}${reason}`;
  }
}

/** My usage: who made an assignment or take-back, with how far above the person they are (UX 6.2). */
export function actorWithRelation(actor: string | null, relation: ActorRelation | undefined, managerName: string | undefined): string {
  const name = actor ?? "";
  if (!name || !managerName) return name;
  if (relation === "managers_manager") return `${name} (${possessive(managerName)} manager)`;
  if (relation === "higher") return `${name} (above ${managerName})`;
  return name;
}

/** Whether the person's name and email match what was typed in "Find a person". */
export function matchesPerson(p: { display_name: string; email: string }, query: string): boolean {
  const q = query.trim().toLowerCase();
  if (!q) return true;
  return p.display_name.toLowerCase().includes(q) || p.email.toLowerCase().includes(q);
}

export const byName = (a: { display_name: string }, b: { display_name: string }): number =>
  a.display_name.localeCompare(b.display_name, undefined, { sensitivity: "base" });
