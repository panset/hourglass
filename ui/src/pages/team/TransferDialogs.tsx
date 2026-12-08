// SPDX-License-Identifier: MIT
// Assign and Take back (UX section 4): D101 form dialogs. Figures in the context line are those at opening; the server's
// refusals say when they are stale. The two previews ("will have ...") are the only sums the UI makes, from the person's own
// typing, and are never sent (lib/team.ts previewAfter).
import { useState, type RefObject } from "react";
import { ApiError } from "../../api/client";
import type { TakeBackReasonCode } from "../../api/types";
import { Alert, Button, Field, Input, Modal } from "../../components";
import { formatTokens, tokensText } from "../../lib/format";
import { lastDayOf, parseAmount, possessive, previewAfter } from "../../lib/team";
import { assignTokens, takeBackTokens, type TakeBackMode, type TeamMember, type TokenKind } from "./api";
import styles from "./team.module.css";

const f1 = (n: number) => formatTokens(n, { fixed: 1 });

function KindRadios({
  legend,
  name,
  options,
  value,
  onChange,
  error,
}: {
  legend: string;
  name: string;
  options: { kind: TokenKind; label: string; disabled?: boolean }[];
  value: TokenKind | undefined;
  onChange: (k: TokenKind) => void;
  error?: string;
}) {
  return (
    <fieldset className={styles.radios}>
      <legend>{legend}</legend>
      {options.map((o) => (
        <label key={o.kind} className={`${styles.radio} ${o.disabled ? styles.radioOff : ""}`}>
          <input type="radio" name={name} checked={value === o.kind} disabled={o.disabled} onChange={() => onChange(o.kind)} />
          {o.label}
        </label>
      ))}
      {error ? <div style={{ color: "var(--color-red)", fontSize: "var(--fs-13)" }}>{error}</div> : null}
    </fieldset>
  );
}

const FORBIDDEN = "You are no longer a manager. Reload the page to see your current access.";

export function AssignDialog({
  member,
  poolLeft,
  periodEndsAt,
  presetKind,
  fallbackFocus,
  onClose,
  onDone,
  onStale,
}: {
  member: TeamMember;
  poolLeft: number;
  periodEndsAt: string;
  presetKind?: TokenKind;
  fallbackFocus?: RefObject<HTMLElement>;
  onClose: () => void;
  onDone: (message: string) => void;
  onStale: () => void;
}) {
  const name = member.display_name;
  const both = member.has_own_tokens && member.is_manager;
  const [kind, setKind] = useState<TokenKind | undefined>(
    presetKind && ((presetKind === "own" && member.has_own_tokens) || (presetKind === "team" && member.is_manager))
      ? presetKind
      : both
        ? undefined
        : member.has_own_tokens
          ? "own"
          : "team",
  );
  const [amount, setAmount] = useState("");
  const [reason, setReason] = useState("");
  const [pool, setPool] = useState(poolLeft);
  const [alert, setAlert] = useState<string>();
  const [closeOnly, setCloseOnly] = useState(false);
  const [reload, setReload] = useState(false);
  const [busy, setBusy] = useState(false);
  const [errs, setErrs] = useState<{ kind?: string; amount?: string; reason?: string }>({});

  const parsed = parseAmount(amount);
  const label = parsed.ok ? `Assign ${tokensText(parsed.value)}` : "Assign tokens";

  const amountError = (): string | undefined => {
    if (!parsed.ok) {
      return parsed.error === "empty"
        ? "Enter a number of tokens."
        : parsed.error === "nonpositive"
          ? "Enter more than 0. To lower someone's tokens, use Take back."
          : "Use at most three decimals.";
    }
    return parsed.value > pool ? `You have ${tokensText(pool, { team: true, fixed: 1 })} left. Enter ${f1(pool)} or less.` : undefined;
  };

  /** The table of UX 4.1: what each refusal says and what the dialog does next. */
  const refuse = (e: unknown) => {
    const err = e instanceof ApiError ? e : undefined;
    const gone = (text: string) => {
      setAlert(text);
      setCloseOnly(true);
      onStale();
    };
    switch (err?.code) {
      case "team_tokens_insufficient": {
        const left = err.details?.team_tokens_left;
        if (typeof left === "number") {
          setPool(left);
          setAlert(`You have ${tokensText(left, { team: true, fixed: 1 })} left now. Enter ${f1(left)} or less.`);
        } else setAlert(err.message);
        onStale();
        return;
      }
      case "not_found":
        return gone(`${name} is no longer in your team, so you cannot assign tokens to them. The team list has been refreshed.`);
      case "kind_unavailable":
        return gone(`${name} no longer has a role that can receive these tokens. The team list has been refreshed.`);
      case "forbidden":
        setReload(true);
        setAlert(FORBIDDEN);
        setCloseOnly(true);
        return;
      case "validation":
        if (err.field === "reason") setErrs({ reason: err.message });
        else if (err.field === "user_id") {
          setAlert("You cannot assign tokens to yourself.");
          setCloseOnly(true);
        } else setAlert(err.message);
        return;
      default:
        setAlert(err?.message || "Assign failed. Try again.");
    }
  };

  const run = async () => {
    const next: typeof errs = {};
    if (both && !kind) next.kind = "Choose where to add the tokens.";
    const ae = amountError();
    if (ae) next.amount = ae;
    setErrs(next);
    setAlert(undefined);
    if (next.kind || next.amount || !kind || !parsed.ok) return;
    const n = parsed.value;
    setBusy(true);
    try {
      await assignTokens({ user_id: member.id, kind, amount_tokens: n, ...(reason.trim() ? { reason: reason.trim() } : {}) });
      onDone(`Assigned ${tokensText(n, { team: kind === "team" })} to ${name}.`);
    } catch (e) {
      refuse(e);
      setBusy(false);
    }
  };

  const preview = (() => {
    if (!parsed.ok || parsed.value > pool || !kind) return undefined;
    const left = kind === "own" ? member.tokens_left : (member.team?.left_tokens ?? null);
    if (left === null) return undefined;
    const afterN = previewAfter(left, parsed.value);
    const day = lastDayOf(periodEndsAt);
    return kind === "own"
      ? `${name} will have ${tokensText(afterN, { fixed: 1 })} left. Unused tokens expire ${day}.`
      : `${name} will have ${tokensText(afterN, { team: true, fixed: 1 })} left. Unassigned team tokens expire ${day}.`;
  })();

  const context = member.has_own_tokens
    ? `${name} has ${member.tokens_left === null ? "— tokens" : tokensText(member.tokens_left, { fixed: 1 })} left. You have ${tokensText(pool, { team: true, fixed: 1 })} left.`
    : `${name} has ${tokensText(member.team?.left_tokens ?? 0, { team: true, fixed: 1 })} left. You have ${tokensText(pool, { team: true, fixed: 1 })} left.`;

  return (
    <Modal
      open
      title={`Assign tokens to ${name}`}
      onClose={onClose}
      dismissOnBackdrop={false}
      fallbackFocus={fallbackFocus}
      busy={busy}
      footer={
        closeOnly ? (
          <>
            {reload ? (
              <Button variant="primary" onClick={() => window.location.reload()}>
                Reload page
              </Button>
            ) : null}
            <Button onClick={onClose}>Close</Button>
          </>
        ) : (
          <>
            <Button variant="primary" disabled={busy} onClick={() => void run()}>
              {label}
            </Button>
            <Button disabled={busy} onClick={onClose}>
              Cancel
            </Button>
          </>
        )
      }
    >
      <div className={styles.dialogForm}>
        {alert ? <Alert tone="error">{alert}</Alert> : null}
        <p className={styles.sub}>{context}</p>
        {both ? (
          <KindRadios
            legend="Add to"
            name="assign-kind"
            value={kind}
            onChange={(k) => setKind(k)}
            error={errs.kind}
            options={[
              { kind: "own", label: `${possessive(name)} own tokens, to use on setups` },
              { kind: "team", label: `${possessive(name)} team tokens, to assign to their team` },
            ]}
          />
        ) : !member.has_own_tokens ? (
          <p className={styles.sub}>Adds to {possessive(name)} team tokens, to assign to their team.</p>
        ) : null}
        <Field label="Amount (tokens)" error={errs.amount} hint={`Up to ${f1(pool)}, what you have left.`}>
          {(p) => <Input {...p} inputMode="decimal" value={amount} disabled={closeOnly} onChange={(ev) => setAmount(ev.target.value)} />}
        </Field>
        <Field label="Reason (optional)" error={errs.reason} hint={`${name} sees this in their ledger.`}>
          {(p) => <Input {...p} value={reason} disabled={closeOnly} onChange={(ev) => setReason(ev.target.value)} />}
        </Field>
        <p className={styles.sub} aria-live="polite">
          {preview ?? ""}
        </p>
      </div>
    </Modal>
  );
}

/** The sentence under "There is nothing you can take back" (UX 4.2), chosen by the API's reason code. */
export function nothingReason(code: TakeBackReasonCode | undefined, member: TeamMember, kind: TokenKind): string | undefined {
  const name = member.display_name;
  switch (code) {
    case "never_assigned":
      return `You can take back only tokens you assigned this month that they have not spent. You have not assigned ${name} any tokens this month.`;
    case "assigned_spent":
      return `You assigned ${name} ${tokensText(member.this_month.you_assigned_tokens)} this month; their monthly allowance counts as spent first, and they have used all of what you assigned.`;
    case "already_taken_back":
      return `You have already taken back everything you assigned ${name} this month.`;
    case "no_balance":
      return `${name} has no tokens left this month.`;
    case "team_tokens_not_from_you":
      return `You have not assigned ${name} any team tokens this month that they still have.`;
    default:
      return kind === "team" ? `You have not assigned ${name} any team tokens this month that they still have.` : undefined;
  }
}

function whyLine(kind: TokenKind, mode: TakeBackMode, name: string): string {
  if (kind === "team")
    return `You can take back what you assigned to ${possessive(name)} team tokens this month and they have not assigned on. Their monthly team tokens are never taken back.`;
  return mode === "anything_left"
    ? `You can take back anything ${name} has left this month, including their monthly allowance.`
    : `You can take back what you assigned to ${name} this month and they have not spent. Their monthly allowance counts as spent first, and tokens other managers assigned are theirs to take back.`;
}

export function TakeBackDialog({
  member,
  mode: openedMode,
  poolLeft,
  enforcement,
  presetKind,
  fallbackFocus,
  onClose,
  onDone,
  onStale,
}: {
  member: TeamMember;
  mode: TakeBackMode;
  poolLeft: number;
  /** "Block acquiring at zero tokens" is on (from /me); the zero-balance warning appears only then. */
  enforcement: boolean;
  presetKind?: TokenKind;
  fallbackFocus?: RefObject<HTMLElement>;
  onClose: () => void;
  onDone: (message: string) => void;
  onStale: () => void;
}) {
  const name = member.display_name;
  const [mode, setMode] = useState<TakeBackMode>(openedMode);
  const [maxes, setMaxes] = useState<Record<TokenKind, number | null>>({
    own: member.take_back.own.max_tokens,
    team: member.take_back.team.max_tokens,
  });
  const [codes, setCodes] = useState<Record<TokenKind, TakeBackReasonCode>>({
    own: member.take_back.own.reason_code,
    team: member.take_back.team.reason_code,
  });
  const kinds = (["own", "team"] as TokenKind[]).filter((k) => maxes[k] !== null);
  const enabled = kinds.filter((k) => (maxes[k] ?? 0) > 0);
  const [picked, setPicked] = useState<TokenKind | undefined>(
    presetKind && enabled.includes(presetKind) ? presetKind : enabled.length === 1 ? enabled[0] : undefined,
  );
  const kind: TokenKind | undefined = kinds.length === 1 ? kinds[0] : picked && enabled.includes(picked) ? picked : undefined;
  const [amount, setAmount] = useState("");
  const [reason, setReason] = useState("");
  const [alert, setAlert] = useState<string>();
  const [locked, setLocked] = useState(false);
  const [errs, setErrs] = useState<{ kind?: string; amount?: string; reason?: string }>({});
  const [late, setLate] = useState(false);
  const [reload, setReload] = useState(false);
  const [busy, setBusy] = useState(false);

  const readOnly = enabled.length === 0;
  const max = kind ? (maxes[kind] ?? 0) : 0;
  const parsed = parseAmount(amount);
  const label = parsed.ok ? `Take back ${formatTokens(parsed.value)} ${kind === "team" ? "team " : ""}tokens` : "Take back tokens";

  const amountError = (): string | undefined => {
    if (!parsed.ok) {
      return parsed.error === "empty" ? "Enter a number of tokens." : parsed.error === "nonpositive" ? "Enter more than 0." : "Use at most three decimals.";
    }
    return parsed.value > max
      ? kind === "team"
        ? `You can take back at most ${tokensText(max, { team: true, fixed: 1 })} from ${name}.`
        : `You can take back at most ${tokensText(max, { fixed: 1 })} from ${name}.`
      : undefined;
  };

  /** The table of UX 4.2: what each refusal says and what the dialog does next. */
  const refuse = (e: unknown, k: TokenKind) => {
    const err = e instanceof ApiError ? e : undefined;
    const d = err?.details;
    switch (err?.code) {
      case "exceeds_max":
        if (typeof d?.max_tokens === "number") setMaxes((m) => ({ ...m, [k]: d.max_tokens! }));
        setAlert(
          k === "team"
            ? `You can take back at most ${tokensText(d?.max_tokens ?? 0, { fixed: 1 })} from ${possessive(name)} team tokens now. They have assigned some on since you opened this.`
            : `You can take back at most ${tokensText(d?.max_tokens ?? 0, { fixed: 1 })} from ${name} now. They have used some since you opened this.`,
        );
        onStale();
        return;
      case "nothing_to_take_back":
        setMaxes((m) => ({ ...m, [k]: 0 }));
        setCodes((c) => ({ ...c, [k]: d?.reason_code ?? null }));
        if (d?.mode) setMode(d.mode);
        setLate(true);
        setAlert(undefined);
        onStale();
        return;
      case "not_found":
        setAlert(`${name} is no longer in your team, so you cannot take tokens back from them. The team list has been refreshed.`);
        setLocked(true);
        onStale();
        return;
      case "setting_changed":
        if (d?.mode) setMode(d.mode);
        if (typeof d?.max_tokens === "number") setMaxes((m) => ({ ...m, own: d.max_tokens! }));
        if (d?.reason_code !== undefined) setCodes((c) => ({ ...c, own: d.reason_code ?? null }));
        setAlert(`The take-back setting changed. You can now take back up to ${tokensText(d?.max_tokens ?? 0, { fixed: 1 })} from ${name}.`);
        onStale();
        return;
      case "forbidden":
        setAlert(FORBIDDEN);
        setReload(true);
        setLocked(true);
        return;
      case "kind_unavailable":
        setAlert(`${name} no longer has a role that can receive these tokens. The team list has been refreshed.`);
        setLocked(true);
        onStale();
        return;
      case "validation":
        if (err.field === "reason") setErrs((x) => ({ ...x, reason: err.message }));
        else setAlert(err.message);
        return;
      default:
        setAlert(err?.message || "Take back failed. Try again.");
    }
  };

  const run = async () => {
    const next: typeof errs = {};
    if (kinds.length > 1 && !kind) next.kind = "Choose which tokens to take back.";
    else {
      const ae = amountError();
      if (ae) next.amount = ae;
    }
    if (reason.trim() === "") next.reason = `Enter a reason. ${name} sees it in their ledger.`;
    setErrs(next);
    setAlert(undefined);
    if (next.kind || next.amount || next.reason || !kind || !parsed.ok) return;
    const n = parsed.value;
    setBusy(true);
    try {
      await takeBackTokens({ user_id: member.id, kind, amount_tokens: n, reason: reason.trim(), ...(kind === "own" ? { seen_mode: mode } : {}) });
      onDone(`Took back ${tokensText(n, { team: kind === "team" })} from ${name}. They are back in your team tokens.`);
    } catch (e) {
      refuse(e, kind);
      setBusy(false);
    }
  };

  const shownAlert = alert;
  const reasonError = errs.reason;

  const left = kind === "team" ? (member.team?.left_tokens ?? null) : member.tokens_left;
  const preview =
    kind && parsed.ok && parsed.value <= max && left !== null
      ? `${name} will have ${tokensText(previewAfter(left, -parsed.value), { team: kind === "team", fixed: 1 })} left. Your team tokens will be ${f1(previewAfter(poolLeft, parsed.value))}.`
      : undefined;
  const warn =
    enforcement &&
    kind === "own" &&
    parsed.ok &&
    parsed.value <= max &&
    member.burning.length > 0 &&
    member.tokens_left !== null &&
    previewAfter(member.tokens_left, -parsed.value) <= 0
      ? `${name} is holding ${member.burning.map((b) => b.setup_name).join(", ")}. With 0 tokens left they cannot acquire another setup; the setup they hold keeps charging.`
      : undefined;

  const reasonLines = (["own", "team"] as TokenKind[])
    .filter((k) => maxes[k] === 0)
    .map((k) => nothingReason(codes[k], member, k))
    .filter((s): s is string => !!s)
    .filter((s, i, all) => all.indexOf(s) === i);

  const closeOnly = readOnly || locked;
  return (
    <Modal
      open
      title={`Take back tokens from ${name}`}
      onClose={onClose}
      dismissOnBackdrop={false}
      fallbackFocus={fallbackFocus}
      busy={busy}
      footer={
        closeOnly ? (
          <>
            {reload ? (
              <Button variant="primary" onClick={() => window.location.reload()}>
                Reload page
              </Button>
            ) : null}
            <Button onClick={onClose}>Close</Button>
          </>
        ) : (
          <>
            <Button variant="primary" disabled={busy} onClick={() => void run()}>
              {label}
            </Button>
            <Button disabled={busy} onClick={onClose}>
              Cancel
            </Button>
          </>
        )
      }
    >
      <div className={styles.dialogForm}>
        {shownAlert ? <Alert tone="error">{shownAlert}</Alert> : null}
        {readOnly ? (
          <>
            <p>There is nothing you can take back from {name} now.</p>
            {reasonLines.map((s) => (
              <p key={s} className={styles.sub}>
                {s}
              </p>
            ))}
            {late ? <p className={styles.sub}>They may have spent it since you opened this.</p> : null}
          </>
        ) : locked ? null : (
          <>
            {kinds.length > 1 ? (
              <KindRadios
                legend="Take from"
                name="takeback-kind"
                value={kind}
                onChange={setPicked}
                error={errs.kind}
                options={kinds.map((k) => ({
                  kind: k,
                  disabled: (maxes[k] ?? 0) === 0,
                  label:
                    (maxes[k] ?? 0) === 0
                      ? `${possessive(name)} ${k === "own" ? "own" : "team"} tokens: up to ${f1(0)} (nothing you can take back)`
                      : `${possessive(name)} ${k === "own" ? "own" : "team"} tokens: up to ${f1(maxes[k] ?? 0)}`,
                }))}
              />
            ) : kind ? (
              <p>You can take back up to {tokensText(max, { team: kind === "team", fixed: 1 })}.</p>
            ) : null}
            {kind ? <p className={styles.sub}>{whyLine(kind, mode, name)}</p> : null}
            <Field label="Amount (tokens)" error={errs.amount}>
              {(p) => (
                <div style={{ display: "flex", gap: 12, alignItems: "center" }}>
                  <Input {...p} inputMode="decimal" value={amount} onChange={(ev) => setAmount(ev.target.value)} />
                  {kind && max > 0 ? (
                    <button type="button" className={styles.linkButton} onClick={() => setAmount(String(max))}>
                      Take back all ({f1(max)})
                    </button>
                  ) : null}
                </div>
              )}
            </Field>
            <Field label="Reason (required)" error={reasonError} hint={`${name} sees this in their ledger.`}>
              {(p) => <Input {...p} value={reason} onChange={(ev) => setReason(ev.target.value)} />}
            </Field>
            <p className={styles.sub} aria-live="polite">
              {preview ?? ""}
            </p>
            {warn ? <Alert tone="warning">{warn}</Alert> : null}
          </>
        )}
      </div>
    </Modal>
  );
}
