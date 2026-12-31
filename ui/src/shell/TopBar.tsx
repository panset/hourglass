// SPDX-License-Identifier: MIT
import { NavLink } from "react-router-dom";
import { BrandMark } from "../components";
import { getMe, getPendingUsers, getPressure } from "../api/endpoints";
import { useApi } from "../hooks/useApi";
import { POLL_INTERVAL_MS } from "../hooks/usePolling";
import { formatMultiplier, formatPercent, tokensText } from "../lib/format";
import { sessionIsManager } from "../lib/team";
import { pageRoutes } from "../routes";
import { useBrand } from "./brand";
import { askBeforeLeaving } from "./leaveGuard";
import { useOnMeChanged } from "./meRefresh";
import { isAdmin, useSession, useSessionState } from "./session";
import styles from "./TopBar.module.css";

/** Product name, navigation, user, balance and the lab pressure pill (docs/ui-notes.md "Shared"). */
export function TopBar() {
  const brand = useBrand();
  const session = useSession();
  const { signOut } = useSessionState();
  const admin = isAdmin(session);

  // Live numbers refresh every 60 s (UI-6). The local admin has no balance, so /me is skipped for it.
  const me = useApi(getMe, [], { pollMs: POLL_INTERVAL_MS, enabled: !session.is_local_admin });
  useOnMeChanged(me.reload);
  const pressure = useApi(getPressure, [], { pollMs: POLL_INTERVAL_MS });
  const pending = useApi(getPendingUsers, [], { pollMs: POLL_INTERVAL_MS, enabled: admin });

  const balance = me.data?.balance_tokens;
  // A manager's team tokens (UX 2.1). An older API sends no `team_tokens`: nothing is shown then (U3).
  const teamLeft = sessionIsManager(session) ? me.data?.team_tokens?.left_tokens : undefined;
  // `has_own_tokens` exists from v1.7.0. While /me is unread, and for the local admin (which never reads it), the Teams link
  // stays; the Teams page itself says so when the API is older.
  const teamsKnown = me.data === undefined || me.data.has_own_tokens !== undefined;
  const pendingCount = pending.data?.pending_count ?? 0;

  const link = (path: string, title: string) => {
    const label = path === "/admin/users" && pendingCount > 0 ? `${title} · ${pendingCount} pending` : title;
    return (
      <NavLink key={path} to={path} className={styles.link} onClick={(e) => askBeforeLeaving(e, path)}>
        {label}
      </NavLink>
    );
  };
  const general = pageRoutes.filter((r) => !r.admin && (r.nav?.(session) ?? true));
  const adminRoutes = pageRoutes.filter((r) => r.admin && (r.nav?.(session) ?? true) && (r.path !== "/admin/teams" || teamsKnown));
  const ownText = !session.is_local_admin && typeof balance === "number" ? tokensText(balance) : undefined;
  const teamText = typeof teamLeft === "number" ? tokensText(teamLeft, { team: true }) : undefined;

  return (
    <header className={styles.bar}>
      <span className={styles.brand}>
        <BrandMark />
        {brand.name}
      </span>
      <nav className={styles.nav} aria-label="Main">
        {general.map((r) => link(r.path, r.title))}
        {admin ? (
          <div className={styles.admin}>
            <span className={styles.adminLabel}>Admin</span>
            {adminRoutes.map((r) => link(r.path, r.title))}
          </div>
        ) : null}
      </nav>
      <div className={styles.right}>
        {pressure.data ? (
          <span className={styles.pill}>
            Lab {formatPercent(pressure.data.smoothed)} {"·"} {formatMultiplier(pressure.data.multiplier)}
          </span>
        ) : null}
        {ownText && teamText ? (
          <span className={styles.balance} role="group" aria-label={`${ownText}, ${teamText}`}>
            <span>{ownText}</span>
            <span className={styles.dot} aria-hidden="true">
              {" · "}
            </span>
            <span>{teamText}</span>
          </span>
        ) : ownText || teamText ? (
          <span className={styles.balance}>{ownText ?? teamText}</span>
        ) : null}
        {session.display_name ? (
          <span className={styles.greeting} title={session.display_name}>
            Hello, {session.display_name}
          </span>
        ) : null}
        <button type="button" className={styles.signOut} onClick={() => void signOut()}>
          Sign out
        </button>
      </div>
    </header>
  );
}
