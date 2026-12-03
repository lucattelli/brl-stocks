# Verification report: slice 7, increment 2 (the size of the change and the price flash)

## The verifier's summary (unedited)

All 11 criteria of slice 7, increment 2 pass on the real build, and no finding. I added 5 checks in `verification/movers_increment2_verify_test.go`, all passing; the file runs in about 55 s. The final run of all ordinary checks passes with no failures and took 8 min 29 s. Committed as d598315 on `slice7/2-verify`.

**Timing:** in the first run of the old checks, `TestVerifyView_S5_8_RequestedAgainAfterClose/ended_60min_ago` failed by 7 ms: the second request came 11.007 s after the first, against a limit of 11 s. It passed when rerun alone and in the final full run, so it is not a finding. No old check needed rewriting.

Bold, dim and reverse video are read from the emulator's cells. The flash runs on the real clock: interval 10 s, the screen sampled every 25 ms, and the flash timed from the stand-in's answer.

**Size of the change (view, then `print`):**
- **S16.7:** BBDC4 `+3,00 +3,00%` is bold and green.
- **S16.27:** ABEV3 at +2.996% reads `+3,00%` and is bold.
- **S16.8:** GOOG `-0.24 -0.24%` is dim and red.
- **S16.9:** AMZN `+0.25 +0.25%` and WEGE3 `+0,25 +0,25%` are plain.
- **S13.28:** `print` on a terminal with changes of +5% and +0.10% shows no styled cell and no SGR 1, 2 or 7; colour is present (the control).

**Price flash (view):**
- **S1.28:** with no cache, the first quote is never in reverse video (118 samples over 3 s).
- **S1.26:** `38,50` is in reverse video 21 ms after the answer.
- **S1.38:** `R$` is never in reverse video.
- **S1.27:** the last reverse sample is 2.009 s after the answer; the check fails if any comes later than 2.25 s.
- **S2.11:** the Ibovespa changed to `159.000` in the same refresh and is never in reverse video.
- **S1.37:** the cached `38,42` shows at +26 ms and the answered `38,50` at +535 ms; neither is in reverse video.

**A real screen line during the flash:** `PETR4   Petrobras PN   R$ 38,50 ...`, with only `38,50` in reverse video. Summary line: `IBOV 159.000 +0,68%    S&P 500 6,812.40 -0.11%    USD/BRL 5,4321 +0,08%`.

**Outside the criteria:**
- -3.00% is bold and +0.24% is dim, as 7.3 says. A not-found row has no bold.
- The summary line has no bold or dim, even with the Ibovespa at +3.16% and USD/BRL at +0.05%.
- A stale row that recovers with a new price flashes for 2.0 s.
- Sorted by change, a row whose price drops moves to the bottom and flashes there.
- A resize during a flash neither ends nor restarts it.
- With 20 tickers all changing, all 20 prices are in reverse video at once.

**Ambiguous in the spec:** whether a stale row's recovery counts as "a refresh changes a row's last price". The build flashes it.

**Not verified:** how bold, dim and reverse look in the user's own terminal. A hand check is in the README.

## Coordinator's sorting

- **No faults.** No old check needed changing. One timing check (S5.8, 7 ms over its limit under load) passed on its reruns: the machine ran several suites at once.
- **A stale row's recovery flashes:** it is a refresh that changes the row's last price (D127f); a stale row keeps its last price shown (D19), so the change is visible. Decided; no question.
- **The summary line has no bold or dim:** 7.3 places the thresholds on a row's change; the summary line is not a row. Decided.
