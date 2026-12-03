# Hand checks: the cursor row and closed rows (slice 9)

Run against the stand-in source, as set up in `../readable-list/hand-checks.md` (the `brlh` alias). Afterwards: `kill %1`.

1. **The cursor.** `brlh` with your own watchlist (18 tickers in 3 groups) in a window too short for all of them. Look for: `▸` on the first row, its ticker bold; `j`/`k` and the arrows move it one row at a time, passing over group headers; the list scrolls only when the cursor reaches the screen's edge; `rows a–b of 18` follows. At the first and last row, the key that would leave does nothing.
2. **`▸` in your font.** Look for: one cell wide; every line of the list still aligned with the column header.
3. **The cursor keeps its ticker.** Put the cursor on AAPL, press `s`, `g`, `s`: it follows AAPL. Edit the config to remove AAPL and save: the cursor goes to the first row.
4. **Closed rows dimmed.** Against the real source at a time when B3 is open and the US closed (São Paulo 10:00 to 11:30, before the US open), look for: US rows' tickers, prices, low, bar and high dim; their change and sparkline in colour; B3 rows plain. After both markets close, nothing dimmed. Whether dimming helps or hides is worth a note.
5. **`NO_COLOR`.** `NO_COLOR=1 brlh`: `▸` still marks the cursor; no dim, no bold.
