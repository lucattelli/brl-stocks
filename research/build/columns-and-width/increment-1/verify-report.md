# Verification report: slice 8, increment 1 (the drop order and the sparkline's width)

## The verifier's summary (unedited)

All 11 criteria of slice 8, increment 1 pass on the real build. I added 2 checks in `verification/columns_increment1_verify_test.go`: one holds the 11 criteria plus a check of the drop order at every width, the other records the observations. Both pass; the file runs in about 30 s. The final run of all ordinary checks passes with no failures and took 7 min 41 s. Committed as 7b69b42 on `slice8/1-verify`. No timing check failed.

**How widths are chosen:** one view is resized from 160 down to 20 columns, one column at a time. Each layout's width is its widest row or column-header line, and each criterion is checked at its interval on the resized view and on views started at the interval's ends. Test row: LONG3 with a 24-character name (`Companhia Exemplo Testes`); the stand-in serves 24 prices per row, and 15 for ITUB4.

**Layouts seen, widest first:**
- 110 columns and up: full name, 20-character sparkline (**S10.24**).
- 100–109: sparkline of 10 (**S10.4**); at 109 the name is still whole (**S10.25**).
- 88–99: name cut to `Companhia E…` (**S1.17** at 99).
- 68–87: no day low and high, sparkline still shown (**S1.20**, **S1.31**).
- 56–67: no sparkline and no `TODAY` (**S10.8**, **S10.21**).
- 42–55: no name, change value still shown (**S1.21**, **S1.32**).
- 34–41: no change value.

ITUB4's 15 prices draw 15 characters at full width (**S10.27**).

The drop-order check also asserts that each layout gives way exactly one column below its own width, that the order is the one in 7.3, and that resizing back up gives the same layouts.

**Old checks I rewrote:**
- `TestVerifyView_S10_SparklineShapes`: its S10.4 subtest asserted 10 characters at 120 columns. It now asserts 20 there (S10.24, D125), and S10.4 is covered in the new file.
- `TestVerifyView_S10_8_21_OneCellNarrower`: for D125 and D118 it now narrows the view until the sparkline goes. It checks that the layout just before (10-character sparkline, name of 12, no low or high) takes exactly that width, and that one column less shows no sparkline and no `TODAY`.

**Outside the criteria:**
- The range bar is drawn at no width in this build (D119, D124 are not in this increment), so "the rows without the range bar" are the 88-column layout.
- Below 34 columns the rows are cut (`+0,01%  04:3`).
- With every name 12 characters or shorter there is no name step.
- With 20 tickers, every row has the same columns.
- A cache written by the build from `a8f6b1c` draws 10-character sparklines at 160 columns, ITUB4 included. I built it from `git archive` into a temporary folder.

**Ambiguous in the spec:**
- The minimum width: below 34 columns rows are cut, and the spec does not say what should happen there.
- Whether an old cache with fewer prices should draw short sparklines until the next answer.

**Not verified:** the look on the user's own terminal. A hand check is in the README.

## Coordinator's sorting

- **No faults.** Two old checks brought up to date for D118 and D125.
- **An old cache's short sparklines:** decided by the design (D134, "Twenty prices kept per row": a row cached with 10 shows 10 until its next fetch).
- **Below 34 columns:** the four columns that always remain (D50) no longer fit, and the line is cut, as before this slice. No question.
