// SPDX-License-Identifier: MIT
// Person details (UX 3.5): a read-only D101 dialog for one team member. It reads the member entry of the /team response,
// so it follows the 60-second refresh; if the person leaves the team the last values stay with a note.
import { Alert, Button, Modal } from "../../components";
import { formatDate, formatDay, formatPeriod, formatRate, formatTokens, tokensText } from "../../lib/format";
import { BarChart } from "../usage/BarChart";
import type { TeamMember, TeamResponse } from "./api";
import styles from "./team.module.css";

const f1 = (n: number) => formatTokens(n, { fixed: 1 });

export function PersonDialog({
  member,
  team,
  viewerId,
  gone,
  poolLeft,
  onAssign,
  onTakeBack,
  onClose,
}: {
  member: TeamMember;
  team: TeamResponse;
  viewerId: number;
  /** The person is no longer in the response: the values are the last loaded and the actions are gone. */
  gone: boolean;
  poolLeft: number;
  onAssign: () => void;
  onTakeBack: () => void;
  onClose: () => void;
}) {
  const name = member.display_name;
  const you = (actor: number | undefined, actorName: string) => (actor !== undefined && actor === viewerId ? "you" : actorName);
  const managerMember = team.members.find((m) => m.id === member.manager_id);
  const managerName = managerMember ? managerMember.display_name : "You";
  const { own, team: teamTb } = member.take_back;
  const both = member.has_own_tokens && member.is_manager;
  const maxText = both
    ? `own tokens ${f1(own.max_tokens ?? 0)}, team tokens ${f1(teamTb.max_tokens ?? 0)}`
    : member.is_manager && !member.has_own_tokens
      ? `${f1(teamTb.max_tokens ?? 0)}`
      : `${f1(own.max_tokens ?? 0)}`;
  const days = team.dates.map((date, i) => ({ date, debited_tokens: member.days.debited_tokens[i] ?? 0 }));
  const canAssign = !gone && !member.has_no_role && poolLeft > 0;

  return (
    <Modal
      open
      title={name}
      onClose={onClose}
      footer={
        <>
          {!gone && !member.has_no_role ? (
            <>
              <Button variant="primary" disabled={!canAssign} onClick={onAssign}>
                Assign
              </Button>
              <Button onClick={onTakeBack}>Take back</Button>
            </>
          ) : null}
          <Button onClick={onClose}>Close</Button>
        </>
      }
    >
      <p className={styles.sub} style={{ margin: "0 0 12px" }}>
        {member.email}
      </p>
      {gone ? <Alert tone="info">{name} is no longer in your team. These are the last values loaded.</Alert> : null}
      <div className={styles.dl}>
        <section aria-label="Tokens">
          <h3>Tokens</h3>
          {member.has_own_tokens && member.tokens_left !== null ? (
            <p>
              Tokens left <strong className={member.overdrawn ? styles.overdrawn : undefined}>{f1(member.tokens_left)}</strong>
              {member.overdrawn ? ", overdrawn" : ""}
            </p>
          ) : null}
          {member.has_own_tokens ? (
            <p className={styles.sub}>
              This month: {formatTokens(member.this_month.allowance_tokens)} allowance
              {member.this_month.assigned_to_them.map((a) => ` + ${formatTokens(a.tokens)} assigned to them by ${you(a.actor_id, a.display_name)}`).join("")}
              {member.this_month.taken_back_from_them.map((a) => ` − ${formatTokens(a.tokens)} taken back from them by ${you(a.actor_id, a.display_name)}`).join("")}
              {member.this_month.granted_tokens !== 0
                ? ` ${member.this_month.granted_tokens < 0 ? "−" : "+"} ${formatTokens(Math.abs(member.this_month.granted_tokens))} granted`
                : ""}
            </p>
          ) : null}
          {member.team ? (
            <p>
              {tokensText(member.team.left_tokens, { team: true })} left of {formatTokens(member.team.monthly_next_tokens)} monthly
            </p>
          ) : null}
        </section>
        <section aria-label="Burning now">
          <h3>Burning now</h3>
          {member.burning.length === 0 ? (
            <p>Not burning</p>
          ) : (
            member.burning.map((b) => (
              <p key={b.hold_id}>
                {b.setup_name} · {formatRate(b.tokens_per_hour)} tokens / h
              </p>
            ))
          )}
          <p className={styles.sub}>
            Projected run-out{" "}
            {!member.has_own_tokens
              ? "—"
              : member.overdrawn
                ? "run out"
                : member.projection === "date" && member.projected_runout_at
                  ? formatDate(member.projected_runout_at)
                  : member.projection === "not_this_month"
                    ? "not this month"
                    : "not burning"}
            , at the last 24 hours' rate
          </p>
        </section>
        <section aria-label="Tokens per day">
          <h3>Tokens per day</h3>
          {days.length === 0 ? (
            <p className={styles.sub}>No usage this period.</p>
          ) : (
            <>
              <BarChart days={days} highlightLast label={`Bar chart of tokens debited per day in ${formatPeriod(team.period)} for ${name}, today highlighted`} />
              <div style={{ display: "flex", justifyContent: "space-between" }} className={styles.sub}>
                <span>{formatDay(days[0]!.date)}</span>
                <span>{formatDay(days[days.length - 1]!.date)}</span>
              </div>
              <p className={styles.sub}>{tokensText(member.days.total_tokens)} debited</p>
            </>
          )}
        </section>
        <section aria-label={`You and ${name} this month`}>
          <h3>You and {name} this month</h3>
          <p>
            You assigned {formatTokens(member.this_month.you_assigned_tokens)} · You took back {formatTokens(member.this_month.you_took_back_tokens)} · You can
            take back {maxText} now
          </p>
        </section>
        <section aria-label="Manager">
          <h3>Manager</h3>
          <p>{managerName}</p>
        </section>
      </div>
    </Modal>
  );
}
