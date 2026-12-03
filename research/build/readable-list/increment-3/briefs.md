# Briefs: readable list (slice 6), increment 3

Written on 2026-12-02. The three roles' first briefs are in `../increment-1/briefs.md` and still hold. In a new session, start fresh agents from those first briefs plus the message below.

## Test writer: increment 3

Slice 6 (readable list), increment 3: the status line's new parts at full width (spec 7.3 "Status line"): the row range when the list does not fit, `updated HH:MM`, and `? help` at its end. Criteria (7): S9.18, S9.19, S9.31, S9.21, S9.24, S9.44, S9.45. The keys still scroll by one screen line until slice 9 (the cursor); S9.20 and S9.32, which move the cursor, are not yours. S9.44 needs a cache written by an earlier run on an earlier day of the view's clock. A new file: `internal/app/readable_increment3_acceptance_test.go`. Commit message: "Slice 6, increment 3: acceptance tests for the status line's parts (N)".

## Builder: increment 3

Slice 6, increment 3: make `internal/app/readable_increment3_acceptance_test.go` pass. The status line gains, in the order of 7.3 (D127, D130): after the sort, the row range when the list does not fit (`rows 1–16 of 18 ↓`, rows only, `↑`, `↓` or `↑↓`); after any warning, `updated HH:MM` (the most recent successful fetch among rows and summary entries, a cached one included, `DD/MM` when not from today, absent while there is none); `? help` last. Not yet: what a too-narrow status line leaves out beyond what D95 already does (increment 4). Same rules as your first brief. Commit message: "Slice 6, increment 3: build the status line's parts".

## Verifier: increment 3

Slice 6, increment 3 through the real build: S9.18, S9.19, S9.31, S9.21, S9.24, S9.44, S9.45. Outside the criteria, look at: the row range while scrolling to the end and back, a list exactly as tall as the screen, `updated` across midnight of the machine's clock, `updated` after a failed refresh, the status line during a block, 20 tickers on a short screen. New file: `verification/readable_increment3_verify_test.go`. Same rules as your first brief. Commit message: "Slice 6, increment 3: verify the status line's parts".
