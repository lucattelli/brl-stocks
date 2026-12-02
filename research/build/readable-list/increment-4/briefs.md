# Briefs: readable list (slice 6), increment 4

Written on 2026-12-02. The three roles' first briefs are in `../increment-1/briefs.md` and still hold. Increment 4 lands in the same pull request as increment 3: increment 3's longer status line drops the sort (D95) on screens where increment 4's order would keep it, so increment 3 alone would leave three old checks failing. Its tests are still written before its build.

## Test writer: increment 4

Slice 6 (readable list), increment 4: what a status line too wide for the screen leaves out (spec 7.3 "Status line", D127i, D131/P70): in this order the help hint, `updated`, the sort, the row range; market states, warnings and the time of the next attempt stay; the sort is left out before a warning is cut. Criteria (8): S9.22, S9.23, S9.29, S9.30, S9.33, S9.46, S12.7, S12.8 (S12.7 and S12.8 reworded: replace their old tests). Increment 3's parts are built (row range, `updated`, `? help`). Widths are measured from frames (design, "Styling", "Widths"). A new file: `internal/app/readable_increment4_acceptance_test.go`. Commit message: "Slice 6, increment 4: acceptance tests for a narrow status line (N)".

## Builder: increment 4

Slice 6, increment 4: make `internal/app/readable_increment4_acceptance_test.go` pass. A status line too wide leaves out, in this order: `? help`, `updated`, the sort, the row range; market states, warnings and the next attempt stay; the sort goes before a warning is cut (D95, D127i, D131). Same rules as your first brief. Commit message: "Slice 6, increment 4: build a narrow status line".

## Verifier: increments 3 and 4

Slice 6, increments 3 and 4 through the real build: S9.18, S9.19, S9.31, S9.21, S9.24, S9.44, S9.45 (the status line's parts) and S9.22, S9.23, S9.29, S9.30, S9.33, S9.46, S12.7, S12.8 (a narrow status line). Outside the criteria, look at: the row range while scrolling to the end and back, a list exactly as tall as the screen, `updated` after a failed refresh, the status line during a block, 20 and 25 tickers on a short screen, every width from 120 down to 20 columns. Bring up to date any old check that a decided change of these increments makes wrong. New file: `verification/readable_increment3_verify_test.go`. Same rules as your first brief. Commit message: "Slice 6, increments 3 and 4: verify the status line".
