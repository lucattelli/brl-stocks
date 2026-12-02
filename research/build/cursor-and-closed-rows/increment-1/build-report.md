# Build report: slice 9, increment 1 (the cursor row)

## The builder's summary (unedited)

Slice 9, increment 1 is built and committed: 52f802a "Slice 9, increment 1: build the cursor row" on `slice9/1-build`. The briefs were left out of the commit. All 409 top-level tests pass, none fail and none are skipped, including the 9 of `cursor_increment1_acceptance_test.go`. No old test failed, so there was nothing to stop on. The `-race` suite passed twice, in 219 and 226 seconds; the machine was loaded. gofmt and vet are clean.

What I built:
- `internal/render/render.go`: new `View.Margin` and `View.Cursor`. With `Margin`, the column header, the rows and the group headers start after two spaces, while blank lines stay empty. The cursor row starts with `▸ ` and its ticker is bold. Each layout's width counts the margin. `listLines` is moved out of `LinesAndRows`, and the new `ListRows` gives the rows in drawn order, a ticker in two groups twice. `print` has no margin and no cursor.
- `internal/tui/tui.go`: `j`/`k` and the up and down arrows now move the cursor by one row instead of scrolling. At either end of the list the key does nothing. After every message, `settle` puts the cursor back on its ticker, or on the first row when the ticker has gone. This covers a sort, `g`, a refresh and a config change. It then scrolls the list so the cursor row stays in sight. The help now says "cursor up/down one row".

Choices:
- With a ticker in the list twice, the cursor stays on the same place when that place still holds the ticker, and otherwise goes to the first occurrence.
- On the first row the list scrolls fully to the top, so a group header above it shows.

Hand run (real binary, stand-in): at start `▸ \x1b[1mPETR4\x1b[m`. After `jj` the cursor passed over the blank line and the `Brasil` header to VALE3, then ITUB4. `print` is unchanged.

Verification: 80 checks fail, almost every check of the view. The shared helper `screen.rowLines`/`lineOf` (verification/view_verify_test.go:68) finds a row by its first word. The cursor row's first word is now `▸`, so the first row is never found and the waits time out. The scroll checks (S9.6/7, S9.11) also expect the keys to scroll by a screen line. I saw nothing that points to a fault in the build. Nothing in the design turned out wrong.

## Coordinator's check and sorting

- No test file changed in the build commit.
- **A ticker in the list twice:** D128 says the cursor stays on its ticker, not which occurrence. Q142, built as recommended (the same place if it still holds the ticker, otherwise the first occurrence).
- **On the first row the list scrolls to the top**, showing the group header above it: follows "keep the cursor row in sight" with the least scrolling at the top; no question.
- **Failing checks:** they find rows by their first word or scroll by a screen line, which D121 and D130 changed; for the verifier.
