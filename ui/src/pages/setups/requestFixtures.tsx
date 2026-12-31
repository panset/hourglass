// SPDX-License-Identifier: MIT
// Invented data for the tests of deployment requests on Setups and My usage. Used by tests only.
import { act, render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { MemoryRouter } from "react-router-dom";
import { ToastProvider } from "../../components";
import { SessionProvider, useSessionState } from "../../shell/session";
import { developerSession } from "../../test/mockApi";
import type { Hold, Setup, SetupList } from "../usage/holdApi";
import type { DeploymentForm, DeploymentRequest, RowRequest } from "./deploymentApi";

export type Automation = NonNullable<Setup["automation"]>;

export const NOW = Date.parse("2026-12-30T02:40:00Z"); // Dec 29, 18:40 PST
export const EIGHT = "2026-12-30T16:00:00Z"; // Dec 30, 08:00 PST
export const at = (minutes: number) => new Date(NOW + minutes * 60_000).toISOString();

function Gate({ children }: { children: ReactNode }) {
  const { status } = useSessionState().state;
  return status === "ready" ? <>{children}</> : status === "anonymous" ? <p>Sign in</p> : null;
}
export const mountPage = (page: ReactNode) =>
  render(
    <SessionProvider>
      <ToastProvider>
        <MemoryRouter>
          <Gate>{page}</Gate>
        </MemoryRouter>
      </ToastProvider>
    </SessionProvider>,
  );

export const mine = { user_id: 2, hold_id: 93, name: "Dana Dev", balance_tokens: 142, overdrawn: false, is_you: true, release_requested_at: null };
export const held = (automation?: Automation, over: Partial<Setup> = {}): Setup => ({
  weight: 1, weight_source: "default", weight_attributes: {}, labels: { tier: "gold" }, metering: null, deployed: false, details: {}, admin: null,
  cost_per_hour_tokens: { now: 2, at_peak: 6 }, id: 3, name: "lab-03", state: "held", held_since: at(-180), holder: mine,
  ...(automation ? { automation } : {}), ...over,
});
export const request = (over: Partial<RowRequest> = {}): RowRequest => ({
  id: 7, action: "deploy", phase: "scheduled", overdue: false, run_at: null, release_when_deleted: false, message: null,
  updated_at: at(-1), can_change: false, can_cancel: false, ...over,
});
export const can = (deploy: boolean, undeploy = false, r: RowRequest | null = null): Automation => ({
  can_deploy: deploy, can_undeploy: undeploy, form_revision: 4, request: r,
});
export const list = (...setups: Setup[]): SetupList => ({
  setups, display_label_keys: [], label_index: [], summary: { enabled: 11, deployed: 9, free: 2 }, metering_description: null,
  reported_weights_enabled: false, pricing: { multiplier: 1, peak_multiplier: 3, pressure: 0.6 },
});
export const hold = (over: Partial<Hold> = {}): Hold => ({
  id: 93, setup_id: 3, setup_name: "lab-03", setup_labels: {}, user_id: 2, active: true, weight: 1, weight_source: "default", weight_attributes: {},
  acquired_at: at(-180), metering_started_at: null, deployed_at: null, release_requested_at: null, released_at: null, deployed: false,
  metering: { active: false, started_at: null, expected_start_at: null, reason: null }, cost_per_hour_tokens: { now: 2, at_peak: 6 },
  charged_tokens: 0, released_by: null, release_reason: null, forced: false, ...over,
});

export const form: DeploymentForm = {
  revision: 4,
  fields: [
    { key: "channel", label: "Channel", type: "choice", required: true, choices: ["stable", "next"], default: "stable" },
    { key: "build", label: "Build", type: "text", required: true, presets: [{ key: "latest_passed", label: "Latest that passed checks" }] },
    { key: "access_code", label: "Access code", type: "secret", required: false },
    { key: "keep_logs", label: "Keep logs", type: "checkbox", required: false },
  ],
};
/** One request as its own route gives it. */
export const stored = (over: Partial<DeploymentRequest> = {}): DeploymentRequest => ({
  id: 7, replaces: null, action: "deploy", phase: "scheduled", overdue: false, run_at: EIGHT, due_at: null, created_at: at(0), updated_at: at(-1),
  release_when_deleted: false, hold_id: 93, setup_id: 3, setup_name: "lab-03", status: null,
  fields: form.fields.map(({ key, label, type, presets }) => ({ key, label, type, presets })),
  answers: { channel: { choice: "next" }, build: { preset: "latest_passed" }, access_code: { secret_given: true }, keep_logs: { checked: true } },
  ...over,
});

export const SETUPS = "GET /api/v1/setups";
export const HOLDS = "GET /api/v1/me/holds";
export const READ = "GET /api/v1/deployment-requests/7";
export const SUBMIT = "POST /api/v1/setups/3/deployment-requests";
export const CANCEL = "POST /api/v1/deployment-requests/7/cancel";
export const RELEASE = "POST /api/v1/holds/93/release";
export const routes = (over: Record<string, unknown> = {}) => ({
  "GET /api/v1/session": developerSession,
  "GET /api/v1/me": {
    period: "2026-12", balance_tokens: 142, allowance_tokens: 300, granted_tokens: 0, carryover_tokens: 0, burn_per_hour_tokens: 2, burning: [],
    projection: "not_burning", hold_count: 1, hold_limit: 2, can_acquire: true,
  },
  "GET /api/v1/pressure": { raw: 0.6, smoothed: 0.6, multiplier: 1, bands: { base: 1, steps: [] }, setups_enabled: 11, setups_deployed: 9, history: [] },
  "GET /api/v1/me/usage": { period: "2026-12", available_periods: ["2026-12"], total_debited_tokens: 0, days: [] },
  "GET /api/v1/me/ledger": { period: "2026-12", available_periods: ["2026-12"], entries: [], next_cursor: null },
  "GET /api/v1/deployment-form": form,
  [SETUPS]: list(held(can(true))),
  [HOLDS]: { holds: [hold()] },
  [READ]: stored(),
  ...over,
});

export const button = (name: string | RegExp) => screen.getByRole("button", { name });
export const dialog = () => screen.getByRole("dialog");
type Calls = { method: string; url: string }[];
export const keys = (calls: Calls) => calls.map((c) => `${c.method} ${c.url.split("?")[0]}`);
export const count = (calls: Calls, key: string) => keys(calls).filter((k) => k === key).length;

/** Holds back the answers to `key` until the returned function is called (`mockApi` does not wait for a promise). */
export function holdBack(fetchMock: (url: string, init?: RequestInit) => Promise<Response>, key: string): () => Promise<void> {
  let open: () => void = () => {};
  const gate = new Promise<void>((r) => (open = r));
  vi.stubGlobal("fetch", async (url: string, init?: RequestInit) => {
    const response = await fetchMock(url, init);
    if (`${(init?.method ?? "GET").toUpperCase()} ${url.split("?")[0]}` === key) await gate;
    return response;
  });
  return () => act(async () => open());
}
