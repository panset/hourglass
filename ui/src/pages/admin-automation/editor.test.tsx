// SPDX-License-Identifier: MIT
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { App } from "../../App";
import { adminSession, barRoutes, developerSession, errorResponse, mockApi } from "../../test/mockApi";
import { managerSession } from "../../test/teamFixtures";
import { BASE, channel, code, form, logs, replicas, status } from "./fixtures";
import { controllers, draftOf, fieldOf, keyFrom, refusedPlace, rowsOf, typeText } from "./formModel";

const PATH = "/admin/automation/form";
const renderAt = (path: string) =>
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  );
function open(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/session": adminSession,
    "GET /api/v1/branding": { name: "Hourglass", logo_url: null },
    ...barRoutes,
    [`GET ${BASE}`]: status(),
    [`GET ${BASE}/requests`]: { requests: [] },
    [`GET ${BASE}/form`]: form(),
    [`PUT ${BASE}/form`]: ({ body }: { body: unknown }) => ({ ...(body as object), revision: (body as { revision: number }).revision + 1 }),
    ...extra,
  });
  renderAt(PATH);
  return api;
}
const fieldNames = async () =>
  within(await screen.findByRole("table", { name: "Fields" }))
    .getAllByRole("row")
    .slice(1)
    .map((r) => r.querySelector("td > div")?.textContent);
const saveButton = () => screen.getByRole("button", { name: "Save form" });
const puts = (calls: { method: string; body: unknown }[]) =>
  calls.filter((c) => c.method === "PUT").map((c) => c.body as { revision: number; fields: { key: string }[] });

/** A change to save: Replicas goes first. */
async function makeChange() {
  await userEvent.click(await screen.findByRole("button", { name: "Move Replicas up" }));
}
async function edit(label: string) {
  await userEvent.click(await screen.findByRole("button", { name: `Edit ${label}` }));
  return screen.getByRole("dialog", { name: `Edit field: ${label}` });
}

describe("DEP-2 the form editor", () => {
  it("DEP-2 lists the fields, moves them with the focus kept, and saves the new order with the revision", async () => {
    const { calls } = open();
    expect(await fieldNames()).toEqual(["Channel", "Replicas", "Build", "Access code", "Keep logs"]);
    expect(saveButton()).toBeDisabled();
    expect(screen.getByRole("row", { name: /^Replicas/ })).toHaveTextContent("Choice: 1, 3YesChannel is next");
    expect(screen.getByRole("row", { name: /^Build/ })).toHaveTextContent("Text, or Latest that passed checks");
    expect(screen.getByRole("button", { name: "Move Channel up" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Move Keep logs down" })).toBeDisabled();

    await userEvent.click(screen.getByRole("button", { name: "Move Build up" }));
    expect(screen.getByRole("button", { name: "Move Build up" })).toHaveFocus();
    expect(screen.getByText("Build moved to position 2 of 5.")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Move Build up" }));
    expect(screen.getByRole("button", { name: "Move Build down" })).toHaveFocus(); // Up is disabled at the top
    expect(screen.getByText("Unsaved changes")).toBeInTheDocument();

    await userEvent.click(saveButton());
    expect(await screen.findByText("Form saved.")).toBeInTheDocument();
    expect(puts(calls)[0]!.revision).toBe(4);
    expect(puts(calls)[0]!.fields.map((f) => f.key)).toEqual(["build", "channel", "replicas", "access_code", "keep_logs"]);
    await waitFor(() => expect(screen.queryByText("Unsaved changes")).toBeNull());
    expect(saveButton()).toBeDisabled();

    // The next save goes on from the new revision.
    await userEvent.click(screen.getByRole("button", { name: "Move Build down" }));
    await userEvent.click(saveButton());
    await waitFor(() => expect(puts(calls)).toHaveLength(2));
    expect(puts(calls)[1]!.revision).toBe(5);
  });

  it("DEP-2 adds a field with a key from its label, and checks it first", async () => {
    const { calls } = open();
    await userEvent.click(await screen.findByRole("button", { name: "Add field" }));
    const dialog = screen.getByRole("dialog", { name: "Add field" });
    const label = within(dialog).getByLabelText("Label");
    const done = within(dialog).getByRole("button", { name: "Add field" });
    expect(label).toHaveFocus();
    await userEvent.click(done);
    expect(within(dialog).getByText("Enter a label.")).toBeInTheDocument();
    expect(within(dialog).getByText("Enter a key.")).toBeInTheDocument();
    await userEvent.type(label, "Channel");
    await userEvent.selectOptions(within(dialog).getByLabelText("Type"), "Choice");
    await userEvent.click(done);
    expect(within(dialog).getByText("Channel already uses this key.")).toBeInTheDocument();
    expect(within(dialog).getByText("Enter at least one choice.")).toBeInTheDocument();
    await userEvent.clear(label);
    await userEvent.type(label, "Disk plan");
    expect(within(dialog).getByLabelText("Key")).toHaveValue("disk_plan");
    const choices = within(dialog).getByLabelText("Choices");
    await userEvent.type(choices, "thin\nthick\nthin");
    await userEvent.click(done);
    expect(within(dialog).getByText("thin is listed twice.")).toBeInTheDocument();
    await userEvent.clear(choices);
    await userEvent.type(choices, "thin\nthick");
    await userEvent.selectOptions(within(dialog).getByLabelText("Starts as"), "thick");
    await userEvent.click(within(dialog).getByRole("radio", { name: "Only when another field has a value" }));
    await userEvent.click(done);
    expect(within(dialog).getByText("Choose a field.")).toBeInTheDocument();
    await userEvent.selectOptions(within(dialog).getByLabelText("Field"), "Keep logs");
    await userEvent.click(done);
    expect(within(dialog).getByText("Tick at least one value.")).toBeInTheDocument();
    await userEvent.click(within(dialog).getByRole("checkbox", { name: "Ticked" }));
    await userEvent.click(done);
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByRole("row", { name: /^Disk plan/ })).toHaveTextContent("Keep logs is ticked");
    expect(calls.some((c) => c.method === "PUT")).toBe(false); // the page only
    await userEvent.click(saveButton());
    await waitFor(() => expect(puts(calls)).toHaveLength(1));
    expect(puts(calls)[0]!.fields.at(-1)).toEqual({
      key: "disk_plan",
      label: "Disk plan",
      type: "choice",
      required: false,
      choices: ["thin", "thick"],
      default: "thick",
      show_when: { field: "keep_logs", any_of: ["true"] },
    });
  });

  it("DEP-2 DEP-3 edits presets, each with a label and a key", async () => {
    const { calls } = open();
    const dialog = await edit("Build");
    await userEvent.click(within(dialog).getByRole("button", { name: "Add preset" }));
    const second = within(dialog).getByRole("group", { name: "Preset 2" });
    await userEvent.type(within(second).getByLabelText("Label"), "Newest");
    await userEvent.type(within(second).getByLabelText("Key"), "latest_passed");
    await userEvent.click(within(dialog).getByRole("button", { name: "Update field" }));
    expect(within(second).getByText("Another preset uses this key.")).toBeInTheDocument();
    await userEvent.clear(within(second).getByLabelText("Key"));
    await userEvent.type(within(second).getByLabelText("Key"), "newest");
    await userEvent.selectOptions(within(dialog).getByLabelText("Starts as"), "Newest");
    await userEvent.click(within(dialog).getByRole("button", { name: "Update field" }));
    await userEvent.click(saveButton());
    await waitFor(() => expect(puts(calls)).toHaveLength(1));
    expect(puts(calls)[0]!.fields[2]).toMatchObject({
      presets: [
        { key: "latest_passed", label: "Latest that passed checks" },
        { key: "newest", label: "Newest" },
      ],
      default: { preset: "newest" },
    });
  });

  it("DEP-2 a new key goes into the conditions that name it, and the hint warns", async () => {
    const { calls } = open();
    const dialog = await edit("Channel");
    const key = within(dialog).getByLabelText("Key");
    expect(key).toHaveAccessibleDescription("Automation receives the answer under this key.");
    await userEvent.type(key, "_2");
    expect(key).toHaveAccessibleDescription("Automation must expect the new key too.");
    await userEvent.click(within(dialog).getByRole("button", { name: "Update field" }));
    expect(screen.getByRole("row", { name: /^Replicas/ })).toHaveTextContent("Channel is next");
    await userEvent.click(saveButton());
    await waitFor(() => expect(puts(calls)).toHaveLength(1));
    expect(puts(calls)[0]!.fields[1]).toMatchObject({ show_when: { field: "channel_2", any_of: ["next"] } });
  });

  it("DEP-4 keeps what other fields depend on", async () => {
    open();
    const dialog = await edit("Channel");
    const update = within(dialog).getByRole("button", { name: "Update field" });
    await userEvent.selectOptions(within(dialog).getByLabelText("Type"), "Text");
    await userEvent.click(update);
    expect(within(dialog).getByText("Replicas depends on this field, so it must stay a choice or a checkbox.")).toBeInTheDocument();
    await userEvent.selectOptions(within(dialog).getByLabelText("Type"), "Choice");
    const choices = within(dialog).getByLabelText("Choices");
    expect(choices).toHaveValue("stable\nnext"); // the settings of the other type were kept
    await userEvent.clear(choices);
    await userEvent.type(choices, "stable");
    await userEvent.click(update);
    expect(within(dialog).getByText("Replicas shows only when Channel is next. Change it first, or keep the value.")).toBeInTheDocument();
    await userEvent.click(within(dialog).getByRole("button", { name: "Delete field" }));
    expect(within(dialog).getByRole("alert")).toHaveTextContent("Replicas shows only for some answers to Channel. Change or delete it first.");
    await userEvent.type(choices, "\nnext\nbeta");
    await userEvent.click(update);
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByText("Replicas shows only when Channel is next. Edit it if a new value should show it too.")).toBeInTheDocument();
  });

  it("DEP-2 deletes a field from the unsaved list", async () => {
    open();
    const dialog = await edit("Replicas");
    await userEvent.click(within(dialog).getByRole("button", { name: "Delete field" }));
    expect(await screen.findByText("Replicas removed. Save the form to apply.")).toBeInTheDocument();
    expect(await fieldNames()).toEqual(["Channel", "Build", "Access code", "Keep logs"]);
    expect(screen.getByRole("heading", { name: "Deployment form" })).toHaveFocus();
  });

  it("DEP-2 a refused save names the field, marks its row and shows the message in its dialog", async () => {
    const message = "Replicas: enter at least one choice.";
    open({ [`PUT ${BASE}/form`]: () => errorResponse(400, "validation", message, "fields[0].choices") });
    await makeChange();
    await userEvent.click(saveButton());
    expect(await screen.findByRole("alert")).toHaveTextContent(message);
    expect(within(screen.getByRole("row", { name: /^Replicas/ })).getByText("Check this field")).toBeInTheDocument();
    expect(screen.getAllByText("Check this field")).toHaveLength(1);
    const dialog = await edit("Replicas");
    expect(within(dialog).getByLabelText("Choices")).toHaveAccessibleDescription(new RegExp(message));
  });

  it("DEP-2 preview shows the unsaved form", async () => {
    const { calls } = open();
    const dialog = await edit("Keep logs");
    await userEvent.clear(within(dialog).getByLabelText("Label"));
    await userEvent.type(within(dialog).getByLabelText("Label"), "Keep every log");
    await userEvent.click(within(dialog).getByRole("button", { name: "Update field" }));
    await userEvent.click(screen.getByRole("button", { name: "Preview" }));
    const preview = screen.getByRole("dialog", { name: "Preview: Deploy" });
    expect(preview).toHaveTextContent("This is what a developer sees. Nothing is sent.");
    expect(within(preview).getByRole("checkbox", { name: "Keep every log" })).toBeInTheDocument();
    expect(within(preview).getByRole("radio", { name: "Now" })).toBeChecked();
    expect(within(preview).queryByLabelText("Replicas")).toBeNull();
    await userEvent.selectOptions(within(preview).getByLabelText("Channel"), "next");
    expect(within(preview).getByLabelText("Replicas")).toBeInTheDocument();
    expect(within(preview).getAllByRole("button").map((b) => b.getAttribute("aria-label") ?? b.textContent)).toEqual([
      "Close",
      "Show Access code",
      "Close",
    ]);
    expect(calls.every((c) => c.method === "GET")).toBe(true);
  });

  it("DEP-2 a form saved meanwhile is not overwritten", async () => {
    let loads = 0;
    const theirs = form({ revision: 5, fields: [logs] });
    const { calls } = open({
      [`GET ${BASE}/form`]: () => (++loads === 1 ? form() : loads === 2 ? errorResponse(500, "internal", "database is down") : theirs),
      [`PUT ${BASE}/form`]: () => errorResponse(409, "form_changed", "The saved form has changed since you opened it."),
    });
    await makeChange();
    await userEvent.click(saveButton());
    const banner = await screen.findByRole("alert");
    expect(banner).toHaveTextContent(
      "The saved form has changed since you opened it. Your changes are not saved. Load the saved form and make them again.",
    );
    await waitFor(() => expect(banner.parentElement).toHaveFocus());
    expect(saveButton()).toBeDisabled();
    expect((await fieldNames())[0]).toBe("Replicas"); // the changes are still there
    expect(screen.getByRole("button", { name: "Edit Channel" })).toBeEnabled();
    expect(screen.getByRole("button", { name: "Preview" })).toBeEnabled();

    await userEvent.click(within(banner).getByRole("button", { name: "Load the saved form" }));
    let dialog = screen.getByRole("dialog", { name: "Load the saved form?" });
    expect(dialog).toHaveTextContent("Your changes to the form are lost.");
    expect(within(dialog).getByRole("button", { name: "Stay" })).toHaveFocus();
    await userEvent.click(within(dialog).getByRole("button", { name: "Stay" }));
    expect((await fieldNames())[0]).toBe("Replicas");

    await userEvent.click(screen.getByRole("button", { name: "Load the saved form" }));
    dialog = screen.getByRole("dialog", { name: "Load the saved form?" });
    await userEvent.click(within(dialog).getByRole("button", { name: "Load the saved form" }));
    expect(await screen.findByText("database is down")).toBeInTheDocument();
    expect((await fieldNames())[0]).toBe("Replicas");
    await userEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(await screen.findByText("The saved form is loaded.")).toBeInTheDocument();
    expect(await fieldNames()).toEqual(["Keep logs"]);
    expect(screen.queryByRole("alert")).toBeNull();
    expect(screen.queryByText("Unsaved changes")).toBeNull();
    expect(screen.getByRole("heading", { name: "Deployment form" })).toHaveFocus();
    expect(puts(calls)).toHaveLength(1);
  });

  it("DEP-2 an empty first form can be saved, and then tested", async () => {
    const { calls } = open({ [`GET ${BASE}/form`]: { revision: 0, fields: [] } });
    expect(
      await screen.findByText("No fields yet. You can save an empty form: developers then choose only when to deploy."),
    ).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Send a test request" })).toBeNull();
    await userEvent.click(saveButton());
    expect(await screen.findByText("Form saved.")).toBeInTheDocument();
    expect(puts(calls)[0]).toEqual({ revision: 0, fields: [] });
    expect(await screen.findByRole("button", { name: "Send a test request" })).toBeEnabled();
  });

  it("DEP-2 a load that fails shows the message and Retry, and no editor", async () => {
    open({ [`GET ${BASE}/form`]: () => errorResponse(500, "internal", "database is down") });
    expect(await screen.findByText("database is down")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Retry" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Save form" })).toBeNull();
  });
});

describe("DEP-5 secrets in the editor", () => {
  it("DEP-5 the editor offers no Required for a secret", async () => {
    const { calls } = open();
    let dialog = await edit("Access code");
    expect(within(dialog).queryByRole("checkbox", { name: "Required" })).toBeNull();
    expect(within(dialog).queryByLabelText("Starts as")).toBeNull();
    expect(dialog).toHaveTextContent("Masked, and never kept by Hourglass. Blank always means automation's default.");
    await userEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
    // A required field that becomes a secret is not sent as required.
    dialog = await edit("Build");
    expect(within(dialog).getByRole("checkbox", { name: "Required" })).toBeChecked();
    await userEvent.selectOptions(within(dialog).getByLabelText("Type"), "Secret");
    expect(within(dialog).queryByRole("checkbox", { name: "Required" })).toBeNull();
    await userEvent.click(within(dialog).getByRole("button", { name: "Update field" }));
    await userEvent.click(saveButton());
    await waitFor(() => expect(puts(calls)).toHaveLength(1));
    expect(puts(calls)[0]!.fields[2]).toEqual({ key: "build", label: "Build", type: "secret", required: false });
  });
});

describe("DEP-28 the test request from the form's page", () => {
  it("DEP-28 needs a saved form without changes", async () => {
    open();
    expect(await screen.findByRole("button", { name: "Send a test request" })).toBeEnabled();
    await makeChange();
    expect(screen.getByRole("button", { name: "Send a test request" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Send a test request" })).toHaveAccessibleDescription("Save the form to test it");
  });
  it("DEP-28 is not offered without a receiver", async () => {
    open({ [`GET ${BASE}`]: status({ receiver: { configured: false, name: null } }) });
    await screen.findByRole("table", { name: "Fields" });
    expect(screen.queryByRole("button", { name: "Send a test request" })).toBeNull();
  });
});

describe("leaving with unsaved changes", () => {
  it.each(["Automation", "Settings"])("asks before the link %s drops them", async (name) => {
    open();
    await makeChange();
    const link = () => screen.getAllByRole("link", { name }).at(-1)!;
    await userEvent.click(link());
    let dialog = screen.getByRole("dialog", { name: "Leave without saving?" });
    expect(within(dialog).getByRole("button", { name: "Stay" })).toHaveFocus();
    await userEvent.click(within(dialog).getByRole("button", { name: "Stay" }));
    expect(screen.getByRole("heading", { name: "Deployment form" })).toBeInTheDocument();
    await userEvent.click(link());
    dialog = screen.getByRole("dialog", { name: "Leave without saving?" });
    await userEvent.click(within(dialog).getByRole("button", { name: "Leave" }));
    expect(await screen.findByRole("heading", { name, level: 1 })).toBeInTheDocument();
  });
  it("does not ask when nothing changed, and warns before the tab closes only when something did", async () => {
    open();
    await screen.findByRole("table", { name: "Fields" });
    const closing = () => {
      const e = new Event("beforeunload", { cancelable: true });
      window.dispatchEvent(e);
      return e.defaultPrevented;
    };
    expect(closing()).toBe(false);
    await makeChange();
    expect(closing()).toBe(true);
    await userEvent.click(screen.getByRole("button", { name: "Move Replicas down" }));
    expect(closing()).toBe(false);
    await userEvent.click(screen.getAllByRole("link", { name: "Automation" }).at(-1)!);
    expect(await screen.findByRole("heading", { name: "Automation", level: 1 })).toBeInTheDocument();
  });
});

describe("DEP-2 the pages are for admins", () => {
  it.each([
    ["a developer", developerSession, "/admin/automation"],
    ["a developer", developerSession, PATH],
    ["a manager", managerSession, "/admin/automation"],
    ["a manager", managerSession, PATH],
  ] as const)("DEP-2 %s has no entry and gets what the other admin pages give: %#", async (_who, session, path) => {
    const { calls } = mockApi({
      "GET /api/v1/session": session,
      "GET /api/v1/branding": { name: "Hourglass", logo_url: null },
      ...barRoutes,
    });
    const other = renderAt("/admin/settings");
    expect(await screen.findByText(/Lab 82%/)).toBeInTheDocument();
    const refused = screen.getByRole("main").textContent;
    expect(refused).not.toBe("");
    other.unmount();

    renderAt(path);
    expect(await screen.findByText(/Lab 82%/)).toBeInTheDocument();
    expect(screen.getByRole("main").textContent).toBe(refused);
    expect(screen.queryByRole("link", { name: "Automation" })).toBeNull();
    expect(calls.some((c) => c.url.startsWith(BASE))).toBe(false);
  });
  it("the form editor has no navigation entry of its own", async () => {
    open();
    await screen.findByRole("table", { name: "Fields" });
    expect(within(screen.getByRole("navigation", { name: "Main" })).queryByRole("link", { name: "Deployment form" })).toBeNull();
  });
});

describe("the form model", () => {
  it("DEP-4 leaves fields that would make a loop out of the list", () => {
    const rows = rowsOf([channel, replicas, { ...logs, show_when: { field: "replicas", any_of: ["3"] } }, code]);
    const labels = (i: number) => controllers(rows, rows[i]!.id).map((r) => r.field.label);
    expect(labels(0)).toEqual([]); // Replicas depends on it, and Keep logs on Replicas
    expect(labels(1)).toEqual(["Channel"]);
    expect(labels(3)).toEqual(["Channel", "Replicas", "Keep logs"]);
  });
  it("makes keys, reads the server's places and cuts long lists", () => {
    expect(keyFrom("Access code")).toBe("access_code");
    expect(keyFrom("2nd plan (GB)")).toBe("nd_plan_gb");
    expect(refusedPlace("fields[2].show_when.any_of[0]")).toEqual({ index: 2, at: "anyOf" });
    expect(refusedPlace("fields[1].presets[3].key")).toEqual({ index: 1, at: "preset:3:key" });
    expect(refusedPlace("revision")).toBeUndefined();
    expect(typeText({ ...channel, choices: ["alpha-release", "beta-release", "gamma-release", "delta", "epsilon"] })).toBe(
      "Choice: alpha-release, beta-release, +3 more",
    );
  });
  it.each([channel, replicas, code, logs])("opens and closes a field unchanged", (f) => {
    expect(fieldOf(draftOf(f))).toEqual(rowsOf([f])[0]!.field);
  });
});
