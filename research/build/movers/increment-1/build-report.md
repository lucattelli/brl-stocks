# Build report: slice 7, increment 1 (groups off and the sort mark)

## The builder's summary (unedited)

Slice 7, increment 1 is built and committed: c4c1ac7 "Slice 7, increment 1: build groups off and the sort mark" on `slice7/1-build`. The briefs were left out of the commit. All 362 top-level tests pass, none fail and none are skipped, including the 13 of `movers_increment1_acceptance_test.go`. The `-race` suite passed twice, in 141 and 146 seconds. gofmt and vet are clean.

**What I built**
- `internal/render/render.go`:
  - New field `View.NoGroups`. With it, every group's rows, those outside groups included, form one list in file order with no headers. A ticker in two groups is two rows, and the existing sort puts rows without a quote last in the whole list.
  - The column header carries the sort mark: `CHANGE ▼` by day change, `TICKER ▲` by ticker, none in file order. `print` always sorts in file order, so it never shows a mark.
- `internal/tui/tui.go`:
  - `g` turns groups off and on. The setting lives only in the model, so groups are on again at the next start.
  - The status line's sort part reads `sort: day change · no groups` while groups are off.
  - The help lists `g        groups off and on`.

**Choice**: `· no groups` belongs to the sort part, so a narrow status line leaves both out together.

**Hand run** against the stand-in, after `s` then `g`: the real renderer drew `CHANGE ▼` in the column header, and the status line showed `… · no groups · updated …`. Because the renderer redraws only what changed, the stream held no clean full status line to quote.

**Verification checks that fail**
- `TestVerifyView_S10_3_NoDetailOnKeys`: it reports "a new line appeared" after `s`. That line is the column header, which now reads `CHANGE ▼` or `TICKER ▲`, as D127 asks.
- `TestVerifyView_S12_7_8_SortLeftOutBeforeWarning`: still uses widths from before the status line's new parts, as reported for increment 4.

Increment 2's dot checks now pass on this branch. Nothing in the design turned out wrong.

## Coordinator's check and sorting

- No test file changed in the build commit. Assembled on `slice7/1` above slice 6's close: tests, build, checks.
- **`· no groups` leaves with the sort:** 7.3 writes it as part of the sort (D122: `sort: day change · no groups`; D130/P63). Decided; no question.
- **Failing checks:** both assert behaviour that a decision changed (D127h; D127i); brought up to date by the verifier on its branch, which included slice 6's checks.
