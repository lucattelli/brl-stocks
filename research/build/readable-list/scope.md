# Scope: readable list (slice 6; slice A of the view's review)

Written 2026-12-01 from the spec as approved in D132 (297 criteria; 299 with S16.29 and S1.38, added for D136 and D137) and the scopes of slices 1 to 5. The review of the view (D114–D131) added 101 criteria and reworded 16; D114 splits them into four slices, A to D, built in that order as one stack. This is slice A. The four scopes, the boundary change and the design change are planned together and share one first pull request (D133).

## Surfaces

- `brl-stocks` with no command, on a terminal (7.3); `brl-stocks print`, the table (7.4), for the row and group header text that D115 gives it. The JSON output is unchanged (7.5)

## The criteria

39 criteria, in 4 increments. Every criterion that D114–D131 added or reworded is in exactly one of the four slices; the split was checked by a script against the spec's diff (115 criteria touched, 117 with S10.4–S10.8 counted singly: none in two slices, none in none).

- Items 1, 2, 10, 11, 13 and 15 of the review (D114): D127 a–e, g and i, with D116, D130 (P60, P62, P63) and D131 (P70, P71).
- The row range is built here on the scrolling of D93, which slice D replaces with the cursor: S9.18, S9.19, S9.31 and S9.33 need no key; S9.20 and S9.32, which move the cursor, are slice D's.
- `updated` reads the fetch times the cache already holds. S9.44 needs a cache written by an earlier run on an earlier clock day, as slice 2's S1.7 set one up.
- S16.21 (the quote time is dim) is here with D127d; the stale mark's yellow (S16.6, S16.22, D126) is slice C's.
- S16.6 and S16.22 (the stale mark's yellow) share increment 2's setup but stay in slice C, where D114 puts D126.

A reworded criterion was built by an earlier slice in its old wording and stays counted there in the log's Build status; it is listed here as reworded and its old test is replaced by this slice's test writer (D135).

## Increments

| # | Increment | Criteria | Needs |
|---|---|---|---|
| 1 | **Group headers and names.** The view and `print` on a stand-in source, with groups and a long name. The header's digest and blank line, the cut name with `…`; in the view the header is bold and its counts coloured, in `print` it has no styling | S4.1, S4.5–S4.8, S13.8, S13.27, S13.29, S1.16, S1.33, S13.25, S16.16, S16.17, S16.29 (14; reworded: S4.1, S13.8) | Slices 1 to 5; the boundary change (bold in a frame) for S16.16 |
| 2 | **Dim text, yellow, dots, no styling with `NO_COLOR`.** The view on a terminal and with `NO_COLOR`, and `print` with `NO_COLOR` (S16.3 is tagged for both); a failed refresh for the error line; an open and a closed market for the dots | S16.3, S16.5, S16.19–S16.21, S16.14, S16.15, S16.25, S5.5, S5.18 (10; reworded: S16.3, S5.5) | Increment 1; the boundary change (dim, yellow) |
| 3 | **The status line: row range, `updated`, help hint.** The view at full width, on screens shorter and longer than the list; a cache from an earlier day; no cache and no source | S9.18, S9.19, S9.31, S9.21, S9.24, S9.44, S9.45 (7) | Increment 2 (the dots start the line) |
| 4 | **What a narrow status line leaves out.** The view at widths measured from the full status line and narrowed; no config (a warning); a block; a list that does not fit | S9.22, S9.23, S9.29, S9.30, S9.33, S9.46, S12.7, S12.8 (8; reworded: S12.7, S12.8) | Increment 3 (the parts whose order this is) |

Notes for the briefs:
- **Old tests.** A decided change makes some acceptance tests and verification checks of slices 1 to 5 wrong (a frame's exact line, a column's place, `B3 open · US closed` in the view, scrolling by a line, the sparkline's colour). The test writer of the increment that makes the change rewrites or removes each one and lists it in its report with the decision that changed it; the builder still edits no test. `create-verification` does the same for its checks (D89).
- **QR1.** The increment's tests run with 20 tickers as well.
- **Tests that pass before the build.** Many of these criteria say that something is absent or unchanged (no flash at start, no row range when the list fits, nothing dimmed with both markets closed, no styling in `print`) and pass at once: each needs a shown failure of its own, as `write-tests` requires.
- **Styling in a frame** is read as the design's boundary section states it ("Styling", D134): a test works out each cell's colour, bold, dim and reverse from the SGR codes before it.
- **Widths** are measured from a frame at a wide terminal and then narrowed, never computed from the implementation.

## Change during the build

Increments 3 and 4 landed in one pull request (2026-12-02). Increment 3 made the status line longer; under D95 alone the sort was then dropped on screens where increment 4's order keeps it, so increment 3 on its own left three old verification checks failing. Increment 4's tests were still written on top of increment 3's build, before increment 4's build.

## Waiting

Nothing. Q127–Q131, asked with the plan, are answered: D133–D137.

## Not by an acceptance test

| What | Route |
|---|---|
| How bold, dim, reverse video and yellow look in the user's terminal and theme; whether dim text is readable | Hand check (`hand-checks.md`, written when the slice closes) |
| The real terminal's handling of the styling codes, through the library's own renderer; the 2 seconds of the flash on the real clock (S1.27); after the 20 kept prices, the long run of S15.3 and QR8 again | Verification of the real build, through the pseudo-terminal (D86) |
| The width of `▸ ● ○ ▲ ▼ … ├ ─ ┤` in the user's terminal and font: some terminals draw them two cells wide, which would break the alignment every width criterion assumes | Hand check |

## Test boundary

Changed once for the four slices: frames may carry bold, dim, reverse video and yellow besides green and red (design: the view's test boundary, "Styling", D134). No new type, no new library: the frames already carry SGR codes, and the 2 seconds of the flash are a wait on the view's clock, moved by `Elapse` as in slice 3.

## Scope check

Run on 2026-12-01 by a fresh agent with the spec and the four scopes, without the log. It recomputed the split (112 criteria touched, each in exactly one increment). Applied: slice A's third increment split in two (the line's parts; what a narrow line leaves out) and slice D's first in three (mark and movement; scrolling; staying on the ticker), each over 15 criteria or over several setups; slice C's first two increments swapped, with S1.18 and S1.19 moved to the bar's, so that the bar never lacks a rule on a narrow screen; `print` with `NO_COLOR` named in slice A's increment 2; the old tests that break named (S10.3, S9.11, S9.8, S10.8, S10.21); S16.3 shown again where styling is added; the note on tests that pass before the build made general; glyph widths, the flash on the real clock and the long run of S15.3 added to what tests cannot show. Not applied: moving S16.6 and S16.22 to slice A (D114 puts D126 in slice C); splitting slice B's second increment (10 criteria, acceptable to the check).
