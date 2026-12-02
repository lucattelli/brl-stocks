# Verification report: slice 6, increments 3 and 4 (the status line)

## The verifier's summary (unedited)

All 15 criteria of increments 3 and 4 pass on the real build. I added 7 checks in `verification/readable_increment3_verify_test.go`, all passing; the file runs in about 25 s. The final run of all ordinary checks passes with no failures and took 7 min 43 s. Committed as 9295910 on `slice6/3-verify`. No timing check failed, so nothing needed a rerun.

Every width comes from the whole status line read at 200 columns, cut into its parts at ` · `. Each criterion is checked at both ends of its width range, on a view resized there and on one started there.

**What the checks saw:**
- **S9.18:** 18 tickers at 120 x 20 show 16 rows, and the status line reads `● B3 open · ● US open · sort: file order · rows 1–16 of 18 ↓ · updated 03:46 · ? help`.
- **S9.19:** when all rows fit (from 22 lines down) there is no range.
- **S9.21:** at 200 columns the line ends with `? help`.
- **S9.24:** `updated HH:MM` matches the minute of the stand-in's answers.
- **S9.31:** with 3 groups, the range reads `rows 1–8 of 18 ↓`.
- **S9.44:** `updated DD/MM` showed the earlier day. This is the only check that edits a file the tool keeps: every time in the cache file was moved back two days, since waiting a day is not possible.
- **S9.45:** no `updated`, both with status 503 and with no connection.
- **S9.22, S9.29:** the whole line is 85 cells; at 84 and 76 there is no `? help` and `updated` is shown.
- **S9.23, S9.30:** at 75 and 60 there is no `updated` and the sort is shown.
- **S9.33:** at 59 and 41 the sort is gone and the range is whole.
- **S9.46:** during a block, the next attempt is shown whole at 75, 49 and 48.
- **S12.7, S12.8:** at 99 and 117 there is no sort and the warning is whole.

**Old check I rewrote:** `TestVerifyView_S12_7_8_SortLeftOutBeforeWarning`, for D127. Its widths now come from the line without `updated` and `? help`, which are left out before the sort.

**Outside the criteria:**
- At every width from 120 to 20, the parts leave in the order the spec gives (help, `updated`, sort, range), and no line is wider than the screen.
- At 20 columns the market states themselves are cut: `● B3 open · ● US ope`.
- During a block, below 48 columns the next attempt is cut (`next attempt 03:5`) instead of kept, as D131 asks.
- Scrolling 25 tickers to the end and back, the range follows every step and its arrows are always right. With group headers on screen the range's length changes from step to step: `3–9`, `3–10`, `3–11`.
- A list exactly as tall as the screen shows no range.
- After a failed refresh, `updated` keeps the minute of the cache's fetch.

**Ambiguous in the spec:** what happens when the states or the next attempt cannot fit at all. The spec says they "stay" but not how they are cut.

**Not verified:** the look and width on the user's own terminal. A hand check is in the README.

## Coordinator's sorting

- **No faults.** One old check brought up to date for D127.
- **Parts that "stay" but do not fit** (the market states below about 22 columns, the next attempt below 48): once every part that can be left out is gone, the line is cut at the screen's edge. Decided by nobody: Q138, built as recommended (cut at the edge).
- **S9.44 moves the times in the cache file:** the only check that edits a file the tool keeps; accepted, since a day of real time cannot pass in a check. Noted in the feature map.
- The coordinator's rerun of the ordinary checks: in the PR.
