// SPDX-License-Identifier: MIT
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../../api/client";
import { mockApi } from "../../test/mockApi";
import { emptyCollector, type SettingsResponse } from "../admin-shared/fixtures";
import Page from "./index";

const settings = (take?: "assigned_only" | "anything_left"): SettingsResponse => ({
  settings: {
    default_weight: 1,
    display_label_keys: [],
    bands: { base: 0, steps: [{ from: 0.5, multiplier: 1 }] },
    default_allowance: 300,
    max_holds_per_user: 2,
    release_requires_teardown: true,
    poll_interval: "5m",
    enforcement: true,
    ...(take ? { manager_take_back: take } : {}),
  },
  runtime: { provider: null, pressure_source: "none", metering_policy: { name: "default", description: "" }, hooks: [], oidc_issuer: null, timezone: "UTC" },
});
const routes = (s: SettingsResponse, extra: Record<string, unknown> = {}) => ({
  "GET /api/v1/admin/settings": s,
  "GET /api/v1/admin/rules": { rules: [], default_weight: 1, unmatched_setups: [] },
  "GET /api/v1/admin/collector": emptyCollector,
  ...extra,
});
beforeEach(() => setCsrfToken("csrf"));

describe("Settings: Managers card", () => {
  it("shows the two options with the allowance from the settings and saves the change", async () => {
    const api = mockApi(routes(settings("assigned_only"), { "PUT /api/v1/admin/settings": settings("anything_left") }));
    render(<Page />);
    const card = (await screen.findByRole("heading", { name: "Managers" })).closest("section")!;
    expect(within(card).getByRole("radio", { name: "Only what they assigned, if still unspent" })).toBeChecked();
    expect(card).toHaveTextContent("The monthly allowance of 300 counts as spent first");
    expect(card).toHaveTextContent("Either way, a manager takes back from another manager's team tokens only what they assigned into them.");
    await userEvent.click(within(card).getByRole("radio", { name: "Anything their team has left this month" }));
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    await screen.findByText("Settings saved. They apply from the next poll.");
    const put = api.calls.find((c) => c.method === "PUT" && c.url.endsWith("/settings"))!;
    expect((put.body as Record<string, unknown>).manager_take_back).toBe("anything_left");
  });

  it("an older API (no manager_take_back) shows no card and never sends the key", async () => {
    const api = mockApi(routes(settings(), { "PUT /api/v1/admin/settings": settings() }));
    render(<Page />);
    await screen.findByRole("heading", { name: "Settings" });
    expect(screen.queryByRole("heading", { name: "Managers" })).toBeNull();
    await userEvent.clear(screen.getByLabelText("Max setups per developer"));
    await userEvent.type(screen.getByLabelText("Max setups per developer"), "3");
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    await screen.findByText("Settings saved. They apply from the next poll.");
    const put = api.calls.find((c) => c.method === "PUT" && c.url.endsWith("/settings"))!;
    expect(put.body).not.toHaveProperty("manager_take_back");
  });
});
