# Scope: the cursor row and closed rows (slice 9; slice D of the view's review)

Written 2026-12-01 from the spec as approved in D132 (297 criteria) and the scopes of slices 1 to 5. The review of the view (D114–D131) added 101 criteria and reworded 16; D114 splits them into four slices, A to D, built in that order as one stack. This is slice D. The four scopes, the boundary change and the design change are planned together and share one first pull request (Q127).

## Surfaces

- `brl-stocks` with no command, on a terminal (7.3). `print` shows none of it (D115)

## The criteria

24 criteria, in 4 increments. Every criterion that D114–D131 added or reworded is in exactly one of the four slices; the split was checked by a script against the spec's diff (115 criteria touched, 117 with S10.4–S10.8 counted singly: none in two slices, none in none).

- Items 12 and 16 of the review (D114): D120, D121, with D128, D129, D130 (P59) and D131 (P69).
- The cursor replaces the scrolling of D93: S9.6 and S9.7 are reworded, and S2.4 with them. The margin of two cells (P59) moves every line of the list and the column header: every test that reads a position in a frame is touched.
- S16.10 and S16.23 fix the cursor's place, because the cursor row's ticker is bold and not dim (D129, D131).
- **Breaks old tests,** named because they are easy to miss: S9.11 (its "list scrolled" setup is one down key, which now moves the cursor); S10.3 (it reads each row's first field, now `▸` on the cursor row); S9.8 (the action of the up and down keys). The margin moves every width that slice C's criteria measure by two cells: they hold because they are measured from frames, and their tests are run again here.
- S16.3 is shown again with the cursor row's bold ticker (increment 1) and a dimmed row (increment 4).

A reworded criterion was built by an earlier slice in its old wording and stays counted there in the log's Build status; it is listed here as reworded and its old test is replaced by this slice's test writer (Q129).

## Increments

| # | Increment | Criteria | Needs |
|---|---|---|---|
| 1 | **The cursor row: its mark and its movement.** The view with a few rows and a group, and the up and down keys; `NO_COLOR` | S1.29, S9.6, S9.7, S9.25, S9.26, S9.37, S16.13, S16.18 (8; reworded: S9.6, S9.7) | Slices A to C (the full-width row that the margin widens) |
| 2 | **The cursor and the scrolling list.** The view with more rows than fit the screen | S1.30, S2.4, S9.20, S9.32 (4; reworded: S2.4) | Increment 1; slice A (the row range) |
| 3 | **The cursor stays on its ticker.** The view with the cursor on a named row; `s`, `g`, a config saved while open, a refresh that reorders | S9.27, S9.35, S9.36, S9.38, S9.39 (5) | Increment 1; slice B (`g`) |
| 4 | **Rows of a closed market dimmed.** The view on a terminal with one market open and one closed, and with both closed; the cursor on a row of each | S16.10–S16.12, S16.23, S16.24, S16.26, S16.28 (7) | Increment 1 (the cursor row's ticker) |

Notes for the briefs:
- **Old tests.** A decided change makes some acceptance tests and verification checks of slices 1 to 5 wrong (a frame's exact line, a column's place, `B3 open · US closed` in the view, scrolling by a line, the sparkline's colour). The test writer of the increment that makes the change rewrites or removes each one and lists it in its report with the decision that changed it; the builder still edits no test. `create-verification` does the same for its checks (D89).
- **QR1.** The increment's tests run with 20 tickers as well.
- **Tests that pass before the build.** Many of these criteria say that something is absent or unchanged (no flash at start, no row range when the list fits, nothing dimmed with both markets closed, no styling in `print`) and pass at once: each needs a shown failure of its own, as `write-tests` requires.
- **Styling in a frame** is read as the design's boundary section states it ("Styling", proposed 2026-12-01): a test works out each cell's colour, bold, dim and reverse from the SGR codes before it.
- **Widths** are measured from a frame at a wide terminal and then narrowed, never computed from the implementation.

## Waiting

Nothing in this slice waits on an open question about behaviour. Q127–Q129 (how the plan lands, the 20 kept prices, how reworded criteria are counted) are asked in the first pull request; work goes on above them on the recommended answers.

## Not by an acceptance test

| What | Route |
|---|---|
| How bold, dim, reverse video and yellow look in the user's terminal and theme; whether dim text is readable | Hand check (`hand-checks.md`, written when the slice closes) |
| The real terminal's handling of the styling codes, through the library's own renderer; the 2 seconds of the flash on the real clock (S1.27); after the 20 kept prices, the long run of S15.3 and QR8 again | Verification of the real build, through the pseudo-terminal (D86) |
| The width of `▸ ● ○ ▲ ▼ … ├ ─ ┤` in the user's terminal and font: some terminals draw them two cells wide, which would break the alignment every width criterion assumes | Hand check |

## Test boundary

Changed once for the four slices: frames may carry bold, dim, reverse video and yellow besides green and red (design: the view's test boundary, "Styling", proposed 2026-12-01, pending approval). No new type, no new library: the frames already carry SGR codes, and the 2 seconds of the flash are a wait on the view's clock, moved by `Elapse` as in slice 3.

## Scope check

Run on 2026-12-01 by a fresh agent with the spec and the four scopes, without the log. It recomputed the split (112 criteria touched, each in exactly one increment). Applied: slice A's third increment split in two (the line's parts; what a narrow line leaves out) and slice D's first in three (mark and movement; scrolling; staying on the ticker), each over 15 criteria or over several setups; slice C's first two increments swapped, with S1.18 and S1.19 moved to the bar's, so that the bar never lacks a rule on a narrow screen; `print` with `NO_COLOR` named in slice A's increment 2; the old tests that break named (S10.3, S9.11, S9.8, S10.8, S10.21); S16.3 shown again where styling is added; the note on tests that pass before the build made general; glyph widths, the flash on the real clock and the long run of S15.3 added to what tests cannot show. Not applied: moving S16.6 and S16.22 to slice A (D114 puts D126 in slice C); splitting slice B's second increment (10 criteria, acceptable to the check).
