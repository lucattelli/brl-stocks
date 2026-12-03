# Test report: slice 8, increment 3 (the sparkline's colour and the stale mark)

## The test writer's summary (unedited)

I wrote 6 tests in `internal/app/columns_increment3_acceptance_test.go` and committed them as f9153ea on `slice8/3-tests`, with the true count in the message. The briefs copies are left uncommitted. Each runs with the criterion's watchlist and with 20 tickers. `go vet` is clean, and the rest of the suite still passes.

**Fail now (3), on their assertions:**
- S10.7: the price equal to the previous close is drawn green.
- S10.26: the prices 9, 9 are green, not red.
- S16.6: the stale mark is not yellow.

**Pass at once (3), each shown failing in a scratchpad copy:**
- S10.5 and S10.6 pass because, when every price is on one side of the close, colouring by the day change gives the same result as colouring per character. No consistent given tells the two rules apart. With the previous close moved to the other side of the series, each failed: AAPL turned red where green was wanted, PETR4 green where red was wanted.
- S16.22 passes because the build does not dim the mark. No given can make the mark dim, so I pointed the check at the quote time instead, which is dim; it failed. That proves the dim check works, not the given.

**Skipped:** none. I found no ambiguity in the spec.

**Beyond a criterion's text:**
- The view opens at 400 columns for "full width".
- A series of n prices must draw n characters.
- In S10.7 the prices beside the one at the close must be coloured.
- The stale row is PETR4 with a 12-minute-old cache and a failed fetch, so the mark reads `!12m`.

**Old tests changed:** S10.5, S10.6 and S10.7 were reworded (D117), so I deleted their old tests in `sparkline_increment1`.

**Boundary:** nothing is missing.

## Coordinator's check and sorting

Checked: vet passes; 3 fail before the build, 3 pass at once. S10.5 and S10.6 have shown failures on a changed given. S16.22's shown failure tests the check, not the product; the coordinator shows it after the build on a copy that dims the stale mark.

Shown by the coordinator after the build: S16.22 run against a copy in which the stale mark is dim instead of yellow fails on its assertion: "the stale mark is dim: `!` is".
