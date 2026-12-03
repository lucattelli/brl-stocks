# Briefs: the cursor row and closed rows (slice 9), increment 3

Written on 2026-12-02. The three roles' first briefs are in `../../readable-list/increment-1/briefs.md` and still hold. Increment 2 needed no build (its 4 tests passed on increment 1's build, each shown failing); increments 2 and 3 share one PR and one verification run (see `../increment-2/briefs.md`, "Verifier: increments 2 and 3").

## Test writer: increment 3

Slice 9, increment 3: the cursor stays on its ticker (spec 7.3 "Margin and cursor row"; D128). Criteria (5): S9.27, S9.35, S9.36, S9.38, S9.39. S9.36 and S9.38 save the config while the view is open (the files rule of the boundary's "Time"); S9.39 needs a refresh that changes the order by day change. Increment 1's build may already do much of this: every test that passes at once needs a shown failure on a changed given, or a note that only a product change could show it. A new file: `internal/app/cursor_increment3_acceptance_test.go`. Commit message: "Slice 9, increment 3: acceptance tests for the cursor staying on its ticker (N)".

## Builder: increment 3

Slice 9, increment 3: make `internal/app/cursor_increment3_acceptance_test.go` pass, if anything fails. Same rules as your first brief. Commit message: "Slice 9, increment 3: build the cursor staying on its ticker".
