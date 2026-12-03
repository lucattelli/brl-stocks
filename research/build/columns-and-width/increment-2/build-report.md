# Build report: slice 8, increment 2 (the range bar)

## The builder's summary (unedited)

Slice 8, increment 2 is built and committed: 79b199b "Slice 8, increment 2: build the range bar" on `slice8/2-build`. The briefs were left out of the commit. All 399 top-level tests pass, none fail and none are skipped, including `columns_increment2_acceptance_test.go` (19) and the updated `columns_increment1_acceptance_test.go`. The `-race` suite passed twice, in 137 and 136 seconds. gofmt and vet are clean.

**What I built** (`internal/render/render.go` only)
- A new column 6, between LOW and HIGH, with no heading. `rangeBar(price, low, high)` draws `├`, six positions and `┤`, with `●` at the position nearest the last price. Halfway between two positions takes the higher one, a price outside the range takes the nearest end, and low equal to high puts `●` at the third. The bar has no colour.
- A not-found row or a row with no data yet leaves the bar's place blank. `print` shows the bar as well.
- Drop order: after the name goes to 12, the bar goes first, then the day low and high, the sparkline, the name and the change value.
- The column indexes after the bar moved up by one: the time is now 8 and the sparkline 9.

**Choice**: the bar places the raw last price, not the price rounded as shown. With two decimals the two can differ only at a position boundary.

**Hand run**, `print` against the stand-in:
```
TICKER  NAME                    LAST  CHANGE             LOW              HIGH  TIME
PETR4   Petrobras PN        R$ 38,42   +0,31  +0,81%   38,02  ├───●──┤   38,60  01:36
```

**Verification checks that now fail.** These read a row's words by position, so the bar stands where they expect the high and the time:
- `TestVerifySec7_4_RowAndSummaryFormat`
- `TestVerifyView_S1_2_S1_8_15_S16_1_2_RowFormatsAndColour/S1_2`
- `TestVerifyView_S3_6_NoConversion`
- `TestVerifyView_S1_7_EarlierDayDate` and `TestVerifyS1_07_EarlierDayQuoteShowsDate`
- `TestVerifyView_S5_4_5_USClosed/S5_4`

I filtered the verification output to its first 50 lines, so it may list a few more checks than these. The S10.4 and S10.8/S10.21 checks fail as expected. Nothing in the design turned out wrong.

## Coordinator's check and sorting

- No test file changed in the build commit.
- **The bar places the raw price, not the price as shown:** a choice the spec does not make. Q141, built as recommended (the raw price; the two differ only when a price sits on a position's boundary within half a cent).
- **Failing checks:** they read a row's words by position, which the bar's new column moves (D119, D115); for the verifier of increment 2.
