#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Seeds the Northwind dummy organization through Hourglass's real API.

Called by dev-org.sh after it has checked that the target is its own compose
stack. Safe to run again: every step looks at the current state first.
Standard library only. Development only (dev-only passwords).
"""
import html, http.client, json, re, sys, urllib.parse

BASE = sys.argv[1] if len(sys.argv) > 1 else "http://localhost:8090"
ADMIN_USER = "admin"
ADMIN_PASSWORD_INITIAL = "dev-only-not-a-secret"     # compose HOURGLASS_ADMIN_PASSWORD
ADMIN_PASSWORD = "dev-only-northwind-admin"          # set at the forced first change
TAG = "Northwind demo: "                            # marks the seed's own ledger reasons

# username, display name, roles, manager's username (None: reports to nobody)
PEOPLE = [
    ("carla", "Carla Senior", ["manager"], None),
    ("ana",   "Ana Lead",     ["manager", "developer"], "carla"),
    ("ben",   "Ben Lead",     ["manager"], "carla"),
    ("dana",  "Dana Dev",     ["developer"], "carla"),
    ("priya", "Priya N.",     ["developer"], "ana"),
    ("sam",   "Sam Lee",      ["developer"], "ana"),
    ("omar",  "Omar Reyes",   ["developer"], "ana"),
    ("mei",   "Mei Tanaka",   ["developer"], "ben"),
    ("luis",  "Luis Ortega",  ["developer"], "ben"),
    ("nina",  "Nina Park",    ["developer"], "ben"),
    ("tom",   "Tom K.",       ["developer"], None),
]
MONTHLY = {"carla": 1000, "ana": 500, "ben": 300}      # monthly team tokens
HOLDS = {"omar": "lab-05", "priya": "lab-03", "mei": "lab-01"}  # xl, large, medium
EMAIL = lambda u: f"{u}@northwind.example"


def die(msg):
    print(f"seed: {msg}", file=sys.stderr)
    sys.exit(1)


class Browser:
    """One signed-in person. Keeps cookies by host itself, follows no redirect."""

    def __init__(self):
        self.jars = {}
        self.csrf = None

    def raw(self, method, url, body=None, headers=None, form=None):
        u = urllib.parse.urlsplit(url)
        host = u.netloc
        hdr = {"Host": host}
        hdr.update(headers or {})
        jar = self.jars.setdefault(host, {})
        if jar:
            hdr["Cookie"] = "; ".join(f"{k}={v}" for k, v in jar.items())
        data = None
        if form is not None:
            data = urllib.parse.urlencode(form).encode()
            hdr["Content-Type"] = "application/x-www-form-urlencoded"
        elif body is not None:
            data = json.dumps(body).encode()
            hdr["Content-Type"] = "application/json"
        conn = http.client.HTTPConnection("127.0.0.1", u.port or 80, timeout=60)
        path = u.path + ("?" + u.query if u.query else "")
        conn.request(method, path or "/", data, hdr)
        r = conn.getresponse()
        payload = r.read()
        for k, v in r.getheaders():
            if k.lower() == "set-cookie":
                name, _, rest = v.partition("=")
                val = rest.split(";")[0]
                if "max-age=0" in v.lower() or val == "":
                    jar.pop(name, None)
                else:
                    jar[name] = val
        conn.close()
        return r.status, dict((k.lower(), v) for k, v in r.getheaders()), payload

    def api(self, method, path, body=None, ok=(200, 201, 204)):
        h = {"X-CSRF-Token": self.csrf} if self.csrf and method != "GET" else {}
        st, _, pl = self.raw(method, BASE + path, body, h)
        j = json.loads(pl) if pl else None
        if st not in ok:
            die(f"{method} {path} -> {st} {pl[:300]!r}")
        return j

    def try_api(self, method, path, body=None):
        h = {"X-CSRF-Token": self.csrf} if self.csrf and method != "GET" else {}
        st, _, pl = self.raw(method, BASE + path, body, h)
        return st, (json.loads(pl) if pl else None)

    def refresh_session(self):
        self.csrf = self.api("GET", "/api/v1/session")["csrf_token"]
        return self.api("GET", "/api/v1/session")

    # --- sign in ---
    def local_admin(self):
        for pw in (ADMIN_PASSWORD, ADMIN_PASSWORD_INITIAL):
            st, _, pl = self.raw("POST", BASE + "/auth/local",
                                 {"username": ADMIN_USER, "password": pw})
            if st == 200:
                s = json.loads(pl)
                self.csrf = s["csrf_token"]
                if s["must_change_password"] or pw != ADMIN_PASSWORD:
                    s = self.api("POST", "/auth/local/password",
                                 {"current_password": pw, "new_password": ADMIN_PASSWORD})
                    self.csrf = s["csrf_token"]
                    print(f"  admin: password changed from the initial value to the dev-only one")
                return s
            if st == 429:
                die("local admin sign-in is rate limited; wait 15 minutes")
        die("cannot sign in as the local admin with either known dev password "
            "(was its password changed by hand? run `dev-org.sh reset`)")

    def sso(self, username):
        st, h, _ = self.raw("GET", BASE + "/auth/oidc/start")
        if st != 302:
            die(f"/auth/oidc/start -> {st}")
        loc = h["location"]
        for _ in range(8):
            st, h, pl = self.raw("GET", loc)
            if st in (301, 302, 303):
                loc = urllib.parse.urljoin(loc, h["location"])
                continue
            break
        m = re.search(r'<form[^>]*id="kc-form-login"[^>]*action="([^"]+)"', pl.decode())
        if not m:
            m = re.search(r'action="([^"]+login-actions/authenticate[^"]*)"', pl.decode())
        if not m:
            die(f"no Keycloak login form for {username} (status {st})")
        action = html.unescape(m.group(1))
        st, h, pl = self.raw("POST", action, form={
            "username": username, "password": f"dev-only-{username}", "credentialId": ""})
        if st != 302:
            die(f"Keycloak refused {username}'s dev password (status {st})")
        loc = h["location"]
        if not loc.startswith(BASE):
            die(f"unexpected redirect after login: {loc[:80]}")
        st, h, _ = self.raw("GET", loc)
        if st != 302 or "auth_error" in h.get("location", ""):
            die(f"callback for {username} failed: {h.get('location')}")
        s = self.refresh_session()
        return s


def main():
    # 1. admin
    admin = Browser()
    admin.local_admin()
    print("admin: signed in")

    # 1b. a one-minute poll, so the burn rates show within a minute of a hold
    st = admin.api("GET", "/api/v1/admin/settings")["settings"]
    if st["poll_interval"] != "1m":
        st["poll_interval"] = "1m"
        admin.api("PUT", "/api/v1/admin/settings", st)
        print("  poll interval set to 1m")

    # 2. pre-approve (or fix roles of) the cast, then sign everyone in through OIDC
    users = {u["email"]: u for u in admin.api("GET", "/api/v1/admin/users")["users"]}
    need = {}
    for uname, _, roles, _ in PEOPLE:
        u = users.get(EMAIL(uname))
        if u is None or sorted(u["roles"]) != sorted(roles):
            need.setdefault(tuple(sorted(roles)), []).append(EMAIL(uname))
    for roles, emails in need.items():
        fresh = [e for e in emails if e not in users]
        if fresh:
            admin.api("POST", "/api/v1/admin/preapprovals", {"emails": fresh, "roles": list(roles)})
            print(f"  pre-approved {len(fresh)} with roles {list(roles)}")
    sess, ids = {}, {}
    for uname, display, roles, _ in PEOPLE:
        b = Browser()
        s = b.sso(uname)
        sess[uname], ids[uname] = b, s["user_id"]
        if sorted(s["roles"]) != sorted(roles):                 # known user, wrong roles
            admin.api("PUT", f"/api/v1/admin/users/{ids[uname]}/roles", {"roles": roles})
            sess[uname] = b = Browser()
            b.sso(uname)
    print(f"signed in {len(PEOPLE)} people through Keycloak")

    # 3. hierarchy
    users = {u["email"]: u for u in admin.api("GET", "/api/v1/admin/users")["users"]}
    moved = 0
    for uname, _, _, mgr in PEOPLE:
        u = users[EMAIL(uname)]
        cur = (u.get("manager") or {}).get("id")
        want = ids[mgr] if mgr else None
        if cur != want:
            admin.api("PUT", f"/api/v1/admin/users/{ids[uname]}/manager",
                      {"manager_id": want, "expected_manager_id": cur})
            moved += 1
    print(f"hierarchy: {moved} change(s)")

    # 4. monthly team tokens
    for uname, amount in MONTHLY.items():
        u = users[EMAIL(uname)]
        t = u.get("team") or {}
        if not (t.get("monthly_set") and t.get("monthly_next_tokens") == amount):
            admin.api("PUT", f"/api/v1/admin/teams/{ids[uname]}/monthly-tokens", {"amount_tokens": amount})
            print(f"  monthly team tokens for {uname}: {amount}")

    # 5. holds (so burning now and projected run-out are live)
    setups = admin.api("GET", "/api/v1/setups")
    setups = setups.get("setups", setups) if isinstance(setups, dict) else setups
    by_name = {s["name"]: s for s in setups}
    for uname, sname in HOLDS.items():
        holds = sess[uname].api("GET", "/api/v1/me/holds")
        holds = holds.get("holds", holds) if isinstance(holds, dict) else holds
        if any(h["active"] for h in holds):
            continue
        sess[uname].api("POST", f"/api/v1/setups/{by_name[sname]['id']}/acquire")
        print(f"  {uname} acquired {sname}")

    # 6. ledger moves; each is skipped when its tagged entry is already there
    def has_entry(b, path, reason):
        es = b.api("GET", path)["entries"]
        return any((e.get("reason") or "") == TAG + reason for e in es)

    def grant(uname, amount, reason):
        if not has_entry(sess[uname], "/api/v1/me/ledger", reason):
            admin.api("POST", f"/api/v1/admin/users/{ids[uname]}/grants",
                      {"amount_tokens": amount, "reason": TAG + reason})
            print(f"  grant {amount} to {uname}")

    def assign(mgr, to, kind, amount, reason):
        if not has_entry(sess[mgr], "/api/v1/team/ledger", reason):
            sess[mgr].api("POST", "/api/v1/team/assignments",
                          {"user_id": ids[to], "kind": kind, "amount_tokens": amount, "reason": TAG + reason})
            print(f"  {mgr} assigned {amount} {kind} to {to}")

    grant("omar", -280, "Omar is close to running out")
    assign("carla", "ana", "team", 200, "team tokens for Ana's sprint")
    assign("carla", "dana", "own", 100, "release week")
    assign("ana", "priya", "own", 80, "soak test")
    assign("ana", "sam", "own", 50, "perf run")
    assign("ben", "mei", "own", 60, "migration rehearsal")
    if not has_entry(sess["ana"], "/api/v1/team/ledger", "rebalancing"):
        sess["ana"].api("POST", "/api/v1/team/takebacks",
                        {"user_id": ids["priya"], "kind": "own", "amount_tokens": 30,
                         "reason": TAG + "rebalancing"})
        print("  ana took back 30 from priya")

    # 7. proof: the team views as each manager
    print("proof:")
    for uname in ("carla", "ana", "ben"):
        t = sess[uname].api("GET", "/api/v1/team")
        depths = sorted({m["depth"] for m in t["members"]})
        print(f"  {uname}: {len(t['members'])} people, depth levels {depths}, "
              f"team tokens left {t['team_tokens'].get('left_tokens', t['team_tokens'])}")
    tom_team = [u for u in ("carla", "ana", "ben")
                if any(m["id"] == ids["tom"] for m in sess[u].api("GET", "/api/v1/team")["members"])]
    print(f"  tom is in {len(tom_team)} manager team(s)")


if __name__ == "__main__":
    main()
