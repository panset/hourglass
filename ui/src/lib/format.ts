// SPDX-License-Identifier: MIT
// Display formatting only. Nothing here computes a balance, cost or projection (UI-1).

const MINUS = "−";

export interface FormatTokensOptions {
  /** Fixed number of decimals (e.g. 1 gives "142.0"). Default: trim trailing zeros up to 3. */
  fixed?: number;
  /** Prefix "+" for positive amounts (ledger style). Negatives always use a true minus sign. */
  signed?: boolean;
}

/** Token amounts as the API sends them (whole tokens, up to three decimals). */
export function formatTokens(value: number | null | undefined, opts: FormatTokensOptions = {}): string {
  if (value === null || value === undefined || Number.isNaN(value)) return "—";
  const digits = opts.fixed;
  const nf = new Intl.NumberFormat("en-US", {
    minimumFractionDigits: digits ?? 0,
    maximumFractionDigits: digits ?? 3,
  });
  const abs = nf.format(Math.abs(value));
  const isNegative = value < 0 && Number(abs.replace(/,/g, "")) !== 0;
  if (isNegative) return MINUS + abs;
  return opts.signed && value > 0 ? "+" + abs : abs;
}

/** "1 token", "2 tokens", "1 team token": an amount with its noun in the right number. */
export function tokensText(value: number, opts: { team?: boolean; fixed?: number; signed?: boolean } = {}): string {
  return `${formatTokens(value, { fixed: opts.fixed, signed: opts.signed })} ${opts.team ? "team " : ""}${Math.abs(value) === 1 ? "token" : "tokens"}`;
}

/** "2 d 4 h", "1 h 20 m", "40 min", "<1 min". Input is whole seconds. */
export function formatDuration(totalSeconds: number): string {
  const s = Math.max(0, Math.floor(totalSeconds));
  const days = Math.floor(s / 86400);
  const hours = Math.floor((s % 86400) / 3600);
  const minutes = Math.floor((s % 3600) / 60);
  if (days > 0) return hours > 0 ? `${days} d ${hours} h` : `${days} d`;
  if (hours > 0) return minutes > 0 ? `${hours} h ${minutes} m` : `${hours} h`;
  if (minutes > 0) return `${minutes} min`;
  return "<1 min";
}

export interface FormatDateOptions {
  /** IANA zone name. Default: the browser's zone. Tests pass "UTC". */
  timeZone?: string;
}

function parts(iso: string, opts: Intl.DateTimeFormatOptions, tz?: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "—";
  return new Intl.DateTimeFormat("en-US", { ...opts, timeZone: tz }).format(d);
}

/** "Nov 18, 17:30" */
export function formatDateTime(iso: string, o: FormatDateOptions = {}): string {
  return parts(iso, { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit", hourCycle: "h23" }, o.timeZone);
}

/** The zone abbreviation of the browser ("PST", "GMT+1"), or of `timeZone`. */
export function localZoneAbbrev(timeZone?: string, at: Date = new Date()): string {
  const p = new Intl.DateTimeFormat("en-US", { timeZone, timeZoneName: "short" }).formatToParts(at);
  return p.find((x) => x.type === "timeZoneName")?.value ?? "";
}

/** "2026-11-18 17:30 UTC": the exact API instant, for tooltips. */
export function formatUtc(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return `${d.toISOString().slice(0, 16).replace("T", " ")} UTC`;
}

/** "2026-11-01" -> "Nov 1". The API's calendar date is used as given; no zone conversion. */
export function formatDay(date: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(date);
  if (!m) return date;
  return parts(`${m[1]}-${m[2]}-${m[3]}T12:00:00Z`, { month: "short", day: "numeric" }, "UTC");
}

/**
 * "Jan 1" for a month-start instant. The API sends the deployment's month start as a UTC instant (Jan 1 00:00 in Paris is
 * Dec 31 23:00Z, in Los Angeles Jan 1 08:00Z), and the deployment's zone is not sent to non-admins. The calendar date is
 * therefore the nearest midnight in UTC (zones UTC-12 to UTC+12), never the instant converted to the browser's zone.
 */
export function formatMonthStart(iso: string): string {
  const t = Date.parse(iso);
  if (Number.isNaN(t)) return "—";
  return parts(new Date(t + 12 * 3600_000).toISOString(), { month: "short", day: "numeric" }, "UTC");
}

/** "Nov 18" */
export function formatDate(iso: string, o: FormatDateOptions = {}): string {
  return parts(iso, { month: "short", day: "numeric" }, o.timeZone);
}

/** "2026-11" -> "November 2026" */
export function formatPeriod(period: string): string {
  const m = /^(\d{4})-(0[1-9]|1[0-2])$/.exec(period);
  if (!m) return period;
  return parts(`${m[1]}-${m[2]}-15T12:00:00Z`, { month: "long", year: "numeric" }, "UTC");
}

/** 0.82 -> "82%" */
export function formatPercent(fraction: number): string {
  return `${Math.round(fraction * 100)}%`;
}

/** 2 -> "2×" */
export function formatMultiplier(multiplier: number): string {
  return `${new Intl.NumberFormat("en-US", { maximumFractionDigits: 2 }).format(multiplier)}×`;
}

/** A cost per hour without its unit, 1 to 3 decimals: 2 -> "2.0", 0.125 -> "0.125". */
export function formatRate(tokensPerHour: number): string {
  return new Intl.NumberFormat("en-US", { minimumFractionDigits: 1, maximumFractionDigits: 3 }).format(tokensPerHour);
}

/** 2 -> "2.0 / h" */
export function formatPerHour(tokensPerHour: number): string {
  return `${formatRate(tokensPerHour)} / h`;
}
