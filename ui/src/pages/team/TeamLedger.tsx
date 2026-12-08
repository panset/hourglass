// SPDX-License-Identifier: MIT
// A manager's team tokens ledger (UX 3.6): the caller's own on My team, or one manager's on the admin's Manager details.
// Paged like My usage's ledger (UI-8): Month, By day / Every entry, 20 rows, Newer / Older.
import { useState } from "react";
import { Alert, Button, Select, Table, Time, zoneLabel } from "../../components";
import { useApi } from "../../hooks/useApi";
import { POLL_INTERVAL_MS } from "../../hooks/usePolling";
import { formatPeriod, formatTokens } from "../../lib/format";
import { teamLedgerDetail, teamLedgerType, type LedgerSide } from "../../lib/team";
import { getTeamLedgerPage, TEAM_LEDGER_PAGE, type TeamLedgerEntry, type TeamLedgerView } from "./api";
import styles from "./team.module.css";

export function TeamLedger({ managerId, side, headingId }: { managerId?: number; side: LedgerSide; headingId?: string }) {
  const [period, setPeriod] = useState<string>();
  const [view, setView] = useState<TeamLedgerView>("day");
  // Cursors of the pages visited after the first; a cursor belongs to the period and view it came from.
  const [cursors, setCursors] = useState<string[]>([]);
  const cursor = cursors[cursors.length - 1];
  const key = `${managerId ?? ""}|${period ?? ""}|${view}|${cursor ?? ""}`;
  const ledger = useApi(
    async () => ({ key, page: await getTeamLedgerPage(managerId, period, view, cursor) }),
    [managerId, period, view, cursor],
    { pollMs: POLL_INTERVAL_MS },
  );
  const page = ledger.data?.key === key ? ledger.data.page : undefined;
  const options = Array.from(new Set([page?.period, ...(page?.available_periods ?? [])])).filter((p): p is string => !!p).sort().reverse();
  const nextCursor = page?.next_cursor ?? null;
  const reset = () => setCursors([]);

  return (
    <section className={styles.section} aria-labelledby={headingId}>
      <div style={{ display: "flex", flexWrap: "wrap", justifyContent: "space-between", alignItems: "center", gap: 12 }}>
        <h2 id={headingId}>Team tokens ledger</h2>
        {options.length > 0 ? (
          <label className={styles.search}>
            Month
            <Select
              value={period ?? page?.period ?? ""}
              onChange={(e) => {
                setPeriod(e.target.value);
                reset();
              }}
            >
              {options.map((o) => (
                <option key={o} value={o}>
                  {formatPeriod(o)}
                </option>
              ))}
            </Select>
          </label>
        ) : null}
      </div>
      <div className={styles.viewSwitch} role="group" aria-label="Team tokens ledger view">
        <Button
          aria-pressed={view === "day"}
          onClick={() => {
            setView("day");
            reset();
          }}
        >
          By day
        </Button>
        <Button
          aria-pressed={view === "entry"}
          onClick={() => {
            setView("entry");
            reset();
          }}
        >
          Every entry
        </Button>
      </div>
      {ledger.loading && !page ? <p role="status">Loading…</p> : null}
      {ledger.error && !ledger.loading && !page ? (
        <>
          <Alert tone="error">{ledger.error.message}</Alert>
          <div>
            <Button onClick={ledger.reload}>Retry</Button>
          </div>
        </>
      ) : null}
      {page ? (
        <Table<TeamLedgerEntry>
          label="Team tokens ledger"
          rows={page.entries.slice(0, TEAM_LEDGER_PAGE)}
          rowKey={(e) => e.id}
          emptyMessage="No team token entries for this month."
          columns={[
            { key: "when", header: `When (${zoneLabel()})`, nowrap: true, render: (e) => <Time iso={e.created_at} /> },
            { key: "type", header: "Type", render: (e) => teamLedgerType(e, side) },
            { key: "detail", header: "Detail", render: teamLedgerDetail },
            { key: "amount", header: "Amount", align: "right", render: (e) => formatTokens(e.amount_tokens, { signed: true }) },
            { key: "balance", header: "Balance", align: "right", render: (e) => formatTokens(e.balance_after_tokens) },
          ]}
        />
      ) : null}
      <div className={styles.pager}>
        <Button disabled={cursors.length === 0 || ledger.loading} onClick={() => setCursors((c) => c.slice(0, -1))}>
          Newer
        </Button>
        <Button disabled={nextCursor === null || ledger.loading} onClick={() => nextCursor !== null && setCursors((c) => [...c, nextCursor])}>
          Older
        </Button>
      </div>
    </section>
  );
}
