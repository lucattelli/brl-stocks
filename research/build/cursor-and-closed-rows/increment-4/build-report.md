# Build report: slice 9, increment 4 (closed rows dimmed)

## The builder's summary (unedited)

Slice 9, increment 4 is built and committed: 1d7d123 "Slice 9, increment 4: build closed rows dimmed" on `slice9/4-build`. The briefs were left out of the commit. All 425 top-level tests pass, none fail and none are skipped, including the 8 of `closed_increment4_acceptance_test.go` and the tests of increments 2 and 3. The `-race` suite passed twice, in 238 and 242 seconds; the machine was loaded. gofmt and vet are clean.

What I built (`internal/render/render.go` only):
- `closedWhileAnotherOpen(in)`: the row's market is known and closed while B3 or US, whichever is the other, is open. When both are closed, nothing is dimmed.
- `dimCell` also dims such a row's ticker, last-price number, day low, range bar and day high. The change value, percent and sparkline keep their own styling. The cursor row's ticker stays bold and is not dim.
- Text is dim once, whatever its causes: the name, symbol and time are already dim.
- `print` (no emphasis) and `NO_COLOR` get none of it. Summary entries are untouched.

Choices:
- A flashing price on a closed row is dim and reversed together (`ESC[2;7m`).
- A market shown as `unknown` does not dim its rows.

Hand run (stand-in, US closed, real renderer), the MSFT row:
`\x1b[2mMSFT\x1b[m … \x1b[2mUS$\x1b[m \x1b[2m512.30\x1b[m   \x1b[32m+2.05\x1b[m  \x1b[32m+0.40%\x1b[m  \x1b[2m509.10\x1b[m  \x1b[2m├────●─┤\x1b[m  \x1b[2m513.00\x1b[m`

Verification: 60 checks fail, all of the view. Those I looked at wait for rows found by their first word, which the cursor row's `▸` breaks, or for scrolling by a line. That includes the five `TestVerifyReadable3_*` checks: S9_31 waits on `rowsShown`, which uses the same helper. No `print` check fails. Nothing in the design turned out wrong.

## Coordinator's check and sorting

- No test file changed in the build commit.
- **A flashing price on a closed row, dim and reversed:** both rules apply to the same text (D120, D127f); the flash stays visible. No question.
- **An unknown market does not dim its rows:** D120 dims a row of a closed market; `unknown` is not closed (D74). No question.
- **Failing checks:** the builder's branch predates the verification updates for the cursor (slice 9 increment 1's checks); for the verifier.
