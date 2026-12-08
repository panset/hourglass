// SPDX-License-Identifier: MIT
// Fixes from the independent verification: D4 (month-start date in the deployment's calendar), D5 (top bar refreshes after a
// change), D6 ("1 token", not "1 tokens").
import { useBrowserZone } from "../../test/browserZone";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../../api/client";
import { useOnMeChanged } from "../../shell/meRefresh";
import { meBase, managerSession, renderPage, teamResponse } from "../../test/teamFixtures";
import TeamPage from "./index";

const probe = vi.fn();
function Probe() {
  useOnMeChanged(probe);
  return null;
}

function mount(team = teamResponse(), extra: Record<string, unknown> = {}) {
  return renderPage(
    <>
      <Probe />
      <TeamPage />
    </>,
    managerSession,
    { "GET /api/v1/team": team, "GET /api/v1/team/ledger": { entries: [], next_cursor: null, period: "2026-11", available_periods: ["2026-11"] }, "GET /api/v1/me": meBase, ...extra },
  );
}

useBrowserZone("America/Los_Angeles"); // behind the server: Dec 1 00:00Z is Nov 30 in the browser
beforeEach(() => {
  setCsrfToken("csrf-x");
  probe.mockClear();
});

describe("D4: the refill date is the deployment's month start", () => {
  it("says Dec 1 for a refill at 2026-12-01T00:00:00Z seen from Los Angeles", async () => {
    const base = teamResponse().team_tokens;
    mount(teamResponse({ team_tokens: { ...base, left_tokens: 0 } }));
    expect(await screen.findByText(/They refill to 800 on Dec 1\./)).toBeInTheDocument();
    expect(screen.queryByText(/Nov 30/)).toBeNull();
  });

  it("says Nov 30 as the last day in the Assign preview", async () => {
    mount();
    await userEvent.click(await screen.findByRole("button", { name: "Assign tokens to Sam Lee" }));
    const dlg = await screen.findByRole("dialog", { name: "Assign tokens to Sam Lee" });
    await userEvent.type(within(dlg).getByLabelText("Amount (tokens)"), "5");
    expect(within(dlg).getByText(/Unused tokens expire Nov 30\./)).toBeInTheDocument();
  });
});

describe("D5 and D6 after an Assign and a Take back", () => {
  it("assigns one token: singular notice, and the top bar is told to re-read /me", async () => {
    mount(teamResponse(), { "POST /api/v1/team/assignments": { transfer: {} } });
    await userEvent.click(await screen.findByRole("button", { name: "Assign tokens to Sam Lee" }));
    const dlg = await screen.findByRole("dialog", { name: "Assign tokens to Sam Lee" });
    await userEvent.type(within(dlg).getByLabelText("Amount (tokens)"), "1");
    expect(within(dlg).getByRole("button", { name: "Assign 1 token" })).toBeInTheDocument();
    expect(probe).not.toHaveBeenCalled();
    await userEvent.click(within(dlg).getByRole("button", { name: "Assign 1 token" }));
    expect(await screen.findByText("Assigned 1 token to Sam Lee.")).toBeInTheDocument();
    expect(probe).toHaveBeenCalledTimes(1);
  });

  it("does not tell the top bar when the assignment fails", async () => {
    mount(teamResponse(), { "POST /api/v1/team/assignments": () => new Response(JSON.stringify({ error: { code: "forbidden", message: "no" } }), { status: 403 }) });
    await userEvent.click(await screen.findByRole("button", { name: "Assign tokens to Sam Lee" }));
    const dlg = await screen.findByRole("dialog", { name: "Assign tokens to Sam Lee" });
    await userEvent.type(within(dlg).getByLabelText("Amount (tokens)"), "5");
    await userEvent.click(within(dlg).getByRole("button", { name: "Assign 5 tokens" }));
    await within(dlg).findByRole("alert");
    expect(probe).not.toHaveBeenCalled();
  });
});
