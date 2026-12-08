// SPDX-License-Identifier: MIT
// Manager roles (docs/design/manager-roles.md; .orchestrator job "manager-roles", task S6), driven through the real UI
// in headless Chromium, against the bundled and the split stack (E2E_MODE). It runs on its own fresh stack
// (`e2e/run.sh` restarts the stack between the acceptance path and this file), so the four SSO users of the dev realm
// start with no account and the clock is real.
//
// Cast (the realm has only alice, bob, carol and dave; deploy/README.md):
//   admin  the local admin
//   carol  senior manager, manager only (no own tokens, no acquiring)
//   bob    manager and developer, in carol's team
//   dave   developer, in bob's team (two levels below carol)
//   alice  developer with no manager: never in a team
//
// Scenarios (one step each, asserting what the person sees):
//   M0  set-up: admin first run, the four people approved with their roles
//   M1  scenario 1: the admin builds the two-level team and sets monthly team tokens; the first amount is credited at once
//   M2  scenario 2: bob assigns to his direct report dave; dave's ledger and balance, bob's team tokens
//   M3  scenario 3: carol assigns directly to dave (two levels down) and into bob's team tokens, and sees bob's team tokens
//   M4  scenario 4: take-back under "only what they assigned, if still unspent"
//   M4b scenario 4: the admin widens the setting; the take-back from a sub-manager's monthly team tokens stays refused
//   M5  scenario 5: carol, manager only, has no Acquire; the API refuses acquire too
//   M6  scenario 6: bob and carol never see alice; direct API calls on her are refused
//   M7  scenario 7: alice, a developer with no manager, sees My usage and Setups as before
//   M2b scenario 2: dave holds a setup; bob's My team shows burning now, projected run-out and the per-day strip
// Only the simulator's control API (the pool) is driven outside the UI.
import { expect, test, type Page } from "@playwright/test";
import fs from "node:fs";
import path from "node:path";

const MODE = process.env.E2E_MODE ?? "bundled";
const OUT = process.env.E2E_OUT ?? path.resolve(__dirname, "..", "..", "out", MODE, "managers");
const BASE = process.env.E2E_BASE_URL ?? "http://localhost:8080";
const KC_PORT = process.env.E2E_KEYCLOAK_PORT ?? "8081"; // host ports can be moved, see e2e/README.md "Other host ports"
const APP_HOST = new URL(BASE).host;
const SIM = process.env.E2E_SIM_URL ?? "http://localhost:8990";

// Fake development credentials of the local stack (deploy/README.md); nothing real.
const ADMIN_INITIAL = "dev-only-not-a-secret";
const ADMIN_NEW = "dev-only-e2e-admin-password";
const ALICE = { user: "alice", password: "dev-only-alice", email: "alice@example.com", name: "Alice Example" };
const BOB = { user: "bob", password: "dev-only-bob", email: "bob@example.com", name: "Bob Example" };
const CAROL = { user: "carol", password: "dev-only-carol", email: "carol@example.com", name: "Carol Example" };
const DAVE = { user: "dave", password: "dev-only-dave", email: "dave@example.com", name: "Dave Example" };
type Person = typeof ALICE;

const SETUP = "lab-03";
const POOL = `${SETUP}_RP`;
const POLL_WAIT = 9 * 60_000;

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

/** Runs one step; a failure is recorded (with a screenshot of `page`) and the run goes on. */
async function step(id: string, title: string, page: () => Page | undefined, fn: () => Promise<void>) {
  const r: StepResult = { id, title, status: "pass", seconds: 0, asserted: [], observed: {} };
  current = r;
  const t0 = Date.now();
  console.log(`== ${id} ${title}`);
  try {
    await fn();
  } catch (e) {
    r.status = "fail";
    r.error = String((e as Error).message ?? e).split("\n").slice(0, 14).join("\n");
    console.log(`!! ${id} FAILED: ${r.error}`);
  }
  r.seconds = Math.round((Date.now() - t0) / 1000);
  await shot(page(), `${id}-${r.status}`);
  results.push(r);
  current = undefined;
}

// ---------------------------------------------------------------- helpers

const num = (s: string) => Number(s.replace(/−/g, "-").replace(/[+,]/g, "").replace(/[^\d.\-]/g, ""));
const flat = (s: string) => s.replace(/\s+/g, " ").trim();

async function finishKeycloak(page: Page, who: { user: string; password: string }) {
  await page.waitForURL((u) => u.host === `keycloak.localhost:${KC_PORT}` || (u.host === APP_HOST && !u.pathname.startsWith("/auth/")), { timeout: 60_000 });
  if (page.url().includes("keycloak.localhost")) {
    await page.locator("#username").fill(who.user);
    await page.locator("#password").fill(who.password);
    await page.locator("#kc-login").click();
  }
  await page.waitForURL((u) => u.origin === BASE && !u.pathname.startsWith("/auth/"), { timeout: 60_000 });
}

async function signInSSO(page: Page, who: { user: string; password: string }) {
  await page.goto("/login");
  await page.getByRole("link", { name: "Sign in with SSO" }).click();
  await finishKeycloak(page, who);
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

const nav = (page: Page, name: string) =>
  page.getByRole("navigation", { name: "Main" }).getByRole("link", { name: new RegExp(`^${name}`) }).click();

/** The big number of a stat card of My usage ("Tokens left") or My team ("Team tokens left"). */
async function cardNumber(page: Page, label: string): Promise<number> {
  const card = page.locator(`section[aria-label="${label}"]`);
  await expect(card).toBeVisible();
  return num(await card.locator("div").nth(1).innerText());
}

async function openUsage(page: Page) {
  await page.goto("/usage");
  await expect(page.getByRole("heading", { name: "My usage" })).toBeVisible();
  await expect(page.getByRole("table", { name: "Ledger" })).toBeVisible();
}

async function openTeam(page: Page) {
  await page.goto("/team");
  await expect(page.getByRole("heading", { name: "My team", level: 1 })).toBeVisible();
  await expect(page.getByRole("table", { name: "Team", exact: true })).toBeVisible();
}

const teamRow = (page: Page, name: string) =>
  page.getByRole("table", { name: "Team", exact: true }).getByRole("row", { name: new RegExp(`^(?:(?:Hide|Show) )?${name}`) });

/** Ledger of My usage, newest first: type, detail, amount, balance of each row on the current page. */
async function ledger(page: Page) {
  const rows = page.getByRole("table", { name: "Ledger" }).locator("tbody tr");
  const n = await rows.count();
  const out: { type: string; detail: string; amount: number; balance: number }[] = [];
  for (let i = 0; i < n; i++) {
    const c = await rows.nth(i).locator("td").allInnerTexts();
    if (c.length < 5) continue;
    out.push({ type: flat(c[1]!), detail: flat(c[2]!), amount: num(c[3]!), balance: num(c[4]!) });
  }
  return out;
}

/** Waits for a pending request of `who` and approves it with the given roles (Users page). */
async function approve(admin: Page, who: Person, roles: string[]) {
  await admin.goto("/admin/users");
  const item = admin.getByRole("listitem").filter({ hasText: who.email });
  await expect(item).toBeVisible({ timeout: 90_000 });
  for (const r of roles) await item.getByRole("group").getByLabel(r, { exact: true }).check();
  await item.getByRole("button", { name: /^Approve/ }).click();
  await expect(admin.getByRole("listitem").filter({ hasText: who.email })).toHaveCount(0);
}

async function csrf(page: Page): Promise<string> {
  return (await (await page.request.get("/api/v1/session")).json()).csrf_token as string;
}

/** The Assign dialog of My team, filled and submitted. `kind` is the radio of a person with both kinds of tokens. */
async function assignViaUi(page: Page, to: Person, amount: number, reason: string, kind?: "own" | "team") {
  await page.getByRole("button", { name: `Assign tokens to ${to.name}` }).click();
  const dlg = page.getByRole("dialog", { name: `Assign tokens to ${to.name}` });
  await expect(dlg).toBeVisible();
  if (kind) await dlg.getByRole("radio", { name: kind === "team" ? new RegExp(`${to.name}'s team tokens`) : new RegExp(`${to.name}'s own tokens`) }).check();
  await dlg.getByLabel("Amount (tokens)").fill(String(amount));
  if (reason) await dlg.getByLabel("Reason (optional)").fill(reason);
  await dlg.getByRole("button", { name: new RegExp(`^Assign ${amount} tokens$`) }).click();
  return dlg;
}

// ---------------------------------------------------------------- the test

test("manager roles: teams, team tokens, assign and take back, in both deployment modes", async ({ browser }) => {
  const t0 = Date.now();
  const ctx = {
    admin: await browser.newContext({ baseURL: BASE }),
    carol: await browser.newContext({ baseURL: BASE }),
    bob: await browser.newContext({ baseURL: BASE }),
    dave: await browser.newContext({ baseURL: BASE }),
    alice: await browser.newContext({ baseURL: BASE }),
  };
  for (const c of Object.values(ctx)) await c.tracing.start({ screenshots: true, snapshots: true });
  const admin = await ctx.admin.newPage();
  const carol = await ctx.carol.newPage();
  const bob = await ctx.bob.newPage();
  const dave = await ctx.dave.newPage();
  const alice = await ctx.alice.newPage();
  const A = () => admin, C = () => carol, B = () => bob, D = () => dave, L = () => alice;

  let aliceId = 0;

  await step("M0", "set-up: admin first run; carol, bob, dave and alice sign in and are approved with their roles", A, async () => {
    await adminSignIn(admin);
    await nav(admin, "Settings");
    await admin.getByLabel("Poll interval").fill("1m");
    await admin.getByLabel("Base multiplier", { exact: true }).fill("1"); // a fresh stack meters at 0x until this is set (as acceptance A0)
    await admin.getByRole("button", { name: "Save changes" }).click();
    await expect(admin.getByText("Settings saved. They apply from the next poll.")).toBeVisible();
    for (const who of [CAROL, BOB, DAVE, ALICE]) {
      await signInSSO(alice, who); // one browser page signs in the four people in turn, to create their accounts
      await expect(alice.getByRole("heading", { level: 1 })).toHaveText("You are not authorized to use Hourglass. Reach out to your admin.");
      await alice.context().clearCookies();
    }
    await approve(admin, CAROL, ["Manager"]);
    await approve(admin, BOB, ["Developer", "Manager"]);
    await approve(admin, DAVE, ["Developer"]);
    await approve(admin, ALICE, ["Developer"]);
    asserted("carol (Manager), bob (Developer and Manager), dave (Developer) and alice (Developer) are approved on Users");
    const users = (await (await admin.request.get("/api/v1/admin/users")).json()) as { users: { id: number; email: string }[] };
    aliceId = users.users.find((u) => u.email === ALICE.email)!.id;
    expect(aliceId).toBeGreaterThan(0);
  });

  // ---------------------------------------------------------------- 1
  await step("M1", "the admin builds a two-level team on the Teams page and sets monthly team tokens; the first amount is credited at once", A, async () => {
    const p = admin;
    await nav(p, "Teams");
    await expect(p.getByRole("heading", { name: "Teams", level: 1 })).toBeVisible();
    const teams = p.getByRole("table", { name: "Teams", exact: true });
    await expect(teams.getByRole("button", { name: CAROL.name, exact: true })).toBeVisible();
    await expect(teams.getByRole("button", { name: BOB.name, exact: true })).toBeVisible();
    asserted("both managers are listed on Teams, with no team members yet");

    const addPeople = async (manager: Person, who: Person[]) => {
      await p.getByRole("button", { name: `Add people to ${manager.name}'s team` }).click();
      const dlg = p.getByRole("dialog", { name: `Add people to ${manager.name}'s team` });
      for (const w of who) await dlg.getByRole("listitem").filter({ hasText: w.email }).getByRole("checkbox").check();
      await dlg.getByRole("button", { name: who.length === 1 ? "Add 1 person" : `Add ${who.length} people` }).click();
      await expect(p.getByText(who.length === 1 ? `Added ${who[0]!.name} to ${manager.name}'s team.` : `Added ${who.length} people to ${manager.name}'s team.`)).toBeVisible();
      await expect(dlg).toHaveCount(0);
    };
    await addPeople(CAROL, [BOB]);
    await addPeople(BOB, [DAVE]);
    const tree = flat(await teams.innerText());
    expect(tree).toContain(DAVE.name);
    asserted("bob is added to carol's team and dave to bob's: Teams shows the two levels");
    // alice stays out of every team: she is listed as not in a team
    await expect(p.getByRole("table", { name: "Not in a team" })).toContainText(ALICE.name);
    asserted("alice is under Not in a team");

    const setMonthly = async (m: Person, amount: number) => {
      await p.getByRole("button", { name: `Set monthly team tokens for ${m.name}` }).click();
      const dlg = p.getByRole("dialog", { name: `Monthly team tokens for ${m.name}` });
      await dlg.getByLabel("Team tokens each month").fill(String(amount));
      await expect(dlg).toContainText(`${m.name} gets ${amount} team tokens now`);
      await dlg.getByRole("button", { name: "Save", exact: true }).click();
      await expect(p.getByText(`${m.name} now has ${amount} team tokens, and gets ${amount} each month.`)).toBeVisible();
      await expect(dlg).toHaveCount(0);
    };
    await setMonthly(CAROL, 500);
    await setMonthly(BOB, 200);
    asserted("the dialog says each manager gets the amount now; after Save the toast says they now have it and get it each month");

    // The managers see their team tokens at once, without waiting for a month start.
    await signInSSO(carol, CAROL);
    await expect(carol).toHaveURL(/\/team$/);
    expect(await cardNumber(carol, "Team tokens left")).toBe(500);
    await signInSSO(bob, BOB);
    await openTeam(bob);
    expect(await cardNumber(bob, "Team tokens left")).toBe(200);
    asserted("carol lands on My team (manager only) with 500.0 team tokens left; bob's My team shows 200.0");
    await expect(carol.getByRole("table", { name: "Team", exact: true })).toContainText(BOB.name);
    await expect(carol.getByRole("table", { name: "Team", exact: true })).toContainText(DAVE.name);
    await expect(carol.getByRole("table", { name: "Team", exact: true })).not.toContainText(ALICE.name);
    asserted("carol's My team lists bob and, below him, dave, and not alice");
    await admin.goto("/admin/teams");
    await expect(admin.getByRole("table", { name: "Teams", exact: true })).toContainText("500");
  });

  // ---------------------------------------------------------------- 2
  await step("M2", "bob assigns tokens to his direct report; dave's balance rises by exactly that, bob's team tokens fall by the same", B, async () => {
    const p = bob;
    await openTeam(p);
    const daveRow = teamRow(p, DAVE.name);
    await expect(daveRow).toContainText("300.0"); // his tokens left
    await expect(daveRow).toContainText("Not burning");
    await expect(daveRow).toContainText("None this month");
    asserted("bob's My team row of dave shows 300.0 tokens left, Not burning and no tokens per day yet");
    await signInSSO(dave, DAVE);
    await openUsage(dave);
    const before = await cardNumber(dave, "Tokens left");
    expect(before).toBe(300);
    await expect(dave.getByText(`Your manager is ${BOB.name}.`)).toBeVisible();

    await assignViaUi(p, DAVE, 40, "Release week");
    await expect(p.getByText(`Assigned 40 tokens to ${DAVE.name}.`)).toBeVisible();
    await expect(p.getByRole("dialog")).toHaveCount(0);
    await openTeam(p);
    expect(await cardNumber(p, "Team tokens left")).toBe(160);
    await expect(teamRow(p, DAVE.name)).toContainText("340.0");
    asserted("bob's team tokens fall from 200.0 to 160.0 and dave's row shows 340.0");

    await openUsage(dave);
    expect(await cardNumber(dave, "Tokens left")).toBe(before + 40);
    await expect(dave.locator('section[aria-label="Tokens left"]')).toContainText(/40(\.0)? assigned to you/);
    const rows = await ledger(dave);
    const assigned = rows.find((r) => r.type === "Assigned to you");
    expect(assigned, `ledger rows: ${JSON.stringify(rows)}`).toBeTruthy();
    expect(assigned!.amount).toBe(40);
    expect(assigned!.detail).toBe(`${BOB.name}: Release week`);
    expect(assigned!.balance).toBe(340);
    asserted("dave's My usage: Tokens left 300 -> 340 (exactly +40), the card says 40 assigned to you, the ledger row reads \"Assigned to you\" with detail \"Bob Example: Release week\", amount +40");
    observe("dave_ledger_first", assigned);
  });

  // ---------------------------------------------------------------- 3
  await step("M3", "carol assigns directly two levels down and into bob's team tokens, and sees bob's team tokens", C, async () => {
    const p = carol;
    await openTeam(p);
    await expect(teamRow(p, BOB.name)).toContainText("200 team tokens left".replace("200", "160")); // after M2, bob has 160 left
    asserted("carol's row of bob shows his team tokens left: 160 team tokens left");
    await assignViaUi(p, DAVE, 30, "Q4 push");
    await expect(p.getByText(`Assigned 30 tokens to ${DAVE.name}.`)).toBeVisible();
    await expect(p.getByRole("dialog")).toHaveCount(0);
    await assignViaUi(p, BOB, 60, "Sprint", "team");
    await expect(p.getByText(`Assigned 60 team tokens to ${BOB.name}.`)).toBeVisible();
    await expect(p.getByRole("dialog")).toHaveCount(0);
    await openTeam(p);
    expect(await cardNumber(p, "Team tokens left")).toBe(410);
    await expect(teamRow(p, BOB.name)).toContainText("220 team tokens left");
    await expect(teamRow(p, DAVE.name)).toContainText("370.0");
    asserted("carol's team tokens 500.0 -> 410.0; bob's row now says 220 team tokens left; dave's row 370.0 (assigned without going through bob)");
    // bob sees it too: his team tokens rose by 60, and his ledger says who assigned
    await openTeam(bob);
    expect(await cardNumber(bob, "Team tokens left")).toBe(220);
    await expect(bob.getByRole("table", { name: "Team tokens ledger" })).toContainText("Assigned to you");
    asserted("bob's team tokens left read 220.0 and his team tokens ledger has an \"Assigned to you\" row");
    await openUsage(dave);
    expect(await cardNumber(dave, "Tokens left")).toBe(370);
    const rows = await ledger(dave);
    const fromCarol = rows.find((r) => r.type === "Assigned to you" && r.detail.includes(CAROL.name));
    expect(fromCarol, `ledger rows: ${JSON.stringify(rows)}`).toBeTruthy();
    expect(fromCarol!.amount).toBe(30);
    asserted(`dave's ledger shows the second "Assigned to you" row, from carol, with the relation in the detail: "${fromCarol!.detail}"`);
    observe("dave_ledger_from_carol", fromCarol);
  });

  // ---------------------------------------------------------------- 4
  await step("M4", "take back under the default setting: only what bob assigned and is unspent; a reason is required; dave sees the notice and the ledger line", B, async () => {
    const p = bob;
    await openTeam(p);
    await p.getByRole("button", { name: `Take back tokens from ${DAVE.name}` }).click();
    const dlg = p.getByRole("dialog", { name: `Take back tokens from ${DAVE.name}` });
    await expect(dlg).toContainText("You can take back up to 40.0 tokens.");
    asserted("bob may take back up to 40.0 from dave: the 40 he assigned, not carol's 30 and not the allowance");
    const amount = dlg.getByLabel("Amount (tokens)");
    const reason = dlg.getByLabel("Reason (required)");
    const primary = dlg.getByRole("button", { name: /^Take back (?:[\d.]+ )?(?:team )?tokens$/ });
    await amount.fill("41");
    await reason.fill("Too much");
    await primary.click();
    await expect(dlg).toContainText(`You can take back at most 40.0 tokens from ${DAVE.name}.`);
    asserted("41 is refused in the dialog: \"You can take back at most 40.0 tokens from Dave Example.\"");
    await amount.fill("15");
    await reason.fill("");
    await dlg.getByRole("button", { name: /^Take back (?:[\d.]+ )?(?:team )?tokens$/ }).click();
    await expect(dlg).toContainText(`Enter a reason. ${DAVE.name} sees it in their ledger.`);
    asserted("an empty reason is refused: \"Enter a reason. Dave Example sees it in their ledger.\"");
    await reason.fill("Rebalancing");
    await dlg.getByRole("button", { name: "Take back 15 tokens" }).click();
    await expect(p.getByText(`Took back 15 tokens from ${DAVE.name}. They are back in your team tokens.`)).toBeVisible();
    await openTeam(p);
    expect(await cardNumber(p, "Team tokens left")).toBe(235);
    asserted("after 15 with the reason, bob's team tokens read 235.0");

    await openUsage(dave);
    expect(await cardNumber(dave, "Tokens left")).toBe(355);
    await expect(dave.getByText(new RegExp(`${BOB.name} took back 15 tokens on .+: Rebalancing`))).toBeVisible();
    const row = (await ledger(dave)).find((r) => r.type === "Taken back from you");
    expect(row, "a Taken back from you row").toBeTruthy();
    expect(row!.amount).toBe(-15);
    expect(row!.detail).toBe(`${BOB.name}: Rebalancing`);
    asserted("dave sees the notice \"Bob Example took back 15 tokens on <date>: Rebalancing.\", Tokens left 355, and the ledger row \"Taken back from you\" -15 with detail \"Bob Example: Rebalancing\"");

    // what is left to take back: 25 of the 40 (carol's 30 stay out of bob's reach)
    await p.getByRole("button", { name: `Take back tokens from ${DAVE.name}` }).click();
    await expect(p.getByRole("dialog", { name: `Take back tokens from ${DAVE.name}` })).toContainText("You can take back up to 25.0 tokens.");
    await p.getByRole("button", { name: "Cancel" }).click();
    asserted("the next take-back dialog allows up to 25.0 (40 assigned - 15 taken back)");
    // carol, who assigned the 30 herself, may take them back
    await openTeam(carol);
    await carol.getByRole("button", { name: `Take back tokens from ${DAVE.name}` }).click();
    await expect(carol.getByRole("dialog", { name: `Take back tokens from ${DAVE.name}` })).toContainText("You can take back up to 30.0 tokens.");
    await carol.getByRole("button", { name: "Cancel" }).click();
    asserted("carol, who assigned 30 to dave herself, may take back up to 30.0");
  });

  // ---------------------------------------------------------------- 4b
  await step("M4b", "the admin switches the setting: the wider take-back becomes possible; a sub-manager's own monthly team tokens still cannot be taken", A, async () => {
    await nav(admin, "Settings");
    await admin.getByRole("radio", { name: /Anything their team has left this month/ }).check();
    await admin.getByRole("button", { name: "Save changes" }).click();
    await expect(admin.getByText("Settings saved. They apply from the next poll.")).toBeVisible();
    await admin.reload();
    await expect(admin.getByRole("radio", { name: /Anything their team has left this month/ })).toBeChecked();
    asserted("Settings, card Managers: the second option is saved and stays chosen after a reload");

    await openTeam(bob);
    await bob.getByRole("button", { name: `Take back tokens from ${DAVE.name}` }).click();
    await expect(bob.getByRole("dialog", { name: `Take back tokens from ${DAVE.name}` })).toContainText("You can take back up to 355.0 tokens.");
    await bob.getByRole("button", { name: "Cancel" }).click();
    asserted("bob may now take back up to 355.0 from dave: everything dave has left, the allowance included");
    await openUsage(dave);
    await expect(dave.getByText("Your manager can take back unspent tokens, including your allowance.")).toBeVisible();
    asserted("dave's My usage says his manager can take back unspent tokens, including his allowance");

    // carol and bob (manager and developer): two kinds. Under both values only what carol assigned into bob's team tokens.
    await openTeam(carol);
    await carol.getByRole("button", { name: `Take back tokens from ${BOB.name}` }).click();
    const dlg = carol.getByRole("dialog", { name: `Take back tokens from ${BOB.name}` });
    await expect(dlg.getByRole("radio", { name: /team tokens: up to 60\.0/ })).toBeVisible();
    await expect(dlg.getByRole("radio", { name: /own tokens: up to 300\.0/ })).toBeEnabled(); // the setting widens own tokens only: bob's allowance
    await expect(dlg).not.toContainText("up to 220.0");
    await expect(dlg).not.toContainText("up to 200.0");
    asserted("carol, taking back from bob: team tokens up to 60.0 (what she assigned), never bob's monthly 200; bob's own tokens (allowance included) up to 300.0 under the wider setting");
    await dlg.getByRole("radio", { name: /team tokens: up to 60\.0/ }).check();
    await expect(dlg).toContainText("Their monthly team tokens are never taken back.");
    await dlg.getByLabel("Amount (tokens)").fill("61");
    await dlg.getByLabel("Reason (required)").fill("Too much");
    await dlg.getByRole("button", { name: /^Take back (?:[\d.]+ )?(?:team )?tokens$/ }).click();
    await expect(dlg).toContainText(`You can take back at most 60.0 team tokens from ${BOB.name}.`);
    asserted("61 team tokens are refused in the dialog (at most 60.0 team tokens); the dialog says monthly team tokens are never taken back");
    await dlg.getByLabel("Amount (tokens)").fill("20");
    await dlg.getByRole("button", { name: "Take back 20 team tokens" }).click();
    await expect(carol.getByText(`Took back 20 team tokens from ${BOB.name}. They are back in your team tokens.`)).toBeVisible();
    await openTeam(carol);
    expect(await cardNumber(carol, "Team tokens left")).toBe(430);
    asserted("20 team tokens taken back: carol's team tokens read 430.0");
  });

  // ---------------------------------------------------------------- 5
  await step("M5", "a manager-only person has no Acquire on Setups, with the explanatory line; the API refuses acquire too", C, async () => {
    const p = carol;
    await p.goto("/setups");
    await expect(p.getByRole("heading", { name: "Setups", level: 1 })).toBeVisible();
    await expect(p.getByText("Your role (manager) does not acquire setups. You can see every setup and who holds it; the people in your team acquire their own.")).toBeVisible();
    await expect(p.getByRole("button", { name: /^Acquire/ })).toHaveCount(0);
    const table = p.getByRole("table", { name: "All setups" });
    await expect(table).toBeVisible();
    expect(await table.locator("thead th").allInnerTexts()).not.toContain("Actions");
    asserted("Setups for carol: the line \"Your role (manager) does not acquire setups...\" is shown, no Acquire button, no action column");
    const setups = (await (await p.request.get("/api/v1/setups")).json()) as { setups: { id: number; state: string }[] };
    const free = setups.setups.find((s) => s.state === "free") ?? setups.setups[0]!;
    const res = await p.request.post(`/api/v1/setups/${free.id}/acquire`, { headers: { "X-CSRF-Token": await csrf(p) } });
    expect(res.status()).toBe(403);
    asserted(`POST /api/v1/setups/${free.id}/acquire as carol: 403`);
    observe("acquire_error", await res.json());
    await openUsage(p).catch(() => undefined);
  });

  // ---------------------------------------------------------------- 6
  await step("M6", "a manager cannot see a developer who is not in their team", B, async () => {
    for (const [name, p] of [["bob", bob], ["carol", carol]] as [string, Page][]) {
      await openTeam(p);
      await expect(p.getByRole("table", { name: "Team", exact: true })).not.toContainText(ALICE.name);
      await expect(p.getByRole("table", { name: "Team", exact: true })).not.toContainText(ALICE.email);
      const team = (await (await p.request.get("/api/v1/team")).json()) as { members: { id: number }[] };
      expect(team.members.map((m) => m.id)).not.toContain(aliceId);
      const h = { "X-CSRF-Token": await csrf(p), "content-type": "application/json" };
      const assign = await p.request.post("/api/v1/team/assignments", { headers: h, data: { user_id: aliceId, kind: "own", amount_tokens: 1 } });
      expect(assign.status(), `${name} assigns to alice`).toBe(404);
      const take = await p.request.post("/api/v1/team/takebacks", { headers: h, data: { user_id: aliceId, kind: "own", amount_tokens: 1, reason: "x" } });
      expect(take.status(), `${name} takes back from alice`).toBe(404);
      asserted(`${name}: alice is not on My team nor in GET /api/v1/team; assigning to her and taking back from her answer 404`);
    }
    // alice's own balance is untouched
    await signInSSO(alice, ALICE);
    await openUsage(alice);
    expect(await cardNumber(alice, "Tokens left")).toBe(300);
  });

  // ---------------------------------------------------------------- 7
  await step("M7", "a plain developer with no manager sees My usage and Setups as before", L, async () => {
    const p = alice;
    await openUsage(p);
    await expect(p.locator('section[aria-label="Tokens left"]')).toContainText("300");
    await expect(p.getByText(/Your manager is/)).toHaveCount(0);
    await expect(p.getByRole("navigation", { name: "Main" }).getByRole("link", { name: /^My team/ })).toHaveCount(0);
    await expect(p.getByText(/assigned to you|taken back from you/)).toHaveCount(0);
    expect(await p.locator("header").innerText()).toContain("300 tokens");
    asserted("alice: Tokens left 300, no manager line, no My team in the navigation, no manager parts in the card");
    await nav(p, "Setups");
    await expect(p.getByRole("heading", { name: "Setups", level: 1 })).toBeVisible();
    await expect(p.getByText(/does not acquire setups/)).toHaveCount(0);
    await expect(p.getByRole("button", { name: /^Acquire / }).first()).toBeVisible();
    asserted("Setups for alice offers Acquire and has no manager explanation");
    const res = await p.request.get("/api/v1/team");
    expect(res.status()).toBe(403);
    asserted("GET /api/v1/team as alice: 403");
  });

  // ---------------------------------------------------------------- 2b
  await step("M2b", "when dave holds a setup, bob's My team shows burning now, projected run-out and the per-day strip", B, async () => {
    // dave acquires through the Setups page; the simulator then creates the pool (the outside world)
    await nav(dave, "Setups");
    await dave.getByRole("button", { name: `Acquire ${SETUP}` }).click();
    await dave.getByRole("dialog").getByRole("button", { name: "Acquire", exact: true }).click();
    await expect(dave.getByText(`Acquired ${SETUP}.`)).toBeVisible();
    const res = await fetch(`${SIM}/pools`, { method: "POST", body: JSON.stringify({ name: POOL }) });
    expect(res.status).toBe(201);
    let text = "";
    await expect
      .poll(
        async () => {
          await openTeam(bob);
          text = flat(await teamRow(bob, DAVE.name).innerText());
          return /tokens \/ h/.test(text) && !/None this month/.test(text);
        },
        { message: "dave burning, with a debit", timeout: POLL_WAIT, intervals: [10_000] },
      )
      .toBeTruthy();
    const row = teamRow(bob, DAVE.name);
    await expect(row).toContainText(SETUP);
    await expect(row).toContainText(/avg [\d.]+ \/ day/);
    await expect(row.getByRole("img")).toBeVisible();
    // Projected run-out cell (ui/src/pages/team/index.tsx runoutCell; UX.md 3.2): dave has about 355 tokens and has been
    // charged for minutes, so the last 24 hours' rate puts the run-out far past the next month start (handlers_team.go
    // 697-704, balance * 24 / burn24 would need to be under the hours left in the month, which takes at least ~11 tokens of
    // debits in 24 h). The cell therefore reads exactly "not this month": not a date ("Nov 21"), not "not burning" (he has
    // a debit) and not "run out" (he is not overdrawn).
    await expect(row.getByText("not this month", { exact: true })).toBeVisible();
    expect(text).not.toMatch(/not burning|run out/);
    asserted(`bob's row of dave: "${text}" - Burning now "<rate> tokens / h" with ${SETUP}, a per-day strip with "avg ... / day", and the projected run-out cell reading exactly "not this month"`);
    observe("dave_row", text);
    await expect(bob.locator('section[aria-label="Team burning now"]')).toContainText(/1 person holding 1 setup|1 people holding/);
    asserted("the Team burning now card counts one person holding one setup");
  });

  // ---------------------------------------------------------------- finish
  const failed = results.filter((r) => r.status === "fail");
  fs.mkdirSync(OUT, { recursive: true });
  fs.writeFileSync(path.join(OUT, "steps.json"), JSON.stringify({ mode: MODE, seconds: Math.round((Date.now() - t0) / 1000), steps: results }, null, 2));
  for (const [name, c] of Object.entries(ctx)) {
    if (failed.length > 0) await c.tracing.stop({ path: path.join(OUT, `trace-${name}.zip`) });
    else await c.tracing.stop();
    await c.close();
  }
  for (const r of results) console.log(`${r.status === "pass" ? "ok  " : "FAIL"} ${r.id} ${r.title} (${r.seconds}s)`);
  expect(failed.map((r) => `${r.id}: ${r.error}`), "failing steps").toEqual([]);
});
