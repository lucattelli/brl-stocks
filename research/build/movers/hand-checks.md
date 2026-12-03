# Hand checks: movers (slice 7)

Run against the stand-in source, as set up in `../readable-list/hand-checks.md` (the `brlh` alias). Afterwards: `kill %1`.

1. **Groups off.** `brlh`, press `s` (day change), then `g`. Look for: the group headers gone, one list from the highest percent to the lowest, `CHANGE ▼` in the column header, `sort: day change · no groups` in the status line. Press `g` again: the headers come back.
2. **The sort mark in your font.** Look for: `▼` and `▲` take one cell, and the columns to their right stay aligned.
3. **Bold and dim changes.** On your own watchlist (`brl-stocks` against the real source, at a time when markets moved), look for: changes of 3% or more bold, changes under 0.25% dim, and both readable in your theme. Whether the 3% and 0.25% thresholds feel right on a real day is worth a note.
4. **The flash.** `brlh`, wait 10 seconds, press `r` (the stand-in moves prices a little on each answer). Look for: changed prices in reverse video for about 2 seconds, the `R$`/`US$` not reversed, no flash on the first screen after start.
5. **`NO_COLOR`.** `NO_COLOR=1 brlh`, press `r` after 10 seconds. Look for: no bold, dim or reverse at all.
