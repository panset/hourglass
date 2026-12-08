// SPDX-License-Identifier: MIT
// The rows of the My team table: the tree, sorting by column header, expansion and the text filter. Order and figures come from
// the API; this only arranges them and computes no new figure.
import type { TeamMember } from "./api";

export type SortKey = "name" | "left" | "burning" | "runout" | "perday";
export type SortDir = "asc" | "desc";
export interface TeamSort {
  key: SortKey;
  dir: SortDir;
}

export interface TeamRow {
  member: TeamMember;
  /** Dimmed: shown only because someone below it matches the text filter. */
  context: boolean;
}

/** What a click on a header does next: the column's natural first direction, then the reverse, then back to the default order. */
const FIRST_DIR: Record<SortKey, SortDir> = { name: "asc", left: "asc", burning: "desc", runout: "asc", perday: "desc" };
export function nextSort(current: TeamSort | undefined, key: SortKey): TeamSort | undefined {
  if (current?.key !== key) return { key, dir: FIRST_DIR[key] };
  if (current.dir === FIRST_DIR[key]) return { key, dir: current.dir === "asc" ? "desc" : "asc" };
  return undefined;
}

export const SORT_LABEL: Record<SortKey, string> = {
  name: "Person",
  left: "Tokens left",
  burning: "Burning now",
  runout: "Projected run-out",
  perday: "Tokens per day",
};

/** The value a column sorts by, as the API returned it; null where the row shows a dash, "Not burning" or "None this month". */
function sortValue(m: TeamMember, key: SortKey): number | string | null {
  switch (key) {
    case "name":
      return m.display_name;
    case "left":
      return m.has_own_tokens ? m.tokens_left : null;
    case "burning":
      // A manager's row sorts by own plus team burn (the API's combined figure) so the busiest team comes first.
      if (m.team_burn) return m.burning.length > 0 || m.team_burn.people_burning > 0 ? m.team_burn.total_burn_per_hour_tokens : null;
      return m.burning.length > 0 ? m.burn_per_hour_tokens : null;
    case "runout": {
      if (!m.has_own_tokens) return null;
      // Overdrawn has already run out: soonest of all.
      if (m.overdrawn) return Number.NEGATIVE_INFINITY;
      if (m.projection === "date" && m.projected_runout_at) {
        const t = Date.parse(m.projected_runout_at);
        return Number.isNaN(t) ? null : t;
      }
      return null;
    }
    case "perday":
      return m.days.total_tokens === 0 && m.days.debited_tokens.every((d) => d === 0) ? null : m.days.average_tokens;
  }
}

function compare(a: number | string, b: number | string): number {
  if (typeof a === "string" || typeof b === "string") return String(a).localeCompare(String(b), undefined, { sensitivity: "base" });
  return a === b ? 0 : a < b ? -1 : 1;
}

/** Orders people among their siblings under each manager, at every level; a person stays under their manager. Rows with no value go last either way. */
function sortTree(members: readonly TeamMember[], sort: TeamSort): TeamMember[] {
  const ids = new Set(members.map((m) => m.id));
  const kids = new Map<number, TeamMember[]>();
  const roots: TeamMember[] = [];
  for (const m of members) {
    if (ids.has(m.manager_id) && m.manager_id !== m.id) {
      const list = kids.get(m.manager_id) ?? [];
      list.push(m);
      kids.set(m.manager_id, list);
    } else roots.push(m);
  }
  const sign = sort.dir === "asc" ? 1 : -1;
  const order = (list: TeamMember[]) => {
    const keyed = list.map((m, i) => ({ m, i, v: sortValue(m, sort.key) }));
    keyed.sort((a, b) => {
      if (a.v === null || b.v === null) return a.v === b.v ? a.i - b.i : a.v === null ? 1 : -1;
      return sign * compare(a.v, b.v) || a.i - b.i;
    });
    return keyed.map((k) => k.m);
  };
  const out: TeamMember[] = [];
  const seen = new Set<number>();
  const walk = (list: TeamMember[]) => {
    for (const m of order(list)) {
      if (seen.has(m.id)) continue;
      seen.add(m.id);
      out.push(m);
      walk(kids.get(m.id) ?? []);
    }
  };
  walk(roots);
  for (const m of members) if (!seen.has(m.id)) out.push(m); // a broken cycle: keep the person visible
  return out;
}

/** Whether the person matches the text box: name or email, case-insensitive substring. */
export function matchesTeamPerson(m: TeamMember, query: string): boolean {
  const q = query.trim().toLowerCase();
  if (!q) return true;
  return m.display_name.toLowerCase().includes(q) || m.email.toLowerCase().includes(q);
}

/** Whether anyone in the team has reports of their own, so that Expand all and Collapse all do something. */
export function hasNestedTeams(members: readonly TeamMember[]): boolean {
  const managers = new Set(members.map((m) => m.manager_id));
  return members.some((m) => managers.has(m.id));
}

/** Everyone who has reports shown in the team. */
export function idsWithReports(members: readonly TeamMember[]): Set<number> {
  const managers = new Set(members.map((m) => m.manager_id));
  return new Set(members.filter((m) => managers.has(m.id)).map((m) => m.id));
}

/** Members above `m` in the tree, nearest first, until the viewer (whose id is not among the members). */
export function ancestors(m: TeamMember, byId: Map<number, TeamMember>): TeamMember[] {
  const out: TeamMember[] = [];
  let cur = byId.get(m.manager_id);
  while (cur && out.length < 100) {
    out.push(cur);
    cur = byId.get(cur.manager_id);
  }
  return out;
}

/** The ids shown open when nothing was chosen yet: every manager up to 25 members, else none (only direct reports show). */
export function defaultExpanded(members: readonly TeamMember[]): Set<number> {
  return members.length <= 25 ? new Set(members.filter((m) => m.is_manager).map((m) => m.id)) : new Set();
}

export function teamRows(members: readonly TeamMember[], sort: TeamSort | undefined, expanded: ReadonlySet<number>, query: string): TeamRow[] {
  const q = query.trim();
  const ordered = sort ? sortTree(members, sort) : members;
  const byId = new Map(members.map((m) => [m.id, m]));
  if (q) {
    const keep = new Set<number>();
    const direct = new Set<number>();
    for (const m of members) {
      if (!matchesTeamPerson(m, q)) continue;
      direct.add(m.id);
      keep.add(m.id);
      for (const a of ancestors(m, byId)) keep.add(a.id);
    }
    return ordered.filter((m) => keep.has(m.id)).map((member) => ({ member, context: !direct.has(member.id) }));
  }
  return ordered.filter((m) => ancestors(m, byId).every((a) => expanded.has(a.id))).map((member) => ({ member, context: false }));
}

/** The status line read out after a sort, a filter or Expand all. */
export function statusLine(sort: TeamSort | undefined, shown: number): string {
  const people = `${shown} team ${shown === 1 ? "member" : "members"} shown.`;
  if (!sort) return `Default order. ${people}`;
  return `Sorted by ${SORT_LABEL[sort.key].toLowerCase()}, ${sort.dir === "asc" ? "ascending" : "descending"}. ${people}`;
}
