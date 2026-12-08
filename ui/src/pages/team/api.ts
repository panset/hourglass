// SPDX-License-Identifier: MIT
import { api } from "../../api/client";
import type { components } from "../../api/schema.gen";

type S = components["schemas"];

export type TeamResponse = S["TeamResponse"];
export type TeamMember = S["TeamMember"];
export type TeamLedgerEntry = S["TeamLedgerEntry"];
export type TeamLedgerResponse = S["TeamLedgerResponse"];
export type TokenKind = S["TokenKind"];
export type TakeBackMode = S["TakeBackMode"];

export const getTeam = () => api.get<TeamResponse>("/api/v1/team");

/** The two ledger views: `day` sends `rollup=day`, `entry` sends no `rollup`. */
export type TeamLedgerView = "day" | "entry";
export const TEAM_LEDGER_PAGE = 20;

/** One page of a team tokens ledger, for the caller (`/team/ledger`) or, for an admin, for one manager (`/admin/teams/{id}/ledger`). */
export const getTeamLedgerPage = (managerId: number | undefined, period: string | undefined, view: TeamLedgerView, cursor?: string) => {
  const q = new URLSearchParams();
  if (period) q.set("period", period);
  if (view === "day") q.set("rollup", "day");
  q.set("limit", String(TEAM_LEDGER_PAGE));
  if (cursor) q.set("cursor", cursor);
  const base = managerId === undefined ? "/api/v1/team/ledger" : `/api/v1/admin/teams/${managerId}/ledger`;
  return api.get<TeamLedgerResponse>(`${base}?${q.toString()}`);
};

export const assignTokens = (body: S["AssignRequest"]) => api.post<S["TransferResult"]>("/api/v1/team/assignments", body);
export const takeBackTokens = (body: S["TakebackRequest"]) => api.post<S["TransferResult"]>("/api/v1/team/takebacks", body);
