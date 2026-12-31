// SPDX-License-Identifier: MIT
// Every open request and the last ended one of each setup (UX 9.5, DEP-16), and Cancel or Close with a reason (DEP-12).
import { useRef, useState, type RefObject } from "react";
import { Alert, Badge, Button, Field, Input, Modal, Table, useToast, ZonedTime, formatDateTimeZone, type Column } from "../../components";
import type { UseApiResult } from "../../hooks/useApi";
import { formatDuration } from "../../lib/format";
import { plural } from "../../lib/team";
import shared from "../admin-shared/admin.module.css";
import { useAction } from "../admin-shared/useAction";
import { endRequest, type AutomationRequest } from "./api";
import styles from "./automation.module.css";
import { cancelledBy, requestStatus, requestTime, statusRank, statusTone } from "./wording";

type SortKey = "setup" | "holder" | "status" | "time";
const FILTER = "Filter by setup, person or status";
const isOpen = (r: AutomationRequest) => r.phase === "scheduled" || r.phase === "due" || r.phase === "in_progress";
const at = (r: AutomationRequest) => Date.parse(requestTime(r).iso);
const text = (a: string, b: string) => a.localeCompare(b, "en", { numeric: true, sensitivity: "base" });

const COMPARE: Record<SortKey, (a: AutomationRequest, b: AutomationRequest) => number> = {
  setup: (a, b) => text(a.setup_name, b.setup_name),
  holder: (a, b) => text(a.holder.name, b.holder.name),
  status: (a, b) => statusRank(a) - statusRank(b),
  time: (a, b) => at(a) - at(b),
};

export function RequestsCard({
  requests,
  off,
  onChanged,
  fallbackFocus,
}: {
  requests: UseApiResult<{ requests: AutomationRequest[] }>;
  /** The setting is Off: the card shows only when it has something to say. */
  off: boolean;
  onChanged: () => void;
  fallbackFocus: RefObject<HTMLElement>;
}) {
  const [sort, setSort] = useState<{ key: SortKey; dir: 1 | -1 }>({ key: "status", dir: 1 });
  const [filter, setFilter] = useState("");
  const [ending, setEnding] = useState<AutomationRequest>();
  const all = requests.data?.requests ?? [];
  if (off && all.length === 0 && !requests.error && !ending) return null;

  const q = filter.trim().toLowerCase();
  const rows = all
    .filter((r) => q === "" || [r.setup_name, r.holder.name, requestStatus(r)].some((x) => x.toLowerCase().includes(q)))
    .sort((a, b) => sort.dir * COMPARE[sort.key](a, b) || at(a) - at(b) || a.id - b.id);
  const header = (key: SortKey): Column<AutomationRequest>["sort"] => ({
    direction: sort.key !== key ? "none" : sort.dir === 1 ? "ascending" : "descending",
    onSort: () => setSort({ key, dir: sort.key === key && sort.dir === 1 ? -1 : 1 }),
  });

  return (
    <section className={shared.card} aria-label="Requests">
      <h2>Requests</h2>
      {requests.error ? (
        <>
          <Alert tone="error">{requests.error.message}</Alert>
          <div>
            <Button onClick={requests.reload}>Retry</Button>
          </div>
        </>
      ) : null}
      {requests.loading ? <p role="status">Loading requests…</p> : null}
      {requests.data ? (
        <>
          {all.length > 10 || filter !== "" ? (
            <div className={styles.filter}>
              <Input type="search" aria-label={FILTER} placeholder={FILTER} value={filter} onChange={(e) => setFilter(e.target.value)} />
            </div>
          ) : null}
          <p role="status" className="sr-only">
            {q === "" ? "" : `${plural(rows.length, "request")} shown.`}
          </p>
          <Table<AutomationRequest>
            label="Requests"
            rows={rows}
            rowKey={(r) => r.id}
            emptyMessage={q === "" ? "No requests yet." : "No requests match the filter."}
            columns={[
              { key: "setup", header: "Setup", sort: header("setup"), render: (r) => <span className={`${shared.name} ${styles.setup}`}>{r.setup_name}</span> },
              { key: "holder", header: "Held by", width: "160px", sort: header("holder"), render: (r) => r.holder.name },
              { key: "request", header: "Request", width: "104px", render: (r) => (r.action === "deploy" ? "Deploy" : "Undeploy") },
              { key: "status", header: "Status", width: "256px", sort: header("status"), render: (r) => <Status r={r} /> },
              { key: "time", header: "Time", width: "256px", sort: header("time"), render: (r) => <When r={r} /> },
              {
                key: "act",
                header: "",
                align: "right",
                width: "160px",
                nowrap: true,
                render: (r) =>
                  isOpen(r) ? (
                    <Button aria-label={`${endLabel(r)} for ${r.setup_name}`} onClick={() => setEnding(r)}>
                      {endLabel(r)}
                    </Button>
                  ) : null,
              },
            ]}
          />
        </>
      ) : null}
      {ending ? (
        <EndDialog key={ending.id} request={ending} fallbackFocus={fallbackFocus} onClose={() => setEnding(undefined)} onChanged={onChanged} />
      ) : null}
    </section>
  );
}

const endLabel = (r: AutomationRequest) => (r.phase === "scheduled" ? "Cancel request" : "Close request");

function Status({ r }: { r: AutomationRequest }) {
  const status = requestStatus(r);
  const below = r.phase === "cancelled" ? cancelledBy(r) : r.message;
  return (
    <>
      <Badge tone={statusTone(status)}>{status}</Badge>
      {below ? <div className={styles.message}>{below}</div> : null}
    </>
  );
}

function When({ r }: { r: AutomationRequest }) {
  const { iso, age } = requestTime(r);
  return (
    <>
      <ZonedTime iso={iso} />
      {age ? ` · ${formatDuration((Date.now() - Date.parse(iso)) / 1000)} ago` : ""}
    </>
  );
}

/** Cancel (a scheduled request) or Close (one that is starting or in progress). The holder sees the reason. */
function EndDialog({
  request: r,
  onClose,
  onChanged,
  fallbackFocus,
}: {
  request: AutomationRequest;
  onClose: () => void;
  onChanged: () => void;
  fallbackFocus: RefObject<HTMLElement>;
}) {
  const toast = useToast();
  const act = useAction();
  const [reason, setReason] = useState("");
  const [problem, setProblem] = useState<string>();
  const body = useRef<HTMLDivElement>(null);
  const cancel = r.phase === "scheduled";
  const what = `the ${r.action === "deploy" ? "deployment" : "undeploy"} of ${r.setup_name}`;

  const submit = async () => {
    const given = reason.trim();
    const wrong = given === "" ? "Enter a reason." : [...given].length > 500 ? "Use 500 characters or fewer." : undefined;
    if (wrong) {
      setProblem(wrong);
      body.current?.querySelector("input")?.focus();
      return;
    }
    setProblem(undefined);
    if (await act.run(() => endRequest(r.id, given))) {
      toast.push(`${cancel ? "Cancelled" : "Closed"} ${what}.`, "success");
      onClose();
    }
    onChanged();
  };
  const err = act.error;
  const atField = problem ?? (err?.field === "reason" ? err.message : undefined);
  return (
    <Modal
      open
      title={`${cancel ? "Cancel" : "Close"} ${what}?`}
      onClose={onClose}
      dismissOnBackdrop={false}
      busy={act.busy}
      fallbackFocus={fallbackFocus}
      footer={
        <>
          <Button variant="destructive" disabled={act.busy} onClick={() => void submit()}>
            {!cancel ? "Close request" : r.action === "deploy" ? "Cancel deployment" : "Cancel undeploy"}
          </Button>
          <Button disabled={act.busy} onClick={onClose}>
            Keep it
          </Button>
        </>
      }
    >
      <div ref={body} className={shared.region}>
        <p className={styles.lines}>
          {cancel
            ? `It will not run on ${formatDateTimeZone(r.run_at ?? r.updated_at)}. ${r.holder.name} keeps holding ${r.setup_name}.`
            : `This does not stop automation. ${r.holder.name} keeps holding ${r.setup_name} and can ask again.`}
        </p>
        <Field label="Reason (required)" hint="The holder sees it, and it is in the audit log." error={atField}>
          {(p) => (
            <Input
              {...p}
              aria-required
              value={reason}
              onChange={(e) => {
                setReason(e.target.value);
                setProblem(undefined);
                act.clear();
              }}
            />
          )}
        </Field>
        {err && !atField ? (
          <Alert tone="error">{err.code === "request_ended" ? "This request has already ended." : err.message}</Alert>
        ) : null}
      </div>
    </Modal>
  );
}
