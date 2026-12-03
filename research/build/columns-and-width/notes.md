# Notes for the factory: slice 8 (columns and width)

Written on 2026-12-02 by the coordinator, from the overnight run.

- **A later increment's tests changed an earlier one's.** The range bar (increment 2) added a step to the drop order that increment 1's tests measure; increment 2's test writer brought increment 1's layout helpers up to date, as its brief asked. Planning the drop order before the bar (the scope check's swap) made this the only rework; the other order would have left the bar with no rule on a narrow screen.
- **Measuring widths from frames held up.** Every width criterion was measured from frames by the test writer and from the real screen by the verifier, layout by layout; none was computed from the implementation, and no width criterion needed a question.
- **A commit message with the wrong count.** A test writer's commit said 19 tests where the file held 16. Harmless, but the PR states the true count; briefs now ask for the true count in the message.
