# Verification report: slice 8, increment 2 (the range bar)

## The verifier's summary (unedited)

All 10 criteria of slice 8, increment 2 pass on the real build. I added 3 checks in `verification/columns_increment2_verify_test.go`, all passing; the file runs in about 25 s. The final run of all ordinary checks passes with no failures and took 7 min 42 s. Committed as b1e36d4 on `slice8/2-verify`. No timing check failed.

Every bar criterion is checked in the view at 160 columns, in `print` through a pipe and in `print` on a terminal. Each row's day low, day high and last price are set at the stand-in.

**What the checks saw:**
- **S1.22:** 10/20 at 20 reads `10.00  ├─────●┤      20.00`.
- **S1.23:** at 14 reads `├──●───┤`.
- **S1.24:** low, high and price all 10 reads `├──●───┤`.
- **S1.35:** at 11, exactly halfway, reads `├─●────┤`.
- **S1.36:** at 21 reads `├─────●┤`.
- **S13.26:** in `print`, `├●─────┤` stands between `10.00` and `20.00`.
- **S1.25:** a not-found row has no bar on any of the three surfaces.
- **S1.34:** no bar cell has a colour, in the view and in `print` on a terminal.
- **S1.18, S1.19:** while resizing, the bar goes when the layout drops from 98 to 88 columns. Between 88 and 97 no row has a bar, and every row keeps its day low, day high and sparkline.

**Old checks I rewrote, for D119 and D115:**
- `parseRow` now holds the bar apart, so every other word in a row keeps its old position. That alone fixes the S1.2 checks on both surfaces, `TestVerifyView_S3_6_NoConversion`, both S1.7 checks and `TestVerifyView_S5_4_5_USClosed/S5_4`.
- `TestVerifySec7_4_RowAndSummaryFormat` now expects the bar among a row's words, as in 7.4's example.
- The drop-order check now has the bar's step. Full layout from 120 columns, sparkline 10 from 110, name 12 from 98, no bar from 88, no day low and high from 68, no sparkline from 56, no name from 42, no change value from 34.

**A real row (view and `print`):** `BBDC4   Synthetic BBDC4.SA  R$ 12.345,67   +0,50   +0,00%  12.000,00  ├───●──┤  12.500,00  04:52`

**Outside the criteria:**
- A price below the range (9, with a range of 10 to 20) takes the first position, `├●─────┤`.
- Bars start and end in one column with 9 rows and with 20 tickers, in the view and in `print`.
- A day low of 0 from the stand-in is not shown as `0.00`. The row shows `4.05`, which is the lowest low in the day's series, and the bar is drawn from that.

**Ambiguous in the spec:** whether a day low of 0 should be shown as a real value or treated as missing. The build treats it as missing and uses the series.

**Not verified:** how the box-drawing characters look in the user's own font. A hand check is in the README.

## Coordinator's sorting

- **No faults.** Old checks brought up to date for D119 and D115.
- **A day low of 0 from the source:** how the source's answer is read was built in slice 1 and is not changed here; a real quote has no day low of 0. No question in this round; noted.
- **S1.35:** at exactly halfway between two positions the higher one is taken (D130/P61): position 2 of 6 reads `├─●────┤`, as built.
