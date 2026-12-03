# Briefs: columns and width (slice 8), increment 2

Written on 2026-12-02. The three roles' first briefs are in `../../readable-list/increment-1/briefs.md` and still hold. In a new session, start fresh agents from those first briefs plus the message below.

## Test writer: increment 2

Slice 8, increment 2: the range bar, on the view and on `print` (spec 7.3 "Range bar", "Narrow terminal", 7.4; D119, D124, D130/P61). Criteria (10): S1.22, S1.23, S1.24, S1.25, S1.34, S1.35, S1.36 (the `[view, print]` ones on each surface), S13.26, S1.18, S1.19. The bar is the first column dropped after the name shrinks to 12: the layouts your increment 1 tests measure gain one step (name at 12 with the bar; name at 12 without it). Bring your increment 1 helpers and tests up to date for that step (S1.20's "rows without the range bar" is now a layout of its own). Old tests whose exact lines or column places the bar changes, on either surface, are yours to rewrite (D119, D115). A new file: `internal/app/columns_increment2_acceptance_test.go`. Commit message: "Slice 8, increment 2: acceptance tests for the range bar (N)".

## Builder: increment 2

Slice 8, increment 2: make `internal/app/columns_increment2_acceptance_test.go` pass. Between the day low and high: `├`, six positions, `┤`, `●` at the position nearest the last price, `─` at the others; positions evenly spaced from low to high, halfway takes the higher, outside the range the nearest end, `●` at the third when low equals high; no colour, no heading; blank for a row without a quote (D119, D124, D130). In `print` too (D115). On a narrow terminal, after the name goes to 12, the bar is dropped first (D124). Same rules as your first brief. Commit message: "Slice 8, increment 2: build the range bar".

## Verifier: increment 2

Slice 8, increment 2 through the real build: S1.18, S1.19, S1.22–S1.25, S1.34–S1.36, S13.26, on the view and in `print` (pipe and terminal). Outside the criteria, look at: a last price outside the day's range, a day low of zero, very large prices (`R$ 12.345,67`), the bar's column alignment with 20 tickers, every width from 160 down to 20 with the bar. Bring up to date any old check whose exact line or column place the bar changes, on either surface. New file: `verification/columns_increment2_verify_test.go`. Same rules as your first brief. Commit message: "Slice 8, increment 2: verify the range bar".
