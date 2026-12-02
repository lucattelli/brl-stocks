# Verification report: slice 6, increment 1 (group headers and names)

## The verifier's summary (unedited)

All 14 criteria of this increment pass on the real build. I added 7 checks in `verification/readable_increment1_verify_test.go` and all of them pass. Five checks hold the 14 criteria as 30 subtests, and two record what I saw outside the criteria. The file runs in about 7 s. Committed as 2087f5d on `slice6/1-verify`.

**Final run of all ordinary checks: 7 min 19 s.** One check fails, the same in both full runs: `TestVerifyView_S9_6_7_ScrollByScreenLine` (S9.6, S9.7). D121 reworded S9.6/S9.7: the keys now move a `▸` cursor. The build has no cursor yet and still scrolls by one screen line. Since D127 the blank line above each header is a screen line too, so after j, down, j the top lines read `AAPL`, `Brasil`, `Brasil` where the old check expected `AAPL`, `Brasil`, `BBDC4`. I left it failing, as the brief says.

**Old checks I rewrote, all for D127 (the header now carries a digest and has a blank line above it):**
- the S4.1 checks for the view and `print`, and the S13.8 check: a header is now found as the line that starts with the group's name and ` (`.
- `otherLines`: it was reading headers as error lines (7.3 config-problem check, S11.11).
- the set-up of S9.11: it now only asks that the list be scrolled.

**A real view screen:**
```
IBOV 158.432 +0,32%    S&P 500 6,812.40 -0.11%    USD/BRL 5,4321 +0,08%

TICKER  NAME                             LAST  CHANGE   ...
PETR4   Petrobras PN                 R$ 38,42   +0,31  +0,81% ...
AAPL    Apple Inc.                 US$ 229.87   -1.12  -0.48% ...

Brasil (3) · 1▲ 1▼
VALE3   Vale ON  ...
LONG3   Companhia Exemplo de Te…  R$ 2.210,78 ...
```
On screen, `Brasil` is bold, `1▲` green and `1▼` red. Real `print` output shows the same header and rows, followed by `B3 open · US open`.

**Outside the criteria:**
- A group with no tickers shows as `Vazio (0) · 0▲ 0▼`. Zero counts have no colour.
- A 159-character group name is cut at the screen edge in the view, and its count and digest are lost. In `print` it is written whole.
- Headers stay whole down to 20 columns.
- On short screens a header can be the last list line with none of its rows below it, and the status line shows no row range.
- With 20 tickers, every count matches its rows.
- With `NO_COLOR` the view's text is unchanged and has no styling; `print` on a terminal has no colour codes.
- Not in this build (other increments): the margin, the `▸` cursor, dim text, the range bar.

**Ambiguous in the spec:**
- "Change shows as zero" when the change value reads `+0,00` but the percent reads `+0,04%` or `-0,04%`. The build counts such a row as neither up nor down, going by the value.
- The colour of zero counts (`0▲`, `0▼`) is not stated.
- How a header too wide for the screen should be cut is not stated.

**Not verified from outside:** how it looks on the user's own terminal. A hand check is in the README.

### Follow-up, after the coordinator's message (unedited)

I rewrote `TestVerifyView_S9_6_7_ScrollByScreenLine` to the interim scrolling, and the product passes it. The keys move the list one screen line at a time (D93, D92), and the blank line above a group header (D127) is now one of those lines. The comment and the feature-map row say that slice 9 replaces this check with the cursor (D121). The blank lines scroll as single lines, and no line is skipped or repeated. Top lines after j, down, j, down, j: `AAPL`, blank, `Brasil`, `BBDC4`, blank. Back up with k, up, k, up, k: `BBDC4`, `Brasil`, blank, `AAPL`, `PETR4`. The full run of all ordinary checks passes with no failures and took 7 min 44 s. Committed as 01ad370 on `slice6/1-verify`.

## Coordinator's sorting

- **The S9.6/S9.7 check:** not a fault. It asserted scrolling without the blank line of D127; the interim scrolling (D93 until D121 is built in slice 9) is decided, so the check was brought up to it, and the product passes.
- **No faults** were found.
- **Questions** (Round 24): Q133 (the colour of a zero count: built uncoloured), Q134 (a change value shown as zero with a percent that is not), Q135 (a group header wider than the screen). Q132 comes from the test writer.
- **A header as the last line of a short screen, with no rows under it:** follows from scrolling by a screen line (D93); slice 9's cursor scrolls to keep a row in sight. Noted, no question.
- **Not verified:** the look on the user's own terminal: hand check, gathered at the slice's close.
- The coordinator's own rerun of the ordinary checks: in the PR.
