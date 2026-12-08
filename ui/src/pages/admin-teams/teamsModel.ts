// SPDX-License-Identifier: MIT
// The Teams tree (UX 5.2): the API's flat `people` list arranged as a hierarchy. Managers first, then the others, each by name.
import { byName } from "../../lib/team";
import type { AdminTeamPerson } from "./api";

export interface TreeRow {
  person: AdminTeamPerson;
  /** 0 for a manager with no manager. */
  depth: number;
  parent: AdminTeamPerson | undefined;
}

const order = (a: AdminTeamPerson, b: AdminTeamPerson) => (a.team ? 0 : 1) - (b.team ? 0 : 1) || byName(a, b) || a.id - b.id;

export function childrenOf(people: readonly AdminTeamPerson[]): Map<number | null, AdminTeamPerson[]> {
  const ids = new Set(people.map((p) => p.id));
  const map = new Map<number | null, AdminTeamPerson[]>();
  for (const p of people) {
    // A person whose manager is not listed would vanish: treat them as a root.
    const key = p.manager_id !== null && ids.has(p.manager_id) ? p.manager_id : null;
    const list = map.get(key) ?? [];
    list.push(p);
    map.set(key, list);
  }
  for (const list of map.values()) list.sort(order);
  return map;
}

/** Roots are managers with no manager (people without a manager and without the role are in "Not in a team"). */
export function treeRows(people: readonly AdminTeamPerson[], isOpen: (id: number) => boolean): TreeRow[] {
  const kids = childrenOf(people);
  const out: TreeRow[] = [];
  const visit = (p: AdminTeamPerson, depth: number, parent: AdminTeamPerson | undefined, guard: number) => {
    out.push({ person: p, depth, parent });
    if (guard > 100 || !isOpen(p.id)) return;
    for (const c of kids.get(p.id) ?? []) visit(c, depth + 1, p, guard + 1);
  };
  for (const r of kids.get(null) ?? []) if (r.team) visit(r, 0, undefined, 0);
  return out;
}

/** Everyone below `id`, at any depth. */
export function descendants(people: readonly AdminTeamPerson[], id: number): Set<number> {
  const kids = childrenOf(people);
  const out = new Set<number>();
  const stack = [id];
  while (stack.length > 0) {
    const cur = stack.pop()!;
    for (const c of kids.get(cur) ?? []) {
      if (!out.has(c.id)) {
        out.add(c.id);
        stack.push(c.id);
      }
    }
  }
  return out;
}

/** Everyone above `id` up to the root. */
export function ancestorIds(people: readonly AdminTeamPerson[], id: number): number[] {
  const byId = new Map(people.map((p) => [p.id, p]));
  const out: number[] = [];
  let cur = byId.get(id)?.manager_id ?? null;
  while (cur !== null && !out.includes(cur) && out.length < 100) {
    out.push(cur);
    cur = byId.get(cur)?.manager_id ?? null;
  }
  return out;
}

const ROLE_WORD = { manager: "Manager", developer: "Developer", admin: "Admin" } as const;
export const roleWords = (roles: readonly ("manager" | "developer" | "admin")[]): string =>
  (["manager", "developer", "admin"] as const)
    .filter((r) => roles.includes(r))
    .map((r) => ROLE_WORD[r])
    .join(", ");
