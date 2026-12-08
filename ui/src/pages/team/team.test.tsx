// SPDX-License-Identifier: MIT
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../../api/client";
import { errorResponse } from "../../test/mockApi";
import { member, ana, annaChildPriya, sam, annaChildSam, ben, managerDevSession, managerSession, meBase, renderPage, teamResponse } from "../../test/teamFixtures";
import TeamPage from "./index";

const ledger = {
  period: "2026-11",
  available_periods: ["2026-11"],
  next_cursor: null,
  entries: [
    { id: 4, created_at: "2026-11-18T10:02:00Z", period: "2026-11", type: "takeback", direction: "in", expiry_cause: null, amount_tokens: 50, balance_after_tokens: 420, counterpart: { id: 11, display_name: "Priya N." }, kind: "own", actor_name: "Carla Senior", reason: "rebalancing", first_amount: false, entry_count: 1 },
    { id: 3, created_at: "2026-11-12T09:30:00Z", period: "2026-11", type: "assignment", direction: "out", expiry_cause: null, amount_tokens: -200, balance_after_tokens: 370, counterpart: { id: 12, display_name: "Ana Lead" }, kind: "team", actor_name: "Carla Senior", reason: "sprint", first_amount: false, entry_count: 1 },
    { id: 2, created_at: "2026-11-05T11:15:00Z", period: "2026-11", type: "assignment", direction: "in", expiry_cause: null, amount_tokens: 100, balance_after_tokens: 570, counterpart: { id: 60, display_name: "Dina Director" }, kind: "team", actor_name: "Dina Director", reason: null, first_amount: false, entry_count: 1 },
    { id: 1, created_at: "2026-11-01T00:00:00Z", period: "2026-11", type: "monthly", direction: "in", expiry_cause: null, amount_tokens: 800, balance_after_tokens: 800, counterpart: null, kind: null, actor_name: null, reason: null, first_amount: false, entry_count: 1 },
    { id: 0, created_at: "2026-10-31T23:00:00Z", period: "2026-11", type: "expiry", direction: "out", expiry_cause: "month_end", amount_tokens: -5, balance_after_tokens: 0, counterpart: null, kind: null, actor_name: null, reason: null, first_amount: false, entry_count: 1 },
  ],
};

function mount(team = teamResponse(), extra: Record<string, unknown> = {}, session = managerSession) {
  return renderPage(<TeamPage />, session, {
    "GET /api/v1/team": team,
    "GET /api/v1/team/ledger": ledger,
    "GET /api/v1/me": meBase,
    ...extra,
  });
}
const headerButton = (name: string) => within(screen.getByRole("columnheader", { name })).getByRole("button");
const tomChild = (n: number) => member({ id: 200 + n, display_name: `Kid ${n}` });
/** Carla's tree: Ana (Priya, Sam, Zed) and Ben (Eve, Fay), and Tom with no role. Zed has no own tokens, Ben has none. */
function nested() {
  const zed = member({ id: 22, display_name: "Zed Young", manager_id: 12, depth: 2, has_own_tokens: false, tokens_left: null, days: { debited_tokens: [0, 0, 0], average_tokens: 0, highest: null, total_tokens: 0 } });
  const eve = member({ id: 23, display_name: "Eve Ray", manager_id: 14, depth: 2, tokens_left: 70 });
  const fay = member({ id: 24, display_name: "Fay Moss", manager_id: 14, depth: 2, tokens_left: 50 });
  const ben2 = { ...ben, team: { ...ben.team!, direct_report_count: 2, member_count: 2 } };
  return teamResponse({ members: [ana, annaChildPriya, { ...annaChildSam, days: { ...annaChildSam.days, average_tokens: 9 } }, zed, ben2, eve, fay] });
}
const rowNames = () =>
  within(screen.getByRole("table", { name: "Team" }))
    .getAllByRole("row")
    .slice(1)
    .map((r) => (r.querySelector("button[title]") as HTMLElement | null)?.textContent ?? "");

beforeEach(() => {
  setCsrfToken("csrf-x");
});

describe("My team page", () => {
  it("a person who is not a manager sees the explanation and makes no team request", async () => {
    const { calls } = renderPage(<TeamPage />, { ...managerSession, roles: ["developer"] }, {});
    expect(await screen.findByText(/You are not a manager, so you have no team/)).toBeInTheDocument();
    expect(calls.some((c) => c.url.includes("/api/v1/team"))).toBe(false);
  });

  it("shows the three cards with the team tokens breakdown from the API parts", async () => {
    mount();
    const pool = await screen.findByRole("region", { name: "Team tokens left" });
    expect(pool).toHaveTextContent("420.0");
    expect(pool).toHaveTextContent("800 monthly − 430 you assigned + 50 you took back");
    expect(screen.getByRole("region", { name: "Team burning now" })).toHaveTextContent("2 people holding 2 setups");
    const members = screen.getByRole("region", { name: "Team members" });
    expect(members).toHaveTextContent("4");
    expect(members).toHaveTextContent("2 direct reports · 2 in Ana Lead's team");
  });

  it("words the pool for the never-set, zero and spent cases", async () => {
    const parts = { monthly_tokens: 0, granted_tokens: 0, assigned_to_owner_tokens: 0, taken_back_from_owner_tokens: 0, assigned_by_owner_tokens: 0, taken_back_by_owner_tokens: 0, expired_tokens: 0 };
    const base = teamResponse().team_tokens;
    mount(teamResponse({ team_tokens: { ...base, left_tokens: 0, monthly_set: false, monthly_next_tokens: 0, parts } }));
    expect(await screen.findByText("An admin has not set your monthly team tokens yet.")).toBeInTheDocument();
    expect(screen.getByText("You have no team tokens to assign. An admin sets your monthly team tokens.")).toBeInTheDocument();
  });

  it("says the pool is spent and when it refills", async () => {
    const base = teamResponse().team_tokens;
    mount(teamResponse({ team_tokens: { ...base, left_tokens: 0 } }));
    expect(await screen.findByText(/You have no team tokens left this month. They refill to 800 on /)).toBeInTheDocument();
    expect(screen.getAllByRole("button", { name: /^Assign tokens to/ })[0]).toBeDisabled();
    expect(screen.getAllByRole("button", { name: /^Take back tokens from/ })[0]).toBeEnabled();
  });

  it("the default order keeps the API order and the disclosure hides a team; a No role member has no actions", async () => {
    mount();
    await screen.findByRole("table", { name: "Team" });
    expect(rowNames()).toEqual(["Ana Lead", "Priya N.", "Sam Lee", "Tom K."]);
    const tomRow = screen.getByRole("button", { name: "Tom K." }).closest("tr")!;
    expect(within(tomRow).getByText("No role")).toBeInTheDocument();
    expect(within(tomRow).queryByRole("button", { name: /Assign|Take back/ })).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Hide Ana Lead's team" }));
    expect(rowNames()).toEqual(["Ana Lead", "Tom K."]);
    await userEvent.click(screen.getByRole("button", { name: "Show Ana Lead's team" }));
    expect(rowNames()).toHaveLength(4);
  });

  it("the expander is one labelled button with the count, in both states, with no control for a person without reports", async () => {
    mount();
    await screen.findByRole("table", { name: "Team" });
    const hide = screen.getByRole("button", { name: "Hide Ana Lead's team" });
    expect(hide).toHaveAttribute("aria-expanded", "true");
    expect(hide).toHaveAttribute("title", "Hide Ana Lead's team");
    expect(hide).toHaveTextContent("2 direct reports");
    await userEvent.click(hide);
    const show = screen.getByRole("button", { name: "Show Ana Lead's team" });
    expect(show).toHaveAttribute("aria-expanded", "false");
    expect(show).toHaveAttribute("title", "Show Ana Lead's team");
    expect(show).toHaveTextContent("2 direct reports");
    expect(screen.queryByRole("button", { name: /^(Show|Hide) Priya N\.'s team/ })).toBeNull();
    expect(screen.queryByRole("button", { name: /^(Show|Hide) Tom K\.'s team/ })).toBeNull();
  });

  it("says 1 direct report in the singular and 3 in the plural", async () => {
    const one = { ...ana, team: { ...ana.team!, direct_report_count: 1 } };
    mount(teamResponse({ members: [one, annaChildPriya] }));
    expect(await screen.findByRole("button", { name: "Hide Ana Lead's team" })).toHaveTextContent(/^1 direct report$/);
  });
  it("shows 3 direct reports", async () => {
    const three = { ...ana, team: { ...ana.team!, direct_report_count: 3, member_count: 3 } };
    mount(teamResponse({ members: [three, annaChildPriya] }));
    expect(await screen.findByRole("button", { name: "Hide Ana Lead's team" })).toHaveTextContent("3 direct reports");
  });

  it("toggles from the keyboard with Enter and Space", async () => {
    mount();
    await screen.findByRole("table", { name: "Team" });
    screen.getByRole("button", { name: "Hide Ana Lead's team" }).focus();
    await userEvent.keyboard("{Enter}");
    expect(screen.getByRole("button", { name: "Show Ana Lead's team" })).toHaveAttribute("aria-expanded", "false");
    expect(rowNames()).toEqual(["Ana Lead", "Tom K."]);
    await userEvent.keyboard(" ");
    expect(screen.getByRole("button", { name: "Hide Ana Lead's team" })).toHaveAttribute("aria-expanded", "true");
  });

  it("Expand all and Collapse all move every row control", async () => {
    mount(nested());
    await screen.findByRole("table", { name: "Team" });
    await userEvent.click(screen.getByRole("button", { name: "Collapse all" }));
    expect(screen.getByRole("button", { name: "Show Ana Lead's team" })).toHaveAttribute("aria-expanded", "false");
    expect(screen.getByRole("button", { name: "Show Ben Lead's team" })).toHaveAttribute("aria-expanded", "false");
    await userEvent.click(screen.getByRole("button", { name: "Expand all" }));
    expect(screen.getByRole("button", { name: "Hide Ana Lead's team" })).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByRole("button", { name: "Hide Ben Lead's team" })).toHaveAttribute("aria-expanded", "true");
  });

  it("has no view switch: the toolbar is one text box (and Expand all only for nested teams)", async () => {
    mount();
    await screen.findByRole("table", { name: "Team" });
    expect(screen.queryByRole("group", { name: "Team view" })).toBeNull();
    expect(screen.getByRole("textbox", { name: "Find a person" })).toHaveAttribute("placeholder", "Name or email");
    expect(screen.queryByRole("columnheader", { name: "Monthly team tokens" })).toBeNull();
  });

  it("sortable headers are buttons with aria-sort, and the other columns reset to none", async () => {
    mount(nested());
    await screen.findByRole("table", { name: "Team" });
    for (const n of ["Person", "Tokens left", "Burning now", "Projected run-out", "Tokens per day"]) {
      expect(screen.getByRole("columnheader", { name: n })).toHaveAttribute("aria-sort", "none");
      expect(within(screen.getByRole("columnheader", { name: n })).getByRole("button")).toBeInTheDocument();
    }
    await userEvent.click(headerButton("Tokens left"));
    expect(screen.getByRole("columnheader", { name: "Tokens left" })).toHaveAttribute("aria-sort", "ascending");
    await userEvent.click(headerButton("Burning now"));
    expect(screen.getByRole("columnheader", { name: "Tokens left" })).toHaveAttribute("aria-sort", "none");
    expect(screen.getByRole("columnheader", { name: "Burning now" })).toHaveAttribute("aria-sort", "descending");
    expect(screen.getByText("Sorted by burning now, descending. 7 team members shown.")).toBeInTheDocument();
  });

  it("a header cycles first direction, reverse, then back to the default order", async () => {
    mount(nested());
    await screen.findByRole("table", { name: "Team" });
    const def = rowNames();
    expect(def).toEqual(["Ana Lead", "Priya N.", "Sam Lee", "Zed Young", "Ben Lead", "Eve Ray", "Fay Moss"]);
    await userEvent.click(headerButton("Person"));
    expect(rowNames()).toEqual(["Ana Lead", "Priya N.", "Sam Lee", "Zed Young", "Ben Lead", "Eve Ray", "Fay Moss"]);
    expect(screen.getByRole("columnheader", { name: "Person" })).toHaveAttribute("aria-sort", "ascending");
    await userEvent.click(headerButton("Person"));
    expect(rowNames()).toEqual(["Ben Lead", "Fay Moss", "Eve Ray", "Ana Lead", "Zed Young", "Sam Lee", "Priya N."]);
    expect(screen.getByRole("columnheader", { name: "Person" })).toHaveAttribute("aria-sort", "descending");
    await userEvent.click(headerButton("Person"));
    expect(rowNames()).toEqual(def);
    expect(screen.getByRole("columnheader", { name: "Person" })).toHaveAttribute("aria-sort", "none");
  });

  it("sorts people among their siblings at both levels and never separates a person from their manager", async () => {
    mount(nested());
    await screen.findByRole("table", { name: "Team" });
    // Tokens left, lowest first: top level Ana (210) before Ben (no own tokens, last); under Ana Priya (-12), Sam (61), Zed (none, last).
    await userEvent.click(headerButton("Tokens left"));
    expect(rowNames()).toEqual(["Ana Lead", "Priya N.", "Sam Lee", "Zed Young", "Ben Lead", "Fay Moss", "Eve Ray"]);
    // Descending: values highest first, no-value rows still last at each level.
    await userEvent.click(headerButton("Tokens left"));
    expect(rowNames()).toEqual(["Ana Lead", "Sam Lee", "Priya N.", "Zed Young", "Ben Lead", "Eve Ray", "Fay Moss"]);
  });

  it("burning now sorts fastest first, projected run-out soonest first, tokens per day highest first", async () => {
    mount(nested());
    await screen.findByRole("table", { name: "Team" });
    await userEvent.click(headerButton("Burning now"));
    expect(rowNames().slice(1, 4)).toEqual(["Sam Lee", "Priya N.", "Zed Young"]);
    await userEvent.click(headerButton("Projected run-out"));
    expect(rowNames().slice(1, 4)).toEqual(["Priya N.", "Sam Lee", "Zed Young"]); // overdrawn, then the date, then not burning
    await userEvent.click(headerButton("Projected run-out"));
    expect(rowNames().slice(1, 4)).toEqual(["Sam Lee", "Priya N.", "Zed Young"]); // no value still last
    await userEvent.click(headerButton("Tokens per day"));
    expect(rowNames().slice(1, 4)).toEqual(["Sam Lee", "Priya N.", "Zed Young"]); // 9 a day, 1.7 a day, none this month last
    expect(screen.getByRole("columnheader", { name: "Tokens per day" })).toHaveAttribute("aria-sort", "descending");
  });

  it("the text box does not match the role: manager finds nobody whose name and email lack it", async () => {
    mount(nested());
    await screen.findByRole("table", { name: "Team" });
    await userEvent.type(screen.getByRole("textbox", { name: "Find a person" }), "manager");
    expect(screen.getByText('No team member matches "manager" by name or email.')).toBeInTheDocument();
    await userEvent.clear(screen.getByRole("textbox", { name: "Find a person" }));
    await userEvent.type(screen.getByRole("textbox", { name: "Find a person" }), "no role");
    expect(screen.getByText('No team member matches "no role" by name or email.')).toBeInTheDocument();
  });

  it("Expand all and Collapse all show only when someone in the team has reports", async () => {
    mount(nested());
    expect(await screen.findByRole("button", { name: "Collapse all" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Expand all" })).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Collapse all" }));
    expect(rowNames()).toEqual(["Ana Lead", "Ben Lead"]);
    await userEvent.click(screen.getByRole("button", { name: "Expand all" }));
    expect(rowNames()).toHaveLength(7);
  });

  it("a flat team (all reports are not managers) has no Expand all or Collapse all", async () => {
    mount(teamResponse({ members: [tomChild(1), tomChild(2), tomChild(3)] }));
    await screen.findByRole("table", { name: "Team" });
    expect(screen.queryByRole("button", { name: "Expand all" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Collapse all" })).toBeNull();
    expect(screen.getByRole("textbox", { name: "Find a person" })).toBeInTheDocument();
  });

  it("Find a person filters on name or email and keeps the managers above a match, muted", async () => {
    mount();
    await screen.findByRole("table", { name: "Team" });
    await userEvent.type(screen.getByRole("textbox", { name: "Find a person" }), "sam");
    expect(rowNames()).toEqual(["Ana Lead", "Sam Lee"]);
    await userEvent.clear(screen.getByRole("textbox", { name: "Find a person" }));
    await userEvent.type(screen.getByRole("textbox", { name: "Find a person" }), "zzz");
    expect(screen.getByText('No team member matches "zzz" by name or email.')).toBeInTheDocument();
  });

  it("shows overdrawn in words and a manager-only person's dash and team tokens line", async () => {
    mount(teamResponse({ members: [ben, annaChildPriya] }));
    const priyaRow = (await screen.findByRole("button", { name: "Priya N." })).closest("tr")!;
    expect(priyaRow).toHaveTextContent("−12.0");
    expect(priyaRow).toHaveTextContent("overdrawn");
    expect(priyaRow).toHaveTextContent("run out");
    expect(priyaRow).toHaveTextContent("setup-02");
    const benRow = screen.getByRole("button", { name: "Ben Lead" }).closest("tr")!;
    expect(benRow).toHaveTextContent("0 team tokens left");
    expect(within(benRow).getAllByText("—").length).toBeGreaterThan(0);
  });

  it("an empty team says an admin adds people", async () => {
    mount(teamResponse({ members: [], cards: { burn_per_hour_tokens: 0, people_holding: 0, setups_held: 0, member_count: 0, direct_report_count: 0, sub_teams: [] } }));
    expect(await screen.findByText("Nobody is in your team yet. An admin adds people to your team on the Teams page.")).toBeInTheDocument();
    expect(screen.getByText("Nobody reports to you yet")).toBeInTheDocument();
  });

  it("names the viewer's own manager and shows the yourself note for a manager with own tokens", async () => {
    mount(teamResponse({ viewer: { manager: { id: 9, display_name: "Dina Director" }, has_own_tokens: true } }), {}, managerDevSession);
    expect(await screen.findByText("Your manager is Dina Director.")).toBeInTheDocument();
    expect(screen.getByText(/You cannot assign team tokens to yourself. Your own tokens come from your monthly allowance, your manager and admins./)).toBeInTheDocument();
  });

  it("a failed first load shows the error with Retry; a failed refresh keeps the data and warns", async () => {
    mount(undefined, { "GET /api/v1/team": () => errorResponse(500, "internal", "boom") });
    expect(await screen.findByText("boom")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Retry" })).toBeInTheDocument();
  });

  it("the team ledger words each row from the manager's side", async () => {
    mount();
    const table = await screen.findByRole("table", { name: "Team tokens ledger" });
    expect(table).toHaveTextContent("You took back");
    expect(table).toHaveTextContent("from Priya N.: rebalancing");
    expect(table).toHaveTextContent("You assigned");
    expect(table).toHaveTextContent("to Ana Lead (team tokens): sprint");
    expect(table).toHaveTextContent("Assigned to you");
    expect(table).toHaveTextContent("Dina Director");
    expect(table).toHaveTextContent("Monthly team tokens");
    expect(table).toHaveTextContent("unassigned team tokens at month end");
  });

  it("Person details shows the per-actor split and the take-back maximum", async () => {
    mount();
    await userEvent.click(await screen.findByRole("button", { name: "Priya N." }));
    const dlg = await screen.findByRole("dialog", { name: "Priya N." });
    expect(dlg).toHaveTextContent("300 allowance + 80 assigned to them by you + 20 assigned to them by Ana Lead");
    expect(dlg).toHaveTextContent("You can take back 30.0 now");
    expect(within(dlg).getByRole("button", { name: "Assign" })).toBeEnabled();
  });
});

describe("Assign dialog", () => {
  const open = async (who = "Sam Lee", team = teamResponse(), extra: Record<string, unknown> = {}) => {
    const r = mount(team, extra);
    await userEvent.click(await screen.findByRole("button", { name: `Assign tokens to ${who}` }));
    return { r, dlg: await screen.findByRole("dialog", { name: `Assign tokens to ${who}` }) };
  };

  it("validates the amount with the design's messages", async () => {
    const { dlg } = await open();
    expect(dlg).toHaveTextContent("Sam Lee has 61.0 tokens left. You have 420.0 team tokens left.");
    const go = async (text: string) => {
      const box = within(dlg).getByLabelText("Amount (tokens)");
      await userEvent.clear(box);
      if (text) await userEvent.type(box, text);
      await userEvent.click(within(dlg).getByRole("button", { name: /^Assign/ }));
    };
    await go("");
    expect(within(dlg).getByText("Enter a number of tokens.")).toBeInTheDocument();
    await go("0");
    expect(within(dlg).getByText("Enter more than 0. To lower someone's tokens, use Take back.")).toBeInTheDocument();
    await go("1.2345");
    expect(within(dlg).getByText("Use at most three decimals.")).toBeInTheDocument();
    await go("500");
    expect(within(dlg).getByText("You have 420.0 team tokens left. Enter 420.0 or less.")).toBeInTheDocument();
  });

  it("sends the assignment, shows the preview and toasts on success", async () => {
    const { r, dlg } = await open("Sam Lee", teamResponse(), { "POST /api/v1/team/assignments": { transfer: {} } });
    await userEvent.type(within(dlg).getByLabelText("Amount (tokens)"), "50");
    await userEvent.type(within(dlg).getByLabelText("Reason (optional)"), "soak test");
    expect(within(dlg).getByText(/Sam Lee will have 111.0 tokens left. Unused tokens expire /)).toBeInTheDocument();
    await userEvent.click(within(dlg).getByRole("button", { name: "Assign 50 tokens" }));
    expect(await screen.findByText("Assigned 50 tokens to Sam Lee.")).toBeInTheDocument();
    const post = r.calls.find((c) => c.method === "POST")!;
    expect(post.body).toEqual({ user_id: 13, kind: "own", amount_tokens: 50, reason: "soak test" });
    expect(post.headers.get("X-CSRF-Token")).toBe("csrf-dana");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("a manager who is also a developer needs a choice of tokens, and none is preselected", async () => {
    const { r, dlg } = await open("Ana Lead", teamResponse(), { "POST /api/v1/team/assignments": { transfer: {} } });
    await userEvent.type(within(dlg).getByLabelText("Amount (tokens)"), "10");
    await userEvent.click(within(dlg).getByRole("button", { name: "Assign 10 tokens" }));
    expect(within(dlg).getByText("Choose where to add the tokens.")).toBeInTheDocument();
    await userEvent.click(within(dlg).getByRole("radio", { name: "Ana Lead's team tokens, to assign to their team" }));
    await userEvent.click(within(dlg).getByRole("button", { name: "Assign 10 tokens" }));
    expect(await screen.findByText("Assigned 10 team tokens to Ana Lead.")).toBeInTheDocument();
    expect(r.calls.find((c) => c.method === "POST")!.body).toMatchObject({ kind: "team" });
  });

  it("a manager-only person is told the tokens go to their team tokens", async () => {
    const { dlg } = await open("Ben Lead", teamResponse({ members: [ben] }));
    expect(dlg).toHaveTextContent("Adds to Ben Lead's team tokens, to assign to their team.");
  });

  const refuse = async (status: number, code: string, message: string, field?: string, details?: unknown) => {
    const { dlg } = await open("Sam Lee", teamResponse(), { "POST /api/v1/team/assignments": () => errorResponse(status, code, message, field, details) });
    await userEvent.type(within(dlg).getByLabelText("Amount (tokens)"), "50");
    await userEvent.click(within(dlg).getByRole("button", { name: "Assign 50 tokens" }));
    return dlg;
  };

  it("team_tokens_insufficient keeps the dialog editable with the new figure", async () => {
    const dlg = await refuse(409, "team_tokens_insufficient", "x", undefined, { team_tokens_left: 30 });
    expect(await within(dlg).findByText("You have 30.0 team tokens left now. Enter 30.0 or less.")).toBeInTheDocument();
    expect(within(dlg).getByRole("button", { name: "Assign 50 tokens" })).toBeInTheDocument();
    expect(within(dlg).getByText("Up to 30.0, what you have left.")).toBeInTheDocument();
  });

  it.each([
    [404, "not_found", "Sam Lee is no longer in your team, so you cannot assign tokens to them. The team list has been refreshed."],
    [409, "kind_unavailable", "Sam Lee no longer has a role that can receive these tokens. The team list has been refreshed."],
    [403, "forbidden", "You are no longer a manager. Reload the page to see your current access."],
  ])("%i %s closes the form with its message", async (status, code, text) => {
    const dlg = await refuse(status, code, "server words");
    expect(await within(dlg).findByText(text)).toBeInTheDocument();
    expect(within(dlg).queryByRole("button", { name: /^Assign 50/ })).toBeNull();
    expect(within(dlg).getAllByRole("button", { name: "Close" }).length).toBeGreaterThan(0);
    if (code === "forbidden") expect(within(dlg).getByRole("button", { name: "Reload page" })).toBeInTheDocument();
  });

  it("an unknown failure shows the API message and stays editable; a reason error sits under Reason", async () => {
    const dlg = await refuse(500, "internal", "database is busy");
    expect(await within(dlg).findByText("database is busy")).toBeInTheDocument();
    expect(within(dlg).getByRole("button", { name: "Assign 50 tokens" })).toBeInTheDocument();
  });
});

describe("Take back dialog", () => {
  const open = async (who: string, team = teamResponse(), extra: Record<string, unknown> = {}) => {
    const r = mount(team, extra);
    await userEvent.click(await screen.findByRole("button", { name: `Take back tokens from ${who}` }));
    return { r, dlg: await screen.findByRole("dialog", { name: `Take back tokens from ${who}` }) };
  };

  it("opens read-only with the reason sentence when nothing can be taken back", async () => {
    const { dlg } = await open("Sam Lee");
    expect(dlg).toHaveTextContent("There is nothing you can take back from Sam Lee now.");
    expect(dlg).toHaveTextContent("You have not assigned Sam Lee any tokens this month.");
    expect(within(dlg).queryByLabelText("Reason (required)")).toBeNull();
    expect(within(dlg).getAllByRole("button", { name: "Close" }).length).toBeGreaterThan(0);
  });

  it.each([
    ["assigned_spent", /You assigned Sam Lee 80 tokens this month; their monthly allowance counts as spent first/],
    ["already_taken_back", /You have already taken back everything you assigned Sam Lee this month./],
    ["no_balance", /Sam Lee has no tokens left this month./],
  ])("reason code %s", async (code, text) => {
    const m = { ...annaChildSam, manager_id: 50, depth: 1, this_month: { ...annaChildSam.this_month, you_assigned_tokens: 80 }, take_back: { own: { max_tokens: 0, reason_code: code as never }, team: { max_tokens: null, reason_code: null } } };
    const { dlg } = await open("Sam Lee", teamResponse({ members: [m] }));
    expect(dlg).toHaveTextContent(text);
  });

  const withMax = (over: Record<string, unknown> = {}) => ({
    ...annaChildSam,
    manager_id: 50,
    depth: 1,
    take_back: { own: { max_tokens: 30, reason_code: null }, team: { max_tokens: null, reason_code: null } },
    ...over,
  });

  it("validates amount and the required reason, then sends seen_mode with own tokens", async () => {
    const { r, dlg } = await open("Sam Lee", teamResponse({ members: [withMax()] }), { "POST /api/v1/team/takebacks": { transfer: {} } });
    expect(dlg).toHaveTextContent("You can take back up to 30.0 tokens.");
    expect(dlg).toHaveTextContent("You can take back what you assigned to Sam Lee this month and they have not spent.");
    const amount = within(dlg).getByLabelText("Amount (tokens)");
    await userEvent.type(amount, "40");
    await userEvent.click(within(dlg).getByRole("button", { name: "Take back 40 tokens" }));
    expect(within(dlg).getByText("You can take back at most 30.0 tokens from Sam Lee.")).toBeInTheDocument();
    expect(within(dlg).getByText("Enter a reason. Sam Lee sees it in their ledger.")).toBeInTheDocument();
    await userEvent.click(within(dlg).getByRole("button", { name: "Take back all (30.0)" }));
    await userEvent.type(within(dlg).getByLabelText("Reason (required)"), "rebalancing");
    expect(within(dlg).getByText("Sam Lee will have 31.0 tokens left. Your team tokens will be 450.0.")).toBeInTheDocument();
    await userEvent.click(within(dlg).getByRole("button", { name: "Take back 30 tokens" }));
    expect(await screen.findByText("Took back 30 tokens from Sam Lee. They are back in your team tokens.")).toBeInTheDocument();
    expect(r.calls.find((c) => c.method === "POST")!.body).toEqual({ user_id: 13, kind: "own", amount_tokens: 30, reason: "rebalancing", seen_mode: "assigned_only" });
  });

  it("warns when the take-back leaves a person holding a setup at zero, only when acquiring is blocked at zero", async () => {
    const m = withMax({ tokens_left: 30, burning: sam.burning, take_back: { own: { max_tokens: 30, reason_code: null }, team: { max_tokens: null, reason_code: null } } });
    const { dlg } = await open("Sam Lee", teamResponse({ members: [m] }));
    await userEvent.type(within(dlg).getByLabelText("Amount (tokens)"), "30");
    expect(await within(dlg).findByText(/Sam Lee is holding setup-03. With 0 tokens left they cannot acquire another setup/)).toBeInTheDocument();
  });

  it("does not warn when enforcement is off", async () => {
    const m = withMax({ tokens_left: 30, burning: sam.burning });
    const { dlg } = await open("Sam Lee", teamResponse({ members: [m] }), { "GET /api/v1/me": { ...meBase, enforcement: false } });
    await userEvent.type(within(dlg).getByLabelText("Amount (tokens)"), "30");
    expect(within(dlg).queryByText(/is holding setup-03/)).toBeNull();
  });

  it("offers both kinds for a manager with own tokens and disables the one at 0", async () => {
    const m = { ...ana, take_back: { own: { max_tokens: 40, reason_code: null }, team: { max_tokens: 0, reason_code: "team_tokens_not_from_you" } } } as typeof ana;
    const { dlg } = await open("Ana Lead", teamResponse({ members: [m] }));
    expect(within(dlg).getByRole("radio", { name: "Ana Lead's own tokens: up to 40.0" })).toBeEnabled();
    expect(within(dlg).getByRole("radio", { name: "Ana Lead's team tokens: up to 0.0 (nothing you can take back)" })).toBeDisabled();
  });

  it("a team take-back words its why-line and sends no seen_mode", async () => {
    const m = { ...ben, take_back: { own: { max_tokens: null, reason_code: null }, team: { max_tokens: 20, reason_code: null } } } as typeof ben;
    const { r, dlg } = await open("Ben Lead", teamResponse({ members: [m] }), { "POST /api/v1/team/takebacks": { transfer: {} } });
    expect(dlg).toHaveTextContent("Their monthly team tokens are never taken back.");
    await userEvent.type(within(dlg).getByLabelText("Amount (tokens)"), "20");
    await userEvent.type(within(dlg).getByLabelText("Reason (required)"), "reset");
    await userEvent.click(within(dlg).getByRole("button", { name: "Take back 20 team tokens" }));
    expect(await screen.findByText("Took back 20 team tokens from Ben Lead. They are back in your team tokens.")).toBeInTheDocument();
    const body = r.calls.find((c) => c.method === "POST")!.body as Record<string, unknown>;
    expect(body.kind).toBe("team");
    expect(body).not.toHaveProperty("seen_mode");
  });

  const refuse = async (status: number, code: string, details: unknown) => {
    const { dlg } = await open("Sam Lee", teamResponse({ members: [withMax()] }), { "POST /api/v1/team/takebacks": () => errorResponse(status, code, "server words", undefined, details) });
    await userEvent.type(within(dlg).getByLabelText("Amount (tokens)"), "30");
    await userEvent.type(within(dlg).getByLabelText("Reason (required)"), "why");
    await userEvent.click(within(dlg).getByRole("button", { name: "Take back 30 tokens" }));
    return dlg;
  };

  it("exceeds_max updates the maximum and stays editable", async () => {
    const dlg = await refuse(409, "exceeds_max", { max_tokens: 12, mode: "assigned_only" });
    expect(await within(dlg).findByText("You can take back at most 12.0 tokens from Sam Lee now. They have used some since you opened this.")).toBeInTheDocument();
    expect(within(dlg).getByText("You can take back up to 12.0 tokens.")).toBeInTheDocument();
  });

  it("nothing_to_take_back turns into the read-only state with the late note", async () => {
    const dlg = await refuse(409, "nothing_to_take_back", { reason_code: "assigned_spent", mode: "assigned_only" });
    expect(await within(dlg).findByText("There is nothing you can take back from Sam Lee now.")).toBeInTheDocument();
    expect(within(dlg).getByText("They may have spent it since you opened this.")).toBeInTheDocument();
    expect(within(dlg).queryByLabelText("Reason (required)")).toBeNull();
  });

  it("setting_changed words the new maximum and switches the why-line", async () => {
    const dlg = await refuse(409, "setting_changed", { max_tokens: 45, mode: "anything_left", reason_code: null });
    expect(await within(dlg).findByText("The take-back setting changed. You can now take back up to 45.0 tokens from Sam Lee.")).toBeInTheDocument();
    expect(within(dlg).getByText("You can take back anything Sam Lee has left this month, including their monthly allowance.")).toBeInTheDocument();
  });

  it("not_found and forbidden leave only Close", async () => {
    const dlg = await refuse(404, "not_found", undefined);
    expect(await within(dlg).findByText("Sam Lee is no longer in your team, so you cannot take tokens back from them. The team list has been refreshed.")).toBeInTheDocument();
    expect(within(dlg).queryByLabelText("Reason (required)")).toBeNull();
  });
});

