# Verification report: slice 9, increment 4 (closed rows dimmed)

## The verifier's summary (unedited)

All 7 criteria of slice 9, increment 4 pass on the real build. I added 3 checks in `verification/closed_increment4_verify_test.go`, all passing; the file runs in about 31 s. Every old check passed on this build, so none needed changing. The final run of all ordinary checks passes with no failures and took 10 min 19 s, longer than usual because other runs were using the machine. Committed as 7677c71 on `slice9/4-verify`.

The setup: PETR4 and VALE3 on B3 (open), AAPL, MSFT and GOOG on the US market (closed); AAPL at -1.00%, GOOG at +5.00%. Each part of a row is read cell by cell from the emulator.

**What the checks saw:**
- **S16.10:** with the cursor on PETR4, the US rows' ticker and price are dim, and so are their low, bar and high.
- **S16.12:** AAPL's `-1.00%` is red.
- **S16.24:** AAPL's percent is not dim.
- **S16.26:** the `S&P 500` entry in the summary line is plain.
- **S16.23:** with the cursor on AAPL, the B3 tickers are not dim.
- **S16.28:** with the cursor on AAPL, its ticker is bold and not dim; the rest of its row stays dim.
- **S16.11:** with both markets closed (`○ B3 closed · ○ US closed`), no ticker is dim.

**Outside the criteria:**
- GOOG's `+5.00 +5.00%` stays bold on a dimmed row.
- When the cursor moves on from AAPL, AAPL's ticker is dim again.
- With `NO_COLOR` nothing is styled, and `print` on a terminal has no dim cell.
- A US session ending while the view is open: AAPL was plain under `● US open` and dim 579 ms after the session ended.
- A not-found US row (`US:ZZZZ`) has its ticker dimmed too.
- `USDBRL` in the config is read as a US ticker (D30), not as the dollar, so a USD/BRL row with its own session cannot be written.

**Ambiguous in the spec:** whether a not-found row belongs to its market for dimming, and whether USD/BRL can ever be a row.

**Not verified:** how dim looks in the user's own terminal. A hand check is in the README.

## Coordinator's sorting

- **No faults; no old check changed.**
- **A not-found row of a closed market is dimmed:** its market comes from the ticker's shape or prefix (D30), so it is a row of that market (D120). No question.
- **USD/BRL as a row:** `USDBRL` written in the watchlist is a US ticker by D30; USD/BRL is a summary entry only (D11, D42). No question.
