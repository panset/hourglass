// SPDX-License-Identifier: MIT
import type { TeamLedgerEntry } from "../api/types";
import { actorWithRelation, landingPath, parseAmount, previewAfter, teamBreakdown, teamLedgerDetail, teamLedgerType } from "./team";

const parts = { monthly_tokens: 500, granted_tokens: 100, assigned_to_owner_tokens: 200, taken_back_from_owner_tokens: 100, assigned_by_owner_tokens: 330, taken_back_by_owner_tokens: 50, expired_tokens: 0 };

describe("manager role helpers", () => {
  it("lands admins on Setups, own-token holders on My usage and manager-only people on My team", () => {
    expect(landingPath({ roles: ["admin", "manager"] })).toBe("/setups");
    expect(landingPath({ roles: ["manager", "developer"] })).toBe("/usage");
    expect(landingPath({ roles: ["developer"] })).toBe("/usage");
    expect(landingPath({ roles: ["manager"] })).toBe("/team");
  });

  it("words the breakdown in the design's fixed order and adds the expired part only when above 0", () => {
    expect(teamBreakdown(parts)).toBe("500 monthly + 200 assigned to you + 100 granted − 330 you assigned + 50 you took back − 100 taken back from you");
    expect(teamBreakdown({ ...parts, expired_tokens: 30 })).toMatch(/− 30 expired when the manager role was removed$/);
    expect(teamBreakdown({ ...parts, granted_tokens: -40 })).toContain("− 40 granted");
  });

  it("parses amounts the way the dialogs word their errors", () => {
    expect(parseAmount("12.5")).toEqual({ ok: true, value: 12.5 });
    expect(parseAmount("")).toEqual({ ok: false, error: "empty" });
    expect(parseAmount("abc")).toEqual({ ok: false, error: "empty" });
    expect(parseAmount("0")).toEqual({ ok: false, error: "nonpositive" });
    expect(parseAmount("0", { allowZero: true })).toEqual({ ok: true, value: 0 });
    expect(parseAmount("-1", { allowZero: true })).toEqual({ ok: false, error: "nonpositive" });
    expect(parseAmount("1.2345")).toEqual({ ok: false, error: "decimals" });
  });

  it("rounds a preview to three decimals", () => {
    expect(previewAfter(0.1, 0.2)).toBe(0.3);
  });

  it("names how far above the person an actor is", () => {
    expect(actorWithRelation("Ana", "direct_manager", "Ana")).toBe("Ana");
    expect(actorWithRelation("Carla", "managers_manager", "Ana")).toBe("Carla (Ana's manager)");
    expect(actorWithRelation("Dina", "higher", "Ana")).toBe("Dina (above Ana)");
    expect(actorWithRelation("Dina", "higher", undefined)).toBe("Dina");
    expect(actorWithRelation(null, null, "Ana")).toBe("");
  });
});

describe("team ledger wording (10-api RESULT, the four gaps)", () => {
  const e = (over: Partial<TeamLedgerEntry>): TeamLedgerEntry => ({
    id: 1, created_at: "2026-11-01T00:00:00Z", period: "2026-11", type: "assignment", direction: "out", expiry_cause: null, amount_tokens: -5, balance_after_tokens: 1,
    counterpart: { id: 2, display_name: "Priya N." }, kind: "own", actor_name: "Carla", reason: "soak", first_amount: false, entry_count: 1, ...over,
  });
  const you = { kind: "viewer" } as const;
  const owner = { kind: "owner", name: "Ana Lead" } as const;

  it("labels each type and direction from the reader's side", () => {
    expect(teamLedgerType(e({}), you)).toBe("You assigned");
    expect(teamLedgerType(e({ direction: "in" }), you)).toBe("Assigned to you");
    expect(teamLedgerType(e({ type: "takeback", direction: "in" }), you)).toBe("You took back");
    expect(teamLedgerType(e({ type: "takeback", direction: "out" }), you)).toBe("Taken back from you");
    expect(teamLedgerType(e({}), owner)).toBe("Ana Lead assigned");
    expect(teamLedgerType(e({ direction: "in" }), owner)).toBe("Assigned to Ana Lead");
    expect(teamLedgerType(e({ type: "takeback", direction: "in" }), owner)).toBe("Ana Lead took back");
  });

  it("builds the detail, dropping the reason and its colon when there is none", () => {
    expect(teamLedgerDetail(e({}))).toBe("to Priya N.: soak");
    expect(teamLedgerDetail(e({ kind: "team", reason: null }))).toBe("to Priya N. (team tokens)");
    expect(teamLedgerDetail(e({ type: "takeback", direction: "in", reason: "rebalancing" }))).toBe("from Priya N.: rebalancing");
    expect(teamLedgerDetail(e({ type: "expiry", expiry_cause: "role_removed", counterpart: null }))).toBe("manager role removed");
    expect(teamLedgerDetail(e({ type: "expiry", expiry_cause: "month_end", counterpart: null }))).toBe("unassigned team tokens at month end");
    expect(teamLedgerDetail(e({ type: "monthly", first_amount: true, actor_name: "Riley Admin", counterpart: null }))).toBe("first amount, set by Riley Admin");
    expect(teamLedgerDetail(e({ type: "grant", actor_name: "Riley Admin", reason: "top up" }))).toBe("Riley Admin: top up");
  });
});
