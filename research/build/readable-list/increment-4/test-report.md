# Test report: slice 6, increment 4 (a narrow status line)

## The test writer's summary (unedited)

I wrote 8 tests in `internal/app/readable_increment4_acceptance_test.go` and committed them as 5245da0 on `slice6/4-tests`. The briefs copies are left uncommitted. `go vet` is clean, and the rest of the suite still passes.

**How widths are measured:** I read the whole status line at 400 columns and split it into parts at ` · `. A width is the cell count of the kept parts joined in order. Each given is tested at its two ends: the narrower width, and one cell under the wider one.

**Fail now (3), on their assertions; the build cuts the line where it should drop parts:**
- S9.23: `updated 12:0` is still shown, cut.
- S9.33: the row range is cut.
- S9.46: the next attempt is cut off.

**Pass at once (5), each shown failing in a scratchpad copy with its given width changed:**
- S9.22 fails at 399 columns, where `? help` shows. It passes now only because cutting the line already removes the full `? help` text. The criterion states nothing more, so the test cannot tell a cut hint from one left out.
- S9.29 fails at 30 columns, where there is no `updated`.
- S9.30 fails at 20 columns, where the sort is cut.
- S12.7 fails at 399 columns, where the sort shows.
- S12.8 fails at 20 columns, where the warning is cut.

**Skipped:** none. I found no ambiguity in the spec.

**Beyond a criterion's text:** I pick out the parts by their spec wording: `? help`, `updated `, `sort: `, `rows N–M of K`, market states ending in open, closed or unknown, and for S9.46 the part holding the next attempt's time. In S12.7 and S12.8, the warning is whatever parts are left. S9.46 uses a cache, then a rate-limit refusal, with the next attempt 5 minutes later.

**Old tests changed:** S12.7 and S12.8 were reworded (D127), so I deleted their old tests and the helpers only they used from `view_increment6`.

**Boundary:** nothing is missing.

## Coordinator's check and sorting

Checked: vet passes on `slice6/4-tests`. Five tests pass at once, each with a shown failure at a changed width. S9.22 passes against a line that is cut rather than shortened, since the criterion asks only that `? help` is absent; S9.23 and S9.29, its neighbours, tell the two apart. No question.
