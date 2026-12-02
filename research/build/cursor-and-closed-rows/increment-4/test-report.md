# Test report: slice 9, increment 4 (closed rows dimmed)

## The test writer's summary (unedited)

I wrote 8 tests in `internal/app/closed_increment4_acceptance_test.go` and committed them as 0feab99 on `slice9/4-tests`. All 8 fail now, because the build dims no closed-market rows. They are the 7 criteria plus `TestS16_3_ClosedRows_NoColorMeansNoDimRows`. The briefs copy is left uncommitted. `go vet` is clean and the old suite passes.

Each test runs with the criterion's watchlist (PETR4, VALE3, AAPL, MSFT) and with 20 tickers.

**Setup:** Monday 13:30 UTC has B3 open and the US closed (the source reports Friday's US session). Monday 23:00 UTC has both markets closed. Each test first checks the market states in the status line.

**Why they fail:**
- S16.10 fails on its assertion: the US tickers and last prices are not dim.
- The other 7 stop at a given or control that a closed US row is dimmed. Without that check, S16.11, S16.12 and S16.23 would pass at once on a build that dims nothing. With it, each must show dimming before checking its own exception:
  - S16.11: no row dimmed with both markets closed;
  - S16.12: AAPL's percent at -1.00% stays red;
  - S16.23: B3 tickers not dim;
  - S16.24: AAPL's percent not dim;
  - S16.26: the S&P 500 entry not dim;
  - S16.28: the cursor row's ticker not dim.

**Beyond a criterion's text:** the controls above. In S16.11 the control is a second view with only B3 open. A "last price" is the number after `US$`. Every non-space cell must be dim or not dim.

**Pass at once:** none. **Skipped:** none. I found no ambiguity in the spec.

**Old tests changed:** none.

**Boundary:** nothing is missing.

## Coordinator's check and sorting

Checked: vet passes; all 8 fail before the build. The controls only guard against a vacuous pass. No question.
