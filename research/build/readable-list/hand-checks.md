# Hand checks: readable list (slice 6)

What only a person can judge, on the terminals you use. Run each against the stand-in source, never the real one. Setup, once:

```sh
cd ~/Programming/prototyping/brl-stocks
mkdir -p /tmp/brl-hand/cfg/brl-stocks /tmp/brl-hand/cache
mise exec -- go build -o /tmp/brl-hand/brl-stocks ./cmd/brl-stocks
mise exec -- go build -o /tmp/brl-hand/standin ./verification/standin
/tmp/brl-hand/standin -addr 127.0.0.1:18765 &
cp ~/.config/brl-stocks/config.toml /tmp/brl-hand/cfg/brl-stocks/config.toml   # your own watchlist
alias brlh='BRL_STOCKS_SOURCE_URL=http://127.0.0.1:18765 XDG_CONFIG_HOME=/tmp/brl-hand/cfg XDG_CACHE_HOME=/tmp/brl-hand/cache /tmp/brl-hand/brl-stocks'
```

Afterwards: `kill %1`.

1. **Glyph widths.** `brlh`, at full width. Look for: every row's columns line up under the column header; the group headers' `▲ ▼` and the status line's `● ○` each take one cell (nothing after them is pushed right or overlaps). Some fonts draw these two cells wide; if yours does, say which terminal and font.
2. **Dim text is readable.** Same screen, in your usual theme, light and dark if you use both. Look for: the column header, `R$`/`US$`, names and quote times are visibly quieter than prices and changes, yet readable.
3. **Bold and colour of the group headers.** Look for: the group's name bold; `N▲` green and `N▼` red, `0▲`/`0▼` plain; the row count and `·` not bold.
4. **The error line in yellow.** Stop the stand-in (`kill %1`), press `r`, wait for the error line. Look for: yellow, readable in your theme. Start the stand-in again.
5. **The status line on a narrow terminal.** Make the window narrower step by step down to about 40 columns. Look for: `? help` goes first, then `updated`, then the sort, then the row range; nothing is cut mid-word until only the market states are left.
6. **`NO_COLOR`.** `NO_COLOR=1 brlh`. Look for: no colour, bold or dim anywhere, and everything still readable (group headers set apart by the blank line).
7. **`print`.** `brlh print` and `brlh print | cat`. Look for: group headers with their digest and a blank line above; names cut with `…`; no bold or dim; colour only on the change, and none through the pipe.
