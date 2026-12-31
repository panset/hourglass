// SPDX-License-Identifier: MIT
// Setups (`/setups`): every setup with its state, holder and cost, acquire (HOLD-1) and release (HOLD-2).
// The row leads with cost, which opens the details panel: the two costs, every label and the raw details (UI-15 to UI-18).
// Every number shown is an API field (UI-1); the one count the page makes is of the rows it draws. Labels are filtered
// through the API by the selector, which the box completes from `label_index` (UI-21); the State filter and the
// exact-match tokens of label values that have no selector term (UI-22) are applied in the browser over the fetched list.
import { useEffect, useId, useRef, useState, type FormEvent } from "react";
import { ApiError, api } from "../../api/client";
import { getMe } from "../../api/endpoints";
import type { Me } from "../../api/types";
import { Alert, Badge, Button, Clip, Field, Select, Table, useToast, type Column } from "../../components";
import { useApi } from "../../hooks/useApi";
import { POLL_INTERVAL_MS } from "../../hooks/usePolling";
import { formatRate } from "../../lib/format";
import { displayNameOf } from "../../lib/person";
import { sessionHasOwnTokens, sessionIsManager } from "../../lib/team";
import { isAdmin, useSession } from "../../shell/session";
import { elapsedSince, type Hold, type Setup, type SetupList } from "../usage/holdApi";
import { AcquireDialog } from "./AcquireDialog";
import { CancelDialog } from "./CancelDialog";
import { DeployDialog } from "./DeployDialog";
import { phaseNews, StatusLines } from "./DeploymentStatus";
import { DetailsDialog, type DetailsAction, type DetailsFocus } from "./DetailsDialog";
import { acquiredText, openRequestOfSetup } from "./openRequest";
import type { RequestTarget } from "./requestDialog";
import { SelectorBox, type SelectorBoxHandle } from "./SelectorBox";
import { snapshotOf, type SetupSnapshot } from "./SetupPanel";
import { OwnerActions, TransferDialog, type TransferSelection } from "./TransferDialog";
import { UndeployDialog } from "./UndeployDialog";
import { useRelease, type ShownHold } from "./useRelease";
import styles from "./setups.module.css";

const getSetups = (selector: string) =>
  api.get<SetupList>(`/api/v1/setups${selector ? `?selector=${encodeURIComponent(selector)}` : ""}`);
const acquireSetup = (id: number) => api.post<Hold>(`/api/v1/setups/${id}/acquire`);

/** The open dialog about a request. `from` is the button of the details that opened it: dismissing it goes back there. */
interface RequestAction {
  kind: "deploy" | "undeploy" | "cancel";
  target: RequestTarget;
  from?: DetailsAction;
}

/** A hold of the viewer's as Release takes it. */
const shownHold = (s: Setup): ShownHold => ({
  holdId: s.holder!.hold_id,
  setup: s.name,
  request: openRequestOfSetup(s),
  releasing: !!s.holder!.release_requested_at,
});

type StateFilter = "" | "free" | "deployed" | "acquired" | "disabled";

/** An exact-match filter of a label value that no selector can express (UI-22). */
interface ExactToken {
  key: string;
  value: string;
}

/** The row count in words, for the status line. */
const shownText = (n: number) => (n === 0 ? "No setups match the filters." : n === 1 ? "1 setup shown." : `${n} setups shown.`);

function stateOf(s: Setup): Exclude<StateFilter, ""> {
  if (s.state === "free") return "free";
  if (s.state === "disabled") return "disabled";
  return s.deployed ? "deployed" : "acquired";
}

/** Why the Acquire buttons are disabled: the API decides (`can_acquire`), the page only words the reason. */
function acquireBlock(me: Me | undefined, manager: boolean): string | undefined {
  if (!me || me.can_acquire) return undefined;
  switch (me.cannot_acquire_reason) {
    case "insufficient_tokens": {
      const base = "Your balance is zero or below, so you cannot acquire setups.";
      // A manager's team tokens cannot pay for their own setups (UX 6.4).
      if (!manager) return base;
      const who = me.manager?.display_name;
      return `${base} Team tokens cannot be used on your own setups; ask ${who ?? "an admin"}${who ? " or an admin" : ""}.`;
    }
    case "hold_limit":
      return `You already hold ${me.hold_count} of ${me.hold_limit} allowed setups.`;
    default:
      return "You cannot acquire setups.";
  }
}

export default function SetupsPage() {
  const session = useSession();
  const toast = useToast();
  const admin = isAdmin(session);
  const localAdmin = session.is_local_admin;
  // A manager-only person can see every setup but acquires none (R2): no action column, one line saying why (UX 7).
  const managerOnly = !localAdmin && !sessionHasOwnTokens(session);
  const noActions = localAdmin || managerOnly;

  const [selectorDraft, setSelectorDraft] = useState("");
  const [selector, setSelector] = useState("");
  const [stateFilter, setStateFilter] = useState<StateFilter>("");
  // Exact-match tokens: one value per key. A token stays in force until it is removed, also when its value has left the index.
  const [tokens, setTokens] = useState<ExactToken[]>([]);
  // The page's one status line (polite). The 60-second refresh announces nothing.
  const [status, setStatus] = useState("");
  // A row count to announce: at once (`after` unset) or when a response newer than `after` is in.
  const countDue = useRef<{ prefix: string; after?: SetupList | null }>();
  const boxRef = useRef<SelectorBoxHandle>(null);
  const exactLeadId = useId();
  const unappliedId = useId();
  const [listOpen, setListOpen] = useState(false);
  // The panel holds the setup's id, not a copy, so it follows each refresh.
  const [detailsId, setDetailsId] = useState<number>();
  const [detailsFocus, setDetailsFocus] = useState<DetailsFocus>("price");
  const lastSnapshot = useRef<SetupSnapshot>();
  const headingRef = useRef<HTMLHeadingElement>(null);
  const [transfer, setTransfer] = useState<TransferSelection>();
  const [acquiring, setAcquiring] = useState<Setup>();
  const [acquireBusy, setAcquireBusy] = useState(false);
  const [acquireError, setAcquireError] = useState<string>();
  const [action, setAction] = useState<RequestAction>();
  // The wider State and action columns, from the first response that offers automated deployment (UX 2.4). They stay
  // until the page is left, so no column moves at a refresh.
  const wide = useRef(false);
  // The viewer's own requests as last seen, to announce a change of phase, and the response they were read from.
  const phases = useRef(new Map<number, string>());
  const phasesOf = useRef<SetupList>();
  const regionRef = useRef<HTMLDivElement>(null);
  // The row whose dialog about a request closed, and the control that got the focus then.
  const returning = useRef<{ id: number; el?: HTMLElement | null }>();

  const poll = { pollMs: POLL_INTERVAL_MS };
  // The newest read of the list: a release may have to wait for its answer.
  const lastRead = useRef<Promise<SetupList>>();
  const setups = useApi(() => (lastRead.current = getSetups(selector)), [selector], poll);
  const me = useApi(getMe, [], { ...poll, enabled: !noActions });

  const data = setups.data;
  if (data?.setups.some((s) => s.automation)) wide.current = true;
  const block = noActions ? undefined : acquireBlock(me.data, sessionIsManager(session));
  // Follow live prices, but never switch a dialog to a replacement offer.
  const openTransfer = (s: Setup) => {
    if (s.holder) setTransfer({ holdId: s.holder.hold_id, version: s.holder.offer_version });
  };
  const transferSetup = transfer && data?.setups.find(({ holder }) =>
    holder?.hold_id === transfer.holdId && !holder.release_requested_at && holder.offer_version === transfer.version
  );

  const labelIndex = data?.label_index ?? [];
  const rows = (data?.setups ?? []).filter((s) => {
    if (stateFilter && stateOf(s) !== stateFilter) return false;
    return tokens.every((t) => s.labels?.[t.key] === t.value);
  });
  const selectorError = setups.error?.code === "invalid_selector" ? setups.error.message : undefined;
  const failed = !!setups.error;

  useEffect(() => {
    if (selectorError) setStatus(`Selector not accepted. ${selectorError}`);
    if (failed) countDue.current = undefined;
  }, [selectorError, failed]);
  // After a filter change the row count is announced: at once for a filter applied in the browser, and for a
  // selector when its response is in. A refresh on its own leaves `countDue` unset and announces nothing.
  // The one exception is a change of phase of the viewer's own request, which they are waiting for (UX 12.5).
  useEffect(() => {
    if (!data) return;
    const said: string[] = [];
    const due = countDue.current;
    if (due && due.after !== data) {
      countDue.current = undefined;
      said.push(due.prefix + shownText(rows.length));
    }
    if (phasesOf.current !== data) {
      phasesOf.current = data;
      for (const s of data.setups) {
        const request = s.automation?.request;
        if (!request) continue;
        const now = `${request.phase}${request.overdue ? " overdue" : ""}`;
        const before = phases.current.get(request.id);
        const news = before !== undefined && before !== now ? phaseNews(request) : undefined;
        if (news) said.push(`${s.name}: ${news}.`);
        phases.current.set(request.id, now);
      }
    }
    if (said.length > 0) setStatus(said.join(" "));
  });

  // After a dialog about a request: focus on the row's Deploy or Undeploy button, else on its status lines, else on the heading (UX 5.2, 12.3).
  // The refresh that follows an accepted request takes the button away, so this looks again until the focus has moved on.
  useEffect(() => {
    const back = returning.current;
    if (!back || action) return;
    if (back.el && (back.el.isConnected || document.activeElement !== document.body)) {
      if (document.activeElement !== back.el) returning.current = undefined;
      return;
    }
    back.el =
      regionRef.current?.querySelector<HTMLElement>(`[data-request="${back.id}"]:not(:disabled)`) ??
      regionRef.current?.querySelector<HTMLElement>(`[data-status="${back.id}"]`) ??
      headingRef.current;
    back.el?.focus();
  });

  /** Applies selector text. The count is announced only when a request follows. */
  const applyText = (text: string) => {
    const next = text.trim();
    if (next !== selector) countDue.current = { prefix: "", after: data ?? null };
    setSelector(next);
  };

  // Another exact value of the same key replaces its token; the same value again changes nothing.
  const addExact = (key: string, value: string) => {
    if (tokens.some((t) => t.key === key && t.value === value)) return;
    const token = { key, value };
    setTokens(tokens.some((t) => t.key === key) ? tokens.map((t) => (t.key === key ? token : t)) : [...tokens, token]);
    countDue.current = { prefix: `Exact-match filter ${key}=${value} added. ` };
  };

  // The removed control is gone, so focus goes to the selector box.
  const removeExact = (token: ExactToken) => {
    setTokens(tokens.filter((t) => t !== token));
    countDue.current = { prefix: `Exact-match filter ${token.key}=${token.value} removed. ` };
    boxRef.current?.focus();
  };

  const clearFilters = () => {
    countDue.current = selector === "" ? undefined : { prefix: "", after: data ?? null };
    setStateFilter("");
    setSelectorDraft("");
    setSelector("");
    setTokens([]);
    setStatus("Filters cleared.");
    boxRef.current?.focus();
  };

  const changeState = (next: StateFilter) => {
    setStateFilter(next);
    countDue.current = { prefix: "" };
  };

  const inForce = stateFilter !== "" || selector !== "" || tokens.length > 0;
  // The box and the applied selector can differ (typing, or an exact-match pick that took a requirement out of
  // the box): the filters-in-force line then names the selector that is in force, and Filter is the way to apply
  // the box. Filter is the filled button only while the list is closed, so it never competes with a suggestion.
  const unapplied = selectorDraft.trim() !== selector;

  // The open panel: the setup as the newest response has it, or, when that response no longer lists it, the
  // last snapshot, whose every value is from one response.
  const liveSnapshot = detailsId === undefined ? undefined : snapshotOf(data, detailsId);
  if (liveSnapshot) lastSnapshot.current = liveSnapshot;
  const kept = lastSnapshot.current;
  const panel = detailsId === undefined ? undefined : (liveSnapshot ?? (kept?.setup.id === detailsId ? kept : undefined));
  const openDetails = (id: number, focus: DetailsFocus) => {
    setDetailsFocus(focus);
    setDetailsId(id);
  };
  const closeDetails = () => setDetailsId(undefined);

  const applySelector = (e: FormEvent) => {
    e.preventDefault();
    applyText(selectorDraft);
  };

  // The error of a list that Release read again: the page then says only what became of the release.
  const failedCheck = useRef<unknown>();
  const reloadAll = () => {
    setups.reload();
    me.reload();
  };

  const confirmAcquire = async (thenDeploy: boolean) => {
    if (!acquiring) return;
    setAcquireBusy(true);
    setAcquireError(undefined);
    try {
      const hold = await acquireSetup(acquiring.id);
      if (thenDeploy) setAction({ kind: "deploy", target: { setupId: acquiring.id, setup: acquiring.name, holdId: hold.id, justAcquired: true } });
      else toast.push(`Acquired ${acquiring.name}.`, "success");
      setAcquiring(undefined);
      reloadAll();
    } catch (e) {
      setAcquireError(e instanceof ApiError ? e.message : "Acquire failed.");
    } finally {
      setAcquireBusy(false);
    }
  };

  const { releasing, error: releaseError, release, dialog: releaseDialog } = useRelease({
    // The page's own list, so that it shows what was read. A failed read has its own message, below.
    readAgain: async (h) => {
      setups.reload();
      const read = lastRead.current!;
      try {
        const now = await read;
        const s = now.setups.find((x) => x.name === h.setup);
        // A selector can hide the setup: that does not mean that the hold is gone.
        if (!s && selector !== "") throw new Error("not in the filtered list");
        return s?.holder?.is_you && s.holder.hold_id === h.holdId ? shownHold(s) : undefined;
      } catch (e) {
        failedCheck.current = e;
        throw e;
      }
    },
    reload: reloadAll,
    headingRef,
  });

  // Line 1: the cost now and at the highest band, as a button that opens the panel. It is the row's only way in.
  // The cost is a number first: text colour, the cost now in bold, a dotted underline as the sign that it opens
  // something. The two API costs are compared, never combined: one value when `now` is not below `at_peak` (one
  // band, weight 0, a band edit before the next poll). Line 2, only for a hold that is not metering: the policy's reason.
  const costCell = (s: Setup) => {
    const { now, at_peak: atPeak } = s.cost_per_hour_tokens;
    const range = now < atPeak;
    const reason = s.state === "held" && s.metering && !s.metering.active ? s.metering.reason : null;
    return (
      <>
        <button type="button" className={styles.costButton} data-cost="" onClick={() => openDetails(s.id, "price")}>
          <span aria-hidden="true">
            <span className={styles.costNow}>{formatRate(now)}</span>
            {range ? (
              <>
                {" now "}
                <span className={styles.costMax}>· up to {formatRate(atPeak)}</span>
              </>
            ) : null}
          </span>
          <span className="sr-only">
            {range ? `${formatRate(now)} tokens per hour now, up to ${formatRate(atPeak)}. ` : `${formatRate(now)} tokens per hour. `}
            Price details for {s.name}
          </span>
        </button>
        {reason ? <span className={styles.costNote}>{reason}</span> : null}
      </>
    );
  };

  const holderCell = (s: Setup) =>
    s.holder ? (
      <>
        <span className={styles.holderLine} data-held="">
          {s.holder.is_you ? <span className={styles.you}>You</span> : <Clip text={displayNameOf(s.holder.name)} max={24} />} · {elapsedSince(s.held_since)}
        </span>
        {s.holder.transfer_offered ? <span className={styles.overdrawnNote}>Transfer offered to you</span> : null}
        {s.holder.overdrawn ? <span className={`${styles.overdrawn} ${styles.overdrawnNote}`}>overdrawn</span> : null}
      </>
    ) : (
      ""
    );

  /** Opens a dialog about a request on the viewer's own hold. */
  const openRequest = (s: Setup, kind: RequestAction["kind"], from?: DetailsAction) => {
    if (!s.holder) return;
    const target = { setupId: s.id, setup: s.name, holdId: s.holder.hold_id, offeredTo: s.holder.transfer_to, last: s.automation?.request };
    setAction({ kind, target: { ...target, change: from === "change" }, from });
  };
  // One dialog at a time: an action of the details closes them and opens its own.
  const actOnRequest = (s: Setup, from: DetailsAction) => {
    const kind = from === "cancel" ? "cancel" : s.automation?.request?.action;
    if (!kind) return;
    closeDetails();
    openRequest(s, kind, from);
  };
  const finishAction = () => {
    if (action) returning.current = { id: action.target.setupId };
    setAction(undefined);
  };
  /** Closed with nothing done: back to the details it came from, as long as they have a request to show. */
  const dismissAction = () => {
    if (action?.from && data?.setups.some((s) => s.id === action.target.setupId && s.automation?.request)) {
      openDetails(action.target.setupId, action.from);
      setAction(undefined);
    } else {
      finishAction();
    }
  };

  // Every column is one line (`nowrap`); the cost cell's reason line has its own width and wraps (UI-20).
  // State, Held by, Cost and the action have a stated width and Setup takes the rest, so no column moves when a
  // state or a holder changes; the action is flush with the table's right edge (UI-27, D105). The second set of widths
  // was measured with three buttons and a status line in the row (tasks/17-ui-row-deploy).
  const w = wide.current ? { state: "224px", holder: "264px", action: "320px" } : { state: "176px", holder: "296px", action: "276px" };
  const allColumns: Column<Setup>[] = [
    {
      key: "name",
      header: "Setup",
      nowrap: true,
      render: (s) => (
        <strong>
          {wide.current ? (
            <span className={styles.nameCut} title={s.name}>
              {s.name}
            </span>
          ) : (
            <Clip text={s.name} max={32} />
          )}
        </strong>
      ),
    },
    {
      key: "state",
      header: "State",
      nowrap: true,
      width: w.state,
      render: (s) =>
        s.state === "free" ? (
          <Badge tone="green">Free</Badge>
        ) : s.state === "disabled" ? (
          <Badge tone="grey">Disabled</Badge>
        ) : (
          <>
            {s.deployed ? <Badge tone="blue">Deployed</Badge> : <Badge tone="grey">{acquiredText(!!s.automation, openRequestOfSetup(s))}</Badge>}
            <StatusLines request={s.automation?.request} setup={s.name} setupId={s.id} onOpen={() => openDetails(s.id, "deployment")} />
          </>
        ),
    },
    { key: "holder", header: "Held by", nowrap: true, width: w.holder, render: holderCell },
    { key: "cost", header: "Cost (tokens / h)", nowrap: true, width: "176px", render: costCell },
    {
      key: "action",
      header: "",
      nowrap: true,
      align: "right",
      width: w.action,
      render: (s) => (
        <span className={styles.actions}>
          {s.holder?.is_you ? (
            s.holder.release_requested_at ? (
              <Badge tone="amber">Releasing</Badge>
            ) : (
              <>
                {s.automation?.can_deploy ? (
                  <Button disabled={releasing === s.holder.hold_id} data-request={s.id} aria-label={`Deploy ${s.name}`} onClick={() => openRequest(s, "deploy")}>
                    Deploy
                  </Button>
                ) : null}
                {s.automation?.can_undeploy ? (
                  <Button disabled={releasing === s.holder.hold_id} data-request={s.id} aria-label={`Undeploy ${s.name}`} onClick={() => openRequest(s, "undeploy")}>
                    Undeploy
                  </Button>
                ) : null}
                <OwnerActions
                  holdId={s.holder.hold_id}
                  pending={!!s.holder.transfer_to}
                  disabled={releasing === s.holder.hold_id}
                  onTransfer={() => openTransfer(s)}
                  onRelease={() => void release(shownHold(s))}
                />
              </>
            )
          ) : null}
          {s.holder?.transfer_offered && !s.holder.release_requested_at ? (
            <Button variant="primary" aria-label={`Review transfer for ${s.name}`} onClick={() => openTransfer(s)}>
              Review
            </Button>
          ) : null}
          {s.state === "free" && !localAdmin ? (
            <Button
              variant="primary"
              disabled={!!block}
              title={block}
              aria-label={`Acquire ${s.name}`}
              onClick={() => {
                setAcquireError(undefined);
                setAcquiring(s);
              }}
            >
              Acquire
            </Button>
          ) : null}
        </span>
      ),
    },
  ];
  // The local admin can neither acquire nor hold: no row has an action, so the column is left out.
  const columns = noActions ? allColumns.filter((c) => c.key !== "action") : allColumns;

  const otherError = setups.error && !selectorError && setups.error !== failedCheck.current ? setups.error : undefined;

  return (
    <div className="page">
      <div ref={regionRef} className={styles.region}>
        <div className={styles.titleRow}>
          <h1 ref={headingRef} tabIndex={-1}>Setups</h1>
          {data ? (
            <div className={styles.summary}>
              {data.summary.deployed} of {data.summary.enabled} setups deployed · {data.summary.free} free
            </div>
          ) : null}
        </div>

        {managerOnly ? (
          <Alert tone="info">
            Your role (manager) does not acquire setups. You can see every setup and who holds it; the people in your team acquire their own.
          </Alert>
        ) : null}

        <div className={styles.filters}>
          <Field label="State">
            {(p) => (
              <Select {...p} className={styles.stateSel} value={stateFilter} onChange={(e) => changeState(e.target.value as StateFilter)}>
                <option value="">All states</option>
                <option value="free">Free</option>
                <option value="deployed">Deployed</option>
                <option value="acquired">Acquired</option>
                {admin ? <option value="disabled">Disabled</option> : null}
              </Select>
            )}
          </Field>
          <form onSubmit={applySelector}>
            <SelectorBox
              ref={boxRef}
              value={selectorDraft}
              onChange={setSelectorDraft}
              onApply={applyText}
              onExact={addExact}
              onAnnounce={setStatus}
              onListOpen={setListOpen}
              labelIndex={labelIndex}
              error={selectorError}
            />
            <Button
              type="submit"
              variant={unapplied && !listOpen ? "primary" : undefined}
              className={styles.filterBtn}
              aria-describedby={unapplied ? unappliedId : undefined}
            >
              Filter
            </Button>
            {unapplied ? (
              <span id={unappliedId} className="sr-only">
                The typed selector is not applied yet.
              </span>
            ) : null}
          </form>
        </div>

        {inForce ? (
          <div className={styles.inForce}>
            {tokens.length > 0 ? (
              <>
                <span id={exactLeadId} className={styles.exactLead}>
                  Exact match:
                </span>
                <ul aria-labelledby={exactLeadId}>
                  {tokens.map((t) => (
                    <li key={t.key} className={styles.token}>
                      <span className={styles.tokenText} title={`${t.key}=${t.value}`}>
                        {t.key}={t.value}
                      </span>
                      <button
                        type="button"
                        className={styles.tokenRemove}
                        aria-label={`Remove exact-match filter ${t.key}=${t.value}`}
                        onClick={() => removeExact(t)}
                      >
                        ×
                      </button>
                    </li>
                  ))}
                </ul>
              </>
            ) : null}
            {selector !== "" && unapplied ? (
              <span className={styles.applied}>
                Selector in force: <code>{selector}</code>
              </span>
            ) : null}
            {data && rows.length > 0 ? <span className={styles.count}>{rows.length === 1 ? "1 setup shown" : `${rows.length} setups shown`}</span> : null}
            <button type="button" className={styles.linkButton} onClick={clearFilters}>
              Clear filters
            </button>
          </div>
        ) : null}
        {data ? (
          <div role="status" className="sr-only">
            {status}
          </div>
        ) : null}

        {block ? <Alert tone="warning">{block}</Alert> : null}
        {releaseError ? <Alert tone="error">{releaseError}</Alert> : null}
        {otherError ? <Alert tone="error">{otherError.message}</Alert> : null}
        {setups.loading && !data ? <p role="status">Loading…</p> : null}
        {data ? (
          <div className={noActions ? undefined : styles.withActions}>
            <Table<Setup>
              label="All setups"
              columns={columns}
              rows={rows}
              rowKey={(s) => s.id}
              emptyMessage={inForce ? "No setups match the filters." : "No setups to show."}
            />
          </div>
        ) : null}

        {panel ? (
          <DetailsDialog
            snapshot={panel}
            listed={!!liveSnapshot}
            focus={detailsFocus}
            onAction={(kind) => actOnRequest(panel.setup, kind)}
            onClose={closeDetails}
            fallbackFocus={headingRef}
          />
        ) : null}

        {transfer ? (
          <TransferDialog setup={transferSetup} block={block} onClose={() => setTransfer(undefined)} reload={reloadAll} />
        ) : null}

        {acquiring ? (
          <AcquireDialog
            setup={acquiring}
            list={data}
            busy={acquireBusy}
            error={acquireError}
            onAcquire={(thenDeploy) => void confirmAcquire(thenDeploy)}
            onCancel={() => setAcquiring(undefined)}
          />
        ) : null}

        {action?.kind === "deploy" ? (
          <DeployDialog target={action.target} onClose={dismissAction} onDone={finishAction} reload={reloadAll} fallbackFocus={headingRef} />
        ) : null}
        {action?.kind === "undeploy" ? (
          <UndeployDialog target={action.target} onClose={dismissAction} onDone={finishAction} reload={reloadAll} fallbackFocus={headingRef} />
        ) : null}
        {action?.kind === "cancel" && action.target.last ? (
          <CancelDialog
            setup={action.target.setup}
            request={action.target.last}
            onClose={dismissAction}
            onDone={finishAction}
            reload={reloadAll}
            fallbackFocus={headingRef}
          />
        ) : null}
        {releaseDialog}
      </div>
    </div>
  );
}
