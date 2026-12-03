# Build report: slice 7, increment 2 (the size of the change and the price flash)

## The builder's summary (unedited)

Slice 7, increment 2 is built and committed: 2d34121 "Slice 7, increment 2: build the size of the change and the price flash" on `slice7/2-build`. The briefs were left out of the commit. All 374 top-level tests pass, none fail and none are skipped, including the 12 of `movers_increment2_acceptance_test.go`. The `-race` suite passed twice, in 144 and 134 seconds. gofmt and vet are clean.

**What I built**
- `internal/render/render.go`:
  - `changeCell` styles the change value and percent with one SGR sequence, for example `ESC[32;1m`. The colour comes from the sign as shown. In the view only, the cell is bold when the percent rounded to 2 decimals is 3.00 or more either way, and dim when it is under 0.25.
  - New `View.Flash`: it puts the price number in reverse video, and the currency symbol stays dim.
  - New `PriceShown`: the price as shown, for comparing.
- `internal/tui/tui.go`: `answered` records which rows have had a source answer in this run. A row flashes only when it gets an answer after its first one in this run, and the price as shown changed. One 2-second wait through `Options.Tick` ends that refresh's flashes, matched by a wait number. With no `Tick` (no clock in a test), there is no flash. Summary entries are never compared.

**Choices**
- Only the view's own refreshes start a flash. A new price merged in from the cache file, written by another process, does not flash.
- A change shown as zero is dim, since 0.00 is under 0.25.

**Hand run** (real binary, real clock, stand-in): after `r` the price was drawn as `ESC[7m40,00ESC[m   ESC[32;1m+1,89ESC[m`. 2.5 seconds later `40,00` was redrawn without reverse video.

**Verification**: only `TestVerifyView_S10_3_NoDetailOnKeys` fails, the sort mark that is being brought up to date elsewhere. `S12_7_8` passed in this run, and nothing else failed.

Nothing in the design turned out wrong.

## Coordinator's check and sorting

- No test file changed in the build commit.
- **A price from another process, merged from the cache, does not flash:** a choice the spec does not make (D127f says "a refresh"). Q140, built as recommended (no flash: the view flashes what its own refresh brought).
- **A change shown as zero is dim:** follows D123 (0.00 is under 0.25). No question.
- **`ESC[m` on the real terminal:** the library's own reset; frames carry `ESC[0m` (design). No change.
