# Scope: movers (slice 7; slice B of the view's review)

Written 2026-12-01 from the spec as approved in D132 (297 criteria) and the scopes of slices 1 to 5. The review of the view (D114–D131) added 101 criteria and reworded 16; D114 splits them into four slices, A to D, built in that order as one stack. This is slice B. The four scopes, the boundary change and the design change are planned together and share one first pull request (Q127).

## Surfaces

- `brl-stocks` with no command, on a terminal (7.3); `brl-stocks print`, the table (7.4), for the row and group header text that D115 gives it. The JSON output is unchanged (7.5)

## The criteria

23 criteria, in 2 increments. Every criterion that D114–D131 added or reworded is in exactly one of the four slices; the split was checked by a script against the spec's diff (115 criteria touched, 117 with S10.4–S10.8 counted singly: none in two slices, none in none).

- Items 3, 4 and 14 of the review (D114): D122, D123, D127 f and h, with D130 (P64, P65, P66) and D131 (P68).
- S9.8 is reworded for `g`; its words "the cursor keys" name the up and down keys, which scroll until slice D.
- S9.35 (the cursor across `g`) is slice D's.
- The flash is a wait of 2 seconds on the view's clock: a test sends `Elapse` of 2 seconds (S1.27). S1.37 needs a cache from an earlier run and a source whose first answer differs.
- With D120 not yet built (slice D), no row is dimmed for a closed market here.
- **Breaks an old test:** S10.3's test (slice 4) compares the lines that are not rows before and after `s`, which `CHANGE ▼` now changes, and does not press `g`: increment 1's test writer rewrites it.
- S9.8's test checks the keys listed, not the wording of the up and down keys' action, which changes in slice D.
- S16.3 (no styling with `NO_COLOR`) is slice A's; increment 2's tests show it again with a row over the threshold and a flashing price.

A reworded criterion was built by an earlier slice in its old wording and stays counted there in the log's Build status; it is listed here as reworded and its old test is replaced by this slice's test writer (Q129).

## Increments

| # | Increment | Criteria | Needs |
|---|---|---|---|
| 1 | **Groups off, and the mark on the sorted column.** The view with two groups and the keys `g` and `s`; a second run for S9.43 | S9.8, S9.12–S9.17, S9.28, S9.34, S9.40–S9.43 (13; reworded: S9.8) | Slice A (the status line's order, the group headers that `g` hides) |
| 2 | **The size of the day change, and the price flash.** The view on a terminal with day changes around the two thresholds; refreshes a clock step apart for the flash; `print` on a terminal for S13.28 | S16.7–S16.9, S16.27, S13.28, S1.26–S1.28, S1.37, S2.11 (10) | Slice A's increment 2 (bold and dim in frames); the boundary change (reverse video); the view's clock, as in slice 3 |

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
