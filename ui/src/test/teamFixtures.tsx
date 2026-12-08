// SPDX-License-Identifier: MIT
// Fixtures for the manager-role tests: the invented company is Northwind (Carla Senior, Ana Lead, Ben Lead, Priya N., Sam Lee).
import { render } from "@testing-library/react";
import type { ReactNode } from "react";
import { MemoryRouter } from "react-router-dom";
import type { Me, Session, TeamMember, TeamResponse } from "../api/types";
import { ToastProvider } from "../components";
import { SessionProvider, useSessionState } from "../shell/session";
import { developerSession, mockApi } from "./mockApi";

export const managerSession: Session = { ...developerSession, user_id: 50, name: "Carla Senior", display_name: "Carla Senior", roles: ["manager"] };
export const managerDevSession: Session = { ...managerSession, roles: ["manager", "developer"] };


export function member(over: Partial<TeamMember> & Pick<TeamMember, "id" | "display_name">): TeamMember {
  return {
    email: `${over.display_name.toLowerCase().replace(/\W+/g, ".")}@northwind.example`,
    manager_id: 50,
    depth: 1,
    roles: ["developer"],
    has_own_tokens: true,
    is_manager: false,
    has_no_role: false,
    tokens_left: 100,
    overdrawn: false,
    burn_per_hour_tokens: 0,
    burning: [],
    projection: "not_burning",
    projected_runout_at: null,
    days: { debited_tokens: [0, 0, 5], average_tokens: 1.7, highest: { date: "2026-11-03", tokens: 5 }, total_tokens: 5 },
    team: null,
    team_burn: null,
    this_month: { allowance_tokens: 300, granted_tokens: 0, assigned_to_them: [], taken_back_from_them: [], you_assigned_tokens: 0, you_took_back_tokens: 0 },
    take_back: { own: { max_tokens: 0, reason_code: "never_assigned" }, team: { max_tokens: null, reason_code: null } },
    ...over,
  };
}

export const priya = member({
  id: 11,
  display_name: "Priya N.",
  tokens_left: -12,
  overdrawn: true,
  burn_per_hour_tokens: 4,
  burning: [{ hold_id: 5, setup_id: 2, setup_name: "setup-02", weight: 1, weight_source: "default", multiplier: 2, tokens_per_hour: 4 }],
  projection: "date",
  projected_runout_at: "2026-11-20T12:00:00Z",
  this_month: { allowance_tokens: 300, granted_tokens: 0, assigned_to_them: [{ actor_id: 50, display_name: "Carla Senior", tokens: 80 }, { actor_id: 12, display_name: "Ana Lead", tokens: 20 }], taken_back_from_them: [], you_assigned_tokens: 80, you_took_back_tokens: 0 },
  take_back: { own: { max_tokens: 30, reason_code: null }, team: { max_tokens: null, reason_code: null } },
});
export const sam = member({
  id: 13,
  display_name: "Sam Lee",
  tokens_left: 61,
  burn_per_hour_tokens: 8,
  burning: [{ hold_id: 6, setup_id: 3, setup_name: "setup-03", weight: 2, weight_source: "rule", multiplier: 2, tokens_per_hour: 8 }],
  projection: "date",
  projected_runout_at: "2026-11-21T12:00:00Z",
});
export const ana = member({
  id: 12,
  display_name: "Ana Lead",
  roles: ["manager", "developer"],
  is_manager: true,
  tokens_left: 210,
  depth: 1,
  team: { left_tokens: 120, monthly_set: true, monthly_tokens: 500, monthly_next_tokens: 500, direct_report_count: 2, member_count: 2, you_assigned_net_tokens: 200 },
  take_back: { own: { max_tokens: 0, reason_code: "never_assigned" }, team: { max_tokens: 0, reason_code: "team_tokens_not_from_you" } },
});
export const annaChildPriya = { ...priya, manager_id: 12, depth: 2 };
export const annaChildSam = { ...sam, manager_id: 12, depth: 2 };
export const ben = member({
  id: 14,
  display_name: "Ben Lead",
  roles: ["manager"],
  is_manager: true,
  has_own_tokens: false,
  tokens_left: null,
  team: { left_tokens: 0, monthly_set: true, monthly_tokens: 0, monthly_next_tokens: 0, direct_report_count: 0, member_count: 0, you_assigned_net_tokens: 0 },
  take_back: { own: { max_tokens: null, reason_code: null }, team: { max_tokens: 0, reason_code: "team_tokens_not_from_you" } },
});
export const tom = member({ id: 15, display_name: "Tom K.", roles: [], has_no_role: true, tokens_left: 230 });

export function teamResponse(over: Partial<TeamResponse> = {}): TeamResponse {
  return {
    period: "2026-11",
    period_ends_at: "2026-12-01T00:00:00Z",
    dates: ["2026-11-01", "2026-11-02", "2026-11-03"],
    take_back_mode: "assigned_only",
    viewer: { manager: null, has_own_tokens: false },
    team_tokens: {
      left_tokens: 420,
      monthly_set: true,
      monthly_next_tokens: 800,
      refill_at: "2026-12-01T00:00:00Z",
      parts: {
        monthly_tokens: 800,
        granted_tokens: 0,
        assigned_to_owner_tokens: 0,
        taken_back_from_owner_tokens: 0,
        assigned_by_owner_tokens: 430,
        taken_back_by_owner_tokens: 50,
        expired_tokens: 0,
      },
    },
    cards: { burn_per_hour_tokens: 12, people_holding: 2, setups_held: 2, member_count: 4, direct_report_count: 2, sub_teams: [{ id: 12, display_name: "Ana Lead", member_count: 2 }] },
    members: [ana, annaChildPriya, annaChildSam, tom],
    ...over,
  };
}

export const meBase: Me = {
  period: "2026-11",
  period_ends_at: "2026-12-01T00:00:00Z",
  balance_tokens: 142,
  allowance_tokens: 300,
  granted_tokens: 0,
  carryover_tokens: 0,
  debited_tokens: 0,
  burn_per_hour_tokens: 0,
  burning: [],
  projection: "not_burning",
  projected_runout_at: null,
  hold_count: 0,
  hold_limit: 2,
  enforcement: true,
  overdrawn: false,
  can_acquire: true,
  cannot_acquire_reason: null,
};

function Ready({ children }: { children: ReactNode }) {
  return useSessionState().state.status === "ready" ? <>{children}</> : null;
}

/** Renders a page inside the session and toast providers with `session` signed in. `routes` are the API mocks (the session is added). */
export function renderPage(ui: ReactNode, session: Session, routes: Record<string, unknown>, path = "/") {
  const api = mockApi({ "GET /api/v1/session": session, ...routes });
  const view = render(
    <SessionProvider>
      <ToastProvider>
        <MemoryRouter initialEntries={[path]}>
          <Ready>{ui}</Ready>
        </MemoryRouter>
      </ToastProvider>
    </SessionProvider>,
  );
  return { ...api, ...view };
}
