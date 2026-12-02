# Briefs: readable list (slice 6), increment 2

Written on 2026-12-01. The three roles' first briefs are in `../increment-1/briefs.md` and still hold. In a new session, start fresh agents from those first briefs plus the message below.

## Test writer: increment 2

Slice 6 (readable list), increment 2: dim text, yellow, the dots before the market states, and no styling with `NO_COLOR` (spec 7.3 "Styling", "Closed market", "Error line"). Criteria (10): S16.3 (reworded: on both surfaces, `NO_COLOR` set: no colour codes and no bold, dim or reverse text; give it a view test and a `print` test), S16.5, S16.19, S16.20, S16.21, S16.14, S16.15, S16.25, S5.5 (reworded: now `[view]` only), S5.18. A new file: `internal/app/readable_increment2_acceptance_test.go`. Since increment 1, a group header's name is bold and its counts coloured (zero counts uncoloured); your S16.3 tests should include groups, so that they would catch that styling under `NO_COLOR`. Commit message: "Slice 6, increment 2: acceptance tests for dim text, yellow and the market dots (N)".

## Builder: increment 2

Slice 6, increment 2: make `internal/app/readable_increment2_acceptance_test.go` pass. In the view on a terminal: the column header, each row's currency symbol, its name and its quote time dim (D127); the error line yellow (D127); the market states with `●` (green) for open and `○` (no colour, not dim) otherwise, `○` for unknown (D127, D130, D131); nothing styled with `NO_COLOR` (D116). `print` keeps its last line as `B3 open · US closed`, without dots (7.4). Not yet: the stale mark's yellow (slice 8), the row range, `updated` and `? help` (increments 3 and 4). Same rules as your first brief. Commit message: "Slice 6, increment 2: build dim text, yellow and the market dots".

## Verifier: increment 2

Slice 6, increment 2 through the real build: S16.3 (view and `print`), S16.5, S16.19–S16.21, S16.14, S16.15, S16.25, S5.5, S5.18, reading each cell's attributes through the terminal emulator. Outside the criteria, look at: dim text on a row that is not found or has no data yet, the error line on a narrow terminal, the dots when a market is unknown, `NO_COLOR` with every kind of line on screen, the status line's width with the dots. Bring up to date any old check that asserts `B3 open · US closed` in the view (D127). New file: `verification/readable_increment2_verify_test.go`. Same rules as your first brief. Commit message: "Slice 6, increment 2: verify dim text, yellow and the market dots".
