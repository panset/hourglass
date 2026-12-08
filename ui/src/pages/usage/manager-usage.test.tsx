// SPDX-License-Identifier: MIT
// My usage and Setups for the manager roles (UX 6, 7).
import { screen, within } from "@testing-library/react";
import { developerSession } from "../../test/mockApi";
import { managerSession, meBase, renderPage } from "../../test/teamFixtures";
import SetupsPage from "../setups";
import UsagePage from "./index";

const pressure = { raw: 0.8, smoothed: 0.82, multiplier: 2, bands: { base: 0, steps: [] }, source: "inventory", updated_at: "2026-11-18T17:30:00Z", setups_enabled: 11, setups_deployed: 9, history: [] };
const entry = (over: Record<string, unknown>) => ({ id: 1, created_at: "2026-11-18T10:00:00Z", period: "2026-11", type: "assignment", amount_tokens: 50, balance_after_tokens: 190, multiplier: null, setup_name: null, hold_id: null, actor_name: "Ana Lead", reason: null, ...over });
const usageRoutes = (me: Record<string, unknown>, entries: unknown[] = []) => ({
  "GET /api/v1/me": { ...meBase, ...me },
  "GET /api/v1/pressure": pressure,
  "GET /api/v1/me/holds": { holds: [] },
  "GET /api/v1/me/usage": { available_periods: ["2026-11"], days: [], period: "2026-11", total_debited_tokens: 0 },
  "GET /api/v1/me/ledger": { available_periods: ["2026-11"], entries, next_cursor: null, period: "2026-11" },
});

describe("My usage for a team member", () => {
  it("names the manager, extends the Tokens left line and shows the value-2 note", async () => {
    renderPage(<UsagePage />, developerSession, usageRoutes({ manager: { id: 5, display_name: "Ana Lead" }, assigned_to_you_tokens: 50, taken_back_from_you_tokens: 20, granted_tokens: 40, carryover_tokens: 12, manager_can_take_back_allowance: true }));
    expect(await screen.findByText("Your manager is Ana Lead.")).toBeInTheDocument();
    const card = screen.getByRole("region", { name: "Tokens left" });
    expect(card).toHaveTextContent("of 300 allowance + 40 granted + 50 assigned to you − 20 taken back from you · 12 carried over");
    expect(card).toHaveTextContent("Your manager can take back unspent tokens, including your allowance.");
  });

  it("shows nothing new for a person with no manager (v1.6.1 look)", async () => {
    renderPage(<UsagePage />, developerSession, usageRoutes({ assigned_to_you_tokens: 0, taken_back_from_you_tokens: 0, manager: null }));
    const card = await screen.findByRole("region", { name: "Tokens left" });
    expect(card).toHaveTextContent("of 300 allowance + 0 granted");
    expect(card.textContent).not.toMatch(/assigned to you|taken back/);
    expect(screen.queryByText(/Your manager is/)).toBeNull();
  });

  it("shows the take-back notice from latest_takeback", async () => {
    renderPage(<UsagePage />, developerSession, usageRoutes({ latest_takeback: { actor_name: "Ana Lead", actor_relation: "direct_manager", amount_tokens: 20, at: "2026-11-18T12:00:00Z", reason: "rebalancing" } }));
    expect(await screen.findByText(/Ana Lead took back 20 tokens on Nov 18: rebalancing\./)).toBeInTheDocument();
  });

  it("words ledger rows from the person's side, naming a manager above their own", async () => {
    renderPage(
      <UsagePage />,
      developerSession,
      usageRoutes({ manager: { id: 5, display_name: "Ana Lead" } }, [
        entry({ id: 4, type: "assignment", actor_name: "Ana Lead", reason: "release week", actor_relation: "direct_manager" }),
        entry({ id: 3, type: "takeback", amount_tokens: -20, actor_name: "Carla Senior", reason: "rebalancing", actor_relation: "managers_manager" }),
        entry({ id: 2, type: "assignment", actor_name: "Dina Director", reason: "Q4 push", actor_relation: "higher" }),
        entry({ id: 1, type: "assignment", actor_name: "Gone Manager", reason: null, actor_relation: null }),
      ]),
    );
    const table = await screen.findByRole("table", { name: "Ledger" });
    const rows = within(table).getAllByRole("row").slice(1).map((r) => within(r).getAllByRole("cell").map((c) => c.textContent));
    expect(rows.map((r) => [r[1], r[2]])).toEqual([
      ["Assigned to you", "Ana Lead: release week"],
      ["Taken back from you", "Carla Senior (Ana Lead's manager): rebalancing"],
      ["Assigned to you", "Dina Director (above Ana Lead): Q4 push"],
      ["Assigned to you", "Gone Manager"],
    ]);
  });
});

describe("a manager-only person", () => {
  it("My usage shows the pressure card and the pointer, and requests no personal data", async () => {
    const r = renderPage(<UsagePage />, managerSession, { "GET /api/v1/pressure": pressure });
    expect(await screen.findByText(/You have no tokens of your own/)).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Lab pressure" })).toBeInTheDocument();
    expect(r.calls.some((c) => c.url.startsWith("/api/v1/me"))).toBe(false);
  });

  const setupList = {
    setups: [
      { id: 5, name: "setup-05", labels: {}, weight: 1, weight_source: "default", weight_attributes: {}, metering: null, held_since: null, holder: null, deployed: false, details: {}, admin: null, state: "free", cost_per_hour_tokens: { now: 2, at_peak: 3 } },
    ],
    display_label_keys: [],
    label_index: [],
    summary: { enabled: 1, deployed: 0, free: 1 },
    metering_description: "x",
    pricing: { peak_multiplier: 3 },
  };

  it("Setups shows the list read-only with the explanation and no Acquire column", async () => {
    const r = renderPage(<SetupsPage />, managerSession, { "GET /api/v1/setups": setupList });
    expect(await screen.findByText("setup-05")).toBeInTheDocument();
    expect(screen.getByText("Your role (manager) does not acquire setups. You can see every setup and who holds it; the people in your team acquire their own.")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Acquire/ })).toBeNull();
    expect(r.calls.some((c) => c.url.startsWith("/api/v1/me"))).toBe(false);
  });

  it("a manager + developer who is out of tokens is told team tokens do not pay for setups", async () => {
    const dev = { ...managerSession, roles: ["manager", "developer"] as typeof managerSession.roles };
    renderPage(<SetupsPage />, dev, {
      "GET /api/v1/setups": setupList,
      "GET /api/v1/me": { ...meBase, balance_tokens: 0, can_acquire: false, cannot_acquire_reason: "insufficient_tokens", manager: { id: 7, display_name: "Dina Director" } },
    });
    expect(await screen.findByText(/Team tokens cannot be used on your own setups; ask Dina Director or an admin\./)).toBeInTheDocument();
  });
});
