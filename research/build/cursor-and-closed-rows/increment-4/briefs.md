# Briefs: the cursor row and closed rows (slice 9), increment 4

Written on 2026-12-02. The three roles' first briefs are in `../../readable-list/increment-1/briefs.md` and still hold. In a new session, start fresh agents from those first briefs plus the message below.

## Test writer: increment 4

Slice 9, increment 4: rows of a closed market dimmed (spec 7.3 "Closed market", "Styling"; D120, D129, D131/P69). Criteria (7): S16.10, S16.11, S16.12, S16.23, S16.24, S16.26, S16.28. A market is open or closed by the trading period the stand-in returns and the view's clock. Also show S16.3 again with a dimmed row under `NO_COLOR` (`TestS16_3_ClosedRows_...`). A new file: `internal/app/closed_increment4_acceptance_test.go`. Commit message: "Slice 9, increment 4: acceptance tests for closed rows dimmed (N)".

## Builder: increment 4

Slice 9, increment 4: make `internal/app/closed_increment4_acceptance_test.go` pass. While another market is open, a row of a closed market is dim: its ticker, last price, day low, range bar and day high; its change value, percent and sparkline keep their own colour and styling; the cursor row's ticker stays bold and not dim; when all markets are closed nothing is dimmed for it; summary entries are never dimmed (D120, D129, D131). Text is dim or not: two causes do not add up. Nothing of it with `NO_COLOR` or in `print`. Same rules as your first brief. Commit message: "Slice 9, increment 4: build closed rows dimmed".

## Verifier: increment 4

Slice 9, increment 4 through the real build: S16.10–S16.12, S16.23, S16.24, S16.26, S16.28. Outside the criteria, look at: a market closing while the view is open (the row dims at the close), USD/BRL rows (its own session), a not-found row of a closed market, a closed row with a big move (bold change), the cursor moving onto and off a dimmed row, `NO_COLOR`, `print`. New file: `verification/closed_increment4_verify_test.go`. Same rules as your first brief. Commit message: "Slice 9, increment 4: verify closed rows dimmed".
