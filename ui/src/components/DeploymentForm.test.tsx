// SPDX-License-Identifier: MIT
// The shared renderer of the deployment form (DEP-2 to DEP-5, DEP-9): Preview, the test request and the Deploy dialog use it.
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { useBrowserZone } from "../test/browserZone";
import {
  DeploymentFields,
  formatDateTimeZone,
  useDeploymentForm,
  WHEN_NOW,
  WhenFields,
  whenProblem,
  whenRunAt,
  type DeploymentFormState,
  type FormField,
} from ".";

const channel: FormField = { key: "channel", label: "Channel", type: "choice", required: true, choices: ["stable", "next"], default: "stable", help: "Which line to install." };
const replicas: FormField = { key: "replicas", label: "Replicas", type: "choice", required: true, choices: ["1", "3"], show_when: { field: "channel", any_of: ["next"] } };
const build: FormField = {
  key: "build",
  label: "Build",
  type: "text",
  required: true,
  presets: [{ key: "latest_passed", label: "Latest that passed checks" }],
  default: { preset: "latest_passed" },
};
const code: FormField = { key: "access_code", label: "Access code", type: "secret", help: "For the console." };
const logs: FormField = { key: "keep_logs", label: "Keep logs", type: "checkbox" };
const note: FormField = { key: "note", label: "Note", type: "text" };
const all = [channel, replicas, build, code, logs, note];

let form: DeploymentFormState;
function Form({ fields, disabled }: { fields: FormField[]; disabled?: boolean }) {
  form = useDeploymentForm(fields);
  const [message, setMessage] = useState<string>();
  return (
    <>
      <DeploymentFields form={form} disabled={disabled} />
      <button onClick={() => setMessage(form.check() ?? "fine")}>check</button>
      <button onClick={() => setMessage(form.refuse({ build: "Not passed.", replicas: "Too many." }).rest.join(" "))}>refuse</button>
      <p>{message}</p>
    </>
  );
}
const labels = () => [...document.querySelectorAll("label[for], legend")].map((l) => l.textContent);

describe("DEP-2 the form as a developer sees it", () => {
  it("DEP-2 fields in the admin's order", () => {
    const { rerender } = render(<Form fields={[note, build, channel]} />);
    expect(labels()).toEqual(["Note (optional)", "Build", "Channel"]);
    rerender(<Form fields={[channel, note, build]} />);
    expect(labels()).toEqual(["Channel", "Note (optional)", "Build"]);
  });

  it("says what is missing at the fields, focuses the first, and drops a message when its field is edited", async () => {
    render(<Form fields={[{ ...channel, default: undefined }, { ...build, default: undefined }, { ...logs, required: true }, note]} />);
    await userEvent.click(screen.getByRole("button", { name: "check" }));
    expect(screen.getByText("3 fields need an answer. The first is Channel.")).toBeInTheDocument();
    const select = screen.getByLabelText("Channel");
    expect(select).toHaveFocus();
    expect(select).toHaveAccessibleDescription(/Choose a value\./);
    expect(select).toHaveAttribute("aria-required", "true");
    expect(screen.getByText("Enter a value.")).toBeInTheDocument();
    expect(screen.getByText("Tick this to continue.")).toBeInTheDocument();
    await userEvent.selectOptions(select, "next");
    expect(screen.queryByText("Choose a value.")).toBeNull();
    expect(select).not.toHaveAttribute("aria-invalid");
    expect(screen.getByText("Enter a value.")).toBeInTheDocument();
  });

  it("refuses an answer over 500 characters, and an optional choice offers no answer", async () => {
    render(<Form fields={[note, { ...channel, required: false, default: undefined }]} />);
    await userEvent.click(screen.getByLabelText("Note (optional)"));
    await userEvent.paste("x".repeat(501));
    await userEvent.click(screen.getByRole("button", { name: "check" }));
    expect(screen.getByText("Use 500 characters or fewer.")).toBeInTheDocument();
    expect(screen.getByLabelText("Channel (optional)")).toHaveDisplayValue("No answer");
  });

  it("shows a refusal at the fields that show and returns the others by label", async () => {
    render(<Form fields={all} />);
    await userEvent.click(screen.getByRole("button", { name: "refuse" }));
    expect(screen.getByText("Not passed.")).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Latest that passed checks" })).toHaveFocus();
    expect(screen.getByText("Replicas: Too many.")).toBeInTheDocument();
  });

  it("keeps the answers that still fit when the form changes under it", async () => {
    const { rerender } = render(<Form fields={[channel, note]} />);
    await userEvent.selectOptions(screen.getByLabelText("Channel"), "next");
    await userEvent.type(screen.getByLabelText("Note (optional)"), "hello");
    rerender(<Form fields={[{ ...channel, choices: ["stable", "beta"] }, note]} />);
    expect(screen.getByLabelText("Channel")).toHaveValue("stable");
    expect(screen.getByLabelText("Note (optional)")).toHaveValue("hello");
  });
});

describe("DEP-3 presets", () => {
  it("DEP-3 text box only for a specific value", async () => {
    render(<Form fields={[build]} />);
    const group = screen.getByRole("radiogroup", { name: "Build" });
    expect(within(group).getAllByRole("radio").map((r) => r.parentElement!.textContent)).toEqual(["Latest that passed checks", "A specific value"]);
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(form.answers()).toEqual({ build: { preset: "latest_passed" } });
    await userEvent.click(within(group).getByRole("radio", { name: "A specific value" }));
    // Text equal to a preset's key is text.
    await userEvent.type(within(group).getByRole("textbox", { name: "Build: specific value" }), "latest_passed");
    expect(form.answers()).toEqual({ build: { text: "latest_passed" } });
    await userEvent.click(within(group).getByRole("radio", { name: "Latest that passed checks" }));
    expect(screen.queryByRole("textbox")).toBeNull();
    await userEvent.click(within(group).getByRole("radio", { name: "A specific value" }));
    expect(screen.getByRole("textbox")).toHaveValue("latest_passed");
  });
});

describe("DEP-4 conditions", () => {
  it("DEP-4 dependent fields appear and disappear without losing answers", async () => {
    render(<Form fields={all} />);
    expect(screen.queryByLabelText("Replicas")).toBeNull();
    await userEvent.type(screen.getByLabelText("Note (optional)"), "hello");
    const select = screen.getByLabelText("Channel");
    await userEvent.selectOptions(select, "next");
    await userEvent.selectOptions(screen.getByLabelText("Replicas"), "3");
    expect(screen.getByRole("status")).toHaveTextContent("Added: Replicas.");
    expect(form.answers()).toMatchObject({ channel: { choice: "next" }, replicas: { choice: "3" }, note: { text: "hello" } });

    await userEvent.selectOptions(select, "stable");
    expect(select).toHaveFocus();
    expect(screen.queryByLabelText("Replicas")).toBeNull();
    expect(screen.getByRole("status")).toHaveTextContent("Removed: Replicas.");
    expect(form.answers()).not.toHaveProperty("replicas"); // hidden: not sent
    expect(screen.getByLabelText("Note (optional)")).toHaveValue("hello");

    await userEvent.selectOptions(select, "next");
    expect(screen.getByLabelText("Replicas")).toHaveValue("3");
  });

  it("DEP-4 a hidden field is not required, and hides what depends on it", async () => {
    const last: FormField = { key: "last", label: "Last", type: "text", required: true, show_when: { field: "replicas", any_of: ["3"] } };
    render(<Form fields={[channel, { ...replicas, default: "3" }, last]} />);
    expect(screen.queryByLabelText("Last")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "check" }));
    expect(screen.getByText("fine")).toBeInTheDocument();
    await userEvent.selectOptions(screen.getByLabelText("Channel"), "next");
    expect(screen.getByLabelText("Last")).toBeInTheDocument();
  });

  it("DEP-4 a checkbox without a tick counts as not ticked", async () => {
    render(<Form fields={[logs, { ...note, show_when: { field: "keep_logs", any_of: ["false"] } }]} />);
    expect(screen.getByLabelText("Note (optional)")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("checkbox", { name: "Keep logs" }));
    expect(screen.queryByLabelText("Note (optional)")).toBeNull();
    expect(form.answers()).toEqual({ keep_logs: { checked: true } });
  });
});

describe("DEP-5 secrets", () => {
  it("DEP-5 Show reveals one secret until it is pressed again", async () => {
    render(<Form fields={[code, { ...code, key: "other_code", label: "Other code" }]} />);
    const box = screen.getByLabelText("Access code");
    await userEvent.type(box, "hunter-2");
    expect(box).toHaveAttribute("type", "password");
    expect(box).toHaveAttribute("autocomplete", "new-password");
    await userEvent.click(screen.getByRole("button", { name: "Show Access code" }));
    expect(box).toHaveAttribute("type", "text");
    expect(box).toHaveAttribute("spellcheck", "false");
    expect(box).toHaveAttribute("autocapitalize", "none");
    expect(screen.getByLabelText("Other code")).toHaveAttribute("type", "password");
    const hide = screen.getByRole("button", { name: "Hide Access code" });
    expect(hide).toHaveFocus();
    await userEvent.click(hide);
    expect(box).toHaveAttribute("type", "password");
    expect(box).toHaveValue("hunter-2");
  });

  it("DEP-5 is masked again when the request is sent and when the field was hidden, and keeps what was typed", async () => {
    const fields = [logs, { ...code, show_when: { field: "keep_logs", any_of: ["false"] } }];
    const { rerender } = render(<Form fields={fields} />);
    await userEvent.type(screen.getByLabelText("Access code"), "hunter-2");
    await userEvent.click(screen.getByRole("button", { name: "Show Access code" }));
    rerender(<Form fields={fields} disabled />);
    expect(screen.getByLabelText("Access code")).toHaveAttribute("type", "password");
    expect(screen.getByRole("button", { name: "Show Access code" })).toBeDisabled();
    rerender(<Form fields={fields} />);
    expect(screen.getByLabelText("Access code")).toHaveAttribute("type", "password");
    expect(screen.getByLabelText("Access code")).toHaveValue("hunter-2");

    await userEvent.click(screen.getByRole("button", { name: "Show Access code" }));
    await userEvent.click(screen.getByRole("checkbox"));
    await userEvent.click(screen.getByRole("checkbox"));
    expect(screen.getByLabelText("Access code")).toHaveAttribute("type", "password");
  });

  it("DEP-5 is never required, blank is left out, and the form says what blank means", async () => {
    render(<Form fields={[{ ...code, required: true }]} />);
    expect(screen.getByLabelText("Access code")).toHaveAccessibleDescription(
      /^For the console\.\s*Blank uses automation's default\. Hourglass does not keep what you type\.$/,
    );
    await userEvent.click(screen.getByRole("button", { name: "check" }));
    expect(screen.getByText("fine")).toBeInTheDocument();
    expect(form.answers()).toEqual({});
  });
});

describe("DEP-9 When", () => {
  useBrowserZone("America/Los_Angeles");
  function Controlled({ setup }: { setup?: string }) {
    const [when, setWhen] = useState(WHEN_NOW);
    return <WhenFields value={when} onChange={setWhen} setup={setup} />;
  }

  it("names the zone in force at the time, and says when a time is past", async () => {
    expect(formatDateTimeZone("2026-12-30T16:00:00Z")).toBe("Dec 30, 08:00 PST");
    expect(formatDateTimeZone("2026-07-30T15:00:00Z")).toBe("Jul 30, 08:00 PDT");
    render(<Controlled setup="lab-03" />);
    expect(screen.getByRole("radio", { name: "Now" })).toBeChecked();
    expect(screen.queryByText(/You keep holding/)).toBeNull();
    await userEvent.click(screen.getByRole("radio", { name: "At a set time" }));
    expect(screen.getByText("You keep holding lab-03 while you wait.")).toBeInTheDocument();
    const input = screen.getByLabelText(/^Date and time \(P[SD]T\)$/);
    await userEvent.type(input, "2020-01-01T08:00");
    expect(screen.queryByText("Choose a time in the future.")).toBeNull();
    await userEvent.tab();
    expect(screen.getByText("Choose a time in the future.")).toBeInTheDocument();
    await userEvent.clear(input);
    await userEvent.type(input, "2099-07-01T08:00");
    expect(screen.getByLabelText("Date and time (PDT)")).toHaveAccessibleDescription(/^Jul 1, 08:00 PDT, in \d+ d/);
  });

  it("checks the time and gives the API an instant", () => {
    const now = Date.parse("2026-12-29T00:00:00Z");
    expect(whenProblem(WHEN_NOW, now)).toBeUndefined();
    expect(whenProblem({ later: true, at: "" }, now)).toBe("Choose a date and time.");
    expect(whenProblem({ later: true, at: "2026-12-01T08:00" }, now)).toBe("Choose a time in the future.");
    expect(whenProblem({ later: true, at: "2026-12-30T08:00" }, now)).toBeUndefined();
    expect(whenRunAt({ later: true, at: "2026-12-30T08:00" })).toBe("2026-12-30T16:00:00.000Z");
    expect(whenRunAt({ later: false, at: "2026-12-30T08:00" })).toBeNull();
  });
});
