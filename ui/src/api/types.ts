// SPDX-License-Identifier: MIT
// Friendly aliases over the generated schema (schema.gen.ts). Never edit schema.gen.ts by hand.
import type { components } from "./schema.gen";

type S = components["schemas"];

export type Session = S["Session"];
export type Role = S["Role"];
export type Me = S["Me"];
export type Pressure = S["Pressure"];
export type AuthMethods = S["AuthMethods"];
export type Branding = S["Branding"];
export type AdminUserList = S["AdminUserList"];
export type ErrorCode = S["ErrorCode"];
export type LocalSignInRequest = S["LocalSignInRequest"];
export type ChangePasswordRequest = S["ChangePasswordRequest"];
export type ErrorDetails = S["ErrorDetails"];
export type TeamResponse = S["TeamResponse"];
export type TeamMember = S["TeamMember"];
export type TeamTokens = S["TeamTokens"];
export type TeamLedgerEntry = S["TeamLedgerEntry"];
export type TeamLedgerResponse = S["TeamLedgerResponse"];
export type TakeBackMode = S["TakeBackMode"];
export type TakeBackReasonCode = S["TakeBackReasonCode"];
export type TokenKind = S["TokenKind"];
export type ActorRelation = S["ActorRelation"];
export type AdminTeamsResponse = S["AdminTeamsResponse"];
export type AdminTeam = S["AdminTeam"];
