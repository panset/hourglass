// SPDX-License-Identifier: MIT
// Acceptance path (docs/SPEC.md, "Acceptance path"), driven through the real UI in headless Chromium.
// The same file runs against the bundled and the split stack (E2E_MODE). Test ids cite the steps:
//   A1 not-authorized (AUTH-5), A2 admin approves (ADM-1), A3 acquire (HOLD-1), A4 pool + metering (MET-1, MET-4),
//   A5 pressure band (MET-2, MET-3), A6 hold limit (HOLD-3), A7 release of a deployed setup is pending until teardown (HOLD-2, HOLD-6, HOLD-7),
//   A8 month rollover with debt (LED-3).
// Added with the ledger, labels and onboarding change (design "Tests"): A2g the greeting (UI-10), A2f filtering by label
//   through the Label selector box's suggestions (UI-21, which replaced the chips of UI-9),
//   A2p a pre-approved user's first sign-in (PRE-1), A8p ledger paging and views (UI-8), A8c compaction through the real stack (LED-7, LED-8).
// Only two things are driven outside the UI, as they stand in for the outside world: the simulator control API
// (pool and pressure) and the e2e clock control (month jump).
import { expect, test, type BrowserContext, type Locator, type Page } from "@playwright/test";
import fs from "node:fs";
import path from "node:path";

const MODE = process.env.E2E_MODE ?? "bundled";
const OUT = process.env.E2E_OUT ?? path.resolve(__dirname, "..", "..", "out", MODE);
const BASE = process.env.E2E_BASE_URL ?? "http://localhost:8080";
const KC_PORT = process.env.E2E_KEYCLOAK_PORT ?? "8081"; // host ports can be moved, see e2e/README.md "Other host ports"
const APP_HOST = new URL(BASE).host;
const SIM = process.env.E2E_SIM_URL ?? "http://localhost:8990";
const CLOCK = process.env.E2E_CLOCK_URL ?? "http://localhost:8091";

// Fake development credentials of the local stack (deploy/README.md); nothing real.
const ADMIN_INITIAL = "dev-only-not-a-secret";
const ADMIN_NEW = "dev-only-e2e-admin-password";
const ALICE = { user: "alice", password: "dev-only-alice" };
// Dave is in the realm for this file only: no other scenario signs him in, so the admin can pre-approve him before his first sign-in (A2p).
const DAVE = { user: "dave", password: "dev-only-dave", email: "dave@example.com" };

const SETUP_A = "lab-03"; // size=large, weight 2 (rate rule size=large)
const SETUP_B = "lab-04"; // size=large
const SETUP_FREE = "lab-01"; // size=medium, stays free
const POOL_A = `${SETUP_A}_RP`; // the provider strips the suffix (pool_name_suffix in deploy/config.sample.yaml, D40)
const POLL_WAIT = 9 * 60_000; // first poll after startup sleeps up to 5 minutes (default interval)

// ---------------------------------------------------------------- reporting

interface StepResult {
  id: string;
  title: string;
  status: "pass" | "fail";
  seconds: number;
  asserted: string[];
  observed: Record<string, unknown>;
  error?: string;
}
const results: StepResult[] = [];
let current: StepResult | undefined;
const shots = { n: 0 };

const asserted = (s: string) => current?.asserted.push(s);
const observe = (k: string, v: unknown) => {
  if (current) current.observed[k] = v;
};

async function shot(page: Page | undefined, label: string) {
  if (!page || page.isClosed()) return;
  const file = path.join(OUT, "screenshots", `${String(++shots.n).padStart(2, "0")}-${label}.png`);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  await page.screenshot({ path: file, fullPage: true }).catch(() => undefined);
}

/** Runs one acceptance step; a failure is recorded (with a screenshot) and the run continues. */
async function step(id: string, title: string, page: () => Page | undefined, fn: () => Promise<void>) {
  const r: StepResult = { id, title, status: "pass", seconds: 0, asserted: [], observed: {} };
  current = r;
  const t0 = Date.now();
  console.log(`== ${id} ${title}`);
  try {
    await fn();
  } catch (e) {
    r.status = "fail";
    r.error = String((e as Error).message ?? e).split("\n").slice(0, 12).join("\n");
    console.log(`!! ${id} FAILED: ${r.error}`);
  }
  r.seconds = Math.round((Date.now() - t0) / 1000);
  await shot(page(), `${id}-${r.status}`);
  results.push(r);
  current = undefined;
}

// ---------------------------------------------------------------- helpers

const num = (s: string) => Number(s.replace(/−/g, "-").replace(/[+,]/g, "").replace(/[^\d.\-]/g, ""));

async function simPut(p: string, body: unknown) {
  const res = await fetch(`${SIM}${p}`, { method: "PUT", body: JSON.stringify(body) });
  expect(res.ok, `simulator PUT ${p}: ${res.status}`).toBeTruthy();
}

async function signInSSO(page: Page, who: { user: string; password: string }) {
  await page.goto("/login");
  await page.getByRole("link", { name: "Sign in with SSO" }).click();
  await finishKeycloak(page, who);
}

/** Fills Keycloak's form when it is shown; with a live Keycloak session it just redirects back. */
async function finishKeycloak(page: Page, who: { user: string; password: string }) {
  await page.waitForURL((u) => u.host === `keycloak.localhost:${KC_PORT}` || (u.host === APP_HOST && !u.pathname.startsWith("/auth/")), { timeout: 60_000 });
  if (page.url().includes("keycloak.localhost")) {
    await page.locator("#username").fill(who.user);
    await page.locator("#password").fill(who.password);
    await page.locator("#kc-login").click();
  }
  await page.waitForURL((u) => u.origin === BASE && !u.pathname.startsWith("/auth/"), { timeout: 60_000 });
}

async function adminSignIn(page: Page) {
  await page.goto("/login");
  await page.getByLabel("Username").fill("admin");
  await page.getByLabel("Password").fill(ADMIN_INITIAL);
  await page.getByRole("button", { name: "Sign in as admin" }).click();
  await expect(page.getByRole("heading", { name: "Change your password" })).toBeVisible();
  await page.getByLabel("Current password").fill(ADMIN_INITIAL);
  await page.getByLabel("New password", { exact: true }).fill(ADMIN_NEW);
  await page.getByLabel("Repeat new password").fill(ADMIN_NEW);
  await page.getByRole("button", { name: "Change password" }).click();
  await expect(page.getByRole("navigation", { name: "Main" })).toBeVisible();
}

/**
 * The month jump moves Hourglass's clock about 12 days ahead, while Keycloak runs on the real clock. An ID token
 * issued after the jump would be fine, but the sign-in that follows the jump (the old session has expired under the
 * new clock) must not be rejected for a token Keycloak signed with its default 5 minute lifetime. So, as part of
 * standing up the identity provider (outside world, like the simulator), the realm's token lifetimes are raised to
 * 40 days through Keycloak's admin REST API. Hourglass itself is untouched.
 */
async function stretchKeycloakTokenLifetime() {
  const kc = process.env.E2E_KEYCLOAK_URL ?? `http://localhost:${KC_PORT}`;
  const tok = await fetch(`${kc}/realms/master/protocol/openid-connect/token`, {
    method: "POST",
    headers: { "content-type": "application/x-www-form-urlencoded" },
    body: new URLSearchParams({ grant_type: "password", client_id: "admin-cli", username: "admin", password: "dev-only-not-a-secret" }),
  });
  expect(tok.ok, `keycloak admin token: ${tok.status}`).toBeTruthy();
  const auth = { authorization: `Bearer ${(await tok.json()).access_token}`, "content-type": "application/json" };
  const realm = await (await fetch(`${kc}/admin/realms/hourglass`, { headers: auth })).json();
  const days40 = 40 * 24 * 3600;
  Object.assign(realm, { accessTokenLifespan: days40, ssoSessionIdleTimeout: days40, ssoSessionMaxLifespan: days40 });
  const put = await fetch(`${kc}/admin/realms/hourglass`, { method: "PUT", headers: auth, body: JSON.stringify(realm) });
  expect(put.ok, `keycloak realm update: ${put.status}`).toBeTruthy();
}

const nav = (page: Page, name: string) =>
  page.getByRole("navigation", { name: "Main" }).getByRole("link", { name: new RegExp(`^${name}`) }).click();

interface LedgerRow {
  when: string;
  type: string;
  detail: string;
  amount: number;
  balance: number;
  mult?: number;
}

/** Rows of the Ledger table as shown on the current page, newest first. */
async function ledgerPageRows(page: Page): Promise<LedgerRow[]> {
  const rows = page.getByRole("table", { name: "Ledger" }).locator("tbody tr");
  const n = await rows.count();
  const out: LedgerRow[] = [];
  for (let i = 0; i < n; i++) {
    const c = await rows.nth(i).locator("td").allInnerTexts();
    if (c.length < 5) continue;
    const m = /(\d+(?:\.\d+)?)×/.exec(c[1]!);
    out.push({ when: c[0]!, type: c[1]!, detail: c[2]!, amount: num(c[3]!), balance: num(c[4]!), mult: m ? Number(m[1]) : undefined });
  }
  return out;
}

/**
 * Clicks a Ledger control and waits for the page it requests to be shown. `want` selects the request by its query
 * string; the answer's entries decide when the table has caught up (row count, then two animation frames for the commit).
 */
async function ledgerClick(page: Page, name: string, want: (q: URLSearchParams) => boolean): Promise<{ next_cursor: string | null }> {
  const answered = page.waitForResponse((r) => {
    const u = new URL(r.url());
    return u.pathname === "/api/v1/me/ledger" && want(u.searchParams);
  });
  await page.getByRole("button", { name, exact: true }).click();
  const body = (await (await answered).json()) as { entries: unknown[]; next_cursor: string | null };
  await expect(page.getByRole("table", { name: "Ledger" }).locator("tbody tr")).toHaveCount(Math.max(body.entries.length, 1));
  await page.evaluate(() => new Promise<void>((r) => requestAnimationFrame(() => requestAnimationFrame(() => r()))));
  return body;
}

/**
 * My usage > Ledger, oldest first. Switches to the Every poll view (single debits, as before the By day view existed)
 * and walks every page with Older. The view survives a month change, so it is set from By day each time: that makes the
 * walk start on the first page whatever the page showed before.
 */
async function readLedger(page: Page): Promise<LedgerRow[]> {
  const poll = page.getByRole("button", { name: "Every poll", exact: true });
  if ((await poll.getAttribute("aria-pressed")) === "true") {
    await ledgerClick(page, "By day", (q) => q.get("rollup") === "day" && !q.has("cursor"));
  }
  let body = await ledgerClick(page, "Every poll", (q) => !q.has("rollup") && !q.has("cursor"));
  const out: LedgerRow[] = await ledgerPageRows(page);
  for (let guard = 0; body.next_cursor !== null && guard < 1000; guard++) {
    const cursor = body.next_cursor;
    body = await ledgerClick(page, "Older", (q) => !q.has("rollup") && q.get("cursor") === cursor);
    out.push(...(await ledgerPageRows(page)));
  }
  // The table must be newest first: each row's balance is the next (older) row's balance plus its own
  // amount (within display rounding). Assert that for every pair, then return the rows oldest first.
  for (let i = 0; i + 1 < out.length; i++) {
    const a = out[i]!, b = out[i + 1]!;
    expect(
      Math.abs(a.balance - (b.balance + a.amount)),
      `ledger not newest first at row ${i + 1}: ${a.when} ${a.type} ${a.amount} -> ${a.balance}, then ${b.when} ${b.type} ${b.amount} -> ${b.balance}`,
    ).toBeLessThanOrEqual(0.002);
  }
  return out.reverse();
}
const debits = (l: LedgerRow[], mult?: number) =>
  l.filter((r) => r.type.startsWith("Debit") && (mult === undefined || r.mult === mult));

async function reloadHome(page: Page) {
  await page.goto("/usage");
  await expect(page.getByRole("heading", { name: "My usage" })).toBeVisible();
  await expect(page.getByRole("table", { name: "Ledger" })).toBeVisible();
}

/** Reloads My usage every 10 s until `check` returns a truthy value; waits for collector polls, not fixed sleeps. */
async function untilHome<T>(page: Page, what: string, check: () => Promise<T | false | undefined>, timeout = POLL_WAIT): Promise<T> {
  let got: T | false | undefined;
  await expect
    .poll(
      async () => {
        await reloadHome(page);
        got = await check();
        return !!got;
      },
      { message: `waiting for ${what}`, timeout, intervals: [10_000] },
    )
    .toBeTruthy();
  return got as T;
}

/** The big number in the "Tokens left" card of My usage. */
async function balance(page: Page): Promise<number> {
  const card = page.locator('section[aria-label="Tokens left"]');
  const t = await card.locator("div").nth(1).innerText();
  return num(t.replace("Overdrawn", ""));
}

const pill = async (page: Page) => (await page.locator("header").getByText(/^Lab \d+%/).innerText()).replace(/\s+/g, " ");

/** My usage after a reload; signs in again (the SSO session of Keycloak is still valid) when the clock moves made the session expire. */
async function openUsage(page: Page) {
  await page.goto("/usage");
  // The app redirects to the sign-in page after the first answer of the API, so wait for either page before deciding.
  const sso = page.getByRole("link", { name: "Sign in with SSO" });
  await expect(page.getByRole("heading", { name: "My usage" }).or(sso)).toBeVisible();
  if (await sso.count()) {
    await sso.click();
    await finishKeycloak(page, ALICE);
    await page.goto("/usage");
  }
  await expect(page.getByRole("heading", { name: "My usage" })).toBeVisible();
  await expect(page.getByRole("table", { name: "Ledger" })).toBeVisible();
}

/** Seconds of a Go duration string such as "720h0m0s", "-1h0m0s" or "90.5s", as the clock control reports its offset. */
function goDurationSeconds(d: string): number {
  const m = /^(-)?(?:(\d+)h)?(?:(\d+)m)?(?:([\d.]+)s)?$/.exec(d);
  if (!m) throw new Error(`not a Go duration: ${d}`);
  const s = Number(m[2] ?? 0) * 3600 + Number(m[3] ?? 0) * 60 + Number(m[4] ?? 0);
  return m[1] ? -s : s;
}

/** A grant through the Users page, the way A8 makes one. */
async function grantViaUi(admin: Page, who: string, amount: number, reason: string) {
  await admin.getByRole("button", { name: new RegExp(`^Grant to ${who}`) }).click();
  const panel = admin.getByRole("complementary", { name: "Grant tokens" });
  await panel.getByLabel("Amount").fill(String(amount));
  await panel.getByLabel("Reason (required)").fill(reason);
  await panel.getByRole("button", { name: "Grant tokens", exact: true }).click();
  await expect(panel).toHaveCount(0); // the panel closes when the grant is stored
}

/** What the Ledger of one month says about the debits of one setup, from rows read oldest first. */
function debitFacts(rows: LedgerRow[], setup: string) {
  const d = rows.filter((r) => r.type.startsWith("Debit") && r.detail.startsWith(setup));
  const polls = (r: LedgerRow) => Number(/(\d+) polls/.exec(r.detail)?.[1] ?? 1);
  return {
    rows: d.length,
    polls: d.reduce((n, r) => n + polls(r), 0),
    amount: d.reduce((n, r) => n + r.amount, 0),
    rolledUp: d.filter((r) => polls(r) > 1),
    closing: rows[rows.length - 1]!.balance, // the newest row's balance is the period's balance
  };
}

// ---------------------------------------------------------------- the test

test("acceptance path: sign in, approve, acquire, meter, pressure, hold limit, release, rollover", async ({ browser }) => {
  let alice: Page | undefined;
  let admin: Page | undefined;
  let aliceCtx: BrowserContext | undefined;
  let adminCtx: BrowserContext | undefined;
  const origins = new Set<string>();
  const t0 = Date.now();

  aliceCtx = await browser.newContext({ baseURL: BASE });
  adminCtx = await browser.newContext({ baseURL: BASE });
  await aliceCtx.tracing.start({ screenshots: true, snapshots: true });
  await adminCtx.tracing.start({ screenshots: true, snapshots: true });
  alice = await aliceCtx.newPage();
  admin = await adminCtx.newPage();
  alice.on("request", (r) => origins.add(new URL(r.url()).origin));
  const A = () => alice;
  const D = () => admin;

  // Admin first run (not a numbered step of the checklist, but the spec's first-run checklist): through Settings.
  await step("A0", "local admin signs in, changes the password, configures Settings", D, async () => {
    await adminSignIn(admin!);
    await expect(admin!).toHaveURL(/\/setups$/);
    await expect(admin!.getByRole("navigation", { name: "Main" }).getByRole("link", { name: "Setups" })).toHaveAttribute("aria-current", "page");
    asserted("admin form sign-in, forced password change completed, navigation shown, admin lands on Setups (/setups)");
    await nav(admin!, "Settings");
    await expect(admin!.getByRole("heading", { name: "Settings" })).toBeVisible();
    const p = admin!;
    // The display label keys are not on the page any more (UI-23); the page sends the stored value back unchanged.
    await expect(p.getByLabel("Display label keys")).toHaveCount(0);
    await expect(p.getByText(/display label keys/i)).toHaveCount(0);
    const storedKeys = (await (await p.request.get("/api/v1/admin/settings")).json()).settings.display_label_keys;
    expect(Array.isArray(storedKeys), `display_label_keys is still returned: ${JSON.stringify(storedKeys)}`).toBeTruthy();
    await p.getByLabel("Poll interval").fill("1m");
    const enforce = p.getByRole("checkbox", { name: "Block acquiring at zero tokens" });
    if (!(await enforce.isChecked())) await enforce.check();
    // Bands: base 1x below 5% pressure, 2x from 5%. The simulator's baseline (about 1%) is in the first band and
    // 100% CPU, even averaged with up to 14 baseline polls in the 15-minute window (at least 1/15 = 6.7%), is in the second.
    await p.getByLabel("Base multiplier", { exact: true }).fill("1");
    await p.getByLabel("From pressure 1 (0 to 1)", { exact: true }).fill("0.05");
    await p.getByLabel("Multiplier 1", { exact: true }).fill("2");
    for (const i of [3, 2]) {
      const rm = p.getByRole("button", { name: `Remove band ${i}` });
      if (await rm.count()) await rm.click();
    }
    await p.getByRole("button", { name: "Save changes" }).click();
    await expect(p.getByText("Settings saved. They apply from the next poll.")).toBeVisible();
    await p.reload();
    await expect(p.getByLabel("Poll interval")).toHaveValue("1m");
    await expect(p.getByLabel("From pressure 1 (0 to 1)", { exact: true })).toHaveValue("0.05");
    await expect(p.getByRole("checkbox", { name: "Block acquiring at zero tokens" })).toBeChecked();
    expect((await (await p.request.get("/api/v1/admin/settings")).json()).settings.display_label_keys, "display_label_keys after the save").toEqual(storedKeys);
    asserted("poll 1m, enforcement ON, bands 1x / 2x from 0.05 saved and reloaded");
    asserted("Settings has no Display label keys control or text; the save sent the stored display_label_keys back unchanged");
    observe("display_label_keys", storedKeys);
    observe("bands", "base 1, from 0.05 -> 2");
    await stretchKeycloakTokenLifetime();
    observe("keycloak", "realm token and SSO session lifetimes set to 40 days (see A8)");
  });

  // ---- 1
  await step("A1", "new user signs in and sees the not-authorized page", A, async () => {
    const p = alice!;
    await signInSSO(p, ALICE);
    await expect(p.getByRole("heading", { level: 1 })).toHaveText("You are not authorized to use Hourglass. Reach out to your admin.");
    await expect(p.getByText("Signed in as alice@example.com")).toBeVisible();
    await expect(p.getByRole("navigation")).toHaveCount(0);
    await expect(p.locator("header")).toHaveCount(0);
    const text = await p.locator("body").innerText();
    expect(text).not.toMatch(/lab-0\d|My usage|Setups|tokens/i);
    const res = await p.request.get("/api/v1/setups");
    expect(res.status()).toBe(403);
    expect((await res.json()).error.code).toBe("no_role");
    asserted("exact sentence; signed-in email; no navigation or header; no setup names or balances in the page text");
    asserted("GET /api/v1/setups from this session: 403 no_role");
    observe("url", p.url());
  });

  // ---- 2
  await step("A2", "the local admin approves the user", D, async () => {
    const p = admin!;
    await nav(p, "Users");
    const item = p.getByRole("listitem").filter({ hasText: "alice@example.com" });
    await expect(item).toBeVisible({ timeout: 90_000 });
    asserted("alice appears under Pending access requests with her email alice@example.com");
    await p.reload(); // the nav's pending count refreshes every 60 s; a reload shows it now
    await expect(p.getByRole("link", { name: /Users · \d+ pending/ })).toBeVisible();
    await item.getByRole("group").getByLabel("Developer").check();
    await item.getByRole("button", { name: /^Approve/ }).click();
    await expect(p.getByRole("listitem").filter({ hasText: "alice@example.com" })).toHaveCount(0);
    const q = alice!;
    await q.goto("/");
    await expect(q).toHaveURL(/\/usage$/);
    await expect(q.getByRole("heading", { name: "My usage" })).toBeVisible();
    await expect(q.locator('section[aria-label="Tokens left"]')).toContainText("300");
    await expect(q.locator("header")).toContainText("300 tokens");
    asserted("after approval alice lands on My usage; Tokens left card and top bar show 300");
    observe("tokens_left", await balance(q));
  });

  // ---- 2g: UI-10
  await step("A2g", "the top bar greets an SSO user and the local admin by name", A, async () => {
    const q = alice!;
    await q.goto("/usage");
    await expect(q.locator("header")).toContainText("Hello, Alice Example");
    await expect(admin!.locator("header")).toContainText("Hello, admin");
    asserted("the top bar of the approved SSO user shows \"Hello, Alice Example\" (name claim) and the local admin's shows \"Hello, admin\" (no name, so the username)");
    observe("alice_greeting", (await q.locator("header").innerText()).replace(/\s+/g, " "));
  });

  // ---- 2f: UI-21, SET-8
  await step("A2f", "a developer filters the setups through the Label selector box's suggestions", A, async () => {
    const p = alice!;
    await nav(p, "Setups");
    await expect(p.getByRole("heading", { name: "Setups" })).toBeVisible();
    const rows = p.getByRole("table", { name: "All setups" }).locator("tbody tr");
    await expect(rows).toHaveCount(6);
    await expect(p.getByText("Available labels")).toHaveCount(0);
    await expect(p.getByRole("button", { name: /^Filter by / })).toHaveCount(0);
    asserted("no Available labels block and no label chip");
    const box = p.getByRole("combobox", { name: "Label selector" });
    await expect(box).toHaveAttribute("placeholder", /^Type or pick a label, e\.g\. size=\w+$/);
    const list = p.getByRole("listbox", { name: "Label suggestions" });
    const answered = (sent: string) =>
      p.waitForResponse((r) => {
        const u = new URL(r.url());
        return u.pathname === "/api/v1/setups" && (u.searchParams.get("selector") ?? "") === sent;
      });
    // Discovery: a click in the empty box lists the keys with a sample of their values.
    await box.click();
    await expect(list.getByRole("group", { name: "Label keys" }).getByRole("option", { name: "size, values: extralarge, large, medium", exact: true })).toBeVisible();
    await box.press("Escape");
    await expect(list).toHaveCount(0);
    await expect(box).toHaveValue("");
    asserted("a click in the empty box opens Label keys with size and its values; Escape closes the list and the box stays empty");
    // Type part of the key, pick it, then pick a value: the pick applies the filter.
    await box.pressSequentially("si");
    await list.getByRole("option", { name: /^size, values: / }).click();
    await expect(box).toHaveValue("size=");
    await expect(box).toBeFocused();
    const values = list.getByRole("group", { name: "Values of size" });
    await expect(values.getByRole("option")).toHaveText(["extralarge", "large", "medium"]);
    let got = answered("size=large");
    await values.getByRole("option", { name: "large", exact: true }).click();
    expect((await got).ok()).toBeTruthy();
    await expect(box).toHaveValue("size=large");
    await expect(rows).toHaveCount(2);
    await expect(rows.nth(0)).toContainText("lab-03");
    await expect(rows.nth(1)).toContainText("lab-04");
    asserted("typing si lists the key size; picking it gives size= and the list Values of size; picking large asks the API with size=large and lists only lab-03 and lab-04");
    // The caret in the value: a pick replaces the whole value token.
    await box.click();
    await box.press("Home");
    for (let i = 0; i < "size=".length; i++) await box.press("ArrowRight");
    await expect(list.getByRole("group", { name: "Values of size" })).toBeVisible();
    got = answered("size=medium");
    await list.getByRole("option", { name: "medium", exact: true }).click();
    expect((await got).ok()).toBeTruthy();
    await expect(box).toHaveValue("size=medium");
    await expect(rows).toHaveCount(2);
    await expect(rows.nth(0)).toContainText("lab-01");
    await expect(rows.nth(1)).toContainText("lab-02");
    asserted("with the caret just after size= a pick of medium replaces the value: size=medium, lab-01 and lab-02 only");
    // Clearing the box and pressing Enter submits the empty selector, as before.
    got = answered("");
    await box.fill("");
    await box.press("Enter");
    expect((await got).ok()).toBeTruthy();
    await expect(box).toHaveValue("");
    await expect(rows).toHaveCount(6);
    await expect(p.getByRole("button", { name: "Clear filters" })).toHaveCount(0);
    asserted("an empty box and Enter: no selector is sent and all six setups are listed; no filter is shown in force");
    observe("placeholder", await box.getAttribute("placeholder"));
  });

  // ---- 2p: PRE-1
  await step("A2p", "a pre-approved user signs in for the first time and lands on My usage with a balance", D, async () => {
    const a = admin!;
    await a.goto("/admin/users");
    const list = a.getByRole("table", { name: "Pre-approved users" });
    await expect(list).toBeVisible();
    await a.getByLabel("Emails to pre-approve").fill(DAVE.email);
    await a.getByRole("button", { name: "Add", exact: true }).click();
    const row = list.getByRole("row", { name: new RegExp(DAVE.email.replace(".", "\\.")) });
    await expect(row).toContainText("Developer");
    await expect(row).toContainText("Added here");
    await expect(row).toContainText("Not yet");
    asserted("the admin adds dave@example.com on Users > Pre-approved users: the row shows Developer, Added here, Not yet");
    // Dave has never signed in: no account, no pending request.
    await expect(a.getByRole("listitem").filter({ hasText: DAVE.email })).toHaveCount(0);
    const ctx = await browser.newContext({ baseURL: BASE });
    try {
      const d = await ctx.newPage();
      await signInSSO(d, DAVE);
      await expect(d).toHaveURL(/\/usage$/);
      await expect(d.getByRole("heading", { name: "My usage" })).toBeVisible();
      await expect(d.locator('section[aria-label="Tokens left"]')).toContainText("300");
      await expect(d.locator("header")).toContainText("300 tokens");
      await expect(d.locator("header")).toContainText("Hello, Dave Example");
      expect(await d.locator("body").innerText()).not.toContain("You are not authorized");
      await expect(d.getByRole("navigation", { name: "Main" })).toBeVisible();
      asserted("first sign-in: dave lands on My usage (/usage) with 300 tokens and his role's navigation, and the not-authorized page is never shown");
      observe("dave_balance", await balance(d));
      await a.reload();
      const used = a.getByRole("table", { name: "Pre-approved users" }).getByRole("row", { name: new RegExp(DAVE.email.replace(".", "\\.")) });
      await expect(used).not.toContainText("Not yet");
      await expect(a.getByRole("listitem").filter({ hasText: DAVE.email })).toHaveCount(0);
      asserted("afterwards the list shows the entry as used (no longer Not yet) and dave is not in the pending requests");
    } finally {
      await ctx.close();
    }
  });

  // ---- 3
  await step("A3", "acquire a size=large setup", A, async () => {
    const p = alice!;
    await nav(p, "Setups");
    await expect(p.getByRole("heading", { name: "Setups" })).toBeVisible();
    const row = p.getByRole("table", { name: "All setups" }).getByRole("row", { name: new RegExp(SETUP_A) });
    // Labels are in the details panel only (UI-18): open it from the cost cell and read size there.
    await expect(row.locator("td")).toHaveCount(5);
    await row.getByRole("button", { name: new RegExp(`Price details for ${SETUP_A}$`) }).click();
    const panel = p.getByRole("dialog", { name: `Details: ${SETUP_A}` });
    await expect(panel.getByRole("heading", { level: 3, name: "Labels", exact: true })).toBeVisible();
    await expect(panel.locator('xpath=.//dt[normalize-space(.)="size"]/following-sibling::dd[1]')).toHaveText("large");
    await panel.getByRole("button", { name: "Close", exact: true }).last().click(); // the x is also named Close; the footer button is last
    await expect(panel).toHaveCount(0);
    asserted(`the ${SETUP_A} row has five cells and no label; its details panel lists size large`);
    await p.getByRole("button", { name: `Acquire ${SETUP_A}` }).click();
    const dlg = p.getByRole("dialog");
    await expect(dlg).toContainText(new RegExp(`Acquire ${SETUP_A}\\?`));
    await expect(dlg).not.toContainText("Weight"); // D105
    await expect(dlg).toContainText(/Cost now [\d.,]+ tokens \/ h, up to [\d.,]+ tokens \/ h at the highest multiplier \([\d.,]+×\)\./);
    observe("acquire_dialog", (await dlg.innerText()).replace(/\s+/g, " "));
    asserted("acquire dialog shows a cost per hour and no weight");
    await dlg.getByRole("button", { name: "Acquire", exact: true }).click();
    await expect(p.getByText(`Acquired ${SETUP_A}.`)).toBeVisible();
    await expect(row).toContainText("Acquired · deploying");
    await expect(row).toContainText("You");
    await expect(row).not.toContainText("Deployed");
    await reloadHome(p);
    await expect(p.getByText("Current holds · 1 of 2 allowed")).toBeVisible();
    await expect(p.locator('section[aria-label="Burning now"]')).toContainText("Nothing is metering");
    // Held by alice, from the admin's view.
    await admin!.goto("/admin/users");
    await expect(admin!.getByRole("table", { name: "Users", exact: true }).getByRole("row", { name: /alice@example\.com/ })).toContainText(SETUP_A);
    asserted(`${SETUP_A} is held by "You" (alice; admin Users page lists it under Holding), state Acquired · deploying, nothing metering`);
  });

  // ---- names (AUTH-9, D100): a person is shown by name, with the fallback, wherever a person is named
  await step("A3n", "Held by and Users show a person by name; an account with no name shows its fallback", D, async () => {
    const a = admin!;
    const heldCell = (pg: Page) => pg.getByRole("table", { name: "All setups" }).getByRole("row", { name: new RegExp(SETUP_A) });
    // The admin looks at Setups: alice holds lab-03, so the Held by cell names her (the admin is not the holder, so no "You").
    await nav(a, "Setups");
    await expect(a.getByRole("heading", { name: "Setups" })).toBeVisible();
    await expect(heldCell(a)).toContainText("Alice Example");
    await expect(heldCell(a)).not.toContainText("alice@example.com");
    await expect(heldCell(a)).not.toContainText("You");
    asserted("admin, Setups: the Held by cell of lab-03 reads \"Alice Example\" (the name from the sign-in), not her email and not \"You\"");
    // A second developer (dave signed in at A2p) sees the same name.
    const ctx = await browser.newContext({ baseURL: BASE });
    try {
      const d = await ctx.newPage();
      await signInSSO(d, DAVE);
      await expect(d).toHaveURL(/\/usage$/);
      await nav(d, "Setups");
      await expect(heldCell(d)).toContainText("Alice Example");
      expect(await d.locator("body").innerText()).not.toContain("alice@example.com");
      asserted("dave, Setups: lab-03 is held by \"Alice Example\" and alice's email appears nowhere on the page");
      await d.getByRole("button", { name: new RegExp(`Price details for ${SETUP_A}$`) }).click();
      const panel = d.getByRole("dialog", { name: `Details: ${SETUP_A}` });
      await expect(panel.locator('xpath=.//dt[normalize-space(.)="Held by"]/following-sibling::dd[1]')).toContainText("Alice Example");
      expect(await panel.innerText()).not.toContain("alice@example.com");
      asserted("dave, Details panel Holder section: Held by reads \"Alice Example\", no email");
    } finally {
      await ctx.close();
    }
    // Users: by name with the email as the admin-only second line; the local account has no name, so its fallback (the username).
    await a.goto("/admin/users");
    const users = a.getByRole("table", { name: "Users", exact: true });
    await expect(users).toBeVisible();
    const alice = users.getByRole("row", { name: /alice@example\.com/ });
    await expect(alice).toContainText("Alice Example");
    const local = users.getByRole("row", { name: /Built-in local account/ });
    await expect(local).toHaveCount(1);
    const localText = (await local.innerText()).replace(/\s+/g, " ").trim();
    expect(localText).toMatch(/^admin\b/);
    expect(localText).toContain("(you)");
    asserted("admin, Users: alice's row leads with \"Alice Example\" and keeps her email; the local account (no name) shows its username \"admin\" and \"(you)\", not a blank");
    observe("local_admin_row", localText);
  });

  // ---- the details dialog (D101, UX-REVIEW A2): x, backdrop, Escape, focus, layout, scroll lock, form dialogs
  await step("A3m", "the Details dialog closes by x, backdrop click and Escape, returns focus, keeps header and footer in view, locks the page scroll", A, async () => {
    const p = alice!;
    await p.setViewportSize({ width: 1280, height: 720 });
    try {
      await nav(p, "Setups");
      await expect(p.getByRole("heading", { name: "Setups" })).toBeVisible();
      const opener = p.getByRole("button", { name: new RegExp(`Price details for ${SETUP_A}$`) });
      const dlg = p.getByRole("dialog", { name: `Details: ${SETUP_A}` });
      const closes = dlg.getByRole("button", { name: "Close", exact: true });
      const open = async () => {
        await opener.click();
        await expect(dlg).toBeVisible();
        await expect(dlg.getByRole("heading", { level: 3, name: "Price", exact: true })).toBeFocused();
      };
      const closed = async (how: string) => {
        await expect(dlg).toHaveCount(0);
        await expect(opener, `focus returns to the cost after ${how}`).toBeFocused();
      };
      const inView = async (loc: Locator, what: string) => {
        const b = (await loc.boundingBox())!;
        const vp = p.viewportSize()!;
        expect(b, `${what} has a box`).toBeTruthy();
        expect(b.x, `${what} left`).toBeGreaterThanOrEqual(0);
        expect(b.y, `${what} top`).toBeGreaterThanOrEqual(0);
        expect(b.x + b.width, `${what} right`).toBeLessThanOrEqual(vp.width + 0.5);
        expect(b.y + b.height, `${what} bottom`).toBeLessThanOrEqual(vp.height + 0.5);
        return b;
      };
      const html = () => p.evaluate(() => ({ overflow: getComputedStyle(document.documentElement).overflow, top: document.scrollingElement!.scrollTop, left: document.scrollingElement!.scrollLeft }));

      // x, backdrop, Escape, each from a fresh open.
      await open();
      await expect(closes).toHaveCount(2);
      await closes.first().click();
      await closed("the x");
      await open();
      await p.mouse.click(5, 5);
      await closed("a click on the backdrop");
      await open();
      await p.keyboard.press("Escape");
      await closed("Escape");
      asserted("Details closes by the x, by a click on the backdrop and by Escape; each time focus is back on the cost that opened it; two buttons are named Close (the x and the footer one)");

      // The keyboard loop includes the x: Tab from the footer Close wraps to the x, Shift+Tab from the x wraps back.
      await open();
      await closes.last().focus();
      await p.keyboard.press("Tab");
      await expect(closes.first()).toBeFocused();
      await p.keyboard.press("Shift+Tab");
      await expect(closes.last()).toBeFocused();
      await p.keyboard.press("Escape");
      await closed("the Tab loop");
      asserted("real focus: the x is in the Tab loop (Tab from the footer Close reaches it, Shift+Tab from it returns)");

      // A press that starts or ends inside the dialog never closes it (a text drag-select released on the backdrop, or the reverse).
      await open();
      const title = await dlg.getByRole("heading", { level: 2 }).boundingBox();
      await p.mouse.move(title!.x + 4, title!.y + title!.height / 2);
      await p.mouse.down();
      await p.mouse.move(5, 5, { steps: 6 });
      await p.mouse.up();
      await expect(dlg).toBeVisible();
      await p.mouse.move(5, 5);
      await p.mouse.down();
      await p.mouse.move(title!.x + 4, title!.y + title!.height / 2, { steps: 6 });
      await p.mouse.up();
      await expect(dlg).toBeVisible();
      asserted("a drag that starts inside the dialog and ends on the backdrop, and one that starts on the backdrop and ends inside, leave the dialog open");

      // Layout at 1280 x 720 with the dialog open: header, x and footer Close are in view; the page is locked.
      const locked = await html();
      expect(locked.overflow, "page scroll is locked while the dialog is open").toBe("hidden");
      await inView(closes.first(), "x at 1280x720");
      await inView(closes.last(), "footer Close at 1280x720");
      await inView(dlg, "dialog at 1280x720");
      await p.mouse.move(5, 5);
      await p.mouse.wheel(0, 600);
      expect((await html()).top, "the wheel over the backdrop does not scroll the page").toBe(locked.top);
      await p.keyboard.press("Escape");
      await closed("the layout checks");
      const after = await html();
      expect(after.overflow, "overflow restored after closing").not.toBe("hidden");
      expect(after.top).toBe(locked.top);
      expect(after.left).toBe(locked.left);
      asserted("at 1280x720: title, x and footer Close are inside the viewport; html overflow is hidden while open (and restored, scroll position unchanged, after); the wheel over the backdrop does not scroll the page");
      await shot(p, "A3m-closed");

      // Narrow phone: the dialog fits the width, no sideways page scroll.
      await p.setViewportSize({ width: 390, height: 844 });
      await open();
      const narrow = await inView(dlg, "dialog at 390x844");
      expect(narrow.width, "dialog width at 390 (viewport less the 16px padding each side)").toBeGreaterThan(340);
      expect(narrow.width).toBeLessThanOrEqual(358.5);
      await inView(closes.first(), "x at 390x844");
      await inView(closes.last(), "footer Close at 390x844");
      expect(await p.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth), "no sideways page scroll").toBeTruthy();
      await shot(p, "A3m-390");
      await p.keyboard.press("Escape");
      await closed("390 wide");
      asserted(`at 390x844: the dialog is ${Math.round(narrow.width)} px wide, x and footer Close are in view, no sideways scroll of the page`);

      // A short window: only the body scrolls, header and footer stay in view, and the wheel scrolls the body, not the page.
      await p.setViewportSize({ width: 1280, height: 360 });
      await open();
      const body = dlg.locator(":scope > div").nth(1);
      const m = await body.evaluate((e) => ({ sh: e.scrollHeight, ch: e.clientHeight, oy: getComputedStyle(e).overflowY }));
      expect(m.oy).toBe("auto");
      expect(m.sh, "the body is taller than the room it has, so it scrolls").toBeGreaterThan(m.ch);
      await inView(dlg, "dialog at 1280x360");
      await inView(closes.first(), "x at 1280x360");
      await inView(closes.last(), "footer Close at 1280x360");
      const pageTop = (await html()).top;
      const bb = (await body.boundingBox())!;
      await p.mouse.move(bb.x + bb.width / 2, bb.y + bb.height / 2);
      await p.mouse.wheel(0, 300);
      await expect.poll(() => body.evaluate((e) => e.scrollTop)).toBeGreaterThan(0);
      expect((await html()).top).toBe(pageTop);
      await inView(closes.last(), "footer Close after scrolling the body");
      await p.keyboard.press("PageDown");
      await expect(dlg).toBeVisible();
      await p.mouse.click(5, 5);
      await closed("a backdrop click with the body scrolled");
      asserted(`at 1280x360 (body ${m.sh} px in ${m.ch} px): the dialog fits the window, the wheel scrolls only the body, and the x and footer Close stay in view with the body scrolled; the user need not scroll to close`);
    } finally {
      await p.setViewportSize({ width: 1280, height: 720 });
    }
  });

  // ---- 4
  await step("A4", "pool created in the simulator, metering starts at weight 2", A, async () => {
    const p = alice!;
    const res = await fetch(`${SIM}/pools`, { method: "POST", body: JSON.stringify({ name: POOL_A }) });
    expect(res.status).toBe(201);
      await untilHome(p, `${SETUP_A} deployed`, async () => {
      const row = p.getByRole("table", { name: "Current holds" }).getByRole("row", { name: new RegExp(SETUP_A) });
      return (await row.getByText("Deployed", { exact: true }).count()) > 0;
    });
    const row = p.getByRole("table", { name: "Current holds" }).getByRole("row", { name: new RegExp(SETUP_A) });
    await expect(row).toContainText("Deployed");
    const cells = await row.locator("td").allInnerTexts();
    // D104: the holds table has no Labels and no Weight column; the weight is read from the API.
    expect(await p.getByRole("table", { name: "Current holds" }).locator("thead th").allInnerTexts()).toEqual(["Setup", "State", "Cost now", "Held for", "Actions"]);
    const held = ((await (await p.request.get("/api/v1/me/holds")).json()).holds as { setup_name: string; weight: number }[]).find((h) => h.setup_name === SETUP_A)!;
    expect(held.weight).toBe(2);
    asserted("hold row shows Deployed, with no Labels or Weight column; the API gives the hold weight 2");
    observe("hold_row", cells.join(" | "));

    // The balance must fall: first debit comes one poll after metering started (D19).
    const l = await untilHome(p, "two 1x debits", async () => {
      const lg = await readLedger(p);
      return debits(lg, 1).length >= 2 ? lg : false;
    });
    const burning = await p.locator('section[aria-label="Burning now"]').innerText();
    expect(burning.replace(/\s+/g, " ")).toMatch(new RegExp(`${SETUP_A} · weight 2 × 1×`));
    observe("burning_now", burning.replace(/\s+/g, " "));
    const d = debits(l, 1);
    const expected = (2 * 1 * 60) / 3600; // weight x multiplier x one 60 s poll, in tokens
    for (const x of d.slice(0, 2)) {
      expect(Math.abs(x.amount)).toBeGreaterThan(expected * 0.75);
      expect(Math.abs(x.amount)).toBeLessThan(expected * 1.25);
    }
    const bal = await balance(p);
    const sum = d.reduce((s, x) => s + x.amount, 0);
    expect(Math.abs(bal - (300 + sum))).toBeLessThan(0.05 + 0.002 * (d.length + 1)); // Tokens left is shown to one decimal (D104)
    await expect(p.locator("header")).toContainText(/Lab \d+% · 1×/);
    asserted(`weight 2 x multiplier 1x x one poll = ${expected.toFixed(4)} tokens; each of the first two debits within 25 percent`);
    asserted("Tokens left, shown to one decimal, = 300 + sum of the debits listed in the ledger (within rounding)");
    asserted("Burning now shows lab-03 · weight 2 × 1×; top bar pill shows 1×");
    observe("debits_1x", d.map((x) => x.amount));
    observe("expected_per_poll", expected);
    observe("balance", bal);
    observe("pill", await pill(p));
  });

  // ---- 5
  await step("A5", "pressure driven across a band, the debit rate changes", A, async () => {
    const p = alice!;
    await reloadHome(p);
    const before = await pill(p);
    const beforePct = num(/Lab (\d+)%/.exec(before)![1]!) / 100;
    expect(beforePct).toBeLessThan(0.05);
    await simPut("/pressure", { cpu: 1.0 });
    // Smoothed pressure is the mean of the polls in the last 15 minutes (D-smoothing): after one poll at ~1.0 and
    // at most 14 baseline polls it is at least 1/15. Wait for the pill to show the new multiplier.
    const pillAfter = await untilHome(p, "top bar multiplier 2x", async () => {
      const t = await pill(p);
      return t.includes("2×") ? t : false;
    }, 6 * 60_000);
    const afterPct = num(/Lab (\d+)%/.exec(pillAfter)![1]!) / 100;
    expect(afterPct).toBeGreaterThanOrEqual(0.05);
    asserted(`top bar pill moved from "${before}" to "${pillAfter}"; smoothed pressure is on the right side of the 5 percent threshold`);
    observe("pill_before", before);
    observe("pill_after", pillAfter);
    const l = await untilHome(p, "two 2x debits", async () => {
      const lg = await readLedger(p);
      return debits(lg, 2).length >= 2 ? lg : false;
    });
    const d1 = debits(l, 1).slice(-2).map((x) => Math.abs(x.amount));
    const d2 = debits(l, 2).slice(0, 2).map((x) => Math.abs(x.amount));
    const mean = (a: number[]) => a.reduce((s, x) => s + x, 0) / a.length;
    const ratio = mean(d2) / mean(d1);
    expect(ratio).toBeGreaterThan(1.75);
    expect(ratio).toBeLessThan(2.25);
    asserted("two consecutive debits at 2x are twice the two last debits at 1x (ratio 1.75 to 2.25, absorbing rounding to 0.001 and poll jitter)");
    await expect(p.locator('section[aria-label="Burning now"]')).toContainText("weight 2 × 2×");
    observe("debits_1x_last2", d1);
    observe("debits_2x_first2", d2);
    observe("ratio", Number(ratio.toFixed(3)));
  });

  // ---- 6
  await step("A6", "a third acquire is refused by the hold limit", A, async () => {
    const p = alice!;
    await nav(p, "Setups");
    await p.getByRole("button", { name: `Acquire ${SETUP_B}` }).click();
    await p.getByRole("dialog").getByRole("button", { name: "Acquire", exact: true }).click();
    await expect(p.getByText(`Acquired ${SETUP_B}.`)).toBeVisible();
    await p.reload();
    // Through the UI: with two holds the hold-limit message is shown and the Acquire control of a third
    // setup is visible but disabled, so the browser cannot even attempt the third acquire.
    await expect(p.getByText("You already hold 2 of 2 allowed setups.")).toBeVisible();
    const third = p.getByRole("button", { name: `Acquire ${SETUP_FREE}` });
    await expect(third).toBeVisible();
    await expect(third).toBeDisabled();
    asserted("Setups page says \"You already hold 2 of 2 allowed setups.\" and the Acquire control of a third setup is disabled");
    // The direct API call below is the proof that the server refuses too: the disabled control
    // means the UI never lets that click through, so this is the only way to observe the 409 itself.
    const sess = await (await p.request.get("/api/v1/session")).json();
    const list = await (await p.request.get("/api/v1/setups")).json();
    const free = list.setups.find((s: { name: string }) => s.name === SETUP_FREE);
    const res = await p.request.post(`/api/v1/setups/${free.id}/acquire`, { headers: { "X-CSRF-Token": sess.csrf_token } });
    const body = await res.json();
    observe("api_status", res.status());
    observe("api_error", body.error);
    expect(res.status()).toBeGreaterThanOrEqual(400);
    expect(body.error.code).toBe("hold_limit");
    expect(body.error.message).toBe("You already hold the maximum of 2 setups.");
    asserted("POST acquire on a free setup: refused with code hold_limit and the hold-limit message");
  });

  // ---- 7
  await step("A7", "release of a deployed setup is pending until the pool is destroyed, then completes", A, async () => {
    const p = alice!;
    await reloadHome(p);
    const holds = p.getByRole("table", { name: "Current holds" });
    const row = holds.getByRole("row", { name: new RegExp(SETUP_A) });
    await row.getByRole("button", { name: "Release" }).click();
    // D43: the release of a deployed setup is not refused any more; it is accepted (202) and stays pending.
    await expect(p.getByText(`Release requested for ${SETUP_A}.`)).toBeVisible();
    await expect(p.getByText("This setup is still deployed")).toHaveCount(0);
    await expect(row.getByText("Releasing")).toBeVisible();
    await expect(row.getByRole("button", { name: "Release" })).toHaveCount(0);
    await p.reload();
    await expect(holds.getByRole("row", { name: new RegExp(SETUP_A) }).getByText("Releasing")).toBeVisible();
    asserted("Release on a deployed setup is accepted: \"Release requested for lab-03.\", the row shows Releasing, the Release button is gone and the hold stays after a reload");
    const del = await fetch(`${SIM}/pools/${POOL_A}`, { method: "DELETE" });
    expect(del.status).toBe(204);
    await untilHome(p, `${SETUP_A} released by the poll`, async () => {
      // The holds load apart from the ledger: count rows only once the section has rendered.
      await expect(p.getByText(/Current holds · \d+ of 2 allowed/)).toBeVisible();
      return (await holds.getByRole("row", { name: new RegExp(SETUP_A) }).count()) === 0;
    });
    await expect(p.getByText("Current holds · 1 of 2 allowed")).toBeVisible();
    await nav(p, "Setups");
    const setupRow = p.getByRole("table", { name: "All setups" }).getByRole("row", { name: new RegExp(SETUP_A) });
    await expect(setupRow).toContainText("Free");
    asserted(`after the pool is destroyed and one poll the hold is released without a second click; ${SETUP_A} is Free on Setups; holds 1 of 2`);
  });

  // ---- 7g: set-up for A8p
  await step("A7g", "the admin tops up the user with 23 small grants so the old month's ledger fills more than one page", D, async () => {
    const a = admin!;
    await a.goto("/admin/users");
    for (let i = 1; i <= 23; i++) await grantViaUi(a, "Alice", 1, `e2e paging ${i}`);
    asserted("23 grants of 1 token through Users > Grant (each closes the panel, so each was stored); the ledger of the month now has more than 20 rows");
  });

  // ---- 8
  await step("A8", "month rollover with a negative balance, the debt carries", A, async () => {
    const p = alice!;
    const a = admin!;
    await reloadHome(p);
    const bal0 = await balance(p);
    observe("balance_before_grant", bal0);
    // Negative grant through the Users page: leave the balance at about -100.
    const amount = -(Math.round(bal0) + 100);
    await a.goto("/admin/users");
    await a.getByRole("button", { name: /^Grant to Alice/ }).click();
    const panel = a.getByRole("complementary", { name: "Grant tokens" });
    await panel.getByLabel("Amount").fill(String(amount));
    await panel.getByLabel("Reason (required)").fill("e2e: make the balance negative");
    await panel.getByRole("button", { name: "Grant tokens", exact: true }).click();
    await expect(a.getByText(/^Granted/)).toBeVisible();
    await reloadHome(p);
    await expect(p.locator('section[aria-label="Tokens left"]')).toContainText("Overdrawn");
    const debt = await balance(p);
    expect(debt).toBeLessThan(-90);
    expect(debt).toBeGreaterThan(-110);
    asserted(`admin grant of ${amount} with a reason leaves alice overdrawn (balance ${debt})`);
    observe("balance_overdrawn", debt);
    // The local account is the first row of Users although alice is now overdrawn (overdrawn users come next).
    await a.goto("/admin/users");
    const usersTable = a.getByRole("table", { name: "Users", exact: true });
    await expect(usersTable).toBeVisible();
    const dataRows = usersTable.getByRole("row").filter({ hasNot: a.getByRole("columnheader") });
    await expect(dataRows.first()).toContainText("Built-in local account");
    const texts = (await dataRows.allInnerTexts()).map((t) => t.replace(/\s+/g, " "));
    expect(texts.findIndex((t) => t.includes("alice@example.com")), "alice is not first").toBeGreaterThan(0);
    const api = (await (await a.request.get("/api/v1/admin/users")).json()) as { users: { is_local_admin: boolean; email: string; overdrawn: boolean }[] };
    expect(api.users[0]!.is_local_admin, "the API lists the local account first").toBeTruthy();
    expect(api.users.find((u) => u.email === "alice@example.com")!.overdrawn, "alice is overdrawn, so the order is not just by name").toBeTruthy();
    asserted("with alice overdrawn, the first row of the admin Users table (and the first user of GET /api/v1/admin/users) is the built-in local account");
    observe("users_rows", texts.map((t) => t.slice(0, 60)));
    const grantLedger = await readLedger(p);
    expect(grantLedger.some((r) => r.type === "Grant" && r.amount === amount)).toBeTruthy();

    // Clock jump: to 03:00 UTC on the 1st of next month. It is an uncharged outage and triggers the rollover.
    const now = new Date((await (await fetch(`${CLOCK}/clock`)).json()).now as string);
    const target = new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth() + 1, 1, 3, 0, 0));
    const offsetS = Math.round((target.getTime() - now.getTime()) / 1000);
    const put = await fetch(`${CLOCK}/clock`, { method: "PUT", body: JSON.stringify({ offset: `${offsetS}s` }) });
    expect(put.ok).toBeTruthy();
    observe("clock_jump", `${now.toISOString()} -> ${target.toISOString()}`);
    const periodLabel = new Intl.DateTimeFormat("en-US", { month: "long", year: "numeric", timeZone: "UTC" }).format(target);

    // Sessions are checked against the same clock and may have expired: sign in again if asked.
    const l = await expect
      .poll(
        async () => {
          await p.goto("/usage");
          if (new URL(p.url()).pathname === "/login" || (await p.getByRole("link", { name: "Sign in with SSO" }).count())) {
            await p.getByRole("link", { name: "Sign in with SSO" }).click();
            await finishKeycloak(p, ALICE);
          }
          if (!(await p.getByRole("heading", { name: "My usage" }).isVisible().catch(() => false))) return false;
          await expect(p.getByRole("table", { name: "Ledger" })).toBeVisible();
          const sel = await p.getByLabel("Month").inputValue().catch(() => "");
          const opt = await p.getByLabel("Month").locator("option:checked").innerText().catch(() => "");
          void sel;
          return opt === periodLabel && (await readLedger(p)).some((r) => r.type === "Carryover");
        },
        { message: "waiting for the poll that opens the new month", timeout: 4 * 60_000, intervals: [10_000] },
      )
      .toBeTruthy()
      .then(() => readLedger(p));
    const carry = l.find((r) => r.type === "Carryover")!;
    const allow = l.find((r) => r.type === "Allowance")!;
    expect(allow.amount).toBe(300);
    expect(Math.abs(carry.amount - debt)).toBeLessThan(0.5); // debits between reading the debt and the jump
    const rest = l.filter((r) => r !== carry && r !== allow).reduce((s, r) => s + r.amount, 0);
    const bal = await balance(p);
    expect(Math.abs(bal - (300 + carry.amount + rest))).toBeLessThan(0.055); // Tokens left is shown to one decimal (D104)
    expect(bal).toBeGreaterThan(300 + debt - 5);
    expect(bal).toBeLessThan(300 + debt + 1);
    await expect(p.locator('section[aria-label="Tokens left"]')).toContainText("carried over");
    asserted(`new month ${periodLabel}: ledger has Allowance +300 and Carryover ${carry.amount} (the debt of ${debt}); balance = 300 + carry-over + debits since`);
    asserted("the jump itself is not charged (no debit entry covers the 30-day gap)");
    expect(l.every((r) => Math.abs(r.amount) < 5 || r === allow || r === carry)).toBeTruthy();
    observe("ledger_new_month", l.map((r) => `${r.type} ${r.amount} -> ${r.balance}`));
    observe("balance_after_rollover", bal);
  });

  // ---- 8p: UI-8, LED-13, LED-14
  await step("A8p", "a developer pages the ledger with Older and Newer and switches the view", A, async () => {
    const p = alice!;
    // After the month jump the old month is the one with many rows (A7g): its allowance, grants and debits fill two pages
    // in both views. The jump is the point where the admin's and the user's sessions may have expired, so sign in again if asked.
    await openUsage(p);
    const months = p.getByLabel("Month");
    await months.selectOption({ index: 1 });
    const older = p.getByRole("button", { name: "Older", exact: true });
    const newer = p.getByRole("button", { name: "Newer", exact: true });
    const rows = p.getByRole("table", { name: "Ledger" }).locator("tbody tr");
    await expect(p.getByRole("button", { name: "By day", exact: true })).toHaveAttribute("aria-pressed", "true");
    await expect(rows).toHaveCount(20);
    await expect(newer).toBeDisabled();
    await expect(older).toBeEnabled();
    const first = await ledgerPageRows(p);
    asserted("By day is the default view; page one shows 20 rows, Newer is disabled, Older is enabled");

    const second = await ledgerClick(p, "Older", (q) => q.get("rollup") === "day" && q.has("cursor"));
    const secondRows = await ledgerPageRows(p);
    expect(secondRows.length).toBeGreaterThan(0);
    expect(secondRows.length).toBeLessThanOrEqual(20);
    await expect(newer).toBeEnabled();
    if (second.next_cursor === null) await expect(older).toBeDisabled();
    const edge = first[first.length - 1]!;
    expect(Math.abs(edge.balance - (secondRows[0]!.balance + edge.amount))).toBeLessThanOrEqual(0.002);
    asserted("Older shows the next page, Newer is enabled, and the first row of page two continues the balance of the last row of page one");

    await ledgerClick(p, "Newer", (q) => q.get("rollup") === "day" && !q.has("cursor"));
    expect(await ledgerPageRows(p)).toEqual(first);
    await expect(newer).toBeDisabled();
    asserted("Newer returns to the same first page and is disabled there");

    // From page two, switching the view returns to the first page of the other view.
    await ledgerClick(p, "Older", (q) => q.get("rollup") === "day" && q.has("cursor"));
    await expect(newer).toBeEnabled();
    await ledgerClick(p, "Every poll", (q) => !q.has("rollup") && !q.has("cursor"));
    await expect(p.getByRole("button", { name: "Every poll", exact: true })).toHaveAttribute("aria-pressed", "true");
    await expect(newer).toBeDisabled();
    await expect(rows).toHaveCount(20);
    await ledgerClick(p, "Older", (q) => !q.has("rollup") && q.has("cursor"));
    await expect(newer).toBeEnabled();
    asserted("switching to Every poll from page two shows its first page (Newer disabled); Older works there too");

    // From page two, changing the month returns to the first page.
    const changed = p.waitForResponse((r) => {
      const u = new URL(r.url());
      return u.pathname === "/api/v1/me/ledger" && u.searchParams.has("period") && !u.searchParams.has("cursor");
    });
    await months.selectOption({ index: 0 });
    await changed;
    await expect(newer).toBeDisabled();
    asserted("changing the month from page two returns to a first page (Newer disabled)");
  });

  // ---- 8c: LED-7, LED-8
  await step("A8c", "compaction through the real stack: a day with debits, more than 8 days later", A, async () => {
    const p = alice!;
    // The old month's Ledger in the Every poll view, oldest first. Debits are written in the old month only.
    const oldMonth = async () => {
      await openUsage(p);
      await p.getByLabel("Month").selectOption({ index: 1 });
      return readLedger(p);
    };
    const before = debitFacts(await oldMonth(), SETUP_A);
    expect(before.polls, `${SETUP_A} must have been charged for several polls in the old month`).toBeGreaterThanOrEqual(4);
    observe("before", { rows: before.rows, polls: before.polls, amount: before.amount, closing: before.closing });

    // More than 8 days further on: every day with debits ended more than 7 days ago.
    const clock = (await (await fetch(`${CLOCK}/clock`)).json()) as { offset: string };
    const offsetS = goDurationSeconds(clock.offset) + 9 * 24 * 3600;
    expect((await fetch(`${CLOCK}/clock`, { method: "PUT", body: JSON.stringify({ offset: `${offsetS}s` }) })).ok).toBeTruthy();
    observe("clock_offset_s", offsetS);

    let after = before;
    await expect
      .poll(
        async () => {
          after = debitFacts(await oldMonth(), SETUP_A);
          return after.rows <= 2 && after.rolledUp.length > 0;
        },
        { message: "waiting for a poll that compacts the debits of the old month", timeout: 5 * 60_000, intervals: [15_000] },
      )
      .toBeTruthy();
    observe("after", { rows: after.rows, polls: after.polls, amount: after.amount, closing: after.closing });
    expect(after.rows, "one row per hold and day").toBeLessThan(after.polls);
    expect(after.polls, "the rows stand for the same number of polls").toBe(before.polls);
    expect(Math.abs(after.amount - before.amount), "the hold's total charge").toBeLessThanOrEqual(0.001 * (before.rows + 1));
    expect(after.closing, "the period's closing balance").toBe(before.closing);
    expect(after.rolledUp.every((r) => r.mult === undefined), "a rolled-up row shows no multiplier (LED-15)").toBeTruthy();
    asserted(`${before.rows} single debits of ${SETUP_A} (${before.polls} polls) became ${after.rows} row(s) with "N polls" in their detail`);
    asserted("the polls, the total charged and the period's closing balance are the same after compaction; rolled-up rows show no multiplier");
  });

  // ---- mode specific
  await step("A9", MODE === "split" ? "split mode: page and API from different containers, one origin" : "bundled mode: one container serves page and API, one origin", A, async () => {
    const p = alice!;
    const ui = await p.request.get("/ui-healthz");
    const api = await p.request.get("/healthz");
    expect(api.status()).toBe(200);
    observe("healthz", await api.json());
    if (MODE === "split") {
      expect(ui.status()).toBe(200);
      expect(await ui.json()).toEqual({ status: "ok" }); // only the UI container answers /ui-healthz
      expect((await api.json()).status).toBeDefined(); // /healthz is proxied to the API container
      asserted("/ui-healthz is answered by the UI container, /healthz is proxied to the API container, both on the one origin");
      // The API container is not reachable on the UI's port except through the proxy: the UI container has no API of its own.
    } else {
      expect(ui.headers()["content-type"] ?? "").not.toContain("application/json");
      asserted("/ui-healthz does not exist: there is no separate UI container; /healthz and the page share the origin");
    }
    const hosts = [...origins];
    observe("browser_origins", hosts);
    for (const o of hosts) expect([BASE, `http://keycloak.localhost:${KC_PORT}`]).toContain(o);
    asserted(`every browser request went to ${BASE} (or Keycloak's login) - the page never called the API on another origin`);
  });

  // ---- finish
  const failed = results.filter((r) => r.status === "fail");
  fs.mkdirSync(OUT, { recursive: true });
  fs.writeFileSync(
    path.join(OUT, "steps.json"),
    JSON.stringify({ mode: MODE, seconds: Math.round((Date.now() - t0) / 1000), steps: results }, null, 2),
  );
  if (failed.length > 0) {
    await aliceCtx.tracing.stop({ path: path.join(OUT, "trace-alice.zip") });
    await adminCtx.tracing.stop({ path: path.join(OUT, "trace-admin.zip") });
  } else {
    await aliceCtx.tracing.stop();
    await adminCtx.tracing.stop();
  }
  await aliceCtx.close();
  await adminCtx.close();
  for (const r of results) console.log(`${r.status === "pass" ? "ok  " : "FAIL"} ${r.id} ${r.title} (${r.seconds}s)`);
  expect(failed.map((r) => `${r.id}: ${r.error}`), "failing steps").toEqual([]);
});
