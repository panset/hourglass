// SPDX-License-Identifier: MIT
export interface paths {
    "/auth/oidc/start": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Begin the OIDC authorization code flow with PKCE
         * @description Redirects (302) to the issuer's authorization endpoint. The UI links
         *     here from "Sign in with SSO"; it never sees a token (AUTH-1).
         *
         */
        get: operations["oidcStart"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/callback": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Finish the OIDC flow
         * @description Exchanges the code, creates or refreshes the user (AUTH-2), sets the
         *     session cookie and redirects (302) back to the UI at `/`, whatever the
         *     user's roles; the UI decides what to show from `GET /api/v1/session`
         *     (UI-7). On failure it redirects to `/?auth_error=<code>` using an error
         *     code from `ErrorCode`; every failure of the flow is such a redirect,
         *     never a JSON error.
         *
         */
        get: operations["oidcCallback"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/local": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Sign in as the local admin
         * @description Used only by the local `admin` account (AUTH-6). Rate limited to 5
         *     failures per 15 minutes (AUTH-7); 429 `rate_limited` carries
         *     `Retry-After`. Wrong credentials return 401 `unauthenticated`. The
         *     response session may have `must_change_password: true`.
         *
         */
        post: operations["localSignIn"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/local/password": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Change the local admin password
         * @description Minimum 12 characters (AUTH-7). Allowed while `must_change_password`
         *     is true. A wrong `current_password` or a short new one returns 400
         *     `validation` with `field`; wrong passwords count toward the same
         *     5-failures-per-15-minutes limit as sign-in (429 `rate_limited`). Returns the refreshed session.
         *
         */
        post: operations["changeLocalPassword"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/logout": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /** End the session */
        post: operations["logout"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/healthz": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Liveness
         * @description Reports the database and the age of the last successful poll. 503 with the same body when the database is unreachable.
         */
        get: operations["getHealth"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/auth/methods": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Sign-in methods the sign-in page should show
         * @description Nothing else is returned.
         */
        get: operations["getAuthMethods"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/branding": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The product name and logo the UI shows
         * @description Public, because the sign-in page shows it. It holds what the operator
         *     set in the `branding` config block, or the built-in values. Nothing
         *     else is returned.
         *
         */
        get: operations["getBranding"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/branding/logo": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The logo shown beside the product name
         * @description The operator's logo (`branding.logo`), or the built-in mark when none
         *     is set. A UI should draw this only when `logo_url` of
         *     `GET /api/v1/branding` is not null.
         *
         *     The answer carries an `ETag`; send it back in `If-None-Match` to get a
         *     304 when the image has not changed.
         *
         */
        get: operations["getBrandingLogo"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/branding/favicon": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The browser tab icon
         * @description The operator's icon (`branding.favicon`), or the built-in ICO. Link it
         *     as `rel="icon"`.
         *
         *     The answer carries an `ETag`; send it back in `If-None-Match` to get a
         *     304 when the image has not changed.
         *
         */
        get: operations["getBrandingFavicon"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/branding/favicon-scalable": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The browser tab icon for browsers that draw vector icons
         * @description The built-in SVG icon, which follows the light or dark colour scheme.
         *     When the operator set `branding.favicon` this is that same file,
         *     whatever its format, so that no browser shows the built-in icon of a
         *     rebranded deployment.
         *
         *     The answer carries an `ETag`; send it back in `If-None-Match` to get a
         *     304 when the image has not changed.
         *
         */
        get: operations["getBrandingFaviconScalable"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/branding/apple-touch-icon": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The home-screen icon
         * @description The operator's icon (`branding.apple_touch_icon`), or the built-in
         *     180 px PNG. Link it as `rel="apple-touch-icon"`.
         *
         *     The answer carries an `ETag`; send it back in `If-None-Match` to get a
         *     304 when the image has not changed.
         *
         */
        get: operations["getBrandingAppleTouchIcon"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/branding/login-image": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The large image beside the sign-in form
         * @description The operator's image (`branding.login_image`), or the built-in mark
         *     when none is set. A UI should draw this only when `login_image_url`
         *     of `GET /api/v1/branding` is not null.
         *
         *     The answer carries an `ETag`; send it back in `If-None-Match` to get a
         *     304 when the image has not changed.
         *
         */
        get: operations["getBrandingLoginImage"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/session": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Identity, roles, status and CSRF token
         * @description The only data route open to a user with no role (AUTH-5). For such a
         *     user the response holds exactly the `Session` fields and nothing else.
         *     The not-authorized page shows `email` from here.
         *
         */
        get: operations["getSession"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/me": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Balance, burn rate, projection, hold count and limit
         * @description Feeds the top bar balance and the My usage stat cards. The local admin has `balance_tokens: null` and `hold_limit: 0`.
         */
        get: operations["getMe"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/me/holds": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Current and past holds
         * @description Newest first. Without `state` both are returned.
         */
        get: operations["listMyHolds"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/me/ledger": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Own ledger entries for a period
         * @description Newest first, by descending `id`. `period` defaults to the current period; a malformed value is 400 `validation`. `available_periods` feeds the Month select. Without `rollup`, `limit` and `cursor` the response is one entry per stored row of the period, unpaged, with `next_cursor` null (LED-11). `rollup=day` merges the debit rows of one hold and local day (configured timezone), raw or rolled up in storage, into one entry (LED-12). `limit` pages the view and `next_cursor` leads to the next older page; the cursor applies to the view's entries after merging, so a walk returns no entry twice (LED-13). `balance_after_tokens` is the running sum of the view's entries of the period up to and including the entry, in id order, on every page (LED-14). Bad `rollup`, `limit` or `cursor` values are 400 `validation`.
         */
        get: operations["listMyLedger"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/me/usage": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Tokens debited per day
         * @description One entry per calendar day of the period up to today (the whole month for a past period), including zero days.
         */
        get: operations["getMyUsage"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/pressure": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Current lab pressure, multiplier, bands and 7-day history
         * @description Feeds the top bar pill and the My usage pressure card.
         */
        get: operations["getPressure"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/setups": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Setups with labels, weight, state, holder and holder's balance
         * @description Visible to every user with a role. Also returns `display_label_keys`,
         *     kept for compatibility; the Setups page does not read it. Admins
         *     additionally get disabled setups and the `admin` sub-object; for other
         *     users `admin` is null and disabled setups are omitted. `selector` uses
         *     the RULE-2 syntax; a bad one is 400 `invalid_selector` with the parse
         *     error. The state filter and exact-match label tokens are applied
         *     client-side on this list.
         *
         */
        get: operations["listSetups"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/setups/{id}/acquire": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Acquire a free setup
         * @description HOLD-1. Errors (all 409 unless noted): `insufficient_tokens`,
         *     `hold_limit`, `setup_held`, `setup_disabled`, `hook_veto` (message is
         *     the hook's). The local admin cannot acquire: 403 `forbidden`. Unknown
         *     id is 404 `not_found`.
         *
         */
        post: operations["acquireSetup"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/holds/{id}/transfer-recipients": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Find eligible recipients by name or sign-in email
         * @description Only the owner of an active hold without a pending transfer or release may search. Matches a nonblank substring, ignoring case.
         */
        get: operations["listTransferRecipients"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/holds/{id}/transfer": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Offer, accept or cancel a setup ownership transfer
         * @description The owner offers an active hold by the recipient's sign-in email.
         *     Only that recipient may accept, subject to the usual acquisition
         *     checks. Either party can cancel. Acceptance and cancellation require
         *     the offer_version from the setups list or your active holds. A replaced offer returns 409.
         *     No transfer during release. Charges are split at acceptance time.
         *     Acceptance keeps deployment and metering continuous. Refresh the
         *     setups list for the new hold ID. No infrastructure changes.
         *
         */
        post: operations["transferHold"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/holds/{id}/release": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Release a hold, or force-release as admin
         * @description HOLD-2, HOLD-6. The owner or an admin may call it. With an empty body
         *     or `{"force": false}` it is a normal release. While the provider still
         *     reports the setup and `release_requires_teardown` is on, the hold is
         *     not released: the answer is 202 with the still-active hold, whose
         *     `release_requested_at` is set (once; a repeat request returns the same
         *     202 and fires nothing) and `hold.releasing` fires. The hold stays
         *     active and metered, and the collector releases it at the first
         *     successful poll in which the setup is no longer reported. A pending
         *     release cannot be cancelled. In every other situation the release is
         *     immediate (200). `{"force": true, "reason": "..."}` is the admin
         *     force-release: it skips the teardown check, completes a pending release
         *     at once, needs a non-empty reason (400 `validation`, `field` =
         *     `reason`) and is audited. `force` by a non-admin, or a normal release
         *     of another user's hold, is 403 `forbidden`. An already released hold is
         *     409 `conflict`.
         *
         */
        post: operations["releaseHold"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/deployment-form": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The form a developer fills in to ask for a deployment
         * @description DEP-1, DEP-2. The saved form with its revision, which a submit sends
         *     back. 409 `not_configured` when automated deployment is not available
         *     to the caller.
         *
         */
        get: operations["getDeploymentForm"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/setups/{id}/deployment-requests": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Ask for a deployment or an undeploy, or change a scheduled request
         * @description DEP-5, DEP-6, DEP-9 to DEP-12, DEP-18. Only the setup's holder. The
         *     request is checked here first, then the integration service is asked,
         *     and it is stored only when the service accepts. The answer can take as
         *     long as the server's limit on that call.
         *
         *     With `replaces`, the new request takes the place of that scheduled one;
         *     when it is refused or not delivered the scheduled one stands.
         *
         *     Refusals: 409 `not_configured`, automated deployment is not available
         *     to the caller; `hold_ended`, the hold in `hold_id` has ended;
         *     `setup_not_held`; 403 `not_holder`; `conflict`, the setup is being
         *     released, is already deployed (or, for an undeploy, is not), it is not
         *     known yet whether it is, or the request to change has started;
         *     `request_open`, the hold has another open request; `request_ended`, the
         *     request to change has ended; `form_changed`, the form was saved since
         *     `form_revision`; `deployment_refused`, the service refused, with its
         *     message and `details.fields`; `automation_unavailable`, the service did
         *     not answer. 400 `validation` names the member in `field`: `run_at` for
         *     a time that has passed, `answers.<key>` for an answer, with every
         *     message in `details.fields`.
         *
         */
        post: operations["createDeploymentRequest"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/deployment-requests/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read one deployment request
         * @description DEP-14. For its holder and for admins, who read the same. 404 for
         *     anyone else's request. While automated deployment is not available to
         *     the holder, only their open request can be read; anything else is 409
         *     `not_configured`.
         *
         */
        get: operations["getDeploymentRequest"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/deployment-requests/{id}/cancel": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Cancel a deployment request, or close one as admin
         * @description DEP-12. The holder cancels a request that is scheduled, or due and
         *     overdue, with an empty body or `{}`. An admin ends any open request
         *     with a `reason`, which the holder reads and which is audited as
         *     `deployment_request.admin_cancel`. An admin who is the holder and gives
         *     no reason cancels as the holder. 409 `conflict` when it has started,
         *     `request_ended` when it has ended. Who can read the request is as for
         *     the read. The integration service is told.
         *
         */
        post: operations["cancelDeploymentRequest"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/team": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The caller's team at any depth, with every figure My team shows
         * @description Manager roles (MGR-9, MGR-10). The caller's own team only: everyone
         *     below them at any depth, and their own team tokens. No parameter names
         *     another manager. A month rollover that is due runs first, so from
         *     00:00 on the 1st the page shows the new month. The figures are read
         *     in a constant number of statements however big the team is; they may
         *     come from slightly different instants (display only: every write
         *     re-checks). `members` is in "By manager" order: depth first from the
         *     caller, at each level the managers first, then the others, each by
         *     display name ignoring case. Each member with people under them has
         *     `team_burn`, what those people burn now (null for a member with nobody
         *     under them); `total_burn_per_hour_tokens` is the figure to sort a
         *     manager row by. A manager who is not the caller, in the caller's team
         *     or above the caller is named "Another manager", with no id, wherever
         *     an actor appears. The maximum in `take_back` counts only transfers
         *     made after the member's latest expiry of team tokens or reset of own
         *     tokens this month. A caller without the manager role is 403
         *     `forbidden` (admins see teams through the admin routes).
         *
         */
        get: operations["getTeam"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/team/ledger": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The caller's team tokens ledger for a period
         * @description Newest first, by descending `id`, paged and rolled up exactly like `GET /api/v1/me/ledger`. `rollup=day` merges the entries of one type, direction, counterpart, kind and local day. `balance_after_tokens` is the running sum of the view's entries of the period. Entries of amount 0 are left out (they change nothing).
         */
        get: operations["listTeamLedger"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/team/assignments": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Assign team tokens to someone in the caller's team
         * @description MGR-6. From the caller's team tokens to anyone in their team, at any
         *     depth: into their own tokens (`kind: own`, a developer or admin) or into
         *     a sub-manager's team tokens (`kind: team`). The reason is optional.
         *     Errors: 400 `validation` (`field` names it; the caller themselves is
         *     `user_id`); 403 `forbidden` (no longer a manager); 404 `not_found`
         *     (not in the caller's team, whether or not the user exists); 409
         *     `team_tokens_insufficient` (`details.team_tokens_left`),
         *     `kind_unavailable` (the person has no role with that kind of tokens).
         *     The response carries the transfer only; the page refetches the team.
         *
         */
        post: operations["createTeamAssignment"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/team/takebacks": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Take back tokens from someone in the caller's team
         * @description MGR-7. At most the maximum of the take-back setting (`take_back` in
         *     `GET /api/v1/team`); the tokens return to the caller's team tokens.
         *     The reason is required. `seen_mode` is the `take_back_mode` the dialog
         *     showed; it is compared for own tokens only. Errors: 400 `validation`;
         *     403 `forbidden`; 404 `not_found`; 409 `exceeds_max`
         *     (`details.max_tokens`, `mode`), `nothing_to_take_back`
         *     (`details.reason_code`, `mode`), `setting_changed` (own tokens only;
         *     `details.max_tokens`, `mode`, `reason_code`), `kind_unavailable`.
         *
         */
        post: operations["createTeamTakeback"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/users": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List users, with pending count and page totals
         * @description ADM-1, ADM-5. `status=pending` returns only pending requests, oldest
         *     first. Without a filter every user is returned, overdrawn users first
         *     and then by name. `pending_count` (for the navigation "Users · N
         *     pending") and `summary` (the four stat cards) are always present and
         *     ignore the filter. The users-page search box filters this list
         *     client-side.
         *
         */
        get: operations["listAdminUsers"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/users/{id}/roles": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Replace a user's role set
         * @description A non-empty set approves a pending (or rejected) user and credits the
         *     allowance once per period (to a user who can acquire). An empty set
         *     returns the user to unassigned. Errors (409): `has_active_hold`
         *     (leaving a user who holds a setup without developer or admin),
         *     `self_demote` (an admin removing their own `admin`), `last_admin`,
         *     `local_admin_protected` (the local admin), `has_team_members`
         *     (removing `manager` while people report to them,
         *     `details.direct_report_count`). Removing `manager` expires what is
         *     left of their team tokens this month and deletes their monthly amount.
         *
         */
        put: operations["setUserRoles"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/users/{id}/reject": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Reject a pending access request
         * @description The user leaves the pending list and keeps seeing the not-authorized page. Only a `pending` user can be rejected (otherwise 409 `conflict`); the local admin is 409 `local_admin_protected`.
         */
        post: operations["rejectUser"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/users/{id}/grants": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Grant tokens to a user
         * @description LED-4. Negative amounts are allowed for corrections; zero is 400
         *     `validation`. A reason is required. The target must have a role (else
         *     409 `conflict`) and a balance (the local admin is 409
         *     `local_admin_protected`). Own tokens for a user who cannot acquire
         *     (manager only) is 409 `no_own_tokens`. With `kind: team` (MGR-11) the
         *     target must hold the manager role (409 `not_a_manager`) and the
         *     response's `entry` is the team tokens entry, with `kind: team`.
         *
         */
        post: operations["grantTokens"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/users/{id}/reset": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Reset a user's balance to the default allowance
         * @description LED-5. A `reset` entry brings the balance to exactly the default allowance and clears carried debt. A reason is required. Same target rules as grants (own tokens only; 409 `no_own_tokens` for a manager-only user).
         */
        post: operations["resetBalance"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/users/{id}/manager": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Move a user to another manager, or remove them from their team
         * @description MGR-2. `manager_id` null removes the user from their team.
         *     `expected_manager_id` is the manager the dialog showed (null for none);
         *     when it is not the stored one the answer is 409 `conflict` with
         *     `field: expected_manager_id` and `details.current_manager_id`, and
         *     nothing is written. An unchanged manager is 200 with no audit row.
         *     Errors: 400 `validation` (a user reporting to themselves); 404; 409
         *     `local_admin_protected`, `not_a_manager`, `hierarchy_cycle`
         *     (`details.user_id`, `manager_id`), `hierarchy_too_deep`
         *     (`details.max_depth`), `conflict` (stale, or the user is not active or
         *     has no role). Audited as `user.manager`.
         *
         */
        put: operations["setUserManager"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/teams": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Every team, the people outside any team and the cards
         * @description MGR-2, MGR-4. `people` holds every manager and everyone with a
         *     manager, by display name; the tree is built from `manager_id`.
         *     `not_in_team` holds every active user with a role who is neither a
         *     manager nor in a team. A month rollover that is due runs first.
         *
         */
        get: operations["listAdminTeams"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/teams/{id}/ledger": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * A manager's team tokens ledger
         * @description As `GET /api/v1/team/ledger`, for the user `id` (a former manager's history too). Unknown user is 404.
         */
        get: operations["listAdminTeamLedger"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/teams/{id}/members": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Add people to a manager's team
         * @description MGR-2. All or nothing. Each person is checked in request order against
         *     the lines already written by this request: `expected_manager_id` must
         *     be their stored manager (else 409 `conflict`, `field`
         *     `people[i].expected_manager_id`, `details.current_manager_id`), they
         *     must be active with a role and not the local admin (else 409
         *     `conflict`, `field` `people[i].user_id`), and the line must not make a
         *     cycle (409 `hierarchy_cycle`; the manager's own id is one) or a chain
         *     longer than 63 (409 `hierarchy_too_deep`). People may come from other
         *     teams (`moved`). Someone already in this team is a no-op. The manager
         *     `id` must hold the manager role (409 `not_a_manager`); an unknown
         *     person or manager is 404. Audited as `user.manager` per person.
         *
         */
        post: operations["addTeamMembers"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/teams/{id}/monthly-tokens": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Set a manager's monthly team tokens
         * @description MGR-4. The amount each month starts with. A change applies from the
         *     next month start (`applies_from`), except the first amount since the
         *     user last became a manager, which is also credited at once
         *     (`credited_now_tokens`, `applies_from` null); `credits_now_if_saved`
         *     in `GET /api/v1/admin/teams` says beforehand which will happen.
         *     Errors: 400 `validation`; 404; 409 `not_a_manager`. Audited as
         *     `team.monthly_tokens`.
         *
         */
        put: operations["setTeamMonthlyTokens"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/preapprovals": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List pre-approved SSO users from the database and the file
         * @description PRE-5, PRE-6. Every pre-approval, by email: the database list managed
         *     here (`source` = `database`) and the read-only file named by
         *     `preapproved_users_file` (`source` = `config`). An email in both
         *     sources appears twice, the database entry first. A file entry has
         *     `id`, `created_at`, `created_by`, `used_at` and `used_by` null. A
         *     database entry has `used_at` and `used_by` null until a pending SSO
         *     user with that email claim first signs in; an entry is never consumed.
         *     A user who signs in with a matching email claim gets the union of the
         *     roles of both sources.
         *
         */
        get: operations["listPreapprovals"];
        put?: never;
        /**
         * Pre-approve SSO users by email
         * @description PRE-5. Adds 1 to 1,000 emails to the database list with one role set.
         *     An email already in the list gets the new roles and keeps its id,
         *     creator and use record. Emails are stored trimmed and in lower case;
         *     an email given more than once in a request counts once. An email is
         *     valid when it is at most 254 characters after trimming, has exactly
         *     one `@` with text on both sides, and contains no whitespace, comma or
         *     `*`. Roles must not be empty and follow the rules of `setUserRoles`.
         *     All or nothing: any invalid email or role is 400 `validation` naming
         *     the first bad value (`field` = `emails` or `roles`), and nothing is
         *     stored. A pending user is approved at their next sign-in. Audited as
         *     `preapproval.add` with the emails and roles.
         *
         */
        post: operations["addPreapprovals"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/preapprovals/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Remove a pre-approval from the database list
         * @description PRE-5. Removes one database entry. It changes no user, including one
         *     it already approved. File entries have no id and cannot be removed
         *     here. Audited as `preapproval.delete`.
         *
         */
        delete: operations["deletePreapproval"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/setups": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Add a setup
         * @description SET-1 to SET-3. A duplicate name is 409 `conflict`. Invalid labels or `details` (not JSON, over 256 KB) are 400 `validation` with `field`.
         */
        post: operations["createSetup"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/setups/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Replace a setup's editable fields
         * @description Full replacement of `SetupInput`. Setting `enabled: false` on a held setup is 409 `has_active_hold` (SET-5). Changing the name of a held setup is also 409 `has_active_hold` (the name ties the setup to what the provider reports, D40); release the hold first. Other edits to a held setup are allowed. A duplicate name is 409 `conflict`.
         */
        put: operations["updateSetup"];
        post?: never;
        /**
         * Delete a setup
         * @description A setup with an active hold is 409 `has_active_hold` (SET-5).
         */
        delete: operations["deleteSetup"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/rules": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Ordered rate rules with match counts
         * @description RULE-3. `default_weight` is read-only here; it is edited through settings. `unmatched_setups` lists enabled setups that fall through to the default weight.
         */
        get: operations["getRules"];
        /**
         * Replace the ordered rule list
         * @description The array order is the position. An invalid selector rejects the whole
         *     request with 400 `invalid_selector`, `field` = `rules[N].selector` and
         *     the parse error as `message` (RULE-3). Applies from the next poll,
         *     never retroactively, and is audited (RULE-4). Returns the new list with
         *     match counts.
         *
         */
        put: operations["replaceRules"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/settings": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Metering settings and read-only runtime names
         * @description ADM-2. `runtime` holds names only, never secrets.
         */
        get: operations["getSettings"];
        /**
         * Replace the metering settings
         * @description The body is the complete `Settings` object; unknown fields are
         *     rejected. The first invalid value is 400 `validation` with `field`
         *     (negative weight, bad label key, bad bands, poll interval under 1 minute, and so
         *     on). Applies from the next poll, never retroactively; changed keys are
         *     audited. Returns the same body as GET.
         *
         */
        put: operations["updateSettings"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/automation": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The state of automated deployment and what is missing
         * @description DEP-1, DEP-27 to DEP-29. Answers in every value of the setting. What is
         *     missing reads as `form.saved` false, `receiver.configured` false, no
         *     `service_accounts`, `provider_configured` false or a null `last_test`.
         *     The setting stays as it is when the receiver is taken out of the config
         *     file; nobody can use the feature until one is back.
         *
         */
        get: operations["getAutomation"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/automation/mode": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Turn automated deployment off, to testing or on
         * @description DEP-1. 409 `conflict`, with a message that names what is missing, when
         *     the mode would leave `off` with no form saved or no hook that receives
         *     deployment requests. Requests already open run to their end whatever the
         *     mode. Audited as `automation.mode`; setting the mode it already has
         *     changes and audits nothing.
         *
         */
        put: operations["setAutomationMode"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/automation/testers": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Name a tester
         * @description DEP-27. While the mode is `testing`, only testers can use automated
         *     deployment. Each refusal has `field` `email` and a message of its own:
         *     400 `validation` for a blank email, one nobody has signed in with, one
         *     that two active people share, a person who cannot acquire setups and
         *     the built-in administrator; 409 `conflict` for a person who is a tester
         *     already. Audited as `automation.tester_add`.
         *
         */
        post: operations["addAutomationTester"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/automation/testers/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Remove a tester
         * @description DEP-27. `id` is the user's. Requests the person already made run to
         *     their end. 404 when the user is not a tester. Audited as
         *     `automation.tester_remove`.
         *
         */
        delete: operations["removeAutomationTester"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/automation/form": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The deployment form and its revision
         * @description DEP-2. `revision` is 0 and `fields` is empty when no form is saved.
         */
        get: operations["getAutomationForm"];
        /**
         * Replace the deployment form
         * @description DEP-2 to DEP-5. Replaces the whole form; the array order is the order
         *     developers see. `revision` is the one the change was made from: 409
         *     `form_changed`, and nothing saved, when the form was saved since. An
         *     invalid definition is 400 `validation` with `field` such as
         *     `fields[2].show_when.field` and a message that names the field by its
         *     label. Audited as `automation.form_replace`. Returns the saved form with
         *     its new revision.
         *
         */
        put: operations["replaceAutomationForm"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/automation/test-request": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Send a test request to the integration service
         * @description DEP-28. Checks the answers against the saved form and sends them to the
         *     integration service as a developer's submit would be sent, marked as a
         *     test. Nothing is scheduled and no hold is needed; the call is
         *     logged, and an audit entry says who sent it and how it ended, without
         *     an answer. Works in every value of the setting. How the test ended is
         *     data, so the answer is 200 also when the service refused it or could not
         *     be reached; it can take 30 seconds.
         *
         *     Answers the form refuses are 400 `validation` with `field` such as
         *     `answers.build` and a message per field key in `details.fields`; the
         *     service is not called. 409 `not_configured` when no form is saved or no
         *     hook receives deployment requests.
         *
         */
        post: operations["sendTestRequest"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/automation/requests": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Open deployment requests and the last result of each setup
         * @description DEP-16. Every open request, oldest first, then the last result
         *     of each setup: the request that ended last, leaving out one that was
         *     only changed (`replaced`). Answers in every value of the setting. An ended
         *     request is kept for 90 days, and longer while it is the latest of an
         *     active hold. The answers of a request are read from
         *     `GET /api/v1/deployment-requests/{id}`.
         *
         */
        get: operations["listAutomationRequests"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/collector": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Collector health, outages, orphans and event delivery
         * @description ADM-4, HOLD-4, EXT-6, EXT-7. Orphans, outage history, recent failed event deliveries and the event queue length are carried here.
         */
        get: operations["getCollector"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/audit": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Audit log, newest first
         * @description ADM-3. Filter by actor user id and by exact action; page with `limit` (default 50, max 200) and `offset`.
         */
        get: operations["listAudit"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/service-accounts": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List service accounts with their tokens
         * @description SVC-6. Every account by name, with its scopes, enabled flag and each
         *     token's id, creation, expiry and last-used times. A token itself is
         *     never listed (SVC-4).
         *
         */
        get: operations["listServiceAccounts"];
        put?: never;
        /**
         * Create a service account
         * @description SVC-6. The account starts enabled and without a token. `name` is 1 to
         *     64 letters, digits, `.`, `_` or `-`, starting with a letter or digit,
         *     and cannot change later; a duplicate is 409 `conflict`. `scopes` is any
         *     subset of the four scopes; an unknown scope is 400 `validation`
         *     (`field` = `scopes`). Audited as `service_account.create`.
         *
         */
        post: operations["createServiceAccount"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/service-accounts/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Change a service account's description, scopes and enabled flag
         * @description SVC-5, SVC-6. Full replacement of the three fields, all required.
         *     Disabling the account, or removing a scope, takes effect on the
         *     account's next request. Audited as `service_account.update`.
         *
         */
        put: operations["updateServiceAccount"];
        post?: never;
        /**
         * Delete a service account and its tokens
         * @description SVC-5, SVC-6. Its tokens are refused from the next request on. Holds
         *     and audit entries keep the account's name. Audited as
         *     `service_account.delete`.
         *
         */
        delete: operations["deleteServiceAccount"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/service-accounts/{id}/tokens": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Issue a token for a service account
         * @description SVC-4, SVC-6. The response is the only place the token ever appears:
         *     Hourglass stores only a SHA-256 hash of its secret and cannot show it
         *     again. The token has the form `hgsa_<token id>_<secret>` and is sent
         *     as `Authorization: Bearer <token>`. The body is optional;
         *     `expires_at`, when given, must be in the future (400 `validation`,
         *     `field` = `expires_at`). An account may hold several live tokens, for
         *     rotation. Audited as `service_account.token_issue` (token id and
         *     expiry only).
         *
         */
        post: operations["issueServiceToken"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/admin/service-accounts/{id}/tokens/{tokenId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Revoke one token
         * @description SVC-5, SVC-6. The token is refused from the next request on. A token
         *     id that does not belong to the account is 404 `not_found`. Audited as
         *     `service_account.token_revoke`.
         *
         */
        delete: operations["revokeServiceToken"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/integration/pressure": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Report the raw lab pressure
         * @description Scope `pressure:write`. `value` is required, finite, from 0 to 1
         *     inclusive (INT-1); `observed_at` defaults to the time of receipt.
         *     `expires_at` is `observed_at` plus the configured `max_age`. A report
         *     older than the stored one is 409 `stale_report` (INT-3); an equal
         *     `observed_at` replaces it. An `observed_at` more than 2 minutes in the
         *     future is 400 `validation`. Without the `reported` pressure source
         *     configured it is 409 `not_configured` (INT-4). A report takes effect
         *     at the next poll.
         *
         */
        put: operations["reportPressure"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/integration/deployments": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Report the complete set of deployed setups
         * @description Scope `deployments:write`. The list is the complete set deployed now;
         *     an absent setup is not deployed, an empty list means nothing is. It
         *     replaces the stored set atomically (INT-2). A name that matches no
         *     setup is accepted, ignored and listed in `unknown`. A duplicate name
         *     is 400 `validation`. Limits: 10,000 entries, 32 labels per entry, 1 MB
         *     body. Ordering, clock skew and `not_configured` (the `reported`
         *     provider) are as for the pressure report.
         *
         */
        put: operations["reportDeployments"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/integration/state": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Everything a service needs to act and to reconcile
         * @description Scope `state:read` (INT-8). Every setup, disabled ones included, with
         *     its active hold (`null` for a free setup) and the holder's id,
         *     username, email and name. `reported_deployed` reflects the stored
         *     report, not the last poll. `reported` and the `observed_at` fields are
         *     `null` before the first report, and always `null` (and nothing is
         *     `reported_deployed`) when the pressure source or the provider is not
         *     the `reported` one. `weights` is the `reported_weights` switch and
         *     limits and the stored weights report's times (null when the setting is
         *     off or before the first report); each setup's `weight` is the weight a
         *     poll now would charge, its source, the stored reported weight and why
         *     it is not applied (`reported` and `not_applied` are null for every
         *     setup with the setting off). Never includes balances, ledger entries,
         *     other users, rate rules, other settings or audit data.
         *
         */
        get: operations["getIntegrationState"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/integration/holds/{id}/release": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Release a hold from the service's automation
         * @description Scope `holds:release` (HOLD-8). `reason` is required, 1 to 500
         *     characters after trimming (400 `validation`, `field` = `reason`). The
         *     teardown check is skipped. The hold, including one with a pending
         *     release, is released at once, `released_by` stays null, the account's
         *     name is recorded on it, an audit entry
         *     `hold.service_release` is written and `hold.released` fires with
         *     `service_account` in `data`. 404 `not_found` for an unknown id, 409
         *     `conflict` if already released.
         *
         */
        post: operations["serviceReleaseHold"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/integration/weights": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Report the complete set of reported weights
         * @description Scope `weights:write`; no other scope allows this route and this scope
         *     allows no other. The list is the complete set of reported weights from
         *     one writer: an absent setup has no reported weight and is priced by its
         *     override, rate rule or default; an empty list means no setup has one.
         *     It replaces the stored set atomically and takes effect at the next poll
         *     and the next read; it never triggers a poll, a debit or an event.
         *
         *     Checks run in this order: scope, then whether the `reported_weights`
         *     setting is on (off is 409 `not_configured` whatever the body, and
         *     nothing is stored), then the body, then ordering. A missing or null
         *     `weights` is 400 `validation`. Each entry is checked in turn; the first
         *     invalid one refuses the whole report with 400 `validation`, `field`
         *     `weights`, and a message that gives its position (from 0), its setup
         *     name when that is a non-empty string, and the reason, for example
         *     `weights[3] (setup "lab-03"): weight 25 is above the maximum 20`.
         *     `weight` must be a JSON number (not a string), finite, and within the
         *     setting's `min` and `max`, both inclusive; negative zero counts as 0.
         *     `setup` must be a non-empty string, not repeated. `attributes` is
         *     optional: at most 16, keys under the label key rule, string values of
         *     at most 63 characters; they are stored and shown, never interpreted.
         *     An entry holds only these three fields. A body that is not valid JSON
         *     (bare `NaN` or `Infinity` included) is the generic 400 and names no
         *     entry. Nothing is stored on any refusal, and the previous report stays
         *     in force until it expires. A name that matches no setup is validated,
         *     stored, ignored and listed in `unknown`. Limits: 10,000 entries and a
         *     1 MB body. Ordering and clock skew are those of the other reports,
         *     compared with the stored weights report only: an older `observed_at`
         *     is 409 `stale_report`, an equal one replaces, more than 2 minutes ahead
         *     is 400 `validation`. `expires_at` is `observed_at` plus the setting's
         *     `max_age`.
         *
         */
        put: operations["reportWeights"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/integration/deployment-requests": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read every open deployment request
         * @description Scope `deployment_requests:read` (DEP-22). Every request that is
         *     scheduled, due or in progress, and nothing else: one that is no longer
         *     listed has ended. This is the authority; a service that misses an event
         *     loses nothing. Secret answers are never here, only whether one was
         *     given. While the setting is off the answer is 409 `not_configured`,
         *     except that requests made earlier stay readable, with `mode` `off`,
         *     until the last of them ends. It has no balance, ledger entry, other
         *     setting or audit data.
         *
         */
        get: operations["listOpenDeploymentRequests"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/v1/integration/deployment-requests/{id}/status": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Report the status of a deployment request
         * @description Scope `deployment_requests:write` (DEP-14, DEP-15). A `due` request can
         *     become `in_progress`, `succeeded` or `failed`; one that is `in_progress`
         *     can be reported so again with a new message, or `succeeded` or `failed`.
         *     Checks run in this order: scope, the setting (409 `not_configured` while
         *     it is off and no request is open), the body, then the request. 404
         *     `not_found`: no such request; within 2 minutes of accepting one it means
         *     "not stored yet", so try again. 409 `request_ended`: it has ended or was
         *     cancelled. 409 `conflict`: it is still scheduled. 409 `stale_report`:
         *     `observed_at` is older than the last accepted report's (an equal one is
         *     accepted). An `observed_at` more than 2 minutes in the future is 400
         *     `validation`. The message replaces the one before. A report changes the
         *     request only: never its hold, its price or whether it is deployed.
         *
         */
        post: operations["reportDeploymentStatus"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        /**
         * @description Machine-readable error code. HTTP status per code is in `x-http-status`.
         *
         * @enum {string}
         */
        ErrorCode: "unauthenticated" | "no_role" | "forbidden" | "csrf" | "password_change_required" | "not_found" | "validation" | "invalid_selector" | "insufficient_tokens" | "hold_limit" | "setup_held" | "setup_disabled" | "hook_veto" | "has_active_hold" | "last_admin" | "self_demote" | "local_admin_protected" | "conflict" | "stale_report" | "not_configured" | "team_tokens_insufficient" | "exceeds_max" | "nothing_to_take_back" | "setting_changed" | "kind_unavailable" | "has_team_members" | "hierarchy_cycle" | "hierarchy_too_deep" | "not_a_manager" | "no_own_tokens" | "form_changed" | "setup_not_held" | "not_holder" | "hold_ended" | "request_open" | "deployment_refused" | "automation_unavailable" | "request_ended" | "rate_limited" | "internal";
        Error: {
            error: {
                code: components["schemas"]["ErrorCode"];
                /** @description Human-readable; safe to show. For `hook_veto` it is the hook's message. */
                message: string;
                /** @description For `validation` and `invalid_selector`, the request field at fault, e.g. `reason` or `rules[1].selector`; also for a `conflict` that names a request entry, e.g. `people[0].expected_manager_id`. */
                field?: string;
                details?: components["schemas"]["ErrorDetails"];
            };
        };
        /**
         * @description Tokens with up to three decimals.
         * @example 142.2
         */
        Tokens: number;
        /**
         * @description Label key to value (SET-3).
         * @example {
         *       "tier": "a",
         *       "site": "x"
         *     }
         */
        Labels: {
            [key: string]: string;
        };
        /**
         * @description `manager` (v1.7.0) hands out team tokens and sees a team; on its own it does not acquire setups.
         * @enum {string}
         */
        Role: "developer" | "admin" | "manager";
        /** @enum {string} */
        UserStatus: "pending" | "active" | "rejected";
        /** @enum {string} */
        AuthSource: "oidc" | "local";
        Health: {
            /** @enum {string} */
            status: "ok" | "degraded";
            /** @enum {string} */
            database: "ok" | "error";
            /** @description Seconds since the last successful poll; null before the first one. */
            last_poll_age_seconds: number | null;
        };
        AuthMethods: {
            /** @description Show "Sign in with SSO". */
            oidc: boolean;
            /** @description Show the local admin form. */
            local: boolean;
        };
        Branding: {
            /**
             * @description The product name to show, for example in the page title and the top bar.
             * @example Hourglass
             */
            name: string;
            /**
             * @description Where to load the operator's logo from, on this origin; null when
             *     none is set, and the UI then draws its own built-in mark.
             *
             * @example /api/v1/branding/logo
             */
            logo_url: string | null;
            /**
             * @description Where to load the operator's large sign-in image from, on this
             *     origin; null when none is set, and the UI then decides what to
             *     draw beside the sign-in form. Added in v1.5.0; a client must
             *     treat a missing field as null.
             *
             * @example /api/v1/branding/login-image
             */
            login_image_url: string | null;
            /**
             * @description The media type of the operator's logo; null when `logo_url` is
             *     null. A UI uses it before the image loads: a vector image may be
             *     drawn larger than its own size, a bitmap must not be. Added in
             *     v1.5.0; a client must treat a missing field as a bitmap.
             *
             * @enum {string|null}
             */
            logo_type: "image/svg+xml" | "image/png" | "image/jpeg" | "image/webp" | null;
            /**
             * @description The media type of the operator's sign-in image; null when
             *     `login_image_url` is null. Added in v1.5.0, read like `logo_type`.
             *
             * @enum {string|null}
             */
            login_image_type: "image/svg+xml" | "image/png" | "image/jpeg" | "image/webp" | null;
        };
        LocalSignInRequest: {
            /** @example admin */
            username: string;
            /** Format: password */
            password: string;
        };
        ChangePasswordRequest: {
            /** Format: password */
            current_password: string;
            /** Format: password */
            new_password: string;
        };
        /** @description Identity of the signed-in user. For a user with no role this is exactly
         *     these fields and nothing else (AUTH-5, AUTH-9): `roles` is empty.
         *     `display_name` is the name, else the username, else the email, by the
         *     same rule the rest of the API uses to show a user; it is derived only
         *     from fields this response already carries.
         *      */
        Session: {
            /** Format: int64 */
            user_id: number;
            username: string;
            email: string;
            name: string;
            /** @description Name, else username, else email; empty only when all three are empty. */
            display_name: string;
            auth_source: components["schemas"]["AuthSource"];
            status: components["schemas"]["UserStatus"];
            roles: components["schemas"]["Role"][];
            csrf_token: string;
            must_change_password: boolean;
            is_local_admin: boolean;
        };
        /** @description One metering hold's current burn. */
        Burning: {
            /** Format: int64 */
            hold_id: number;
            /** Format: int64 */
            setup_id: number;
            /** @example lab-01 */
            setup_name: string;
            /**
             * @description The weight the setup resolves to now, or the hold's latest usage sample's weight when that sample's source is `policy`.
             * @example 1
             */
            weight: number;
            weight_source: components["schemas"]["HoldWeightSource"];
            /** @example 2 */
            multiplier: number;
            tokens_per_hour: components["schemas"]["Tokens"];
        };
        Me: {
            /** @example 2026-11 */
            period: string;
            /**
             * Format: date-time
             * @description Start of the next period; unused tokens expire here.
             */
            period_ends_at: string;
            /** @description Null for the local admin (no balance) and for a user without own tokens (manager only). */
            balance_tokens: (number & components["schemas"]["Tokens"]) | null;
            allowance_tokens: components["schemas"]["Tokens"];
            /** @description Sum of `grant` entries this period. */
            granted_tokens: components["schemas"]["Tokens"];
            /** @description Debt carried in at the period start (negative or 0). */
            carryover_tokens: components["schemas"]["Tokens"];
            /** @description Month-to-date debits as a positive number. */
            debited_tokens: components["schemas"]["Tokens"];
            /** @description Current burn per hour, summed over metering holds. */
            burn_per_hour_tokens: components["schemas"]["Tokens"];
            burning: components["schemas"]["Burning"][];
            /**
             * @description `date`: `projected_runout_at` is set. `not_this_month`: the projection passes month end. `not_burning`: nothing is metering.
             * @enum {string}
             */
            projection: "date" | "not_this_month" | "not_burning";
            /**
             * Format: date-time
             * @description Balance divided by the average hourly burn over the last 24 hours; null unless `projection` is `date`.
             */
            projected_runout_at: string | null;
            hold_count: number;
            /** @description `max_holds_per_user`; 0 for the local admin, who cannot hold. */
            hold_limit: number;
            /** @description False means shadow mode (nobody is blocked at zero). */
            enforcement: boolean;
            /** @description Balance is zero or below. */
            overdrawn: boolean;
            /** @description Whether this user may acquire a setup now, apart from the setup itself (taken, disabled, hook veto). Computed by the same rule as acquire (UI-1); the UI shows it and decides nothing. */
            can_acquire: boolean;
            /**
             * @description Why `can_acquire` is false; null when it is true. `local_admin` is the operator account, which cannot hold setups. `no_acquire_role` means the roles do not include acquiring (manager only).
             * @enum {string|null}
             */
            cannot_acquire_reason: "insufficient_tokens" | "hold_limit" | "local_admin" | "no_acquire_role" | null;
            /** @description Added in v1.7.0 (a client treats its absence as an older API). False for the local admin and for a user who cannot acquire (manager only): `balance_tokens` is then null and `allowance_tokens` 0. */
            has_own_tokens?: boolean;
            /** @description Assigned to the user's own tokens by managers this period (v1.7.0). */
            assigned_to_you_tokens?: components["schemas"]["Tokens"];
            /** @description Taken back from the user's own tokens by managers this period, positive (v1.7.0). */
            taken_back_from_you_tokens?: components["schemas"]["Tokens"];
            manager?: components["schemas"]["UserRef"];
            /** @description A manager's team tokens left this period; null for a user without the manager role (v1.7.0). */
            team_tokens?: {
                left_tokens: components["schemas"]["Tokens"];
            } | null;
            /** @description The newest take-back from the user this period, while it is less than 7 days old; null otherwise (v1.7.0). */
            latest_takeback?: {
                actor_name: string | null;
                actor_relation: components["schemas"]["ActorRelation"];
                /** @description Positive. */
                amount_tokens: components["schemas"]["Tokens"];
                /** Format: date-time */
                at: string;
                reason: string | null;
            } | null;
            /** @description The take-back setting is `anything_left` and the user has a manager (v1.7.0). */
            manager_can_take_back_allowance?: boolean;
        };
        /** @description Metering status of a hold. */
        MeteringState: {
            active: boolean;
            /** Format: date-time */
            started_at: string | null;
            /**
             * Format: date-time
             * @description When the policy expects to start metering (for example 2 h after acquire); null when unknown or already started.
             */
            expected_start_at: string | null;
            /** @description The metering policy's reason text, e.g. `2 h since acquire`. */
            reason: string | null;
        };
        CostPerHour: {
            /** @description Tokens per hour at the current multiplier. */
            now: components["schemas"]["Tokens"];
            /** @description Tokens per hour at the highest band's multiplier. */
            at_peak: components["schemas"]["Tokens"];
        };
        Hold: {
            /** Format: int64 */
            id: number;
            /** Format: int64 */
            setup_id: number;
            setup_name: string;
            setup_labels: components["schemas"]["Labels"];
            /** @description Display name of the pending recipient on your active hold. */
            transfer_to?: string;
            /**
             * Format: int64
             * @description Pending transfer version for cancellation.
             */
            offer_version?: number;
            /** Format: int64 */
            user_id: number;
            active: boolean;
            /** @description Active hold: the weight its setup resolves to now, or the latest usage sample's weight when that sample's source is `policy`. Released hold: the weight of its last usage sample (what it was last charged at), or, without a sample, what the setup resolves to now. */
            weight: number;
            /**
             * @description Where `weight` comes from. Null only for a released hold whose last usage sample was written before the upgrade that added sources.
             * @enum {string|null}
             */
            weight_source: "override" | "reported" | "rule" | "default" | "policy" | null;
            /** @description The setup's reported attributes when its reported weight is usable; `{}` otherwise, and always `{}` for a released hold with a usage sample. */
            weight_attributes: components["schemas"]["WeightAttributes"];
            /** Format: date-time */
            acquired_at: string;
            /** Format: date-time */
            metering_started_at: string | null;
            /** Format: date-time */
            deployed_at: string | null;
            /**
             * Format: date-time
             * @description Set when the owner asked to release while the setup was still deployed; the hold stays active until the setup is no longer reported. Always sent, null when unset.
             */
            release_requested_at: string | null;
            /** Format: date-time */
            released_at: string | null;
            /** @description The provider currently reports the setup. */
            deployed: boolean;
            metering: components["schemas"]["MeteringState"];
            /** @description Null once released. */
            cost_per_hour_tokens: components["schemas"]["CostPerHour"] | null;
            /** @description Total debited for this hold so far (positive). */
            charged_tokens: components["schemas"]["Tokens"];
            released_by: {
                /** Format: int64 */
                id: number;
                name: string;
            } | null;
            release_reason: string | null;
            /** @description Released by an admin other than the holder. */
            forced: boolean;
            /**
             * @description Only in `GET /api/v1/me/holds`, on an active hold, when automated deployment is available to the caller; absent otherwise.
             * @enum {boolean}
             */
            automation_available?: true;
            /** @description Only in `GET /api/v1/me/holds`, while the hold has an open deployment request; absent otherwise. */
            open_request?: {
                /** @enum {string} */
                action: "deploy" | "undeploy";
                /** @enum {string} */
                phase: "scheduled" | "due" | "in_progress";
                /**
                 * Format: date-time
                 * @description The chosen time; null when submitted for now.
                 */
                run_at: string | null;
            };
        };
        /**
         * @description `assignment` and `takeback` (v1.7.0) are tokens a manager assigned to or took back from the user.
         * @enum {string}
         */
        LedgerEntryType: "allowance" | "grant" | "debit" | "expiry" | "carryover" | "reset" | "assignment" | "takeback";
        /**
         * @description Where the actor stands above the user now; null when not on the user's chain of managers.
         * @enum {string|null}
         */
        ActorRelation: "direct_manager" | "managers_manager" | "higher" | null;
        /** @description A ledger entry: a stored ledger row, or, in `GET /api/v1/me/ledger` with `rollup=day`, the debit rows of one hold and local day merged. */
        LedgerEntry: {
            /**
             * Format: int64
             * @description The stored row's id; for a merged `rollup=day` entry, the id of its newest row (the row storage compaction keeps).
             */
            id: number;
            /**
             * Format: date-time
             * @description For a merged `rollup=day` entry, that of its newest row.
             */
            created_at: string;
            /** @example 2026-11 */
            period: string;
            type: components["schemas"]["LedgerEntryType"];
            /** @description Signed; debits are negative. */
            amount_tokens: components["schemas"]["Tokens"];
            /** @description On `GET /api/v1/me/ledger`, the running sum of the view's entries of the period, in id order, up to and including this entry. */
            balance_after_tokens: components["schemas"]["Tokens"];
            /** @description Multiplier of the poll, for debits (shown as "Debit · 2×"). Null when `entry_count` is above 1. */
            multiplier: number | null;
            setup_name: string | null;
            /** Format: int64 */
            hold_id: number | null;
            /** @description Granting or resetting admin. Null for a merged `rollup=day` entry. */
            actor_name: string | null;
            /** @description Null for a merged `rollup=day` entry. */
            reason: string | null;
            /** @description Always present on `GET /api/v1/me/ledger` entries, and absent on the admin grant and reset responses. The number of polls the entry stands for: 1 for a raw debit or a non-debit row, the stored roll-up count for a row compacted in storage, the sum over the merged rows in the `rollup=day` view. */
            entry_count?: number;
            /** @description Always present on `GET /api/v1/me/ledger` entries, and absent on the admin grant and reset responses. For a debit, the lowest weight among the charged polls the entry stands for (the usage samples of its hold with a debit above zero: the one poll of a raw row, the local day of a rolled-up or merged entry). Null unless a sample is found for every poll (`entry_count`), and for entries that are not debits. */
            weight_min?: number | null;
            /** @description As `weight_min`, the highest weight. Equal to `weight_min` for a single poll. */
            weight_max?: number | null;
            /** @description As `weight_min`, the distinct weight sources of those polls, `policy` first and then `override`, `reported`, `rule`, `default`. Null when `weight_min` is null or any of those samples has no source. */
            weight_sources?: components["schemas"]["HoldWeightSource"][] | null;
            /** @description On `GET /api/v1/me/ledger`, present on `assignment` and `takeback` entries only (v1.7.0): where the manager who wrote it stands above the user now. */
            actor_relation?: components["schemas"]["ActorRelation"] | null;
            /**
             * @description Only on the admin grant response of a team grant (`team`); the entry is then a team tokens ledger entry.
             * @enum {string}
             */
            kind?: "own" | "team";
        };
        LedgerResponse: {
            period: string;
            /** @description Periods with data, newest first (feeds the Month select). */
            available_periods: string[];
            entries: components["schemas"]["LedgerEntry"][];
            /** @description Pass as `cursor` (with the same `period`, `rollup` and `limit`) for the next older page. Null when no older entry exists, and always null without `limit`. */
            next_cursor: string | null;
        };
        UsageDay: {
            /** Format: date */
            date: string;
            /** @description Positive amount debited that day. */
            debited_tokens: components["schemas"]["Tokens"];
        };
        UsageResponse: {
            period: string;
            available_periods: string[];
            total_debited_tokens: components["schemas"]["Tokens"];
            days: components["schemas"]["UsageDay"][];
        };
        BandStep: {
            /**
             * @description Pressure fraction at which this band starts
             * @example 0.5
             */
            from: number;
            /** @example 1 */
            multiplier: number;
        };
        /** @description Below the first step the multiplier is `base`; from each step's `from` upward it is that step's multiplier. Default: base 0, steps 0.5 to 1, 0.75 to 2, 0.9 to 3. */
        Bands: {
            /** @example 0 */
            base: number;
            steps: components["schemas"]["BandStep"][];
        };
        PressurePoint: {
            /** Format: date-time */
            at: string;
            raw: number;
            smoothed: number;
            multiplier: number;
        };
        Pressure: {
            /** @description Latest source value. */
            raw: number;
            /** @description 15-minute average used for the multiplier. */
            smoothed: number;
            multiplier: number;
            bands: components["schemas"]["Bands"];
            /**
             * @description Pressure source name
             * @example inventory
             */
            source: string;
            /** Format: date-time */
            updated_at: string | null;
            /** @description Enabled setups. */
            setups_enabled: number;
            /** @description Enabled setups the provider reports ("9 of 11 setups deployed"). */
            setups_deployed: number;
            /** @description Up to 7 days of samples, oldest first. */
            history: components["schemas"]["PressurePoint"][];
        };
        TransferRecipient: {
            name: string;
            email: string;
        };
        HoldTransfer: {
            /** @enum {string} */
            action: "offer" | "accept" | "cancel";
            /** @description Required only for an offer. */
            email?: string;
            /**
             * Format: int64
             * @description Required on accept and cancel. Scoped to the hold.
             */
            offer_version?: number;
        };
        Holder: {
            /** Format: int64 */
            user_id: number;
            /**
             * Format: int64
             * @description Use with POST /api/v1/holds/{id}/release.
             */
            hold_id: number;
            name: string;
            balance_tokens: components["schemas"]["Tokens"];
            overdrawn: boolean;
            is_you: boolean;
            /**
             * Format: int64
             * @description Pending offer version visible only to the owner and recipient.
             */
            offer_version?: number;
            /** @description Recipient display name visible only to the owner of a pending offer. */
            transfer_to?: string;
            /** @description Only sent to the invited recipient. */
            transfer_offered?: boolean;
            /**
             * Format: date-time
             * @description Set while the holder's release waits for the setup to be torn down (HOLD-6). Always sent, null when unset.
             */
            release_requested_at: string | null;
        };
        /** @description Admin-only fields. */
        SetupAdminFields: {
            enabled: boolean;
            /**
             * Format: date-time
             * @description Last time the provider reported an allocation with the setup's exact name; null if never.
             */
            last_seen_at: string | null;
            /** @description Selector of the first rate rule that matches the setup's labels, whatever the weight's source; null when no rule matches. */
            matched_rule_selector: string | null;
            /** @description The stored weights report's weight for this setup, usable or not; null when there is none or reported weights are off. */
            reported_weight: number | null;
            /**
             * @description Why `reported_weight` is not applied; null when it is applied, when there is none, or when reported weights are off.
             * @enum {string|null}
             */
            reported_weight_not_applied: "expired" | "out_of_bounds" | "override" | null;
            /** @description The setup's weight override; null when none. */
            weight_override: number | null;
        };
        Setup: {
            /** Format: int64 */
            id: number;
            /** @example lab-01 */
            name: string;
            labels: components["schemas"]["Labels"];
            /**
             * @description The weight Hourglass applies now; `weight_source` says where it comes from.
             * @example 1
             */
            weight: number;
            weight_source: components["schemas"]["WeightSource"];
            /** @description The reported attributes when the setup's reported weight is usable (also under an override); `{}` otherwise. */
            weight_attributes: components["schemas"]["WeightAttributes"];
            /** @enum {string} */
            state: "free" | "held" | "disabled";
            holder: components["schemas"]["Holder"] | null;
            /** Format: date-time */
            held_since: string | null;
            /** @description The provider currently reports the setup ("Deployed" vs "Acquired · deploying"). */
            deployed: boolean;
            /** @description Null unless held. */
            metering: components["schemas"]["MeteringState"] | null;
            cost_per_hour_tokens: components["schemas"]["CostPerHour"];
            /**
             * @description Opaque JSON returned unmodified (SET-2).
             * @example {
             *       "note": "opaque"
             *     }
             */
            details: unknown;
            /** @description Null for users who are not admins. */
            admin: components["schemas"]["SetupAdminFields"] | null;
            automation?: components["schemas"]["SetupAutomation"];
        };
        /** @description What the caller may do with automated deployment on this setup (DEP-1).
         *     Absent when nothing applies: while the feature is not available to the
         *     caller, on anyone else's hold and on a free setup that cannot be deployed
         *     now. On a free setup it has only `can_acquire_and_deploy`. On the caller's
         *     own hold it has `can_deploy`, `can_undeploy`, `request` and
         *     `form_revision`; when the feature is not available to the caller it is
         *     there only while the hold has an open request, without `form_revision`.
         *      */
        SetupAutomation: {
            /**
             * @description Free setup only.
             * @enum {boolean}
             */
            can_acquire_and_deploy?: true;
            can_deploy?: boolean;
            can_undeploy?: boolean;
            /**
             * Format: int64
             * @description Of the saved form.
             */
            form_revision?: number;
            /** @description The hold's latest request, open or ended; null when it has none. */
            request?: components["schemas"]["SetupAutomationRequest"] | null;
        };
        SetupAutomationRequest: {
            /** Format: int64 */
            id: number;
            /** @enum {string} */
            action: "deploy" | "undeploy";
            /** @enum {string} */
            phase: "scheduled" | "due" | "in_progress" | "succeeded" | "failed" | "cancelled";
            /** @description Due for 10 minutes or more without a report. */
            overdue: boolean;
            /**
             * Format: date-time
             * @description The chosen time; null when submitted for now.
             */
            run_at: string | null;
            release_when_deleted: boolean;
            /** @description The latest message of the integration service. */
            message: string | null;
            /** Format: date-time */
            updated_at: string;
            can_change: boolean;
            can_cancel: boolean;
            /**
             * @description Why it was cancelled; present only on a cancelled request.
             * @enum {string}
             */
            end_reason?: "holder" | "admin" | "replaced" | "hold_released" | "hold_releasing" | "hold_transferred";
            /**
             * @description A poll has agreed with the reported success (DEP-14); absent otherwise.
             * @enum {boolean}
             */
            confirmed?: true;
        };
        SetupList: {
            /** @description The `reported_weights` setting is on, so prices may change, even for a setup with no reported weight yet. */
            reported_weights_enabled: boolean;
            setups: components["schemas"]["Setup"][];
            /** @description Every label key and value over every setup the caller may see
             *     (enabled setups for a developer, all setups for an admin),
             *     ignoring `selector` like `summary`. Keys sorted, values sorted and
             *     distinct. `[]` when no setup has a label (SET-8).
             *      */
            label_index: components["schemas"]["LabelIndexKey"][];
            /**
             * @description Kept for compatibility; no page reads it since v1.3.0.
             * @example [
             *       "tier"
             *     ]
             */
            display_label_keys: string[];
            /** @description Counts over all enabled setups, ignoring `selector` ("9 of 11 setups deployed · 2 free"). */
            summary: {
                enabled: number;
                deployed: number;
                free: number;
            };
            /** @description Always null; the metering policy interface has no describe method. The per-hold reason is `metering.reason`. */
            metering_description: string | null;
            /** @description What every `cost_per_hour_tokens` in this response was computed
             *     with, read once per request (UI-18). Added in v1.3.0; a client
             *     should treat it as optional when it may talk to an older server.
             *      */
            pricing: {
                /** @description The multiplier of `cost_per_hour_tokens.now`. */
                multiplier: number;
                /** @description The highest band's multiplier, of `cost_per_hour_tokens.at_peak`. */
                peak_multiplier: number;
                /** @description Smoothed pressure of the sample `multiplier` comes from; null before the first successful poll. */
                pressure: number | null;
            };
        };
        LabelIndexKey: {
            /** @example site */
            key: string;
            values: components["schemas"]["LabelIndexValue"][];
        };
        LabelIndexValue: {
            /** @example sjc */
            value: string;
            /**
             * @description The selector term that selects exactly the setups with this value
             *     (`key=value`, `key=` for an empty value). Null when the value
             *     cannot be written in a selector: it contains whitespace or one of
             *     `, ( ) = !`.
             *
             * @example site=sjc
             */
            selector: string | null;
        };
        SetupInput: {
            /** @example lab-01 */
            name: string;
            labels: components["schemas"]["Labels"];
            /**
             * @description Any well-formed JSON, at most 256 KB.
             * @example {
             *       "note": "opaque"
             *     }
             */
            details: unknown;
            enabled: boolean;
            /** @description Optional. Pins the setup's weight above a reported weight and the rate rules; not bound by the reported weights' limits. On create, absent or null means none. On update, absent leaves it unchanged, null clears it, a number sets it. */
            weight_override?: number | null;
        };
        /**
         * @description Where a setup's weight comes from.
         * @enum {string}
         */
        WeightSource: "override" | "reported" | "rule" | "default";
        /**
         * @description Where a charged or shown weight comes from; `policy` when the metering policy set the weight.
         * @enum {string}
         */
        HoldWeightSource: "override" | "reported" | "rule" | "default" | "policy";
        WeightAttributes: {
            [key: string]: string;
        };
        ReleaseRequest: {
            /**
             * @description Admin force-release.
             * @default false
             */
            force: boolean;
            /** @description Required when `force` is true. */
            reason?: string;
        };
        ActiveHoldRef: {
            /** Format: int64 */
            hold_id: number;
            /** Format: int64 */
            setup_id: number;
            setup_name: string;
        };
        AdminUser: {
            /** Format: int64 */
            id: number;
            username: string;
            email: string;
            name: string;
            /** @description The name to show for this person: name, else username, else email. Never blank. */
            display_name: string;
            auth_source: components["schemas"]["AuthSource"];
            status: components["schemas"]["UserStatus"];
            roles: components["schemas"]["Role"][];
            /** @description Role cannot be changed; no balance; cannot hold. */
            is_local_admin: boolean;
            /** @description Null for the local admin, for users with no role (they have no allowance), for users who never had a role and for users without own tokens (manager only). */
            balance_tokens: (number & components["schemas"]["Tokens"]) | null;
            overdrawn: boolean;
            /** @description Null for users with no role; 0 for the local admin. */
            month_to_date_burn_tokens: (number & components["schemas"]["Tokens"]) | null;
            burn_per_hour_tokens: components["schemas"]["Tokens"];
            active_holds: components["schemas"]["ActiveHoldRef"][];
            /** Format: date-time */
            first_sign_in_at: string;
            /** Format: date-time */
            last_login_at: string | null;
            /** @description Developer or admin, and not the local admin (v1.7.0). When false, `balance_tokens` is null and `overdrawn` false. */
            has_own_tokens?: boolean;
            manager?: components["schemas"]["UserRef"];
            team?: components["schemas"]["AdminUserTeam"];
        };
        AdminUserList: {
            users: components["schemas"]["AdminUser"][];
            /** @description Pending requests, for the navigation */
            pending_count: number;
            summary: {
                user_count: number;
                /** @description Admins including the local admin. */
                admin_count: number;
                overdrawn_count: number;
                debited_this_month_tokens: components["schemas"]["Tokens"];
                granted_this_month_tokens: components["schemas"]["Tokens"];
                grant_count_this_month: number;
            };
            period: string;
            /**
             * Format: date-time
             * @description When unused tokens expire and debt carries over.
             */
            period_ends_at: string;
            /** @description What "Reset to N" sets the balance to. */
            default_allowance_tokens: components["schemas"]["Tokens"];
        };
        SetRolesRequest: {
            roles: components["schemas"]["Role"][];
        };
        /**
         * @description `database`: added through the admin API or page. `config`: read from `preapproved_users_file`.
         * @enum {string}
         */
        PreapprovalSource: "database" | "config";
        PreapprovalUser: {
            /** Format: int64 */
            id: number;
            /** @description The display name, or "unknown user". */
            name: string;
        } | null;
        Preapproval: {
            /**
             * Format: int64
             * @description Null for a file entry.
             */
            id: number | null;
            /** @description Trimmed and in lower case. */
            email: string;
            roles: components["schemas"]["Role"][];
            source: components["schemas"]["PreapprovalSource"];
            /**
             * Format: date-time
             * @description Null for a file entry.
             */
            created_at: string | null;
            /** @description The admin who added the entry. Null for a file entry. */
            created_by: components["schemas"]["PreapprovalUser"] | null;
            /**
             * Format: date-time
             * @description The first sign-in it approved; null until used, always null for a file entry.
             */
            used_at: string | null;
            /** @description The user that first sign-in approved; null until used, always null for a file entry. */
            used_by: components["schemas"]["PreapprovalUser"] | null;
        };
        PreapprovalList: {
            /** @description By email; for an email in both sources, the database entry first. */
            preapprovals: components["schemas"]["Preapproval"][];
        };
        AddPreapprovalsRequest: {
            emails: string[];
            roles: components["schemas"]["Role"][];
        };
        AddPreapprovalsResult: {
            /** @description Emails that were not in the database list. */
            added: number;
            /** @description Emails already in the list whose roles were replaced. */
            updated: number;
        };
        GrantRequest: {
            /**
             * @description Non-zero; negative corrects mistakes.
             * @example 100
             */
            amount_tokens: components["schemas"]["Tokens"];
            /** @example soak test week */
            reason: string;
            /** @description Optional (v1.7.0). Absent or `own` grants the user's own tokens, as before; `team` adds to a manager's team tokens (a negative amount at most what is left, else 409 `team_tokens_insufficient`). */
            kind?: components["schemas"]["TokenKind"];
        };
        ResetRequest: {
            reason: string;
        };
        BalanceChangeResult: {
            entry: components["schemas"]["LedgerEntry"];
            user: components["schemas"]["AdminUser"];
        };
        RuleInput: {
            /** @example tier=a */
            selector: string;
            /** @example 2 */
            weight: number;
        };
        RulesInput: {
            rules: components["schemas"]["RuleInput"][];
        };
        Rule: {
            /** Format: int64 */
            id: number;
            position: number;
            selector: string;
            weight: number;
            /** @description Setups that this rule currently sets the weight of (first match). */
            match_count: number;
        };
        SetupRef: {
            /** Format: int64 */
            id: number;
            name: string;
            labels: components["schemas"]["Labels"];
        };
        RulesResponse: {
            rules: components["schemas"]["Rule"][];
            /** @description Read-only here; edit through settings. */
            default_weight: number;
            /** @description Enabled setups that fall through to the default weight. */
            unmatched_setups: components["schemas"]["SetupRef"][];
        };
        /** @description Admin-editable metering settings (ADM-2); unknown fields are rejected. */
        Settings: {
            /** @default 1 */
            default_weight: number;
            /**
             * @description Kept for compatibility; no page reads it since v1.3.0.
             * @example [
             *       "tier"
             *     ]
             */
            display_label_keys: string[];
            bands: components["schemas"]["Bands"];
            /**
             * @description Whole tokens, decimals allowed.
             * @example 300
             */
            default_allowance: components["schemas"]["Tokens"];
            /** @default 2 */
            max_holds_per_user: number;
            /** @default true */
            release_requires_teardown: boolean;
            /**
             * @description Duration string, at least `1m`.
             * @example 5m
             */
            poll_interval: string;
            /**
             * @description False is shadow mode.
             * @default false
             */
            enforcement: boolean;
            reported_weights?: components["schemas"]["ReportedWeightsSetting"];
            /** @description What a manager can take back (v1.7.0). Always returned by `GET`; default `assigned_only`. Optional on `PUT`: a body without it leaves the stored value unchanged. */
            manager_take_back?: components["schemas"]["TakeBackMode"];
        };
        /** @description Whether a service account may report a weight per setup, and the limits such a weight must lie within. Always returned by `GET`. Optional on `PUT`: a body without it leaves the stored value unchanged; when present, all four fields are required. Changes apply from the next poll and the next read. */
        ReportedWeightsSetting: {
            /**
             * @description Can be true only when `max` is set.
             * @default false
             */
            enabled: boolean;
            /**
             * @description Lowest weight a report may carry, inclusive; at most `max` when `max` is set.
             * @default 0
             */
            min: number;
            /**
             * @description Highest weight a report may carry, inclusive; null when no maximum is set.
             * @default null
             */
            max: number | null;
            /**
             * @description Duration string from `1m` to `24h`: how long a weights report stays usable after its `observed_at`. Should be at least twice the poll interval.
             * @default 10m
             * @example 10m
             */
            max_age: string;
        };
        /** @description Read-only names from the config file; never secrets. */
        Runtime: {
            /** @description Null when none is configured. */
            provider: string | null;
            /** @example inventory */
            pressure_source: string;
            metering_policy: {
                /** @example default */
                name: string;
                /** @description Always null; the extension interfaces have no describe method. */
                description: string | null;
            };
            hooks: string[];
            oidc_issuer: string | null;
            /** @example UTC */
            timezone: string;
        };
        SettingsResponse: {
            settings: components["schemas"]["Settings"];
            runtime: components["schemas"]["Runtime"];
        };
        CollectorRun: {
            /** Format: int64 */
            id: number;
            /** Format: date-time */
            started_at: string;
            /** Format: date-time */
            finished_at: string | null;
            ok: boolean;
            error: string | null;
        };
        /** @description A gap longer than twice the poll interval that was not charged (MET-4), or a failed-provider gap. */
        Outage: {
            /** Format: date-time */
            started_at: string;
            /** Format: date-time */
            ended_at: string | null;
            duration_minutes: number;
        };
        Orphan: {
            /**
             * @description The name the provider reported, which is the setup's name (D40).
             * @example lab-09
             */
            resource_name: string;
            /** Format: date-time */
            first_seen_at: string;
            /** Format: date-time */
            last_seen_at: string;
            /** @description The setup the resource name matches (it exists but nobody holds it). */
            setup: {
                /** Format: int64 */
                id: number;
                name: string;
            } | null;
            /** @description Provider-specific labels. */
            labels: {
                [key: string]: string;
            };
        };
        FailedDelivery: {
            /** Format: int64 */
            id: number;
            /** @example hold.acquired */
            event_type: string;
            hook: string;
            error: string;
            /** Format: date-time */
            started_at: string;
            /** Format: date-time */
            finished_at: string | null;
        };
        ReportedReportTimes: {
            /** Format: date-time */
            observed_at: string;
            /** Format: date-time */
            received_at: string;
            /** @description Name of the service account that sent the report. */
            service_account: string;
        };
        Collector: {
            extensions: {
                provider: string | null;
                pressure_source: string;
                metering_policy: string;
                hooks: string[];
            };
            /** @description The stored pressure report. Null before the first one and when the pressure source is not `reported`. */
            last_pressure_report: components["schemas"]["ReportedReportTimes"] | null;
            /** @description The stored deployment report. Null before the first one and when the provider is not `reported`. */
            last_deployments_report: components["schemas"]["ReportedReportTimes"] | null;
            /** @description The stored weights report. Null before the first one and while reported weights are off. */
            last_weights_report: {
                /** Format: date-time */
                observed_at: string;
                /** Format: date-time */
                received_at: string;
                /** @description Name of the service account that sent the report. */
                service_account: string;
                /** @description How many weights the stored report holds. */
                entries: number;
                /** @description How many of them the minimum and maximum now in force exclude. */
                out_of_bounds: number;
            } | null;
            /** @description The most recent weights report refused with 400, kept in memory (lost at a restart). Null when none was refused since the start and while reported weights are off. */
            last_weights_refusal: {
                /** Format: date-time */
                at: string;
                service_account: string;
                message: string;
            } | null;
            /** Format: date-time */
            last_successful_poll_at: string | null;
            last_error: {
                message: string;
                /** Format: date-time */
                at: string;
            } | null;
            /** @description Enabled setups the latest poll matched to an allocation. */
            matched_setups: number;
            orphan_count: number;
            outages_this_month: {
                count: number;
                minutes_not_charged: number;
            };
            /** @description Latest runs, newest first (up to 20). */
            recent_runs: components["schemas"]["CollectorRun"][];
            /** @description Outage history, newest first. */
            outages: components["schemas"]["Outage"][];
            orphans: components["schemas"]["Orphan"][];
            /** @description Recent failed event deliveries, newest first (up to 20). */
            failed_deliveries: components["schemas"]["FailedDelivery"][];
            /** @description Events waiting in the in-memory delivery queue. */
            queue_length: number;
        };
        AutomationModeBody: {
            mode: components["schemas"]["AutomationMode"];
        };
        /**
         * @description Who can use automated deployment. `off`, nobody; `testing`, the testers; `on`, everyone who can acquire setups.
         * @enum {string}
         */
        AutomationMode: "off" | "testing" | "on";
        AutomationTester: {
            /**
             * Format: int64
             * @description The user's id.
             */
            id: number;
            /**
             * @description Display name; never empty.
             * @example Alice Example
             */
            name: string;
            /** @example alice@example.com */
            email: string;
        };
        AutomationStatus: {
            mode: components["schemas"]["AutomationMode"];
            form: {
                saved: boolean;
                /** @description A saved form can have none. */
                field_count: number;
                /**
                 * Format: date-time
                 * @description When it was last saved.
                 */
                updated_at: string | null;
            };
            /** @description The hook of the config file that receives deployment requests. */
            receiver: {
                configured: boolean;
                /** @example webhook */
                name: string | null;
            };
            /** @description The enabled service accounts that hold both
             *     `deployment_requests:read` and `deployment_requests:write`, by name.
             *     Hourglass cannot know which of them is the integration service.
             *      */
            service_accounts: {
                /** Format: int64 */
                id: number;
                name: string;
            }[];
            /** @description Without a provider no setup is ever reported deployed. */
            provider_configured: boolean;
            /** @description The latest test request of the last 90 days; null when there is none. */
            last_test: components["schemas"]["AutomationCall"] | null;
            /** @description In the order they were added. Kept, without effect, while the mode is not `testing`. */
            testers: components["schemas"]["AutomationTester"][];
            /** @description How the requests made while the mode was `testing` ended. */
            tester_requests: {
                completed: number;
                failed: number;
            };
            /** @description The latest calls to the integration service, newest first. */
            calls: components["schemas"]["AutomationCall"][];
        };
        /** @description How one call to the integration service ended. What was sent is not kept. */
        AutomationCall: {
            /** Format: int64 */
            id: number;
            /** Format: date-time */
            at: string;
            /** @enum {string} */
            kind: "submit" | "change" | "test";
            /** @enum {string} */
            action: "deploy" | "undeploy";
            /** @description Name of the setup; null for a test. */
            setup: string | null;
            /**
             * @description Display name of the person who made the call.
             * @example Alice Example
             */
            by: string | null;
            /** @enum {string} */
            outcome: "accepted" | "refused" | "not_delivered";
            /**
             * @description Why it was not delivered; null for any other outcome.
             * @enum {string|null}
             */
            reason: "unreachable" | "timeout" | "certificate" | "status" | "invalid_reply" | null;
            /** @description `HTTP 502` or the like when `reason` is `status`; null for any other call. What the service said when it refused is not kept. */
            message: string | null;
            /** Format: int64 */
            duration_ms: number;
        };
        AutomationRequestList: {
            requests: components["schemas"]["AutomationRequest"][];
        };
        /** @description A deployment request in the admin's list. */
        AutomationRequest: {
            /** Format: int64 */
            id: number;
            /** Format: int64 */
            setup_id: number;
            /** @example lab-03 */
            setup_name: string;
            /** @description The person who made the request. */
            holder: {
                /** Format: int64 */
                id: number;
                /**
                 * @description Display name; never empty.
                 * @example Alice Example
                 */
                name: string;
            };
            /** @enum {string} */
            action: "deploy" | "undeploy";
            /** @enum {string} */
            phase: "scheduled" | "due" | "in_progress" | "succeeded" | "failed" | "cancelled";
            /** @description Due for 10 minutes or more without a report. */
            overdue: boolean;
            /**
             * Format: date-time
             * @description The chosen time; null when submitted for now.
             */
            run_at: string | null;
            /**
             * Format: date-time
             * @description When it became due; null when it never did.
             */
            due_at: string | null;
            /** Format: date-time */
            updated_at: string;
            /** @description The latest message of the integration service. */
            message: string | null;
            /**
             * @description Why it was cancelled; present only on a cancelled request.
             * @enum {string}
             */
            end_reason?: "holder" | "admin" | "replaced" | "hold_released" | "hold_releasing" | "hold_transferred";
            /** @description The reason the admin gave; present only when an admin ended it. */
            end_note?: string;
        };
        /** @description The form a developer fills in to ask for a deployment (docs/design/deployment-requests.md, B1). */
        DeploymentForm: {
            /**
             * Format: int64
             * @description Goes up by one with every save; 0 when no form is saved.
             */
            revision: number;
            fields: components["schemas"]["DeploymentFormField"][];
        };
        DeploymentFormField: {
            /**
             * @description Unique in the form. The integration service receives the answer under this key.
             * @example channel
             */
            key: string;
            /** @example Channel */
            label: string;
            /** @enum {string} */
            type: "text" | "choice" | "secret" | "checkbox";
            /** @description Absent in a request means false; always present in a response. Never
             *     true for a secret. For a checkbox it means the box must be ticked.
             *      */
            required?: boolean;
            help?: string;
            /** @description The values of a `choice`, which has at least one; on no other type. */
            choices?: string[];
            /** @description Named alternatives to typing, on a `text` field only. */
            presets?: components["schemas"]["DeploymentFormPreset"][];
            /** @description What the field starts with: one of the choices for `choice`; a text
             *     or a preset for `text`; a boolean for `checkbox`. Never on a secret.
             *      */
            default?: string | boolean | {
                /** @description Key of one of the field's presets. */
                preset: string;
            };
            show_when?: components["schemas"]["DeploymentFormCondition"];
        };
        DeploymentFormPreset: {
            /**
             * @description Unique within the field.
             * @example latest_passed
             */
            key: string;
            /** @example Latest that passed checks */
            label: string;
        };
        /** @description The field shows only while another field is shown and has one of these values. */
        DeploymentFormCondition: {
            /**
             * @description Key of another field of type `choice` or `checkbox`.
             * @example channel
             */
            field: string;
            /** @description Values of that field; `true` and `false`, as strings, for a checkbox. */
            any_of: string[];
        };
        /**
         * @description The answer to each shown field, by field key. A field with no answer is left out.
         * @example {
         *       "channel": {
         *         "choice": "next"
         *       },
         *       "build": {
         *         "preset": "latest_passed"
         *       },
         *       "keep_logs": {
         *         "checked": true
         *       }
         *     }
         */
        DeploymentAnswers: {
            [key: string]: components["schemas"]["DeploymentAnswer"];
        };
        /** @description Exactly one member, which says what kind of answer it is, so a preset is never mistaken for typed text. */
        DeploymentAnswer: {
            /** @description One of the field's choices. */
            choice?: string;
            text?: string;
            /** @description Key of one of the field's presets. */
            preset?: string;
            /** @description Passed to the integration service and never kept. Blank means the service's default. */
            secret?: string;
            checked?: boolean;
        };
        DeploymentRequestCreate: {
            /** @enum {string} */
            action: "deploy" | "undeploy";
            /**
             * Format: int64
             * @description The caller's hold the page showed. When it has ended the answer is `hold_ended`.
             */
            hold_id?: number;
            /**
             * Format: int64
             * @description Revision of the form the answers were given to. Required for a deploy, absent for an undeploy.
             */
            form_revision?: number;
            answers?: components["schemas"]["DeploymentAnswers"];
            /**
             * Format: date-time
             * @description When to do it, with any UTC offset; stored in UTC. Null or absent means now.
             */
            run_at?: string | null;
            /** @description For an undeploy, whether to release the setup once it is no longer deployed. */
            release_when_deleted?: boolean;
            /**
             * Format: int64
             * @description The scheduled request of the same hold that this one changes.
             */
            replaces?: number | null;
        };
        DeploymentRequestCancel: {
            /** @description Required from an admin who is not the holder; refused from a holder who is not an admin. */
            reason?: string;
        };
        /** @description A deployment request as its holder and the admins read it. It never has a secret, only whether one was given. */
        DeploymentRequest: {
            /** Format: int64 */
            id: number;
            /**
             * Format: int64
             * @description The request this one changed.
             */
            replaces: number | null;
            /** @enum {string} */
            action: "deploy" | "undeploy";
            /** @enum {string} */
            phase: "scheduled" | "due" | "in_progress" | "succeeded" | "failed" | "cancelled";
            /** @description Due for 10 minutes or more without a report. */
            overdue: boolean;
            /**
             * Format: date-time
             * @description The chosen time; null when submitted for now.
             */
            run_at: string | null;
            /**
             * Format: date-time
             * @description When it became due; null while it is scheduled.
             */
            due_at: string | null;
            /**
             * Format: date-time
             * @description When it was stored.
             */
            created_at: string;
            /** Format: date-time */
            updated_at: string;
            release_when_deleted: boolean;
            /** Format: int64 */
            hold_id: number;
            /** Format: int64 */
            setup_id: number;
            /** @example lab-03 */
            setup_name: string;
            /** @description The fields that were shown when it was submitted, with the labels of that time. */
            fields: components["schemas"]["DeploymentRequestField"][];
            /** @description The answer to each field, by field key. */
            answers: {
                [key: string]: components["schemas"]["DeploymentRequestAnswer"];
            };
            /** @description The latest report of the integration service; null before the first. */
            status: {
                message: string | null;
                /** Format: date-time */
                observed_at: string | null;
                /** Format: date-time */
                received_at: string | null;
                /** @description What the service resolved an answer to, by field key. */
                resolved: {
                    [key: string]: string;
                };
            } | null;
            /**
             * @description Why it was cancelled; present only on a cancelled request.
             * @enum {string}
             */
            end_reason?: "holder" | "admin" | "replaced" | "hold_released" | "hold_releasing" | "hold_transferred";
            /** @description The reason the admin gave; present only when an admin ended it. */
            end_note?: string;
        };
        DeploymentRequestField: {
            /** @example channel */
            key: string;
            /** @example Channel */
            label: string;
            /** @enum {string} */
            type: "text" | "choice" | "secret" | "checkbox";
            presets?: components["schemas"]["DeploymentFormPreset"][];
        };
        /** @description Exactly one member. A secret has only `secret_given`. */
        DeploymentRequestAnswer: {
            choice?: string;
            text?: string;
            /** @description Key of one of the field's presets. */
            preset?: string;
            checked?: boolean;
            secret_given?: boolean;
        };
        DeploymentTestResult: {
            /** @enum {string} */
            outcome: "accepted" | "refused" | "not_delivered";
            /** @description Why the service refused, with every submitted secret replaced by `[redacted]`; null for any other outcome. */
            message: string | null;
            /** @description The service's messages by field key, redacted the same way; empty unless it refused. */
            fields: {
                [key: string]: string;
            };
            /**
             * @description Why the request was not delivered; null for any other outcome.
             *     `invalid_reply`: a success status without a decision in the body.
             *
             * @enum {string|null}
             */
            reason: "unreachable" | "timeout" | "certificate" | "status" | "invalid_reply" | null;
            /**
             * @description The status the service answered with; present only when `reason` is `status`.
             * @example 502
             */
            http_status?: number;
            /** Format: int64 */
            duration_ms: number;
        };
        AuditEntry: {
            /** Format: int64 */
            id: number;
            actor: {
                /** Format: int64 */
                id: number;
                name: string;
            };
            /** @example ledger.grant */
            action: string;
            /**
             * @description What was changed, e.g. `user:12` or `setup:4`
             * @example user:12
             */
            target: string;
            before: {
                [key: string]: unknown;
            } | null;
            after: {
                [key: string]: unknown;
            } | null;
            /** Format: date-time */
            created_at: string;
        };
        AuditList: {
            entries: components["schemas"]["AuditEntry"][];
            /** @description Entries matching the filters. */
            total: number;
            limit: number;
            offset: number;
        };
        /**
         * @description What a service account may call (one integration route each).
         * @enum {string}
         */
        ServiceScope: "state:read" | "pressure:write" | "deployments:write" | "holds:release" | "weights:write" | "deployment_requests:read" | "deployment_requests:write";
        /** @description A token as listed. The token itself is shown only once, when issued. */
        ServiceToken: {
            /** Format: int64 */
            id: number;
            /** Format: date-time */
            created_at: string;
            /** Format: date-time */
            expires_at: string | null;
            /**
             * Format: date-time
             * @description Recorded at most once a minute.
             */
            last_used_at: string | null;
        };
        IssuedServiceToken: {
            /** Format: int64 */
            id: number;
            /** Format: date-time */
            created_at: string;
            /** Format: date-time */
            expires_at: string | null;
            /** Format: date-time */
            last_used_at: string | null;
            /** @description `hgsa_<token id>_<secret>`. Shown in this response only; store it now. */
            token: string;
        };
        ServiceAccount: {
            /** Format: int64 */
            id: number;
            name: string;
            description: string;
            scopes: components["schemas"]["ServiceScope"][];
            enabled: boolean;
            /** Format: date-time */
            created_at: string;
            /** @description Oldest first. */
            tokens: components["schemas"]["ServiceToken"][];
        };
        ServiceAccountList: {
            /** @description By name. */
            service_accounts: components["schemas"]["ServiceAccount"][];
        };
        CreateServiceAccountRequest: {
            name: string;
            description?: string;
            scopes: components["schemas"]["ServiceScope"][];
        };
        UpdateServiceAccountRequest: {
            description: string;
            scopes: components["schemas"]["ServiceScope"][];
            enabled: boolean;
        };
        IssueServiceTokenRequest: {
            /**
             * Format: date-time
             * @description Optional; must be in the future.
             */
            expires_at?: string;
        };
        PressureReport: {
            /** @description Raw pressure; Hourglass smooths it. */
            value: number;
            /**
             * Format: date-time
             * @description Defaults to the time of receipt.
             */
            observed_at?: string;
        };
        PressureReportResult: {
            value: number;
            /** Format: date-time */
            observed_at: string;
            /** Format: date-time */
            received_at: string;
            /** Format: date-time */
            expires_at: string;
        };
        DeploymentReport: {
            /** @description The setup's name in Hourglass. */
            setup: string;
            /** @description Free-form; shown to admins like a provider's allocation labels. */
            labels?: components["schemas"]["Labels"];
        };
        DeploymentsReport: {
            /**
             * Format: date-time
             * @description Defaults to the time of receipt.
             */
            observed_at?: string;
            /** @description The complete set deployed now; empty means nothing is deployed. */
            deployments: components["schemas"]["DeploymentReport"][];
        };
        DeploymentsReportResult: {
            /** Format: date-time */
            observed_at: string;
            /** Format: date-time */
            received_at: string;
            /** Format: date-time */
            expires_at: string;
            accepted: number;
            /** @description Reported names that match no setup. */
            unknown: string[];
        };
        StateHolder: {
            /** Format: int64 */
            id: number;
            username: string;
            email: string;
            name: string;
        };
        StateHold: {
            /** Format: int64 */
            id: number;
            user: components["schemas"]["StateHolder"];
            /** Format: date-time */
            acquired_at: string;
            /** Format: date-time */
            metering_started_at: string | null;
            /** Format: date-time */
            deployed_at: string | null;
            /** Format: date-time */
            release_requested_at: string | null;
        };
        StateSetup: {
            name: string;
            labels: components["schemas"]["Labels"];
            details: {
                [key: string]: unknown;
            };
            enabled: boolean;
            /** @description From the stored report, not the last poll. */
            reported_deployed: boolean;
            /** @description The active hold; null for a free setup. */
            hold: components["schemas"]["StateHold"] | null;
            weight: components["schemas"]["StateSetupWeight"];
        };
        /** @description The weight a poll now would charge this setup, and the stored reported weight. The rate rule's selector is not returned. */
        StateSetupWeight: {
            /** @description The weight applied now. */
            applied: number;
            /**
             * @description Where `applied` comes from.
             * @enum {string}
             */
            source: "override" | "reported" | "rule" | "default";
            /** @description The stored report's weight for this setup, usable or not; null when there is none or reported weights are off. */
            reported: number | null;
            /**
             * @description Why `reported` is not applied, the first of `expired`, `out_of_bounds` and `override` that holds; null when it is applied, when there is none, or when reported weights are off.
             * @enum {string|null}
             */
            not_applied: "expired" | "out_of_bounds" | "override" | null;
            /** @description The entry's attributes when it is usable; `{}` otherwise. */
            attributes: {
                [key: string]: string;
            };
        };
        /** @description The `reported_weights` switch and limits, and the stored weights report's times (null when reported weights are off or before the first report). */
        StateWeights: {
            enabled: boolean;
            min: number;
            /** @description Null when no maximum is set. */
            max: number | null;
            /** Format: date-time */
            observed_at: string | null;
            /** Format: date-time */
            expires_at: string | null;
        };
        WeightReport: {
            /** @description The setup's name in Hourglass. */
            setup: string;
            /** @description Finite, and within the setting's min and max, both inclusive. */
            weight: number;
            /** @description For display only; keys follow the label key rule. */
            attributes?: {
                [key: string]: string;
            };
        };
        WeightsReport: {
            /**
             * Format: date-time
             * @description Defaults to the time of receipt.
             */
            observed_at?: string;
            /** @description The complete set of reported weights; empty means no setup has one. */
            weights: components["schemas"]["WeightReport"][];
        };
        WeightsReportResult: {
            /** Format: date-time */
            observed_at: string;
            /** Format: date-time */
            received_at: string;
            /**
             * Format: date-time
             * @description `observed_at` plus the setting's `max_age`.
             */
            expires_at: string;
            /** @description Entries whose name matches a setup. */
            accepted: number;
            /** @description Reported names that match no setup. */
            unknown: string[];
        };
        OpenDeploymentRequests: {
            /** Format: date-time */
            server_time: string;
            /**
             * @description `off` only while requests made earlier are still open.
             * @enum {string}
             */
            mode: "off" | "testing" | "on";
            /**
             * @description How long a request may be due without a report before it is overdue.
             * @example 600
             */
            overdue_after_seconds: number;
            requests: components["schemas"]["OpenDeploymentRequest"][];
        };
        /** @description An open request as the integration service reads it, here and in the `deployment_request.*` events. */
        OpenDeploymentRequest: {
            /** Format: int64 */
            id: number;
            /**
             * Format: int64
             * @description The request this one changed.
             */
            replaces: number | null;
            /** @enum {string} */
            action: "deploy" | "undeploy";
            /** @enum {string} */
            phase: "scheduled" | "due" | "in_progress";
            /** @description Due for `overdue_after_seconds` or more without a report. */
            overdue: boolean;
            /**
             * Format: date-time
             * @description The chosen time; null when submitted for now.
             */
            run_at: string | null;
            /**
             * Format: date-time
             * @description When it became due; null while it is scheduled.
             */
            due_at: string | null;
            /**
             * Format: date-time
             * @description When it was stored.
             */
            created_at: string;
            release_when_deleted: boolean;
            /** @description The answer to each field, by field key. */
            answers: {
                [key: string]: components["schemas"]["DeploymentRequestAnswer"];
            };
            /** @description The latest report; null before the first. */
            status: {
                message: string | null;
                /** Format: date-time */
                observed_at: string | null;
                /** Format: date-time */
                received_at: string | null;
                resolved: {
                    [key: string]: string;
                };
            } | null;
            /** @description The holder. */
            user: {
                /** Format: int64 */
                id: number;
                username: string;
                email: string;
                name: string;
            };
            setup: {
                /** @example lab-03 */
                name: string;
                labels: components["schemas"]["Labels"];
                details: {
                    [key: string]: unknown;
                } | null;
            };
            hold: {
                /** Format: int64 */
                id: number;
                /** Format: date-time */
                acquired_at: string;
            };
        };
        DeploymentStatusReport: {
            /** @enum {string} */
            phase: "in_progress" | "succeeded" | "failed";
            /** @description For a person; shown as plain text. Never put a secret in it. */
            message?: string;
            /**
             * Format: date-time
             * @description Defaults to the time of receipt.
             */
            observed_at?: string;
            /**
             * @description What the service resolved an answer to, by field key. Keys are
             *     fields of the request that are not secret. It replaces the values
             *     reported earlier; without it they stay.
             *
             * @example {
             *       "build": "5.0.4-207"
             *     }
             */
            resolved?: {
                [key: string]: string;
            };
        };
        DeploymentStatusResult: {
            /** Format: int64 */
            id: number;
            /** @enum {string} */
            phase: "in_progress" | "succeeded" | "failed";
            /** Format: date-time */
            observed_at: string;
            /** Format: date-time */
            received_at: string;
        };
        IntegrationState: {
            /** Format: date-time */
            server_time: string;
            poll: {
                interval_seconds: number;
                /** Format: date-time */
                last_ok_at: string | null;
            };
            pressure: {
                /** @description The configured pressure source. */
                source: string | null;
                reported: {
                    value: number;
                    /** Format: date-time */
                    observed_at: string;
                    /** Format: date-time */
                    expires_at: string;
                } | null;
                smoothed: number | null;
                multiplier: number;
            };
            deployments: {
                /** @description The configured provider. */
                provider: string | null;
                /** Format: date-time */
                observed_at: string | null;
                /** Format: date-time */
                expires_at: string | null;
            };
            weights: components["schemas"]["StateWeights"];
            setups: components["schemas"]["StateSetup"][];
        };
        ServiceReleaseRequest: {
            reason: string;
        };
        /** @description What some error codes come with; absent for every other error. `team_tokens_insufficient`: `team_tokens_left`.
         *     `exceeds_max`: `max_tokens`, `mode`. `nothing_to_take_back`:
         *     `reason_code`, `mode`. `setting_changed`: `max_tokens`, `mode`,
         *     `reason_code`. `has_team_members`: `direct_report_count`.
         *     `hierarchy_cycle`: `user_id`, `manager_id`. `hierarchy_too_deep`:
         *     `max_depth`. `conflict` on a team change: `current_manager_id`.
         *     `validation` of deployment answers: `fields`. `deployment_refused`:
         *     `fields`, the service's messages, absent when it sent none.
         *     `automation_unavailable`: `reason`, for admins only.
         *      */
        ErrorDetails: {
            /** @description A message per field key of the deployment form. */
            fields?: {
                [key: string]: string;
            };
            /**
             * @description Why the request was not delivered, as in the result of a test request.
             * @enum {string}
             */
            reason?: "unreachable" | "timeout" | "certificate" | "status" | "invalid_reply";
            team_tokens_left?: components["schemas"]["Tokens"];
            max_tokens?: components["schemas"]["Tokens"];
            mode?: components["schemas"]["TakeBackMode"];
            reason_code?: components["schemas"]["TakeBackReasonCode"];
            direct_report_count?: number;
            /** Format: int64 */
            user_id?: number;
            /** Format: int64 */
            manager_id?: number;
            /** @example 63 */
            max_depth?: number;
            /**
             * Format: int64
             * @description Null when the person now has no manager.
             */
            current_manager_id?: number | null;
        };
        /**
         * @description What a manager can take back (B1-B3). `assigned_only`: the unspent part of what they assigned this month (a person's own allowance counts as spent first). `anything_left`: also what is left of a person's own tokens, allowance included. For team tokens both values mean the unassigned part of what the manager assigned.
         * @enum {string}
         */
        TakeBackMode: "assigned_only" | "anything_left";
        /**
         * @description Why the take-back maximum is 0; null when it is above 0 (or the kind does not apply).
         * @enum {string|null}
         */
        TakeBackReasonCode: "no_balance" | "never_assigned" | "already_taken_back" | "assigned_spent" | "team_tokens_not_from_you" | null;
        UserRef: {
            /** Format: int64 */
            id: number;
            display_name: string;
        } | null;
        /**
         * @description `own`: a person's own tokens (developer or admin). `team`: a manager's team tokens.
         * @enum {string}
         */
        TokenKind: "own" | "team";
        /** @description A manager's team tokens this period. The parts add up to `left_tokens`: monthly + granted + assigned to owner − taken back from owner − assigned by owner + taken back by owner − expired. */
        TeamTokens: {
            left_tokens: components["schemas"]["Tokens"];
            /** @description An admin has set a monthly amount (even 0). False: never set, or removed with the role. */
            monthly_set: boolean;
            /** @description What each month starts with (the stored amount; 0 when not set). */
            monthly_next_tokens: components["schemas"]["Tokens"];
            /**
             * Format: date-time
             * @description The next month start, when unassigned team tokens expire and refill.
             */
            refill_at: string;
            parts: {
                monthly_tokens: components["schemas"]["Tokens"];
                /** @description Admin additions and corrections this month (signed). */
                granted_tokens: components["schemas"]["Tokens"];
                /** @description Assigned into these team tokens by managers above. */
                assigned_to_owner_tokens: components["schemas"]["Tokens"];
                /** @description Taken back out of these team tokens by managers above (positive). */
                taken_back_from_owner_tokens: components["schemas"]["Tokens"];
                /** @description Assigned on by the owner (positive). */
                assigned_by_owner_tokens: components["schemas"]["Tokens"];
                /** @description Taken back by the owner from their team. */
                taken_back_by_owner_tokens: components["schemas"]["Tokens"];
                /** @description Expired this month (positive); non-zero only after the manager role was removed and given back this month. */
                expired_tokens: components["schemas"]["Tokens"];
            };
        };
        TakeBack: {
            /** @description The most the caller can take back now; null when the person has no tokens of this kind. */
            max_tokens: number | null;
            reason_code: components["schemas"]["TakeBackReasonCode"];
        };
        TeamMember: {
            /** Format: int64 */
            id: number;
            display_name: string;
            email: string;
            /**
             * Format: int64
             * @description Their direct manager (the caller or someone in the caller's team).
             */
            manager_id: number;
            /** @description 1 for a direct report of the caller. */
            depth: number;
            roles: components["schemas"]["Role"][];
            /** @description Developer or admin. */
            has_own_tokens: boolean;
            is_manager: boolean;
            /** @description Lost every role and stays in the team until an admin removes them (H5). */
            has_no_role: boolean;
            /** @description Own tokens left this month; null when `has_own_tokens` is false. */
            tokens_left: number | null;
            overdrawn: boolean;
            burn_per_hour_tokens: components["schemas"]["Tokens"];
            burning: components["schemas"]["Burning"][];
            /** @enum {string} */
            projection: "date" | "not_this_month" | "not_burning";
            /** Format: date-time */
            projected_runout_at: string | null;
            days: {
                /** @description Tokens debited per day, aligned with the response's `dates`. */
                debited_tokens: components["schemas"]["Tokens"][];
                average_tokens: components["schemas"]["Tokens"];
                /** @description The day with the most debited; null when nothing was debited. */
                highest: {
                    /** Format: date */
                    date: string;
                    tokens: components["schemas"]["Tokens"];
                } | null;
                total_tokens: components["schemas"]["Tokens"];
            };
            /** @description For a member with the manager role; null otherwise. */
            team: {
                left_tokens: components["schemas"]["Tokens"];
                monthly_set: boolean;
                /** @description This month's monthly credit. */
                monthly_tokens: components["schemas"]["Tokens"];
                monthly_next_tokens: components["schemas"]["Tokens"];
                direct_report_count: number;
                member_count: number;
                /** @description What the caller assigned into their team tokens this month, net of take-backs. */
                you_assigned_net_tokens: components["schemas"]["Tokens"];
            } | null;
            /** @description What everyone below this member burns now, at every level (the member not counted); the per-row form of `cards.burn_per_hour_tokens`. Null when nobody is placed under the member. */
            team_burn: {
                burn_per_hour_tokens: components["schemas"]["Tokens"];
                /** @description How many people below the member burn now. */
                people_burning: number;
                /** @description The member's own `burn_per_hour_tokens` plus the team's; the figure to sort a manager row by. */
                total_burn_per_hour_tokens: components["schemas"]["Tokens"];
            } | null;
            this_month: {
                allowance_tokens: components["schemas"]["Tokens"];
                granted_tokens: components["schemas"]["Tokens"];
                /** @description Own tokens assigned to them this month, per manager, most first. */
                assigned_to_them: components["schemas"]["ActorTokens"][];
                /** @description Own tokens taken back from them this month, per manager, most first. */
                taken_back_from_them: components["schemas"]["ActorTokens"][];
                /** @description What the caller assigned to them this month, both kinds. */
                you_assigned_tokens: components["schemas"]["Tokens"];
                /** @description What the caller took back from them this month, both kinds. */
                you_took_back_tokens: components["schemas"]["Tokens"];
            };
            take_back: {
                own: components["schemas"]["TakeBack"];
                team: components["schemas"]["TakeBack"];
            };
        };
        /** @description A manager who assigned or took back tokens. One outside the viewer's view (not the viewer, not in their tree, not above them) has no `actor_id` and the name "Another manager"; several such managers are merged into one entry. */
        ActorTokens: {
            /**
             * Format: int64
             * @description Absent for a manager the viewer may not see.
             */
            actor_id?: number;
            display_name: string;
            tokens: components["schemas"]["Tokens"];
        };
        TeamResponse: {
            /** @example 2026-12 */
            period: string;
            /** Format: date-time */
            period_ends_at: string;
            /** @description The days of the period up to today (configured timezone). */
            dates: string[];
            take_back_mode: components["schemas"]["TakeBackMode"];
            viewer: {
                manager: components["schemas"]["UserRef"];
                has_own_tokens: boolean;
            };
            team_tokens: components["schemas"]["TeamTokens"];
            cards: {
                burn_per_hour_tokens: components["schemas"]["Tokens"];
                people_holding: number;
                setups_held: number;
                member_count: number;
                direct_report_count: number;
                /** @description The caller's direct reports who are managers, with the size of their teams. */
                sub_teams: {
                    /** Format: int64 */
                    id: number;
                    display_name: string;
                    member_count: number;
                }[];
            };
            members: components["schemas"]["TeamMember"][];
        };
        /** @description The other person of a transfer. When the viewer may not see them (not the viewer, not in their tree, not above them) `id` is absent and `display_name` is "Another manager". Admin routes always name them. */
        TeamLedgerCounterpart: {
            /** Format: int64 */
            id?: number;
            display_name: string;
        } | null;
        /** @description One entry of a manager's team tokens ledger, from the owner's side. `direction` and `expiry_cause` say what happened, so a client never reads meaning from the sign of `amount_tokens`. `counterpart` is, for assignment and takeback, the transfer's other person (null otherwise). */
        TeamLedgerEntry: {
            /** Format: int64 */
            id: number;
            /** Format: date-time */
            created_at: string;
            period: string;
            /** @enum {string} */
            type: "monthly" | "grant" | "assignment" | "takeback" | "expiry";
            /**
             * @description `in`: the owner's team tokens rose; `out`: they fell. assignment out = "You assigned", assignment in = "Assigned to you", takeback in = "You took back", takeback out = "Taken back from you".
             * @enum {string}
             */
            direction: "in" | "out";
            /**
             * @description For `expiry`, why the tokens expired; null for every other type.
             * @enum {string|null}
             */
            expiry_cause: "month_end" | "role_removed" | null;
            /** @description Signed. */
            amount_tokens: components["schemas"]["Tokens"];
            balance_after_tokens: components["schemas"]["Tokens"];
            counterpart: components["schemas"]["TeamLedgerCounterpart"];
            /**
             * @description For assignment and takeback, which tokens the transfer moved; null otherwise.
             * @enum {string|null}
             */
            kind: "own" | "team" | null;
            /** @description Who wrote it (the manager of a transfer, the admin of a grant, a first amount or a role removal); null for a month-start refill, a month-end expiry and a merged entry. */
            actor_name: string | null;
            reason: string | null;
            /** @description A `monthly` entry credited at once when an admin first set the amount. */
            first_amount: boolean;
            entry_count: number;
        };
        TeamLedgerResponse: {
            period: string;
            available_periods: string[];
            entries: components["schemas"]["TeamLedgerEntry"][];
            next_cursor: string | null;
        };
        AssignRequest: {
            /** Format: int64 */
            user_id: number;
            kind: components["schemas"]["TokenKind"];
            /** @description Above zero; at most the caller's team tokens left. */
            amount_tokens: number;
            /** @description Optional. */
            reason?: string;
        };
        TakebackRequest: {
            /** Format: int64 */
            user_id: number;
            kind: components["schemas"]["TokenKind"];
            amount_tokens: number;
            reason: string;
            seen_mode?: components["schemas"]["TakeBackMode"];
        };
        Transfer: {
            /** Format: int64 */
            id: number;
            /** @enum {string} */
            direction: "assignment" | "takeback";
            kind: components["schemas"]["TokenKind"];
            /** Format: int64 */
            user_id: number;
            amount_tokens: components["schemas"]["Tokens"];
            reason: string;
            /** Format: date-time */
            created_at: string;
        };
        TransferResult: {
            transfer: components["schemas"]["Transfer"];
        };
        AdminTeam: {
            team_tokens: components["schemas"]["TeamTokens"];
            monthly_set: boolean;
            /** @description This month's monthly credit. */
            monthly_tokens: components["schemas"]["Tokens"];
            monthly_next_tokens: components["schemas"]["Tokens"];
            /** @description Saving an amount above 0 now would also credit it at once. */
            credits_now_if_saved: boolean;
            direct_report_count: number;
            member_count: number;
        } | null;
        /** @description A manager's team figures; null for a user without the manager role. */
        AdminUserTeam: {
            left_tokens: components["schemas"]["Tokens"];
            monthly_set: boolean;
            monthly_tokens: components["schemas"]["Tokens"];
            monthly_next_tokens: components["schemas"]["Tokens"];
            credits_now_if_saved: boolean;
            direct_report_count: number;
            member_count: number;
        } | null;
        AdminTeamsResponse: {
            period: string;
            /** Format: date-time */
            period_ends_at: string;
            cards: {
                managers: number;
                managers_with_members: number;
                monthly_this_month_tokens: components["schemas"]["Tokens"];
                monthly_next_month_tokens: components["schemas"]["Tokens"];
                not_in_team: number;
            };
            people: {
                /** Format: int64 */
                id: number;
                display_name: string;
                email: string;
                roles: components["schemas"]["Role"][];
                /** Format: int64 */
                manager_id: number | null;
                has_no_role: boolean;
                tokens_left: number | null;
                overdrawn: boolean;
                team: components["schemas"]["AdminTeam"];
            }[];
            not_in_team: {
                /** Format: int64 */
                id: number;
                display_name: string;
                email: string;
                roles: components["schemas"]["Role"][];
            }[];
        };
        SetManagerRequest: {
            /**
             * Format: int64
             * @description The new manager; null removes the user from their team.
             */
            manager_id: number | null;
            /**
             * Format: int64
             * @description The manager the dialog showed; null for none.
             */
            expected_manager_id: number | null;
        };
        AddTeamMembersRequest: {
            people: {
                /** Format: int64 */
                user_id: number;
                /**
                 * Format: int64
                 * @description The manager the dialog showed for this person; null for none.
                 */
                expected_manager_id: number | null;
            }[];
        };
        AddTeamMembersResult: {
            /** @description People who had no manager. */
            added: number;
            /** @description People who came from another team. */
            moved: number;
        };
        MonthlyTokensRequest: {
            amount_tokens: number;
        };
        MonthlyTokensResult: {
            /** @description Credited at once (a first amount); 0 otherwise. */
            credited_now_tokens: components["schemas"]["Tokens"];
            /**
             * Format: date-time
             * @description The month start from which the amount applies; null when it was credited at once.
             */
            applies_from: string | null;
            monthly_set: boolean;
            /** @description This month's monthly credit after the change. */
            monthly_tokens: components["schemas"]["Tokens"];
            monthly_next_tokens: components["schemas"]["Tokens"];
        };
    };
    responses: {
        /** @description 400 `validation` (optional `field`) or `invalid_selector`. */
        BadRequest: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/json": components["schemas"]["Error"];
            };
        };
        /** @description 401 `unauthenticated`. */
        Unauthenticated: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/json": components["schemas"]["Error"];
            };
        };
        /** @description 403 `no_role`, `forbidden`, `csrf` or `password_change_required`. */
        Forbidden: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/json": components["schemas"]["Error"];
            };
        };
        /** @description 404 `not_found`. */
        NotFound: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/json": components["schemas"]["Error"];
            };
        };
        /** @description 409 with one of the conflict codes named in the operation description. */
        Conflict: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/json": components["schemas"]["Error"];
            };
        };
        /** @description 429 `rate_limited`. */
        RateLimited: {
            headers: {
                /** @description Seconds until another attempt is allowed. */
                "Retry-After"?: number;
                [name: string]: unknown;
            };
            content: {
                "application/json": components["schemas"]["Error"];
            };
        };
        /** @description 401 `unauthenticated`. Missing, wrong, expired or revoked token, or a disabled or deleted account; the reason is not given (SVC-5). A session cookie is not read (SVC-2). */
        ServiceUnauthenticated: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/json": components["schemas"]["Error"];
            };
        };
        /** @description 403 `forbidden`. The token lacks the route's scope; nothing else is said (SVC-3). */
        ServiceForbidden: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/json": components["schemas"]["Error"];
            };
        };
        /** @description 500 `internal`. */
        InternalError: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/json": components["schemas"]["Error"];
            };
        };
    };
    parameters: {
        /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
        CsrfToken: string;
        Id: number;
        /** @description Period as `YYYY-MM`; defaults to the current period. */
        PeriodQuery: string;
        /** @description `day` merges entries into one per local day (see the operation). Absent: one entry per stored row. */
        RollupQuery: "day";
        /** @description Page size. Absent, every entry of the view is returned and `next_cursor` is null. */
        LimitQuery: number;
        /** @description The `next_cursor` of the previous page, for the same `period` and `rollup`. Opaque. Requires `limit`. */
        CursorQuery: string;
    };
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    oidcStart: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Redirect to the identity provider. */
            302: {
                headers: {
                    /** @description Authorization endpoint URL. */
                    Location?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    oidcCallback: {
        parameters: {
            query?: {
                /** @description Authorization code. */
                code?: string;
                /** @description Anti-forgery state. */
                state?: string;
                /** @description Error reported by the issuer. */
                error?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Redirect back to the UI. */
            302: {
                headers: {
                    Location?: string;
                    /** @description Session cookie (HttpOnly, Secure, SameSite=Lax), set only when sign-in succeeded. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            404: components["responses"]["NotFound"];
        };
    };
    localSignIn: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["LocalSignInRequest"];
            };
        };
        responses: {
            /** @description Signed in; session cookie set. */
            200: {
                headers: {
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Session"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            429: components["responses"]["RateLimited"];
            500: components["responses"]["InternalError"];
        };
    };
    changeLocalPassword: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ChangePasswordRequest"];
            };
        };
        responses: {
            /** @description Password changed. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Session"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            429: components["responses"]["RateLimited"];
            500: components["responses"]["InternalError"];
        };
    };
    logout: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Session ended; cookie cleared. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    getHealth: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Healthy. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Health"];
                };
            };
            /** @description Not healthy. */
            503: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Health"];
                };
            };
        };
    };
    getAuthMethods: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Methods. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AuthMethods"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    getBranding: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The branding. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Branding"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    getBrandingLogo: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The image. `Content-Type` names its format. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "image/svg+xml": unknown;
                    "image/png": unknown;
                    "image/jpeg": unknown;
                    "image/webp": unknown;
                };
            };
            /** @description The image has not changed since the `ETag` the request named. */
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            500: components["responses"]["InternalError"];
        };
    };
    getBrandingFavicon: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The image. `Content-Type` names its format. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "image/x-icon": unknown;
                    "image/png": unknown;
                    "image/svg+xml": unknown;
                };
            };
            /** @description The image has not changed since the `ETag` the request named. */
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            500: components["responses"]["InternalError"];
        };
    };
    getBrandingFaviconScalable: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The image. `Content-Type` names its format. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "image/svg+xml": unknown;
                    "image/png": unknown;
                    "image/x-icon": unknown;
                };
            };
            /** @description The image has not changed since the `ETag` the request named. */
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            500: components["responses"]["InternalError"];
        };
    };
    getBrandingAppleTouchIcon: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The image. `Content-Type` names its format. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "image/png": unknown;
                };
            };
            /** @description The image has not changed since the `ETag` the request named. */
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            500: components["responses"]["InternalError"];
        };
    };
    getBrandingLoginImage: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The image. `Content-Type` names its format. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "image/svg+xml": unknown;
                    "image/png": unknown;
                    "image/jpeg": unknown;
                    "image/webp": unknown;
                };
            };
            /** @description The image has not changed since the `ETag` the request named. */
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            500: components["responses"]["InternalError"];
        };
    };
    getSession: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The session. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Session"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            500: components["responses"]["InternalError"];
        };
    };
    getMe: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Own summary. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Me"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    listMyHolds: {
        parameters: {
            query?: {
                /** @description Restrict to active or released holds. */
                state?: "active" | "released";
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Holds. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": {
                        holds: components["schemas"]["Hold"][];
                    };
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    listMyLedger: {
        parameters: {
            query?: {
                /** @description Period as `YYYY-MM`; defaults to the current period. */
                period?: components["parameters"]["PeriodQuery"];
                /** @description `day` merges debit rows into one entry per hold and local day. Absent: one entry per stored row. */
                rollup?: "day";
                /** @description Page size. Absent, every entry of the view is returned and `next_cursor` is null. */
                limit?: number;
                /** @description The `next_cursor` of the previous page, for the same `period` and `rollup`. Opaque to clients. Requires `limit`; without it, or malformed, is 400 `validation`. */
                cursor?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Ledger. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["LedgerResponse"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    getMyUsage: {
        parameters: {
            query?: {
                /** @description Period as `YYYY-MM`; defaults to the current period. */
                period?: components["parameters"]["PeriodQuery"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Usage. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["UsageResponse"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    getPressure: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Pressure. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Pressure"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    listSetups: {
        parameters: {
            query?: {
                /** @description Label selector, e.g. `tier=a,site in (x,y)`. */
                selector?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Setups. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SetupList"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    acquireSetup: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The new hold. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Hold"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    listTransferRecipients: {
        parameters: {
            query: {
                q: string;
            };
            header?: never;
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Matching active SSO users with unique addresses, excluding the owner. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": {
                        recipients: components["schemas"]["TransferRecipient"][];
                    };
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    transferHold: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["HoldTransfer"];
            };
        };
        responses: {
            /** @description Transfer action applied. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    releaseHold: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody?: {
            content: {
                "application/json": components["schemas"]["ReleaseRequest"];
            };
        };
        responses: {
            /** @description The released hold. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Hold"];
                };
            };
            /** @description The setup is still deployed. The hold is still active with `release_requested_at` set; it is released when the setup is no longer reported. */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Hold"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    getDeploymentForm: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The form. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeploymentForm"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    createDeploymentRequest: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["DeploymentRequestCreate"];
            };
        };
        responses: {
            /** @description The stored request. `due` when it was submitted for now, `scheduled` otherwise. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeploymentRequest"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    getDeploymentRequest: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The request. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeploymentRequest"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    cancelDeploymentRequest: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody?: {
            content: {
                "application/json": components["schemas"]["DeploymentRequestCancel"];
            };
        };
        responses: {
            /** @description The cancelled request. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeploymentRequest"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    getTeam: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The team. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TeamResponse"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    listTeamLedger: {
        parameters: {
            query?: {
                /** @description Period as `YYYY-MM`; defaults to the current period. */
                period?: components["parameters"]["PeriodQuery"];
                /** @description `day` merges entries into one per local day (see the operation). Absent: one entry per stored row. */
                rollup?: components["parameters"]["RollupQuery"];
                /** @description Page size. Absent, every entry of the view is returned and `next_cursor` is null. */
                limit?: components["parameters"]["LimitQuery"];
                /** @description The `next_cursor` of the previous page, for the same `period` and `rollup`. Opaque. Requires `limit`. */
                cursor?: components["parameters"]["CursorQuery"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Team tokens ledger. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TeamLedgerResponse"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    createTeamAssignment: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["AssignRequest"];
            };
        };
        responses: {
            /** @description The transfer. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TransferResult"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    createTeamTakeback: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["TakebackRequest"];
            };
        };
        responses: {
            /** @description The transfer. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TransferResult"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    listAdminUsers: {
        parameters: {
            query?: {
                status?: components["schemas"]["UserStatus"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Users. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AdminUserList"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    setUserRoles: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SetRolesRequest"];
            };
        };
        responses: {
            /** @description The updated user. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AdminUser"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    rejectUser: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The updated user. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AdminUser"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    grantTokens: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["GrantRequest"];
            };
        };
        responses: {
            /** @description The ledger entry and the updated user. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["BalanceChangeResult"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    resetBalance: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ResetRequest"];
            };
        };
        responses: {
            /** @description The ledger entry and the updated user. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["BalanceChangeResult"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    setUserManager: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SetManagerRequest"];
            };
        };
        responses: {
            /** @description The updated user. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AdminUser"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    listAdminTeams: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Teams. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AdminTeamsResponse"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    listAdminTeamLedger: {
        parameters: {
            query?: {
                /** @description Period as `YYYY-MM`; defaults to the current period. */
                period?: components["parameters"]["PeriodQuery"];
                /** @description `day` merges entries into one per local day (see the operation). Absent: one entry per stored row. */
                rollup?: components["parameters"]["RollupQuery"];
                /** @description Page size. Absent, every entry of the view is returned and `next_cursor` is null. */
                limit?: components["parameters"]["LimitQuery"];
                /** @description The `next_cursor` of the previous page, for the same `period` and `rollup`. Opaque. Requires `limit`. */
                cursor?: components["parameters"]["CursorQuery"];
            };
            header?: never;
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Team tokens ledger. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TeamLedgerResponse"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    addTeamMembers: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["AddTeamMembersRequest"];
            };
        };
        responses: {
            /** @description How many people were added and moved. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AddTeamMembersResult"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    setTeamMonthlyTokens: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["MonthlyTokensRequest"];
            };
        };
        responses: {
            /** @description What was saved and credited. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MonthlyTokensResult"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    listPreapprovals: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Pre-approvals. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PreapprovalList"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    addPreapprovals: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["AddPreapprovalsRequest"];
            };
        };
        responses: {
            /** @description How many emails were added and how many existing entries were updated. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AddPreapprovalsResult"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    deletePreapproval: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Removed. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    createSetup: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SetupInput"];
            };
        };
        responses: {
            /** @description The new setup (admin view). */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Setup"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    updateSetup: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SetupInput"];
            };
        };
        responses: {
            /** @description The updated setup (admin view). */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Setup"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    deleteSetup: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Deleted. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    getRules: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Rules. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RulesResponse"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    replaceRules: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["RulesInput"];
            };
        };
        responses: {
            /** @description Saved rules. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RulesResponse"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    getSettings: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Settings. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SettingsResponse"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    updateSettings: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["Settings"];
            };
        };
        responses: {
            /** @description Saved settings. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SettingsResponse"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    getAutomation: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The state. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AutomationStatus"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    setAutomationMode: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["AutomationModeBody"];
            };
        };
        responses: {
            /** @description The mode now in force. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AutomationModeBody"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    addAutomationTester: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": {
                    /**
                     * @description The person's sign-in email; upper and lower case are the same.
                     * @example alice@example.com
                     */
                    email: string;
                };
            };
        };
        responses: {
            /** @description The new tester. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AutomationTester"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    removeAutomationTester: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Removed. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    getAutomationForm: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The saved form. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeploymentForm"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    replaceAutomationForm: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["DeploymentForm"];
            };
        };
        responses: {
            /** @description The saved form. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeploymentForm"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    sendTestRequest: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": {
                    answers: components["schemas"]["DeploymentAnswers"];
                };
            };
        };
        responses: {
            /** @description How the test ended. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeploymentTestResult"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    listAutomationRequests: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The requests. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AutomationRequestList"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    getCollector: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Collector state. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Collector"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    listAudit: {
        parameters: {
            query?: {
                /** @description Actor user id. */
                actor?: number;
                /** @description Exact action name, e.g. `ledger.grant`. */
                action?: string;
                limit?: number;
                offset?: number;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Audit entries. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AuditList"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    listServiceAccounts: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Service accounts. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccountList"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    createServiceAccount: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateServiceAccountRequest"];
            };
        };
        responses: {
            /** @description The new account. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccount"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    updateServiceAccount: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateServiceAccountRequest"];
            };
        };
        responses: {
            /** @description The updated account. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccount"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    deleteServiceAccount: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Deleted. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    issueServiceToken: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody?: {
            content: {
                "application/json": components["schemas"]["IssueServiceTokenRequest"];
            };
        };
        responses: {
            /** @description The new token, shown once. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["IssuedServiceToken"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    revokeServiceToken: {
        parameters: {
            query?: never;
            header: {
                /** @description The `csrf_token` from `GET /api/v1/session`. A missing or wrong token is 403 `csrf`. */
                "X-CSRF-Token": components["parameters"]["CsrfToken"];
            };
            path: {
                id: components["parameters"]["Id"];
                tokenId: number;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Revoked. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    reportPressure: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PressureReport"];
            };
        };
        responses: {
            /** @description The stored report. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PressureReportResult"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["ServiceUnauthenticated"];
            403: components["responses"]["ServiceForbidden"];
            409: components["responses"]["Conflict"];
            429: components["responses"]["RateLimited"];
            500: components["responses"]["InternalError"];
        };
    };
    reportDeployments: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["DeploymentsReport"];
            };
        };
        responses: {
            /** @description The stored report. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeploymentsReportResult"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["ServiceUnauthenticated"];
            403: components["responses"]["ServiceForbidden"];
            409: components["responses"]["Conflict"];
            429: components["responses"]["RateLimited"];
            500: components["responses"]["InternalError"];
        };
    };
    getIntegrationState: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The state. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["IntegrationState"];
                };
            };
            401: components["responses"]["ServiceUnauthenticated"];
            403: components["responses"]["ServiceForbidden"];
            429: components["responses"]["RateLimited"];
            500: components["responses"]["InternalError"];
        };
    };
    serviceReleaseHold: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ServiceReleaseRequest"];
            };
        };
        responses: {
            /** @description The released hold. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Hold"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["ServiceUnauthenticated"];
            403: components["responses"]["ServiceForbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            429: components["responses"]["RateLimited"];
            500: components["responses"]["InternalError"];
        };
    };
    reportWeights: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["WeightsReport"];
            };
        };
        responses: {
            /** @description The stored report. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WeightsReportResult"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["ServiceUnauthenticated"];
            403: components["responses"]["ServiceForbidden"];
            409: components["responses"]["Conflict"];
            429: components["responses"]["RateLimited"];
            500: components["responses"]["InternalError"];
        };
    };
    listOpenDeploymentRequests: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The open requests, oldest first. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OpenDeploymentRequests"];
                };
            };
            401: components["responses"]["ServiceUnauthenticated"];
            403: components["responses"]["ServiceForbidden"];
            409: components["responses"]["Conflict"];
            429: components["responses"]["RateLimited"];
            500: components["responses"]["InternalError"];
        };
    };
    reportDeploymentStatus: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                id: components["parameters"]["Id"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["DeploymentStatusReport"];
            };
        };
        responses: {
            /** @description The stored report. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeploymentStatusResult"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["ServiceUnauthenticated"];
            403: components["responses"]["ServiceForbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            429: components["responses"]["RateLimited"];
            500: components["responses"]["InternalError"];
        };
    };
}
