// SPDX-License-Identifier: MIT
// Add or edit one field of the deployment form (UX 10.3 to 10.5). It changes the page's unsaved list only.
import { useEffect, useRef, useState, type RefObject } from "react";
import { Alert, Button, Field, Input, listText, Modal, Select, type FormField } from "../../components";
import fieldStyles from "../../components/Field.module.css";
import { useBrand } from "../../shell/brand";
import shared from "../admin-shared/admin.module.css";
import styles from "./automation.module.css";
import {
  choicesOf,
  controllers,
  controlValues,
  dependants,
  draftOf,
  fieldOf,
  fieldProblems,
  keyFrom,
  newId,
  type Draft,
  type Problems,
  type Row,
} from "./formModel";

const TYPES: { type: FormField["type"]; label: string }[] = [
  { type: "text", label: "Text" },
  { type: "choice", label: "Choice" },
  { type: "secret", label: "Secret" },
  { type: "checkbox", label: "Checkbox" },
];
/** The places with a control that shows its message; any other message of the server goes above the fields. */
const PLACES = new Set(["label", "key", "type", "choices", "default", "help", "on", "anyOf"]);

export interface FieldDialogProps {
  rows: readonly Row[];
  /** The field to edit; undefined adds one. */
  row?: Row;
  /** What the server said about this field when it refused the last save. */
  refused?: Problems;
  onDone: (field: FormField) => void;
  onDelete: () => void;
  onClose: () => void;
  fallbackFocus: RefObject<HTMLElement>;
}

export function FieldDialog({ rows, row, refused, onDone, onDelete, onClose, fallbackFocus }: FieldDialogProps) {
  const brand = useBrand();
  const [d, setDraft] = useState<Draft>(() => draftOf(row?.field));
  const [keyEdited, setKeyEdited] = useState(row !== undefined);
  const [problems, setProblems] = useState<Problems>(refused ?? {});
  const [blocked, setBlocked] = useState<string>();
  const [checks, setChecks] = useState(0);
  const body = useRef<HTMLDivElement>(null);
  // After a refused press, focus the first control in error.
  useEffect(() => {
    if (checks > 0) body.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
  }, [checks]);

  /** Changes the draft and drops the messages of the places it touches. */
  const edit = (change: Partial<Draft>, ...places: string[]) => {
    setDraft((was) => ({ ...was, ...change }));
    setBlocked(undefined);
    setProblems((was) =>
      Object.fromEntries(Object.entries(was).filter(([at]) => !places.some((p) => at === p || at.startsWith(`${p}:`)))),
    );
  };

  const done = () => {
    const found = fieldProblems(d, rows, row);
    setProblems(found);
    if (Object.keys(found).length > 0) setChecks((n) => n + 1);
    else onDone(fieldOf(d));
  };
  const remove = () => {
    const others = dependants(rows, row!.field.key).map((r) => r.field.label);
    if (others.length === 0) return onDelete();
    const one = others.length === 1;
    setBlocked(
      `${listText(others)} ${one ? "shows" : "show"} only for some answers to ${row!.field.label}. Change or delete ${one ? "it" : "them"} first.`,
    );
  };

  const choices = [...new Set(choicesOf(d))];
  const possible = controllers(rows, row?.id);
  const on = possible.find((r) => r.field.key === d.on);
  const keyChanged = row?.savedKey !== undefined && d.key.trim() !== row.savedKey;
  const elsewhere = Object.entries(problems)
    .filter(([at]) => !PLACES.has(at) && !at.startsWith("preset:"))
    .map(([, message]) => message);

  return (
    <Modal
      open
      title={row ? `Edit field: ${row.field.label}` : "Add field"}
      onClose={onClose}
      dismissOnBackdrop={false}
      fallbackFocus={fallbackFocus}
      footer={
        <>
          <Button variant="primary" onClick={done}>
            {row ? "Update field" : "Add field"}
          </Button>
          <Button onClick={onClose}>Cancel</Button>
          {row ? (
            <Button variant="destructive" onClick={remove}>
              Delete field
            </Button>
          ) : null}
        </>
      }
    >
      <div ref={body} className={shared.region}>
        {blocked ? <Alert tone="error">{blocked}</Alert> : null}
        {elsewhere.map((m) => (
          <Alert key={m} tone="error">
            {m}
          </Alert>
        ))}
        <Field label="Label" error={problems.label}>
          {(p) => (
            <Input
              {...p}
              value={d.label}
              onChange={(e) =>
                keyEdited ? edit({ label: e.target.value }, "label") : edit({ label: e.target.value, key: keyFrom(e.target.value) }, "label", "key")
              }
            />
          )}
        </Field>
        <Field
          label="Key"
          hint={keyChanged ? "Automation must expect the new key too." : "Automation receives the answer under this key."}
          error={problems.key}
        >
          {(p) => (
            <Input
              {...p}
              className={styles.mono}
              autoCapitalize="none"
              spellCheck={false}
              value={d.key}
              onChange={(e) => {
                setKeyEdited(true);
                edit({ key: e.target.value }, "key");
              }}
            />
          )}
        </Field>
        <Field label="Type" error={problems.type}>
          {(p) => (
            <Select {...p} value={d.type} onChange={(e) => edit({ type: e.target.value as Draft["type"] }, "type", "choices", "preset", "default")}>
              {TYPES.map((t) => (
                <option key={t.type} value={t.type}>
                  {t.label}
                </option>
              ))}
            </Select>
          )}
        </Field>

        {d.type === "text" ? <TextSettings d={d} edit={edit} problems={problems} /> : null}
        {d.type === "choice" ? (
          <>
            <Field label="Choices" hint="One per line, in the order developers see them." error={problems.choices}>
              {(p) => (
                <textarea
                  {...p}
                  className={shared.textarea}
                  value={d.choices}
                  onChange={(e) => edit({ choices: e.target.value }, "choices")}
                />
              )}
            </Field>
            <Field label="Starts as" error={problems.default}>
              {(p) => (
                <Select
                  {...p}
                  value={choices.includes(d.choiceStart) ? d.choiceStart : ""}
                  onChange={(e) => edit({ choiceStart: e.target.value }, "default")}
                >
                  <option value="">Nothing</option>
                  {choices.map((c) => (
                    <option key={c} value={c}>
                      {c}
                    </option>
                  ))}
                </Select>
              )}
            </Field>
          </>
        ) : null}
        {d.type === "secret" ? (
          <p className={shared.note}>Masked, and never kept by {brand.name}. Blank always means automation's default.</p>
        ) : null}
        {d.type === "checkbox" ? (
          <label className={shared.check}>
            <input type="checkbox" checked={d.ticked} onChange={(e) => edit({ ticked: e.target.checked }, "default")} />
            Ticked to begin with
          </label>
        ) : null}

        {d.type === "secret" ? null : (
          <label className={shared.check}>
            <input type="checkbox" checked={d.required} onChange={(e) => edit({ required: e.target.checked }, "required")} />
            {d.type === "checkbox" ? "Must be ticked" : "Required"}
          </label>
        )}
        <Field label="Help (optional)" hint="Shown under the field." error={problems.help}>
          {(p) => <Input {...p} value={d.help} onChange={(e) => edit({ help: e.target.value }, "help")} />}
        </Field>

        {possible.length === 0 ? (
          <p className={shared.note}>To show this field only for some answers, add a choice or checkbox field first.</p>
        ) : (
          <fieldset className={shared.fieldset}>
            <legend className={shared.legend}>Show this field</legend>
            <label className={shared.check}>
              <input type="radio" name="show" checked={!d.conditional} onChange={() => edit({ conditional: false }, "on", "anyOf")} />
              Always
            </label>
            <label className={shared.check}>
              <input type="radio" name="show" checked={d.conditional} onChange={() => edit({ conditional: true }, "on", "anyOf")} />
              Only when another field has a value
            </label>
            {d.conditional ? (
              <div className={styles.condition}>
                <Field label="Field" error={problems.on}>
                  {(p) => (
                    <Select {...p} value={on ? d.on : ""} onChange={(e) => edit({ on: e.target.value, anyOf: [] }, "on", "anyOf")}>
                      {on ? null : <option value="">Choose…</option>}
                      {possible.map((r) => (
                        <option key={r.id} value={r.field.key}>
                          {r.field.label}
                        </option>
                      ))}
                    </Select>
                  )}
                </Field>
                {on ? (
                  <div role="group" aria-labelledby="any-of" aria-describedby={problems.anyOf ? "any-of-error" : undefined} className={fieldStyles.field}>
                    <div id="any-of" className={fieldStyles.label}>
                      Is any of
                    </div>
                    {controlValues(on.field).map((v) => (
                      <label key={v.value} className={shared.check}>
                        <input
                          type="checkbox"
                          aria-invalid={problems.anyOf ? true : undefined}
                          checked={d.anyOf.includes(v.value)}
                          onChange={(e) =>
                            edit({ anyOf: e.target.checked ? [...d.anyOf, v.value] : d.anyOf.filter((x) => x !== v.value) }, "anyOf")
                          }
                        />
                        {v.label}
                      </label>
                    ))}
                    {problems.anyOf ? (
                      <div id="any-of-error" className={fieldStyles.error}>
                        {problems.anyOf}
                      </div>
                    ) : null}
                  </div>
                ) : null}
                <p className={shared.note}>While hidden it is not sent and not required.</p>
              </div>
            ) : null}
          </fieldset>
        )}
      </div>
    </Modal>
  );
}

function TextSettings({ d, edit, problems }: { d: Draft; edit: (change: Partial<Draft>, ...places: string[]) => void; problems: Problems }) {
  const change = (i: number, part: { key?: string; label?: string }) =>
    edit({ presets: d.presets.map((p, n) => (n === i ? { ...p, ...part } : p)) }, `preset:${i}:${part.key === undefined ? "label" : "key"}`);
  return (
    <>
      <fieldset className={shared.fieldset} aria-describedby="presets-hint">
        <legend className={shared.legend}>Presets (optional)</legend>
        <p id="presets-hint" className={shared.note}>
          Named choices a developer can pick instead of typing. Automation decides what they mean.
        </p>
        {d.presets.map((p, i) => (
          <div key={p.id} className={styles.presetRow} role="group" aria-label={`Preset ${i + 1}`}>
            <Field label="Label" error={problems[`preset:${i}:label`]}>
              {(c) => <Input {...c} value={p.label} onChange={(e) => change(i, { label: e.target.value })} />}
            </Field>
            <Field label="Key" error={problems[`preset:${i}:key`]}>
              {(c) => (
                <Input
                  {...c}
                  className={styles.mono}
                  autoCapitalize="none"
                  spellCheck={false}
                  value={p.key}
                  onChange={(e) => change(i, { key: e.target.value })}
                />
              )}
            </Field>
            <Button
              aria-label={`Remove preset ${p.label || i + 1}`}
              onClick={() =>
                edit(
                  { presets: d.presets.filter((x) => x.id !== p.id), ...(d.textStart === String(p.id) ? { textStart: "" } : {}) },
                  "preset",
                  "default",
                )
              }
            >
              Remove
            </Button>
          </div>
        ))}
        <div>
          <Button onClick={() => edit({ presets: [...d.presets, { id: newId(), key: "", label: "" }] })}>Add preset</Button>
        </div>
      </fieldset>
      <Field label="Starts as" error={d.textStart === "text" ? undefined : problems.default}>
        {(p) => (
          <Select {...p} value={d.textStart} onChange={(e) => edit({ textStart: e.target.value }, "default")}>
            <option value="">Nothing</option>
            {d.presets.map((x, i) => (
              <option key={x.id} value={String(x.id)}>
                {x.label.trim() || `Preset ${i + 1}`}
              </option>
            ))}
            <option value="text">A specific value</option>
          </Select>
        )}
      </Field>
      {d.textStart === "text" ? (
        <Field label="Value" error={problems.default}>
          {(p) => <Input {...p} value={d.startText} onChange={(e) => edit({ startText: e.target.value }, "default")} />}
        </Field>
      ) : null}
    </>
  );
}
