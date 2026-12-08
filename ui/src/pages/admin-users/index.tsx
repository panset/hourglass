// SPDX-License-Identifier: MIT
// Users and grants (ADM-1, ADM-5, LED-4, LED-5). Every number shown is an API field (UI-1).
import { useEffect, useState, type ReactNode } from "react";
import { useInRouterContext, useLocation } from "react-router-dom";
import { Alert, AppLink, Badge, Button, Clip, ConfirmDialog, Field, Input, Table, Time } from "../../components";
import { useApi } from "../../hooks/useApi";
import { usePanelFocus } from "../../hooks/usePanelFocus";
import { formatRate, formatTokens, tokensText } from "../../lib/format";
import { displayName } from "../../lib/person";
import { plural, possessive } from "../../lib/team";
import { notifyMeChanged } from "../../shell/meRefresh";
import { useSession } from "../../shell/session";
import { errorText, useAction } from "../admin-shared/useAction";
import shared from "../admin-shared/admin.module.css";
import { Preapprovals } from "./preapprovals";
import { grantTokens, listPending, listUsers, rejectUser, resetBalance, setRoles, type AdminUser, type Role } from "./api";

const ROLES: Role[] = ["developer", "admin"];
/** Manager is offered only when the API knows it (v1.7.0 sends `has_own_tokens`); an older API never sees the checkbox (U3). */
const rolesFor = (managers: boolean): Role[] => (managers ? [...ROLES, "manager"] : ROLES);
const POLL_MS = 60_000;
const LABEL: Record<Role, string> = { developer: "Developer", admin: "Admin", manager: "Manager" };

function RoleBoxes({ id, value, onChange, managers }: { id: string; value: Role[]; onChange: (r: Role[]) => void; managers: boolean }) {
  return (
    <div className={shared.row} role="group" aria-label={`Roles for ${id}`}>
      {rolesFor(managers).map((r) => (
        <label key={r} className={shared.check}>
          <input
            type="checkbox"
            checked={value.includes(r)}
            onChange={(e) => onChange(e.target.checked ? [...value, r] : value.filter((x) => x !== r))}
          />
          {LABEL[r]}
        </label>
      ))}
    </div>
  );
}

const managerNotice = (name: string): ReactNode => (
  <>
    {name} is now a manager. Set their monthly team tokens and add people to their team on the <AppLink to="/admin/teams">Teams page</AppLink>.
  </>
);

function PendingRow({ user, managers, onDone }: { user: AdminUser; managers: boolean; onDone: (notice?: ReactNode) => void }) {
  const [roles, setPicked] = useState<Role[]>([]);
  const act = useAction();
  const approve = async () => {
    if (await act.run(() => setRoles(user.id, roles))) onDone(roles.includes("manager") ? managerNotice(displayName(user)) : undefined);
  };
  const reject = async () => {
    if (await act.run(() => rejectUser(user.id))) onDone();
  };
  return (
    <li className={shared.card}>
      <div className={shared.row}>
        <div className={shared.wide}>
          <div className={shared.name}>{displayName(user)}</div>
          <div className={shared.sub}>{user.email}</div>
        </div>
        <div className={shared.sub}>First sign-in <Time iso={user.first_sign_in_at} /></div>
        <RoleBoxes id={displayName(user)} value={roles} onChange={setPicked} managers={managers} />
        <Button
          variant="primary"
          disabled={act.busy || roles.length === 0}
          onClick={approve}
          aria-label={`Approve ${displayName(user)}`}
        >
          Approve
        </Button>
        <Button disabled={act.busy} onClick={reject} aria-label={`Reject ${displayName(user)}`}>
          Reject
        </Button>
      </div>
      {act.error ? <Alert tone="error">{errorText(act.error)}</Alert> : null}
    </li>
  );
}

function RoleCell({ user, managers, onDone }: { user: AdminUser; managers: boolean; onDone: (notice?: ReactNode) => void }) {
  const [roles, setPicked] = useState<Role[]>(user.roles);
  const [confirming, setConfirming] = useState(false);
  const act = useAction();
  const name = displayName(user);
  const changed = roles.length !== user.roles.length || roles.some((r) => !user.roles.includes(r));
  const had = (r: Role) => user.roles.includes(r);

  // UX 5.1: removing Manager from someone with no team members, and removing Developer from a manager + developer who keeps
  // no Admin, are confirmed first; the API refuses the rest (people in the team, a held setup).
  const dropsManager = had("manager") && !roles.includes("manager") && user.team != null && user.team.member_count === 0;
  const dropsDeveloper = had("developer") && had("manager") && !had("admin") && !roles.includes("developer") && !roles.includes("admin") && roles.includes("manager");

  const send = async () => {
    const ok = await act.run(() => setRoles(user.id, roles));
    setConfirming(false);
    if (ok) onDone(!had("manager") && roles.includes("manager") ? managerNotice(name) : undefined);
  };
  const save = () => {
    if (dropsManager || dropsDeveloper) {
      act.clear();
      setConfirming(true);
    } else void send();
  };

  // The API refuses removing Manager while the person has direct reports: the boxes go back to the saved roles.
  useEffect(() => {
    if (act.error?.code === "has_team_members") setPicked(user.roles);
  }, [act.error]); // eslint-disable-line react-hooks/exhaustive-deps

  const errorMessage = (e: NonNullable<typeof act.error>): string => {
    if (e.code === "has_team_members") {
      const n = e.details?.direct_report_count ?? 0;
      return `${name} still has ${plural(n, "direct report")}. Move them to another manager or remove them from the team on the Teams page first.`;
    }
    if (e.code === "has_active_hold" && roles.length > 0 && had("developer") && !roles.includes("developer")) {
      const setup = user.active_holds[0]?.setup_name;
      if (setup) return `${name} holds ${setup}. Release or force-release it before removing Developer.`;
    }
    return errorText(e);
  };

  const balance = user.balance_tokens;
  const devBody =
    balance !== null && balance < 0
      ? `${name} will no longer acquire setups and gets no monthly allowance from next month. Their balance of ${tokensText(balance)} is no longer shown and carries into each new month until an admin grants it away. Their team and team tokens do not change.`
      : `${name} will no longer acquire setups and gets no monthly allowance from next month. Their ${balance === null ? "—" : tokensText(balance)} ${balance === 1 ? "is" : "are"} no longer shown and expire at the end of the month as usual. Their team and team tokens do not change.`;
  const left = user.team?.left_tokens ?? 0;
  const mgrBody = `${left > 0 ? `${name} has ${tokensText(left, { team: true })} left. ${left === 1 ? "It expires" : "They expire"} now, and ${possessive(name)} monthly team tokens are set to 0. ` : `${possessive(name)} monthly team tokens are set to 0. `}Tokens ${name} assigned stay with the people who have them.`;
  const title = dropsManager && dropsDeveloper ? `Remove roles from ${name}?` : dropsManager ? `Remove the manager role from ${name}?` : `Remove Developer from ${name}?`;
  const label = dropsManager && dropsDeveloper ? "Remove roles" : dropsManager ? "Remove manager role" : "Remove Developer";

  return (
    <div className={shared.region}>
      <RoleBoxes id={name} value={roles} onChange={setPicked} managers={managers} />
      {user.status === "rejected" ? <Badge tone="grey">Rejected</Badge> : null}
      {changed ? (
        <Button disabled={act.busy} onClick={save} aria-label={`Save roles for ${name}`}>
          Save roles
        </Button>
      ) : null}
      {act.error && !confirming ? <Alert tone="error">{errorMessage(act.error)}</Alert> : null}
      <ConfirmDialog
        open={confirming}
        title={title}
        confirmLabel={label}
        destructive
        busy={act.busy}
        error={act.error ? errorMessage(act.error) : undefined}
        onConfirm={() => void send()}
        onCancel={() => setConfirming(false)}
      >
        {dropsManager ? <p>{mgrBody}</p> : null}
        {dropsDeveloper ? <p>{devBody}</p> : null}
      </ConfirmDialog>
    </div>
  );
}

function GrantPanel({
  user,
  list,
  onClose,
  onDone,
}: {
  user: AdminUser;
  list: { default_allowance_tokens: number; period_ends_at: string };
  onClose: () => void;
  onDone: (message: string) => void;
}) {
  const ownAvailable = user.has_own_tokens ?? user.balance_tokens !== null;
  const team = user.team ?? null;
  const both = ownAvailable && team !== null;
  // The kind of tokens a Grant adds to: only one exists for most people; with both there is no default (UX 5.1, T5).
  const [kind, setKind] = useState<"own" | "team" | undefined>(both ? undefined : team !== null && !ownAvailable ? "team" : "own");
  const [amount, setAmount] = useState("");
  const [reason, setReason] = useState("");
  const [local, setLocal] = useState<{ amount?: string; reason?: string; kind?: string }>({});
  const [confirmReset, setConfirmReset] = useState(false);
  const grant = useAction();
  const reset = useAction();
  const panelRef = usePanelFocus<HTMLElement>(onClose);
  const name = displayName(user);

  const submitGrant = async () => {
    const n = Number(amount);
    const errs: typeof local = {};
    if (both && !kind) errs.kind = "Choose where to add the tokens.";
    if (amount.trim() === "" || !Number.isFinite(n) || n === 0) errs.amount = "Enter a non-zero number.";
    else if (kind === "team" && team && n < 0 && -n > team.left_tokens)
      errs.amount = `${name} has ${tokensText(team.left_tokens, { team: true })} left. A correction can remove at most ${formatTokens(team.left_tokens)}.`;
    if (reason.trim() === "") errs.reason = "A reason is required.";
    setLocal(errs);
    if (errs.amount || errs.reason || errs.kind) return;
    // `kind` is sent only for team tokens: an own-token grant is the request an older API knows.
    const body = { amount_tokens: n, reason: reason.trim(), ...(kind === "team" ? { kind: "team" as const } : {}) };
    if (await grant.run(() => grantTokens(user.id, body)))
      onDone(`Granted ${tokensText(n, { team: kind === "team", signed: true })} to ${name}.`);
  };
  const askReset = () => {
    if (reason.trim() === "") {
      setLocal({ reason: "A reason is required." });
      return;
    }
    setLocal({});
    reset.clear();
    setConfirmReset(true);
  };
  const doReset = async () => {
    if (await reset.run(() => resetBalance(user.id, reason.trim()))) {
      setConfirmReset(false);
      onDone(`Reset ${name} to ${tokensText(list.default_allowance_tokens)}.`);
    }
  };
  const holds = user.active_holds.map((h) => h.setup_name).join(", ");

  const grantError = (e: NonNullable<typeof grant.error>): string => {
    if (e.code === "team_tokens_insufficient" && typeof e.details?.team_tokens_left === "number")
      return `${name} has ${tokensText(e.details.team_tokens_left, { team: true })} left. A correction can remove at most ${formatTokens(e.details.team_tokens_left)}.`;
    if (e.code === "no_own_tokens") return `${name} has no own tokens. Give them the Developer or Admin role first.`;
    return errorText(e);
  };

  return (
    <aside ref={panelRef} className={`${shared.panel} ${shared.side}`} aria-label="Grant tokens">
      <h2>Grant tokens to {name}</h2>
      {ownAvailable ? (
        <p className={shared.sub}>
          Balance {formatTokens(user.balance_tokens)}
          {holds ? ` · burning ${formatRate(user.burn_per_hour_tokens)} tokens / h on ${holds}` : ""}
        </p>
      ) : null}
      {team ? (
        <p className={shared.sub}>
          Team tokens {formatTokens(team.left_tokens)} left of {formatTokens(team.monthly_next_tokens)} monthly
        </p>
      ) : null}
      {both ? (
        <fieldset className={shared.fieldset}>
          <legend className={shared.legend}>Add to</legend>
          <div className={shared.row}>
            <label className={shared.check}>
              <input type="radio" name="grant-kind" checked={kind === "own"} onChange={() => setKind("own")} />
              Own tokens
            </label>
            <label className={shared.check}>
              <input type="radio" name="grant-kind" checked={kind === "team"} onChange={() => setKind("team")} />
              Team tokens
            </label>
          </div>
          {local.kind ? <span style={{ color: "var(--color-red)", fontSize: "var(--fs-13)" }}>{local.kind}</span> : null}
        </fieldset>
      ) : team && !ownAvailable ? (
        <p className={shared.sub}>Adds to {possessive(name)} team tokens.</p>
      ) : null}
      <Field label="Amount" error={local.amount} hint="Negative amounts correct mistakes.">
        {(p) => <Input {...p} inputMode="decimal" value={amount} onChange={(e) => setAmount(e.target.value)} />}
      </Field>
      <Field label="Reason (required)" error={local.reason}>
        {(p) => <Input {...p} value={reason} onChange={(e) => setReason(e.target.value)} />}
      </Field>
      <p className={shared.sub}>
        Unused tokens expire <Time iso={list.period_ends_at} />; debt carries into the next period. Both actions
        are written to the audit log.
      </p>
      {grant.error ? <Alert tone="error">{grantError(grant.error)}</Alert> : null}
      <div className={shared.row}>
        <Button variant="primary" disabled={grant.busy} onClick={submitGrant}>
          Grant tokens
        </Button>
        {ownAvailable && kind !== "team" ? (
          <Button disabled={grant.busy || reset.busy} onClick={askReset}>
            Reset to {formatTokens(list.default_allowance_tokens)}
          </Button>
        ) : null}
        <Button onClick={onClose}>Cancel</Button>
      </div>
      <ConfirmDialog
        open={confirmReset}
        title={`Reset ${name}'s balance?`}
        confirmLabel="Reset balance"
        busy={reset.busy}
        error={reset.error ? (reset.error.code === "no_own_tokens" ? grantError(reset.error) : errorText(reset.error)) : undefined}
        onConfirm={doReset}
        onCancel={() => setConfirmReset(false)}
      >
        Sets the balance to {tokensText(list.default_allowance_tokens)} and clears carried debt. Reason: {reason}
      </ConfirmDialog>
    </aside>
  );
}

export default function Page() {
  const session = useSession();
  const users = useApi(listUsers, [], { pollMs: POLL_MS });
  const pending = useApi(listPending, [], { pollMs: POLL_MS });
  // Teams > Manager details sends the admin here with `?grant=<id>` to open that person's Grant panel.
  const inRouter = useInRouterContext();
  // eslint-disable-next-line react-hooks/rules-of-hooks -- a router either wraps the page for its whole life or never does
  const search = inRouter ? useLocation().search : "";
  const [grantFor, setGrantFor] = useState<number | undefined>(() => {
    const id = Number(new URLSearchParams(search).get("grant"));
    return Number.isInteger(id) && id > 0 ? id : undefined;
  });
  const [notice, setNotice] = useState<ReactNode>();

  const refetch = () => {
    users.reload();
    pending.reload();
  };

  if (users.loading || pending.loading)
    return (
      <div className="page">
        <h1>Users</h1>
        <p role="status">Loading users…</p>
      </div>
    );
  const failure = users.error ?? pending.error;
  if (failure || !users.data || !pending.data)
    return (
      <div className="page">
        <h1>Users</h1>
        <Alert tone="error">{failure?.message ?? "Could not load users."}</Alert>
        <div>
          <Button onClick={refetch}>Retry</Button>
        </div>
      </div>
    );

  const list = users.data;
  const everyone = list.users.filter((u) => u.status !== "pending");
  // v1.7.0 sends `has_own_tokens` on every user. Without it this is an older API: no Manager checkbox, Team column or team grants.
  const managers = list.users.some((u) => u.has_own_tokens !== undefined);
  const target = grantFor === undefined ? undefined : everyone.find((u) => u.id === grantFor);

  return (
    <div className="page">
      <h1>Users</h1>
      {notice ? <Alert tone="success">{notice}</Alert> : null}

      <section className={shared.region} aria-labelledby="pending-h">
        <h2 id="pending-h">Pending access requests</h2>
        {pending.data.users.length === 0 ? (
          <p className={shared.note}>No pending access requests.</p>
        ) : (
          <ul style={{ listStyle: "none", margin: 0, padding: 0 }} className={shared.region}>
            {pending.data.users.map((u) => (
              <PendingRow
                key={u.id}
                user={u}
                managers={managers}
                onDone={(n) => {
                  setNotice(n);
                  refetch();
                }}
              />
            ))}
          </ul>
        )}
        <p className={shared.note}>
          New sign-ins have no role and see only the not-authorized page until approved here. Approving credits the
          monthly allowance. Rejected users drop off this list.
        </p>
      </section>

      <div className={shared.columns}>
        <section className={shared.main} aria-labelledby="all-h">
          <h2 id="all-h">All users</h2>
          <Table<AdminUser>
            label="Users"
            rows={everyone}
            rowKey={(u) => u.id}
            emptyMessage="No users yet."
            columns={[
              {
                key: "user",
                header: "User",
                render: (u) => (
                  <>
                    <div className={shared.name}>
                      <Clip text={displayName(u)} max={32} />
                      {u.id === session.user_id ? <span className={shared.sub}> (you)</span> : null}
                    </div>
                    <div className={shared.sub}>
                      {u.is_local_admin ? "Built-in local account" : <Clip text={u.email} max={40} />}
                    </div>
                  </>
                ),
              },
              {
                key: "role",
                header: "Role",
                render: (u) =>
                  u.is_local_admin ? <Badge tone="grey">Admin · fixed</Badge> : <RoleCell
                      key={u.roles.join()}
                      user={u}
                      managers={managers}
                      onDone={(n) => {
                        setNotice(n);
                        refetch();
                      }}
                    />,
              },
              ...(managers
                ? [
                    {
                      key: "team",
                      header: "Team",
                      width: "260px",
                      render: (u: AdminUser) =>
                        u.is_local_admin ? (
                          "—"
                        ) : (
                          <>
                            <div className={shared.sub}>
                              {u.manager ? (
                                <>
                                  Reports to <Clip text={u.manager.display_name} max={24} />
                                </>
                              ) : (
                                "No manager"
                              )}
                            </div>
                            {u.team ? (
                              <div className={shared.sub}>
                                {u.team.monthly_set
                                  ? `Manages ${u.team.direct_report_count} · ${tokensText(u.team.monthly_next_tokens, { team: true })} / month`
                                  : `Manages ${u.team.direct_report_count} · monthly team tokens not set`}
                              </div>
                            ) : null}
                          </>
                        ),
                    },
                  ]
                : []),
              {
                key: "tokens",
                header: "Tokens left",
                render: (u) =>
                  u.is_local_admin ? (
                    "No balance"
                  ) : (
                    // A user with no role has no allowance: the API sends null and the cell shows a dash.
                    <span className={u.overdrawn ? shared.overdrawn : undefined}>
                      {u.roles.length === 0 ? "—" : formatTokens(u.balance_tokens)}
                    </span>
                  ),
              },
              {
                key: "burn",
                header: "Burned this month",
                render: (u) =>
                  u.is_local_admin ? "—" : u.roles.length === 0 ? "—" : formatTokens(u.month_to_date_burn_tokens),
              },
              {
                key: "holding",
                header: "Holding",
                render: (u) =>
                  u.is_local_admin ? "Cannot hold setups" : u.active_holds.map((h) => h.setup_name).join(", "),
              },
              {
                key: "act",
                header: "",
                align: "right",
                render: (u) =>
                  u.is_local_admin || u.roles.length === 0 || (u.balance_tokens === null && !u.team) ? null : (
                    <Button
                      onClick={() => {
                        setNotice(undefined);
                        setGrantFor(u.id);
                      }}
                      aria-label={`Grant to ${displayName(u)}`}
                    >
                      Grant
                    </Button>
                  ),
              },
            ]}
          />
          <p className={shared.note}>The built-in local account is listed first, then overdrawn users, then everyone by name. An admin cannot remove their own admin role.</p>
        </section>

        {target ? (
          <GrantPanel
            key={target.id}
            user={target}
            list={list}
            onClose={() => setGrantFor(undefined)}
            onDone={(message) => {
              setGrantFor(undefined);
              setNotice(message);
              refetch();
              notifyMeChanged();
            }}
          />
        ) : null}
      </div>

      <Preapprovals managers={managers} />
    </div>
  );
}
