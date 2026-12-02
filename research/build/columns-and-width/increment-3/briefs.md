# Briefs: columns and width (slice 8), increment 3

Written on 2026-12-02. The three roles' first briefs are in `../../readable-list/increment-1/briefs.md` and still hold. In a new session, start fresh agents from those first briefs plus the message below.

## Test writer: increment 3

Slice 8, increment 3: the sparkline's colour per character, and the stale mark (spec 7.3 "Sparkline", "Styling"; D117, D126). Criteria (6): S10.5 (reworded), S10.6 (reworded), S10.7 (reworded), S10.26, S16.6, S16.22. Replace the old tests of S10.5, S10.6 and S10.7 (the sparkline coloured by the day change). A stale row needs a failed refresh, as earlier tests set it up. A new file: `internal/app/columns_increment3_acceptance_test.go`. Commit message: "Slice 8, increment 3: acceptance tests for the sparkline's colour and the stale mark (N)".

## Builder: increment 3

Slice 8, increment 3: make `internal/app/columns_increment3_acceptance_test.go` pass. Each character of the sparkline in green when its price is above the row's previous close, red when below, none when equal (D117); at either width, after sampling. A stale mark (`!12m`) in the palette's yellow and not dim (D126). Nothing of it with `NO_COLOR`. Same rules as your first brief. Commit message: "Slice 8, increment 3: build the sparkline's colour and the stale mark".

## Verifier: increment 3

Slice 8, increment 3 through the real build: S10.5–S10.7, S10.26, S16.6, S16.22. Outside the criteria, look at: a series that crosses the previous close several times, a flat series at the previous close, the 10-character sparkline on a narrower terminal, a stale row's sparkline, `NO_COLOR`. Bring up to date any old check that expects the sparkline in one colour (D117). New file: `verification/columns_increment3_verify_test.go`. Same rules as your first brief. Commit message: "Slice 8, increment 3: verify the sparkline's colour and the stale mark".
