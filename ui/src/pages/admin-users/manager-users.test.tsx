// SPDX-License-Identifier: MIT
// Users page, manager roles (UX 5.1): the Manager box, the Team column, role guards and Grant to team tokens.
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { adminSession, errorResponse } from "../../test/mockApi";
import { renderPage } from "../../test/teamFixtures";
import { localAdmin, priya, sam, userList } from "../admin-shared/fixtures";
import type { AdminUser } from "./api";
import Page from "./index";

const teamOf = (over: Record<string, unknown> = {}) => ({ left_tokens: 120, monthly_set: true, monthly_tokens: 500, monthly_next_tokens: 500, credits_now_if_saved: false, direct_report_count: 0, member_count: 0, ...over });
const u = (over: Partial<AdminUser>): AdminUser => ({ ...sam, has_own_tokens: true, manager: null, team: null, ...over });

const ana = u({ id: 30, display_name: "Ana Lead", email: "ana@northwind.example", roles: ["developer", "manager"], manager: { id: 31, display_name: "Carla Senior" }, team: teamOf({ direct_report_count: 3, member_count: 3 }), balance_tokens: 142, active_holds: [] });
const carla = u({ id: 31, display_name: "Carla Senior", email: "carla@northwind.example", roles: ["manager"], has_own_tokens: false, balance_tokens: null, team: teamOf({ monthly_set: false, left_tokens: 20 }) });
const ben = u({ id: 32, display_name: "Ben Lead", email: "ben@northwind.example", roles: ["developer", "manager"], team: teamOf(), balance_tokens: -12, overdrawn: true });
const plain = u({ id: 33, display_name: "Zed Z.", email: "zed@northwind.example", manager: { id: 30, display_name: "Ana Lead" } });

function mount(users: AdminUser[], extra: Record<string, unknown> = {}) {
  return renderPage(<Page />, adminSession, {
    "GET /api/v1/admin/users": ({ url }: { url: string }) => (url.includes("status=pending") ? userList([]) : userList(users)),
    "GET /api/v1/admin/preapprovals": { preapprovals: [] },
    ...extra,
  });
}
const rowOf = async (name: string) => {
  const table = await screen.findByRole("table", { name: "Users" });
  return within(table).getAllByRole("row").find((r) => r.querySelector("td")?.textContent?.startsWith(name))!;
};

describe("Users page with manager roles", () => {
  it("shows the Manager checkbox after Developer and Admin, and the Team column", async () => {
    mount([localAdmin, ana, carla, plain]);
    const row = await rowOf("Ana Lead");
    const boxes = within(row).getAllByRole("checkbox").map((b) => b.parentElement!.textContent);
    expect(boxes).toEqual(["Developer", "Admin", "Manager"]);
    expect(within(row).getByText("Manages 3 · 500 team tokens / month")).toBeInTheDocument();
    expect(row).toHaveTextContent("Reports to Carla Senior");
    const carlaRow = await rowOf("Carla Senior");
    expect(carlaRow).toHaveTextContent("No manager");
    expect(carlaRow).toHaveTextContent("Manages 0 · monthly team tokens not set");
    expect(screen.getByRole("columnheader", { name: "Team" })).toBeInTheDocument();
  });

  it("gives a manager-only person a Grant button, and a plain developer too", async () => {
    mount([localAdmin, carla, plain]);
    expect(await screen.findByRole("button", { name: "Grant to Carla Senior" })).toBeInTheDocument();
  });

  it("an older API (no has_own_tokens anywhere) shows no Manager box, no Team column", async () => {
    mount([localAdmin, priya, sam]);
    await screen.findByText("Priya N.");
    expect(screen.queryByRole("checkbox", { name: "Manager" })).toBeNull();
    expect(screen.queryByRole("columnheader", { name: "Team" })).toBeNull();
  });

  it("removing Manager from someone with direct reports shows the refusal and resets the boxes", async () => {
    mount([localAdmin, ana, plain], { "PUT /api/v1/admin/users/30/roles": () => errorResponse(409, "has_team_members", "server", undefined, { direct_report_count: 3 }) });
    const row = await rowOf("Ana Lead");
    await userEvent.click(within(row).getByRole("checkbox", { name: "Manager" }));
    await userEvent.click(within(row).getByRole("button", { name: "Save roles for Ana Lead" }));
    expect(await within(row).findByText("Ana Lead still has 3 direct reports. Move them to another manager or remove them from the team on the Teams page first.")).toBeInTheDocument();
    expect(within(row).getByRole("checkbox", { name: "Manager" })).toBeChecked();
  });

  it("removing Manager from someone with no team members asks first and names the team tokens that expire", async () => {
    const r = mount([localAdmin, ben], { "PUT /api/v1/admin/users/32/roles": {} });
    const row = await rowOf("Ben Lead");
    await userEvent.click(within(row).getByRole("checkbox", { name: "Manager" }));
    await userEvent.click(within(row).getByRole("button", { name: "Save roles for Ben Lead" }));
    const dlg = await screen.findByRole("dialog", { name: "Remove the manager role from Ben Lead?" });
    expect(dlg).toHaveTextContent("Ben Lead has 120 team tokens left. They expire now, and Ben Lead's monthly team tokens are set to 0.");
    expect(r.calls.some((c) => c.method === "PUT")).toBe(false);
    await userEvent.click(within(dlg).getByRole("button", { name: "Remove manager role" }));
    await screen.findByRole("heading", { name: "Users" });
    expect(r.calls.find((c) => c.method === "PUT")!.body).toEqual({ roles: ["developer"] });
  });

  it("removing Developer from a manager + developer asks first, with the debt wording for a negative balance", async () => {
    mount([localAdmin, ben]);
    const row = await rowOf("Ben Lead");
    await userEvent.click(within(row).getByRole("checkbox", { name: "Developer" }));
    await userEvent.click(within(row).getByRole("button", { name: "Save roles for Ben Lead" }));
    const dlg = await screen.findByRole("dialog", { name: "Remove Developer from Ben Lead?" });
    expect(dlg).toHaveTextContent("Their balance of −12 tokens is no longer shown and carries into each new month until an admin grants it away.");
  });

  it("removing Developer from someone holding a setup shows the held-setup refusal", async () => {
    const holder = u({ ...ben, balance_tokens: 142, overdrawn: false, active_holds: [{ hold_id: 1, setup_id: 4, setup_name: "setup-04" }] });
    mount([localAdmin, holder], { "PUT /api/v1/admin/users/32/roles": () => errorResponse(409, "has_active_hold", "server") });
    const row = await rowOf("Ben Lead");
    await userEvent.click(within(row).getByRole("checkbox", { name: "Developer" }));
    await userEvent.click(within(row).getByRole("button", { name: "Save roles for Ben Lead" }));
    await userEvent.click(await screen.findByRole("button", { name: "Remove Developer" }));
    expect(await screen.findByText("Ben Lead holds setup-04. Release or force-release it before removing Developer.")).toBeInTheDocument();
  });

  it("giving Manager shows the next-steps notice with a link to Teams", async () => {
    mount([localAdmin, plain], { "PUT /api/v1/admin/users/33/roles": {} });
    const row = await rowOf("Zed Z.");
    await userEvent.click(within(row).getByRole("checkbox", { name: "Manager" }));
    await userEvent.click(within(row).getByRole("button", { name: "Save roles for Zed Z." }));
    expect(await screen.findByText(/Zed Z. is now a manager. Set their monthly team tokens and add people to their team on the/)).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Teams page" })).toHaveAttribute("href", "/admin/teams");
  });

  describe("Grant", () => {
    it("a manager + developer chooses where; team tokens send kind team, with the cap on corrections", async () => {
      const r = mount([localAdmin, ana], { "POST /api/v1/admin/users/30/grants": { entry: {}, user: {} } });
      await userEvent.click(await screen.findByRole("button", { name: "Grant to Ana Lead" }));
      const panel = await screen.findByRole("complementary", { name: "Grant tokens" });
      expect(panel).toHaveTextContent("Team tokens 120 left of 500 monthly");
      await userEvent.type(within(panel).getByLabelText("Amount"), "-500");
      await userEvent.type(within(panel).getByLabelText("Reason (required)"), "fix");
      await userEvent.click(within(panel).getByRole("button", { name: "Grant tokens" }));
      expect(within(panel).getByText("Choose where to add the tokens.")).toBeInTheDocument();
      await userEvent.click(within(panel).getByRole("radio", { name: "Team tokens" }));
      expect(within(panel).queryByRole("button", { name: /^Reset to/ })).toBeNull();
      await userEvent.click(within(panel).getByRole("button", { name: "Grant tokens" }));
      expect(within(panel).getByText("Ana Lead has 120 team tokens left. A correction can remove at most 120.")).toBeInTheDocument();
      const amount = within(panel).getByLabelText("Amount");
      await userEvent.clear(amount);
      await userEvent.type(amount, "300");
      await userEvent.click(within(panel).getByRole("button", { name: "Grant tokens" }));
      expect(await screen.findByText("Granted +300 team tokens to Ana Lead.")).toBeInTheDocument();
      expect(r.calls.find((c) => c.method === "POST")!.body).toEqual({ amount_tokens: 300, reason: "fix", kind: "team" });
    });

    it("own tokens send no kind at all, so an older API keeps working", async () => {
      const r = mount([localAdmin, ana], { "POST /api/v1/admin/users/30/grants": { entry: {}, user: {} } });
      await userEvent.click(await screen.findByRole("button", { name: "Grant to Ana Lead" }));
      const panel = await screen.findByRole("complementary", { name: "Grant tokens" });
      await userEvent.click(within(panel).getByRole("radio", { name: "Own tokens" }));
      await userEvent.type(within(panel).getByLabelText("Amount"), "5");
      await userEvent.type(within(panel).getByLabelText("Reason (required)"), "r");
      await userEvent.click(within(panel).getByRole("button", { name: "Grant tokens" }));
      await screen.findByText("Granted +5 tokens to Ana Lead.");
      expect(r.calls.find((c) => c.method === "POST")!.body).toEqual({ amount_tokens: 5, reason: "r" });
    });

    it("a manager-only person gets the team line, no radios and no Reset; insufficient team tokens use the API figure", async () => {
      mount([localAdmin, carla], { "POST /api/v1/admin/users/31/grants": () => errorResponse(409, "team_tokens_insufficient", "x", undefined, { team_tokens_left: 20 }) });
      await userEvent.click(await screen.findByRole("button", { name: "Grant to Carla Senior" }));
      const panel = await screen.findByRole("complementary", { name: "Grant tokens" });
      expect(panel).toHaveTextContent("Adds to Carla Senior's team tokens.");
      expect(within(panel).queryByRole("radio")).toBeNull();
      expect(within(panel).queryByRole("button", { name: /^Reset to/ })).toBeNull();
      await userEvent.type(within(panel).getByLabelText("Amount"), "-5");
      await userEvent.type(within(panel).getByLabelText("Reason (required)"), "r");
      await userEvent.click(within(panel).getByRole("button", { name: "Grant tokens" }));
      expect(await within(panel).findByText("Carla Senior has 20 team tokens left. A correction can remove at most 20.")).toBeInTheDocument();
    });

    it("no_own_tokens is worded", async () => {
      mount([localAdmin, ben], { "POST /api/v1/admin/users/32/reset": () => errorResponse(409, "no_own_tokens", "x") });
      await userEvent.click(await screen.findByRole("button", { name: "Grant to Ben Lead" }));
      const panel = await screen.findByRole("complementary", { name: "Grant tokens" });
      await userEvent.click(within(panel).getByRole("radio", { name: "Own tokens" }));
      await userEvent.type(within(panel).getByLabelText("Reason (required)"), "r");
      await userEvent.click(within(panel).getByRole("button", { name: /^Reset to/ }));
      await userEvent.click(await screen.findByRole("button", { name: "Reset balance" }));
      expect(await screen.findByText("Ben Lead has no own tokens. Give them the Developer or Admin role first.")).toBeInTheDocument();
    });
  });

  it("pre-approved users can be given Manager or Manager and developer, sent as role arrays", async () => {
    const r = mount([localAdmin, plain], { "POST /api/v1/admin/preapprovals": { added: 1, preapprovals: [] } });
    await screen.findByRole("table", { name: "Users" });
    const select = screen.getByLabelText("Role");
    expect(within(select).getAllByRole("option").map((o) => o.textContent)).toEqual(["Developer", "Admin", "Manager", "Manager and developer"]);
    await userEvent.selectOptions(select, "Manager and developer");
    await userEvent.type(screen.getByLabelText("Emails to pre-approve"), "new@northwind.example");
    await userEvent.click(screen.getByRole("button", { name: "Add" }));
    await screen.findByRole("table", { name: "Users" });
    expect(r.calls.find((c) => c.method === "POST")!.body).toEqual({ emails: ["new@northwind.example"], roles: ["manager", "developer"] });
  });
});
