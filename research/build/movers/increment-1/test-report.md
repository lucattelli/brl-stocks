# Test report: slice 7, increment 1 (groups off and the sort mark)

## The test writer's summary (unedited)

I wrote 13 tests in `internal/app/movers_increment1_acceptance_test.go` and committed them as fc415c0 on `slice7/1-tests`. The briefs copy is left uncommitted. `go vet` is clean. The group criteria also run with 20 tickers in two groups. For those, the by-change checks look at the percents shown, highest first, because the spec does not fix the order of equal percents.

**Fail now (12):** S9.8, S9.12, S9.13, S9.14, S9.15, S9.16, S9.28, S9.34, S9.40, S9.41, S9.42, S9.43.
- S9.13, S9.34 and S9.43 stop at their given, because `g` does nothing yet. S9.43 will pass once the build makes `g` turn groups off.
- S9.8 fails because the help does not list `g`.

**Pass at once (1): S9.17.** The build draws no `▲` or `▼` anywhere yet. I could not show a failure. No given can put a mark in the column header, and changing a rule would mean reading product code, which the brief forbids. Once the mark is built, rerunning the test with one press of `s` instead of none should make it fail.

**Skipped:** none. I found no ambiguity in the spec.

**Beyond a criterion's text:**
- In S9.8, the keys must be `q`, `r`, `s`, `g`, `?`, `j` and `k`, plus some mention of the arrows, each on a line with more words. I do not check their wording.
- In S9.42, the not-found ticker is `AAAA3`, so it would come first from A to Z.
- Rows are read after the `▸` mark, so the tests survive slice 9.

**Old tests changed:**
- S9.8 was reworded (D122), so I deleted the old test in `view_increment5`.
- S10.3, as the brief asked: the column header is compared by its words without `▲` or `▼` (D127), and `g` is pressed twice among the keys. It passes now.

**Boundary:** nothing is missing.

## Coordinator's check and sorting

Checked: vet passes. S9.17 passes at once with no shown failure from the writer; the coordinator shows it after the build (the test run with one press of `s`), see the PR. S9.43 passes only once `g` works, by its given; it fails now.

Shown by the coordinator after the build: S9.17 run on a copy with the order by day change as its given (one press of `s`) fails on its assertion: "in file order the column header carries a mark: `TICKER NAME LAST CHANGE ▼ …`".
