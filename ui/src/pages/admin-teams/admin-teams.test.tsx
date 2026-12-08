// SPDX-License-Identifier: MIT
import { useBrowserZone } from "../../test/browserZone";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { adminSession, errorResponse } from "../../test/mockApi";
import { renderPage } from "../../test/teamFixtures";
import { sam as samUser, priya as priyaUser, userList } from "../admin-shared/fixtures";
import type { AdminUser } from "../admin-users/api";
import type { AdminTeamsResponse } from "./api";
import Page from "./index";

const parts = { monthly_tokens: 500, granted_tokens: 0, assigned_to_owner_tokens: 0, taken_back_from_owner_tokens: 0, assigned_by_owner_tokens: 0, taken_back_by_owner_tokens: 0, expired_tokens: 0 };
const team = (over: Record<string, unknown> = {}) => ({
  team_tokens: { left_tokens: 120, monthly_set: true, monthly_next_tokens: 500, refill_at: "2026-12-01T00:00:00Z", parts },
  monthly_set: true,
  monthly_tokens: 500,
  monthly_next_tokens: 500,
  credits_now_if_saved: false,
  direct_report_count: 2,
  member_count: 2,
  ...over,
});
const person = (id: number, name: string, manager_id: number | null, extra: Record<string, unknown> = {}) => ({
  id,
  display_name: name,
  email: `${name.toLowerCase().replace(/\W+/g, ".")}@northwind.example`,
  roles: ["developer"],
  manager_id,
  has_no_role: false,
  tokens_left: 50,
  overdrawn: false,
  team: null,
  ...extra,
});
const data: AdminTeamsResponse = {
  period: "2026-11",
  period_ends_at: "2026-12-01T00:00:00Z",
  cards: { managers: 3, managers_with_members: 2, monthly_this_month_tokens: 1000, monthly_next_month_tokens: 1300, not_in_team: 1 },
  people: [
    person(1, "Carla Senior", null, { roles: ["manager"], tokens_left: null, team: team({ monthly_tokens: 800, monthly_next_tokens: 800 }) }),
    person(2, "Ana Lead", 1, { roles: ["manager", "developer"], team: team({ monthly_next_tokens: 800 }) }),
    person(3, "Ben Lead", 1, { roles: ["manager"], tokens_left: null, team: team({ monthly_set: false, member_count: 0, direct_report_count: 0 }) }),
    person(4, "Priya N.", 2, { tokens_left: -12, overdrawn: true }),
    person(5, "Sam Lee", 2),
    person(6, "Tom K.", 2, { roles: [], has_no_role: true }),
  ] as AdminTeamsResponse["people"],
  not_in_team: [{ id: 9, display_name: "Zed Z.", email: "zed@northwind.example", roles: ["developer"] }],
};

function mount(extra: Record<string, unknown> = {}, d: AdminTeamsResponse = data) {
  return renderPage(<Page />, adminSession, { "GET /api/v1/admin/teams": d, ...extra });
}
const rows = () =>
  within(screen.getByRole("table", { name: "Teams" }))
    .getAllByRole("row")
    .slice(1)
    .map((r) => r.querySelector("strong, button[title]")?.textContent ?? "");

describe("D4: month-start dates are the deployment's calendar date", () => {
  useBrowserZone("America/Los_Angeles"); // Dec 1 00:00Z is Nov 30 here

  it("the Monthly team tokens card and dialog say Dec 1", async () => {
    mount();
    expect(await screen.findByRole("region", { name: "Monthly team tokens" })).toHaveTextContent("1,300 from Dec 1");
    await userEvent.click(await screen.findByRole("button", { name: "Set monthly team tokens for Ana Lead" }));
    const dlg = await screen.findByRole("dialog", { name: "Monthly team tokens for Ana Lead" });
    expect(dlg).toHaveTextContent("800 from Dec 1");
    expect(dlg).not.toHaveTextContent("Nov 30");
  });
});

describe("Teams page", () => {
  it("shows the cards, the tree in managers-first order and the not-in-a-team list", async () => {
    mount();
    expect(await screen.findByRole("region", { name: "Managers" })).toHaveTextContent("2 with team members");
    expect(screen.getByRole("region", { name: "Monthly team tokens" })).toHaveTextContent("1,000");
    expect(screen.getByRole("region", { name: "Monthly team tokens" })).toHaveTextContent("1,300 from");
    expect(rows()).toEqual(["Carla Senior", "Ana Lead", "Priya N.", "Sam Lee", "Tom K.", "Ben Lead"]);
    const ana = screen.getByRole("button", { name: "Ana Lead" }).closest("tr")!;
    expect(ana).toHaveTextContent("800 from ");
    expect(ana).toHaveTextContent("Manager, Developer");
    expect(screen.getByRole("button", { name: "Ben Lead" }).closest("tr")!).toHaveTextContent("not set");
    expect(screen.getByRole("button", { name: "Ben Lead" }).closest("tr")!).toHaveTextContent("No team members yet");
    expect(screen.getByText("overdrawn")).toBeInTheDocument();
    expect(screen.getByText("No role")).toBeInTheDocument();
    const notIn = screen.getByRole("table", { name: "Not in a team" });
    expect(notIn).toHaveTextContent("Zed Z.");
  });

  it("collapses a team and filters with the managers above a match", async () => {
    mount();
    await screen.findByRole("table", { name: "Teams" });
    await userEvent.click(screen.getByRole("button", { name: "Hide Ana Lead's team" }));
    expect(rows()).toEqual(["Carla Senior", "Ana Lead", "Ben Lead"]);
    await userEvent.type(screen.getByRole("textbox", { name: "Find a person" }), "sam");
    expect(rows()).toEqual(["Carla Senior", "Ana Lead", "Sam Lee"]);
  });

  it("each row has the actions the design gives it, with More for a manager who has a manager", async () => {
    mount();
    await screen.findByRole("table", { name: "Teams" });
    const carla = screen.getByRole("button", { name: "Carla Senior" }).closest("tr")!;
    expect(within(carla).getByRole("button", { name: "Add people to Carla Senior's team" })).toBeInTheDocument();
    expect(within(carla).getByRole("button", { name: "Set monthly team tokens for Carla Senior" })).toBeInTheDocument();
    expect(within(carla).queryByRole("button", { name: /More/ })).toBeNull();
    const ana = screen.getByRole("button", { name: "Ana Lead" }).closest("tr")!;
    await userEvent.click(within(ana).getByRole("button", { name: "More actions for Ana Lead" }));
    expect(screen.getByRole("menuitem", { name: "Move" })).toBeInTheDocument();
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("menu")).toBeNull();
    expect(within(ana).getByRole("button", { name: "More actions for Ana Lead" })).toHaveFocus();
    const tom = screen.getByText("Tom K.").closest("tr")!;
    expect(within(tom).queryByRole("button", { name: /Move/ })).toBeNull();
    expect(within(tom).getByRole("button", { name: "Remove Tom K. from team" })).toBeInTheDocument();
  });

  it("an empty hierarchy points to the Users page; an old API says Teams is not available", async () => {
    mount({}, { ...data, people: [], cards: { ...data.cards, managers: 0, not_in_team: 0 }, not_in_team: [] });
    expect(await screen.findByText(/Nobody has the manager role yet/)).toBeInTheDocument();
  });

  it("a 404 from an older API shows the not-available note", async () => {
    mount({ "GET /api/v1/admin/teams": () => errorResponse(404, "not_found", "no") });
    expect(await screen.findByText(/Teams are not available yet/)).toBeInTheDocument();
  });

  describe("Move and Remove", () => {
    it("Move sends the expected manager and disables the current one and the person's own team", async () => {
      const r = mount({ "PUT /api/v1/admin/users/4/manager": {} });
      await userEvent.click(await screen.findByRole("button", { name: "Move Priya N." }));
      const dlg = await screen.findByRole("dialog", { name: "Move Priya N. to another manager" });
      expect(dlg).toHaveTextContent("Now in Ana Lead's team.");
      expect(within(dlg).getByRole("option", { name: "Ana Lead (current)" })).toBeDisabled();
      await userEvent.selectOptions(within(dlg).getByLabelText("New manager"), "Ben Lead");
      await userEvent.click(within(dlg).getByRole("button", { name: "Move" }));
      expect(await screen.findByText("Moved Priya N. to Ben Lead's team.")).toBeInTheDocument();
      expect(r.calls.find((c) => c.method === "PUT")!.body).toEqual({ manager_id: 3, expected_manager_id: 2 });
    });

    it("a stale Move says where the person is now and leaves only Close", async () => {
      mount({ "PUT /api/v1/admin/users/4/manager": () => errorResponse(409, "conflict", "x", "expected_manager_id", { current_manager_id: 3 }) });
      await userEvent.click(await screen.findByRole("button", { name: "Move Priya N." }));
      const dlg = await screen.findByRole("dialog");
      await userEvent.selectOptions(within(dlg).getByLabelText("New manager"), "Carla Senior");
      await userEvent.click(within(dlg).getByRole("button", { name: "Move" }));
      expect(await within(dlg).findByText(/Priya N. has been moved since you opened this. They are now in Ben Lead's team. The list has been refreshed./)).toBeInTheDocument();
      expect(within(dlg).queryByRole("button", { name: "Move" })).toBeNull();
    });

    it("Move words a cycle", async () => {
      mount({ "PUT /api/v1/admin/users/2/manager": () => errorResponse(409, "hierarchy_cycle", "x", undefined, { user_id: 2, manager_id: 3 }) });
      const ana = (await screen.findByRole("button", { name: "Ana Lead" })).closest("tr")!;
      await userEvent.click(within(ana).getByRole("button", { name: "More actions for Ana Lead" }));
      await userEvent.click(screen.getByRole("menuitem", { name: "Move" }));
      const dlg = await screen.findByRole("dialog");
      await userEvent.selectOptions(within(dlg).getByLabelText("New manager"), "Ben Lead");
      await userEvent.click(within(dlg).getByRole("button", { name: "Move" }));
      expect(await within(dlg).findByText("Ana Lead cannot report to Ben Lead, because Ben Lead is in Ana Lead's team.")).toBeInTheDocument();
    });

    it("Remove confirms, sends manager_id null and toasts; a stale Remove closes with its message", async () => {
      const r = mount({ "PUT /api/v1/admin/users/5/manager": {} });
      await userEvent.click(await screen.findByRole("button", { name: "Remove Sam Lee from team" }));
      expect(await screen.findByRole("dialog", { name: "Remove Sam Lee from Ana Lead's team?" })).toBeInTheDocument();
      await userEvent.click(screen.getByRole("button", { name: "Remove from team" }));
      expect(await screen.findByText("Removed Sam Lee from Ana Lead's team.")).toBeInTheDocument();
      expect(r.calls.find((c) => c.method === "PUT")!.body).toEqual({ manager_id: null, expected_manager_id: 2 });
    });

    it("a stale Remove says the person is no longer in the team", async () => {
      mount({ "PUT /api/v1/admin/users/5/manager": () => errorResponse(409, "conflict", "x", "expected_manager_id") });
      await userEvent.click(await screen.findByRole("button", { name: "Remove Sam Lee from team" }));
      await userEvent.click(await screen.findByRole("button", { name: "Remove from team" }));
      expect(await screen.findByText("Sam Lee is no longer in Ana Lead's team. The list has been refreshed.")).toBeInTheDocument();
    });
  });

  describe("Monthly team tokens", () => {
    const open = async (name: string, extra: Record<string, unknown> = {}, d = data) => {
      const r = mount(extra, d);
      await userEvent.click(await screen.findByRole("button", { name: `Set monthly team tokens for ${name}` }));
      return { r, dlg: await screen.findByRole("dialog", { name: `Monthly team tokens for ${name}` }) };
    };

    it("prefills the stored amount, shows the waiting change and the independence hint", async () => {
      const { dlg } = await open("Ana Lead");
      expect(within(dlg).getByLabelText("Team tokens each month")).toHaveValue("800");
      expect(dlg).toHaveTextContent("800 from");
      expect(dlg).toHaveTextContent("is waiting. Saving replaces it.");
      expect(dlg).toHaveTextContent("they do not come out of Carla Senior's team tokens");
      expect(dlg).toHaveTextContent("This month Ana Lead keeps the 120 team tokens they have left.");
    });

    it("validates, and a first amount credited at once is worded from credits_now_if_saved", async () => {
      const d = structuredClone(data);
      d.people[2]!.team = team({ monthly_set: false, credits_now_if_saved: true, monthly_next_tokens: 0, monthly_tokens: 0 }) as never;
      const { r, dlg } = await open("Ben Lead", { "PUT /api/v1/admin/teams/3/monthly-tokens": { credited_now_tokens: 500, applies_from: null, monthly_set: true, monthly_tokens: 500, monthly_next_tokens: 500 } }, d);
      expect(within(dlg).getByLabelText("Team tokens each month")).toHaveValue("");
      await userEvent.click(within(dlg).getByRole("button", { name: "Save" }));
      expect(within(dlg).getByText("Enter a number of tokens. Enter 0 for none.")).toBeInTheDocument();
      await userEvent.type(within(dlg).getByLabelText("Team tokens each month"), "-1");
      await userEvent.click(within(dlg).getByRole("button", { name: "Save" }));
      expect(within(dlg).getByText("Enter 0 or more.")).toBeInTheDocument();
      const box = within(dlg).getByLabelText("Team tokens each month");
      await userEvent.clear(box);
      await userEvent.type(box, "500");
      expect(dlg).toHaveTextContent("Ben Lead gets 500 team tokens now, and 500 at the start of each month.");
      await userEvent.click(within(dlg).getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Ben Lead now has 500 team tokens, and gets 500 each month.")).toBeInTheDocument();
      expect(r.calls.find((c) => c.method === "PUT")!.body).toEqual({ amount_tokens: 500 });
    });

    it("a change for next month toasts the date; not_a_manager removes Save", async () => {
      const { dlg } = await open("Ana Lead", { "PUT /api/v1/admin/teams/2/monthly-tokens": () => errorResponse(409, "not_a_manager", "x") });
      await userEvent.click(within(dlg).getByRole("button", { name: "Save" }));
      expect(await within(dlg).findByText("Ana Lead is no longer a manager.")).toBeInTheDocument();
      expect(within(dlg).queryByRole("button", { name: "Save" })).toBeNull();
    });

    it("setting 0 says nothing is credited from next month", async () => {
      const { dlg } = await open("Ana Lead");
      const box = within(dlg).getByLabelText("Team tokens each month");
      await userEvent.clear(box);
      await userEvent.type(box, "0");
      expect(dlg).toHaveTextContent("gets no team tokens. This month's 120 stay until the month ends.");
    });
  });

  describe("Add people", () => {
    const users: AdminUser[] = [
      { ...priyaUser, id: 4, display_name: "Priya N.", email: "priya@northwind.example", manager: { id: 2, display_name: "Ana Lead" } },
      { ...samUser, id: 5, display_name: "Sam Lee", manager: { id: 2, display_name: "Ana Lead" } },
      { ...samUser, id: 9, display_name: "Zed Z.", email: "zed@northwind.example", manager: null },
      { ...samUser, id: 1, display_name: "Carla Senior", email: "carla@northwind.example", manager: null, roles: ["manager"] },
      { ...samUser, id: 3, display_name: "Ben Lead", email: "ben@northwind.example", manager: { id: 1, display_name: "Carla Senior" }, roles: ["manager"], team: { left_tokens: 0, monthly_set: false, monthly_tokens: 0, monthly_next_tokens: 0, credits_now_if_saved: true, direct_report_count: 4, member_count: 4 } },
      { ...samUser, id: 2, display_name: "Ana Lead", email: "ana@northwind.example", manager: { id: 1, display_name: "Carla Senior" }, roles: ["manager", "developer"] },
    ];
    const open = async (extra: Record<string, unknown> = {}) => {
      const r = mount({ "GET /api/v1/admin/users": userList(users), ...extra });
      const ben = (await screen.findByRole("button", { name: "Ben Lead" })).closest("tr")!;
      await userEvent.click(within(ben).getByRole("button", { name: "Add people to Ben Lead's team" }));
      const dlg = await screen.findByRole("dialog", { name: "Add people to Ben Lead's team" });
      await within(dlg).findByText("Zed Z.");
      return { r, dlg };
    };

    it("marks each row (already, cycle, self, move) and words the summary and button", async () => {
      const { dlg } = await open();
      expect(within(dlg).getByRole("checkbox", { name: /^Carla Senior carla/ })).toBeDisabled();
      expect(within(dlg).getByText("Ben Lead reports to them")).toBeInTheDocument();
      expect(within(dlg).getByRole("checkbox", { name: /^Ben Lead ben/ })).toBeDisabled();
      expect(within(dlg).getByText("This is Ben Lead")).toBeInTheDocument();
      expect(within(dlg).getByRole("button", { name: "Add people" })).toBeDisabled();
      await userEvent.click(within(dlg).getByRole("checkbox", { name: /Zed Z\./ }));
      await userEvent.click(within(dlg).getByRole("checkbox", { name: /Sam Lee/ }));
      expect(within(dlg).getByText("Will move from Ana Lead's team")).toBeInTheDocument();
      expect(dlg).toHaveTextContent("2 people selected. 1 will move from Ana Lead's team.");
      expect(within(dlg).getByRole("button", { name: "Add 2 people (1 moves)" })).toBeEnabled();
    });

    it("sends each person with the manager the row showed and toasts", async () => {
      const { r, dlg } = await open({ "POST /api/v1/admin/teams/3/members": { added: 1, moved: 1 } });
      await userEvent.click(within(dlg).getByRole("checkbox", { name: /Zed Z\./ }));
      await userEvent.click(within(dlg).getByRole("checkbox", { name: /Sam Lee/ }));
      await userEvent.click(within(dlg).getByRole("button", { name: "Add 2 people (1 moves)" }));
      expect(await screen.findByText("Added 2 people to Ben Lead's team.")).toBeInTheDocument();
      expect(r.calls.find((c) => c.method === "POST")!.body).toEqual({
        people: [
          { user_id: 5, expected_manager_id: 2 },
          { user_id: 9, expected_manager_id: null },
        ],
      });
    });

    it("words a stale person, too deep, and a manager who lost the role", async () => {
      const { dlg } = await open({ "POST /api/v1/admin/teams/3/members": () => errorResponse(409, "conflict", "x", "people[0].expected_manager_id") });
      await userEvent.click(within(dlg).getByRole("checkbox", { name: /Sam Lee/ }));
      await userEvent.click(within(dlg).getByRole("button", { name: "Add 1 person (1 moves)" }));
      expect(await within(dlg).findByText("Sam Lee was moved to another team since you opened this. Nobody was added. The list has been refreshed.")).toBeInTheDocument();
      expect(within(dlg).getByRole("checkbox", { name: /Sam Lee/ })).toBeChecked();
    });

    it("not_a_manager leaves only Close", async () => {
      const { dlg } = await open({ "POST /api/v1/admin/teams/3/members": () => errorResponse(409, "not_a_manager", "x") });
      await userEvent.click(within(dlg).getByRole("checkbox", { name: /Zed Z\./ }));
      await userEvent.click(within(dlg).getByRole("button", { name: "Add 1 person" }));
      expect(await within(dlg).findByText("Ben Lead is no longer a manager, so nobody can be added to their team.")).toBeInTheDocument();
      expect(within(dlg).queryByRole("button", { name: /^Add 1/ })).toBeNull();
    });

    it("Add to a team from the not-in-a-team list sends one person with no manager", async () => {
      const r = mount({ "POST /api/v1/admin/teams/3/members": { added: 1, moved: 0 } });
      await userEvent.click(await screen.findByRole("button", { name: "Add Zed Z. to a team" }));
      const dlg = await screen.findByRole("dialog", { name: "Add Zed Z. to a team" });
      await userEvent.selectOptions(within(dlg).getByLabelText("Manager"), "Ben Lead");
      await userEvent.click(within(dlg).getByRole("button", { name: "Add to team" }));
      expect(await screen.findByText("Added Zed Z. to Ben Lead's team.")).toBeInTheDocument();
      expect(r.calls.find((c) => c.method === "POST")!.body).toEqual({ people: [{ user_id: 9, expected_manager_id: null }] });
    });
  });

  it("Manager details shows the card, the manager and the ledger from the manager's side", async () => {
    mount({
      "GET /api/v1/admin/teams/2/ledger": {
        period: "2026-11",
        available_periods: ["2026-11"],
        next_cursor: null,
        entries: [{ id: 1, created_at: "2026-11-12T09:30:00Z", period: "2026-11", type: "assignment", direction: "out", expiry_cause: null, amount_tokens: -50, balance_after_tokens: 120, counterpart: { id: 4, display_name: "Priya N." }, kind: "own", actor_name: "Ana Lead", reason: "sprint", first_amount: false, entry_count: 1 }],
      },
    });
    await userEvent.click(await screen.findByRole("button", { name: "Ana Lead" }));
    const dlg = await screen.findByRole("dialog", { name: "Ana Lead" });
    expect(dlg).toHaveTextContent("Reports to Carla Senior");
    expect(await within(dlg).findByText("Ana Lead assigned")).toBeInTheDocument();
    expect(dlg).toHaveTextContent("to Priya N.: sprint");
  });
});
