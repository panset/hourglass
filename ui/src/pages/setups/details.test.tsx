// SPDX-License-Identifier: MIT
// The holder follows, changes and cancels a request in the details, and asks for an undeploy.
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useBrowserZone } from "../../test/browserZone";
import { errorResponse, mockApi } from "../../test/mockApi";
import type { DeploymentRequest, RowRequest } from "./deploymentApi";
import SetupsPage from "./index";
import { at, button, can, CANCEL, count, dialog, EIGHT, held, holdBack, list, mine, mountPage, NOW, READ, request, routes, SETUPS, stored, SUBMIT } from "./requestFixtures";

const mount = () => mountPage(<SetupsPage />);
const refresh = () => act(() => void window.dispatchEvent(new Event("focus")));

/** The label and value pairs of the Deployment section, answers included, as "label: value". */
const section = () => {
  const heading = within(dialog()).getByRole("heading", { name: "Deployment" });
  const out: string[] = [];
  for (let el = heading.nextElementSibling; el && el.tagName !== "H3"; el = el.nextElementSibling)
    if (el.tagName === "DL") for (const dt of el.querySelectorAll("dt")) out.push(`${dt.textContent}: ${dt.nextElementSibling!.textContent}`);
    else out.push(el.textContent!);
  return out;
};
const footer = () => within(dialog()).getAllByRole("button").map((b) => b.textContent).filter((t) => t !== "×");
const openStatus = async () => {
  await userEvent.click(await screen.findByRole("button", { name: /Deployment details for lab-03$/ }));
  return dialog();
};
const openCost = async () => {
  await userEvent.click(await screen.findByRole("button", { name: /Price details for lab-03$/ }));
  return dialog();
};
const scheduled = request({ run_at: EIGHT, can_change: true, can_cancel: true });
const undeployAt8 = request({ action: "undeploy", run_at: EIGHT, can_change: true, can_cancel: true, release_when_deleted: true });
const undeploying = (over: Partial<DeploymentRequest> = {}) => stored({ action: "undeploy", fields: [], answers: {}, ...over });

useBrowserZone("America/Los_Angeles");
beforeEach(() => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(NOW);
});

const REQUESTED = "Requested: Dec 29, 18:40 PST";
const ANSWERS = ["Answers", "Channel: next", "Build: Latest that passed checks", "Access code: Given", "Keep logs: Yes"];

describe("DEP-14, DEP-15 the Deployment section", () => {
  interface Case { name: string; r: RowRequest; full?: Partial<DeploymentRequest>; deployed?: boolean; can?: boolean; lines: string[]; footer: string[] }
  const due = { phase: "due", run_at: at(-20) } as const;
  const deploys: Case[] = [
    { name: "scheduled", r: scheduled, lines: ["Request: Deploy", "Status: Scheduled", "Starts: Dec 30, 08:00 PST, in 13 h 20 m", REQUESTED, ...ANSWERS], footer: ["Change", "Cancel deployment", "Close"] },
    { name: "scheduled, no longer changeable", r: request({ run_at: EIGHT, can_cancel: true }), lines: ["Request: Deploy", "Status: Scheduled", "Starts: Dec 30, 08:00 PST, in 13 h 20 m", REQUESTED, ...ANSWERS, "This request can no longer be changed. It still runs at its time."], footer: ["Cancel deployment", "Close"] },
    { name: "starting", r: request(due), lines: ["Request: Deploy", "Status: Starting", "Was due: Dec 29, 18:20 PST", REQUESTED, ...ANSWERS, "If automation does not start this within 10 minutes, it turns to Overdue and you can cancel it."], footer: ["Close"] },
    { name: "starting, for now", r: request({ phase: "due" }), full: { due_at: at(0) }, lines: ["Request: Deploy", "Status: Starting", REQUESTED, ...ANSWERS, "If automation does not start this within 10 minutes, it turns to Overdue and you can cancel it."], footer: ["Close"] },
    { name: "overdue", r: request({ ...due, overdue: true, can_cancel: true }), lines: ["Request: Deploy", "Status: Overdue", "Was due: Dec 29, 18:20 PST", REQUESTED, ...ANSWERS, "Automation has not started this. You can cancel it and ask again, or tell your admin."], footer: ["Cancel deployment", "Close"] },
    { name: "in progress", r: request({ phase: "in_progress", message: "Installing, step 3 of 5." }), lines: ["Request: Deploy", "Status: In progress", "From automation: Installing, step 3 of 5.updated 1 min ago", REQUESTED, ...ANSWERS, "A request that automation has started cannot be cancelled. If it has stopped, ask an admin to close it."], footer: ["Close"] },
    { name: "succeeded, confirmed", r: request({ phase: "succeeded", confirmed: true }), deployed: true, lines: ["Request: Deploy", "Status: Succeeded", "From automation: Dec 29, 18:39 PST", REQUESTED, ...ANSWERS], footer: ["Close"] },
    { name: "failed", r: request({ phase: "failed", message: "No room." }), can: true, lines: ["Request: Deploy", "Status: Failed", "From automation: No room.Dec 29, 18:39 PST", REQUESTED, ...ANSWERS, "You still hold lab-03. Deploy again, or release it on the Setups page."], footer: ["Deploy again", "Close"] },
    { name: "failed, deployed by hand since", r: request({ phase: "failed", message: "No room." }), can: true, deployed: true, lines: ["Request: Deploy", "Status: Failed", "From automation: No room.Dec 29, 18:39 PST", REQUESTED, ...ANSWERS], footer: ["Close"] },
    { name: "cancelled by the holder", r: request({ phase: "cancelled", end_reason: "holder" }), can: true, lines: ["Request: Deploy", "Status: Cancelled", "Cancelled: By you", REQUESTED, ...ANSWERS], footer: ["Close"] },
    { name: "cancelled by a release", r: request({ phase: "cancelled", end_reason: "hold_releasing" }), lines: ["Request: Deploy", "Status: Cancelled", "Cancelled: Because you asked to release the setup", REQUESTED, ...ANSWERS], footer: ["Close"] },
  ];
  const u = (over: Partial<RowRequest>) => request({ action: "undeploy", ...over });
  const KEEP = "After it is deleted: Keep holding lab-03";
  const undeploys: Case[] = [
    { name: "undeploy scheduled, with release", r: undeployAt8, deployed: true, lines: ["Request: Undeploy", "Status: Scheduled", "Starts: Dec 30, 08:00 PST, in 13 h 20 m", REQUESTED, "After it is deleted: Release lab-03"], footer: ["Change", "Cancel undeploy", "Close"] },
    { name: "undeploy overdue", r: u({ ...due, overdue: true, can_cancel: true }), deployed: true, lines: ["Request: Undeploy", "Status: Overdue", "Was due: Dec 29, 18:20 PST", REQUESTED, KEEP, "Automation has not started this. You can cancel it and ask again, or tell your admin."], footer: ["Cancel undeploy", "Close"] },
    { name: "undeploy failed", r: u({ phase: "failed", message: "Locked." }), deployed: true, can: true, lines: ["Request: Undeploy", "Status: Failed", "From automation: Locked.Dec 29, 18:39 PST", REQUESTED, KEEP, "Nothing was released. You still hold lab-03."], footer: ["Undeploy again", "Close"] },
    { name: "undeploy succeeded with release, not confirmed", r: u({ phase: "succeeded", release_when_deleted: true }), deployed: true, lines: ["Request: Undeploy", "Status: Succeeded", "From automation: Dec 29, 18:39 PST", REQUESTED, "After it is deleted: Release lab-03", "lab-03 is released when it is no longer reported deployed."], footer: ["Close"] },
    { name: "undeploy succeeded without release", r: u({ phase: "succeeded" }), deployed: true, lines: ["Request: Undeploy", "Status: Succeeded", "From automation: Dec 29, 18:39 PST", REQUESTED, KEEP], footer: ["Close"] },
  ];
  it.each([...deploys, ...undeploys])("DEP-14 the details in every phase: $name", async (c) => {
    const setup = held(can(!!c.can && !c.deployed, !!c.can && !!c.deployed, c.r), { deployed: !!c.deployed });
    const full = c.r.action === "deploy" ? stored(c.full) : undeploying();
    mockApi(routes({ [SETUPS]: list(setup), [READ]: full }));
    mount();
    await openCost();
    await waitFor(() => expect(section()).toContain(REQUESTED));
    expect(section()).toEqual(c.lines);
    expect(footer()).toEqual(c.footer);
    expect(within(dialog()).getAllByRole("heading", { level: 3 }).map((h) => h.textContent)).toEqual(["Price", "Deployment", "Holder", "Labels", "Raw details"]);
    // The status is heard when it changes.
    expect(within(dialog()).getAllByRole("status").map((s) => s.textContent)).toContain(c.lines[1]!.replace("Status: ", ""));
  });

  it("DEP-14 no request, or someone else's hold: no Deployment section, and nothing is read", async () => {
    const { calls } = mockApi(routes({ [SETUPS]: list(held(can(true))) }));
    mount();
    await openCost();
    expect(within(dialog()).queryByRole("heading", { name: "Deployment" })).toBeNull();
    expect(footer()).toEqual(["Close"]);
    expect(count(calls, READ)).toBe(0);
  });

  it("DEP-14 the focus is on Deployment from the status text and on Price from the cost", async () => {
    mockApi(routes({ [SETUPS]: list(held(can(false, false, scheduled))) }));
    mount();
    await openStatus();
    expect(within(dialog()).getByRole("heading", { name: "Deployment" })).toHaveFocus();
    await userEvent.keyboard("{Escape}");
    expect(button(/Deployment details for lab-03$/)).toHaveFocus();
    await openCost();
    expect(within(dialog()).getByRole("heading", { name: "Price" })).toHaveFocus();
  });

  it("DEP-15 what automation resolved comes first, once when it is what was asked, and never for a secret", async () => {
    const resolved = { channel: "next", build: "5.0.4-207", access_code: "zq-invented-9174" };
    const full = stored({
      answers: { channel: { choice: "next" }, build: { preset: "latest_passed" } },
      status: { message: null, observed_at: null, received_at: null, resolved },
    });
    mockApi(routes({ [SETUPS]: list(held(can(false, false, request({ phase: "in_progress" })))), [READ]: full }));
    mount();
    await openStatus();
    await within(dialog()).findByText("Answers");
    expect(section()).toEqual(expect.arrayContaining(["Channel: next", "Build: 5.0.4-207 (Latest that passed checks)", "Access code: Automation's default", "Keep logs: No answer"]));
    expect(document.body.textContent).not.toContain("zq-invented");
  });

  it("DEP-12 the details show the admin's reason", async () => {
    const r = request({ phase: "cancelled", end_reason: "admin" });
    mockApi(routes({ [SETUPS]: list(held(can(true, false, r))), [READ]: stored({ end_reason: "admin", end_note: "The rack is being moved." }) }));
    mount();
    await openStatus();
    await waitFor(() => expect(section()).toContain("Cancelled: By an admin: The rack is being moved."));
  });

  it("DEP-14 the answers: loading, failure with Retry, and read again only when the phase or the time changes, with the earlier ones in view", async () => {
    let r = scheduled;
    let answer: unknown = errorResponse(500, "internal", "Something went wrong.");
    const { calls, fetchMock } = mockApi(routes({ [SETUPS]: () => list(held(can(false, false, r))), [READ]: () => answer }));
    let go = holdBack(fetchMock, READ);
    mount();
    await openStatus();
    expect(dialog()).toHaveTextContent("Loading the answers…");
    await go();
    expect(await within(dialog()).findByRole("alert")).toHaveTextContent("Could not load the answers.");
    expect(section()).toContain("Status: Scheduled"); // the rest of the section stays
    answer = stored();
    await userEvent.click(button("Retry"));
    await within(dialog()).findByText("Answers");
    expect(within(dialog()).queryByRole("alert")).toBeNull();
    const reads = count(calls, READ);
    const lists = count(calls, SETUPS);
    refresh();
    await waitFor(() => expect(count(calls, SETUPS)).toBe(lists + 1));
    expect(count(calls, READ)).toBe(reads);
    go = holdBack(fetchMock, READ);
    r = request({ phase: "in_progress", updated_at: at(0) });
    refresh();
    await waitFor(() => expect(section()).toContain("Status: In progress"));
    expect(count(calls, READ)).toBe(reads + 1);
    expect(section()).toContain("Channel: next");
    expect(dialog()).not.toHaveTextContent("Loading the answers…");
    await go();
  });

  it("when a refresh takes away the button that has the focus, the focus goes to Close", async () => {
    let r = scheduled;
    mockApi(routes({ [SETUPS]: () => list(held(can(false, false, r))) }));
    mount();
    await openStatus();
    button("Cancel deployment").focus();
    r = request({ phase: "in_progress" });
    refresh();
    await waitFor(() => expect(footer()).toEqual(["Close"]));
    expect(within(dialog()).getByText("Close")).toHaveFocus();
  });
});

describe("DEP-12 Change", () => {
  const WARNING = "Type your secret answers again. Hourglass did not keep them, and a blank one now means automation's default.";
  const openChange = async (over: Record<string, unknown> = {}) => {
    const mock = mockApi(routes({ [SETUPS]: list(held(can(false, false, scheduled))), ...over }));
    mount();
    await openStatus();
    await userEvent.click(button("Change"));
    await screen.findByLabelText("Channel");
    return mock;
  };

  it("DEP-12 Change opens on the request's answers and time with the secret empty, and sends a request that replaces it", async () => {
    let now = list(held(can(false, false, scheduled)));
    const { calls } = await openChange({
      [SETUPS]: () => now,
      [SUBMIT]: () => {
        now = list(held(can(false, false, { ...scheduled, id: 8 })));
        return stored({ id: 8, replaces: 7 });
      },
    });
    expect(screen.getAllByRole("dialog")).toHaveLength(1);
    expect(dialog()).toHaveAccessibleName("Change deployment of lab-03");
    expect(dialog()).toHaveTextContent(WARNING);
    expect(screen.getByLabelText("Channel")).toHaveValue("next");
    expect(screen.getByRole("radio", { name: "Latest that passed checks" })).toBeChecked();
    expect(screen.getByLabelText("Keep logs")).toBeChecked();
    const secret = screen.getByLabelText("Access code");
    expect(secret).toHaveValue("");
    expect(secret).toHaveAccessibleDescription("You gave one before. Type it again, or leave it blank for automation's default.");
    expect(screen.getByRole("radio", { name: "At a set time" })).toBeChecked();
    expect(screen.getByLabelText("Date and time (PST)")).toHaveValue("2026-12-30T08:00");
    await userEvent.type(secret, "invented");
    await userEvent.click(button("Save and schedule"));
    expect(await screen.findByText("Changed. lab-03 deploys Dec 30, 08:00 PST.")).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).toBeNull(); // finished: back on the page
    expect(calls.find((c) => c.method === "POST")!.body).toEqual({
      action: "deploy", hold_id: 93, form_revision: 4, run_at: "2026-12-30T16:00:00.000Z", replaces: 7,
      answers: { channel: { choice: "next" }, build: { preset: "latest_passed" }, access_code: { secret: "invented" }, keep_logs: { checked: true } },
    });
    await waitFor(() => expect(button(/Deployment details for lab-03$/)).toHaveFocus());
  });

  it("DEP-12 changed to now: the button and the toast say so", async () => {
    await openChange({ [SUBMIT]: stored({ id: 8, run_at: null, phase: "due" }) });
    await userEvent.click(screen.getByRole("radio", { name: "Now" }));
    await userEvent.click(button("Save and deploy now"));
    expect(await screen.findByText("Changed. Deployment requested for lab-03.")).toBeInTheDocument();
  });

  it("DEP-12 a dismissed Change goes back to the details at its button, and what was typed is gone", async () => {
    await openChange();
    await userEvent.type(screen.getByLabelText("Access code"), "invented");
    await userEvent.click(button("Cancel"));
    expect(dialog()).toHaveAccessibleName("Details: lab-03");
    expect(button("Change")).toHaveFocus();
    await userEvent.click(button("Change"));
    expect(await screen.findByLabelText("Access code")).toHaveValue("");
    await userEvent.keyboard("{Escape}");
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(button(/Deployment details for lab-03$/)).toHaveFocus();
  });

  it.each([
    ["refused", errorResponse(409, "deployment_refused", "No room."), "Automation did not accept this request. Your scheduled request is unchanged.Automation: No room."],
    ["unavailable", errorResponse(409, "automation_unavailable", "x"), "Automation is unavailable. Your scheduled request is unchanged. Try again later, or deploy lab-03 yourself."],
    ["the network is lost", () => { throw new TypeError("network"); }, "Cannot reach the server. Your change may have been made. Check lab-03 on the Setups page before you send it again."],
  ])("DEP-12 a change that is %s: the banner, answers kept, and no claim on closing", async (_name, answer, text) => {
    await openChange({ [SUBMIT]: answer });
    await userEvent.type(screen.getByLabelText("Access code"), "invented");
    await userEvent.click(button("Save and schedule"));
    expect((await screen.findByRole("alert")).textContent).toBe(text);
    expect(screen.getByLabelText("Access code")).toHaveValue("invented");
    await userEvent.click(await screen.findByRole("button", { name: "Cancel" }));
    expect(screen.queryByText(/No deployment was requested|not made/)).toBeNull();
  });

  it.each([
    ["request_ended", "The scheduled request has already ended.", "The scheduled request has already ended. Your change was not made."],
    ["conflict", "The scheduled request has already started.", "The scheduled request has already started. Your change was not made."],
  ])("DEP-12 %s: one sentence takes the place of the form", async (code, message, text) => {
    await openChange({ [SUBMIT]: errorResponse(409, code, message) });
    await userEvent.click(button("Save and schedule"));
    expect((await screen.findByRole("alert")).textContent).toBe(text);
    expect(footer()).toEqual(["Close"]);
  });

  it("DEP-12 Change of an undeploy starts from its time and its release option", async () => {
    const { calls } = mockApi(routes({ [SETUPS]: list(held(can(false, false, undeployAt8), { deployed: true })), [READ]: undeploying(), [SUBMIT]: undeploying({ id: 8, run_at: null }) }));
    mount();
    await openStatus();
    await userEvent.click(button("Change"));
    expect(dialog()).toHaveAccessibleName("Change undeploy of lab-03");
    expect(screen.getByLabelText("Date and time (PST)")).toHaveValue("2026-12-30T08:00");
    expect(screen.getByRole("checkbox")).toBeChecked();
    expect(button("Save and schedule")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("radio", { name: "Now" }));
    await userEvent.click(button("Save and undeploy now"));
    expect(await screen.findByText("Changed. Undeploy requested for lab-03.")).toBeInTheDocument();
    expect(calls.find((c) => c.method === "POST")!.body).toEqual({ action: "undeploy", hold_id: 93, run_at: null, release_when_deleted: true, replaces: 7 });
  });
});

describe("DEP-12 Cancel deployment", () => {
  it("DEP-12 Cancel asks first, with the focus on Keep it; keeping goes back to the details, cancelling to the page", async () => {
    let now = list(held(can(false, false, scheduled)));
    const { calls } = mockApi(
      routes({
        [SETUPS]: () => now,
        [CANCEL]: () => {
          now = list(held(can(true, false, request({ phase: "cancelled", end_reason: "holder" }))));
          return stored({ phase: "cancelled" });
        },
      }),
    );
    mount();
    await openStatus();
    await userEvent.click(button("Cancel deployment"));
    expect(dialog()).toHaveAccessibleName("Cancel the deployment of lab-03?");
    expect(dialog()).toHaveTextContent("It will not run on Dec 30, 08:00 PST. You keep holding lab-03, and can ask again at any time.");
    expect(button("Keep it")).toHaveFocus();
    await userEvent.keyboard("{Enter}");
    expect(count(calls, CANCEL)).toBe(0);
    expect(dialog()).toHaveAccessibleName("Details: lab-03");
    expect(button("Cancel deployment")).toHaveFocus();
    await userEvent.click(button("Cancel deployment"));
    await userEvent.click(button("Cancel deployment"));
    expect(await screen.findByText("Cancelled the deployment of lab-03.")).toBeInTheDocument();
    expect(calls.find((c) => c.method === "POST")!.body).toBeUndefined(); // a holder gives no reason
    expect(screen.queryByRole("dialog")).toBeNull();
    await waitFor(() => expect(button("Deploy lab-03")).toHaveFocus());
  });

  it.each([
    ["conflict", "It has already started and cannot be cancelled."],
    ["request_ended", "This request has already ended."],
  ])("DEP-12 %s meanwhile: the dialog says so and the list is read again", async (code, text) => {
    const overdue = request({ action: "undeploy", phase: "due", overdue: true, can_cancel: true });
    const { calls } = mockApi(routes({ [SETUPS]: list(held(can(false, false, overdue), { deployed: true })), [READ]: undeploying(), [CANCEL]: errorResponse(409, code, "x") }));
    mount();
    await openStatus();
    await userEvent.click(button("Cancel undeploy"));
    expect(dialog()).toHaveAccessibleName("Cancel the undeploy of lab-03?");
    expect(dialog()).toHaveTextContent("Automation has not started it. You keep holding lab-03, and can ask again at any time.");
    const lists = count(calls, SETUPS);
    await userEvent.click(button("Cancel undeploy"));
    expect(await screen.findByRole("alert")).toHaveTextContent(text);
    await waitFor(() => expect(count(calls, SETUPS)).toBe(lists + 1));
  });
});

describe("DEP-18, DEP-19 the Undeploy dialog", () => {
  const deployed = (r: RowRequest | null = null) => held(can(false, true, r), { deployed: true });
  const openUndeploy = async (over: Record<string, unknown> = {}, r: RowRequest | null = null) => {
    const mock = mockApi(routes({ [SETUPS]: list(deployed(r)), [READ]: undeploying(), [SUBMIT]: undeploying({ id: 8, run_at: null, phase: "due" }), ...over }));
    mount();
    await userEvent.click(await screen.findByRole("button", { name: "Undeploy lab-03" }));
    return mock;
  };
  const body = (calls: { method: string; body: unknown }[]) => calls.find((c) => c.method === "POST")!.body;

  it("DEP-18 undeploy dialog", async () => {
    let now = list(deployed());
    const { calls } = await openUndeploy({
      [SETUPS]: () => now,
      [SUBMIT]: () => {
        now = list(held(can(false, false, request({ id: 8, action: "undeploy", phase: "due" })), { deployed: true }));
        return undeploying({ id: 8, run_at: null });
      },
    });
    expect(dialog()).toHaveAccessibleName("Undeploy lab-03");
    expect(dialog()).toHaveTextContent("Automation deletes what is deployed on lab-03.");
    expect(screen.getByRole("radio", { name: "Now" })).toHaveFocus();
    await userEvent.keyboard("{Enter}");
    expect(calls.some((c) => c.method === "POST")).toBe(false);
    expect(footer()).toEqual(["Undeploy now", "Cancel"]);
    await userEvent.click(button("Undeploy now"));
    expect(await screen.findByText("Undeploy requested for lab-03.")).toBeInTheDocument();
    expect(body(calls)).toEqual({ action: "undeploy", hold_id: 93, run_at: null, release_when_deleted: false });
    expect(calls.some((c) => c.url.includes("deployment-form"))).toBe(false);
    await waitFor(() => expect(button(/^Undeploy starting\./)).toHaveFocus());
  });

  it("DEP-18 at a set time: the time rules of a deployment, and its own line about waiting", async () => {
    const { calls } = await openUndeploy({ [SUBMIT]: undeploying({ id: 8, release_when_deleted: true }) });
    await userEvent.click(screen.getByRole("radio", { name: "At a set time" }));
    expect(dialog()).toHaveTextContent("Until then lab-03 stays deployed and you keep paying for it.");
    expect(dialog()).not.toHaveTextContent("You keep holding lab-03 while you wait.");
    await userEvent.click(button("Schedule undeploy"));
    const input = screen.getByLabelText(/^Date and time/);
    expect(input).toHaveAccessibleDescription("Choose a date and time.");
    expect(input).toHaveFocus();
    await userEvent.type(input, "2026-12-30T08:00");
    await userEvent.click(screen.getByRole("checkbox"));
    await userEvent.click(button("Schedule undeploy"));
    expect(await screen.findByText("Undeploy of lab-03 scheduled for Dec 30, 08:00 PST. It is released when it is deleted.")).toBeInTheDocument();
    expect(body(calls)).toEqual({ action: "undeploy", hold_id: 93, run_at: "2026-12-30T16:00:00.000Z", release_when_deleted: true });
  });

  it("DEP-19 option is unticked and says what each choice costs", async () => {
    await openUndeploy();
    const box = screen.getByRole("checkbox", { name: "Release lab-03 when it is deleted" });
    expect(box).not.toBeChecked();
    expect(box).toHaveAccessibleDescription("You keep holding lab-03 and keep paying for it until you release it.");
    await userEvent.click(box);
    const ticked = "lab-03 is released once automation has finished and it is no longer reported deployed. You stop paying then. If the undeploy fails, you keep holding it and keep paying.";
    expect(box).toHaveAccessibleDescription(ticked);
    expect(screen.getAllByRole("status").map((s) => s.textContent)).toContain(ticked); // heard when it changes
    expect(dialog()).not.toHaveTextContent("set to be released");
  });

  it("DEP-19 while a release waits for the setup to be gone, the dialog says that a new request replaces it; the box is still unticked", async () => {
    await openUndeploy({}, request({ action: "undeploy", phase: "succeeded", release_when_deleted: true }));
    expect(dialog()).toHaveTextContent("lab-03 is set to be released when it is gone. A new request replaces that. Tick the box to keep it.");
    expect(screen.getByRole("checkbox")).not.toBeChecked();
  });

  it.each([
    ["refused", errorResponse(409, "deployment_refused", "Locked."), "Automation did not accept this request. Nothing was started.Automation: Locked."],
    ["unavailable", errorResponse(409, "automation_unavailable", "x"), "Automation is unavailable. Nothing was started. Try again later."],
  ])("DEP-18 %s: the banner, and the choices are kept", async (_name, answer, text) => {
    await openUndeploy({ [SUBMIT]: answer });
    await userEvent.click(screen.getByRole("checkbox"));
    await userEvent.click(button("Undeploy now"));
    expect((await screen.findByRole("alert")).textContent).toBe(text);
    expect(screen.getByRole("checkbox")).toBeChecked();
  });

  it("DEP-18 after a lost answer, closing says nothing, and the focus is on Undeploy again", async () => {
    await openUndeploy({ [SUBMIT]: () => { throw new TypeError("network"); } });
    await userEvent.click(button("Undeploy now"));
    expect(await screen.findByRole("alert")).toHaveTextContent("Your request may have been sent.");
    await userEvent.click(await screen.findByRole("button", { name: "Cancel" }));
    expect(screen.queryByText(/requested/)).toBeNull();
    expect(button("Undeploy lab-03")).toHaveFocus();
  });

  it("DEP-18 Undeploy again and Deploy again open the dialog of the row", async () => {
    let setup = deployed(request({ action: "undeploy", phase: "failed", release_when_deleted: true }));
    mockApi(routes({ [SETUPS]: () => list(setup), [READ]: () => (setup.deployed ? undeploying() : stored({ phase: "failed" })) }));
    const { unmount } = mount();
    await openStatus();
    await userEvent.click(button("Undeploy again"));
    expect(dialog()).toHaveAccessibleName("Undeploy lab-03");
    expect(screen.getByRole("checkbox")).not.toBeChecked(); // a new request
    unmount();
    setup = held(can(true, false, request({ phase: "failed" })));
    mount();
    await openStatus();
    await userEvent.click(button("Deploy again"));
    expect(dialog()).toHaveAccessibleName("Deploy lab-03");
    expect(await screen.findByLabelText("Channel")).toHaveValue("next");
    expect(screen.getByRole("radio", { name: "Now" })).toBeChecked();
  });

  it("DEP-19 a release that waits for the setup is said on the row and in the details", async () => {
    const r = request({ action: "undeploy", phase: "succeeded", release_when_deleted: true });
    mockApi(routes({ [SETUPS]: list(held(can(false, false, r), { deployed: true, holder: mine })), [READ]: undeploying() }));
    mount();
    expect(await screen.findByText("Releases when the setup is gone")).toBeInTheDocument();
    await openStatus();
    expect(dialog()).toHaveTextContent("lab-03 is released when it is no longer reported deployed.");
  });
});
