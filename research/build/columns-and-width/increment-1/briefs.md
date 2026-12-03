# Briefs: columns and width (slice 8), increment 1

Written on 2026-12-02. The three roles' first briefs are in `../../readable-list/increment-1/briefs.md` and still hold for slices 6 to 9. In a new session, start fresh agents from those first briefs plus the message below.

## Test writer: increment 1

A new slice: slice 8 (columns and width), by `research/build/columns-and-width/scope.md`. Increment 1: the drop order on a narrow terminal and the sparkline's width (spec 7.3 "Narrow terminal", "Name", "Sparkline"; D118, D125, D131/P67; D104 applied to 20). Criteria (11): S1.17, S1.20, S1.21, S1.31, S1.32, S10.8 (reworded), S10.21 (reworded), S10.4 (reworded), S10.24, S10.25, S10.27. The range bar is not built yet (increment 2): this increment's order is name to 12, day low and high, sparkline, name, change value; S1.18 and S1.19 (the bar) are not yours. Replace the old tests of S10.4, S10.8 and S10.21; show S1.6 again with the new order (name it `TestS1_6_Columns_...`). Rows carry a series of more than 20 prices where a width needs the full sparkline. Widths are measured from frames (design, "Styling", "Widths"). A new file: `internal/app/columns_increment1_acceptance_test.go`. Commit message: "Slice 8, increment 1: acceptance tests for the drop order and the sparkline's width (N)".

## Builder: increment 1

Slice 8, increment 1: make `internal/app/columns_increment1_acceptance_test.go` pass. As the width shrinks: the sparkline goes from 20 characters to 10 (D125: 20 only when every column fits at full width with it); the name column goes to 12 in one step (D118, D131); then the day low and high, the sparkline, the name, the change value are dropped, in that order (D118; the range bar of D124 comes in increment 2 and will be dropped first after the name shrinks). A row keeps up to 20 prices of its session where it kept 10 (design, "Twenty prices kept per row", D134); an older cache with 10 still reads. Same rules as your first brief. Commit message: "Slice 8, increment 1: build the drop order and the sparkline's width".

## Verifier: increment 1

Slice 8, increment 1 through the real build: S1.17, S1.20, S1.21, S1.31, S1.32, S10.4, S10.8, S10.21, S10.24, S10.25, S10.27, with the stand-in serving series of more than 20 prices. Outside the criteria, look at: every width from 160 down to 20 (what each step drops), a resize back up, a cache written by the old build with 10 prices (`git stash` is not yours: build the old binary from the commit before this increment's build into a temporary folder), names all shorter than 12, 20 tickers. Bring up to date any old check that asserts the old drop order or a 10-character sparkline at full width. New file: `verification/columns_increment1_verify_test.go`. Same rules as your first brief. Commit message: "Slice 8, increment 1: verify the drop order and the sparkline's width".
