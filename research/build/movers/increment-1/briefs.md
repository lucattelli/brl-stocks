# Briefs: movers (slice 7), increment 1

Written on 2026-12-02. The three roles' first briefs are in `../../readable-list/increment-1/briefs.md` and still hold for slices 6 to 9: the same agents continue. In a new session, start fresh agents from those first briefs plus the message below.

## Test writer: increment 1

A new slice: slice 7 (movers), by `research/build/movers/scope.md`. Increment 1: groups off with `g`, and the mark on the sorted column (spec 7.3 keys table and the paragraph under it; D122, D127h, D130/P66). Criteria (13): S9.8 (reworded: `g` is listed; check the keys listed, not the wording of the up and down keys' action, which changes in slice 9), S9.12, S9.13, S9.14, S9.15, S9.16, S9.17, S9.28, S9.34, S9.40, S9.41, S9.42, S9.43. S9.43 needs a second run of the view on the same folders. Old test to rewrite: S10.3's test (it compares the lines that are not rows before and after `s`, which `CHANGE ▼` now changes, and does not press `g`). A new file: `internal/app/movers_increment1_acceptance_test.go`. Commit message: "Slice 7, increment 1: acceptance tests for groups off and the sort mark (N)".

## Builder: increment 1

Slice 7, increment 1: make `internal/app/movers_increment1_acceptance_test.go` pass. The key `g` turns groups off and on (D122): with groups off, no headers, one list in the current sort, a ticker in two groups twice, rows without a quote last in the whole list, groups on again at the next start (D130/P66); the status line reads `sort: day change · no groups`; `?` lists `g`. The column header marks the sorted column: `CHANGE ▼`, `TICKER ▲`, none in file order (D127h). Not yet: the size of the day change and the flash (increment 2). `print` is unchanged. Same rules as your first brief. Commit message: "Slice 7, increment 1: build groups off and the sort mark".

## Verifier: increment 1

Slice 7, increment 1 through the real build: S9.8, S9.12–S9.17, S9.28, S9.34, S9.40–S9.43. Outside the criteria, look at: `g` with no groups in the config, `g` with only tickers outside groups, `g` while scrolled, `g` then `s` then `g`, the sort mark on a narrow terminal where the change value is dropped, the status line with `· no groups` on a narrow terminal, 20 tickers. New file: `verification/movers_increment1_verify_test.go`. Same rules as your first brief. Commit message: "Slice 7, increment 1: verify groups off and the sort mark".
