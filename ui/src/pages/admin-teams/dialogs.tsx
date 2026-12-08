// SPDX-License-Identifier: MIT
// The Teams page dialogs (UX 5.3 to 5.7): Add people, Add to a team, Move, Remove from team, Monthly team tokens, Manager details.
import { useId, useMemo, useState } from "react";
import { ApiError } from "../../api/client";
import { Alert, AppLink, Button, ConfirmDialog, Field, Input, Modal, Select } from "../../components";
import { useApi } from "../../hooks/useApi";
import { formatMonthStart, formatTokens, tokensText } from "../../lib/format";
import { displayName, personOptions } from "../../lib/person";
import { parseAmount, plural, possessive, teamBreakdown } from "../../lib/team";
import { listUsers, type AdminUser } from "../admin-users/api";
import { TeamLedger } from "../team/TeamLedger";
import styles from "../team/team.module.css";
import { addTeamMembers, setMonthlyTokens, setUserManager, type AdminTeamPerson, type AdminTeamsResponse, type MonthlyTokensResult } from "./api";
import { descendants } from "./teamsModel";

const f1 = (n: number) => formatTokens(n, { fixed: 1 });
const MAX_DEPTH = 63;

type Done = (message: string) => void;

// --------------------------------------------------------------------------------------------------------------------
// Add people (5.3) and its mirror "Add to a team"

interface Candidate {
  user: AdminUser;
  status: "free" | "move" | "already" | "cycle" | "self";
}

export function AddPeopleDialog({
  manager,
  managerName,
  onClose,
  onDone,
  onStale,
}: {
  manager: AdminTeamPerson;
  managerName: string;
  onClose: () => void;
  onDone: Done;
  onStale: () => void;
}) {
  const users = useApi(listUsers, []);
  const [query, setQuery] = useState("");
  const [picked, setPicked] = useState<Set<number>>(new Set());
  const [alert, setAlert] = useState<string>();
  const [closeOnly, setCloseOnly] = useState(false);
  const [busy, setBusy] = useState(false);

  const all = users.data?.users ?? [];
  const byId = useMemo(() => new Map(all.map((u) => [u.id, u])), [all]);
  // Everyone above the target manager: they cannot join this team (H2).
  const above = useMemo(() => {
    const out = new Set<number>();
    let cur = byId.get(manager.id)?.manager?.id ?? null;
    while (cur !== null && cur !== undefined && !out.has(cur) && out.size < 100) {
      out.add(cur);
      cur = byId.get(cur)?.manager?.id ?? null;
    }
    return out;
  }, [byId, manager.id]);

  const candidates: Candidate[] = all
    .filter((u) => !u.is_local_admin && u.roles.length > 0 && u.status === "active")
    .map((user): Candidate => {
      const status: Candidate["status"] =
        user.id === manager.id ? "self" : user.manager?.id === manager.id ? "already" : above.has(user.id) ? "cycle" : user.manager ? "move" : "free";
      return { user, status };
    });
  const q = query.trim().toLowerCase();
  const shown = candidates.filter((c) => !q || displayName(c.user).toLowerCase().includes(q) || c.user.email.toLowerCase().includes(q));
  const chosen = candidates.filter((c) => picked.has(c.user.id) && (c.status === "free" || c.status === "move"));
  const moving = chosen.filter((c) => c.status === "move");
  const movingTeams = chosen.filter((c) => c.status === "move" && c.user.team && c.user.roles.includes("manager"));

  const toggle = (id: number) =>
    setPicked((s) => {
      const n = new Set(s);
      if (n.has(id)) n.delete(id);
      else n.add(id);
      return n;
    });

  const summary = (() => {
    if (chosen.length === 0) return "";
    let t = `${plural(chosen.length, "person", "people")} selected.`;
    if (moving.length === 1) t += ` 1 will move from ${possessive(moving[0]!.user.manager!.display_name)} team.`;
    else if (moving.length > 1) t += ` ${moving.length} will move from other teams.`;
    for (const c of movingTeams) t += ` ${displayName(c.user)} is a manager; their team of ${c.user.team?.member_count ?? 0} moves with them.`;
    return t;
  })();

  const label =
    chosen.length === 0 ? "Add people" : `Add ${chosen.length === 1 ? "1 person" : `${chosen.length} people`}${moving.length > 0 ? ` (${moving.length} moves)` : ""}`;

  const submit = async () => {
    const people = chosen.map((c) => ({ user_id: c.user.id, expected_manager_id: c.user.manager?.id ?? null }));
    setBusy(true);
    setAlert(undefined);
    try {
      await addTeamMembers(manager.id, people);
      onDone(chosen.length === 1 ? `Added ${displayName(chosen[0]!.user)} to ${possessive(managerName)} team.` : `Added ${chosen.length} people to ${possessive(managerName)} team.`);
    } catch (e) {
      const err = e instanceof ApiError ? e : undefined;
      const idx = /^people\[(\d+)\]/.exec(err?.field ?? "")?.[1];
      const who = idx !== undefined ? chosen[Number(idx)]?.user : undefined;
      const whoName = who ? displayName(who) : "A person";
      switch (err?.code) {
        case "conflict":
          if (err.field?.endsWith(".user_id")) setAlert(`${whoName} no longer has a role and was not added. Nobody else was added.`);
          else setAlert(`${whoName} was moved to another team since you opened this. Nobody was added. The list has been refreshed.`);
          users.reload();
          onStale();
          break;
        case "hierarchy_too_deep":
          setAlert(`Teams can be at most ${err.details?.max_depth ?? MAX_DEPTH} levels deep. Nobody was added.`);
          break;
        case "hierarchy_cycle": {
          const u = byId.get(err.details?.user_id ?? -1);
          setAlert(
            u
              ? `${displayName(u)} cannot be in ${possessive(managerName)} team, because ${managerName} reports to ${displayName(u)}.`
              : err.message,
          );
          users.reload();
          break;
        }
        case "not_a_manager":
          setAlert(`${managerName} is no longer a manager, so nobody can be added to their team.`);
          setCloseOnly(true);
          break;
        default:
          setAlert(err?.message || "Could not add people. Try again.");
      }
      setBusy(false);
    }
  };

  const note = (c: Candidate) => {
    switch (c.status) {
      case "free":
        return <span className={styles.sub}>No manager</span>;
      case "move":
        return picked.has(c.user.id) ? (
          <strong>Will move from {possessive(c.user.manager!.display_name)} team</strong>
        ) : (
          <span className={styles.sub}>Now in {possessive(c.user.manager!.display_name)} team</span>
        );
      case "already":
        return <span className={styles.sub}>Already in {possessive(managerName)} team</span>;
      case "cycle":
        return <span className={styles.sub}>{managerName} reports to them</span>;
      case "self":
        return <span className={styles.sub}>This is {managerName}</span>;
    }
  };

  return (
    <Modal
      open
      title={`Add people to ${possessive(managerName)} team`}
      onClose={onClose}
      dismissOnBackdrop={false}
      busy={busy}
      footer={
        closeOnly ? (
          <Button onClick={onClose}>Close</Button>
        ) : (
          <>
            <Button variant="primary" disabled={busy || chosen.length === 0} onClick={() => void submit()}>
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
        {users.loading && !users.data ? <p role="status">Loading people…</p> : null}
        {users.error && !users.data ? <Alert tone="error">{users.error.message}</Alert> : null}
        {users.data ? (
          <>
            <Field label="Find people">{(p) => <Input {...p} value={query} onChange={(e) => setQuery(e.target.value)} />}</Field>
            <ul
              aria-label="People"
              style={{ listStyle: "none", margin: 0, padding: 0, maxHeight: 8 * 44, overflowY: "auto", border: "1px solid var(--color-border)", borderRadius: 6 }}
            >
              {shown.length === 0 ? <li style={{ padding: 12 }}>No person matches.</li> : null}
              {shown.map((c) => {
                const disabled = c.status === "already" || c.status === "cycle" || c.status === "self";
                return (
                  <li key={c.user.id} style={{ padding: "6px 12px", borderBottom: "1px solid var(--color-row-rule)" }}>
                    <label className={styles.radio} style={{ alignItems: "center" }}>
                      <input
                        type="checkbox"
                        checked={c.status === "already" || picked.has(c.user.id)}
                        disabled={disabled}
                        onChange={() => toggle(c.user.id)}
                      />
                      <span style={{ flex: 1 }}>
                        <strong>{displayName(c.user)}</strong> <span className={styles.sub}>{c.user.email}</span>
                      </span>
                      {note(c)}
                    </label>
                  </li>
                );
              })}
            </ul>
            <p className={styles.sub} aria-live="polite">
              {summary}
            </p>
            <p className={styles.sub}>
              Tokens people already have stay with them. Their previous manager can no longer see them or take tokens back from them.
            </p>
          </>
        ) : null}
      </div>
    </Modal>
  );
}

/** "Add to a team" from Not in a team: the mirror dialog, one person and a choice of manager. */
export function AddToTeamDialog({
  person,
  data,
  onClose,
  onDone,
  onStale,
}: {
  person: { id: number; display_name: string };
  data: AdminTeamsResponse;
  onClose: () => void;
  onDone: Done;
  onStale: () => void;
}) {
  const [managerId, setManagerId] = useState("");
  const [alert, setAlert] = useState<string>();
  const [closeOnly, setCloseOnly] = useState(false);
  const [busy, setBusy] = useState(false);
  const managers = data.people.filter((p) => p.team && p.id !== person.id);
  const options = personOptions(managers);
  const below = useMemo(() => descendants(data.people, person.id), [data.people, person.id]);

  const submit = async () => {
    const id = Number(managerId);
    const target = managers.find((m) => m.id === id);
    if (!target) return;
    setBusy(true);
    setAlert(undefined);
    try {
      await addTeamMembers(id, [{ user_id: person.id, expected_manager_id: null }]);
      onDone(`Added ${person.display_name} to ${possessive(target.display_name)} team.`);
    } catch (e) {
      const err = e instanceof ApiError ? e : undefined;
      switch (err?.code) {
        case "conflict":
          setAlert(
            err.field?.endsWith(".user_id")
              ? `${person.display_name} no longer has a role and was not added.`
              : `${person.display_name} was moved to another team since you opened this. Nobody was added. The list has been refreshed.`,
          );
          setCloseOnly(true);
          onStale();
          break;
        case "hierarchy_too_deep":
          setAlert(`Teams can be at most ${err.details?.max_depth ?? MAX_DEPTH} levels deep. Nobody was added.`);
          break;
        case "hierarchy_cycle":
          setAlert(`${person.display_name} cannot be in ${possessive(target.display_name)} team, because ${target.display_name} reports to ${person.display_name}.`);
          break;
        case "not_a_manager":
          setAlert(`${target.display_name} is no longer a manager, so nobody can be added to their team.`);
          break;
        default:
          setAlert(err?.message || "Could not add people. Try again.");
      }
      setBusy(false);
    }
  };

  return (
    <Modal
      open
      title={`Add ${person.display_name} to a team`}
      onClose={onClose}
      dismissOnBackdrop={false}
      busy={busy}
      footer={
        closeOnly ? (
          <Button onClick={onClose}>Close</Button>
        ) : (
          <>
            <Button variant="primary" disabled={busy || managerId === ""} onClick={() => void submit()}>
              Add to team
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
        <Field label="Manager">
          {(p) => (
            <Select {...p} value={managerId} onChange={(e) => setManagerId(e.target.value)}>
              <option value="">Choose a manager</option>
              {options.map((o) => (
                <option key={o.id} value={o.id} disabled={below.has(o.id)}>
                  {below.has(o.id) ? `${o.label} (in ${possessive(person.display_name)} team)` : o.label}
                </option>
              ))}
            </Select>
          )}
        </Field>
        <p className={styles.sub}>Tokens {person.display_name} already has stay with them.</p>
      </div>
    </Modal>
  );
}

// --------------------------------------------------------------------------------------------------------------------
// Move (5.4) and Remove (5.5)

export function MoveDialog({
  person,
  current,
  data,
  onClose,
  onDone,
  onStale,
}: {
  person: AdminTeamPerson;
  current: AdminTeamPerson | undefined;
  data: AdminTeamsResponse;
  onClose: () => void;
  onDone: Done;
  onStale: () => void;
}) {
  const name = person.display_name;
  const [target, setTarget] = useState<string>(current ? String(current.id) : "");
  const [alert, setAlert] = useState<string>();
  const [closeOnly, setCloseOnly] = useState(false);
  const [busy, setBusy] = useState(false);
  const below = useMemo(() => descendants(data.people, person.id), [data.people, person.id]);
  const managers = data.people.filter((p) => p.team && p.id !== person.id);
  const options = personOptions(managers);
  const byId = new Map(data.people.map((p) => [p.id, p]));

  const submit = async () => {
    const managerId = target === "none" ? null : Number(target);
    const dest = managerId === null ? undefined : byId.get(managerId);
    setBusy(true);
    setAlert(undefined);
    try {
      await setUserManager(person.id, { manager_id: managerId, expected_manager_id: current?.id ?? null });
      onDone(dest ? `Moved ${name} to ${possessive(dest.display_name)} team.` : `${name} now has no manager.`);
    } catch (e) {
      const err = e instanceof ApiError ? e : undefined;
      switch (err?.code) {
        case "hierarchy_cycle":
          setAlert(`${name} cannot report to ${dest?.display_name ?? "that person"}, because ${dest?.display_name ?? "they"} is in ${possessive(name)} team.`);
          break;
        case "hierarchy_too_deep":
          setAlert(`${name} cannot report to ${dest?.display_name ?? "that person"}: teams can be at most ${err.details?.max_depth ?? MAX_DEPTH} levels deep.`);
          break;
        case "conflict": {
          const now = err.details?.current_manager_id;
          const nowName = typeof now === "number" ? byId.get(now)?.display_name : undefined;
          setAlert(`${name} has been moved since you opened this. ${nowName ? `They are now in ${possessive(nowName)} team.` : "They now have no manager."} The list has been refreshed.`);
          setCloseOnly(true);
          onStale();
          break;
        }
        case "not_a_manager":
          setAlert(`${dest?.display_name ?? "That person"} is no longer a manager.`);
          break;
        default:
          setAlert(err?.message || "Could not move. Try again.");
      }
      setBusy(false);
    }
  };

  return (
    <Modal
      open
      title={`Move ${name} to another manager`}
      onClose={onClose}
      dismissOnBackdrop={false}
      busy={busy}
      footer={
        closeOnly ? (
          <Button onClick={onClose}>Close</Button>
        ) : (
          <>
            <Button variant="primary" disabled={busy || target === "" || target === String(current?.id ?? "none")} onClick={() => void submit()}>
              Move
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
        <p>{current ? `Now in ${possessive(current.display_name)} team.` : "Now with no manager."}</p>
        <Field label="New manager">
          {(p) => (
            <Select {...p} value={target} onChange={(e) => setTarget(e.target.value)}>
              {options.map((o) => (
                <option key={o.id} value={o.id} disabled={o.id === current?.id || below.has(o.id)}>
                  {o.id === current?.id ? `${o.label} (current)` : below.has(o.id) ? `${o.label} (in ${possessive(name)} team)` : o.label}
                </option>
              ))}
              <option value="none">No manager</option>
            </Select>
          )}
        </Field>
        <p className={styles.sub}>
          Tokens {name} already has stay with them. {current ? current.display_name : "Their manager"} can no longer see them or take tokens back from them.
          {person.team ? " Their team of " + person.team.member_count + " moves with them." : ""}
        </p>
      </div>
    </Modal>
  );
}

export function RemoveDialog({
  person,
  current,
  onClose,
  onDone,
  onStale,
}: {
  person: AdminTeamPerson;
  current: AdminTeamPerson | undefined;
  onClose: () => void;
  onDone: Done;
  onStale: () => void;
}) {
  const name = person.display_name;
  const managerName = current?.display_name ?? "their manager";
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();
  const [gone, setGone] = useState(false);
  const confirm = async () => {
    setBusy(true);
    setError(undefined);
    try {
      await setUserManager(person.id, { manager_id: null, expected_manager_id: current?.id ?? null });
      onDone(`Removed ${name} from ${possessive(managerName)} team.`);
    } catch (e) {
      const err = e instanceof ApiError ? e : undefined;
      if (err?.code === "conflict") {
        setError(`${name} is no longer in ${possessive(managerName)} team. The list has been refreshed.`);
        setGone(true);
        onStale();
      } else setError(err?.message || "Could not remove. Try again.");
      setBusy(false);
    }
  };
  if (gone)
    return (
      <Modal open title={`Remove ${name} from ${possessive(managerName)} team?`} onClose={onClose} footer={<Button onClick={onClose}>Close</Button>}>
        <Alert tone="error">{error}</Alert>
      </Modal>
    );
  return (
    <ConfirmDialog
      open
      title={`Remove ${name} from ${possessive(managerName)} team?`}
      confirmLabel="Remove from team"
      destructive
      busy={busy}
      error={error}
      onConfirm={() => void confirm()}
      onCancel={onClose}
    >
      {name} will have no manager. Tokens they already have stay with them, and {managerName} can no longer see them or take tokens back from them.
      {person.team ? " Their own team stays with them." : ""}
    </ConfirmDialog>
  );
}

// --------------------------------------------------------------------------------------------------------------------
// Monthly team tokens (5.6)

export function MonthlyDialog({
  person,
  manager,
  periodEndsAt,
  onClose,
  onDone,
}: {
  person: AdminTeamPerson;
  manager: AdminTeamPerson | undefined;
  periodEndsAt: string;
  onClose: () => void;
  onDone: (message: string, result: MonthlyTokensResult) => void;
}) {
  const name = person.display_name;
  const team = person.team!;
  const [amount, setAmount] = useState(team.monthly_set ? String(team.monthly_next_tokens) : "");
  const [error, setError] = useState<string>();
  const [alert, setAlert] = useState<string>();
  const [closeOnly, setCloseOnly] = useState(false);
  const [busy, setBusy] = useState(false);
  const from = formatMonthStart(periodEndsAt);
  const parsed = parseAmount(amount, { allowZero: true });
  const waiting = team.monthly_set && team.monthly_next_tokens !== team.monthly_tokens;

  const live = (() => {
    if (!parsed.ok) return "";
    const n = formatTokens(parsed.value);
    if (parsed.value === 0) return `From ${from} ${name} gets no team tokens. This month's ${formatTokens(team.team_tokens.left_tokens)} stay until the month ends.`;
    if (team.credits_now_if_saved) return `${name} gets ${tokensText(parsed.value, { team: true })} now, and ${n} at the start of each month.`;
    return `From ${from}. This month ${name} keeps the ${tokensText(team.team_tokens.left_tokens, { team: true })} they have left.`;
  })();

  const save = async () => {
    if (!parsed.ok) {
      setError(
        parsed.error === "empty" ? "Enter a number of tokens. Enter 0 for none." : parsed.error === "nonpositive" ? "Enter 0 or more." : "Use at most three decimals.",
      );
      return;
    }
    setError(undefined);
    setAlert(undefined);
    setBusy(true);
    try {
      const r = await setMonthlyTokens(person.id, parsed.value);
      onDone(
        r.credited_now_tokens > 0
          ? `${name} now has ${tokensText(r.credited_now_tokens, { team: true })}, and gets ${formatTokens(r.monthly_next_tokens)} each month.`
          : `${possessive(name)} monthly team tokens change to ${formatTokens(r.monthly_next_tokens)} from ${r.applies_from ? formatMonthStart(r.applies_from) : from}.`,
        r,
      );
    } catch (e) {
      const err = e instanceof ApiError ? e : undefined;
      if (err?.code === "not_a_manager") {
        setAlert(`${name} is no longer a manager.`);
        setCloseOnly(true);
      } else if (err?.code === "validation") setError(err.message);
      else setAlert(err?.message || "Could not save. Try again.");
      setBusy(false);
    }
  };

  return (
    <Modal
      open
      title={`Monthly team tokens for ${name}`}
      onClose={onClose}
      dismissOnBackdrop={false}
      busy={busy}
      footer={
        closeOnly ? (
          <Button onClick={onClose}>Close</Button>
        ) : (
          <>
            <Button variant="primary" disabled={busy} onClick={() => void save()}>
              Save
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
        {waiting ? <p className={styles.sub}>{formatTokens(team.monthly_next_tokens)} from {from} is waiting. Saving replaces it.</p> : null}
        <Field
          label="Team tokens each month"
          error={error}
          hint={
            <>
              Unassigned team tokens expire at the end of each month and refill to this amount.
              {manager ? ` They are new tokens each month; they do not come out of ${possessive(manager.display_name)} team tokens.` : ""}
            </>
          }
        >
          {(p) => <Input {...p} inputMode="decimal" value={amount} disabled={closeOnly} onChange={(e) => setAmount(e.target.value)} />}
        </Field>
        <p className={styles.sub} aria-live="polite">
          {live}
        </p>
        <p className={styles.sub}>
          To add or remove team tokens this month, use <AppLink to={`/admin/users?grant=${person.id}`}>Grant on the Users page</AppLink>.
        </p>
      </div>
    </Modal>
  );
}

// --------------------------------------------------------------------------------------------------------------------
// Manager details (5.7)

export function ManagerDetailsDialog({
  person,
  manager,
  onGrant,
  onClose,
}: {
  person: AdminTeamPerson;
  manager: AdminTeamPerson | undefined;
  onGrant: () => void;
  onClose: () => void;
}) {
  const id = useId();
  const team = person.team;
  return (
    <Modal
      open
      title={person.display_name}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onGrant}>Grant…</Button>
          <Button onClick={onClose}>Close</Button>
        </>
      }
    >
      {team ? (
        <div className={styles.dialogForm}>
          <section className={styles.card} aria-label="Team tokens left">
            <div className={styles.caption}>Team tokens left</div>
            <div className={styles.value}>{f1(team.team_tokens.left_tokens)}</div>
            <div className={styles.sub}>{teamBreakdown(team.team_tokens.parts)}</div>
          </section>
          <p>{manager ? `Reports to ${manager.display_name}` : "No manager"}</p>
          <p className={styles.sub}>
            {plural(team.direct_report_count, "direct report")} · {plural(team.member_count, "team member")}
          </p>
          <TeamLedger managerId={person.id} side={{ kind: "owner", name: person.display_name }} headingId={id} />
        </div>
      ) : (
        <p>{person.display_name} is no longer a manager.</p>
      )}
    </Modal>
  );
}

