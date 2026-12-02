# Verification report: slice 7, increment 1 (groups off and the sort mark)

## The verifier's summary (unedited)

All 13 criteria of slice 7, increment 1 pass on the real build. I added 2 checks in `verification/movers_increment1_verify_test.go`: one holds the 13 criteria as subtests, the other records what I saw outside them. Both pass; the file runs in about 12 s. The final run of all ordinary checks passes with no failures and took 7 min 30 s. Committed as ba30880 on `slice7/1-verify`. No timing check failed, so nothing needed a rerun.

The main check is one view with two groups, `Um` (MSFT, AAAA3, ITUB4, PETR4) and `Dois` (AAPL, PETR4, VALE3). PETR4 is in both groups. AAAA3 is not found and sorts first by ticker, so only the "rows without a quote go last" rule can put it last. Keys in order: `g s g g g s g ? x q`, then a new start.

**What the checks saw:**
- **S9.17:** in file order the column header has no mark.
- **S9.40, S9.41:** after `g`: `MSFT AAAA3 ITUB4 PETR4 AAPL PETR4 VALE3`, no headers, PETR4 twice.
- **S9.34, S9.28:** sorted by day change with groups off: `PETR4 PETR4 MSFT VALE3 AAPL ITUB4 AAAA3`.
- **S9.14:** the status line reads `● B3 open · ● US open · sort: day change · no groups · updated 03:59 · ? help`.
- **S9.15, S9.16:** the column header reads `CHANGE ▼` and `TICKER ▲`, with groups on and off.
- **S9.13:** `Um (4) · 2▲ 1▼` and `Dois (3) · 1▲ 1▼` come back, each above its own rows, sorted inside the group.
- **S9.12:** no group header after `g` in day-change order.
- **S9.42:** sorted by ticker after `g`, AAAA3 is last.
- **S9.8:** the help lists `q quit (Ctrl+C too)`, `r refresh now`, `s sort: ...`, `g groups off and on`, `↑ / k`, `↓ / j` and `? this help`.
- **S9.43:** after quitting with groups off, a new start shows both headers again.

**Old check I rewrote:** `TestVerifyView_S10_3_NoDetailOnKeys`, for D127. It no longer counts the column header as a new line when its sort mark changes after `s`.

**Outside the criteria:**
- With no group in the config, `g` adds `· no groups` to the status line and changes nothing else.
- `g` on a scrolled list keeps it scrolled (`rows 4–12`, then `rows 6–16`). `g s g` ends grouped and sorted by day change.
- On a narrow terminal the mark stays with its column: `CHANGE ▼` over the percent once the change value is dropped (70 down to 30 columns), `TICKER ▲` at 40. At 25 columns the header is cut to `CHANG`.
- `· no groups` leaves the status line together with the sort; both are gone at 50 columns.
- With 20 tickers, `g` gives 20 rows with no headers and `s` sorts them correctly.
- The help still says `scroll up one line`; the cursor of D121 is a later slice.

**Ambiguous in the spec:** whether `g` should do anything, or show `no groups`, when the config has no groups.

**Not verified:** the look on the user's own terminal. A hand check is in the README.

## Coordinator's sorting

- **No faults.** One old check brought up to date for D127h.
- **`g` with no groups in the config:** Q139, built as recommended (it still turns groups off, and the status line says so).
