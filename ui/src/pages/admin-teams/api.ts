// SPDX-License-Identifier: MIT
import { api } from "../../api/client";
import type { components } from "../../api/schema.gen";

type S = components["schemas"];

export type AdminTeamsResponse = S["AdminTeamsResponse"];
export type AdminTeamPerson = AdminTeamsResponse["people"][number];
export type NotInTeamPerson = AdminTeamsResponse["not_in_team"][number];
export type AdminTeam = NonNullable<S["AdminTeam"]>;
export type MonthlyTokensResult = S["MonthlyTokensResult"];
export type AddTeamMembersResult = S["AddTeamMembersResult"];

export const getAdminTeams = () => api.get<AdminTeamsResponse>("/api/v1/admin/teams");
export const addTeamMembers = (managerId: number, people: S["AddTeamMembersRequest"]["people"]) =>
  api.post<AddTeamMembersResult>(`/api/v1/admin/teams/${managerId}/members`, { people } satisfies S["AddTeamMembersRequest"]);
export const setUserManager = (userId: number, body: S["SetManagerRequest"]) =>
  api.put<unknown>(`/api/v1/admin/users/${userId}/manager`, body);
export const setMonthlyTokens = (managerId: number, amount: number) =>
  api.put<MonthlyTokensResult>(`/api/v1/admin/teams/${managerId}/monthly-tokens`, { amount_tokens: amount } satisfies S["MonthlyTokensRequest"]);
