# Test report: slice 6, increment 2 (dim text, yellow, the market dots)

## The test writer's summary (unedited)

I wrote 11 acceptance tests in `internal/app/readable_increment2_acceptance_test.go` and committed them as 9e5df5c on `slice6/2-tests`. Each runs with the criterion's own watchlist and with 20 tickers. `go vet` is clean.

**Fail now (9), all on their assertions:** S5.5, S5.18, S16.5, S16.19, S16.20, S16.21, S16.14, S16.15, S16.25. S16.15 and S16.25 stop at a missing `●` / `○`, since the build draws no dots yet.

**Pass at once (2):** the view and print tests of S16.3, because the build already writes no styling under `NO_COLOR`. To show they can fail, I ran a copy in the scratchpad with `NO_COLOR` replaced by `NO_COLOUR` in the "when" step. Both failed: the view frames held codes 32, 31 and 1, and the print output held 32 and 31. The view test confirms colour and bold appear without `NO_COLOR`. The build draws no dim or flash yet, so the test only logs that, and checks them once they exist. Its watchlist has groups, a stale row, an error line, a closed market and a price change, so the flash would be caught too.

**Skipped:** none. I found no ambiguity or contradiction in the spec.

**Beyond a criterion's text:** in S5.5 and S5.18, "starts with" means from the line's first cell, with no margin (7.3 puts the margin only on the list).

**Old tests changed:**
- S5.5 was reworded (D127). I deleted `TestS5_5_View_StatusLineB3OpenUSClosed`. I also deleted the print test `TestS5_5_StatusLineB3OpenUSClosed`, since S5.5 is now view-only and S13.14 covers print. I rewrote `TestS5_5_ViewOpen_…` and `TestS5_5_Holiday_…` to the new text with dots.
- S16.3 was reworded (D116). I replaced `TestS16_3_NoColorMeansNoColourCodes`, `TestS16_3_View_…` and `TestS16_3_Sparkline_…`.

**IsTTY / NO_COLOR:** `NO_COLOR` is set both ways. In this increment, `IsTTY` is true only, used by the print S16.3 test.

**Boundary:** nothing is missing.

## Coordinator's check and sorting

Checked: vet passes; against increment 1's build, 11 tests fail on their assertions (the 9 new ones, two of them S5.5's rewritten old tests), the rest of `internal/app` passes; 35 s. The two S16.3 tests pass at once, each with a shown failure (the variable's name changed). No question: "starts with" for the status line (no margin) follows 7.3, which puts the margin on the list only. `IsTTY` false is set by the existing tests of slice 1 (S13.7).
