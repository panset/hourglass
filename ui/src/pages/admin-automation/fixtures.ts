// SPDX-License-Identifier: MIT
// Fixtures for the Automation page tests. Every name is invented.
import type { FormField } from "../../components";
import type { AutomationCall, AutomationRequest, AutomationStatus, DeploymentForm } from "./api";

export const BASE = "/api/v1/admin/automation";

export const acceptedTest: AutomationCall = {
  id: 9,
  at: "2026-12-30T01:12:00Z",
  kind: "test",
  action: "deploy",
  setup: null,
  by: "Riley Admin",
  outcome: "accepted",
  reason: null,
  message: null,
  duration_ms: 412,
};
export const status = (over: Partial<AutomationStatus> = {}): AutomationStatus => ({
  mode: "testing",
  form: { saved: true, field_count: 5, updated_at: "2026-12-29T23:02:00Z" },
  receiver: { configured: true, name: "webhook" },
  service_accounts: [{ id: 1, name: "lab-agent" }],
  provider_configured: true,
  last_test: acceptedTest,
  testers: [
    { id: 2, name: "Alice Example", email: "alice@example.com" },
    { id: 3, name: "Riley Admin", email: "riley@example.com" },
  ],
  tester_requests: { completed: 3, failed: 1 },
  calls: [acceptedTest],
  ...over,
});
export const nothingSetUp = status({
  mode: "off",
  form: { saved: false, field_count: 0, updated_at: null },
  receiver: { configured: false, name: null },
  service_accounts: [],
  provider_configured: false,
  last_test: null,
  testers: [],
  calls: [],
});

export const request = (over: Partial<AutomationRequest>): AutomationRequest => ({
  id: 1,
  setup_id: 1,
  setup_name: "lab-01",
  holder: { id: 2, name: "Alice Example" },
  action: "deploy",
  phase: "succeeded",
  overdue: false,
  run_at: null,
  due_at: "2026-12-29T10:00:00Z",
  updated_at: "2026-12-29T10:30:00Z",
  message: null,
  ...over,
});

export const channel: FormField = { key: "channel", label: "Channel", type: "choice", required: true, choices: ["stable", "next"], default: "stable" };
export const replicas: FormField = {
  key: "replicas",
  label: "Replicas",
  type: "choice",
  required: true,
  choices: ["1", "3"],
  default: "1",
  show_when: { field: "channel", any_of: ["next"] },
};
export const build: FormField = {
  key: "build",
  label: "Build",
  type: "text",
  required: true,
  presets: [{ key: "latest_passed", label: "Latest that passed checks" }],
};
export const code: FormField = { key: "access_code", label: "Access code", type: "secret", required: false };
export const logs: FormField = { key: "keep_logs", label: "Keep logs", type: "checkbox", required: false };
export const form = (over: Partial<DeploymentForm> = {}): DeploymentForm => ({ revision: 4, fields: [channel, replicas, build, code, logs], ...over });
