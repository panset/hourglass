// SPDX-License-Identifier: MIT
// Manifest of the role pages. "/" is not a page: the Gate sends admins to /setups and everyone else to /usage (D41). Each page lives alone in pages/<name>/index.tsx (default export) and is
// lazy-loaded. A page task edits only its own directory; adding a seventh page is one line here.
import { lazy, type ComponentType, type LazyExoticComponent } from "react";
import type { Session } from "./api/types";
import { sessionHasOwnTokens, sessionIsManager } from "./lib/team";

export interface PageRoute {
  path: string;
  /** Navigation label (and page title). */
  title: string;
  /** Rendered and routable for admins only (the API enforces; the UI reflects). */
  admin?: boolean;
  /** Whether the navigation lists the page for this session (default: always). The route stays reachable by URL. */
  nav?: (s: Session) => boolean;
  Component: LazyExoticComponent<ComponentType>;
}

export const pageRoutes: PageRoute[] = [
  // My usage is for people with tokens of their own (developer or admin); My team for managers (UX 2.1).
  { path: "/usage", title: "My usage", nav: sessionHasOwnTokens, Component: lazy(() => import("./pages/usage")) },
  { path: "/team", title: "My team", nav: sessionIsManager, Component: lazy(() => import("./pages/team")) },
  { path: "/setups", title: "Setups", Component: lazy(() => import("./pages/setups")) },
  { path: "/admin/users", title: "Users", admin: true, Component: lazy(() => import("./pages/admin-users")) },
  { path: "/admin/teams", title: "Teams", admin: true, Component: lazy(() => import("./pages/admin-teams")) },
  { path: "/admin/setups", title: "Setup inventory", admin: true, Component: lazy(() => import("./pages/admin-setups")) },
  { path: "/admin/settings", title: "Settings", admin: true, Component: lazy(() => import("./pages/admin-settings")) },
  { path: "/admin/automation", title: "Automation", admin: true, Component: lazy(() => import("./pages/admin-automation")) },
  // Reached from the Automation page; no entry of its own.
  { path: "/admin/automation/form", title: "Deployment form", admin: true, nav: () => false, Component: lazy(() => import("./pages/admin-automation/editor")) },
  { path: "/admin/service-accounts", title: "Service accounts", admin: true, Component: lazy(() => import("./pages/admin-service-accounts")) },
  { path: "/admin/audit", title: "Audit log", admin: true, Component: lazy(() => import("./pages/admin-audit")) },
];
