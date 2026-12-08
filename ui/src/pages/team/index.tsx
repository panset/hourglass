// SPDX-License-Identifier: MIT
// My team (`/team`, managers): team tokens, the whole team as a tree sorted by column header, Assign and Take back, Person details and the team
// tokens ledger (UX section 3). Every number is an API field (UI-1); the page arranges and formats.
import { useEffect, useMemo, useRef, useState } from "react";
import { getMe } from "../../api/endpoints";
import { Alert, Badge, Button, Clip, Input, Table, TeamToggle, useToast, type Column } from "../../components";
import { useApi } from "../../hooks/useApi";
import { POLL_INTERVAL_MS } from "../../hooks/usePolling";
import { formatDate, formatDateTime, formatMonthStart, formatRate, formatTokens, tokensText } from "../../lib/format";
import { onlyMonthly, plural, possessive, sessionIsManager, teamBreakdown } from "../../lib/team";
import { notifyMeChanged } from "../../shell/meRefresh";
import { useSession } from "../../shell/session";
import { getTeam, type TeamMember, type TeamResponse, type TokenKind } from "./api";
import { MicroStrip, stripLabel } from "./MicroStrip";
import { PersonDialog } from "./PersonDialog";
import { TeamLedger } from "./TeamLedger";
import { defaultExpanded, hasNestedTeams, idsWithReports, nextSort, statusLine, teamRows, type SortKey, type TeamRow, type TeamSort } from "./teamModel";
import { AssignDialog, TakeBackDialog } from "./TransferDialogs";
import styles from "./team.module.css";

const f1 = (n: number) => formatTokens(n, { fixed: 1 });

const storageKey = (userId: number) => `hourglass.team.expanded.${userId}`;
function loadExpanded(userId: number): Set<number> | undefined {
  try {
    const raw = window.localStorage.getItem(storageKey(userId));
    const ids = raw ? (JSON.parse(raw) as unknown) : undefined;
    return Array.isArray(ids) ? new Set(ids.filter((x): x is number => typeof x === "number")) : undefined;
  } catch {
    return undefined;
  }
}
function saveExpanded(userId: number, set: ReadonlySet<number>) {
  try {
    window.localStorage.setItem(storageKey(userId), JSON.stringify([...set]));
  } catch {
    // A per-viewer convenience only: the page works without it.
  }
}

export default function TeamPage() {
  const session = useSession();
  if (!sessionIsManager(session)) {
    return (
      <div className="page">
        <h1>My team</h1>
        <Alert tone="info">You are not a manager, so you have no team. An admin gives the manager role on the Users page.</Alert>
      </div>
    );
  }
  return <TeamBody userId={session.user_id} />;
}

type Dialog = { kind: "assign" | "takeback"; id: number; preset?: TokenKind };

function TeamBody({ userId }: { userId: number }) {
  const toast = useToast();
  const team = useApi(getTeam, [], { pollMs: POLL_INTERVAL_MS });
  // "Block acquiring at zero tokens" decides whether the Take back dialog warns about a zero balance.
  const me = useApi(getMe, [], { pollMs: POLL_INTERVAL_MS });
  const [sort, setSort] = useState<TeamSort>();
  const [query, setQuery] = useState("");
  const [expandedState, setExpanded] = useState<Set<number> | undefined>(() => loadExpanded(userId));
  const [status, setStatus] = useState("");
  const [dialog, setDialog] = useState<Dialog>();
  const [detailsId, setDetailsId] = useState<number>();
  const headingRef = useRef<HTMLHeadingElement>(null);
  const lastMember = useRef<Map<number, TeamMember>>(new Map());
  const [loadedAt, setLoadedAt] = useState<string>();

  const data = team.data;
  useEffect(() => {
    if (data) setLoadedAt(new Date().toISOString());
  }, [data]);
  for (const m of data?.members ?? []) lastMember.current.set(m.id, m);

  const members = data?.members ?? [];
  const expanded = expandedState ?? defaultExpanded(members);
  const rows = useMemo(() => teamRows(members, sort, expanded, query), [members, sort, expanded, query]);
  const byId = useMemo(() => new Map(members.map((m) => [m.id, m])), [members]);

  const setExpandedSaved = (next: Set<number>) => {
    setExpanded(next);
    saveExpanded(userId, next);
  };
  const toggle = (id: number) => {
    const next = new Set(expanded);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    setExpandedSaved(next);
  };
  const announce = (s: TeamSort | undefined, q: string, ex: ReadonlySet<number>) => setStatus(statusLine(s, teamRows(members, s, ex, q).length));
  const sortBy = (key: SortKey) => {
    const next = nextSort(sort, key);
    setSort(next);
    announce(next, query, expanded);
  };
  const header = (key: SortKey): Column<TeamRow>["sort"] => ({
    direction: sort?.key !== key ? "none" : sort.dir === "asc" ? "ascending" : "descending",
    onSort: () => sortBy(key),
  });

  if (team.loading && !data) {
    return (
      <div className="page">
        <h1>My team</h1>
        <p role="status">Loading your team…</p>
      </div>
    );
  }
  if (!data) {
    return (
      <div className="page">
        <h1>My team</h1>
        <Alert tone="error">{team.error?.message ?? "Could not load your team."}</Alert>
        <div>
          <Button onClick={team.reload}>Retry</Button>
        </div>
      </div>
    );
  }

  const tt = data.team_tokens;
  const poolLeft = tt.left_tokens;
  const refill = formatMonthStart(tt.refill_at);
  const managerOfViewer = data.viewer.manager;

  const find = (id: number | undefined) => (id === undefined ? undefined : (byId.get(id) ?? lastMember.current.get(id)));
  const dialogMember = find(dialog?.id);
  const detailsMember = find(detailsId);
  const closeDialog = () => setDialog(undefined);
  const refreshAll = () => {
    team.reload();
  };

  const cards = data.cards;
  const subTeamNames = cards.sub_teams.map((s) => possessive(s.display_name));
  const deeper = cards.member_count - cards.direct_report_count;
  const membersSub =
    cards.member_count === 0
      ? "Nobody reports to you yet"
      : cards.sub_teams.length === 0
        ? "all direct reports"
        : `${plural(cards.direct_report_count, "direct report")} · ${deeper} in ${
            subTeamNames.length <= 2
              ? subTeamNames.join(" and ")
              : `${subTeamNames.slice(0, 2).join(", ")} and ${subTeamNames.length - 2} more`
          } ${subTeamNames.length === 1 ? "team" : "teams"}`;

  let poolSub: string;
  if (onlyMonthly(tt.parts) && !tt.monthly_set) poolSub = "An admin has not set your monthly team tokens yet.";
  else if (onlyMonthly(tt.parts) && tt.monthly_set && tt.parts.monthly_tokens === 0) poolSub = "Your monthly team tokens are 0.";
  else poolSub = teamBreakdown(tt.parts);

  const noPool = poolLeft <= 0;
  const noPoolText =
    tt.monthly_next_tokens === 0 || !tt.monthly_set
      ? "You have no team tokens to assign. An admin sets your monthly team tokens."
      : `You have no team tokens left this month. They refill to ${formatTokens(tt.monthly_next_tokens)} on ${refill}.`;

  const directManagerName = (m: TeamMember) => {
    const mm = byId.get(m.manager_id);
    return mm ? `in ${possessive(mm.display_name)} team` : "your direct report";
  };

  const nameCell = ({ member: m, context }: TeamRow) => {
    const steps = Math.min(m.depth - 1, 3);
    const open = expanded.has(m.id) || query.trim() !== "";
    const lines: string[] = [];
    if (m.is_manager) lines.push("Manager");
    if (m.depth >= 4) lines.push(`level ${m.depth}`);
    return (
      <div className={`${styles.person} ${styles.indent} ${context ? styles.context : ""}`} style={{ paddingLeft: `calc(${steps} * var(--step, 20px))` }}>
        <div>
          <button type="button" className={styles.name} title={m.display_name} onClick={() => setDetailsId(m.id)}>
            {m.display_name}
          </button>
          {(m.team?.direct_report_count ?? 0) > 0 ? (
            <TeamToggle name={m.display_name} open={open} directReports={m.team!.direct_report_count} onToggle={() => toggle(m.id)} />
          ) : null}
          {m.has_no_role ? <> <Badge tone="grey">No role</Badge></> : null}
          <span className="sr-only">
            level {m.depth}, {directManagerName(m)}
          </span>
          {lines.length > 0 ? <span className={styles.line2}>{lines.join(" · ")}</span> : null}
        </div>
      </div>
    );
  };

  const leftCell = ({ member: m }: TeamRow) => (
    <div className={styles.cellStack}>
      {m.has_own_tokens && m.tokens_left !== null ? (
        <span className={`${styles.num} ${m.overdrawn ? styles.overdrawn : ""}`}>{f1(m.tokens_left)}</span>
      ) : (
        <span>—</span>
      )}
      {m.overdrawn ? <span className={`${styles.line2} ${styles.overdrawn}`}>overdrawn</span> : null}
      {m.team ? <span className={styles.line2}>{tokensText(m.team.left_tokens, { team: true })} left</span> : null}
    </div>
  );

  const burningCell = ({ member: m }: TeamRow) => {
    const tb = m.team_burn;
    const teamLine =
      tb && tb.people_burning > 0 ? (
        <span className={styles.line2}>
          Team: {formatRate(tb.burn_per_hour_tokens)} tokens / h · {plural(tb.people_burning, "person", "people")}
        </span>
      ) : null;
    const managerOnly = !m.roles.includes("developer");
    if (m.burning.length === 0) {
      if (tb && managerOnly) return teamLine ?? <span className={styles.sub}>Team not burning</span>;
      if (!teamLine) return <span className={styles.sub}>Not burning</span>;
      return (
        <div className={styles.cellStack}>
          <span className={styles.sub}>Not burning</span>
          {teamLine}
        </div>
      );
    }
    return (
      <div className={styles.cellStack}>
        <span>{formatRate(m.burn_per_hour_tokens)} tokens / h</span>
        <span className={styles.line2} title={m.burning.map((b) => b.setup_name).join(", ")}>
          <Clip text={m.burning.map((b) => b.setup_name).join(", ")} max={24} />
        </span>
        {teamLine}
      </div>
    );
  };

  const runoutCell = ({ member: m }: TeamRow) =>
    !m.has_own_tokens
      ? "—"
      : m.overdrawn
        ? "run out"
        : m.projection === "date" && m.projected_runout_at
          ? formatDate(m.projected_runout_at)
          : m.projection === "not_this_month"
            ? "not this month"
            : "not burning";

  const stripCell = ({ member: m }: TeamRow) =>
    m.days.total_tokens === 0 && m.days.debited_tokens.every((d) => d === 0) ? (
      <span className={styles.sub}>None this month</span>
    ) : (
      <span className={styles.stripCell}>
        <MicroStrip label={stripLabel(m.display_name, m, data.dates)} days={m.days.debited_tokens} dates={data.dates} />
        <span className={styles.sub}>avg {formatRate(m.days.average_tokens)} / day</span>
      </span>
    );

  const actionsCell = ({ member: m }: TeamRow) => {
      if (m.has_no_role) return null;
      return (
        <span className={styles.actions}>
          <Button
            disabled={noPool}
            aria-label={`Assign tokens to ${m.display_name}`}
            onClick={() => setDialog({ kind: "assign", id: m.id })}
          >
            Assign
          </Button>
          <Button aria-label={`Take back tokens from ${m.display_name}`} onClick={() => setDialog({ kind: "takeback", id: m.id })}>
            Take back
          </Button>
        </span>
      );
    };

  const columns: Column<TeamRow>[] = [
    { key: "person", header: "Person", render: nameCell, sort: header("name") },
    { key: "left", header: "Tokens left", align: "right", width: "136px", nowrap: true, render: leftCell, sort: header("left") },
    { key: "burning", header: "Burning now", width: "176px", nowrap: true, render: burningCell, sort: header("burning") },
    { key: "runout", header: "Projected run-out", width: "136px", nowrap: true, render: runoutCell, sort: header("runout") },
    { key: "strip", header: "Tokens per day", width: "176px", nowrap: true, render: stripCell, sort: header("perday") },
    { key: "actions", header: "", align: "right", nowrap: true, width: "216px", render: actionsCell },
  ];

  const empty =
    members.length === 0
      ? "Nobody is in your team yet. An admin adds people to your team on the Teams page."
      : query.trim() !== ""
        ? `No team member matches "${query.trim()}" by name or email.`
        : "Nothing to show.";

  const onDone = (message: string) => {
    toast.push(message, "success");
    setDialog(undefined);
    refreshAll();
    notifyMeChanged();
  };

  return (
    <div className="page">
      <div className={styles.region}>
        <div className={styles.titleBlock}>
          <h1 ref={headingRef} tabIndex={-1}>
            My team
          </h1>
          {managerOfViewer ? <span className={styles.sub}>Your manager is {managerOfViewer.display_name}.</span> : null}
        </div>

        {team.error && data ? (
          <Alert tone="warning">Could not refresh. These are the values from {loadedAt ? formatDateTime(loadedAt) : "earlier"}.</Alert>
        ) : null}

        <div className={styles.cards}>
          <section className={styles.card} aria-label="Team tokens left">
            <div className={styles.caption}>Team tokens left</div>
            <div className={styles.value}>{f1(poolLeft)}</div>
            <div className={styles.sub}>{poolSub}</div>
          </section>
          <section className={styles.card} aria-label="Team burning now">
            <div className={styles.caption}>Team burning now</div>
            <div className={styles.value}>{formatRate(cards.burn_per_hour_tokens)} tokens / h</div>
            <div className={styles.sub}>
              {cards.people_holding > 0
                ? `${plural(cards.people_holding, "person", "people")} holding ${plural(cards.setups_held, "setup")}`
                : "Nobody in your team is holding a setup"}
            </div>
          </section>
          <section className={styles.card} aria-label="Team members">
            <div className={styles.caption}>Team members</div>
            <div className={styles.value}>{cards.member_count}</div>
            <div className={styles.sub}>{membersSub}</div>
          </section>
        </div>

        <section className={styles.section} aria-labelledby="team-h">
          <h2 id="team-h">Team</h2>
          {members.length > 0 ? (
            <div className={styles.toolbar}>
              <label className={styles.search}>
                <span className="sr-only">Find a person</span>
                <Input
                  aria-label="Find a person"
                  placeholder="Name or email"
                  value={query}
                  onChange={(e) => {
                    setQuery(e.target.value);
                    announce(sort, e.target.value, expanded);
                  }}
                />
              </label>
              {hasNestedTeams(members) ? (
                <span className={styles.expandAll}>
                  <button
                    type="button"
                    className={styles.linkButton}
                    onClick={() => {
                      const all = idsWithReports(members);
                      setExpandedSaved(all);
                      announce(sort, query, all);
                    }}
                  >
                    Expand all
                  </button>
                  <span aria-hidden="true">·</span>
                  <button
                    type="button"
                    className={styles.linkButton}
                    onClick={() => {
                      setExpandedSaved(new Set());
                      announce(sort, query, new Set());
                    }}
                  >
                    Collapse all
                  </button>
                </span>
              ) : null}
            </div>
          ) : null}
          <div role="status" className="sr-only">
            {status}
          </div>
          {noPool && members.length > 0 ? <Alert tone="info">{noPoolText}</Alert> : null}
          <div className={styles.people}>
            <Table<TeamRow> label="Team" columns={columns} rows={rows} rowKey={(r) => r.member.id} emptyMessage={empty} stickyHeader />
          </div>
        </section>

        <div className={styles.notes}>
          <p className={styles.note}>
            Tokens you assign come out of your team tokens and are added to the person's tokens. Unassigned team tokens expire at the end of the month; on {refill} your
            team tokens refill to {formatTokens(tt.monthly_next_tokens)}.
          </p>
          {data.viewer.has_own_tokens ? (
            <p className={styles.note}>
              You cannot assign team tokens to yourself. Your own tokens come from your monthly allowance, {managerOfViewer ? "your manager and admins." : "and admins."}
            </p>
          ) : null}
          <p className={styles.note}>
            Projected run-out is at the last 24 hours' rate. Each Tokens per day strip is scaled to that person's busiest day.
          </p>
        </div>

        <TeamLedger side={{ kind: "viewer" }} headingId="team-ledger-h" />
      </div>

      {dialog?.kind === "assign" && dialogMember ? (
        <AssignDialog
          member={dialogMember}
          poolLeft={poolLeft}
          periodEndsAt={data.period_ends_at}
          presetKind={dialog.preset}
          fallbackFocus={headingRef}
          onClose={closeDialog}
          onDone={onDone}
          onStale={refreshAll}
        />
      ) : null}
      {dialog?.kind === "takeback" && dialogMember ? (
        <TakeBackDialog
          member={dialogMember}
          mode={data.take_back_mode}
          poolLeft={poolLeft}
          enforcement={me.data?.enforcement ?? false}
          presetKind={dialog.preset}
          fallbackFocus={headingRef}
          onClose={closeDialog}
          onDone={onDone}
          onStale={refreshAll}
        />
      ) : null}
      {detailsMember && !dialog ? (
        <PersonDialog
          member={detailsMember}
          team={data as TeamResponse}
          viewerId={userId}
          gone={!byId.has(detailsMember.id)}
          poolLeft={poolLeft}
          onAssign={() => {
            setDialog({ kind: "assign", id: detailsMember.id });
            setDetailsId(undefined);
          }}
          onTakeBack={() => {
            setDialog({ kind: "takeback", id: detailsMember.id });
            setDetailsId(undefined);
          }}
          onClose={() => setDetailsId(undefined)}
        />
      ) : null}
    </div>
  );
}
