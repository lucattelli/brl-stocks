# Notes for the factory: slice 7 (movers)

Written on 2026-12-02 by the coordinator, from the overnight run.

- **Shown failures the writer could not make.** S9.17 (no mark in file order) passed before the build and the writer could not show it failing without reading product code. The coordinator showed it after the build, on a copy with the given changed. For S13.28 the writer's shown failure fed the assertion the wrong input, which proves little; the coordinator showed it again by giving `print` the view's styling on a copy. `write-tests` could say: when no given can make a test fail before the build, leave the shown failure to the coordinator after the build, and say so.
- **Real-time flash checks under load.** The verifier timed the 2-second flash on the real clock while other suites ran on the machine; one old timing check missed by 7 ms and passed on rerun. Overlapping roles raises load; the reruns of timing checks the briefs asked for were needed.
