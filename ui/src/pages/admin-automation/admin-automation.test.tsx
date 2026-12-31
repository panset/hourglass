// SPDX-License-Identifier: MIT
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useBrowserZone } from "../../test/browserZone";
import { adminSession, errorResponse } from "../../test/mockApi";
import { renderPage } from "../../test/teamFixtures";
import type { AutomationRequest, AutomationStatus } from "./api";
import { acceptedTest, BASE, build, channel, code, form, nothingSetUp, request, status } from "./fixtures";
import Page from "./index";

useBrowserZone("America/Los_Angeles");

function open(s: AutomationStatus | (() => unknown), requests: AutomationRequest[] | (() => unknown) = [], extra: Record<string, unknown> = {}) {
  return renderPage(<Page />, adminSession, {
    [`GET ${BASE}`]: s,
    [`GET ${BASE}/requests`]: Array.isArray(requests) ? { requests } : requests,
    [`GET ${BASE}/form`]: form(),
    ...extra,
  });
}
const card = (name: string) => screen.findByRole("region", { name });
const item = async (name: string) => within(await card("Checklist")).getByRole("listitem", { name });

describe("DEP-29 the checklist", () => {
  it("DEP-29 each item says what to do", async () => {
    open(nothingSetUp);
    const formItem = await item("Form");
    expect(formItem).toHaveTextContent("Missing");
    expect(formItem).toHaveTextContent("No form is saved.");
    expect(within(formItem).getByRole("link", { name: "Create form" })).toHaveAttribute("href", "/admin/automation/form");
    expect(await item("Receiver")).toHaveTextContent(
      "No hook is marked as the receiver. Set deployment_requests: true on one webhook in the config file and restart Hourglass.",
    );
    const account = await item("Service account");
    expect(account).toHaveTextContent(
      "No enabled account holds both deployment_requests:read and deployment_requests:write. Add them to automation's account.",
    );
    expect(within(account).getByRole("link", { name: "Service accounts" })).toHaveAttribute("href", "/admin/service-accounts");
    const test = await item("Test request");
    expect(test).toHaveTextContent("Not sent");
    expect(test).toHaveTextContent("Save a form and configure a receiver first.");
    expect(within(test).queryByRole("button")).toBeNull();
    expect(await item("Deployment reports")).toHaveTextContent(
      /No provider is configured.*Configure a provider in the config file and restart Hourglass\./,
    );
  });

  it("DEP-29 what is ready says what is known", async () => {
    open(status());
    expect(await item("Form")).toHaveTextContent("5 fields, saved Dec 29, 15:02 PST.");
    expect(await item("Receiver")).toHaveTextContent("Hook: webhook, from the config file.");
    expect(await item("Service account")).toHaveTextContent("lab-agent can read requests and report on them.");
    const test = await item("Test request");
    expect(test).toHaveTextContent("Accepted");
    expect(test).toHaveTextContent("Dec 29, 17:12 PST.");
    expect(test).not.toHaveTextContent("The form was changed after that");
    expect(within(test).getByRole("button", { name: "Send a test request" })).toBeInTheDocument();
    expect(screen.queryByRole("listitem", { name: "Deployment reports" })).toBeNull();
    expect(screen.getByText("Testers' requests so far: 3 completed, 1 failed.")).toBeInTheDocument();
  });

  it.each([
    ["accepted before the last save", { ...acceptedTest, at: "2026-12-29T20:00:00Z" }, "The form was changed after that. Send another."],
    ["refused", { ...acceptedTest, outcome: "refused", message: "No room." }, "RefusedDec 29, 17:12 PST.Send a test request"],
    [
      "not delivered",
      { ...acceptedTest, outcome: "not_delivered", reason: "status", message: "HTTP 502" },
      "Dec 29, 17:12 PST. It answered with HTTP 502. Check automation's log.",
    ],
  ])("DEP-29 a last test that was %s says so and what to do", async (_name, last, text) => {
    open(status({ last_test: last as AutomationStatus["last_test"] }));
    expect(await item("Test request")).toHaveTextContent(text);
  });

  it("DEP-29 the latest calls with their outcomes", async () => {
    const calls = [
      acceptedTest,
      { ...acceptedTest, id: 8, kind: "submit" as const, setup: "lab-07", by: "Bob Example", outcome: "not_delivered" as const, reason: "timeout" as const },
      { ...acceptedTest, id: 7, kind: "change" as const, action: "undeploy" as const, setup: "lab-08", outcome: "refused" as const, message: "Busy." },
      { ...acceptedTest, id: 6, outcome: "not_delivered" as const, reason: "status" as const, message: "HTTP 502" },
      { ...acceptedTest, id: 5, outcome: "refused" as const },
    ];
    open(status({ calls }));
    const rows = within(await screen.findByRole("table", { name: "Latest calls" })).getAllByRole("row").slice(1);
    expect(rows.map((r) => [...r.querySelectorAll("td")].map((c) => c.textContent))).toEqual([
      ["Dec 29, 17:12 PST", "Test", "", "Riley Admin", "Accepted in 0.4 s"],
      ["Dec 29, 17:12 PST", "Deploy", "lab-07", "Bob Example", "Not delivered: no answer within 30 seconds"],
      ["Dec 29, 17:12 PST", "Change undeploy", "lab-08", "Riley Admin", "Refused: Busy."],
      ["Dec 29, 17:12 PST", "Test", "", "Riley Admin", "Not delivered: it answered with HTTP 502"],
      ["Dec 29, 17:12 PST", "Test", "", "Riley Admin", "Refused"],
    ]);
  });
});

describe("DEP-1 the setting", () => {
  it("DEP-1 cannot leave Off before a form and a receiver, and shows no empty cards", async () => {
    open(nothingSetUp);
    const mode = await card("Who can use automated deployment");
    expect(within(mode).getByRole("radio", { name: /^Off/ })).toBeChecked();
    expect(within(mode).getByRole("radio", { name: /^Testing/ })).toBeDisabled();
    expect(within(mode).getByRole("radio", { name: /^On for everyone/ })).toBeDisabled();
    expect(within(mode).getByText("Save a form and configure a receiver first.")).toBeInTheDocument();
    expect(within(mode).queryByRole("button")).toBeNull();
    expect(screen.queryByRole("region", { name: "Requests" })).toBeNull();
    expect(screen.queryByRole("region", { name: "Latest calls" })).toBeNull();
    expect(screen.getByRole("region", { name: "Testers" })).toBeInTheDocument();
  });

  it("DEP-1 a choice changes nothing until Apply; Off to Testing asks nothing", async () => {
    let mode: AutomationStatus["mode"] = "off";
    const { calls } = open(() => status({ mode }), [], {
      [`PUT ${BASE}/mode`]: ({ body }: { body: unknown }) => {
        mode = (body as { mode: typeof mode }).mode;
        return body;
      },
    });
    await userEvent.click(await screen.findByRole("radio", { name: /^Testing/ }));
    expect(calls.some((c) => c.method === "PUT")).toBe(false);
    await userEvent.click(screen.getByRole("button", { name: "Apply" }));
    expect(await screen.findByText("Automated deployment is in testing.")).toBeInTheDocument();
    expect(calls.find((c) => c.method === "PUT")!.body).toEqual({ mode: "testing" });
    await waitFor(() => expect(screen.queryByRole("button", { name: "Apply" })).toBeNull());
    await waitFor(() => expect(screen.getByRole("radio", { name: /^Testing/ })).toBeChecked());
  });

  it("DEP-27 Testing to On is one confirmed action, and says when no test was accepted", async () => {
    const { calls } = open(status({ last_test: null }), [], { [`PUT ${BASE}/mode`]: { mode: "on" } });
    await userEvent.click(await screen.findByRole("radio", { name: /^On for everyone/ }));
    await userEvent.click(screen.getByRole("button", { name: "Apply" }));
    const dialog = screen.getByRole("dialog", { name: "Turn on automated deployment for everyone?" });
    expect(dialog).toHaveTextContent("No test request has been accepted yet.");
    expect(calls.some((c) => c.method === "PUT")).toBe(false);
    await userEvent.click(within(dialog).getByRole("button", { name: "Turn on for everyone" }));
    expect(await screen.findByText("Automated deployment is on for everyone.")).toBeInTheDocument();
    expect(calls.find((c) => c.method === "PUT")!.body).toEqual({ mode: "on" });
  });

  it("DEP-1 leaving On asks first, and a refusal shows the API's message and returns the choice", async () => {
    open(status({ mode: "on" }), [], { [`PUT ${BASE}/mode`]: () => errorResponse(409, "conflict", "No form is saved.") });
    expect(await screen.findByRole("region", { name: "Requests" })).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: "Testers" })).toBeNull();
    await userEvent.click(screen.getByRole("radio", { name: /^Testing/ }));
    await userEvent.click(screen.getByRole("button", { name: "Apply" }));
    const dialog = screen.getByRole("dialog", { name: "Go back to testing?" });
    expect(dialog).toHaveTextContent("Everyone except the 2 testers loses Deploy and Undeploy. Requests already open run to their end.");
    await userEvent.click(within(dialog).getByRole("button", { name: "Go back to testing" }));
    expect(await screen.findByText("No form is saved.")).toBeInTheDocument();
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(screen.getByRole("radio", { name: /^On for everyone/ })).toBeChecked();
  });

  it("DEP-1 a receiver taken out of the config file is said at the top, and the setting can still go to Off", async () => {
    open(status({ mode: "on", receiver: { configured: false, name: null } }));
    expect(await screen.findByText(/No receiver is configured, so nobody can use automated deployment/)).toBeInTheDocument();
    for (const name of [/^Off/, /^Testing/, /^On for everyone/]) expect(screen.getByRole("radio", { name })).toBeEnabled();
  });

  it("shows the message and Retry when the page cannot load", async () => {
    let fail = true;
    open(() => (fail ? errorResponse(500, "internal", "database is down") : status()));
    expect(await screen.findByText("database is down")).toBeInTheDocument();
    fail = false;
    await userEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(await card("Checklist")).toBeInTheDocument();
  });
});

describe("DEP-27 testers", () => {
  it("DEP-27 lists, adds and removes testers", async () => {
    let testers = status().testers;
    const { calls } = open(() => status({ testers }), [], {
      [`POST ${BASE}/testers`]: () => {
        const bob = { id: 4, name: "Bob Example", email: "bob@example.com" };
        testers = [...testers, bob];
        return bob;
      },
      [`DELETE ${BASE}/testers/2`]: () => {
        testers = testers.filter((t) => t.id !== 2);
        return new Response(null, { status: 204 });
      },
    });
    const table = await screen.findByRole("table", { name: "Testers" });
    expect(within(table).getByRole("row", { name: /Riley Admin \(you\)/ })).toHaveTextContent("riley@example.com");
    const box = screen.getByLabelText("Sign-in email");
    await userEvent.type(box, "bob@example.com{Enter}");
    expect(await screen.findByText("Bob Example is now a tester.")).toBeInTheDocument();
    expect(calls.find((c) => c.method === "POST")!.body).toEqual({ email: "bob@example.com" });
    expect(box).toHaveValue("");
    expect(box).toHaveFocus();
    await within(table).findByText("Bob Example");
    await userEvent.click(screen.getByRole("button", { name: "Remove Alice Example from testers" }));
    expect(await screen.findByText("Alice Example is no longer a tester.")).toBeInTheDocument();
    await waitFor(() => expect(within(table).queryByText("Alice Example")).toBeNull());
    expect(box).toHaveFocus();
  });

  it.each(["Nobody with this email has signed in yet.", "More than one person signs in with this email."])(
    "DEP-27 shows the server's refusal at the box and keeps the email: %s",
    async (message) => {
      open(status(), [], { [`POST ${BASE}/testers`]: () => errorResponse(400, "validation", message, "email") });
      const box = await screen.findByLabelText("Sign-in email");
      await userEvent.type(box, "who@example.com");
      await userEvent.click(screen.getByRole("button", { name: "Add" }));
      await waitFor(() => expect(box).toHaveAccessibleDescription(message));
      expect(box).toHaveValue("who@example.com");
    },
  );
});

describe("DEP-16 requests", () => {
  const rows = [
    request({ id: 1, setup_name: "lab-01", phase: "cancelled", end_reason: "admin", end_note: "Rack move" }),
    request({ id: 2, setup_name: "lab-02", phase: "succeeded" }),
    request({ id: 3, setup_name: "lab-03", phase: "scheduled", action: "undeploy", run_at: "2099-12-31T03:00:00Z", due_at: null }),
    request({ id: 4, setup_name: "lab-04", phase: "due", due_at: "2026-12-29T10:00:00Z" }),
    request({ id: 5, setup_name: "lab-05", phase: "in_progress", message: "Installing, step 3 of 5." }),
    request({ id: 6, setup_name: "lab-06", phase: "failed", updated_at: "2026-12-29T09:00:00Z", message: "Build 12 could not be downloaded." }),
    request({ id: 7, setup_name: "lab-07", phase: "failed", updated_at: "2026-12-28T09:00:00Z" }),
    request({ id: 8, setup_name: "lab-08", phase: "due", overdue: true, due_at: "2026-12-29T16:00:00Z" }),
    request({ id: 9, setup_name: "lab-09", phase: "cancelled", end_reason: "replaced" }),
  ];
  const bodyRows = () => within(screen.getByRole("table", { name: "Requests" })).getAllByRole("row").slice(1);
  const setups = () => bodyRows().map((r) => r.querySelector("td")!.textContent);

  it("DEP-16 overdue and failed stand out", async () => {
    open(status(), rows);
    const table = await screen.findByRole("table", { name: "Requests" });
    // What needs an admin is at the top, the oldest first within a status.
    expect(setups()).toEqual(["lab-08", "lab-07", "lab-06", "lab-05", "lab-04", "lab-03", "lab-02", "lab-01", "lab-09"]);
    const tone = (word: string) => within(table).getAllByText(word)[0]!.className;
    const grey = tone("Succeeded");
    expect(tone("Overdue")).not.toBe(grey);
    expect(tone("Failed")).not.toBe(grey);
    expect(tone("Overdue")).not.toBe(tone("Failed"));
    for (const word of ["In progress", "Starting", "Scheduled", "Cancelled"]) expect(tone(word)).toBe(grey);
    expect(bodyRows()[0]).toHaveTextContent(/Dec 29, 08:00 PST · .+ ago/);
    expect(bodyRows()[2]).toHaveTextContent("Build 12 could not be downloaded.");
    expect(bodyRows()[5]).toHaveTextContent("UndeployScheduledDec 30, 19:00 PSTCancel request");
    expect(bodyRows()[7]).toHaveTextContent("By an admin: Rack move");
    expect(bodyRows()[8]!.querySelectorAll("td")[3]!.textContent).toBe("Cancelled");
  });

  it("offers Cancel only for a scheduled request, Close for the other open ones, nothing for an ended one", async () => {
    open(status(), rows);
    await screen.findByRole("table", { name: "Requests" });
    const buttons = within(await card("Requests")).getAllByRole("button", { name: / request for / });
    expect(buttons.map((b) => b.getAttribute("aria-label"))).toEqual([
      "Close request for lab-08",
      "Close request for lab-05",
      "Close request for lab-04",
      "Cancel request for lab-03",
    ]);
  });

  it("sorts by a header and filters more than ten rows by setup, person or status", async () => {
    const more = [...rows, request({ id: 10, setup_name: "lab-10", holder: { id: 4, name: "Bob Example" } }), request({ id: 11, setup_name: "lab-11" })];
    open(status(), more);
    await screen.findByRole("table", { name: "Requests" });
    await userEvent.click(screen.getByRole("button", { name: /^Setup/ }));
    expect(setups()[0]).toBe("lab-01");
    await userEvent.click(screen.getByRole("button", { name: /^Setup/ }));
    expect(setups()[0]).toBe("lab-11");
    const box = screen.getByRole("searchbox", { name: "Filter by setup, person or status" });
    await userEvent.type(box, "bob");
    expect(setups()).toEqual(["lab-10"]);
    expect(screen.getByText("1 request shown.")).toBeInTheDocument();
    await userEvent.clear(box);
    await userEvent.type(box, "FAILED");
    expect([...setups()].sort()).toEqual(["lab-06", "lab-07"]);
    await userEvent.clear(box);
    await userEvent.type(box, "zzz");
    expect(screen.getByText("No requests match the filter.")).toBeInTheDocument();
  });

  it("a failure stays in the card, and ten rows or fewer have no filter", async () => {
    open(status(), () => errorResponse(500, "internal", "no list"));
    expect(await within(await card("Requests")).findByText("no list")).toBeInTheDocument();
    expect(await card("Checklist")).toBeInTheDocument();
    expect(screen.queryByRole("searchbox")).toBeNull();
  });

  it("while Off the card shows only when there are rows", async () => {
    open(status({ mode: "off" }), [rows[1]!]);
    expect(await screen.findByRole("table", { name: "Requests" })).toBeInTheDocument();
  });

  it("DEP-12 the admin is told that the holder sees the reason", async () => {
    const { calls } = open(status(), rows, { "POST /api/v1/deployment-requests/3/cancel": {} });
    await userEvent.click(await screen.findByRole("button", { name: "Cancel request for lab-03" }));
    const dialog = screen.getByRole("dialog", { name: "Cancel the undeploy of lab-03?" });
    expect(dialog).toHaveTextContent("It will not run on Dec 30, 19:00 PST. Alice Example keeps holding lab-03.");
    const reason = within(dialog).getByLabelText("Reason (required)");
    expect(reason).toHaveFocus();
    expect(reason).toHaveAccessibleDescription("The holder sees it, and it is in the audit log.");
    await userEvent.click(within(dialog).getByRole("button", { name: "Cancel undeploy" }));
    expect(within(dialog).getByText("Enter a reason.")).toBeInTheDocument();
    expect(reason).toHaveFocus();
    expect(calls.some((c) => c.method === "POST")).toBe(false);
    await userEvent.type(reason, "Rack move");
    await userEvent.click(within(dialog).getByRole("button", { name: "Cancel undeploy" }));
    expect(await screen.findByText("Cancelled the undeploy of lab-03.")).toBeInTheDocument();
    expect(calls.find((c) => c.method === "POST")!.body).toEqual({ reason: "Rack move" });
  });

  it("DEP-12 Close says that it does not stop automation, and that a request has ended meanwhile", async () => {
    open(status(), rows, { "POST /api/v1/deployment-requests/5/cancel": () => errorResponse(409, "request_ended", "The request has ended.") });
    await userEvent.click(await screen.findByRole("button", { name: "Close request for lab-05" }));
    const dialog = screen.getByRole("dialog", { name: "Close the deployment of lab-05?" });
    expect(dialog).toHaveTextContent("This does not stop automation. Alice Example keeps holding lab-05 and can ask again.");
    await userEvent.type(within(dialog).getByLabelText("Reason (required)"), "Stuck");
    await userEvent.click(within(dialog).getByRole("button", { name: "Close request" }));
    expect(await within(dialog).findByText("This request has already ended.")).toBeInTheDocument();
  });
});

describe("DEP-28 a test request", () => {
  const SECRET = "hunter-2-very-secret";
  async function send(answer: unknown) {
    const api = open(status(), [], { [`GET ${BASE}/form`]: form({ fields: [channel, build, code] }), [`POST ${BASE}/test-request`]: answer });
    await userEvent.click(await screen.findByRole("button", { name: "Send a test request" }));
    const dialog = screen.getByRole("dialog", { name: "Send a test request" });
    await waitFor(() => expect(within(dialog).getByLabelText("Channel")).toHaveFocus());
    expect(within(dialog).queryByText("When")).toBeNull();
    await userEvent.type(within(dialog).getByRole("textbox", { name: "Build: specific value" }), "12");
    await userEvent.type(within(dialog).getByLabelText("Access code"), SECRET);
    await userEvent.click(within(dialog).getByRole("button", { name: "Send test request" }));
    return { ...api, dialog };
  }

  it("DEP-28 accepted: says so and that nothing was stored, and the page reads its state again", async () => {
    const { dialog, calls } = await send({ outcome: "accepted", message: null, fields: {}, reason: null, duration_ms: 412 });
    expect(await within(dialog).findByText("Accepted by automation in 0.4 s. Nothing was stored or deployed.")).toBeInTheDocument();
    expect(calls.find((c) => c.method === "POST")!.body).toEqual({
      answers: { channel: { choice: "stable" }, build: { text: "12" }, access_code: { secret: SECRET } },
    });
    expect(calls.filter((c) => c.url === BASE).length).toBe(2);
  });

  it("DEP-28 refused: the messages are at the fields and the answers stay", async () => {
    const { dialog } = await send({
      outcome: "refused",
      message: "Not this build.",
      fields: { build: "Build 12 has not passed checks." },
      reason: null,
      duration_ms: 412,
    });
    expect(await within(dialog).findByText("Refused by automation in 0.4 s. A developer would see these messages.")).toBeInTheDocument();
    expect(within(dialog).getByText("Automation: Not this build.")).toBeInTheDocument();
    const box = within(dialog).getByRole("textbox", { name: "Build: specific value" });
    expect(box).toHaveAccessibleDescription("Build 12 has not passed checks.");
    await waitFor(() => expect(box).toHaveFocus());
    expect(box).toHaveValue("12");
    expect(within(dialog).getByLabelText("Access code")).toHaveValue(SECRET);
  });

  it.each([
    [{ reason: "unreachable" }, "Not delivered. Could not connect. Check the URL in the config file and that automation is running."],
    [{ reason: "timeout" }, "Not delivered. No answer within 30 seconds. Automation must answer first and do the work afterwards."],
    [{ reason: "certificate" }, "Not delivered. The certificate was not accepted. Check the certificate at the receiver's URL."],
    [{ reason: "status", http_status: 502 }, "Not delivered. It answered with HTTP 502. Check automation's log."],
    [{ reason: "invalid_reply" }, "Not delivered. It answered, but not with a decision. The answer must be the JSON in the integration guide."],
  ])("DEP-28 not delivered: %j", async (why, text) => {
    const { dialog } = await send({ outcome: "not_delivered", message: null, fields: {}, duration_ms: 5, ...why });
    expect(await within(dialog).findByRole("alert")).toHaveTextContent(text);
    await waitFor(() => expect(within(dialog).getByRole("alert").parentElement).toHaveFocus());
  });

  it("DEP-28 the server's own check shows its messages at the fields", async () => {
    const { dialog } = await send(() =>
      errorResponse(400, "validation", "Build: This field is required.", "answers.build", { fields: { build: "This field is required." } }),
    );
    expect(await within(dialog).findByText("This field is required.")).toBeInTheDocument();
    expect(within(dialog).queryByRole("alert")).toBeNull();
  });

  it("DEP-28 while sending nothing can be pressed or closed, and the focus stays on the button", async () => {
    let answer!: (r: Response) => void;
    const { dialog, calls, fetchMock } = await (async () => {
      const api = open(status(), [], { [`GET ${BASE}/form`]: form({ fields: [channel] }) });
      await userEvent.click(await screen.findByRole("button", { name: "Send a test request" }));
      const d = screen.getByRole("dialog");
      await within(d).findByLabelText("Channel");
      api.fetchMock.mockImplementationOnce(() => new Promise<Response>((resolve) => (answer = resolve)));
      await userEvent.click(within(d).getByRole("button", { name: "Send test request" }));
      return { ...api, dialog: d };
    })();
    const sent = fetchMock.mock.calls.length;
    const button = within(dialog).getByRole("button", { name: "Sending…" });
    expect(button).toHaveFocus();
    expect(button).toHaveAttribute("aria-disabled", "true");
    expect(within(dialog).getByText("Automation is checking your request. This can take up to 30 seconds.")).toBeInTheDocument();
    await userEvent.click(button);
    await userEvent.keyboard("{Escape}");
    expect(fetchMock.mock.calls.length).toBe(sent);
    expect(calls.length).toBeGreaterThan(0);
    expect(dialog).toBeInTheDocument();
    expect(within(dialog).getByLabelText("Channel")).toBeDisabled();
    answer(new Response(JSON.stringify({ outcome: "accepted", message: null, fields: {}, reason: null, duration_ms: 1 })));
    expect(await within(dialog).findByRole("button", { name: "Send test request" })).toHaveFocus();
  });

  it("DEP-5 a secret goes with the dialog and is in no storage, address, log or page text", async () => {
    const setItem = vi.spyOn(Storage.prototype, "setItem");
    const logs = (["log", "info", "warn", "error", "debug"] as const).map((m) => vi.spyOn(console, m));
    const { dialog } = await send(() => errorResponse(500, "internal", "Something failed."));
    expect(await within(dialog).findByText("Something failed.")).toBeInTheDocument();
    expect(document.body.textContent).not.toContain(SECRET);
    await userEvent.click(within(dialog).getAllByRole("button", { name: "Close" }).at(-1)!);
    await userEvent.click(screen.getByRole("button", { name: "Send a test request" }));
    expect(await screen.findByLabelText("Access code")).toHaveValue("");
    expect(window.location.href).not.toContain(SECRET);
    expect(setItem).not.toHaveBeenCalled();
    for (const spy of logs) expect(JSON.stringify(spy.mock.calls)).not.toContain(SECRET);
    vi.restoreAllMocks();
  });

  it("shows the message and Retry when the form cannot load, and sends a form with no fields", async () => {
    let fail = true;
    open(status(), [], {
      [`GET ${BASE}/form`]: () => (fail ? errorResponse(500, "internal", "no form") : form({ fields: [] })),
      [`POST ${BASE}/test-request`]: { outcome: "accepted", message: null, fields: {}, reason: null, duration_ms: 1 },
    });
    await userEvent.click(await screen.findByRole("button", { name: "Send a test request" }));
    const dialog = screen.getByRole("dialog");
    expect(await within(dialog).findByText("no form")).toBeInTheDocument();
    const button = within(dialog).getByRole("button", { name: "Send test request" });
    expect(button).toBeDisabled();
    fail = false;
    await userEvent.click(within(dialog).getByRole("button", { name: "Retry" }));
    await waitFor(() => expect(button).toBeEnabled());
    await userEvent.click(button);
    expect(await within(dialog).findByText(/Accepted by automation/)).toBeInTheDocument();
  });
});
