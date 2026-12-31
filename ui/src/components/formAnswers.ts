// SPDX-License-Identifier: MIT
// The rules of the deployment form, without any drawing: which fields show, what they start as, what is wrong with an
// answer, and what is sent. They mirror internal/deployform (DEP-3 to DEP-5); the server checks again.
import type { components } from "../api/schema.gen";

export type FormField = components["schemas"]["DeploymentFormField"];
export type FormAnswers = components["schemas"]["DeploymentAnswers"];

export const MAX_ANSWER = 500;

/** What one field holds while the form is open. A secret is in `text`. */
export interface FieldValue {
  type: FormField["type"];
  /** Typed text, a secret, or the chosen value of a choice ("" is none). */
  text: string;
  /** Key of the chosen preset; "" is "A specific value". */
  preset: string;
  checked: boolean;
}
export type FormValues = Readonly<Record<string, FieldValue>>;

export function startValue(f: FormField): FieldValue {
  const v: FieldValue = { type: f.type, text: "", preset: "", checked: false };
  const d = f.default;
  if (f.type === "secret" || d === undefined || d === null) return v;
  if (typeof d === "string") return { ...v, text: d };
  if (typeof d === "boolean") return { ...v, checked: d };
  return { ...v, preset: d.preset };
}

/** The value of a field: the one given, as long as it still fits the field, else what the field starts as. */
export function valueOf(f: FormField, values: FormValues): FieldValue {
  const v = Object.hasOwn(values, f.key) ? values[f.key] : undefined;
  if (!v || v.type !== f.type) return startValue(f);
  if (f.type === "choice" && v.text !== "" && !f.choices?.includes(v.text)) return startValue(f);
  if (f.type === "text" && v.preset !== "" && !f.presets?.some((p) => p.key === v.preset)) return startValue(f);
  return v;
}

/** The fields that show with these answers, in the admin's order (DEP-4). A field whose controlling field is hidden is hidden. */
export function shownFields(fields: readonly FormField[], values: FormValues): FormField[] {
  const byKey = new Map(fields.map((f) => [f.key, f]));
  const shows = (f: FormField, seen: readonly string[]): boolean => {
    const c = f.show_when;
    if (!c) return true;
    const on = byKey.get(c.field);
    if (!on || seen.includes(f.key) || !shows(on, [...seen, f.key])) return false;
    const v = valueOf(on, values);
    return c.any_of.includes(on.type === "checkbox" ? String(v.checked) : v.text);
  };
  return fields.filter((f) => shows(f, []));
}

const tooLong = (s: string): boolean => [...s].length > MAX_ANSWER;

/** A message per field key, for the fields that show (UX 3.6). A secret is never required. */
export function answerProblems(fields: readonly FormField[], values: FormValues): Record<string, string> {
  const out: Record<string, string> = {};
  for (const f of shownFields(fields, values)) {
    const v = valueOf(f, values);
    if (f.type === "checkbox") {
      if (f.required && !v.checked) out[f.key] = "Tick this to continue.";
    } else if (f.type === "choice") {
      if (f.required && v.text === "") out[f.key] = "Choose a value.";
    } else if (f.type === "secret") {
      if (tooLong(v.text)) out[f.key] = `Use ${MAX_ANSWER} characters or fewer.`;
    } else if (v.preset === "") {
      if (f.required && v.text.trim() === "") out[f.key] = "Enter a value.";
      else if (tooLong(v.text.trim())) out[f.key] = `Use ${MAX_ANSWER} characters or fewer.`;
    }
  }
  return out;
}

/** What is sent: only the fields that show, and nothing for a blank one. */
export function answersOf(fields: readonly FormField[], values: FormValues): FormAnswers {
  const out: FormAnswers = {};
  for (const f of shownFields(fields, values)) {
    const v = valueOf(f, values);
    if (f.type === "checkbox") out[f.key] = { checked: v.checked };
    else if (f.type === "text" && v.preset !== "") out[f.key] = { preset: v.preset };
    else if (v.text.trim() === "") continue;
    else if (f.type === "choice") out[f.key] = { choice: v.text };
    else if (f.type === "secret") out[f.key] = { secret: v.text };
    else out[f.key] = { text: v.text };
  }
  return out;
}

/** "A", "A and B", "A, B and C". */
export function listText(items: readonly string[], word = "and"): string {
  return items.length < 2 ? (items[0] ?? "") : `${items.slice(0, -1).join(", ")} ${word} ${items[items.length - 1]}`;
}
