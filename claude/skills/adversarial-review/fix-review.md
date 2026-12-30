# Step 7: review the fix

A commit written after a review is code that no reviewer has seen: a fix of the
findings, a cleanup such as the one of `simplify`, a fix of a human or CodeRabbit
comment, the resolution of a merge conflict. Review each such range before it is
pushed. Each round reviews the commits since the last reviewed head, so no commit
goes out unseen.

## 1. Find the range

Find the ledger of the branch, the newest one that names it:

```sh
jq -r --arg b "$(git branch --show-current)" 'select(.branch == $b) | input_filename' \
  ~/.claude/review-ledger/*/ledger.json | xargs -r ls -t | head -1
```

Its directory is `<review dir>`. The last reviewed head is the `to` of the last round of
`fix_review`, else the ledger's `head`. An older ledger holds `fix_review` as an object
or as a list of findings: wrap it as round 1, with `range` null and `to` the ledger's
`head`.

No ledger: the skill never reviewed this branch. Make `<review dir>` as step 1 of
`SKILL.md` says, and write a ledger with `branch`, `pr`, `head` = the pushed head
(`git rev-parse origin/<branch>`) and empty `findings`. The last reviewed head is that
pushed head.

The range is `<last reviewed head>..HEAD`. Empty: stop.

Write the diff command the reviewers get:

- `<last reviewed head>` is not an ancestor of `HEAD` (`git merge-base --is-ancestor`
  fails: a rebase): `git range-diff <base>...<last reviewed head> <base>...HEAD`.
- The range holds no merge: `git diff <last reviewed head>..HEAD`.
- Else, so that the reviewers skip what a merge brought from the base: `git show
  --format= <sha>` for each commit of `git log --no-merges --reverse --format=%H
  <last reviewed head>..HEAD ^origin/<base>`, and `git show --remerge-diff --format=
  <merge>` for each merge of the range, which gives its conflict resolution only.

## 2. Dispatch

A (`adversarial-reviewer`) reviews each round. E (`adversarial-claim-auditor`) runs once
per loop, when A's rounds are done: see "Audit the prose" below. A loop is the rounds of
one trigger.

Each agent gets a fresh worktree at `HEAD`, and the dispatch of step 3 of `SKILL.md`,
with the diff command above and `<last reviewed head>` as the merge base.

The findings the range is meant to close are the confirmed findings of step 6, or the
comments the commits answer, each quoted with your verdict. Add to the dispatch:

> Review the fix commits of <range>. These are the findings they are meant to close:
>
> <the findings, quoted, each with its experiment or failure chain>

Also add to A's dispatch:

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

When a finding said no test pins a change, run its edit again on `HEAD`: the suite must
now go red.

## 3. Verify, grade, record

One agent runs at a time, so every finding is a singleton: settle each one yourself
under the rules of step 4 of `SKILL.md`, and grade the survivors as step 5 says.

Append the round to `fix_review` in the ledger:

```json
"fix_review": [
  {"round": 2, "range": "<last reviewed head>..<HEAD>", "to": "<HEAD sha>",
   "trigger": "coderabbit", "session": "<Claude Code session id>", "started": "<UTC>",
   "agents": {"A": {"status": "ran", "findings": 1}},
   "findings": [{"id": "2.1", "agents": ["A"], "file": "a/b.go", "line": 12, "summary": "<one sentence>",
     "provenance": "introduced", "confidence": "traced", "settled_by": "command",
     "verdict": "accepted", "grade": "low", "decision": null}]}
]
```

`trigger` is what wrote the range: `step 6`, `cleanup`, `coderabbit`, `pr-review`,
`merge`, or one other word. Set each `decision` as the "Ledger" section of `SKILL.md`
says.

## 4. Fix

Fix the confirmed findings before the push. Those fixes are the next range: A reviews it
too. A's rounds are done when a round confirms no finding, or by one of three exceptions:

- **Prose only.** When every accepted finding of the round is prose (a comment, a
  docstring, a test name, a commit message, the PR body), apply them. That range gets no
  round of its own.
- **Not caused by the range.** A finding that is `pre-existing` with respect to the
  range, such as a twin of the fixed defect in other code, goes to the report as a
  follow-up. Fix it only when the human says so, after the loop.
- **Third round.** After three rounds for one trigger, stop and ask the human with
  `AskUserQuestion`: another round, push as it is, or drop the fix. Give the open
  findings of the last round.

A finding whose fix has failed two reviews is a design problem: stop fixing it, and take
it to the human with both failure chains.

### Audit the prose

When A's rounds are done, and before the push, dispatch E once on the whole loop: build
the diff command as section 1 says, from the last reviewed head at the start of the loop
to `HEAD`. Give it the PR body. Skip E when the human chose to drop the fix.

Settle and grade E's findings as section 3 says, and add E to `agents` and its findings
to `findings` of the last round. Set that round's `to` to the head E reviewed. Apply the
prose findings and push: they get no round. When a fix of E's findings changes code, A
reviews that range as one more round; E does not run again.
