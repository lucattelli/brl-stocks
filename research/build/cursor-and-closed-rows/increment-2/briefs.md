# Briefs: the cursor row and closed rows (slice 9), increment 2

Written on 2026-12-02. The three roles' first briefs are in `../../readable-list/increment-1/briefs.md` and still hold. In a new session, start fresh agents from those first briefs plus the message below.

## Test writer: increment 2

Slice 9, increment 2: the cursor and the scrolling list (spec 7.3 "Margin and cursor row", "Status line"; D121, D127a). Criteria (4): S1.30, S2.4 (reworded), S9.20, S9.32. The list scrolls to keep the cursor row in sight; the row range follows. Replace the old test of S2.4 (it scrolled with the down key until the first row on screen changed; that still works, but the criterion now names the cursor). A new file: `internal/app/cursor_increment2_acceptance_test.go`. Commit message: "Slice 9, increment 2: acceptance tests for the cursor and the scrolling list (N)".

## Builder: increment 2

Slice 9, increment 2: make `internal/app/cursor_increment2_acceptance_test.go` pass. The list scrolls to keep the cursor row in sight (D121), the summary line fixed (D11), the row range following (D127a). Same rules as your first brief. Commit message: "Slice 9, increment 2: build the cursor and the scrolling list".

## Verifier: increments 2 and 3

Slice 9, increments 2 and 3 through the real build: S1.30, S2.4, S9.20, S9.32 (the scrolling list) and S9.27, S9.35, S9.36, S9.38, S9.39 (the cursor stays on its ticker). Outside the criteria, look at: the cursor at the last row of a long list after a resize to a shorter screen, a config saved with the cursor's ticker moved to another group, a refresh that reorders while groups are off, 20 tickers. New file: `verification/cursor_increment2_verify_test.go`. Same rules as your first brief. Commit message: "Slice 9, increments 2 and 3: verify the scrolling list and the cursor's ticker".
