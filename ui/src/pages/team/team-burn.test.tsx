// SPDX-License-Identifier: MIT
// The Burning now cell of a manager's row shows the team's burn (from the API's team_burn); the column sorts managers by own plus team.
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../../api/client";
import { ana, ben, managerSession, meBase, renderPage, teamResponse, priya } from "../../test/teamFixtures";
import TeamPage from "./index";

const tb = (team: number, people: number, total: number) => ({ burn_per_hour_tokens: team, people_burning: people, total_burn_per_hour_tokens: total });
const mgrOnly = (id: number, name: string, team_burn: ReturnType<typeof tb> | null) => ({ ...ben, id, display_name: name, team_burn });
const mgrDev = (id: number, name: string, team_burn: ReturnType<typeof tb> | null, own = false) => ({
  ...ana,
  id,
  display_name: name,
  team_burn,
  ...(own ? { burn_per_hour_tokens: priya.burn_per_hour_tokens, burning: priya.burning } : {}),
});

function mount(members: ReturnType<typeof mgrOnly>[]) {
  return renderPage(<TeamPage />, managerSession, {
    "GET /api/v1/team": teamResponse({ members }),
    "GET /api/v1/team/ledger": { period: "2026-11", available_periods: ["2026-11"], next_cursor: null, entries: [] },
    "GET /api/v1/me": meBase,
  });
}
const row = (name: string) => screen.getByRole("button", { name }).closest("tr") as HTMLElement;
const names = () =>
  within(screen.getByRole("table", { name: "Team" }))
    .getAllByRole("row")
    .slice(1)
    .map((r) => (r.querySelector("button[title]") as HTMLElement | null)?.textContent ?? "");

beforeEach(() => setCsrfToken("csrf-x"));

describe("Team burn on a manager's row", () => {
  it("manager only, team burning: only the team line, singular and plural", async () => {
    mount([mgrOnly(30, "Mia One", tb(4, 1, 4)), mgrOnly(31, "Max Two", tb(2.5, 3, 2.5))]);
    await screen.findByRole("button", { name: "Mia One" });
    expect(row("Mia One")).toHaveTextContent("Team: 4.0 tokens / h · 1 person");
    expect(row("Mia One")).not.toHaveTextContent("Not burning");
    expect(row("Max Two")).toHaveTextContent("Team: 2.5 tokens / h · 3 people");
  });

  it("manager only, idle team: Team not burning", async () => {
    mount([mgrOnly(30, "Mia One", tb(0, 0, 0))]);
    await screen.findByRole("button", { name: "Mia One" });
    expect(row("Mia One")).toHaveTextContent("Team not burning");
    expect(row("Mia One").textContent).not.toMatch(/^Not burning/);
  });

  it("manager and developer: own burn stays first, the team line under it", async () => {
    mount([mgrDev(30, "Dev One", tb(4, 1, 8), true)]);
    await screen.findByRole("button", { name: "Dev One" });
    const text = row("Dev One").textContent ?? "";
    expect(text).toContain("4.0 tokens / h");
    expect(text).toContain("Team: 4.0 tokens / h · 1 person");
    expect(text.indexOf("setup-02")).toBeLessThan(text.indexOf("Team:"));
  });

  it("manager and developer with an idle team: no team line", async () => {
    mount([mgrDev(30, "Dev One", tb(0, 0, 4), true), mgrDev(31, "Dev Two", tb(0, 0, 0))]);
    await screen.findByRole("button", { name: "Dev One" });
    expect(row("Dev One")).not.toHaveTextContent("Team:");
    expect(row("Dev Two")).not.toHaveTextContent("Team:");
    expect(row("Dev Two")).toHaveTextContent("Not burning");
  });

  it("a manager developer whose team burns but who does not shows Not burning then the team line", async () => {
    mount([mgrDev(30, "Dev One", tb(3, 2, 3))]);
    await screen.findByRole("button", { name: "Dev One" });
    expect(row("Dev One")).toHaveTextContent("Not burning");
    expect(row("Dev One")).toHaveTextContent("Team: 3.0 tokens / h · 2 people");
  });

  it("sorts sibling managers by own plus team, both directions, no-burn rows last", async () => {
    mount([
      mgrOnly(30, "Idle Mgr", tb(0, 0, 0)),
      mgrOnly(31, "Small Mgr", tb(2, 1, 2)),
      mgrDev(32, "Big Mgr", tb(3, 1, 11), true),
      mgrOnly(33, "Mid Mgr", tb(6, 2, 6)),
    ]);
    await screen.findByRole("button", { name: "Big Mgr" });
    const header = within(screen.getByRole("columnheader", { name: "Burning now" })).getByRole("button");
    await userEvent.click(header);
    expect(names()).toEqual(["Big Mgr", "Mid Mgr", "Small Mgr", "Idle Mgr"]);
    await userEvent.click(header);
    expect(names()).toEqual(["Small Mgr", "Mid Mgr", "Big Mgr", "Idle Mgr"]);
  });
});
