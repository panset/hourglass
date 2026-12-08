#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Grows the Northwind dummy organization to a scale-test shape.

Target: Carla Senior has four managers under her (Ana Lead, Ben Lead and two
new ones); each of the four has 20 direct reports who are developers. People
already there are never moved: only missing people are added. Everything goes
through Hourglass's real API and the dev-org Keycloak admin API (port 8095),
so every new person can sign in with "Sign in with SSO" (password
dev-only-<user name>). Declarative and repeatable: a second run reports 0
changes. Development only. Standard library only. Called by dev-org.sh, which
has checked that the targets are this stack's own containers.

    scale.py <hourglass url> <keycloak url>            grow to the target
    scale.py <hourglass url> <keycloak url> --list [--all]   sign-in list
"""
import importlib.util, json, sys

sys.dont_write_bytecode = True
HERE = __file__.rsplit("/", 1)[0] if "/" in __file__ else "."
BASE = sys.argv[1]
KC = sys.argv[2]
sys.argv = [sys.argv[0], BASE] + sys.argv[3:]
_spec = importlib.util.spec_from_file_location("seed", HERE + "/seed.py")
seed = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(seed)
Browser, EMAIL, die = seed.Browser, seed.EMAIL, seed.die

TAG = "Northwind scale: "
KC_ADMIN, KC_ADMIN_PASSWORD = "admin", "dev-only-not-a-secret"   # compose KC_BOOTSTRAP_ADMIN_*
PER_MANAGER = 20

# Two fixed lists, no randomness. Person k is FIRST[k] with LAST[(k * 7) % len(LAST)].
FIRST = """Aiko Arjun Astrid Bruno Camila Chen Cleo Darius Delia Dmitri Elena Emeka Esme Farid Fiona
Gael Greta Hana Hugo Idris Imani Ingrid Jamal Jonas Junko Kofi Kira Lars Leila Mateo Maya Milan
Naomi Nikhil Noor Oskar Odile Paulo Petra Quentin Rania Rohan Rosa Saanvi Soren Stella Tariq Tessa
Theo Uma Ulrich Vera Viktor Wanjiru Wen Xavier Yara Yusuf Zainab Zoe Abel Beatrix Cyrus Dalia Enzo
Freya Gus Hiro Iris Jun Kai Lena Marek Nadia Otis Pia Rafa Sana Tove Vik Wes Yuki Zane Anil Bea
Cato Dev Eli Faye Gita Hal Ivo Jada Kemal Lior Mira Nuno Orla Pavel Ruth Sven Tia""".split()
LAST = """Abara Berg Castillo Dubois Eriksen Fontaine Garza Haddad Ito Jovanovic Kowalski Lindqvist Moreau
Nakamura Okafor Petrov Quinn Rinaldi Sato Takeda Ueda Varga Weiss Xu Yilmaz Zielinski Alvarez Brandt
Costa Demir Evans Farah Gomez Hoshino Ivanova Jensen Khan Lopez Mensah Novak Olsen Patel""".split()
BLOCK = 24                                   # candidate names per manager (20 needed, a few spare)
NEW_MANAGERS = (96, 97)                      # FIRST indexes; display "<First> Lead"
EXISTING = {"carla", "ana", "ben", "dana", "priya", "sam", "omar", "mei", "luis", "nina", "tom", "admin"}
assert len(FIRST) == len(set(FIRST)) >= 98 and len(LAST) == len(set(LAST))
for _w in FIRST + LAST:
    assert not any(bad in _w.lower() for bad in ("manager", "admin", "lead")), _w
assert not {f.lower() for f in FIRST} & EXISTING


def person(k):
    return FIRST[k].lower(), f"{FIRST[k]} {LAST[(k * 7) % len(LAST)]}", FIRST[k], LAST[(k * 7) % len(LAST)]


NEW_MGR = [(person(k)[0], f"{FIRST[k]} Lead", FIRST[k]) for k in NEW_MANAGERS]
# manager username -> candidate developer names (user name, display, first, last)
BLOCKS = {"ana": [person(i) for i in range(0, 24)],
          "ben": [person(i) for i in range(24, 48)],
          NEW_MGR[0][0]: [person(i) for i in range(48, 72)],
          NEW_MGR[1][0]: [person(i) for i in range(72, 96)]}
MONTHLY = {NEW_MGR[0][0]: 400, NEW_MGR[1][0]: 250}          # new managers' monthly team tokens
CARLA_TO = {NEW_MGR[0][0]: 120, NEW_MGR[1][0]: 90}          # Carla's team tokens to them
THIRD = [10, 20, 30, 15, 25, 35, 20]                        # tokens a manager gives, cycled
# Block position -> tokens left after an admin grant; two near zero, some low, one topped up.
GRANTS = {"ana": {1: 4, 4: 18, 10: 60, 13: 150}, "ben": {1: 8, 4: 30, 10: 90, 13: 450},
          NEW_MGR[0][0]: {1: 3, 4: 25, 10: 70, 13: 200}, NEW_MGR[1][0]: {1: 9, 4: 40, 10: 110, 13: 400}}
changes = 0


def note(msg):
    print("  " + msg)


def change(msg):
    global changes
    changes += 1
    note(msg)


def kc_token():
    st, _, pl = Browser().raw("POST", KC + "/realms/master/protocol/openid-connect/token", form={
        "grant_type": "password", "client_id": "admin-cli",
        "username": KC_ADMIN, "password": KC_ADMIN_PASSWORD})
    if st != 200:
        die(f"Keycloak admin token request -> {st}")
    return json.loads(pl)["access_token"]


def kc_ensure(username, first, last):
    """Creates the Keycloak user when it does not exist. True when created."""
    b, auth = Browser(), {"Authorization": "Bearer " + kc_token()}
    st, _, pl = b.raw("GET", f"{KC}/admin/realms/hourglass/users?username={username}&exact=true", headers=auth)
    if st != 200:
        die(f"Keycloak user lookup -> {st}")
    if json.loads(pl):
        return False
    st, _, pl = b.raw("POST", f"{KC}/admin/realms/hourglass/users", headers=auth, body={
        "username": username, "enabled": True, "emailVerified": True, "email": EMAIL(username),
        "firstName": first, "lastName": last,
        "credentials": [{"type": "password", "value": f"dev-only-{username}", "temporary": False}]})
    if st != 201:
        die(f"Keycloak refused to create {username}: {st} {pl[:200]!r}")
    return True


def users_by_email(admin):
    us = admin.api("GET", "/api/v1/admin/users")["users"]
    return {u["email"]: u for u in us}, us


def mgr_id(u):
    return (u.get("manager") or {}).get("id")


def ensure_person(admin, users, username, display, first, last, roles):
    """Makes the person exist in Keycloak and in Hourglass (signed in once). Returns the user."""
    u = users.get(EMAIL(username))
    if u is not None:
        return u
    if kc_ensure(username, first, last):
        note(f"keycloak user {username} created")
    st, _ = admin.try_api("POST", "/api/v1/admin/preapprovals", {"emails": [EMAIL(username)], "roles": roles})
    if st not in (200, 201, 204, 409):
        die(f"pre-approval for {username} -> {st}")
    s = Browser().sso(username)
    u = {"id": s["user_id"], "email": EMAIL(username), "display_name": s.get("display_name") or display,
         "roles": s["roles"], "manager": None, "balance_tokens": None}
    users[EMAIL(username)] = u
    change(f"signed in {username} ({display}) {roles}")
    return u


def place(admin, u, mgr, label):
    if mgr_id(u) == mgr["id"]:
        return
    admin.api("PUT", f"/api/v1/admin/users/{u['id']}/manager",
              {"manager_id": mgr["id"], "expected_manager_id": mgr_id(u)})
    u["manager"] = {"id": mgr["id"]}
    change(f"{label} now reports to {mgr['display_name']}")


def devs_under(users, mid):
    return [u for u in users.values() if mgr_id(u) == mid and "developer" in u["roles"]]


def has_entry(b, path, reason):
    return any((e.get("reason") or "") == TAG + reason for e in b.api("GET", path)["entries"])


SMALL = 12      # up to this many people, everyone is printed in full


def compact_list(admin, show_all):
    """The sign-in list, read from the running stack: who reports to whom, roles,
    user name, password pattern. Managers in full, one line per team, --all for everyone."""
    users, us = users_by_email(admin)
    people = [u for u in us if u["roles"] != ["admin"]]
    byid = {u["id"]: u for u in people}
    uname = lambda u: u["email"].split("@")[0]
    mgr_name = lambda u: byid[mgr_id(u)]["display_name"] if mgr_id(u) in byid else "-"
    is_mgr = lambda u: "manager" in u["roles"]
    full = len(people) <= SMALL or show_all
    print(f"\nSign-in list, read from the running stack ({len(people)} people; password is dev-only-<user name>):")

    def row(u):
        print(f"  {u['display_name']:<16} {' + '.join(sorted(u['roles'], reverse=True)):<20} "
              f"reports to {mgr_name(u):<14} user name {uname(u):<10} password dev-only-{uname(u)}")

    managers = sorted([u for u in people if is_mgr(u)], key=lambda u: (mgr_id(u) is not None, u["display_name"]))
    for u in managers:
        row(u)
    for m in managers:
        ds = sorted([u for u in people if mgr_id(u) == m["id"] and not is_mgr(u)], key=lambda u: u["email"])
        if not ds:
            continue
        if full:
            for u in ds:
                row(u)
        else:
            names = [uname(u) for u in ds]
            if len(names) <= 3:
                print(f"  {m['display_name']}'s {len(ds)} developer{'s' if len(ds) != 1 else ''}: user names {', '.join(names)}")
                continue
            print(f"  {m['display_name']}'s {len(ds)} developer{'s' if len(ds) != 1 else ''}: user names {names[0]} ... {names[-1]} "
                  f"(first name in lower case), e.g. {', '.join(names[:3])}")
    loose = sorted([u for u in people if not is_mgr(u) and mgr_id(u) not in byid], key=lambda u: u["email"])
    for u in loose:
        row(u)


def main():
    show_all = "--all" in sys.argv
    admin = Browser()
    admin.local_admin()
    if "--list" in sys.argv:
        compact_list(admin, show_all)
        return
    users, _ = users_by_email(admin)
    for need in ("carla", "ana", "ben"):
        if EMAIL(need) not in users:
            die(f"{need} is not there yet; run `dev-org.sh seed` first")
    carla = users[EMAIL("carla")]
    print("scale: Carla Senior gets four managers with 20 developers each")

    # 1. the managers: two new ones under Carla; the four teams filled to 20
    mgrs = [users[EMAIL("ana")], users[EMAIL("ben")]]
    for uname, display, first in NEW_MGR:
        u = ensure_person(admin, users, uname, display, first, "Lead", ["manager"])
        place(admin, u, carla, display)
        mgrs.append(u)
    mname = ["ana", "ben"] + [m[0] for m in NEW_MGR]
    for uname, m in zip(mname, mgrs):
        have = devs_under(users, m["id"])
        if len(have) > PER_MANAGER:
            note(f"{uname}: {len(have)} developers already (more than {PER_MANAGER}); left as is")
            continue
        missing = PER_MANAGER - len(have)
        for cand, display, first, last in BLOCKS[uname]:
            if missing <= 0:
                break
            u = users.get(EMAIL(cand))
            if u is None:
                u = ensure_person(admin, users, cand, display, first, last, ["developer"])
            if mgr_id(u) is None and u["roles"] == ["developer"]:
                place(admin, u, m, display)
                missing -= 1
        if missing > 0:
            die(f"{uname}: cannot fill the team (candidate names used up)")

    # 2. numbers: monthly team tokens, then Carla's team tokens to the new managers
    users, _ = users_by_email(admin)
    for uname, amount in MONTHLY.items():
        t = users[EMAIL(uname)].get("team") or {}
        if not (t.get("monthly_set") and t.get("monthly_next_tokens") == amount):
            admin.api("PUT", f"/api/v1/admin/teams/{users[EMAIL(uname)]['id']}/monthly-tokens", {"amount_tokens": amount})
            change(f"monthly team tokens for {uname}: {amount}")
    sess = {}

    def session(uname):
        if uname not in sess:
            sess[uname] = Browser()
            sess[uname].sso(uname)
        return sess[uname]

    for uname, amount in CARLA_TO.items():
        reason = f"team tokens for {uname}'s new team"
        if not has_entry(session("carla"), "/api/v1/team/ledger", reason):
            session("carla").api("POST", "/api/v1/team/assignments", {
                "user_id": users[EMAIL(uname)]["id"], "kind": "team", "amount_tokens": amount, "reason": TAG + reason})
            change(f"carla assigned {amount} team tokens to {uname}")

    # 3. admin grants: some low balances, two near zero
    users, _ = users_by_email(admin)
    for uname, m in zip(mname, mgrs):
        for pos, left in GRANTS[uname].items():
            cand = BLOCKS[uname][pos][0]
            u = users.get(EMAIL(cand))
            if u is None or mgr_id(u) != m["id"]:
                continue
            reason = f"balance set for {cand}"
            if not has_entry(session(cand), "/api/v1/me/ledger", reason):
                amount = round(left - float(u["balance_tokens"] or 0), 3)
                admin.api("POST", f"/api/v1/admin/users/{u['id']}/grants", {"amount_tokens": amount, "reason": TAG + reason})
                change(f"grant {amount} to {cand} (about {left} left)")

    # 4. each manager gives tokens to roughly a third of their people
    users, _ = users_by_email(admin)
    for uname, m in zip(mname, mgrs):
        n = 0
        for pos, (cand, *_r) in enumerate(BLOCKS[uname]):
            u = users.get(EMAIL(cand))
            if pos % 3 or u is None or mgr_id(u) != m["id"]:
                continue
            amount = THIRD[n % len(THIRD)]
            n += 1
            reason = f"top-up for {cand}"
            b = session(uname)
            if has_entry(b, "/api/v1/team/ledger", reason):
                continue
            left = b.api("GET", "/api/v1/team")["team_tokens"].get("left_tokens", 0)
            if left < amount:
                note(f"{uname}: only {left} team tokens left, skipped {amount} for {cand}")
                continue
            b.api("POST", "/api/v1/team/assignments", {"user_id": u["id"], "kind": "own", "amount_tokens": amount, "reason": TAG + reason})
            change(f"{uname} assigned {amount} to {cand}")

    # 5. one new hold per free setup, spread across the four teams
    setups = admin.api("GET", "/api/v1/setups")["setups"]
    free = [s for s in setups if s["state"] == "free"]
    users, _ = users_by_email(admin)
    rot = 2                                   # start with the new teams
    for s in free:
        placed = False
        for step in range(4):
            uname = mname[(rot + step) % 4]
            for pos, (cand, *_r) in enumerate(BLOCKS[uname]):
                u = users.get(EMAIL(cand))
                if pos % 3 or u is None or mgr_id(u) != mgrs[mname.index(uname)]["id"]:
                    continue
                b = session(cand)
                holds = b.api("GET", "/api/v1/me/holds")
                holds = holds.get("holds", holds) if isinstance(holds, dict) else holds
                if any(h["active"] for h in holds):
                    continue
                st, _ = b.try_api("POST", f"/api/v1/setups/{s['id']}/acquire")
                if st in (200, 201, 204):
                    change(f"{cand} (team of {uname}) acquired {s['name']}")
                    placed = True
                    break
            if placed:
                break
        rot += 1
        if not placed:
            note(f"no one could acquire {s['name']}")

    # 6. proof
    users, us = users_by_email(admin)
    print("proof:")
    for uname, m in zip(mname, mgrs):
        print(f"  {m['display_name']}: {len(devs_under(users, m['id']))} direct developer reports")
    t = session("carla").api("GET", "/api/v1/team")
    print(f"  carla's team: {len(t['members'])} people")
    print(f"scale: {changes} change(s)")


if __name__ == "__main__":
    main()
