# Notes for the factory: slice 9 (the cursor row and closed rows)

Written on 2026-12-02 by the coordinator, from the overnight run.

- **A builder that builds ahead.** Increment 1's builder was told to build the cursor's ticker-following if it fell out of the same code, and it did: increments 2 and 3 then needed no build (their 9 tests passed at once). The coordinator showed each failing on a broken copy of the product, since no given could. Increments 2 and 3 shared one PR and one verification run. `plan-slice` drew three increments where one build sufficed; the split still helped, as three short test files with their own shown failures.
- **One helper, eighty checks.** The margin and `▸` broke about 80 old verification checks through one helper that found rows by their first word; one change fixed them. The test writer had the same in the acceptance tests. Writing row lookups that tolerate a leading mark from the start would have saved the churn.
- **Agents' reports after background work.** Several times an agent's report was cut off because it waited on its own background test run; asking each agent to also answer with a message made the reports arrive.
