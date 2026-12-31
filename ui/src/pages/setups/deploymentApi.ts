// SPDX-License-Identifier: MIT
// The holder's side of automated deployment: the calls, and what the outcome of a submit says (UX 4 and 5.2).
import { ApiError, api } from "../../api/client";
import type { components } from "../../api/schema.gen";
import { formatDateTimeZone, listText, type FieldValue, type FormField, type FormValues } from "../../components";

type S = components["schemas"];
export type DeploymentForm = S["DeploymentForm"];
export type DeploymentRequest = S["DeploymentRequest"];
export type DeploymentRequestCreate = S["DeploymentRequestCreate"];
export type RowRequest = S["SetupAutomationRequest"];

export const getDeploymentForm = () => api.get<DeploymentForm>("/api/v1/deployment-form");
export const getDeploymentRequest = (id: number) => api.get<DeploymentRequest>(`/api/v1/deployment-requests/${id}`);
/** The body can hold a secret: it is passed on and kept nowhere. */
export const submitDeployment = (setupId: number, body: DeploymentRequestCreate) =>
  api.post<DeploymentRequest>(`/api/v1/setups/${setupId}/deployment-requests`, body);
/** The holder's own cancel: no reason (DEP-12). */
export const cancelDeployment = (id: number) => api.post<DeploymentRequest>(`/api/v1/deployment-requests/${id}/cancel`);

/** An earlier request's answers as the form holds them. A secret is not among them: only `given` says it had one. */
export function earlierAnswers(r: DeploymentRequest): { values: FormValues; given: string[] } {
  const values: Record<string, FieldValue> = {};
  const given: string[] = [];
  for (const f of r.fields) {
    const a = r.answers[f.key];
    if (f.type === "secret") {
      if (a?.secret_given) given.push(f.key);
      continue;
    }
    // A field that was left empty stays empty, also when the form has a default for it.
    values[f.key] = { type: f.type, text: a?.choice ?? a?.text ?? "", preset: a?.preset ?? "", checked: a?.checked ?? false };
  }
  return { values, given };
}

export interface SubmitContext {
  setup: string;
  action: RowRequest["action"];
  /** It replaces a scheduled request (UX 6.3). */
  change: boolean;
  /** At a set time, not now. */
  later: boolean;
  /** The setup was acquired by "Acquire and deploy" a moment ago. */
  justAcquired: boolean;
}

/** The API's own sentence for a refusal without a message: the banner says it already. */
const DEFAULT_REFUSAL = "Automation did not accept this request.";

const nothing = ({ setup, change, later, justAcquired }: SubmitContext): string =>
  change ? "Your scheduled request is unchanged." : `Nothing was ${later ? "scheduled" : "started"}${justAcquired ? `, and you still hold ${setup}` : ""}.`;

/** The toast of an accepted request. */
export function acceptedText({ setup, action, change }: SubmitContext, done: DeploymentRequest): string {
  const time = done.run_at ? formatDateTimeZone(done.run_at) : undefined;
  const noun = action === "deploy" ? "Deployment" : "Undeploy";
  if (change) return time ? `Changed. ${setup} ${action}s ${time}.` : `Changed. ${noun} requested for ${setup}.`;
  const text = time ? `${noun} of ${setup} scheduled for ${time}.` : `${noun} requested for ${setup}.`;
  return done.release_when_deleted ? `${text} It is released when it is deleted.` : text;
}

/** The banner of a refusal by automation. `shown` are the fields that show, `rest` the messages of those that do not. */
export function refusalLines(e: ApiError, c: SubmitContext, shown: readonly FormField[], rest: readonly string[]): string[] {
  const fields = e.details?.fields ?? {};
  const labels = shown.filter((f) => Object.hasOwn(fields, f.key)).map((f) => f.label);
  const lines = [`${DEFAULT_REFUSAL} ${nothing(c)}${labels.length > 0 ? ` See ${listText(labels)} below.` : ""}`];
  if (e.message !== DEFAULT_REFUSAL && !Object.values(fields).includes(e.message)) lines.push(`Automation: ${e.message}`);
  return [...lines, ...rest];
}

export const unavailableText = (c: SubmitContext): string =>
  `Automation is unavailable. ${nothing(c)} Try again later${c.action === "deploy" ? `, or deploy ${c.justAcquired ? "it" : c.setup} yourself` : ""}.`;

/** No answer came. {brand} may have carried on, so this never says that nothing happened. */
export const lostText = ({ setup, change }: SubmitContext): string =>
  change
    ? `Cannot reach the server. Your change may have been made. Check ${setup} on the Setups page before you send it again.`
    : "Cannot reach the server. Your request may have been sent. You can send it again: if it was, you are told.";

/** The sentence that takes the place of the form when no answer can put things right, or undefined when one can. */
export function deadEnd(e: ApiError, { setup, change, justAcquired }: Pick<SubmitContext, "setup" | "change" | "justAcquired">): string | undefined {
  switch (e.code) {
    case "hold_ended":
      return `Your hold on ${setup} has ended. Nothing was requested.`;
    case "setup_not_held":
      return `${setup} is free now. Acquire it first.`;
    case "not_holder":
      return `You no longer hold ${setup}. Nothing was requested.`;
    case "request_open":
      return `${setup} already has an open request. Its status is on the Setups page.`;
    case "request_ended":
      return change ? "The scheduled request has already ended. Your change was not made." : undefined;
    case "conflict":
      // The API says which: for a change usually "The scheduled request has already started."
      return `${e.message} ${change ? "Your change was not made." : "Nothing was requested."}`;
    case "not_configured":
      return `Automated deployment is not turned on. Nothing was requested.${justAcquired ? ` You still hold ${setup}.` : ""}`;
    default:
      return undefined;
  }
}
