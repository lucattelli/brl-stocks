# Test report: slice 6, increment 3 (the status line's parts)

## The test writer's summary (unedited)

I wrote 7 tests, one per criterion, in `internal/app/readable_increment3_acceptance_test.go` and committed them as faa7c70 on `slice6/3-tests`. The briefs copy is left uncommitted. `go vet` is clean, and the rest of the suite still passes against the current build.

**Fail now (5), all on their assertions:**
- S9.18: the status line has no `rows 1–16 of 18 ↓`.
- S9.31: no row range at all.
- S9.21: the line does not end with `? help`.
- S9.24: no `updated 10:42`.
- S9.44: no `updated 23/11`; the cache was filled two days earlier on the view's clock.

**Pass at once (2), each shown failing in a copy outside the repository:**
- S9.19 passes because the build shows no row range yet. With an unknown config key `"rows 1–2 of 3"` added, the warning put that text in the status line and the test failed.
- S9.45 passes because the build shows no `updated` yet. With an unknown key `updated` added, the warning put `updated` in the status line and the test failed.

**Skipped:** none. I found no ambiguity in the spec.

**Beyond a criterion's text:**
- "room for 16 rows" is found from frames: I shrink a terminal one line at a time until exactly 16 rows show, then start a fresh view at that height.
- I added a helper, `openSized`, that opens the view at a chosen size. It copies `openView`, which has a fixed size.
- S9.31 uses three groups of six and a screen with room for 10 rows.

**Old test changed:** the helpers behind S12.7 and S12.8 in `view_increment6`. With `? help` and `updated` dropped before the sort (D127), the old widths would have kept the sort. Their widths now come from the market states and warning, with and without the sort, leaving out help and `updated`. Without those two parts nothing changes, and both tests still pass.

**At risk:** S11.18's check that "the status line says nothing of 20" may fail once `updated HH:MM` holds a 20. That does not happen in this machine's time zone (−03), so I left it unchanged.

**Boundary:** nothing is missing.

### Follow-up, after the coordinator's message (unedited)

S11.18 is fixed in 7bde4ec on `slice6/3-tests`. A new helper, `withoutUpdated`, takes `updated HH:MM` or `updated DD/MM` out of the status line before both "20" checks. That covers the given and the then, which could also have passed falsely. It passes in local time (−03), with `TZ=UTC` and with `TZ=Asia/Karachi` (the clock reads 20:00). The build does not draw `updated` yet, so those runs do not yet exercise the fix.

## Coordinator's check and sorting

Checked: vet passes; 5 of the 7 fail before the build, 2 pass at once, each with a shown failure. S11.18's test depended on the machine's time zone once `updated` exists (CI runs in UTC): sent back and fixed before the build. No question.
