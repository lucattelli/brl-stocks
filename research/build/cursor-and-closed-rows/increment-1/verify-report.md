# Verification report: slice 9, increment 1 (the cursor row)

## The verifier's summary (unedited)

All 8 criteria of slice 9, increment 1 pass on the real build. I added 3 checks in `verification/cursor_increment1_verify_test.go`, all passing; the file runs in about 8 s. The final run of all ordinary checks passes with no failures and took 7 min 44 s. Committed as 4c4abe0 on `slice9/1-verify`. No timing check failed.

The main check uses two groups, Um (MSFT, PETR4) and Dois (AAPL, VALE3), so the first row sits under a header. "Nothing changes" means the screen stays the same for 2 s after the key.

**What the checks saw:**
- **S1.29:** at start there is one mark, `▸ MSFT`, in the first cell of the two-cell margin.
- **S9.6:** `j` moves the cursor to PETR4, and later to VALE3.
- **S9.25:** `down` from PETR4 passes over the header `Dois (2) · 0▲ 1▼` and lands on AAPL.
- **S9.26:** `down` on the last row changes nothing.
- **S9.7:** `k` and `up` move the cursor back through AAPL, PETR4 (over the header) and MSFT.
- **S9.37:** `up` on the first row changes nothing.
- **S16.18:** the cursor row's ticker is bold; the other tickers are plain.
- **S16.13:** with `NO_COLOR`, `▸ MSFT` is still there with no styling, and `j` moves it.

**Old checks I rewrote:**
- For D121 and D130, the row helpers (`rowLines`, `lineOf`, `viewBody`, `visibleRows`, `screenLineUnder` and S10.3's check) now read the cursor mark as a space. That alone fixed about 80 checks.
- For D121, the keys now move the cursor instead of scrolling:
  - `TestVerifyView_S9_6_7_ScrollByScreenLine` follows the cursor row by row across the headers.
  - `TestVerifyView_S2_4_S9_6_7_Scroll` follows the cursor, and for S2.4 presses `j` until the list scrolls.
  - `TestVerifyView_S9_11_LeftRightDoNothing` now scrolls the list by moving the cursor past the bottom row.
  - `TestVerifyView_S9_8_Help` now expects `cursor` where it expected `scroll`.

**Outside the criteria:**
- The cursor rests on a not-found row like any other.
- It stays on its ticker after `s` and after `g`.
- With one row, `j` and `k` do nothing. With an empty config there is no mark.
- On 25 rows in 15 lines the cursor goes down to the last line before the list scrolls, and then the list scrolls with it.
- The help now reads `↑ / k    cursor up one row` and `↓ / j    cursor down one row`.

**Ambiguous in the spec:** nothing new.

**Not verified:** the look on the user's own terminal. A hand check is in the README.

## Coordinator's sorting

- **No faults.** About 80 old checks brought up to date by one helper change (the cursor mark read as a space), and the scroll and help checks rewritten for D121.
