// SPDX-License-Identifier: MIT
// The deployment form as a developer fills it in (UX 3.2 to 3.4, 3.6): the one renderer behind Preview, the test request
// and the Deploy dialog. Answers, secrets included, live in the state of the dialog that calls `useDeploymentForm` and go
// with it: never in storage, the URL or a message.
import { useEffect, useId, useLayoutEffect, useRef, useState, type ReactNode, type RefObject } from "react";
import { useBrand } from "../shell/brand";
import { Button } from "./Button";
import {
  answerProblems,
  answersOf,
  shownFields,
  valueOf,
  type FieldValue,
  type FormAnswers,
  type FormField,
  type FormValues,
} from "./formAnswers";
import { Field, Input, Select } from "./Field";
import fieldStyles from "./Field.module.css";
import styles from "./DeploymentForm.module.css";

export interface DeploymentFormState {
  fields: readonly FormField[];
  /** The fields that show with the answers of now, in the admin's order. */
  shown: readonly FormField[];
  value: (f: FormField) => FieldValue;
  set: (f: FormField, change: Partial<FieldValue>) => void;
  /** Messages by field key. */
  errors: Readonly<Record<string, string>>;
  /** The answers to send. They can hold a secret: pass them to the request and keep them nowhere. */
  answers: () => FormAnswers;
  /**
   * Checks the answers in the browser, puts the messages at their fields and the focus on the first. Returns undefined when
   * all is well, else the banner text: "" for one problem, which its field shows. `more` counts problems outside the
   * form's fields (the time), so that the banner's number is right.
   */
  check: (more?: number) => string | undefined;
  /**
   * Shows a refusal's messages at their fields and focuses the first. Returns the messages of fields that do not show, as
   * "{label}: {message}", and whether any field took the focus.
   */
  refuse: (messages: Readonly<Record<string, string>>) => { rest: string[]; focused: boolean };
  clearErrors: () => void;
  /** Puts earlier answers in place of the ones there now, for a form that was loaded after the dialog opened. */
  fill: (values: FormValues) => void;
  /** Read out after an answer made fields appear or disappear. */
  notice: string;
  /** @internal The field to focus once it can take it. */
  focus: { key: string } | undefined;
}

/**
 * The state of one filled-in form. `fields` may change while it is open (the form was saved meanwhile): answers that still
 * fit are kept, the rest start again. `start` fills the form with earlier answers.
 */
export function useDeploymentForm(fields: readonly FormField[], start: FormValues = {}): DeploymentFormState {
  const [values, setValues] = useState<FormValues>(start);
  const [errors, setErrors] = useState<Readonly<Record<string, string>>>({});
  const [notice, setNotice] = useState("");
  const [focus, setFocus] = useState<{ key: string }>();
  const shown = shownFields(fields, values);

  const put = (messages: Readonly<Record<string, string>>) => {
    const first = shown.find((f) => Object.hasOwn(messages, f.key));
    setErrors(messages);
    setFocus(first && { key: first.key });
    return first;
  };

  return {
    fields,
    shown,
    value: (f) => valueOf(f, values),
    set: (f, change) => {
      const next = { ...values, [f.key]: { ...valueOf(f, values), ...change } };
      const after = shownFields(fields, next);
      const added = after.filter((x) => !shown.some((y) => y.key === x.key)).map((x) => x.label);
      const removed = shown.filter((x) => !after.some((y) => y.key === x.key)).map((x) => x.label);
      setValues(next);
      if (added.length > 0 || removed.length > 0)
        setNotice(
          [added.length > 0 ? `Added: ${added.join(", ")}.` : "", removed.length > 0 ? `Removed: ${removed.join(", ")}.` : ""]
            .filter(Boolean)
            .join(" "),
        );
      if (Object.hasOwn(errors, f.key)) {
        const { [f.key]: _gone, ...rest } = errors;
        setErrors(rest);
      }
    },
    errors,
    answers: () => answersOf(fields, values),
    check: (more = 0) => {
      const problems = answerProblems(fields, values);
      const first = put(problems);
      if (!first) return undefined;
      const n = Object.keys(problems).length + more;
      return n > 1 ? `${n} fields need an answer. The first is ${first.label}.` : "";
    },
    refuse: (messages) => {
      const first = put(messages);
      const rest = Object.entries(messages)
        .filter(([key]) => !shown.some((f) => f.key === key))
        .map(([key, message]) => `${fields.find((f) => f.key === key)?.label ?? key}: ${message}`);
      return { rest, focused: first !== undefined };
    },
    clearErrors: () => setErrors({}),
    fill: setValues,
    notice,
    focus,
  };
}

export interface DeploymentFieldsProps {
  form: DeploymentFormState;
  /** While a request is running. */
  disabled?: boolean;
  /** Keys of the secrets an earlier request had: they start empty and say so (UX 6.3). */
  givenBefore?: readonly string[];
}

/** The fields that show, and the line that says which came or went. */
export function DeploymentFields({ form, disabled = false, givenBefore = [] }: DeploymentFieldsProps) {
  const ref = useRef<HTMLDivElement>(null);
  const done = useRef<{ key: string }>();
  // Focus on the first field in error, once the fields are enabled again.
  useEffect(() => {
    if (!form.focus || disabled || done.current === form.focus) return;
    done.current = form.focus;
    ref.current?.querySelector<HTMLElement>(`[data-answer="${form.focus.key}"]`)?.focus();
  }, [form.focus, disabled]);

  return (
    <div ref={ref} className={styles.fields}>
      <p role="status" className="sr-only">
        {form.notice}
      </p>
      {form.shown.map((f) => (
        <OneField
          key={`${f.key}:${f.type}`}
          field={f}
          fields={form.fields}
          value={form.value(f)}
          error={form.errors[f.key]}
          disabled={disabled}
          givenBefore={givenBefore.includes(f.key)}
          onChange={(change) => form.set(f, change)}
        />
      ))}
    </div>
  );
}

interface OneFieldProps {
  field: FormField;
  fields: readonly FormField[];
  value: FieldValue;
  error?: string;
  disabled: boolean;
  givenBefore: boolean;
  onChange: (change: Partial<FieldValue>) => void;
}

function OneField(props: OneFieldProps) {
  const { field: f, value, error, disabled, onChange } = props;
  if (f.type === "secret") return <SecretField {...props} />;
  if (f.type === "checkbox") return <CheckboxField {...props} />;
  if (f.type === "text" && f.presets && f.presets.length > 0) return <PresetField {...props} />;
  const required = f.required || undefined;
  return (
    <Field label={required ? f.label : `${f.label} (optional)`} hint={f.help || undefined} error={error}>
      {(p) =>
        f.type === "choice" ? (
          <Select
            {...p}
            data-answer={f.key}
            aria-required={required}
            disabled={disabled}
            value={value.text}
            onChange={(e) => onChange({ text: e.target.value })}
          >
            {!required ? <option value="">No answer</option> : value.text === "" ? <option value="">Choose…</option> : null}
            {(f.choices ?? []).map((c) => (
              <option key={c} value={c}>
                {c}
              </option>
            ))}
          </Select>
        ) : (
          <Input
            {...p}
            data-answer={f.key}
            aria-required={required}
            autoComplete="off"
            disabled={disabled}
            value={value.text}
            onChange={(e) => onChange({ text: e.target.value })}
          />
        )
      }
    </Field>
  );
}

function Notes({ id, help, error }: { id: string; help?: string; error?: string }) {
  return (
    <>
      {help ? (
        <div className={fieldStyles.hint} id={`${id}-hint`}>
          {help}
        </div>
      ) : null}
      {error ? (
        <div className={fieldStyles.error} id={`${id}-error`}>
          {error}
        </div>
      ) : null}
    </>
  );
}
const describedBy = (id: string, help?: string, error?: string) =>
  [error ? `${id}-error` : "", help ? `${id}-hint` : ""].filter(Boolean).join(" ") || undefined;

function CheckboxField({ field: f, value, error, disabled, onChange }: OneFieldProps) {
  const id = useId();
  return (
    <div className={fieldStyles.field}>
      <label className={styles.option}>
        <input
          type="checkbox"
          data-answer={f.key}
          aria-required={f.required || undefined}
          aria-invalid={error ? true : undefined}
          aria-describedby={describedBy(id, f.help, error)}
          disabled={disabled}
          checked={value.checked}
          onChange={(e) => onChange({ checked: e.target.checked })}
        />
        <span>{f.label}</span>
      </label>
      <Notes id={id} help={f.help} error={error} />
    </div>
  );
}

/** A text field with presets: the text box shows only for "A specific value" (DEP-3). */
function PresetField({ field: f, value, error, disabled, onChange }: OneFieldProps) {
  const id = useId();
  const specific = value.preset === "";
  const options = [...(f.presets ?? []).map((p) => ({ key: p.key, label: p.label })), { key: "", label: "A specific value" }];
  return (
    <fieldset
      role="radiogroup"
      className={styles.group}
      aria-required={f.required || undefined}
      aria-invalid={error ? true : undefined}
      aria-describedby={describedBy(id, f.help, error)}
    >
      <legend className={fieldStyles.label}>{f.required ? f.label : `${f.label} (optional)`}</legend>
      <div className={fieldStyles.field}>
        {options.map((o) => (
          <label key={o.key} className={styles.option}>
            <input
              type="radio"
              name={id}
              data-answer={!specific && value.preset === o.key ? f.key : undefined}
              disabled={disabled}
              checked={value.preset === o.key}
              onChange={() => onChange({ preset: o.key })}
            />
            <span>{o.label}</span>
          </label>
        ))}
        {specific ? (
          <div className={styles.indent}>
            <Input
              data-answer={f.key}
              aria-label={`${f.label}: specific value`}
              aria-required={f.required || undefined}
              aria-invalid={error ? true : undefined}
              aria-describedby={error ? `${id}-error` : undefined}
              autoComplete="off"
              disabled={disabled}
              value={value.text}
              onChange={(e) => onChange({ text: e.target.value })}
            />
          </div>
        ) : null}
        <Notes id={id} help={f.help} error={error} />
      </div>
    </fieldset>
  );
}

/** Masked until "Show" is pressed, and again when the request is sent, the form is loaded again or the field is hidden (DEP-5). */
function SecretField({ field: f, fields, value, error, disabled, givenBefore, onChange }: OneFieldProps) {
  const brand = useBrand();
  const [shown, setShown] = useState(false);
  useLayoutEffect(() => setShown(false), [disabled, fields]);
  return (
    <Field
      label={f.label}
      error={error}
      hint={
        <>
          {f.help ? <div>{f.help}</div> : null}
          <div>
            {givenBefore
              ? "You gave one before. Type it again, or leave it blank for automation's default."
              : `Blank uses automation's default. ${brand.name} does not keep what you type.`}
          </div>
        </>
      }
    >
      {(p) => (
        <div className={styles.secret}>
          <Input
            {...p}
            type={shown && !disabled ? "text" : "password"}
            autoComplete="new-password"
            spellCheck={false}
            autoCapitalize="none"
            data-answer={f.key}
            disabled={disabled}
            value={value.text}
            onChange={(e) => onChange({ text: e.target.value })}
          />
          <Button disabled={disabled} aria-label={`${shown ? "Hide" : "Show"} ${f.label}`} onClick={() => setShown(!shown)}>
            {shown ? "Hide" : "Show"}
          </Button>
        </div>
      )}
    </Field>
  );
}

/**
 * Put it inside a dialog's body, after the fields, when the form had to be loaded first: it moves the focus from where the
 * dialog put it on opening (`opened`) to the first field, unless the user has moved it (UX 3.7).
 */
export function FormArrivalFocus({ opened }: { opened: RefObject<Element | null> }) {
  const ref = useRef<HTMLSpanElement>(null);
  useEffect(() => {
    const now = document.activeElement;
    if (now !== opened.current && now !== document.body) return;
    ref.current?.parentElement?.querySelector<HTMLElement>("[data-answer], input, select")?.focus();
    // Once, when the form arrives.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
  return <span ref={ref} hidden />;
}

export interface SendFooterProps {
  /** Text of the submit button, for example "Deploy now". */
  label: string;
  /** Red, for a request that deletes something. */
  destructive?: boolean;
  sending: boolean;
  /** Only while the form is loading: nothing to send yet. */
  disabled?: boolean;
  onSend: () => void;
  /** The other buttons, which the caller disables while sending. */
  children?: ReactNode;
}

/** The footer of a dialog that automation answers: the button keeps the focus while it reads "Sending…" (UX 3.6). */
export function SendFooter({ label, destructive, sending, disabled, onSend, children }: SendFooterProps) {
  return (
    <>
      <p role="status" className={sending ? styles.sending : "sr-only"}>
        {sending ? "Automation is checking your request. This can take up to 30 seconds." : ""}
      </p>
      <Button
        variant={destructive ? "destructive" : "primary"}
        disabled={disabled}
        aria-disabled={sending || undefined}
        onClick={() => {
          if (!sending) onSend();
        }}
      >
        {sending ? "Sending…" : label}
      </Button>
      {children}
    </>
  );
}
