// SPDX-License-Identifier: MIT
// Admin: the deployment form (UX 10, DEP-2). The page holds an unsaved copy; "Save form" sends all of it with the revision
// it was made from, and the server refuses it when the form was saved since. The page does not refresh by itself.
import { useCallback, useEffect, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  Alert,
  AppLink,
  Button,
  ConfirmDialog,
  DeploymentFields,
  Modal,
  Table,
  useDeploymentForm,
  useToast,
  WHEN_NOW,
  WhenFields,
  type FormField,
} from "../../components";
import { useApi } from "../../hooks/useApi";
import { askBeforeLeaving, useLeaveGuard } from "../../shell/leaveGuard";
import shared from "../admin-shared/admin.module.css";
import { useAction } from "../admin-shared/useAction";
import { getAutomation, getForm, saveForm, type AutomationStatus, type DeploymentForm } from "./api";
import styles from "./automation.module.css";
import { FieldDialog } from "./FieldDialog";
import {
  conditionText,
  MAX_FIELDS,
  newId,
  newValueNote,
  normal,
  refusedPlace,
  replaceField,
  rowsOf,
  sameForm,
  typeText,
  type Problems,
  type Row,
} from "./formModel";
import { TestRequestDialog } from "./TestRequestDialog";

const AUTOMATION = "/admin/automation";

export default function Page() {
  const loaded = useApi(() => Promise.all([getForm(), getAutomation()]));
  if (loaded.data) return <Editor saved={loaded.data[0]} status={loaded.data[1]} />;
  return (
    <div className="page">
      <AppLink to={AUTOMATION} className={styles.back}>
        Automation
      </AppLink>
      <h1>Deployment form</h1>
      {loaded.loading ? (
        <p role="status">Loading the form…</p>
      ) : (
        <>
          <Alert tone="error">{loaded.error?.message ?? "Could not load the form."}</Alert>
          <div>
            <Button onClick={loaded.reload}>Retry</Button>
          </div>
        </>
      )}
    </div>
  );
}

type Dialog = { kind: "field"; row?: Row } | { kind: "preview" } | { kind: "test" } | { kind: "load" } | { kind: "leave"; to: string };

function Editor({ saved: first, status }: { saved: DeploymentForm; status: AutomationStatus }) {
  const toast = useToast();
  const navigate = useNavigate();
  const [saved, setSaved] = useState(first);
  const [rows, setRows] = useState<Row[]>(() => rowsOf(first.fields));
  const [dialog, setDialog] = useState<Dialog>();
  const [conflict, setConflict] = useState(false);
  const [refused, setRefused] = useState<{ id: number; problems: Problems }>();
  const [note, setNote] = useState("");
  const [spoken, setSpoken] = useState("");
  const [moved, setMoved] = useState<{ id: number; up: boolean }>();
  const save = useAction();
  const load = useAction();
  const heading = useRef<HTMLHeadingElement>(null);
  const banner = useRef<HTMLDivElement>(null);
  const table = useRef<HTMLDivElement>(null);

  const fields = rows.map((r) => r.field);
  const dirty = !sameForm(fields, saved.fields);
  const exists = saved.revision > 0;
  const close = () => setDialog(undefined);

  const askToLeave = useCallback((to: string) => setDialog({ kind: "leave", to }), []);
  useLeaveGuard(dirty, askToLeave);
  useEffect(() => {
    if (conflict) banner.current?.focus();
  }, [conflict]);
  // The row moved in the page, which drops the focus: put it back on the pressed button, or on the other one at an end.
  useEffect(() => {
    if (!moved) return;
    const button = (dir: string) => table.current?.querySelector<HTMLButtonElement>(`[data-move="${moved.id}:${dir}"]`);
    const pressed = button(moved.up ? "up" : "down");
    (pressed?.disabled ? button(moved.up ? "down" : "up") : pressed)?.focus();
  }, [moved]);

  const move = (index: number, up: boolean) => {
    const to = index + (up ? -1 : 1);
    const next = [...rows];
    const [row] = next.splice(index, 1);
    next.splice(to, 0, row!);
    setRows(next);
    setMoved({ id: row!.id, up });
    setSpoken(`${row!.field.label} moved to position ${to + 1} of ${rows.length}.`);
  };

  const fieldDone = (row: Row | undefined, field: FormField) => {
    const next = row ? replaceField(rows, row, field) : [...rows, { id: newId(), field }];
    setRows(next);
    setNote(row ? newValueNote(row, field, next) : "");
    if (row && refused?.id === row.id) setRefused(undefined);
    close();
  };
  const fieldDeleted = (row: Row) => {
    setRows(rows.filter((r) => r.id !== row.id));
    setNote("");
    if (refused?.id === row.id) setRefused(undefined);
    toast.push(`${row.field.label} removed. Save the form to apply.`, "success");
    close();
  };

  const adopt = (form: DeploymentForm, next: Row[]) => {
    setSaved(form);
    setRows(next);
    setNote("");
    setRefused(undefined);
    heading.current?.focus();
  };
  const submit = async () => {
    setRefused(undefined);
    await save.run(async () => {
      try {
        const form = await saveForm({ revision: saved.revision, fields });
        toast.push("Form saved.", "success");
        adopt(form, form.fields.map((f, i) => ({ id: rows[i]?.id ?? newId(), field: normal(f), savedKey: f.key })));
      } catch (e) {
        const { code, field, message } = e as { code?: string; field?: string; message: string };
        if (code === "form_changed") {
          setConflict(true);
          return;
        }
        const place = refusedPlace(field);
        const row = place && rows[place.index];
        if (row) setRefused({ id: row.id, problems: { [place.at]: message } });
        throw e;
      }
    });
  };
  const loadSaved = async () => {
    close();
    await load.run(async () => {
      const form = await getForm();
      setConflict(false);
      save.clear();
      adopt(form, rowsOf(form.fields));
      setSpoken("The saved form is loaded.");
    });
  };

  return (
    <div className="page">
      <AppLink to={AUTOMATION} className={styles.back} onClick={(e) => askBeforeLeaving(e, AUTOMATION)}>
        Automation
      </AppLink>
      <div className={shared.region}>
        <div className={shared.titleRow}>
          <h1 ref={heading} tabIndex={-1}>
            Deployment form
          </h1>
          <div className={shared.titleRight}>
            {dirty ? <span className={shared.dirty}>Unsaved changes</span> : null}
            <Button onClick={() => setDialog({ kind: "preview" })}>Preview</Button>
            {exists && status.receiver.configured ? (
              <>
                <Button disabled={dirty} aria-describedby={dirty ? "test-reason" : undefined} onClick={() => setDialog({ kind: "test" })}>
                  Send a test request
                </Button>
                {dirty ? (
                  <span id="test-reason" className={shared.sub}>
                    Save the form to test it
                  </span>
                ) : null}
              </>
            ) : null}
            <Button variant="primary" disabled={save.busy || conflict || (exists && !dirty)} onClick={() => void submit()}>
              Save form
            </Button>
          </div>
        </div>
        <p className={shared.note}>
          Developers fill this in to ask for a deployment.
          {status.mode === "off" ? "" : " Saved changes reach everyone who has the feature at once."}
        </p>
      </div>

      {conflict ? (
        <div ref={banner} tabIndex={-1}>
          <Alert tone="error">
            <div className={styles.bannerRow}>
              {load.error ? (
                <>
                  <span>{load.error.message}</span>
                  <Button disabled={load.busy} onClick={() => void loadSaved()}>
                    Retry
                  </Button>
                </>
              ) : (
                <>
                  <span>
                    The saved form has changed since you opened it. Your changes are not saved. Load the saved form and make them again.
                  </span>
                  <Button disabled={load.busy} onClick={() => setDialog({ kind: "load" })}>
                    Load the saved form
                  </Button>
                </>
              )}
            </div>
          </Alert>
        </div>
      ) : save.error ? (
        <Alert tone="error">{save.error.message}</Alert>
      ) : null}

      <div className={shared.region}>
        <h2>Fields</h2>
        <p role="status" className="sr-only">
          {spoken}
        </p>
        <div role="status" className={note ? shared.note : "sr-only"}>
          {note}
        </div>
        <div ref={table}>
          <Table<Row>
            label="Fields"
            rows={rows}
            rowKey={(r) => r.id}
            emptyMessage="No fields yet. You can save an empty form: developers then choose only when to deploy."
            columns={[
              {
                key: "field",
                header: "Field",
                render: ({ id, field }) => (
                  <>
                    <div className={shared.name}>{field.label}</div>
                    <div className={`${shared.sub} ${styles.mono}`}>{field.key}</div>
                    {refused?.id === id ? <div className={styles.bad}>Check this field</div> : null}
                  </>
                ),
              },
              { key: "type", header: "Type", render: ({ field }) => typeText(field) },
              { key: "required", header: "Required", render: ({ field }) => (field.required ? "Yes" : "") },
              { key: "shown", header: "Shown", render: ({ field }) => conditionText(field, rows) ?? "Always" },
              {
                key: "act",
                header: "",
                align: "right",
                nowrap: true,
                render: (row) => {
                  const i = rows.indexOf(row);
                  const { label } = row.field;
                  return (
                    <div className={shared.rowEnd} style={{ flexWrap: "nowrap" }}>
                      <Button data-move={`${row.id}:up`} disabled={i === 0} aria-label={`Move ${label} up`} onClick={() => move(i, true)}>
                        Up
                      </Button>
                      <Button
                        data-move={`${row.id}:down`}
                        disabled={i === rows.length - 1}
                        aria-label={`Move ${label} down`}
                        onClick={() => move(i, false)}
                      >
                        Down
                      </Button>
                      <Button aria-label={`Edit ${label}`} onClick={() => setDialog({ kind: "field", row })}>
                        Edit
                      </Button>
                    </div>
                  );
                },
              },
            ]}
          />
        </div>
        {rows.length >= MAX_FIELDS ? (
          <p className={shared.note}>A form has at most {MAX_FIELDS} fields.</p>
        ) : (
          <div>
            <Button onClick={() => setDialog({ kind: "field" })}>Add field</Button>
          </div>
        )}
      </div>

      {dialog?.kind === "field" ? (
        <FieldDialog
          rows={rows}
          row={dialog.row}
          refused={dialog.row && refused?.id === dialog.row.id ? refused.problems : undefined}
          onDone={(f) => fieldDone(dialog.row, f)}
          onDelete={() => fieldDeleted(dialog.row!)}
          onClose={close}
          fallbackFocus={heading}
        />
      ) : null}
      {dialog?.kind === "preview" ? <Preview fields={fields} onClose={close} /> : null}
      {dialog?.kind === "test" ? <TestRequestDialog onClose={close} onSent={() => undefined} fallbackFocus={heading} /> : null}
      <ConfirmDialog
        open={dialog?.kind === "load"}
        title="Load the saved form?"
        confirmLabel="Load the saved form"
        cancelLabel="Stay"
        destructive
        onConfirm={() => void loadSaved()}
        onCancel={close}
      >
        Your changes to the form are lost.
      </ConfirmDialog>
      <ConfirmDialog
        open={dialog?.kind === "leave"}
        title="Leave without saving?"
        confirmLabel="Leave"
        cancelLabel="Stay"
        destructive
        onConfirm={() => {
          if (dialog?.kind === "leave") navigate(dialog.to);
        }}
        onCancel={close}
      >
        Your changes to the form are lost.
      </ConfirmDialog>
    </div>
  );
}

/** The Deploy dialog's form, drawn from the unsaved list. Nothing in it is sent. */
function Preview({ fields: now, onClose }: { fields: readonly FormField[]; onClose: () => void }) {
  const [fields] = useState(now);
  const form = useDeploymentForm(fields);
  const [when, setWhen] = useState(WHEN_NOW);
  return (
    <Modal open title="Preview: Deploy" onClose={onClose} footer={<Button onClick={onClose}>Close</Button>}>
      <div className={shared.region}>
        <p className={shared.note}>This is what a developer sees. Nothing is sent.</p>
        <DeploymentFields form={form} />
        <WhenFields value={when} onChange={setWhen} />
      </div>
    </Modal>
  );
}
