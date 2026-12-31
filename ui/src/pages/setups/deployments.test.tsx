// SPDX-License-Identifier: MIT
// The holder's side of automated deployment on the Setups page: the row, the Deploy dialog, Acquire and deploy.
import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { ToastProvider } from "../../components";
import { SessionProvider, useSessionState } from "../../shell/session";
import { useBrowserZone } from "../../test/browserZone";
import { developerSession, errorResponse, mockApi } from "../../test/mockApi";
import type { Setup, SetupList } from "../usage/holdApi";
import type { DeploymentForm, DeploymentRequest, RowRequest } from "./deploymentApi";
import { statusLines } from "./DeploymentStatus";
import SetupsPage from "./index";

type Automation = NonNullable<Setup["automation"]>;

function Gate() {
  const { status } = useSessionState().state;
  return status === "ready" ? <SetupsPage /> : status === "anonymous" ? <p>Sign in</p> : null;
}
const mount = () =>
  render(
    <SessionProvider>
      <ToastProvider>
        <MemoryRouter>
          <Gate />
        </MemoryRouter>
      </ToastProvider>
    </SessionProvider>,
  );

const NOW = Date.parse("2026-12-30T02:40:00Z"); // Dec 29, 18:40 PST
const at = (minutes: number) => new Date(NOW + minutes * 60_000).toISOString();

const base = {
  weight: 1, weight_source: "default" as const, weight_attributes: {}, labels: {}, metering: null, held_since: null, holder: null,
  deployed: false, details: {}, admin: null, cost_per_hour_tokens: { now: 2, at_peak: 6 },
};
const mine = { user_id: 2, hold_id: 93, name: "Dana Dev", balance_tokens: 142, overdrawn: false, is_you: true, release_requested_at: null };
const held = (automation?: Automation, over: Partial<Setup> = {}): Setup => ({
  ...base, id: 3, name: "lab-03", state: "held", held_since: at(-180), holder: mine, ...(automation ? { automation } : {}), ...over,
});
const free = (automation?: Automation): Setup => ({ ...base, id: 15, name: "lab-15", state: "free", ...(automation ? { automation } : {}) });
const other: Setup = {
  ...base, id: 14, name: "lab-14", state: "held", held_since: at(-20),
  holder: { ...mine, user_id: 9, hold_id: 91, name: "Bob Example", is_you: false },
};
const request = (over: Partial<RowRequest> = {}): RowRequest => ({
  id: 7, action: "deploy", phase: "scheduled", overdue: false, run_at: null, release_when_deleted: false, message: null,
  updated_at: at(-1), can_change: false, can_cancel: false, ...over,
});
const can = (deploy: boolean, undeploy = false, r: RowRequest | null = null): Automation => ({
  can_deploy: deploy, can_undeploy: undeploy, form_revision: 4, request: r,
});
const list = (...setups: Setup[]): SetupList => ({
  setups, display_label_keys: [], label_index: [], summary: { enabled: 11, deployed: 9, free: 2 }, metering_description: null,
  reported_weights_enabled: false, pricing: { multiplier: 1, peak_multiplier: 3, pressure: 0.6 },
});

const form: DeploymentForm = {
  revision: 4,
  fields: [
    { key: "channel", label: "Channel", type: "choice", required: true, choices: ["stable", "next"], default: "stable" },
    { key: "replicas", label: "Replicas", type: "choice", required: true, choices: ["1", "3"], default: "1", show_when: { field: "channel", any_of: ["next"] } },
    { key: "build", label: "Build", type: "text", required: true, presets: [{ key: "latest_passed", label: "Latest that passed checks" }] },
    { key: "access_code", label: "Access code", type: "secret", required: false },
    { key: "keep_logs", label: "Keep logs", type: "checkbox", required: false },
  ],
};
const stored = (over: Partial<DeploymentRequest> = {}): DeploymentRequest => ({
  id: 8, replaces: null, action: "deploy", phase: "due", overdue: false, run_at: null, due_at: at(0), created_at: at(0), updated_at: at(0),
  release_when_deleted: false, hold_id: 93, setup_id: 3, setup_name: "lab-03", fields: [], answers: {}, status: null, ...over,
});

const SUBMIT = "POST /api/v1/setups/3/deployment-requests";
const FORM = "GET /api/v1/deployment-form";
const routes = (over: Record<string, unknown> = {}) => ({
  "GET /api/v1/session": developerSession,
  "GET /api/v1/setups": list(held(can(true))),
  "GET /api/v1/me": { can_acquire: true, hold_count: 1, hold_limit: 2 },
  [FORM]: form,
  [SUBMIT]: stored(),
  ...over,
});
const button = (name: string | RegExp) => screen.getByRole("button", { name });
const row = async (name: string) => (await screen.findByText(name)).closest("tr")!;
const rowButtons = (tr: HTMLElement) => within(tr.querySelectorAll("td")[4]!).queryAllByRole("button").map((b) => b.textContent);
const dialog = () => screen.getByRole("dialog");
const refresh = () => act(() => void window.dispatchEvent(new Event("focus")));
const count = (calls: { method: string; url: string }[], key: string) => calls.filter((c) => `${c.method} ${c.url}` === key).length;

/** Opens Deploy on lab-03 and waits for the form. */
const openDeploy = async () => {
  await userEvent.click(await screen.findByRole("button", { name: "Deploy lab-03" }));
  await within(dialog()).findByLabelText("Channel");
  return dialog();
};
const typeBuild = async (text: string) => {
  const box = screen.getByLabelText("Build: specific value");
  await userEvent.clear(box);
  await userEvent.type(box, text);
};
const later = async (value = "2026-12-30T08:00") => {
  await userEvent.click(screen.getByRole("radio", { name: "At a set time" }));
  await userEvent.type(screen.getByLabelText(/^Date and time/), value);
};

useBrowserZone("America/Los_Angeles");
beforeEach(() => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(NOW);
});

describe("DEP-1 without the feature", () => {
  it("DEP-1 no automation field, no new action", async () => {
    const pending = { ...held(undefined, { id: 4, name: "lab-04" }), holder: { ...mine, hold_id: 94, release_requested_at: at(-5) } };
    const { calls } = mockApi(routes({ "GET /api/v1/setups": list(held(), pending, held(undefined, { id: 5, name: "lab-05", deployed: true }), other, free()) }));
    mount();
    expect(rowButtons(await row("lab-03"))).toEqual(["Transfer", "Release"]);
    expect(rowButtons(await row("lab-04"))).toEqual([]);
    expect(rowButtons(await row("lab-05"))).toEqual(["Transfer", "Release"]);
    expect(rowButtons(await row("lab-14"))).toEqual([]);
    expect(rowButtons(await row("lab-15"))).toEqual(["Acquire"]);
    // Today's badges, one cost button a row as the only way into the details, and today's widths.
    const state = async (name: string) => (await row(name)).querySelectorAll("td")[1]!;
    for (const [name, badge] of [["lab-03", "Acquired · deploying"], ["lab-04", "Acquired · deploying"], ["lab-05", "Deployed"], ["lab-14", "Acquired · deploying"], ["lab-15", "Free"]] as const) {
      expect((await state(name)).textContent).toBe(badge);
      expect((await state(name)).children).toHaveLength(1);
    }
    expect(screen.getAllByRole("columnheader").map((h) => h.style.width)).toEqual(["", "176px", "296px", "176px", "276px"]);
    expect(screen.getByText("lab-03")).toHaveStyle({ maxWidth: "32ch" });

    await userEvent.click(button("Acquire lab-15"));
    expect(within(dialog()).getAllByRole("button").map((b) => b.textContent)).toEqual(["×", "Acquire", "Cancel"]);
    expect(dialog()).not.toHaveTextContent(/utomation|deploy/);
    await userEvent.click(within(dialog()).getByRole("button", { name: "Cancel" }));
    refresh();
    await waitFor(() => expect(count(calls, "GET /api/v1/setups")).toBe(2));
    expect(new Set(calls.map((c) => `${c.method} ${c.url}`))).toEqual(new Set(["GET /api/v1/session", "GET /api/v1/setups", "GET /api/v1/me"]));
    expect(document.body).not.toHaveTextContent(/automation/i);
  });

  it("DEP-1 with the feature, someone else's hold shows nothing of a request and the page asks for the form only when it is needed", async () => {
    const { calls } = mockApi(routes({ "GET /api/v1/setups": list(held(can(true)), other) }));
    mount();
    const tr = await row("lab-14");
    expect(tr.querySelectorAll("td")[1]!.textContent).toBe("Acquired · deploying");
    expect(rowButtons(tr)).toEqual([]);
    expect(count(calls, FORM)).toBe(0);
    await openDeploy();
    expect(count(calls, FORM)).toBe(1);
  });

  it("DEP-1 the wide columns stay once they apply", async () => {
    let now = list(held(can(true)));
    mockApi(routes({ "GET /api/v1/setups": () => now }));
    mount();
    await row("lab-03");
    const widths = () => screen.getAllByRole("columnheader").map((h) => h.style.width);
    expect(widths()).toEqual(["", "224px", "264px", "176px", "320px"]);
    now = list(held());
    refresh();
    await waitFor(() => expect(screen.queryByRole("button", { name: "Deploy lab-03" })).toBeNull());
    expect(widths()).toEqual(["", "224px", "264px", "176px", "320px"]);
  });
});

describe("DEP-14 the row follows the table", () => {
  interface Case { row: string; r: RowRequest | null; lines: string[]; deploying?: boolean; activeOnly?: boolean; open?: boolean }
  const cases = (action: "deploy" | "undeploy"): Case[] => {
    const A = action === "deploy" ? "Deploy" : "Undeploy";
    const q = (over: Partial<RowRequest>) => request({ action, ...over });
    const M = "Installing, step 3 of 5.";
    return [
      { row: "R1 none", r: null, lines: [] },
      { row: "R1 cancelled by the holder", r: q({ phase: "cancelled", end_reason: "holder" }), lines: [] },
      { row: "R1 cancelled by a release", r: q({ phase: "cancelled", end_reason: "hold_releasing" }), lines: [] },
      { row: "R2 cancelled by an admin", r: q({ phase: "cancelled", end_reason: "admin" }), lines: [`${A} cancelled by an admin`] },
      { row: "R3 scheduled", r: q({ run_at: "2026-12-30T16:00:00Z" }), lines: [`${A}s Dec 30, 08:00 PST`], activeOnly: true, open: true },
      { row: "R4 starting", r: q({ phase: "due", message: M }), lines: [`${A} starting`], deploying: true, activeOnly: true, open: true },
      { row: "R4 overdue, set time", r: q({ phase: "due", overdue: true, run_at: "2026-12-30T02:00:00Z" }), lines: [`${A} overdue`, "Was due Dec 29, 18:00 PST"], deploying: true, activeOnly: true, open: true },
      { row: "R4 overdue, for now", r: q({ phase: "due", overdue: true }), lines: [`${A} overdue`], deploying: true, activeOnly: true, open: true },
      { row: "R5 in progress", r: q({ phase: "in_progress", message: M }), lines: [`${A} in progress · 1 min ago`, M], deploying: true, open: true },
      { row: "R5 in progress, no message", r: q({ phase: "in_progress" }), lines: [`${A} in progress · 1 min ago`], deploying: true, open: true },
      { row: "R6 failed", r: q({ phase: "failed", message: "No room.", updated_at: at(-120) }), lines: [`${A} failed · 2 h ago`, "No room."] },
      { row: "R7 succeeded, not confirmed", r: q({ phase: "succeeded" }), lines: [`${A}ed by automation · 1 min ago`, "Checking the setup"] },
      { row: "R7 succeeded, not confirmed, message", r: q({ phase: "succeeded", message: "Done." }), lines: [`${A}ed by automation · 1 min ago`, "Done."] },
      { row: "R8 succeeded, confirmed", r: q({ phase: "succeeded", message: "Done.", confirmed: true }), lines: [] },
      ...(action === "undeploy"
        ? [
            { row: "R3 scheduled with release", r: q({ run_at: "2026-12-30T16:00:00Z", release_when_deleted: true }), lines: ["Undeploys Dec 30, 08:00 PST", "Then releases the setup"], activeOnly: true, open: true },
            { row: "R7 with release", r: q({ phase: "succeeded", release_when_deleted: true }), lines: ["Undeployed by automation · 1 min ago", "Releases when the setup is gone"] },
            { row: "R7 with release, message", r: q({ phase: "succeeded", release_when_deleted: true, message: "Removed." }), lines: ["Undeployed by automation · 1 min ago", "Removed.", "Releases when the setup is gone"] },
          ]
        : []),
    ];
  };
  const all = (["deploy", "undeploy"] as const).flatMap((action) =>
    cases(action).flatMap((c) =>
      [false, true].flatMap((reported) => [false, true].filter((pending) => !(pending && c.activeOnly)).map((pending) => ({ ...c, action, reported, pending }))),
    ),
  );

  it.each(all)("DEP-14 the row follows the table: $action, $row, reported $reported, pending release $pending", async (c) => {
    // The API offers Deploy or Undeploy on an active hold with no open request; the page only follows it.
    const offers = !c.open && !c.pending;
    const setup = held(can(offers && !c.reported, offers && c.reported, c.r), {
      deployed: c.reported,
      holder: { ...mine, release_requested_at: c.pending ? at(-5) : null },
    });
    mockApi(routes({ "GET /api/v1/setups": list(setup) }));
    mount();
    const tr = await row("lab-03");
    const cell = tr.querySelectorAll("td")[1]!;
    const lines = Array.from(cell.querySelectorAll("button > [aria-hidden] > span")).map((s) => s.textContent);
    expect(lines).toEqual(c.lines);
    const badge = c.reported ? "Deployed" : c.action === "deploy" && c.deploying ? "Acquired · deploying" : "Acquired";
    expect(cell.firstElementChild!.textContent).toBe(badge);
    expect(cell.children).toHaveLength(c.lines.length > 0 ? 2 : 1); // nothing else under the badge
    if (c.pending) {
      expect(rowButtons(tr)).toEqual([]);
      expect(tr).toHaveTextContent("Releasing");
    } else {
      expect(rowButtons(tr)).toEqual([...(offers ? [c.reported ? "Undeploy" : "Deploy"] : []), "Transfer", "Release"]);
    }
  });

  it.each([
    { name: "no request", r: null },
    { name: "a success no poll has confirmed", r: request({ phase: "succeeded" }) },
  ])("DEP-14 Deploy follows the server's can_deploy, not the page's own state: $name", async ({ r }) => {
    mockApi(routes({ "GET /api/v1/setups": list(held(can(false, false, r))) })); // not deployed, no open request
    mount();
    expect(rowButtons(await row("lab-03"))).toEqual(["Transfer", "Release"]);
  });

  it("DEP-14 a success shows nothing only once it is confirmed, whatever the setup reads", () => {
    expect(statusLines(request({ phase: "succeeded" }))).toHaveLength(2);
    expect(statusLines(request({ phase: "succeeded", confirmed: true }))).toEqual([]);
  });

  it("DEP-14 the status text opens the details", async () => {
    const long = "Build 12 could not be downloaded, and the build store has no other copy of it";
    mockApi(routes({ "GET /api/v1/setups": list(held(can(true, false, request({ phase: "failed", message: long })))) }));
    mount();
    const status = await screen.findByRole("button", { name: `Deploy failed, updated 1 min ago. ${long}. Deployment details for lab-03` });
    expect(within(status).getByTitle(long)).toHaveTextContent(long);
    await userEvent.click(status);
    expect(await screen.findByRole("dialog", { name: "Details: lab-03" })).toBeInTheDocument();
    await userEvent.keyboard("{Escape}");
    expect(status).toHaveFocus();
  });

  it("DEP-14 a refresh announces a change of phase of the viewer's own request, and nothing else", async () => {
    let r = request({ phase: "due" });
    mockApi(routes({ "GET /api/v1/setups": () => list(held(can(false, false, r)), other) }));
    mount();
    await screen.findByRole("button", { name: /^Deploy starting\./ });
    const live = () => screen.getAllByRole("status").map((s) => s.textContent).join("");
    expect(live()).toBe("");
    r = request({ phase: "in_progress", message: "Step 1." });
    refresh();
    await waitFor(() => expect(live()).toBe("lab-03: deploy in progress."));
    r = request({ phase: "in_progress", message: "Step 2.", updated_at: at(0) });
    refresh();
    await screen.findByRole("button", { name: /Step 2/ });
    expect(live()).toBe("lab-03: deploy in progress.");
    r = request({ phase: "failed" });
    refresh();
    await waitFor(() => expect(live()).toBe("lab-03: deploy failed."));
  });

  it("a held setup with an offered transfer keeps Deploy, and the dialog says what accepting does", async () => {
    mockApi(routes({ "GET /api/v1/setups": list(held(can(true), { holder: { ...mine, transfer_to: "Bob Example", offer_version: 1 } })) }));
    mount();
    expect(rowButtons(await row("lab-03"))).toEqual(["Deploy", "Transfer pending", "Release"]);
    expect(await openDeploy()).toHaveTextContent("You have offered lab-03 to Bob Example. If the transfer is accepted, this request is cancelled.");
  });
});

describe("DEP-6, DEP-9 the Deploy dialog", () => {
  it("DEP-6 sends the answers, the hold and the form's revision for now; the row then says starting and has the focus", async () => {
    let now = list(held(can(true)));
    const { calls } = mockApi(
      routes({
        "GET /api/v1/setups": () => now,
        [SUBMIT]: () => {
          now = list(held(can(false, false, request({ id: 8, phase: "due" }))));
          return stored();
        },
      }),
    );
    mount();
    const d = await openDeploy();
    expect(d).toHaveAccessibleName("Deploy lab-03");
    expect(within(d).getByLabelText("Channel")).toHaveFocus();
    await userEvent.selectOptions(within(d).getByLabelText("Channel"), "next");
    await userEvent.selectOptions(within(d).getByLabelText("Replicas"), "3");
    await userEvent.click(within(d).getByRole("radio", { name: "Latest that passed checks" }));
    await userEvent.click(button("Deploy now"));
    expect(await screen.findByText("Deployment requested for lab-03.")).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(calls.find((c) => c.method === "POST")!.body).toEqual({
      action: "deploy", hold_id: 93, form_revision: 4, run_at: null,
      answers: { channel: { choice: "next" }, replicas: { choice: "3" }, build: { preset: "latest_passed" }, keep_logs: { checked: false } },
    });
    await waitFor(() => expect(button(/^Deploy starting\./)).toHaveFocus());
    expect(screen.queryByRole("button", { name: "Deploy lab-03" })).toBeNull();
  });

  it("DEP-9 zone is named and the button says which", async () => {
    const { calls } = mockApi(routes({ [SUBMIT]: stored({ phase: "scheduled", run_at: "2026-12-30T16:00:00Z" }) }));
    mount();
    await openDeploy();
    await userEvent.click(screen.getByRole("radio", { name: "Latest that passed checks" }));
    expect(button("Deploy now")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("radio", { name: "At a set time" }));
    expect(screen.queryByRole("button", { name: "Deploy now" })).toBeNull();
    const input = screen.getByLabelText("Date and time (PST)");
    // Nothing entered, then a past time: refused at the field, and nothing is sent.
    await userEvent.click(button("Schedule deployment"));
    expect(input).toHaveAccessibleDescription("Choose a date and time.");
    expect(input).toHaveFocus();
    await userEvent.type(input, "2026-12-29T08:00");
    await userEvent.click(button("Schedule deployment"));
    expect(input).toHaveAccessibleDescription("Choose a time in the future.");
    expect(calls.some((c) => c.method === "POST")).toBe(false);
    await userEvent.clear(input);
    await userEvent.type(input, "2026-12-30T08:00");
    expect(input).toHaveAccessibleDescription("Dec 30, 08:00 PST, in 13 h 20 m");
    await userEvent.click(button("Schedule deployment"));
    expect(await screen.findByText("Deployment of lab-03 scheduled for Dec 30, 08:00 PST.")).toBeInTheDocument();
    expect(calls.find((c) => c.method === "POST")!.body).toMatchObject({ run_at: "2026-12-30T16:00:00.000Z" });
  });

  it("DEP-9 the server's refusal of the time is at the time", async () => {
    mockApi(routes({ [SUBMIT]: errorResponse(400, "validation", "Choose a time in the future.", "run_at") }));
    mount();
    await openDeploy();
    await typeBuild("12");
    await later();
    await userEvent.click(button("Schedule deployment"));
    const input = screen.getByLabelText(/^Date and time/);
    await waitFor(() => expect(input).toHaveAccessibleDescription(/^Choose a time in the future\./));
    expect(input).toHaveFocus();
  });

  it("checks in the browser first: the first field takes the focus, and the banner counts the time too", async () => {
    const { calls } = mockApi(routes());
    mount();
    await openDeploy();
    await userEvent.click(button("Deploy now"));
    expect(screen.getByLabelText("Build: specific value")).toHaveFocus();
    expect(screen.getByText("Enter a value.")).toBeInTheDocument();
    expect(screen.queryByRole("alert")).toBeNull();
    await userEvent.click(screen.getByRole("radio", { name: "At a set time" }));
    await userEvent.click(button("Schedule deployment"));
    expect(screen.getByRole("alert")).toHaveTextContent("2 fields need an answer. The first is Build.");
    expect(calls.some((c) => c.method === "POST")).toBe(false);
  });

  it("while sending nothing can be pressed or closed, and the button keeps the focus", async () => {
    let answer: () => void = () => {};
    const { calls, fetchMock } = mockApi(routes());
    const gate = new Promise<void>((r) => (answer = r));
    vi.stubGlobal("fetch", async (url: string, init?: RequestInit) => {
      const response = await fetchMock(url, init);
      if (init?.method === "POST") await gate;
      return response;
    });
    mount();
    const d = await openDeploy();
    await typeBuild("12");
    await userEvent.click(button("Deploy now"));
    const sending = button("Sending…");
    expect(sending).toHaveFocus();
    expect(sending).toHaveAttribute("aria-disabled", "true");
    expect(d).toHaveTextContent("Automation is checking your request. This can take up to 30 seconds.");
    expect(button("Cancel")).toBeDisabled();
    expect(within(d).getByLabelText("Channel")).toBeDisabled();
    await userEvent.click(sending);
    await userEvent.keyboard("{Escape}");
    expect(dialog()).toBeInTheDocument();
    expect(calls.filter((c) => c.method === "POST")).toHaveLength(1);
    await act(async () => answer());
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it("the form cannot be loaded: the message and Retry", async () => {
    let fail = true;
    mockApi(routes({ [FORM]: () => (fail ? errorResponse(500, "internal", "Something went wrong.") : form) }));
    mount();
    await userEvent.click(await screen.findByRole("button", { name: "Deploy lab-03" }));
    expect(await within(dialog()).findByRole("alert")).toHaveTextContent("Something went wrong.");
    expect(button("Deploy now")).toBeDisabled();
    fail = false;
    await userEvent.click(button("Retry"));
    expect(await screen.findByLabelText("Channel")).toHaveFocus();
  });

  it("a refresh changes nothing in an open dialog, also when the hold is gone from the list", async () => {
    let now = list(held(can(true)));
    mockApi(routes({ "GET /api/v1/setups": () => now }));
    mount();
    await openDeploy();
    await typeBuild("12");
    now = list(other);
    refresh();
    await waitFor(() => expect(screen.queryByText("lab-03")).toBeNull());
    expect(screen.getByLabelText("Build: specific value")).toHaveValue("12");
  });
});

describe("DEP-5 secrets", () => {
  const CODE = "zq-invented-9174";

  it("DEP-5 secret is masked and blank means the default", async () => {
    const { calls } = mockApi(routes({ [SUBMIT]: errorResponse(409, "automation_unavailable", "Automation is unavailable.") }));
    mount();
    await openDeploy();
    const box = screen.getByLabelText("Access code");
    expect(box).toHaveAttribute("type", "password");
    expect(box).not.toHaveAttribute("aria-required");
    expect(box).toHaveAccessibleDescription("Blank uses automation's default. Hourglass does not keep what you type.");
    await typeBuild("12");
    await userEvent.click(button("Deploy now")); // blank is accepted and left out
    await screen.findByRole("alert");
    expect((calls.find((c) => c.method === "POST")!.body as { answers: object }).answers).not.toHaveProperty("access_code");
    await userEvent.type(box, CODE);
    await userEvent.click(button("Show Access code"));
    expect(box).toHaveAttribute("type", "text");
    await userEvent.click(button("Deploy now"));
    await waitFor(() => expect(calls.filter((c) => c.method === "POST")).toHaveLength(2));
    await screen.findByRole("button", { name: "Deploy now" });
    expect(calls.filter((c) => c.method === "POST")[1]!.body).toMatchObject({ answers: { access_code: { secret: CODE } } });
    expect(box).toHaveAttribute("type", "password"); // masked again once sent, and kept for the next try
    expect(box).toHaveValue(CODE);
  });

  it("DEP-5 a secret is never kept after the dialog closes, nor in a URL, a log line, storage or an error text", async () => {
    const logs = (["log", "info", "warn", "error", "debug"] as const).map((m) => vi.spyOn(console, m));
    // Every write to storage, so that a later one cannot hide an earlier one. (Some Node versions give jsdom no storage.)
    const written: string[] = [];
    const recorder = { getItem: () => null, setItem: (key: string, value: string) => void written.push(key, value), removeItem: () => {}, clear: () => {} };
    vi.stubGlobal("localStorage", recorder);
    vi.stubGlobal("sessionStorage", recorder);
    const { calls } = mockApi(routes({ [SUBMIT]: errorResponse(500, "internal", "Something went wrong.") }));
    mount();
    await openDeploy();
    await typeBuild("12");
    await userEvent.type(screen.getByLabelText("Access code"), CODE);
    await userEvent.click(button("Deploy now"));
    expect(await screen.findByRole("alert")).toHaveTextContent(/^Something went wrong\.$/);
    expect(document.body.textContent).not.toContain(CODE);
    await userEvent.click(button("Cancel"));
    await openDeploy();
    expect(screen.getByLabelText("Access code")).toHaveValue("");
    expect(calls.every((c) => !c.url.includes(CODE))).toBe(true);
    expect(window.location.href).not.toContain(CODE);
    expect(written.join("\n")).not.toContain(CODE);
    expect(JSON.stringify(logs.flatMap((l) => l.mock.calls.map(String)))).not.toContain(CODE);
    logs.forEach((l) => l.mockRestore());
  });

  it("DEP-5 after a failed deploy the form opens with the earlier answers, and asks for the secret again", async () => {
    const before = stored({
      id: 7, phase: "failed",
      fields: form.fields.map(({ key, label, type }) => ({ key, label, type })),
      answers: { channel: { choice: "next" }, replicas: { choice: "9" }, build: { text: "12" }, access_code: { secret_given: true }, keep_logs: { checked: true } },
    });
    const failed = held(can(true, false, request({ phase: "failed" })));
    const { calls } = mockApi(routes({ "GET /api/v1/setups": list(failed), "GET /api/v1/deployment-requests/7": before }));
    mount();
    const d = await openDeploy();
    expect(d).toHaveTextContent("Type your secret answers again. Hourglass did not keep them, and a blank one now means automation's default.");
    expect(within(d).getByLabelText("Channel")).toHaveValue("next");
    expect(within(d).getByLabelText("Replicas")).toHaveValue("1"); // 9 no longer fits: its default
    expect(within(d).getByLabelText("Build: specific value")).toHaveValue("12");
    expect(within(d).getByLabelText("Keep logs")).toBeChecked();
    expect(within(d).getByLabelText("Access code")).toHaveValue("");
    expect(within(d).getByLabelText("Access code")).toHaveAccessibleDescription(
      "You gave one before. Type it again, or leave it blank for automation's default.",
    );
    expect(screen.getByRole("radio", { name: "Now" })).toBeChecked();
    expect(count(calls, "GET /api/v1/deployment-requests/7")).toBe(1);
  });

  it("the earlier answers cannot be loaded: the form opens as new and says so; after a failed undeploy they are not asked for", async () => {
    let r = request({ phase: "cancelled", end_reason: "holder" });
    const { calls } = mockApi(routes({ "GET /api/v1/setups": () => list(held(can(true, false, r))) }));
    const { unmount } = mount();
    expect(await openDeploy()).toHaveTextContent("Your earlier answers could not be loaded.");
    expect(screen.getByLabelText("Channel")).toHaveValue("stable");
    unmount();
    r = request({ action: "undeploy", phase: "failed" });
    mount();
    expect(await openDeploy()).not.toHaveTextContent("Your earlier answers");
    expect(count(calls, "GET /api/v1/deployment-requests/7")).toBe(1);
  });
});

describe("DEP-10 every outcome of a submit", () => {
  /** Fills in the form, a secret included, and sends it to a receiver that answers `refusal`. */
  const submit = async (refusal: Response | (() => Response), more: { later?: boolean; next?: boolean } = {}) => {
    const mock = mockApi(routes({ [SUBMIT]: refusal }));
    mount();
    await openDeploy();
    if (more.next) await userEvent.selectOptions(screen.getByLabelText("Channel"), "next");
    await typeBuild("12");
    await userEvent.type(screen.getByLabelText("Access code"), "invented");
    if (more.later) await later();
    const lists = count(mock.calls, "GET /api/v1/setups");
    await userEvent.click(button(more.later ? "Schedule deployment" : "Deploy now"));
    await waitFor(() => expect(count(mock.calls, "GET /api/v1/setups")).toBe(lists + 1)); // the list behind reloads
    return mock;
  };
  const kept = () => {
    expect(screen.getByLabelText("Build: specific value")).toHaveValue("12");
    expect(screen.getByLabelText("Access code")).toHaveValue("invented");
  };

  it("DEP-10 field messages at their fields, answers kept", async () => {
    const text = "Build 12 has not passed checks.";
    await submit(errorResponse(409, "deployment_refused", text, undefined, { fields: { build: text, replicas: "Use 3." } }), { later: true, next: true });
    const replicas = await screen.findByLabelText("Replicas");
    await waitFor(() => expect(replicas).toHaveFocus());
    expect(replicas).toHaveAccessibleDescription("Use 3.");
    expect(screen.getByLabelText("Build: specific value")).toHaveAccessibleDescription(text);
    // The general message repeats a field's: it is not said twice.
    expect(screen.getByRole("alert")).toHaveTextContent(
      /^Automation did not accept this request\. Nothing was scheduled\. See Replicas and Build below\.$/,
    );
    kept();
  });

  it("DEP-10 a general message is shown as automation's, and a message for a hidden field goes to the banner with its label", async () => {
    await submit(errorResponse(409, "deployment_refused", "No room today.", undefined, { fields: { replicas: "Use 3." } }));
    const alert = await screen.findByRole("alert");
    expect(Array.from(alert.querySelectorAll("p")).map((p) => p.textContent)).toEqual([
      "Automation did not accept this request. Nothing was started.",
      "Automation: No room today.",
      "Replicas: Use 3.",
    ]);
    await waitFor(() => expect(alert.parentElement).toHaveFocus());
    kept();
  });

  it.each([
    ["the API's default sentence is not repeated", 409, "deployment_refused", "Automation did not accept this request.", "Automation did not accept this request. Nothing was started."],
    ["unavailable", 409, "automation_unavailable", "Automation is unavailable.", "Automation is unavailable. Nothing was started. Try again later, or deploy lab-03 yourself."],
    ["any other error", 500, "internal", "Something went wrong.", "Something went wrong."],
  ])("DEP-10 %s: the banner, answers kept", async (_name, status, code, message, banner) => {
    await submit(errorResponse(status, code, message));
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toBe(banner);
    await waitFor(() => expect(alert.parentElement).toHaveFocus());
    kept();
  });

  it("DEP-10 refused by the server's own check: the message at its field", async () => {
    await submit(errorResponse(400, "validation", "Build: Enter a value.", "answers.build", { fields: { build: "Enter a value." } }));
    await waitFor(() => expect(screen.getByLabelText("Build: specific value")).toHaveAccessibleDescription("Enter a value."));
    expect(screen.queryByRole("alert")).toBeNull();
    kept();
  });

  it("DEP-10 the network is lost: the banner does not claim that nothing happened", async () => {
    await submit(() => {
      throw new TypeError("network");
    });
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Cannot reach the server. Your request may have been sent. You can send it again: if it was, you are told.",
    );
    kept();
  });

  it("DEP-10 the form changed meanwhile: it is loaded again, answers that fit are kept, and the next submit names the new revision", async () => {
    let saved = form;
    const { calls } = mockApi(
      routes({
        [FORM]: () => saved,
        [SUBMIT]: ({ body }: { body: { form_revision: number } }) =>
          body.form_revision === 5 ? stored() : errorResponse(409, "form_changed", "The form has changed. Check your answers."),
      }),
    );
    mount();
    await openDeploy();
    await userEvent.selectOptions(screen.getByLabelText("Channel"), "next");
    await typeBuild("12");
    await userEvent.type(screen.getByLabelText("Access code"), "invented");
    await userEvent.click(button("Show Access code"));
    saved = { revision: 5, fields: form.fields.map((f) => (f.key === "channel" ? { ...f, choices: ["stable", "beta"] } : f.key === "keep_logs" ? { ...f, label: "Keep the logs" } : f)) };
    await userEvent.click(button("Deploy now"));
    const warning = "The form has changed. Check your answers, then send the request again.";
    expect(await screen.findByText(warning)).toBeInTheDocument();
    expect(screen.getByLabelText("Channel")).toHaveValue("stable"); // "next" is gone
    expect(screen.getByLabelText("Keep the logs")).toBeInTheDocument();
    kept();
    expect(screen.getByLabelText("Access code")).toHaveAttribute("type", "password");
    await userEvent.click(await screen.findByRole("button", { name: "Deploy now" }));
    expect(await screen.findByText("Deployment requested for lab-03.")).toBeInTheDocument();
    expect(calls.filter((c) => c.method === "POST").map((c) => (c.body as { form_revision: number }).form_revision)).toEqual([4, 5]);
  });

  it.each([
    ["hold_ended", 409, "x", "Your hold on lab-03 has ended. Nothing was requested."],
    ["setup_not_held", 409, "x", "lab-03 is free now. Acquire it first."],
    ["not_holder", 403, "x", "You no longer hold lab-03. Nothing was requested."],
    ["request_open", 409, "x", "lab-03 already has an open request. Its status is on the Setups page."],
    ["conflict", 409, "lab-03 is being released.", "lab-03 is being released. Nothing was requested."],
    ["not_configured", 409, "x", "Automated deployment is not turned on. Nothing was requested."],
  ])("DEP-6 %s: one sentence takes the place of the form", async (code, status, message, sentence) => {
    await submit(errorResponse(status, code, message));
    expect(await screen.findByRole("alert")).toHaveTextContent(new RegExp(`^${sentence.replace(/\./g, "\\.")}$`));
    expect(within(dialog()).getAllByRole("button").map((b) => b.textContent)).toEqual(["×", "Close"]);
    expect(within(dialog()).getByText("Close")).toHaveFocus();
    expect(screen.queryByLabelText("Channel")).toBeNull();
    expect(dialog()).toHaveAccessibleName("Deploy lab-03");
  });

  it("DEP-10 the session ended: a toast over the sign-in page says the request was not sent", async () => {
    mockApi(routes({ [SUBMIT]: errorResponse(401, "unauthenticated", "Sign in.") }));
    mount();
    await openDeploy();
    await typeBuild("12");
    await userEvent.click(button("Deploy now"));
    expect(await screen.findByText("Sign in")).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByText("Your session ended. The request for lab-03 was not sent. Sign in and fill in the form again.")).toBeInTheDocument();
  });
});

describe("DEP-8 Acquire and deploy", () => {
  const ACQUIRE = "POST /api/v1/setups/15/acquire";
  const CHAIN = "POST /api/v1/setups/15/deployment-requests";
  const taken = held(can(true), { id: 15, name: "lab-15", holder: { ...mine, hold_id: 95 } });
  const chain = (over: Record<string, unknown> = {}) => {
    let now = list(free({ can_acquire_and_deploy: true }));
    return mockApi(
      routes({
        "GET /api/v1/setups": () => now,
        [ACQUIRE]: () => {
          now = list(taken);
          return { id: 95, setup_id: 15, setup_name: "lab-15", active: true };
        },
        [CHAIN]: () => stored({ setup_id: 15, setup_name: "lab-15", hold_id: 95 }),
        ...over,
      }),
    );
  };
  const start = async () => {
    await userEvent.click(await screen.findByRole("button", { name: "Acquire lab-15" }));
    expect(button("Cancel")).toHaveFocus();
    await userEvent.click(button("Acquire and deploy"));
  };
  const HOLD = "You now hold lab-15. If you close this form you keep it, and can deploy it later.";

  it("DEP-8 acquire and deploy acquires first, then shows the form", async () => {
    const { calls } = chain();
    mount();
    await start();
    const channel = await screen.findByLabelText("Channel");
    expect(dialog()).toHaveAccessibleName("Deploy lab-15");
    expect(dialog()).toHaveTextContent(HOLD);
    expect(channel).toHaveFocus();
    expect(screen.queryByText("Acquired lab-15.")).toBeNull(); // the banner says it
    const order = calls.map((c) => `${c.method} ${c.url}`);
    expect(order.indexOf(ACQUIRE)).toBeLessThan(order.indexOf(FORM));
    await typeBuild("12");
    await userEvent.click(button("Deploy now"));
    expect(await screen.findByText("Deployment requested for lab-15.")).toBeInTheDocument();
    expect(calls.find((c) => c.url.endsWith("/deployment-requests"))!.body).toMatchObject({ action: "deploy", hold_id: 95 });
    expect(screen.queryByText(/No deployment was requested/)).toBeNull();
  });

  it("DEP-8 the dialog offers it only where the API does, and Acquire alone does what it did", async () => {
    const { calls } = chain();
    mount();
    await userEvent.click(await screen.findByRole("button", { name: "Acquire lab-15" }));
    expect(dialog()).toHaveTextContent(
      "Automation can deploy lab-15 for you, now or at a set time. Acquire and deploy opens the form next. You can also ask later.",
    );
    await userEvent.click(within(dialog()).getByRole("button", { name: "Acquire" }));
    expect(await screen.findByText("Acquired lab-15.")).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(count(calls, FORM)).toBe(0);
  });

  it("DEP-8 a failed acquire never shows the form", async () => {
    const { calls } = chain({ [ACQUIRE]: errorResponse(409, "hook_veto", "The rack is being moved.") });
    mount();
    await start();
    expect(await screen.findByRole("alert")).toHaveTextContent("The rack is being moved.");
    expect(dialog()).toHaveAccessibleName("Acquire lab-15?");
    expect(count(calls, FORM)).toBe(0);
  });

  it.each(["Cancel", "Close"])("DEP-8 closing the form leaves the hold (%s)", async (how) => {
    const { calls } = chain();
    mount();
    await start();
    await screen.findByLabelText("Channel");
    await userEvent.click(button(how));
    expect(await screen.findByText("You still hold lab-15. No deployment was requested.")).toBeInTheDocument();
    expect(calls.filter((c) => c.method === "POST").map((c) => c.url)).toEqual(["/api/v1/setups/15/acquire"]);
    const tr = await row("lab-15");
    expect(tr).toHaveTextContent("You");
    expect(tr.querySelectorAll("td")[1]!.textContent).toBe("Acquired");
    expect(rowButtons(tr)).toEqual(["Deploy", "Transfer", "Release"]);
    await waitFor(() => expect(button("Deploy lab-15")).toHaveFocus());
  });

  it("DEP-8 a refusal and an unavailable automation say that the setup is still held", async () => {
    let answer = errorResponse(409, "deployment_refused", "No.", undefined, { fields: { build: "No." } });
    chain({ [CHAIN]: () => answer });
    mount();
    await start();
    await screen.findByLabelText("Channel");
    await typeBuild("12");
    await userEvent.click(button("Deploy now"));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Automation did not accept this request. Nothing was started, and you still hold lab-15. See Build below.",
    );
    expect(dialog()).not.toHaveTextContent(HOLD);
    answer = errorResponse(409, "automation_unavailable", "Automation is unavailable.");
    await later();
    await userEvent.click(button("Schedule deployment"));
    await waitFor(() =>
      expect(screen.getByRole("alert").textContent).toBe(
        "Automation is unavailable. Nothing was scheduled, and you still hold lab-15. Try again later, or deploy it yourself.",
      ),
    );
  });

  it.each([
    ["the form cannot be loaded", errorResponse(500, "internal", "Something went wrong."), "Something went wrong. You still hold lab-15."],
    ["the feature was just turned off", errorResponse(409, "not_configured", "x"), "Automated deployment is not turned on. Nothing was requested. You still hold lab-15."],
  ])("DEP-8 %s: it says that the setup is still held", async (_name, answer, text) => {
    chain({ [FORM]: answer });
    mount();
    await start();
    expect((await screen.findByRole("alert")).textContent).toBe(text);
  });

  it("DEP-8 after a lost answer, closing does not claim that nothing was requested", async () => {
    chain({ [CHAIN]: () => { throw new TypeError("network"); } });
    mount();
    await start();
    await screen.findByLabelText("Channel");
    await typeBuild("12");
    await userEvent.click(button("Deploy now"));
    await screen.findByRole("alert");
    await userEvent.click(await screen.findByRole("button", { name: "Cancel" }));
    expect(screen.queryByText(/No deployment was requested/)).toBeNull();
  });
});
