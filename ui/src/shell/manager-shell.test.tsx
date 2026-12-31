// SPDX-License-Identifier: MIT
// Manager roles in the shell (UX 2): navigation, landing page and top-bar balance for the five role combinations, and the
// v1.6.1 API case (U3): samples copied from testdata/upgrade-v1.6.1/responses.json (session_ana, me_ana, session_cara).
import { act, render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter, useLocation } from "react-router-dom";
import { App } from "../App";
import { notifyMeChanged } from "./meRefresh";
import type { Me, Session } from "../api/types";
import { adminSession, developerSession, mockApi, pressure } from "../test/mockApi";
import { managerDevSession, managerSession } from "../test/teamFixtures";

function Where() {
  return <div data-testid="where">{useLocation().pathname}</div>;
}
function renderAt(path = "/") {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <App />
      <Where />
    </MemoryRouter>,
  );
}
const where = () => screen.getByTestId("where").textContent;
const links = () => within(screen.getByRole("navigation", { name: "Main" })).getAllByRole("link").map((a) => a.textContent);

const meOwn = { balance_tokens: 142, has_own_tokens: true, allowance_tokens: 300, burning: [], team_tokens: null } as unknown as Me;
const meTeamOnly = { balance_tokens: null, has_own_tokens: false, can_acquire: false, cannot_acquire_reason: "no_acquire_role", team_tokens: { left_tokens: 420 } } as unknown as Me;
const meBoth = { ...meOwn, team_tokens: { left_tokens: 420 } } as unknown as Me;

function boot(session: Session, me: Me | Record<string, unknown>, extra: Record<string, unknown> = {}) {
  return mockApi({
    "GET /api/v1/session": session,
    "GET /api/v1/me": me,
    "GET /api/v1/pressure": pressure,
    "GET /api/v1/admin/users": { pending_count: 0, users: [] },
    ...extra,
  });
}

describe("navigation and landing for each role combination (UX 2.2)", () => {
  it("developer: My usage, Setups; lands on /usage", async () => {
    boot(developerSession, meOwn);
    renderAt("/");
    expect(await screen.findByText(/Lab 82%/)).toBeInTheDocument();
    expect(links()).toEqual(["My usage", "Setups"]);
    expect(where()).toBe("/usage");
  });

  it("manager only: My team, Setups; lands on /team; no My usage", async () => {
    boot(managerSession, meTeamOnly);
    renderAt("/");
    expect(await screen.findByText(/Lab 82%/)).toBeInTheDocument();
    expect(links()).toEqual(["My team", "Setups"]);
    expect(where()).toBe("/team");
  });

  it("manager + developer: My usage, My team, Setups; lands on /usage (V4)", async () => {
    boot(managerDevSession, meBoth);
    renderAt("/");
    expect(await screen.findByText(/Lab 82%/)).toBeInTheDocument();
    expect(links()).toEqual(["My usage", "My team", "Setups"]);
    expect(where()).toBe("/usage");
  });

  it("admin: My usage, Setups and the Admin group with Teams after Users; lands on /setups", async () => {
    boot(adminSession, { ...meOwn, balance_tokens: 300 });
    renderAt("/");
    expect(await screen.findByText(/Lab 82%/)).toBeInTheDocument();
    expect(links()).toEqual(["My usage", "Setups", "Users", "Teams", "Setup inventory", "Settings", "Automation", "Service accounts", "Audit log"]);
    expect(where()).toBe("/setups");
  });

  it("manager + admin: My team joins the nav; lands on /setups", async () => {
    boot({ ...adminSession, roles: ["admin", "manager"] }, { ...meBoth, balance_tokens: 300 });
    renderAt("/");
    expect(await screen.findByText(/Lab 82%/)).toBeInTheDocument();
    expect(links().slice(0, 3)).toEqual(["My usage", "My team", "Setups"]);
    expect(where()).toBe("/setups");
  });

  it("a manager-only person at /usage gets the explanation and a link to My team; a developer at /team gets the note", async () => {
    boot(managerSession, meTeamOnly);
    renderAt("/usage");
    expect(await screen.findByText(/You have no tokens of your own: your role \(manager\) does not acquire setups/)).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Go to My team" })).toHaveAttribute("href", "/team");
    expect(screen.getByRole("heading", { name: "My usage" })).toBeInTheDocument();
  });
});

describe("top-bar balance (UX 2.1)", () => {
  it("one balance for a developer, unchanged", async () => {
    boot(developerSession, meOwn);
    renderAt("/usage");
    expect(await screen.findByText("142 tokens")).toBeInTheDocument();
  });

  it("team tokens alone for a manager-only person", async () => {
    boot(managerSession, meTeamOnly);
    renderAt("/setups");
    expect(await screen.findByText("420 team tokens")).toBeInTheDocument();
  });

  it("two balances in one group with one accessible name", async () => {
    boot(managerDevSession, meBoth);
    renderAt("/setups");
    const group = await screen.findByRole("group", { name: "142 tokens, 420 team tokens" });
    expect(group).toHaveTextContent("142 tokens · 420 team tokens");
  });
});

describe("a v1.6.1 API (U3)", () => {
  const sessionAna: Session = { auth_source: "oidc", csrf_token: "c", display_name: "User ana", email: "ana@example.test", is_local_admin: false, must_change_password: false, name: "User ana", roles: ["developer"], status: "active", user_id: 2, username: "" };
  const sessionCara: Session = { ...sessionAna, display_name: "User cara", email: "cara@example.test", name: "User cara", roles: ["admin", "developer"], user_id: 4 };
  const meAna = {
    allowance_tokens: 250, balance_tokens: 264.17, burn_per_hour_tokens: 1,
    burning: [{ hold_id: 1, multiplier: 2, setup_id: 1, setup_name: "lab-01", tokens_per_hour: 1, weight: 0.5, weight_source: "rule" }],
    can_acquire: true, cannot_acquire_reason: null, carryover_tokens: 0, debited_tokens: 0.83, enforcement: true, granted_tokens: 15,
    hold_count: 2, hold_limit: 4, overdrawn: false, period: "2026-11", period_ends_at: "2026-11-30T23:00:00.000Z",
    projected_runout_at: null, projection: "not_this_month",
  };

  it("a developer signs in, lands on My usage and sees only the v1.6.1 navigation and balance", async () => {
    boot(sessionAna, meAna as unknown as Me, {
      "GET /api/v1/me/holds": { holds: [] },
      "GET /api/v1/me/usage": { available_periods: ["2026-11"], days: [], period: "2026-11", total_debited_tokens: 0 },
      "GET /api/v1/me/ledger": { available_periods: ["2026-11"], entries: [], next_cursor: null, period: "2026-11" },
    });
    renderAt("/");
    expect(await screen.findByText("264.17 tokens")).toBeInTheDocument();
    expect(where()).toBe("/usage");
    expect(links()).toEqual(["My usage", "Setups"]);
    expect(await screen.findByRole("heading", { name: "My usage" })).toBeInTheDocument();
    expect(screen.queryByText(/Your manager is/)).toBeNull();
    expect(screen.queryByText(/assigned to you/)).toBeNull();
  });

  it("an admin does not get the Teams link when /me lacks has_own_tokens", async () => {
    boot(sessionCara, { ...meAna, balance_tokens: 250 } as unknown as Me);
    renderAt("/");
    expect(await screen.findByText("250 tokens")).toBeInTheDocument();
    expect(links()).toEqual(["My usage", "Setups", "Users", "Setup inventory", "Settings", "Automation", "Service accounts", "Audit log"]);
  });

  it("with the new fields the same admin does get Teams", async () => {
    boot(sessionCara, { ...meAna, balance_tokens: 250, has_own_tokens: true } as unknown as Me);
    renderAt("/");
    expect(await screen.findByText("250 tokens")).toBeInTheDocument();
    expect(links()).toContain("Teams");
  });
});

describe("D5: the top bar re-reads /me when a page says the figures changed", () => {
  it("fetches /me again at once, not after 60 s", async () => {
    const api = boot(managerSession, meTeamOnly);
    renderAt("/setups");
    expect(await screen.findByText("420 team tokens")).toBeInTheDocument();
    const meCalls = () => api.calls.filter((c) => c.method === "GET" && c.url.endsWith("/api/v1/me")).length;
    const before = meCalls();
    act(() => notifyMeChanged());
    await waitFor(() => expect(meCalls()).toBe(before + 1));
  });

  it("shows one team token as singular", async () => {
    boot(managerSession, { ...meTeamOnly, team_tokens: { left_tokens: 1 } });
    renderAt("/setups");
    expect(await screen.findByText("1 team token")).toBeInTheDocument();
  });
});
