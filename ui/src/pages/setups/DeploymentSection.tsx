// SPDX-License-Identifier: MIT
// The Deployment section of the details dialog (UX 6.1 and 6.5): where the hold's latest request stands, what was asked and
// what automation made of it. Phase, message and time come with the list; the answers are read from the request itself.
import { useId, type ReactNode } from "react";
import { Alert, Badge, Button, formatDateTimeZone, ZonedTime, type BadgeTone } from "../../components";
import { useApi } from "../../hooks/useApi";
import { formatDuration } from "../../lib/format";
import { elapsedSince, type Setup } from "../usage/holdApi";
import { getDeploymentRequest, type DeploymentRequest, type RowRequest } from "./deploymentApi";
import styles from "./setups.module.css";

const STATUS: Record<RowRequest["phase"], [text: string, tone: BadgeTone]> = {
  scheduled: ["Scheduled", "grey"],
  due: ["Starting", "grey"],
  in_progress: ["In progress", "grey"],
  succeeded: ["Succeeded", "grey"],
  failed: ["Failed", "red"],
  cancelled: ["Cancelled", "grey"],
};

function cancelledBy(r: RowRequest, note: string | undefined): string | undefined {
  switch (r.end_reason) {
    case "holder":
      return "By you";
    case "admin":
      return note ? `By an admin: ${note}` : "By an admin";
    case "hold_releasing":
      return "Because you asked to release the setup";
    default:
      return undefined;
  }
}

/** What the holder can expect or do now, when there is something to say. */
function advice(setup: string, r: RowRequest, canDeploy: boolean): string | undefined {
  switch (r.phase) {
    case "scheduled":
      return r.can_change ? undefined : "This request can no longer be changed. It still runs at its time.";
    case "due":
      return r.overdue
        ? "Automation has not started this. You can cancel it and ask again, or tell your admin."
        : "If automation does not start this within 10 minutes, it turns to Overdue and you can cancel it.";
    case "in_progress":
      return "A request that automation has started cannot be cancelled. If it has stopped, ask an admin to close it.";
    case "failed":
      if (r.action === "undeploy") return `Nothing was released. You still hold ${setup}.`;
      return canDeploy ? `You still hold ${setup}. Deploy again, or release it on the Setups page.` : undefined;
    case "succeeded":
      return r.action === "undeploy" && r.release_when_deleted && !r.confirmed ? `${setup} is released when it is no longer reported deployed.` : undefined;
    default:
      return undefined;
  }
}

/** One answer under the label it was submitted with. A secret says only whether one was given (DEP-5). */
function answerText(f: DeploymentRequest["fields"][number], r: DeploymentRequest): ReactNode {
  const a = r.answers[f.key];
  if (f.type === "secret") return a?.secret_given ? "Given" : "Automation's default";
  const said =
    a?.checked !== undefined
      ? a.checked ? "Yes" : "No"
      : a?.preset
        ? (f.presets?.find((p) => p.key === a.preset)?.label ?? a.preset)
        : a?.choice || a?.text || "No answer";
  const resolved = r.status?.resolved[f.key];
  if (!resolved || resolved === said) return said;
  return (
    <>
      {resolved} <span className={styles.upToNote}>({said})</span>
    </>
  );
}

const Row = ({ label, children }: { label: string; children: ReactNode }) => (
  <>
    <dt>{label}</dt>
    <dd>{children}</dd>
  </>
);

/** Mount it with the request's id as its key: the answers of one request never stand under another. */
export function DeploymentSection({ setup: s, request: r, autoFocus }: { setup: Setup; request: RowRequest; autoFocus: boolean }) {
  // Read again when the phase or the time of the update changes; the earlier answers stay in view meanwhile.
  const stored = useApi(() => getDeploymentRequest(r.id), [r.phase, r.updated_at]);
  const answersId = useId();
  const full = stored.data;
  const deploy = r.action === "deploy";
  const [status, tone] = r.phase === "due" && r.overdue ? (["Overdue", "amber"] as const) : STATUS[r.phase];
  const wasDue = r.phase === "due" ? (r.run_at ?? (r.overdue ? full?.due_at : null)) : null;
  const reported = r.phase === "in_progress" || r.phase === "succeeded" || r.phase === "failed";
  const cancelled = r.phase === "cancelled" ? cancelledBy(r, full?.end_note) : undefined;
  const sentence = advice(s.name, r, !!s.automation?.can_deploy);

  return (
    <>
      <h3 tabIndex={-1} data-autofocus={autoFocus ? "" : undefined}>
        Deployment
      </h3>
      <dl className={styles.panelList}>
        <Row label="Request">{deploy ? "Deploy" : "Undeploy"}</Row>
        <Row label="Status">
          <span role="status">
            <Badge tone={tone}>{status}</Badge>
          </span>
        </Row>
        {r.phase === "scheduled" && r.run_at ? (
          <Row label="Starts">
            {formatDateTimeZone(r.run_at)}, in {formatDuration((Date.parse(r.run_at) - Date.now()) / 1000)}
          </Row>
        ) : null}
        {wasDue ? (
          <Row label="Was due">
            <ZonedTime iso={wasDue} />
          </Row>
        ) : null}
        {reported ? (
          <Row label="From automation">
            {r.message ? <div>{r.message}</div> : null}
            <div className={styles.upToNote}>{r.phase === "in_progress" ? `updated ${elapsedSince(r.updated_at)} ago` : <ZonedTime iso={r.updated_at} />}</div>
          </Row>
        ) : null}
        {cancelled ? <Row label="Cancelled">{cancelled}</Row> : null}
        {full ? (
          <Row label="Requested">
            <ZonedTime iso={full.created_at} />
          </Row>
        ) : null}
        {!deploy ? <Row label="After it is deleted">{r.release_when_deleted ? `Release ${s.name}` : `Keep holding ${s.name}`}</Row> : null}
      </dl>
      {deploy && stored.loading && !full ? <p role="status">Loading the answers…</p> : null}
      {deploy && full && full.fields.length > 0 ? (
        <>
          <p id={answersId} className={styles.panelNote}>
            Answers
          </p>
          <dl className={styles.panelList} aria-labelledby={answersId}>
            {full.fields.map((f) => (
              <Row key={f.key} label={f.label}>
                {answerText(f, full)}
              </Row>
            ))}
          </dl>
        </>
      ) : null}
      {stored.error ? (
        <>
          <Alert tone="error">{deploy ? "Could not load the answers." : stored.error.message}</Alert>
          <div>
            <Button onClick={stored.reload}>Retry</Button>
          </div>
        </>
      ) : null}
      {sentence ? <p>{sentence}</p> : null}
    </>
  );
}
