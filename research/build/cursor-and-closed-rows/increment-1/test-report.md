# Test report: slice 9, increment 1 (the cursor row)

## The test writer's summary (unedited)

I wrote 9 tests in `internal/app/cursor_increment1_acceptance_test.go`, committed with my changes to older tests as d67600f on `slice9/1-tests`. The briefs copy is left uncommitted. Each runs with the criterion's watchlist, with 20 tickers, and with 20 tickers in two groups. `go vet` is clean.

**Fail now (9):** S1.29, S9.6, S9.7, S9.25, S9.26, S9.37, S16.13, S16.18 and `TestS16_3_Cursor_NoColorMeansNoBoldCursorTicker`. No line starts with `▸` yet. In S9.26, S9.37 and S16.3 Cursor that stops the given; the others fail at their first check. None passes at once, and none is skipped.

**Beyond a criterion's text:**
- The cursor row is the one line starting with `▸`, followed by the ticker.
- S16.13 and S16.18 also check the cursor after one down arrow.
- S9.26 and S9.37 compare the raw frames and check that no request was sent.

**Old tests changed for the margin and the cursor (D121, D130):**
- Shared helpers now read a row's first word after `▸`: `rowIndex`, `hasRow`, `rowTickers`, `rowOnTerminal`, `firstRow`, `noHeaderBetween`, `errorZone`, `widestRow`, `rowsUnder`, `listOnScreen`, `isRowLine`.
- `rowLine` now writes `▸` as a space. Word reads and column places then work on the cursor row too, which covers the "`—` in every data column" checks and the alignment checks.
- S10.3 reads its rows through the same helper.
- S9.6 and S9.7 were reworded (D121), so I deleted their scroll-by-line tests.
- S2.4 and S9.11 now scroll the list by pressing the down arrow until the first row on screen changes. This is a new helper, `scrollByCursor`.
- S9.8 (slice 7) already checked only the keys, so it needed no change.

The whole old suite still passes against the current build. I cannot check it against a build with the margin, which does not exist yet. The places I could not rule out are tests that read absolute positions in view frames, though I found none besides those I fixed.

**Ambiguities:** none.

**Boundary:** nothing is missing.

## Coordinator's check and sorting

Checked: vet passes; all 9 fail before the build. The old tests' helpers were changed for the margin and the cursor (D121, D130) before the build exists; the builder was told to stop on any old test that still reads a moved position, rather than edit it.
