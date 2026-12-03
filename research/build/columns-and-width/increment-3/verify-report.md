# Verification report: slice 8, increment 3 (the sparkline's colour and the stale mark)

## The verifier's summary (unedited)

All 6 criteria of slice 8, increment 3 pass on the real build. I added 2 checks in `verification/columns_increment3_verify_test.go`, both passing; the file runs in about 11 s. The final run of all ordinary checks passes with no failures and took 7 min 59 s. Committed as 17b1bc1 on `slice8/3-verify`. No timing check failed.

Each row's previous close and series are set at the stand-in, and colours are read cell by cell from the emulator.

**What the checks saw:**
- **S10.5:** previous close 10, prices 11 to 30: all 20 characters green.
- **S10.6:** previous close 40, same prices: all red.
- **S10.7:** prices 9, 10, 11 draw `▁▅█` as red, no colour, green.
- **S10.26:** prices 9, 9, 11, 11 draw `▁▁██` as red, red, green, green.
- **S16.6, S16.22:** a stale row reads `05:12 !10s`; the mark is yellow and not dim, and the time before it stays dim.

**Old checks I rewrote, for D117** (`TestVerifyView_S10_SparklineShapes`):
- `/S10_5`: the stand-in's PETR4 series starts at its previous close, so the first character now has no colour and the other 19 are green.
- `/S10_7`: VALE3's prices (61) are all below its previous close (61.07), so all ten characters are now red, although its day change shows as zero. Before D117 the whole sparkline took the day change's single colour.

**Outside the criteria:**
- A series crossing the previous close many times (9, 11, 9, 11, 10, 12, 8, 10.01, 9.99 against 10) is coloured price by price: red, green, red, green, none, green, red, green, red.
- A flat series at the previous close draws `▄` throughout with no colour.
- At a width with a 10-character sparkline, the sampled characters follow the same rule.
- A stale row keeps its sparkline and its colours.
- With `NO_COLOR` no sparkline character is coloured.

**Ambiguous in the spec:** a row like VALE3 shows a zero day change in plain text but a fully red sparkline. That follows D117, but the user may read it as a contradiction.

**Not verified:** the colours in the user's own palette. A hand check is in the README.

## Coordinator's sorting

- **No faults.** One old check brought up to date for D117.
- **A zero day change with a red sparkline:** follows D117: the day change is the last price against the previous close, shown with two decimals, while each sparkline character compares its own price. Q141 (raw or as shown) decides the edge. Noted in the hand checks.
