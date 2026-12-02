# Test report: slice 7, increment 2 (the size of the change and the price flash)

## The test writer's summary (unedited)

I wrote 12 tests (11 criteria plus `TestS16_3_Movers_NoColorMeansNoBoldOrFlash`) in `internal/app/movers_increment2_acceptance_test.go` and committed them as 0652ea5 on `slice7/2-tests`. The briefs copy is left uncommitted. Each runs with the criterion's watchlist and with 20 tickers. `go vet` is clean, and the rest of the suite still passes.

**Fail now (11):**
- S16.7, S16.8 and S16.27 fail because the change is not bold or dim.
- S16.9 fails on a control I added: in the same frame, VALE3 at +5,00% must be bold and ITUB4 at -0,10% dim.
- S1.26 fails because the price is not in reverse video; S1.27 stops at its given for the same reason.
- S1.28, S1.37, S1.38 and S2.11 stop at a control that the view does flash a changed price. Without it, these "not in reverse video" tests would pass on a build with no flash at all.
- S16.3 Movers stops at its given, since nothing is bold or reversed yet.

**Pass at once (1): S13.28.** Print never writes bold, dim or reverse. I showed a failure in a copy by feeding the assertion the view's frame instead of the table; it then found SGR 2.

**Skipped:** none. I found no ambiguity in the spec.

**Beyond a criterion's text:**
- The controls described above.
- A refresh is a press of `r` after 5 seconds, and must request PETR4 at once.
- S1.27 checks that no new request came in the 2 seconds.
- S1.37 fills the cache with a print two minutes before the view opens.
- S16.3 Movers uses VALE3 at +4,99%.
- The change cases use a close of 100: 103 gives +3,00%, 99.76 gives -0.24%, 100.25 gives +0,25%, 102.996 gives +3,00%.

**Old tests changed:** none.

**Boundary:** nothing is missing.

## Coordinator's check and sorting

Checked: vet passes. The controls in S16.9, S1.28, S1.37, S1.38 and S2.11 only guard against a vacuous pass (kept). S13.28's shown failure is weak (the assertion fed the view's frame); the coordinator shows it again after the build by making `print` take the view's styling for one run, see the PR.

Shown by the coordinator after the build: S13.28 run against a copy in which `print` takes the view's styling (`Emphasis: true`) fails on its assertion: "the table holds SGR 1", "the table holds SGR 2".
