# Test report: slice 8, increment 2 (the range bar)

## The test writer's summary (unedited)

I wrote 16 tests in `internal/app/columns_increment2_acceptance_test.go` and updated increment 1's file, committed together as fffc0f0 on `slice8/2-tests`. The message says 19; the true count is 16, which I can amend if you want. The briefs copies are left uncommitted. The new tests cover the 10 criteria, with a view and a print test each for S1.22–S1.25, S1.35 and S1.36. Each runs with the criterion's watchlist and with 20 tickers, and at 400 columns for "full width". `go vet` is clean.

**Fail now (16):** every bar check finds no bar. S1.25 stops at its given, since PETR4 has no bar either. S1.18 and S1.19 stop at the layout with the name at 12, which now must have a bar. None passes at once, and none is skipped.

**Increment 1 updated:** I added a layout with the name at 12 and no bar. S1.20 and S1.31 now use it. Each layout is now recognised by what it has as well as what it lacks:
- name at 12: every row has a bar;
- no bar: LOW and HIGH still shown;
- no low and high: TODAY still shown;
- no sparkline: NAME still shown.

Without this, the current build passed the check for the missing bar step, so every later width was off by one layout. So S1.20, S1.31, S1.21, S1.32, S10.8, S10.21 and S1.6 Columns fail now at a given. S1.17 and S10.4, S10.24, S10.25, S10.27 still pass.

**Beyond a criterion's text:**
- The bar is the word in the row starting with `├`.
- "Between" means the words right before and after it.
- In S1.25, PETR4 having a bar is a given.

**Old tests:** I found none whose exact lines the bar changes. Not-found and no-data rows still count six `—`, with the bar's place blank.

**Ambiguities:** none.

**Boundary:** nothing is missing.

## Coordinator's check and sorting

Checked: vet passes. The commit message says 19 tests; the file holds 16 (the history is kept as it is). Increment 1's layout helpers now recognise the bar's step, as the brief asked; seven increment 1 tests fail at a given until the bar is built, as they should. No question.
