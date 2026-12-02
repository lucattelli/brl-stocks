# Test report: slice 8, increment 1 (the drop order and the sparkline's width)

## The test writer's summary (unedited)

I wrote 12 tests (11 criteria plus `TestS1_6_Columns_EveryLayoutKeepsTheFourColumns`) in `internal/app/columns_increment1_acceptance_test.go` and committed them as bab9e0b on `slice8/1-tests`. The briefs copy is left uncommitted. Each runs with the criterion's watchlist and with 20 tickers. `go vet` is clean, and the rest of the suite still passes. All 12 fail now, none passes at once, and none is skipped.

**How widths are measured:** the view opens at 400 columns with every series 25 prices long and PETR4 named with 24 characters. The test reads the widest list line, then narrows the terminal to one cell under each layout and measures again, widest first:
1. Every column, 20-character sparkline.
2. 10-character sparkline.
3. Name at 12.
4. No day low and high.
5. No sparkline.
6. No name.

Each layout is recognised before its width is used, by its sparkline width, the name's width, or which headings the column header has.

**Why they fail:**
- S10.27 fails on its assertion: 15 prices draw 10 characters.
- The other 11 stop at the first given, because no 20-character sparkline appears even at 400 columns.

To check the measuring itself works, I ran a copy where the first layout expects 10 characters: the width came out at 95 columns and S10.25 ran through to its assertion.

**Beyond a criterion's text:** with no range bar built yet, "the rows without the range bar" is the layout with the name at 12. Day low and high are checked as the values themselves (PETR4 37,73 and 38,80; AAPL 227.57 and 233.30).

**Old tests changed:** S10.4, S10.8 and S10.21 were reworded (D125, D118). I deleted their old tests and the helper `narrowedByOne` from `sparkline_increment1`. The S1.6 tests already there still pass.

**Ambiguities:** none.

**Boundary:** nothing is missing.

## Coordinator's check and sorting

Checked: vet passes; all 12 fail before the build, 11 at their first given (no 20-character sparkline) and S10.27 on its assertion. "The rows without the range bar" read as the layout with the name at 12 holds only until increment 2 adds the bar; increment 2's test writer brings the layout list up to date (named in its brief). No question.
