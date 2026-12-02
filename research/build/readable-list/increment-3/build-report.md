# Build report: slice 6, increment 3 (the status line's parts)

## The builder's summary (unedited)

Increment 3 is built and committed: 47be766 "Slice 6, increment 3: build the status line's parts" on `slice6/3-build`. The uncommitted briefs were left out of the commit. All 344 top-level tests pass, none fail and none are skipped, including the 7 of `readable_increment3_acceptance_test.go`. The `-race` suite passed twice, in about 144 seconds each run. gofmt and vet are clean.

**What I built**
- `internal/render/render.go`:
  - `LinesAndRows` returns the list lines plus which of them are rows; `Lines` wraps it.
  - `Updated` gives `updated HH:MM`, or `DD/MM` when not from today. It takes the latest successful fetch among rows and summary entries, a cached one included, and is empty while there is none.
- `internal/tui/tui.go`: the status line follows 7.3's order: markets, sort, row range, next attempt, warnings, `updated`, `? help`. The next attempt was glued to the market states before; it now sits after the row range. `rowRange` shows `rows a–b of N` plus `↑`, `↓` or `↑↓`, only when the list does not fit. It counts rows only, from the scroll after clamping. D95 is unchanged: a line too wide that holds a warning drops the sort.

**Choice**: when only headers or blank lines are on screen, the row range is left out.

**Hand run** (stand-in, 10 lines): `● B3 open · ● US open · sort: file order · rows 1–3 of 5 ↓ · updated 00:16 · ? help`

**Verification checks that fail** (454 s)
- Increment 2's dots, not yet brought up to date on this branch: S5.5 (`S5_4_5_USClosed`, `S5_3_ClosedMarketNotRequested`), `S5_1_S4_4_S8_3_Heartbeat`, `S5_7`, `S5_8`, `S5_12`, `S5_14`.
- `TestVerifyView_S9_6_7_ScrollByScreenLine`, `TestVerifyView_S2_4_S9_6_7_Scroll` and `TestVerifyView_S9_11_LeftRightDoNothing`: they wait for `sort:` in the status line. At 120 columns, 25 tickers make a warning, the longer line no longer fits, and D95 drops the sort. Increment 4, which leaves out help and `updated` first, should bring the sort back.

Nothing in the design turned out wrong.

## Coordinator's check and sorting

- **Increments 3 and 4 in one PR.** The longer status line drops the sort under D95 until increment 4 builds D127i's order, so increment 3 on its own would leave three old checks failing and its PR red. Increment 4's tests are written on top of increment 3's build, before increment 4's build; the two land together. A change to the scope's split, stated here, in the scope and in the PR.
- **The row range with no row on screen** (only headers or blank lines): a choice the spec does not make. Q137; built as recommended (left out).
- The dot checks fail only on the builder's branch, which predates increment 2's verification; they are up to date on `slice6/2`.
