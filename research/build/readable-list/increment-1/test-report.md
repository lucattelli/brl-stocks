# Test report: slice 6, increment 1 (group headers and names)

## The test writer's summary (unedited)

Committed e16a064 on `slice6/1-tests`: "Slice 6, increment 1: acceptance tests for group headers and names (21)". New file `internal/app/readable_increment1_acceptance_test.go`. `go vet` clean; no panic, no hang.

**21 tests** (14 criteria; the seven `[view, print]` ones on each surface), each with a 20-ticker case.

**13 fail now**, on assertions: S4.5, S4.6, S4.8, S1.16 (view and print each), S13.25, S13.27, S16.16, S16.17, S16.29.

**8 pass at once**, each shown failing on a copy with one given changed:
- S4.1 view/print, S4.7 view/print: groups written US then Brasil.
- S13.8: rows swapped between the two groups.
- S1.33 view/print: source name `Apple Inc` (no dot).
- S13.29: group name carrying `\u001b[32m` in the TOML.

**Skipped:** none.

**Spec gaps:**
- S13.29's shown failure revealed that `print` writes control characters in a group name raw to the terminal; the spec says nothing.
- S4.7 holds trivially for a header found by name alone.

**Beyond the text:**
- S16.29 requires the exact digest as its given.
- S13.27 wants exactly one such line, with no surrounding spaces.

**Old tests changed:**
- Removed, replaced by the reworded ones: `TestS13_8_GroupNamesOnTheirOwnLines`, `TestS4_1_GroupHeadersInFileOrder`, `TestS4_1_View_GroupHeadersInFileOrder`.
- Header now found by name prefix (D127): S4.3 print and view (with `noHeaderBetween`), S9.5 (`rowsUnder`), S9.10. These still pass.
- Blank line above the US header added to the scroll model (D127): the grouped subtests of S9.6/S9.7 (`groupedLines`, `listOnScreen`, counts 12→13). These fail now. Their criteria were reworded for the cursor (D121), so a later increment must replace them.

**Inputs:** `IsTTY` is set both ways; no assigned criterion needs `NO_COLOR` set.

**Boundary:** lacks nothing. The existing `rowIndex` will not find a row behind `▸`; my helpers do.

## Coordinator's check and sorting

Checked on 2026-12-01: `go vet ./...` passes; against the build of slice 5, 13 new tests fail on their assertions, with S9.6 and S9.7 (their model now counts the blank line of D127); the rest of `internal/app` passes; no panic, no hang; 38 s.

- **Passing at once (8):** each has a shown failure by the writer, on a changed given. Accepted. S4.7 passes for any header found by name; its shown failure (the groups swapped) shows only the order. It stays as the criterion words it.
- **A control character in a group name** (from S13.29's shown failure): decided by nobody. It is behaviour that slice 1 built and that no criterion of this increment changes: Q132, asked in the PR; nothing is built for it here.
- **S16.29 and S13.27, beyond the text:** both only guard against a vacuous pass (a header with no digest; a line that merely contains the text). Kept.
- **S9.6 and S9.7:** they scroll by a screen line until slice 9 gives the keys to the cursor (D93, D121); the blank line of D127 is a screen line of the list. Their tests follow the list as it now is and must pass after this increment's build.
- **`NO_COLOR`:** no criterion of this increment sets it; S16.3 in increment 2 does.
