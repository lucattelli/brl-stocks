# Briefs: movers (slice 7), increment 2

Written on 2026-12-02. The three roles' first briefs are in `../../readable-list/increment-1/briefs.md` and still hold. In a new session, start fresh agents from those first briefs plus the message below.

## Test writer: increment 2

Slice 7 (movers), increment 2: the size of the day change, and the price flash (spec 7.3 "Day change" and "Price flash"; D123, D127f, D130/P64, P65, D131/P68, D137). Criteria (11): S16.7, S16.8, S16.9, S16.27, S13.28, S1.26, S1.27, S1.28, S1.37, S1.38, S2.11. The flash is a wait of 2 seconds on the view's clock: read the design's boundary section, "Styling", for how a test makes a refresh that changes a price and moves the clock (a test of the flash needs a `Clock`). S1.37 needs a cache from an earlier run and a source whose first answer differs. S13.28 is `print` on a terminal. Also show S16.3 again with a row over the threshold and a flashing price under `NO_COLOR` (name it `TestS16_3_Movers_...`). A new file: `internal/app/movers_increment2_acceptance_test.go`. Commit message: "Slice 7, increment 2: acceptance tests for the size of the change and the price flash (N)".

## Builder: increment 2

Slice 7, increment 2: make `internal/app/movers_increment2_acceptance_test.go` pass. In the view on a terminal: the change value and percent bold when the percent as shown is 3.00 or more either way, dim under 0.25 (D123, D130); when a refresh changes a row's last price as shown, the number (not the currency symbol) in reverse video for 2 seconds on the view's clock, not at start, not on a row's first answer of the run, a cached price included, not for summary entries (D127f, D130, D131, D137; design "Styling", "The price flash"). Nothing of it with `NO_COLOR` or in `print`. Same rules as your first brief. Commit message: "Slice 7, increment 2: build the size of the change and the price flash".

## Verifier: increment 2

Slice 7, increment 2 through the real build: S16.7–S16.9, S16.27, S13.28, S1.26–S1.28, S1.37, S1.38, S2.11. The flash's 2 seconds are on the real clock here: use the smallest refresh interval (10 s) and read the screen during and after. Outside the criteria, look at: a flash on a stale row's recovery, a flash while sorted by change (the row moves), a flash during a resize, bold on a not-found row, the thresholds on USD/BRL and the indices in the summary line (none expected), 20 tickers changing at once. New file: `verification/movers_increment2_verify_test.go`. Same rules as your first brief. Commit message: "Slice 7, increment 2: verify the size of the change and the price flash".
