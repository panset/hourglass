2026-12-07 started: worktree wt at v1.6.1 (no testenv patch needed: dbPath option exists); recorder written to testdata/upgrade-v1.6.1/
2026-12-07 recorder written (modeled on the v1.1.0 one); first run had the clock ending in October, timeline fixed.
2026-12-07 decision: no testenv patch (v1.6.1 testenv already has dbPath). Root BUILD.bazel exports_files gained the four files.
2026-12-07 recorded twice, diff -r identical; files copied; README written; opened with v1.6.1 store: 8 migrations, none applied, RebuildBalances Changed=0.
2026-12-07 worktree removed; go build and go vet pass. Done.
