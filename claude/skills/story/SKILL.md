---
name: story
description: Use when asked to work a Shortcut story end to end - given sc-NNNN or a story ID, to look at it and implement it, or to take a ticket from plan through review to an open pull request.
allowed-tools: "Bash(scut story view:*)"
---

# Story

One Shortcut story, from the ticket to a pull request with a clean CodeRabbit review.

The workflow stops three times. The stops are the point of the skill: a plan you did
not approve is a plan nobody checked, and a PR opened without your word is a PR your
reviewers see before you do.

```dot
digraph story {
    "Read the story" [shape=box];
    "Plan" [shape=box];
    "STOP 1: approve the plan" [shape=diamond];
    "Implement and test" [shape=box];
    "adversarial-review" [shape=box];
    "STOP 2: pick the findings" [shape=diamond];
    "Fix and re-test" [shape=box];
    "simplify" [shape=box];
    "Regression check" [shape=box];
    "Fix regression" [shape=box];
    "STOP 3: open the PR?" [shape=diamond];
    "Push, open the PR" [shape=box];
    "coderabbit" [shape=box];
    "Report" [shape=doublecircle];

    "Read the story" -> "Plan" -> "STOP 1: approve the plan";
    "STOP 1: approve the plan" -> "Plan" [label="revise"];
    "STOP 1: approve the plan" -> "Implement and test" [label="approved"];
    "Implement and test" -> "adversarial-review" -> "STOP 2: pick the findings";
    "STOP 2: pick the findings" -> "Fix and re-test" -> "simplify" -> "Regression check";
    "Regression check" -> "Fix regression" [label="regression"];
    "Fix regression" -> "Regression check";
    "Regression check" -> "STOP 3: open the PR?" [label="clean, or nothing to read"];
    "STOP 3: open the PR?" -> "Push, open the PR" -> "coderabbit" -> "Report";
}
```

## 1. Read the story

`sc-NNNN`, a bare number, or a Shortcut URL all mean story NNNN. Read it with this
one command; the `scut` skill is for other Shortcut actions:

```sh
scut story view NNNN --fields name,description,comments,state,links,epic --comments all
```

`links` gives story IDs. Name them with `scut story view <id>… --fields id,name`.

Then make sure you are in the story's own worktree, before any edit:

- The current branch has the story ID: stay here.
- `git worktree list` shows a branch with the story ID: work there.
- Neither: `git fetch origin`, then create `~/ts/<NNNN>` from `origin/main`, with the
  branch name that Shortcut gives the story (`scut` skill). Local `main` can be out of
  date. When the path is taken by another repo's worktree, add a suffix: `<NNNN>-ui`.

When the worktree has no `node_modules` and the repo has a `package-lock.json`, start
`npm ci` in the background now, so it ends before step 3.

Say back, in three lines, what the story asks for. If the story is ambiguous enough
that two readings give different code, use the `brainstorm` skill before planning.

## 2. Plan

Read the code the story touches before writing a line of the plan.

The plan states: the change, file by file; the edge cases it handles; what proves it
works (which tests, new or existing); and what you deliberately leave out. Name the
risks you found in the code, not generic ones.

**STOP 1.** Ask with `AskUserQuestion`: approve, revise, or change the approach. Offer
one subagent per task as an option when the plan's tasks are independent.

## 3. Implement and test

Follow the repo's own instructions for style, tests and line length — read its
`AGENTS.md` or `CLAUDE.md`, and the nested ones in each directory you change. Use
the `tdd` skill for new behaviour.

Run the repo's checks, and the integration shards that cover the packages you touched.
When those instructions name a harness for a file you changed (in system-services, the
tote batch move harness, `make tbm-replay`), run it, and put its figures in the PR body.
Long suites go in the background, started once and waited on once — never a poll loop.

You have not tested it until you have read the output.

Record the SHA of the last implementation commit. Step 6 compares against it.

## 4. Review

Draft the PR body first, to `<scratchpad>/pr-body.md`: the problem, the change, and how
it was verified. Run the `adversarial-review` skill on the branch, and pass it that
path, so its claim auditor checks the body too.

**STOP 2 is that skill's own ending** — it asks a separate question for each kind of
finding. Answer each. It owns the rules; do not restate them here, and do not merge
its questions into one.

Fix only what is chosen, and re-run the affected tests. Nits go in their own commit,
apart from the issue fixes.

## 5. Simplify

Run the `simplify` skill. It looks for reuse, simplification, efficiency and altitude
only, and it applies its own fixes — so it comes after the STOP 2 fixes, and it also
cleans them.

Read its diff before you keep it. Drop any edit that changes behaviour: that is a bug
fix, and bug fixes go through STOP 2. Re-run the affected tests. The result is its own
commit, separate from the fix commit and the nit commit.

## 6. Regression check

The fix commits and the `simplify` commit are code that no reviewer has seen. Check
them with step 7 of `adversarial-review`, on `<last implementation commit>..HEAD`.

First read the diff yourself:

```sh
git diff <last implementation commit>..HEAD
```

**Empty diff, no check.** Nothing was chosen at STOP 2 and `simplify` changed nothing,
so there is nothing a reviewer has not seen. Go to STOP 3.

Otherwise run step 7, which traces each finding and writes `fix_review` in the ledger.
A finding that holds: fix it, re-run the affected tests, and run step 7 again on the
new commit, until step 7 ends the loop. One that does not: drop it, with a one-line
reason you repeat at STOP 3.

If the same code is still flagged after two rounds, stop fixing and revert the commit
it comes from. When that is the `simplify` commit, revert it and say so at STOP 3.
When it is a STOP 2 fix, reverting undoes an approved fix — do not do that alone.
Stop and put both the regression and the fix to the human.

## 7. Open the PR

**STOP 3.** Ask before pushing. Show the commit list and the PR title you intend.

The PR body is the draft of step 4, updated for the fixes since.

Push, `gh pr create`, then run the `coderabbit` skill and work its loop to the end.

Do not run `pr-review`. Human review arrives days later, in another session.

## 8. Report

Three lines: the PR URL, what CodeRabbit changed, and anything left for the human — a
finding you dropped, a test you could not run, scope you cut. When the fix changes what
the grid shows, the third line also offers `grid-video sc-NNNN`.

Keep the worktree: the review fixes happen there, until the PR is merged or closed.

## Red flags

- Opening the PR because the review was clean. STOP 3 is not conditional.
- Skipping a stop because the story is small, or because the last answer was "go".
- Fixing nits that no reviewer raised, in the fix commit.
- Keeping a `simplify` edit that changes behaviour.
- Running the regression check on the whole branch. It reads the fix and simplify
  commits only.
- Letting the regression check open findings that the fix and simplify commits do not
  cause.
- Fixing a regression on the agent's word. One agent confirms nothing. Trace it first.
- Reverting a STOP 2 fix by yourself to make the regression check pass.
