# Verification report: slice 9, increments 2 and 3 (the scrolling list, the cursor's ticker)

## The verifier's summary (unedited)

All 9 criteria of slice 9, increments 2 and 3 pass on the real build, and no finding. I added 3 checks in `verification/cursor_increment2_verify_test.go`, all passing; the file runs in about 21 s. Every old check passed on this build, so none needed changing. The final run of all ordinary checks passes with no failures and took 9 min 45 s, longer than usual because other runs were using the machine. Committed as 89e7467 on `slice9/2-verify`.

**The scrolling list.** 18 tickers; I resized a view and counted rows to find the heights with room for 16 rows (120 x 20) and 10 rows (120 x 14).
- **S1.30:** the cursor on TSLA, the last row on screen (`rows 1–16 of 18 ↓`); after `down` it is on NFLX, still on screen (`rows 2–17 of 18 ↑↓`).
- **S2.4:** the summary line stays the same through all 17 keys while the list scrolls.
- **S9.20:** with the cursor on the last row, the status line shows `rows 3–18 of 18 ↑`.
- **S9.32:** with room for 10 and the cursor on the 14th row, it shows `rows 5–14 of 18 ↑↓`.

**The cursor's ticker.** Groups Um (PETR4, MSFT) and Dois (AAPL, VALE3), with the cursor on AAPL.
- **S9.27:** after `s` the cursor stays on AAPL, now the last row.
- **S9.35:** after `g` it stays on AAPL.
- **S9.38:** a save that adds ITUB4 above AAPL leaves the cursor on AAPL.
- **S9.36:** a save without AAPL puts the cursor on the first row, PETR4.
- **S9.39:** sorted by day change, with the interval at 10 s, the stand-in raised AAPL to +5.6%. The next refresh moved AAPL above VALE3, and the cursor stayed on AAPL.

**Outside the criteria:**
- Moving AAPL into the other group by a config save keeps the cursor on it.
- With groups off, a refresh that drops AAPL to the bottom keeps the cursor on it.
- With the cursor on the 20th of 20 rows, resizing to 20, 12 and 8 lines keeps it on screen (`rows 17–20 of 20 ↑` at 8 lines).

**Ambiguous in the spec:** nothing new.

**Not verified:** the look on the user's own terminal. A hand check is in the README.

## Coordinator's sorting

No faults; no old check changed; no question.
