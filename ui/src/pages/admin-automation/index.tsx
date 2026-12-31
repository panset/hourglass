// SPDX-License-Identifier: MIT
// Admin: automated deployment (UX 9). The setting, what is set up and what is missing, the requests, the testers and the
// latest calls. Every number and message is the API's.
import { useRef, useState, type FormEvent, type ReactNode } from "react";
import { Alert, AppLink, Badge, Button, ConfirmDialog, Field, Input, Table, useToast, ZonedTime, type BadgeTone } from "../../components";
import { useApi } from "../../hooks/useApi";
import { POLL_INTERVAL_MS } from "../../hooks/usePolling";
import { plural } from "../../lib/team";
import { useBrand } from "../../shell/brand";
import { useSession } from "../../shell/session";
import shared from "../admin-shared/admin.module.css";
import { useAction } from "../admin-shared/useAction";
import {
  addTester,
  getAutomation,
  listRequests,
  removeTester,
  setMode,
  type AutomationCall,
  type AutomationMode,
  type AutomationStatus,
  type AutomationTester,
} from "./api";
import styles from "./automation.module.css";
import { RequestsCard } from "./RequestsCard";
import { TestRequestDialog } from "./TestRequestDialog";
import { callName, callOutcome, missingText, notDelivered } from "./wording";

export default function Page() {
  const brand = useBrand();
  const status = useApi(getAutomation, [], { pollMs: POLL_INTERVAL_MS });
  const requests = useApi(listRequests, [], { pollMs: POLL_INTERVAL_MS });
  const [testing, setTesting] = useState(false);
  const heading = useRef<HTMLHeadingElement>(null);
  const s = status.data;
  const failed = status.error ? (
    <>
      <Alert tone="error">{status.error.message}</Alert>
      <div>
        <Button onClick={status.reload}>Retry</Button>
      </div>
    </>
  ) : null;

  return (
    <div className="page">
      <div className={shared.region}>
        <h1 ref={heading} tabIndex={-1}>
          Automation
        </h1>
        <p className={shared.note}>Developers can ask automation to deploy and undeploy the setups they hold.</p>
      </div>
      {status.loading ? <p role="status">Loading automation…</p> : null}
      {failed}
      {s ? (
        <>
          {s.mode !== "off" && !s.receiver.configured ? (
            <Alert tone="warning">
              No receiver is configured, so nobody can use automated deployment. Add it back to the config file and restart{" "}
              {brand.name}. Requests already open can still finish or be cancelled.
            </Alert>
          ) : null}
          <ModeCard status={s} onChanged={status.reload} />
          <Checklist status={s} onTest={() => setTesting(true)} />
          <RequestsCard requests={requests} off={s.mode === "off"} onChanged={requests.reload} fallbackFocus={heading} />
          {s.mode !== "on" ? <Testers status={s} onChanged={status.reload} /> : null}
          {s.mode !== "off" || s.calls.length > 0 ? <Calls calls={s.calls} /> : null}
        </>
      ) : null}
      {testing ? <TestRequestDialog onClose={() => setTesting(false)} onSent={status.reload} fallbackFocus={heading} /> : null}
    </div>
  );
}

const MODES: { mode: AutomationMode; label: string; hint: string; done: string }[] = [
  { mode: "off", label: "Off", hint: "Nobody sees Deploy or Undeploy.", done: "Automated deployment is off." },
  { mode: "testing", label: "Testing", hint: "Only testers see and use it. Their requests are real.", done: "Automated deployment is in testing." },
  { mode: "on", label: "On for everyone", hint: "Everyone who can acquire setups sees and uses it.", done: "Automated deployment is on for everyone." },
];

/** The question before a change that gives everyone the feature or takes it from everyone; undefined when there is none. */
function modeQuestion(s: AutomationStatus, to: AutomationMode): { title: string; body: string; button: string } | undefined {
  if (to === "on")
    return {
      title: "Turn on automated deployment for everyone?",
      body: `Everyone who can acquire setups sees Deploy and Undeploy from their next page refresh.${
        s.last_test?.outcome === "accepted" ? "" : " No test request has been accepted yet."
      }`,
      button: "Turn on for everyone",
    };
  if (s.mode !== "on") return undefined;
  if (to === "testing")
    return {
      title: "Go back to testing?",
      body:
        s.testers.length === 0
          ? "Nobody has Deploy and Undeploy until you add testers. Requests already open run to their end."
          : `Everyone except the ${plural(s.testers.length, "tester")} loses Deploy and Undeploy. Requests already open run to their end.`,
      button: "Go back to testing",
    };
  return {
    title: "Turn off automated deployment?",
    body: "Nobody can ask for a deployment. Requests already open run to their end.",
    button: "Turn off",
  };
}

function ModeCard({ status: s, onChanged }: { status: AutomationStatus; onChanged: () => void }) {
  const toast = useToast();
  const act = useAction();
  // Undefined follows the setting in force, so a refresh never resets a choice and a choice never hides a change.
  const [choice, setChoice] = useState<AutomationMode>();
  const [asking, setAsking] = useState(false);
  const group = useRef<HTMLFieldSetElement>(null);
  const chosen = choice ?? s.mode;
  const missing = s.mode === "off" ? missingText(s) : undefined;
  const question = modeQuestion(s, chosen);

  const apply = async () => {
    const ok = await act.run(() => setMode(chosen));
    setAsking(false);
    if (ok) toast.push(MODES.find((m) => m.mode === chosen)!.done, "success");
    setChoice(undefined);
    onChanged();
    // "Apply" is gone: keep the focus in the group.
    group.current?.querySelector<HTMLInputElement>("input:checked")?.focus();
  };

  return (
    <section className={shared.card} aria-label="Who can use automated deployment">
      <h2>Who can use automated deployment</h2>
      {act.error ? <Alert tone="error">{act.error.message}</Alert> : null}
      <fieldset ref={group} className={styles.modes}>
        <legend className="sr-only">Who can use automated deployment</legend>
        {MODES.map((m) => (
          <label key={m.mode} className={styles.mode}>
            <input
              type="radio"
              name="automation-mode"
              checked={chosen === m.mode}
              disabled={act.busy || (missing !== undefined && m.mode !== "off")}
              onChange={() => {
                act.clear();
                setChoice(m.mode === s.mode ? undefined : m.mode);
              }}
            />
            <span>{m.label}</span>
            <span className={shared.sub}>{m.hint}</span>
          </label>
        ))}
      </fieldset>
      {missing ? <p className={shared.note}>{missing}</p> : null}
      {chosen === "testing" && s.mode !== "on" && s.testers.length === 0 ? <Alert tone="warning">No testers yet. Add one below.</Alert> : null}
      {chosen !== s.mode ? (
        <div>
          <Button variant="primary" disabled={act.busy} onClick={() => (question ? setAsking(true) : void apply())}>
            Apply
          </Button>
        </div>
      ) : null}
      <ConfirmDialog
        open={asking && question !== undefined}
        title={question?.title ?? ""}
        confirmLabel={question?.button ?? ""}
        busy={act.busy}
        onConfirm={() => void apply()}
        onCancel={() => setAsking(false)}
      >
        {question?.body}
      </ConfirmDialog>
    </section>
  );
}

function Item({ name, badge, tone, children, action }: { name: string; badge: string; tone: BadgeTone; children?: ReactNode; action?: ReactNode }) {
  return (
    <li className={styles.item} aria-label={name}>
      <div className={styles.itemName}>
        <span className={shared.name}>{name}</span>
        <Badge tone={tone}>{badge}</Badge>
      </div>
      <div className={styles.itemText}>{children}</div>
      <div>{action}</div>
    </li>
  );
}

function Checklist({ status: s, onTest }: { status: AutomationStatus; onTest: () => void }) {
  const brand = useBrand();
  const { form, receiver, service_accounts: accounts } = s;
  return (
    <section className={shared.card} aria-label="Checklist">
      <h2>Checklist</h2>
      <ul className={styles.checklist}>
        {form.saved ? (
          <Item name="Form" badge="Ready" tone="green" action={<AppLink to="/admin/automation/form">Edit form</AppLink>}>
            {plural(form.field_count, "field")}
            {form.updated_at ? (
              <>
                , saved <ZonedTime iso={form.updated_at} />
              </>
            ) : null}
            .
          </Item>
        ) : (
          <Item name="Form" badge="Missing" tone="amber" action={<AppLink to="/admin/automation/form">Create form</AppLink>}>
            No form is saved.
          </Item>
        )}
        {receiver.configured ? (
          <Item name="Receiver" badge="Ready" tone="green">
            Hook: {receiver.name}, from the config file.
          </Item>
        ) : (
          <Item name="Receiver" badge="Missing" tone="amber">
            No hook is marked as the receiver. Set <code>deployment_requests: true</code> on one webhook in the config file and restart{" "}
            {brand.name}.
          </Item>
        )}
        {accounts.length > 0 ? (
          <Item name="Service account" badge="Ready" tone="green">
            {accounts.map((a) => a.name).join(", ")} can read requests and report on them.
          </Item>
        ) : (
          <Item name="Service account" badge="Missing" tone="amber" action={<AppLink to="/admin/service-accounts">Service accounts</AppLink>}>
            No enabled account holds both <code>deployment_requests:read</code> and <code>deployment_requests:write</code>. Add them to
            automation's account.
          </Item>
        )}
        <TestItem status={s} onTest={onTest} />
        {s.provider_configured ? null : (
          <Item name="Deployment reports" badge="Missing" tone="amber">
            No provider is configured, so no setup is ever reported deployed and Undeploy is never offered. Configure a provider in the
            config file and restart {brand.name}.
          </Item>
        )}
      </ul>
      <p className={shared.note}>Results and calls are kept for 90 days.</p>
    </section>
  );
}

function TestItem({ status: s, onTest }: { status: AutomationStatus; onTest: () => void }) {
  const t = s.last_test;
  const missing = missingText(s);
  const [badge, tone]: [string, BadgeTone] = !t
    ? ["Not sent", "grey"]
    : t.outcome === "accepted"
      ? ["Accepted", "green"]
      : [t.outcome === "refused" ? "Refused" : "Not delivered", "amber"];
  const why = t?.outcome === "not_delivered" ? notDelivered(t.reason, t.message) : undefined;
  return (
    <Item name="Test request" badge={badge} tone={tone} action={missing ? null : <Button onClick={onTest}>Send a test request</Button>}>
      {t ? (
        <>
          <ZonedTime iso={t.at} />.{t.outcome === "refused" && t.message ? ` Automation: ${t.message}` : ""}
          {why ? ` ${why.text} ${why.advice}` : ""}
          {t.outcome === "accepted" && s.form.updated_at && Date.parse(t.at) < Date.parse(s.form.updated_at)
            ? " The form was changed after that. Send another."
            : ""}
          {missing ? ` ${missing}` : ""}
        </>
      ) : (
        (missing ?? "Send one to check that automation answers.")
      )}
    </Item>
  );
}

function Testers({ status: s, onChanged }: { status: AutomationStatus; onChanged: () => void }) {
  const session = useSession();
  const toast = useToast();
  const add = useAction();
  const remove = useAction();
  const [email, setEmail] = useState("");
  const box = useRef<HTMLDivElement>(null);
  const focusBox = () => box.current?.querySelector("input")?.focus();

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (add.busy) return;
    let added: AutomationTester | undefined;
    if (await add.run(async () => (added = await addTester(email.trim())))) {
      toast.push(`${added!.name} is now a tester.`, "success");
      setEmail("");
      onChanged();
    }
    focusBox();
  };
  const drop = async (t: AutomationTester) => {
    if (await remove.run(() => removeTester(t.id))) toast.push(`${t.name} is no longer a tester.`, "success");
    onChanged();
    focusBox();
  };

  return (
    <section className={shared.card} aria-label="Testers">
      <h2>Testers</h2>
      {s.mode === "testing" ? (
        <p className={styles.lines}>
          Testers' requests so far: {s.tester_requests.completed} completed, {s.tester_requests.failed} failed.
        </p>
      ) : null}
      {remove.error ? <Alert tone="error">{remove.error.message}</Alert> : null}
      <Table<AutomationTester>
        label="Testers"
        rows={s.testers}
        rowKey={(t) => t.id}
        emptyMessage="No testers yet."
        columns={[
          {
            key: "person",
            header: "Person",
            render: (t) => (
              <>
                <div>
                  <span className={shared.name}>{t.name}</span>
                  {t.id === session.user_id ? <span className={shared.sub}> (you)</span> : null}
                </div>
                <div className={shared.sub}>{t.email}</div>
              </>
            ),
          },
          {
            key: "act",
            header: "",
            align: "right",
            render: (t) => (
              <Button disabled={remove.busy} aria-label={`Remove ${t.name} from testers`} onClick={() => void drop(t)}>
                Remove
              </Button>
            ),
          },
        ]}
      />
      <form className={styles.testerForm} noValidate onSubmit={(e) => void submit(e)}>
        <div ref={box}>
          <Field label="Sign-in email" error={add.error?.message}>
            {(p) => (
              <div className={styles.testerRow}>
                <Input
                  {...p}
                  type="email"
                  autoComplete="off"
                  value={email}
                  onChange={(e) => {
                    setEmail(e.target.value);
                    add.clear();
                  }}
                />
                <Button type="submit" disabled={add.busy}>
                  Add
                </Button>
              </div>
            )}
          </Field>
        </div>
      </form>
    </section>
  );
}

function Calls({ calls }: { calls: AutomationCall[] }) {
  return (
    <section className={shared.card} aria-label="Latest calls">
      <h2>Latest calls</h2>
      <Table<AutomationCall>
        label="Latest calls"
        rows={calls}
        rowKey={(c) => c.id}
        emptyMessage="No calls yet."
        columns={[
          { key: "time", header: "Time", nowrap: true, render: (c) => <ZonedTime iso={c.at} /> },
          { key: "call", header: "Call", nowrap: true, render: callName },
          { key: "setup", header: "Setup", render: (c) => c.setup ?? "" },
          { key: "by", header: "By", render: (c) => c.by ?? "" },
          {
            key: "outcome",
            header: "Outcome",
            render: (c) => <span className={`${styles.outcome} ${c.outcome === "not_delivered" ? styles.bad : ""}`}>{callOutcome(c)}</span>,
          },
        ]}
      />
    </section>
  );
}
