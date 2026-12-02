# Hand checks: columns and width (slice 8)

Run against the stand-in source, as set up in `../readable-list/hand-checks.md` (the `brlh` alias). Afterwards: `kill %1`.

1. **The drop order on your screen.** `brlh` in a wide window, then narrow it slowly to about 35 columns. Look for, in order: the sparkline from 20 characters to 10; long names cut to 12 with `…`; the range bar gone; the day low and high gone; the sparkline gone; the name gone; the change value gone. Ticker, price, percent and time stay. Widen again: the same steps back.
2. **The range bar in your font.** At full width, look for: `├`, `─`, `●` and `┤` joined in one line with no gaps, each one cell wide, and the bars of every row starting in one column.
3. **The sparkline's colours.** On your own watchlist against the real source, on a day with moves both ways, look for: a row that crossed its previous close shows red and green characters, the crossing visible; whether that reads well beside the day change's single colour. A row whose change shows `+0,00%` can have a sparkline all red or all green (the price sits a little below or above the close): say if that confuses.
4. **The stale mark.** Stop the stand-in, press `r` after 10 seconds, wait a minute. Look for: `!1m` in yellow beside a dim time.
5. **The long run of the cache (S15.3, QR8)**, now that a row keeps 20 prices: `BRL_VERIFY_LONG=1 mise exec -- go test -tags verification ./verification/ -run TestVerifyLong -v -timeout 9h` (eight hours; a shorter run with `BRL_VERIFY_LONG_DURATION=2h`). Look for: pass.
6. **`print`.** `brlh print`. Look for: the range bar in every row with a quote, aligned; no sparkline.
