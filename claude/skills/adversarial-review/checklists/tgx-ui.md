# Review checklist

Read the diff. Pick only the items whose trigger you see in the diff. Answer the question of each picked item, for
the code of the diff and the code it calls. Each item comes from at least two past defects with the same cause.

| # | Trigger in the diff | Question | Sources |
|---|---|---|---|
| 1 | A new or changed assertion in a test | Which product change turns it red? Is the value read on the element the test title names, or on a wrapper or attribute with a separate binding? Was it already true before the action? | #817, #849, #934, #1036 |
| 2 | An e2e test or helper that changes shared state: Cortex, an order, a lock, a module, a retained message | If the cleanup fails or the worker dies, what does the retry, in a new worker, know of the state left behind? Can the run end green (flaky) with that state still there? | #814, #817, #849, #934 |
| 3 | A new or changed `@nightly` test, or a helper that only `@nightly` tests use | The PR pipeline skips it. Which run of it at the final head does the PR show? With none, its first run is the nightly after the merge. | #934, #1102, #1166 |
