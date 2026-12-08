// SPDX-License-Identifier: MIT
// Teams (`/admin/teams`, admins): the hierarchy as a tree, Add people, Move, Remove, Monthly team tokens and each manager's
// team tokens ledger (UX section 5.2). Every number is an API field (UI-1).
import { useMemo, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { Alert, AppLink, Badge, Button, Clip, Input, Table, TeamToggle, useToast, type Column } from "../../components";
import { useApi } from "../../hooks/useApi";
import { POLL_INTERVAL_MS } from "../../hooks/usePolling";
import { formatMonthStart, formatTokens } from "../../lib/format";
import { notifyMeChanged } from "../../shell/meRefresh";
import { matchesPerson, plural, possessive } from "../../lib/team";
import styles from "../team/team.module.css";
import { getAdminTeams, type AdminTeamPerson, type NotInTeamPerson } from "./api";
import { AddPeopleDialog, AddToTeamDialog, ManagerDetailsDialog, MonthlyDialog, MoveDialog, RemoveDialog } from "./dialogs";
import { MoreMenu } from "./MoreMenu";
import { roleWords, treeRows, type TreeRow } from "./teamsModel";
import local from "./teams.module.css";

const f1 = (n: number) => formatTokens(n, { fixed: 1 });
const NOT_IN_TEAM_SHOWN = 10;

type Dialog =
  | { kind: "add"; id: number }
  | { kind: "addTo"; person: NotInTeamPerson }
  | { kind: "move"; id: number }
  | { kind: "remove"; id: number }
  | { kind: "monthly"; id: number }
  | { kind: "details"; id: number };

export default function AdminTeamsPage() {
  const toast = useToast();
  const navigate = useNavigate();
  const teams = useApi(getAdminTeams, [], { pollMs: POLL_INTERVAL_MS });
  const [query, setQuery] = useState("");
  const [collapsed, setCollapsed] = useState<Set<number>>(new Set());
  const [showAll, setShowAll] = useState(false);
  const [status, setStatus] = useState("");
  const [dialog, setDialog] = useState<Dialog>();
  const headingRef = useRef<HTMLHeadingElement>(null);
  const data = teams.data;
  const people = useMemo(() => data?.people ?? [], [data]);
  const byId = useMemo(() => new Map(people.map((p) => [p.id, p])), [people]);

  const rows = useMemo(() => {
    const q = query.trim();
    if (!q) return treeRows(people, (id) => !collapsed.has(id));
    // A search shows every match with the managers above it, whatever is collapsed.
    const all = treeRows(people, () => true);
    const keep = new Set<number>();
    for (const r of all) {
      if (!matchesPerson(r.person, q)) continue;
      let cur: AdminTeamPerson | undefined = r.person;
      while (cur && !keep.has(cur.id)) {
        keep.add(cur.id);
        cur = cur.manager_id === null ? undefined : byId.get(cur.manager_id);
      }
    }
    return all.filter((r) => keep.has(r.person.id));
  }, [people, collapsed, query, byId]);

  if (teams.loading && !data) {
    return (
      <div className="page">
        <h1>Teams</h1>
        <p role="status">Loading teams…</p>
      </div>
    );
  }
  if (!data) {
    const notAvailable = teams.error?.status === 404;
    return (
      <div className="page">
        <h1>Teams</h1>
        {notAvailable ? (
          <Alert tone="info">Teams are not available yet: the server has not been upgraded to manager roles.</Alert>
        ) : (
          <>
            <Alert tone="error">{teams.error?.message ?? "Could not load teams."}</Alert>
            <div>
              <Button onClick={teams.reload}>Retry</Button>
            </div>
          </>
        )}
      </div>
    );
  }

  const cards = data.cards;
  const from = formatMonthStart(data.period_ends_at);
  const announce = (n: number) => setStatus(`${plural(n, "person", "people")} shown.`);
  const dlgPerson = dialog && "id" in dialog ? byId.get(dialog.id) : undefined;
  const close = () => setDialog(undefined);
  const refresh = () => teams.reload();
  const done = (message: string) => {
    toast.push(message, "success");
    setDialog(undefined);
    refresh();
    notifyMeChanged();
  };
  const managerOf = (p: AdminTeamPerson) => (p.manager_id === null ? undefined : byId.get(p.manager_id));

  const personCell = ({ person: p, depth }: TreeRow) => {
    const tree = !query.trim();
    const open = !collapsed.has(p.id);
    const steps = Math.min(depth, 3);
    const lines = [roleWords(p.roles), p.team && p.team.member_count === 0 ? "No team members yet" : ""].filter(Boolean);
    return (
      <div className={`${styles.person} ${styles.indent}`} style={{ paddingLeft: `calc(${steps} * var(--step, 20px))` }}>
        <div>
          {p.team ? (
            <button type="button" className={styles.name} title={p.display_name} onClick={() => setDialog({ kind: "details", id: p.id })}>
              {p.display_name}
            </button>
          ) : (
            <strong>
              <Clip text={p.display_name} max={32} />
            </strong>
          )}
          {tree && p.team && p.team.direct_report_count > 0 ? (
            <TeamToggle
              name={p.display_name}
              open={open}
              directReports={p.team.direct_report_count}
              onToggle={() => setCollapsed((s) => {
                const n = new Set(s);
                if (n.has(p.id)) n.delete(p.id);
                else n.add(p.id);
                return n;
              })}
            />
          ) : null}
          {p.has_no_role ? <> <Badge tone="grey">No role</Badge></> : null}
          <span className="sr-only">level {depth + 1}</span>
          {lines.length > 0 ? <span className={styles.line2}>{lines.join(" · ")}</span> : null}
        </div>
      </div>
    );
  };

  const actions = ({ person: p, parent }: TreeRow) => {
    const move = () => setDialog({ kind: "move", id: p.id });
    const remove = () => setDialog({ kind: "remove", id: p.id });
    const mgrButtons = p.team ? (
      <>
        <Button aria-label={`Add people to ${possessive(p.display_name)} team`} onClick={() => setDialog({ kind: "add", id: p.id })}>
          Add people
        </Button>
        <Button aria-label={`Set monthly team tokens for ${p.display_name}`} onClick={() => setDialog({ kind: "monthly", id: p.id })}>
          Monthly tokens
        </Button>
      </>
    ) : null;
    if (p.team && parent) {
      return (
        <span className={styles.actions}>
          {mgrButtons}
          <MoreMenu
            label={`More actions for ${p.display_name}`}
            items={[
              { label: "Move", onSelect: move },
              { label: "Remove from team", onSelect: remove },
            ]}
          />
        </span>
      );
    }
    if (p.team) return <span className={styles.actions}>{mgrButtons}</span>;
    return (
      <span className={styles.actions}>
        {p.has_no_role ? null : (
          <Button aria-label={`Move ${p.display_name}`} onClick={move}>
            Move
          </Button>
        )}
        <Button aria-label={`Remove ${p.display_name} from team`} onClick={remove}>
          Remove
        </Button>
      </span>
    );
  };

  const columns: Column<TreeRow>[] = [
    { key: "person", header: "Person", render: personCell },
    {
      key: "monthly",
      header: "Monthly team tokens",
      align: "right",
      width: "176px",
      nowrap: true,
      render: ({ person: p }) =>
        p.team ? (
          <div className={styles.cellStack}>
            <span>{p.team.monthly_set ? formatTokens(p.team.monthly_tokens) : <span className={styles.sub}>not set</span>}</span>
            {p.team.monthly_set && p.team.monthly_next_tokens !== p.team.monthly_tokens ? (
              <span className={styles.line2}>
                {formatTokens(p.team.monthly_next_tokens)} from {from}
              </span>
            ) : null}
          </div>
        ) : null,
    },
    { key: "pool", header: "Team tokens left", align: "right", width: "136px", nowrap: true, render: ({ person: p }) => (p.team ? f1(p.team.team_tokens.left_tokens) : null) },
    {
      key: "left",
      header: "Tokens left",
      align: "right",
      width: "120px",
      nowrap: true,
      render: ({ person: p }) =>
        p.tokens_left === null ? (
          "—"
        ) : (
          <div className={styles.cellStack}>
            <span className={p.overdrawn ? styles.overdrawn : undefined}>{f1(p.tokens_left)}</span>
            {p.overdrawn ? <span className={`${styles.line2} ${styles.overdrawn}`}>overdrawn</span> : null}
          </div>
        ),
    },
    { key: "actions", header: "", align: "right", width: "312px", nowrap: true, render: actions },
  ];

  const notIn = data.not_in_team;
  const notInShown = showAll ? notIn : notIn.slice(0, NOT_IN_TEAM_SHOWN);

  return (
    <div className="page">
      <div className={styles.region}>
        <div className={local.titleRow}>
          <h1 ref={headingRef} tabIndex={-1}>
            Teams
          </h1>
          <span className={local.titleNote}>Only admins change teams. Every change is written to the audit log.</span>
        </div>

        <div className={styles.cards}>
          <section className={styles.card} aria-label="Managers">
            <div className={styles.caption}>Managers</div>
            <div className={styles.value}>{cards.managers}</div>
            <div className={styles.sub}>{cards.managers_with_members} with team members</div>
          </section>
          <section className={styles.card} aria-label="Monthly team tokens">
            <div className={styles.caption}>Monthly team tokens</div>
            <div className={styles.value}>{formatTokens(cards.monthly_this_month_tokens)}</div>
            <div className={styles.sub}>
              this month · {formatTokens(cards.monthly_next_month_tokens)} from {from}
            </div>
          </section>
          <section className={styles.card} aria-label="Not in a team">
            <div className={styles.caption}>Not in a team</div>
            <div className={styles.value}>{cards.not_in_team}</div>
            <div className={styles.sub}>people with a role and no manager</div>
          </section>
        </div>

        {people.length === 0 ? (
          <p>
            Nobody has the manager role yet. Give it on the <AppLink to="/admin/users">Users page</AppLink>, then add people to their team here.
          </p>
        ) : (
          <section className={styles.section} aria-label="Teams section">
            <div className={styles.toolbar}>
              <label className={styles.search}>
                <span className="sr-only">Find a person</span>
                <Input
                  aria-label="Find a person"
                  placeholder="Name or email"
                  value={query}
                  onChange={(e) => {
                    setQuery(e.target.value);
                    const q = e.target.value.trim();
                    announce(q ? people.filter((p) => matchesPerson(p, q)).length : people.length);
                  }}
                />
              </label>
              <span className={styles.expandAll}>
                <button
                  type="button"
                  className={styles.linkButton}
                  onClick={() => {
                    setCollapsed(new Set());
                    setStatus("All teams expanded.");
                  }}
                >
                  Expand all
                </button>
                <span aria-hidden="true">·</span>
                <button
                  type="button"
                  className={styles.linkButton}
                  onClick={() => {
                    setCollapsed(new Set(people.filter((p) => p.team).map((p) => p.id)));
                    setStatus("All teams collapsed.");
                  }}
                >
                  Collapse all
                </button>
              </span>
            </div>
            <div role="status" className="sr-only">
              {status}
            </div>
            <div className={styles.people}>
              <Table<TreeRow>
                stickyHeader
                label="Teams"
                columns={columns}
                rows={rows}
                rowKey={(r) => r.person.id}
                emptyMessage={query.trim() ? `No person matches "${query.trim()}".` : "Nothing to show."}
              />
            </div>
          </section>
        )}

        <section className={styles.section} aria-labelledby="not-in-team-h">
          <h2 id="not-in-team-h">Not in a team · {cards.not_in_team}</h2>
          <Table<NotInTeamPerson>
            label="Not in a team"
            rows={notInShown}
            rowKey={(p) => p.id}
            emptyMessage="Everyone with a role is in a team."
            columns={[
              {
                key: "person",
                header: "Person",
                render: (p) => (
                  <>
                    <strong>
                      <Clip text={p.display_name} max={32} />
                    </strong>
                    <span className={styles.line2}>{p.email}</span>
                  </>
                ),
              },
              { key: "role", header: "Role", render: (p) => roleWords(p.roles) },
              {
                key: "act",
                header: "",
                align: "right",
                render: (p) => (
                  <Button aria-label={`Add ${p.display_name} to a team`} onClick={() => setDialog({ kind: "addTo", person: p })}>
                    Add to a team
                  </Button>
                ),
              },
            ]}
          />
          {!showAll && notIn.length > NOT_IN_TEAM_SHOWN ? (
            <div>
              <Button onClick={() => setShowAll(true)}>Show all {notIn.length}</Button>
            </div>
          ) : null}
        </section>
      </div>

      {dialog?.kind === "add" && dlgPerson ? (
        <AddPeopleDialog manager={dlgPerson} managerName={dlgPerson.display_name} onClose={close} onDone={done} onStale={refresh} />
      ) : null}
      {dialog?.kind === "addTo" ? <AddToTeamDialog person={dialog.person} data={data} onClose={close} onDone={done} onStale={refresh} /> : null}
      {dialog?.kind === "move" && dlgPerson ? (
        <MoveDialog person={dlgPerson} current={managerOf(dlgPerson)} data={data} onClose={close} onDone={done} onStale={refresh} />
      ) : null}
      {dialog?.kind === "remove" && dlgPerson ? (
        <RemoveDialog person={dlgPerson} current={managerOf(dlgPerson)} onClose={close} onDone={done} onStale={refresh} />
      ) : null}
      {dialog?.kind === "monthly" && dlgPerson?.team ? (
        <MonthlyDialog
          person={dlgPerson}
          manager={managerOf(dlgPerson)}
          periodEndsAt={data.period_ends_at}
          onClose={close}
          onDone={(m) => done(m)}
        />
      ) : null}
      {dialog?.kind === "details" && dlgPerson ? (
        <ManagerDetailsDialog
          person={dlgPerson}
          manager={managerOf(dlgPerson)}
          onGrant={() => navigate(`/admin/users?grant=${dlgPerson.id}`)}
          onClose={close}
        />
      ) : null}
    </div>
  );
}
