// SPDX-License-Identifier: MIT
// The form as the editor holds it: rows with an identity of their own, what a field dialog edits, and the checks of
// UX 10.4. The server checks again on save (internal/deployform).
import { listText, type FormField } from "../../components";

export const MAX_FIELDS = 50;
const MAX_CHOICES = 50;
const MAX_TEXT = 500;
const KEY = /^[a-z][a-z0-9_]{0,39}$/;
const KEY_RULE = "Use lower-case letters, digits and underscores, starting with a letter, up to 40 characters.";
const length = (s: string) => [...s].length;

export interface Row {
  /** Stays with the field while its key and place change. */
  id: number;
  field: FormField;
  /** The key in the saved form; undefined for a field added since. */
  savedKey?: string;
}

let nextId = 1;
export const newId = (): number => nextId++;

/** A field with its members in one order and without the empty ones, so two equal fields are equal as JSON. */
export function normal(f: FormField): FormField {
  return {
    key: f.key,
    label: f.label,
    type: f.type,
    required: f.required === true,
    ...(f.help ? { help: f.help } : {}),
    ...(f.type === "choice" ? { choices: f.choices ?? [] } : {}),
    ...(f.type === "text" && f.presets?.length ? { presets: f.presets.map((p) => ({ key: p.key, label: p.label })) } : {}),
    ...(f.default !== undefined && f.default !== null && f.default !== "" && f.default !== false ? { default: f.default } : {}),
    ...(f.show_when ? { show_when: { field: f.show_when.field, any_of: f.show_when.any_of } } : {}),
  };
}

export const rowsOf = (fields: readonly FormField[]): Row[] => fields.map((f) => ({ id: newId(), field: normal(f), savedKey: f.key }));
export const sameForm = (a: readonly FormField[], b: readonly FormField[]): boolean =>
  JSON.stringify(a.map(normal)) === JSON.stringify(b.map(normal));

/** The values another field can depend on, with how they read. */
export function controlValues(f: Pick<FormField, "type" | "choices">): { value: string; label: string }[] {
  if (f.type === "checkbox")
    return [
      { value: "true", label: "Ticked" },
      { value: "false", label: "Not ticked" },
    ];
  return f.type === "choice" ? (f.choices ?? []).map((c) => ({ value: c, label: c })) : [];
}

const said = (on: Pick<FormField, "type">, value: string) => (on.type !== "checkbox" ? value : value === "true" ? "ticked" : "not ticked");

/** "Channel is next or beta"; undefined for a field that always shows. */
export function conditionText(f: FormField, rows: readonly Row[]): string | undefined {
  const c = f.show_when;
  if (!c) return undefined;
  const on = rows.find((r) => r.field.key === c.field)?.field;
  return on ? `${on.label} is ${listText(c.any_of.map((v) => said(on, v)), "or")}` : undefined;
}

export const dependants = (rows: readonly Row[], key: string): Row[] => rows.filter((r) => r.field.show_when?.field === key);

/** The fields that can decide when field `id` shows: choices and checkboxes that do not themselves depend on it. */
export function controllers(rows: readonly Row[], id: number | undefined): Row[] {
  const byKey = new Map(rows.map((r) => [r.field.key, r]));
  const reaches = (r: Row): boolean => {
    for (let at: Row | undefined = r, n = 0; at && n <= rows.length; n++) {
      if (at.id === id) return true;
      at = at.field.show_when ? byKey.get(at.field.show_when.field) : undefined;
    }
    return false;
  };
  return rows.filter((r) => (r.field.type === "choice" || r.field.type === "checkbox") && !reaches(r));
}

function cutList(items: readonly string[], room: number): string {
  let out = items[0] ?? "";
  if (out.length > room) out = `${out.slice(0, room - 1)}…`;
  let n = 1;
  while (n < items.length && `${out}, ${items[n]}`.length <= room) out += `, ${items[n++]}`;
  return n < items.length ? `${out}, +${items.length - n} more` : out;
}

export function typeText(f: FormField): string {
  if (f.type === "choice") return `Choice: ${cutList(f.choices ?? [], 40)}`;
  if (f.type === "secret") return "Secret";
  if (f.type === "checkbox") return "Checkbox";
  return f.presets?.length ? `Text, or ${cutList(f.presets.map((p) => p.label), 40)}` : "Text";
}

/** "Access code" gives access_code. */
export const keyFrom = (label: string): string =>
  label
    .normalize("NFKD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^[^a-z]+/, "")
    .slice(0, 40)
    .replace(/_+$/, "");

/** What the field dialog holds. The settings of every type are there, so changing the type and back loses nothing. */
export interface Draft {
  label: string;
  key: string;
  type: FormField["type"];
  presets: { id: number; key: string; label: string }[];
  /** "" is nothing, "text" a specific value, else the id of a preset. */
  textStart: string;
  startText: string;
  choices: string;
  choiceStart: string;
  ticked: boolean;
  required: boolean;
  help: string;
  conditional: boolean;
  on: string;
  anyOf: string[];
}

export function draftOf(f?: FormField): Draft {
  const presets = (f?.presets ?? []).map((p) => ({ id: newId(), key: p.key, label: p.label }));
  const d = f?.default;
  const preset = typeof d === "object" && d !== null ? presets.find((p) => p.key === d.preset) : undefined;
  return {
    label: f?.label ?? "",
    key: f?.key ?? "",
    type: f?.type ?? "text",
    presets,
    textStart: preset ? String(preset.id) : f?.type === "text" && typeof d === "string" && d !== "" ? "text" : "",
    startText: f?.type === "text" && typeof d === "string" ? d : "",
    choices: (f?.choices ?? []).join("\n"),
    choiceStart: f?.type === "choice" && typeof d === "string" ? d : "",
    ticked: d === true,
    required: f?.required === true,
    help: f?.help ?? "",
    conditional: f?.show_when !== undefined,
    on: f?.show_when?.field ?? "",
    anyOf: f?.show_when?.any_of ?? [],
  };
}

export const choicesOf = (d: Draft): string[] =>
  d.choices
    .split("\n")
    .map((c) => c.trim())
    .filter((c) => c !== "");

export function fieldOf(d: Draft): FormField {
  const choices = choicesOf(d);
  const preset = d.presets.find((p) => String(p.id) === d.textStart);
  let start: FormField["default"];
  if (d.type === "text") start = preset ? { preset: preset.key.trim() } : d.textStart === "text" ? d.startText : undefined;
  if (d.type === "choice") start = choices.includes(d.choiceStart) ? d.choiceStart : undefined;
  if (d.type === "checkbox") start = d.ticked;
  return normal({
    key: d.key.trim(),
    label: d.label.trim(),
    type: d.type,
    required: d.required && d.type !== "secret",
    help: d.help.trim(),
    choices,
    presets: d.presets.map((p) => ({ key: p.key.trim(), label: p.label.trim() })),
    default: start,
    show_when: d.conditional ? { field: d.on, any_of: d.anyOf } : undefined,
  });
}

/** Where a message goes in the field dialog. Presets have places of their own: `preset:{index}:label` and `:key`. */
export type Problems = Record<string, string>;

const labelProblem = (s: string) => (s === "" ? "Enter a label." : length(s) > 80 ? "Use 80 characters or fewer." : undefined);
const keyProblem = (s: string) => (s === "" ? "Enter a key." : KEY.test(s) ? undefined : KEY_RULE);

/** The checks of UX 10.4. `row` is the field being edited, undefined for a new one. */
export function fieldProblems(d: Draft, rows: readonly Row[], row: Row | undefined): Problems {
  const out: Problems = {};
  const put = (at: string, message: string | undefined) => {
    if (message && !Object.hasOwn(out, at)) out[at] = message;
  };
  const f = fieldOf(d);
  put("label", labelProblem(f.label));
  put("key", keyProblem(f.key));
  const same = rows.find((r) => r.id !== row?.id && r.field.key === f.key);
  if (same) put("key", `${same.field.label} already uses this key.`);
  if (length(f.help ?? "") > 300) put("help", "Use 300 characters or fewer.");

  if (f.type === "choice") {
    const choices = f.choices ?? [];
    if (choices.length === 0) put("choices", "Enter at least one choice.");
    if (choices.length > MAX_CHOICES) put("choices", `Use ${MAX_CHOICES} choices or fewer.`);
    const twice = choices.find((c, i) => choices.indexOf(c) !== i);
    if (twice !== undefined) put("choices", `${twice} is listed twice.`);
    if (choices.some((c) => length(c) > MAX_TEXT)) put("choices", `Use ${MAX_TEXT} characters or fewer.`);
  }
  if (f.type === "text") {
    (f.presets ?? []).forEach((p, i, all) => {
      put(`preset:${i}:label`, labelProblem(p.label));
      put(`preset:${i}:key`, keyProblem(p.key));
      if (all.findIndex((q) => q.key === p.key) !== i) put(`preset:${i}:key`, "Another preset uses this key.");
    });
    if (typeof f.default === "string" && length(f.default) > MAX_TEXT) put("default", `Use ${MAX_TEXT} characters or fewer.`);
  }
  if (d.conditional) {
    if (d.on === "") put("on", "Choose a field.");
    else if (d.anyOf.length === 0) put("anyOf", "Tick at least one value.");
  }

  // What others depend on must stay.
  const others = row ? dependants(rows, row.field.key) : [];
  if (row && others.length > 0) {
    if (f.type !== "choice" && f.type !== "checkbox") {
      const labels = others.map((r) => r.field.label);
      put("type", `${listText(labels)} ${labels.length === 1 ? "depends" : "depend"} on this field, so it must stay a choice or a checkbox.`);
    } else {
      const now = controlValues(f).map((v) => v.value);
      for (const { value } of controlValues(row.field)) {
        const lost = others.filter((r) => r.field.show_when!.any_of.includes(value));
        if (now.includes(value) || lost.length === 0) continue;
        const labels = lost.map((r) => r.field.label);
        put(
          f.type === "choice" ? "choices" : "type",
          `${listText(labels)} ${labels.length === 1 ? "shows" : "show"} only when ${row.field.label} is ${said(row.field, value)}. Change ${
            labels.length === 1 ? "it" : "them"
          } first, or keep the value.`,
        );
      }
    }
  }
  return out;
}

/** Puts an edited field in its row, and its new key in the conditions that name the old one. */
export function replaceField(rows: readonly Row[], row: Row, field: FormField): Row[] {
  const old = row.field.key;
  return rows.map((r) => {
    if (r.id === row.id) return { ...r, field };
    const c = r.field.show_when;
    return c?.field === old && old !== field.key ? { ...r, field: { ...r.field, show_when: { ...c, field: field.key } } } : r;
  });
}

/** After a choice others depend on gained a value: which fields will not show for it. "" when there is nothing to say. */
export function newValueNote(before: Row, after: FormField, rows: readonly Row[]): string {
  if (before.field.type !== "choice" || after.type !== "choice") return "";
  if ((after.choices ?? []).every((c) => before.field.choices?.includes(c))) return "";
  return dependants(rows, after.key)
    .map((r) => `${r.field.label} shows only when ${conditionText(r.field, rows)}. Edit it if a new value should show it too.`)
    .join(" ");
}

/** Reads `fields[2].show_when.any_of[0]` of a refused save: which field, and where its dialog shows the message. */
export function refusedPlace(field: string | undefined): { index: number; at: string } | undefined {
  const m = /^fields\[(\d+)\]\.(.+)$/.exec(field ?? "");
  if (!m) return undefined;
  const member = m[2]!;
  const preset = /^presets\[(\d+)\]\.(label|key)$/.exec(member);
  const at = preset
    ? `preset:${preset[1]}:${preset[2]}`
    : member.startsWith("show_when.any_of")
      ? "anyOf"
      : member.startsWith("show_when")
        ? "on"
        : member.replace(/\[.*$/, "");
  return { index: Number(m[1]), at };
}
