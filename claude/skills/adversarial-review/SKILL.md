---
name: adversarial-review
description: Use when asked to review work, a change, a diff, a branch or a PR - six agents review it in parallel, each finding only one agent reported is verified, and the survivors are graded high, medium or low.
---

# Adversarial Review

Six agents review the same code in parallel. You merge their reports, verify what only
one agent saw, grade the survivors on one scale, and present them.

| Agent | Job | How to run | Role file |
| --- | --- | --- | --- |
| A | defects with a failure chain | `Agent`, `subagent_type: adversarial-reviewer` | `reviewer.md` |
| B | the job of A, on another model | `Bash`, `codex` CLI, `gpt-6.2-sol`, medium effort | `reviewer.md` |
| C | what is bigger than it needs to be, or out of step with the repository | `Agent`, `subagent_type: adversarial-nitpicker` | `nitpicker.md` |
| D | a Quint model of the change, run to find the interleavings and edge cases a read misses | `Agent`, `subagent_type: adversarial-modeler` | `modeler.md` |
| E | every claim the change makes in prose | `Agent`, `subagent_type: adversarial-claim-auditor` | `claims.md` |
| F | the job of A, against the rules of `ocr` | `Agent`, `subagent_type: adversarial-ocr` | `ocr.md` |

The agent definitions set Opus at medium effort: pass no `model`. The role files are in
`prompts/`, beside `common.md`, which every agent reads first. You send only the letter,
the values of the review and the file names. `evals/` holds the test set for a change to
these prompts. `checklists/` holds F's checklist for a repository that has none in
`docs/review-checklist.md`.

## 1. Resolve the target

Do this before dispatching. Every reviewer must see the same bytes.

1. An explicit argument — path, branch, commit range, PR number. Use it.
2. Else, commits on this branch that are not on the default branch:
   ```sh
   base=$(git symbolic-ref --quiet --short refs/remotes/origin/HEAD | sed 's#^origin/##')
   base=${base:-main}
   git log --oneline --no-merges "$base..HEAD"
   ```
   Non-empty: the scope is `git diff $base...HEAD`.
3. Else, uncommitted work: `git diff HEAD`, plus `git ls-files --others --exclude-standard`.
4. Nothing: say so and stop. Do not invent a scope.

Then prove the scope: `git rev-parse --verify "$base"` resolves, and
`git diff --name-only "$base...HEAD"` is not empty. Otherwise say so and stop.

Decide who runs. Write each skip in the report header as `X = skipped (<reason>)`.

| Agent | Skip when |
| --- | --- |
| B | `command -v codex` fails |
| C | the target is a PR someone else opened: `gh pr view <number> --json author -q .author.login` differs from `gh api user -q .login` |
| D | `command -v quint` fails, or you cannot name two actors that change the same state in the diff — goroutines, handlers, services, plans, retries, or publishers to one consumer, whose order of delivery is then the shared state. Write the actors and the state in D's dispatch |
| F | `command -v ocr` fails, or `ocr delegate preview --from <base> --to <head>` lists no reviewable file and the diff shows no trigger of the checklist (found below). `ocr` leaves out tests; the checklist covers them |

Find the PR body. For a PR, save `gh pr view <number> --json body -q .body` to
`<scratchpad>/pr-body.md`. For work that is not a PR yet, use the draft body the caller
passed as a path. None: say so in the report — E then audits the code's prose alone.

Find the human reviews, for step 4. For a PR, save the reviews and the line comments
that a person, not a bot, left on it to `<scratchpad>/human-reviews.json`:

```sh
{ gh api --paginate "repos/{owner}/{repo}/pulls/<number>/reviews" \
    --jq '.[] | select(.user.type != "Bot" and .body != "") | {login: .user.login, body}'
  gh api --paginate "repos/{owner}/{repo}/pulls/<number>/comments" \
    --jq '.[] | select(.user.type != "Bot") | {login: .user.login, path, line, body}'
} > <scratchpad>/human-reviews.json
```

Find the PRs that can use this change, for C: for a PR, the other open PRs of its
author, `gh pr list --author <login> --state open --json number,title`. None, or no PR:
C checks the repository alone.

Find the checklist, for F, and stop at the first hit: a path the caller passed;
`docs/review-checklist.md` at `<head>` (`git show <head>:docs/review-checklist.md`);
`<skill dir>/checklists/<repo>.md`, where `<repo>` is the last part of the `origin` URL
without `.git`. Save it to `<scratchpad>/checklist.md`. None: F runs without it.

Write down the diff command, the merge base and the file list. All three go to every
reviewer verbatim.

Make the review directory, which outlives the scratchpad:
`<review dir>` = `~/.claude/review-ledger/<repo>-<PR number or branch>-<UTC time, YYYYMMDDTHHMMSS>`.
It holds `resources.jsonl`, the resource log, and `ledger.json` (step 6).
`<skill dir>/bin/reviewrun -log <review dir>/resources.jsonl -label <agent> -- <command>`
runs a command under `nice -n 19` and an 8G memory cap, and logs its wall time, CPU
time and memory peak. Run B and every test or mutation of step 4 through it.

## 2. Resolve the spec

The reviewers read the code against itself, so a requirement nobody implemented leaves
them nothing to find. The spec closes that gap.

Look for it in this order, and stop at the first hit:

1. A path, ticket or story the user passed as an argument.
2. A Shortcut story id in the branch name or in a commit subject (`sc-NNNN`). Read its
   description and every acceptance criterion with
   `scut story view NNNN --fields name,description,checklist_items,comments --comments all`.
3. A design document under `docs/` whose name matches the branch or the feature, plus
   the PR body when the target is a PR.
4. Nothing: say so in the report and dispatch without it. Do not invent requirements.

Quote it into A's, B's, C's, D's and F's dispatch: a criterion you paraphrase is one they
cannot hold you to. Also save it to `<scratchpad>/spec.md`, for F to give to `ocr`.

## 3. Dispatch six reviewers

One message, six calls, so they run concurrently. When the diff adds more than 1,000
lines, read `large-diff.md`: E runs as two agents.

A and B get **identical** dispatches, because "only one agent found it" carries
information only when both had the same job. Their models differ on purpose: different
models disagree where one model repeats itself. F gets the same dispatch, plus the spec
file, and finds the same kind of defect by another method. D does a different job:
agreement between D and A, B or F means two methods found the same defect.

No reviewer grades its own findings. Severity is assigned once, in step 5, by you.

### Worktrees

No agent edits the user's tree. D is read-only, and writes its model in the scratchpad
only. A, B, C, E and F each get a throwaway worktree at the head of the change, where
they may edit and run code:

```sh
for w in review-a review-b review-c review-e review-f; do git worktree add --detach <scratchpad>/$w <head>; done
```

`<head>` is `HEAD` for a branch. For a PR, run `git fetch origin pull/<number>/head`
first and use `FETCH_HEAD`. For uncommitted work, apply `git diff HEAD --binary` in each
worktree, and copy the untracked files into it.

A new worktree has no untracked dependencies. Link each `node_modules` of the user's
tree, or of the main checkout when that tree has none, into each worktree before the
dispatch, with absolute paths. One can sit in a subdirectory, such as `e2e/`:
`ln -s <tree>/node_modules <scratchpad>/review-<letter>/node_modules`. The same goes for
the `mutate` worktree of step 4.

Remove the worktrees when step 4 is done: `git worktree remove --force` with each path
written out in full, one literal path per worktree. It deletes the link, not its target,
so no `rm` comes before it. The safety check of Claude Code blocks a removal whose path
holds a shell variable. Then `git worktree list` shows none of yours.

### Migrations against the base tip

The reviewers read the diff from the merge base, so they do not see a migration that the
base got after it. When `tools/migrations/base_test.go` exists in `<scratchpad>/review-a`,
run there, in the same message as the dispatch:

```sh
git fetch origin <base>
MIGRATIONS_BASE=origin/<base> go test -count=1 -run '^TestMigrationsAfterBase$' ./tools/migrations
```

A failure is a finding: tag `[check]`, accepted, `settled_by: command`, graded high.

### The dispatch

Every agent gets this, with the lines that do not apply to it left out:

> You are reviewer <letter>. Skill directory: `<skill dir>`. Review <scope>. Get the
> diff with `<command>`. The merge base is `<base>`.
>
> Your worktree: `<scratchpad>/review-<letter>` (A, B, C, E, F).
> Spec file: `<scratchpad>/spec.md` (F, when a spec was found).
> Checklist: `<scratchpad>/checklist.md` (F, when one was found).
> PR body: `<path>`, or: there is no PR body yet (E).
> Open PRs that can use this change: <#number title, one per line> (C, when there are).
> Resource log: `<review dir>/resources.jsonl` (A, C, D, E, F).
> The actors and the state they share: <every actor and the state, from the skip check> (D).
> Write your model under `<scratchpad>/quint/` (D).
>
> The change is meant to implement this (A, B, C, D, F):
>
> <spec, quoted in full — or: no spec was found; judge the code on its own>
>
> Read `<skill dir>/prompts/common.md`, then `<skill dir>/prompts/<role file>`, in full
> before you start, and follow them.

For B, write the dispatch to `<scratchpad>/review-b-prompt.md` with the Write tool, and
start this with `run_in_background: true`, in the same message as the `Agent` calls:

```sh
<skill dir>/bin/reviewrun -log <review dir>/resources.jsonl -label B -- timeout 40m \
  codex exec --model gpt-6.2-sol -c model_reasoning_effort=medium \
  --sandbox workspace-write -c sandbox_workspace_write.network_access=true \
  --add-dir "$(go env GOCACHE)" -C <scratchpad>/review-b \
  -o <scratchpad>/review-b.md - < <scratchpad>/review-b-prompt.md
```

The codex sandbox cannot reach `systemd-run`, so the cap and the log go around the whole
run. Without `network_access`, each test that starts an `httptest` server fails with
`socket: operation not permitted`. Read `review-b.md` when the command ends. If `codex`
fails mid-run or times out, say so in the report and adjudicate without B — never
silently drop it.

## 4. Verify

B usually ends last. Do not wait for it: when the other reports are in, match them and
settle their singletons with commands. Hold the fan-out until B is in, since a singleton
B also reports is accepted without one. When B is in, add its findings to the pool and
settle the rest.

One pool: the findings of A, B, D, E and F, and C's escalated section. C's ranked list
and D's invariants that held are not in it.

Match the findings across the reports and record, for each one, which agents
reported it. Two agents that describe the same defect at the same place are one
finding, even if the wording differs.

- Two or more agents reported it → accept.
- C's escalated defects and D's findings enter the pool as single reports, unless
  another agent reported the same defect.
- C's ranked list is not fanned out: reading one costs less than checking it. Two
  checks still apply. A C finding that carries its experiment is settled like A's, by
  running it again. A C finding that deletes a test is dropped when the spec asks for
  the test, or when an edit of the code it checks turns that test red and leaves every
  other test green: run that edit as under "A test pins nothing" below.

Then read `<scratchpad>/human-reviews.json`. Take out of the pool each finding that a
human review already gives: the same defect at the same place. Keep it for the report.
A different defect at the same line stays in the pool.

Every singleton gets settled, one way or the other. Do not drop one because it sounds
unlikely. Sort them first: a command answers some of them, and only the rest need a
second reader.

### Settle these yourself, with a command

Certain, fast, and not a matter of opinion. One pass, before any fan-out:

- **A finding that carries its experiment** [A, B or F], marked `proved` — run its
  command again, in that reviewer's worktree once the reviewer is done. The same output
  settles it, either way.
- **A test pins nothing** — the finding names an edit that should turn a suite red.
  When the reviewer already ran that edit, its output settles it. Otherwise work
  in a throwaway worktree, never in the user's tree:
  ```sh
  git worktree add <scratchpad>/mutate HEAD   # apply the edit here, run the suite with reviewrun -label verify
  git worktree remove --force <scratchpad>/mutate
  ```
  Green under the edit: the finding holds, and the report says the mutation ran. Red: a
  test does pin the path — drop it, and name the test.
  Run only the suites that reach the edited code: a whole folder of specs can take
  minutes. For a component, `git grep -l` its class and its selector to find them.
- **Provenance** — agents disagree, or the tag decides which section the finding lands
  in. Read the merge-base version of the file.
- **Nothing handles this** — a missing error check, an unread return, a caller that
  cannot cope. Grep the callers.
- **The comment contradicts the code** — read the two side by side. Most of E's
  findings are settled here: read the claim and the `file:line` E gives against it.
- **A Quint trace [D]** — the model can be wrong where the code is right. When the
  suite can express the trace, write it as a test in the throwaway worktree above. Red:
  the finding holds, and the report names the test. Green: drop it. When the suite
  cannot express it, fan it out, with the trace quoted.

### Fan out the rest

What is left is judgement: a claim about what production does, which no command
answers. One agent per finding, `subagent_type: general-purpose`, `model: "opus"`,
read-only, all of them in one message so they run at once.

> This finding comes from one reviewer out of several. The others read the same code
> and did not report it, so it is more likely wrong than right. Find what makes it
> wrong.
>
> <the finding, quoted in full>
>
> <for a finding from D: It comes from a Quint model. Check that the code can take each
> step of the trace, in that order. A step it cannot take is a reason to drop it.>
>
> Get the diff with `<command>`. The merge base is `<base>`. Read the file, its callers,
> and the tests that cover it. Change nothing.
>
> Answer with `HOLDS` or `DROPPED`, then the `file:line` that decides it with the line
> quoted, then one sentence.
>
> `DROPPED` needs something that makes the failure impossible: a guard, a check in the
> caller, a test that pins it, an input no caller can produce. "I could not reproduce
> it" and "it seems unlikely" are not reasons. Without one, the answer is `HOLDS`.

You decide from the verdicts, not from the agents' count. A verdict whose quoted line
does not convince you costs one read to check — do that rather than take it. The
reviewers may not be believed on a singleton, and neither may the verifiers.

### A finding that removes a safeguard

A finding whose fix removes or loosens a check, a stop, a retry, a wait or a
conservative default claims that the safeguard covers no real case. Before you accept
it, also when two agents agree, find the case it was added for: `git log -S '<line>'`
from the merge base, the commit and the story that added it, and the docs that give
its reason (`git grep` its identifier and its error code under `docs/`). Quote that
case in the finding. When the proposed fix still covers it, accept. When no fix can
keep it, the finding goes to the report as a trade-off, with both cases stated. When
the case is real and the finding ignored it, drop the finding.

## 5. Grade

Grade every finding that survived step 4, in one pass, so one scale covers every
reviewer:

- **High** — fires as it stands.
- **Medium** — has a failure chain, but needs a second event to fire.
- **Low** — no failure chain.

Grade on the chain, not on how much the code annoys you. C's ranked list is low by
construction; grade only what came through the pool.

A change no test pins is low, whatever the unpinned path does: the code is right today. A
false claim in prose is low, unless a reader who trusts it writes a defect — then grade
that chain.

A reader that breaks at the deploy of this change — in another repository, or a service
on an older image — is high: the deploy is not a second event. It is lower only when a
linked PR in that repository ships with the change, or the change still writes the old
form. A note in the PR body, a deploy order or a planned story does not lower it, and
does not fix it.

A `pre-existing` finding is not graded. It leaves the levels for the follow-ups
section, whatever its chain: the levels decide what to fix before merge, and an old bug
is not this change's to fix. `partly introduced` stays in the levels.

## 6. Report

Name the models once, at the top:

> A = Opus medium · B = gpt-6.2-sol medium · C = Opus medium · D = Opus medium, Quint ·
> E = Opus medium, claims · F = Opus medium, ocr

Replace a skipped agent with its `X = skipped (<reason>)`. When D ran, give its model
path, so the human can run it again.

Then four sections, worst first. Every line keeps the shape its reviewer reported it
in, and gains a `[A]`, `[A,D]` or `[A,B,C]` tag, so the human can weigh agreeing agents
against one that saw what the others missed.

1. **High**
2. **Medium**
3. **Low** — one line each. It holds every item of C's list that step 4 kept, not a
   selection, with its **Cost if left**.
4. **Follow-ups, not this PR's to fix** — the `pre-existing` findings.

Then, below, the singletons you dropped and why — `[agent]` and one line each, so the
human can overrule you.

Then the findings a human review already gives (step 4) — `[agent]`, the reviewer's
login and one line each.

When the target is a PR someone else opened (the author check of step 1), the report
ends the review: ask no question, and close with one line that offers to post the high
and medium findings as review comments on the PR.

Otherwise, offer the work as **three separate questions**, in this order:

1. Fix the high and medium findings.
2. Sweep the low ones.
3. Fix the follow-ups here, or file them as stories.

Keep them apart: a nit sweep mixed into a bugfix diff makes the fix unreviewable, and a
pre-existing bug fixed in the same commit hides what the change itself did. Fix only
what was confirmed; do not repair things no reviewer raised.

For each follow-up, recommend a fix in this PR, in its own commit, when it is small,
related to the PR, and does not delay the merge: each PR costs a review. Recommend a
story only for a stated reason — the fix is large, has a different risk, needs a
different reviewer, or must wait for a decision or a deploy — and give that reason in
the option.

### Ledger

Write `<review dir>/ledger.json` when the report is out, before the questions. It is
the record that tells, after a week, what each agent is worth: keep every finding,
dropped ones too.

```json
{
  "repo": "system-services", "pr": 815, "branch": "sc-5028-hb", "base": "<sha>", "head": "<sha>",
  "started": "<UTC>", "step4_started": "<UTC>", "reported": "<UTC>",
  "session": "<Claude Code session id>",
  "agents": {
    "A": {"status": "ran", "findings": 3},
    "B": {"status": "failed", "reason": "codex exited 1"},
    "D": {"status": "skipped", "reason": "no state over steps"}
  },
  "checklist": {"path": "<skill dir>/checklists/system-services.md",
    "picked": [{"item": 3, "findings": [1]}, {"item": 11, "findings": []}]},
  "findings": [
    {"id": 1, "agents": ["A", "F"], "file": "a/b.go", "line": 640, "summary": "<one sentence>",
     "provenance": "introduced", "confidence": "traced", "settled_by": "agreement",
     "verdict": "accepted",
     "grade": "high", "decision": null}
  ]
}
```

- `step4_started`: when you ran the first command or verifier of step 4.
- `status`: `ran`, `skipped` or `failed`; `findings` counts what the agent reported,
  before any merge.
- `agents` of a finding: every agent that reported it, `check` for the migration check, and `C-list` for an
  item of C's ranked list. Each item of C's list is one finding, dropped ones too.
- `confidence`: as the reviewer gave it (`proved`, `traced`, `suspected`), or null.
- `settled_by`: `agreement`, `command`, `fan-out`, or `none` for C's ranked list.
- `checklist`: null when F got no checklist or did not run. `path` is the checklist F
  got. `picked` has one entry per line of the `## Checklist` section of F's report, in
  the same order; `[]` for `- none`. `findings` holds the ledger ids of the findings
  that line names, after the merge, dropped ones too.
- `verdict`: `accepted` or `dropped`. `grade`: `high`, `medium`, `low`, `pre-existing`,
  or null when dropped.

When the human answers the questions, set each finding's `decision`: `fixed`,
`declined-false` (the human says it is wrong), `declined-minor` (true, not worth the
work), or `filed` (a story; put its id in `story`). When the human overrules a dropped
finding, set its `decision` too.

## 7. Review the fix

Before each push of commits that no review has seen — the fixes of step 6, a cleanup, a
fix of a human or CodeRabbit comment, a merge that resolves a conflict — follow
`fix-review.md`.
