# Step 7: review the fix

The fixes are code written fast, against a list of complaints, and no reviewer has seen
them. Run this step on every commit after the reviewed head — the fix commits, and a
cleanup commit such as the one of `simplify` — before the branch is pushed. Dispatch
**one** agent — `adversarial-reviewer`, same terms as step 3, with a fresh worktree at
the head of the fixes — on those commits alone. Add to its dispatch:

> These are the findings the fix commits are meant to close:
>
> <the confirmed findings, quoted, each with its experiment or failure chain>
>
> Answer four questions for each fix:
>
> 1. Does it close the finding, or only its symptom? Run the finding's experiment again
>    on the head of the fixes; without one, trace its failure chain step by step.
> 2. What does it assume about a system outside this repository? Prove each assumption
>    as the section "Outside systems" of `common.md` says. An assumption you cannot
>    prove is a finding.
> 3. Which other code reads the state or the rule the fix changes? Find every reader
>    with ast-grep, and check that each one still decides right.
> 4. Does it introduce a defect of its own, or change behaviour that the code before
>    the fixes had right?

When a confirmed finding said no test pins a change, run its edit again on the fix
commits' head: the suite must now go red.

There is no second reviewer, so every finding it returns is a singleton: trace each one
yourself under the step 4 rules. Add `"fix_review"` to the ledger, with its findings in
the shape of `findings`. Then stop. Do not open a third round — a fix that still fails
after two goes is a design problem, and belongs in a conversation, not in another
review.
