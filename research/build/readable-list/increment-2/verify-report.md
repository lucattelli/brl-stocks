# Verification report: slice 6, increment 2 (dim text, yellow, the market dots)

## The verifier's summary (unedited)

All criteria of increment 2 pass on the real build. I added 3 checks in `verification/readable_increment2_verify_test.go`, all passing. They hold S5.18 in two variants and 11 criterion subtests. Attributes and colours are read from the emulator's cells, never from the raw codes. The file runs in about 3 s. The final run of all ordinary checks passes with no failures and took 7 min 13 s. Committed as f3fec10 on `slice6/2-verify`.

**What the checks saw:**
- **S16.5, S16.19–S16.21:** the column header, `R$`/`US$`, the names and the `HH:MM` are dim; the prices are plain.
- **S16.14:** the error line `source unreachable: 1 row not updated · next attempt 03:09` is palette 3 (yellow).
- **S16.15, S16.25:** `●` is palette 2 (green); `○` has no colour and is not dim.
- **S5.5:** the status line reads `● B3 open · ○ US closed · sort: file order`.
- **S5.18:** `○ B3 unknown · ○ US unknown`, both with status 503 and with no connection.
- **S16.3:** with `NO_COLOR` set, no cell is styled and there are no colour codes, in the view, in `print` through a pipe, and in `print` on a terminal. The text is identical to the colour run. The colour run is the control: it does have styled cells, so the check can fail.

**Old checks I rewrote, all for D127.** They failed only because of the new dots; the product does what the spec now says.
- The S5.5 checks in `TestVerifyView_S5_4_5_USClosed` and `TestVerifyView_S5_3_ClosedMarketNotRequested` now expect `● B3 open · ○ US closed`.
- The checks that read only the market states (S5.1, S5.7, S5.8, S5.12, S5.14) now read the status line through `marketText`, which drops the dots.

**A real view screen (120 columns):**
```
TICKER  NAME                    LAST  CHANGE   ...  TIME   TODAY
PETR4   Petrobras PN        R$ 38,42   +0,31  +0,81% ... 03:08  ▁▂▃▃▄▅▆▆▇█
Brasil (4) · 0▲ 1▼
XXXX9   —                  not found       —  ...
BBDC4   —                          —       —  ...
source unreachable: 1 row not updated · next attempt 03:09
● B3 open · ○ US closed · sort: file order
```
`print` with `NO_COLOR` gives the same table with no escape codes at all.

**Outside the criteria:**
- In the not-found and no-data rows, only the name column's `—` is dim; the ticker, `not found` and the other `—` are plain.
- On a narrow terminal the error line is cut with no `…`, and the next-attempt time goes first: at 40 columns it ends `1 row not updated ·`.
- The status line with dots is 42 cells. At 40 columns the sort is cut mid-word (`sort: file ord`) instead of left out whole as 7.3 says. At 20 columns the market states are cut (`● B3 open · ○ US clo`).
- `updated HH:MM` and `? help` are not in this build.
- AAPL is not dimmed although its market is closed while B3 is open (D120, a later increment).

**Ambiguous in the spec:** whether the `—` placeholders and `not found` should be dim. The spec says a row's name is dim, but not whether that applies when the name is a `—`.

**Not verified:** how dim and yellow look in the user's own terminal. A hand check is in the README.

## Coordinator's sorting

- **No faults.** Old checks brought up to date for D127 (the dots).
- **The `—` placeholders:** Q136, reworded to what is built: the name column's `—` is dim, as the name column is dim whatever it holds; the other `—` and `not found` are plain.
- **The sort cut mid-word on a narrow terminal:** what a too-wide status line leaves out (D127i) is increment 4's; the verifier of increment 4 checks it. Not a fault of this increment.
- **The error line cut with no `…`:** unchanged behaviour of slice 2 (D19: at most one line); the spec says nothing about cutting it. No question.
- **AAPL not dimmed:** D120 is slice 9's.
- The coordinator's own rerun of the ordinary checks: in the PR.
