# Test report: slice 9, increment 3 (the cursor stays on its ticker)

## The test writer's summary (unedited)

I wrote 5 tests in `internal/app/cursor_increment3_acceptance_test.go` and committed them as e3fdb86 on `slice9/3-tests`. All 5 pass at once on increment 1's build. The briefs copy is left uncommitted. `go vet` is clean and the whole suite passes. Each test runs with the criterion's watchlist and with 20 tickers (in two groups for S9.35).

Each test first checks that AAPL's place in the list really changes. A build that kept the cursor on the same place in the list rather than on its ticker would therefore fail every one of them:
- S9.27: `s` from file order.
- S9.35: `g` after sorting by day change.
- S9.36: the config is saved without AAPL; the cursor must go to PETR4, the first row.
- S9.38: the config is saved with MSFT, or F in the 20-ticker case, above AAPL.
- S9.39: by day change, AAPL rises to +4% and `r` brings the new price.

S9.36 and S9.38 save the config through `openEditable`, with the clock's time on the file.

**Shown failures:** in a scratchpad copy, the given put the cursor on VALE3 instead of AAPL. All five then failed: the cursor stayed on VALE3 where AAPL, or the first row PETR4 for S9.36, was wanted.

**Skipped:** none. I found no ambiguity in the spec.

**Old tests changed:** none.

**Boundary:** nothing is missing.

## Coordinator's check and sorting

No build needed: increment 1's builder built the cursor's ticker-following with the rest of `settle`. The writer's shown failures change the given, not a rule; the coordinator showed all five failing on a copy of the product whose cursor keeps its place in the list (an index) instead of its ticker: S9.27, S9.35, S9.36, S9.38, S9.39 all fail.
