# Test report: slice 9, increment 2 (the cursor and the scrolling list)

## The test writer's summary (unedited)

I wrote 4 tests in `internal/app/cursor_increment2_acceptance_test.go` and committed them as cff3a9c on `slice9/2-tests`. The briefs copy is left uncommitted. `go vet` is clean and the whole suite passes.

**All 4 pass at once.** Increment 1's build already scrolls the list to keep the cursor row in sight, and the row range follows.

- S1.30 runs with 3 rows and room for 2, and with 20 tickers and room for 10. The cursor is moved to the last row on screen, then the down arrow is pressed; the cursor row must still be on screen.
- S2.4 runs on the same two watchlists. The cursor moves down until the first row on screen changes; the summary line must be the same line in the same place. I deleted the old S2.4 test in `view_increment5`. The `scrollByCursor` helper stays, because S9.11 uses it.
- S9.20 uses 18 tickers with room for 16. After 17 down arrows the status line must show `rows 3–18 of 18 ↑`.
- S9.32 uses 18 tickers with room for 10. After 13 down arrows the row range must end with `↑↓`.

**Shown failures, in a scratchpad copy with the key presses changed:**
- S9.20 failed with 16 presses: the line read `rows 2–17 of 18 ↑↓`.
- S9.32 failed with 17 presses: the line read `rows 9–18 of 18 ↑`.

**Not shown:**
- S1.30: no given can leave the cursor row off screen.
- S2.4: no given can move the summary line.

For both, only a product change would show a failure, and the rules do not let me read product code.

**Skipped:** none. I found no ambiguity in the spec.

**Old tests changed:** only S2.4, which was reworded (D121).

**Boundary:** nothing is missing.

## Coordinator's check and sorting

No build needed: increment 1's build already keeps the cursor row in sight. Shown by the coordinator on broken copies of the product:
- S1.30: with the scroll-down rule of `settle` removed, the test fails: "0 lines start with the cursor mark ▸, want one".
- S2.4: with the summary line moved down one line once the list scrolls, the test fails: "the summary line moved or changed when the list scrolled".
Increments 2 and 3 share one PR and one verification run.
