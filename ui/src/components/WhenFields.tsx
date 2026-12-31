// SPDX-License-Identifier: MIT
// "When": now, or at a set time in the browser's zone, which is named (UX 3.5, DEP-9). Shared by Preview and the dialogs
// that ask for a deployment.
import { useId, useState } from "react";
import { formatDuration, localZoneAbbrev } from "../lib/format";
import styles from "./DeploymentForm.module.css";
import { Field, Input } from "./Field";
import fieldStyles from "./Field.module.css";
import { formatDateTimeZone } from "./Time";

export interface When {
  later: boolean;
  /** The value of the date and time input, in the browser's zone; "" while nothing is entered. */
  at: string;
}
export const WHEN_NOW: When = { later: false, at: "" };

/** What is wrong with the chosen time, if anything. */
export function whenProblem(w: When, now = Date.now()): string | undefined {
  if (!w.later) return undefined;
  const t = new Date(w.at).getTime();
  if (Number.isNaN(t)) return "Choose a date and time.";
  return t <= now ? "Choose a time in the future." : undefined;
}

/** The API's `run_at`: null for now. Only for a time with no problem. */
export const whenRunAt = (w: When): string | null => (w.later ? new Date(w.at).toISOString() : null);

const pad = (n: number) => String(n).padStart(2, "0");
const inputValue = (d: Date) =>
  `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;

/** The time of an earlier request, to start from; now when it had none. */
export const whenOf = (runAt: string | null): When => (runAt ? { later: true, at: inputValue(new Date(runAt)) } : WHEN_NOW);

export interface WhenFieldsProps {
  value: When;
  onChange: (w: When) => void;
  /** Set by the caller at submit, from `whenProblem` or the API (`run_at`); drop it when `onChange` is called. */
  error?: string;
  disabled?: boolean;
  /** The held setup; without one (Preview) the line about keeping it is left out. */
  setup?: string;
  /** What waiting means, in place of the line that a deployment has. */
  waiting?: string;
}

export function WhenFields({ value, onChange, error, disabled, setup, waiting }: WhenFieldsProps) {
  const id = useId();
  const [left, setLeft] = useState(false);
  const at = new Date(value.at);
  const entered = !Number.isNaN(at.getTime());
  const past = left && entered ? whenProblem(value) : undefined;
  const change = (w: When) => {
    setLeft(false);
    onChange(w);
  };
  return (
    <fieldset className={`${styles.group} ${styles.when}`}>
      <legend className="sr-only">When</legend>
      <div className={fieldStyles.field}>
        <div className={fieldStyles.label} aria-hidden="true">
          When
        </div>
        <label className={styles.option}>
          <input type="radio" name={id} disabled={disabled} checked={!value.later} onChange={() => change({ ...value, later: false })} />
          <span>Now</span>
        </label>
        <label className={styles.option}>
          <input type="radio" name={id} disabled={disabled} checked={value.later} onChange={() => change({ ...value, later: true })} />
          <span>At a set time</span>
        </label>
        {value.later ? (
          <>
            <div className={styles.indent}>
              <Field
                label={`Date and time (${localZoneAbbrev(undefined, entered ? at : new Date())})`}
                hint={
                  entered && at.getTime() > Date.now()
                    ? `${formatDateTimeZone(at.toISOString())}, in ${formatDuration((at.getTime() - Date.now()) / 1000)}`
                    : undefined
                }
                error={error ?? past}
              >
                {(p) => (
                  <Input
                    {...p}
                    type="datetime-local"
                    min={inputValue(new Date())}
                    disabled={disabled}
                    value={value.at}
                    onBlur={() => setLeft(true)}
                    onChange={(e) => change({ later: true, at: e.target.value })}
                  />
                )}
              </Field>
            </div>
            {waiting || setup ? <div className={fieldStyles.hint}>{waiting ?? `You keep holding ${setup} while you wait.`}</div> : null}
          </>
        ) : null}
      </div>
    </fieldset>
  );
}
