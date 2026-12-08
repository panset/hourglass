// SPDX-License-Identifier: MIT
import type { AnchorHTMLAttributes } from "react";
import { Link, useInRouterContext } from "react-router-dom";

/** A link inside the app: a router Link when there is a router (no page reload), a plain anchor otherwise (isolated page tests). */
export function AppLink({ to, children, ...rest }: { to: string } & Omit<AnchorHTMLAttributes<HTMLAnchorElement>, "href">) {
  const inRouter = useInRouterContext();
  return inRouter ? (
    <Link to={to} {...rest}>
      {children}
    </Link>
  ) : (
    <a href={to} {...rest}>
      {children}
    </a>
  );
}
