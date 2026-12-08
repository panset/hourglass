2026-12-07 22:44:00 started; baseline git status 565 lines sha b3f5b9d7; starting ci.sh
2026-12-07 22:45:48 ci.sh exit 0: 41/41 bazel test targets pass (19 executed, 22 cached), gazelle diff clean. Starting e2e both on 28xxx ports
2026-12-07 22:51:01 UI typecheck exit 0 (admin-users/index.tsx:128 clean), vitest 31 files 494 tests pass; schema.gen.ts in sync with openapi.yaml.
2026-12-07 22:51:01 D4 helper checked in node over 15 zones: right for UTC-11..UTC+12; wrong (Dec 31 / Jun 30) for UTC+13/+14 incl. Pacific/Auckland in January (NZDT), Chatham, Tonga, Apia, Kiritimati; wrong (Jan 2) for UTC-12. Browser zone irrelevant (tests pass under TZ Tokyo/Honolulu/Kiritimati).
2026-12-07 22:51:01 D1: temp API test (raw bodies of /team, /team/ledger, rollup=day, /me, /me/ledger for Ana and Eli) pass; only admin named via non-transfer rows; admin writers all AccessAdmin.
2026-12-07 22:51:01 D2: variants (removed/restored twice, assign-remove-restore-assign, both modes, own two resets) pass. NEW: removal with nothing left and no monthly row writes no expiry marker -> Carla takes back admin's fresh credit (ledger + API, shown max 50 = write 201).
2026-12-07 22:51:01 go test ./... (skip RV20): 855 top + 1237 sub pass, 0 fail; UPG/compat tests pass; compat test and fixture unchanged since 20:06 (11 additive fields).
2026-12-07 22:51:01 Breaks: D1 (teamSight true) -> MGR10 red; D2 (liveTransfer 1=1) -> ledger MGR7 x2 + api MGR7 red; both restored, sha identical.
2026-12-07 22:51:01 D10 config-only keeps e2e/out/integration marker. D7 no shm/wal/pycache in status. Names: the standing local instance is named only in .orchestrator/manager-roles notes; temp tests moved to task folder as .txt. Next: wait for e2e.
2026-12-07 23:24:13 e2e both exit 0 (bundled+split: acceptance 18, managers 10 each; M2b passed unchanged). Docker baseline restored; :dev tags reloaded by load-images (hourglass:dev same id). Wrote REVERIFY.md, RESULT.md. Done.
