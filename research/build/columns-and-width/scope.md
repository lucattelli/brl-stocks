# Scope: columns and width (slice 8; slice C of the view's review)

Written 2026-12-01 from the spec as approved in D132 (297 criteria) and the scopes of slices 1 to 5. The review of the view (D114–D131) added 101 criteria and reworded 16; D114 splits them into four slices, A to D, built in that order as one stack. This is slice C. The four scopes, the boundary change and the design change are planned together and share one first pull request (Q127).

## Surfaces

- `brl-stocks` with no command, on a terminal (7.3); `brl-stocks print`, the table (7.4), for the row and group header text that D115 gives it. The JSON output is unchanged (7.5)

## The criteria

27 criteria, in 3 increments. Every criterion that D114–D131 added or reworded is in exactly one of the four slices; the split was checked by a script against the spec's diff (115 criteria touched, 117 with S10.4–S10.8 counted singly: none in two slices, none in none).

- Items 5 to 9 of the review (D114): D117, D118, D119, D124, D125, D126, with D130 (P61) and D131 (P67).
- The range bar reaches `print` (D115): S1.22–S1.25, S1.35 and S1.36 are tagged for both, S13.26 is `print`'s own.
- **Design change (proposed):** a row keeps up to 20 prices of its series where C14 kept 10 (D125, S10.19, S10.24). It changes what the cache holds; QR8 and S15.3 measure against the size with full sparklines and are not reworded. Pending the user's approval in this PR (Q128).
- S1.6 (the four columns that always remain) is slice 2's and still holds; it is shown again in increments 1 and 2. The old tests of S10.8 and S10.21 (the sparkline dropped first) are replaced in increment 1.
- The drop order is built before the bar, so that no increment leaves the bar on a narrow screen without a rule; S1.18 and S1.19 come with the bar.
- S10.11–S10.14 and S10.23 (short series) still hold at full width, where the sparkline has room for 20: fewer than 20 prices take one character each.

A reworded criterion was built by an earlier slice in its old wording and stays counted there in the log's Build status; it is listed here as reworded and its old test is replaced by this slice's test writer (Q129).

## Increments

| # | Increment | Criteria | Needs |
|---|---|---|---|
| 1 | **The drop order and the sparkline's width.** The view at widths measured from a full-width frame and narrowed; series of 15 and of more than 20 prices | S1.17, S1.20, S1.21, S1.31, S1.32, S10.8, S10.21, S10.4, S10.24, S10.25, S10.27 (11; reworded: S10.8, S10.21, S10.4) | Slices A and B; the design change of 20 kept prices |
| 2 | **The range bar.** The view at full width and `print`, with rows whose low, high and last price are set; the view one step narrower, where the bar is the first column dropped | S1.22–S1.25, S1.34–S1.36, S13.26, S1.18, S1.19 (10) | Increment 1 (the drop order the bar joins) |
| 3 | **The sparkline's colour and the stale mark.** The view on a terminal with series around the previous close; a stale row (a failed refresh) | S10.5–S10.7, S10.26, S16.6, S16.22 (6; reworded: S10.5, S10.6, S10.7) | Increment 1 (the sparkline at its two widths) |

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
