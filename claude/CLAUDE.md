## Writing style

- When writing something intended for human consumption, (comment, commit message, reply to prompt) follow ASD-STE100 Simplified Technical English and use as few words as possible.

- Avoid superlatives and praise. Give me the cold hard truth.

## Code

- Solve the general case. Never special-case the inputs of the visible tests or benchmarks.

- Keep test coverage: when a change removes a test or a tested path, add a test that replaces it.

- When fixing a bug, make the smallest change that solves the bug. Do not refactor unrelated code. Do not change public behavior outside this path. If you think a broader cleanup is warranted, describe it separately instead of implementing it.

- For a performance change, measure the gain of each part of the change alone. Keep only the parts that give a measurable gain, and give the figures of each part in the PR body.

- For a change to a Makefile, a CI workflow, a script or a hook, list in the PR body each check the old version ran and where the new version runs it. Then run the real target, not a stub, on a planted defect that each check must catch, such as an unused import, a line that is too long, or a finding only `go vet` reports.

- Before you suggest a follow-up PR, examine if one more commit in the current PR can do it. Each PR costs the team a review. Do it in the current PR when the change is small, related to the PR, and does not delay the merge. Suggest a follow-up only when there is a good reason: the change is large, has a different risk, needs a different reviewer, or must wait for a decision or a deploy. Give that reason.

- Design documents go in `docs/design/`, named `YYYY-MM-DD-<topic>-design.md`. This overrides the `docs/superpowers/specs/` default of the superpowers brainstorming skill. Implementation plans are temporary: delete them before merge.

## Shortcut

- `sc-NNNN` means the story NNNN in Shortcut.

- When the work has a Shortcut story, start the commit message and the PR title with `[sc-NNNN] `, then a short description that begins with a capital letter and has no final period. Example: `[sc-4676] Feed each pick station with the soonest-presentable tote`. Never use Conventional Commits (`feat:`, `fix(scope):`, `chore!:`). Without a story ID, write the description alone, with no prefix.

- To name another story in a PR title, body or comment, or in a commit message, write `sc-NNNN` with no brackets and no link. Shortcut links the PR to each story named as `[sc-NNNN]` or by its URL, and moves that story to Done when the PR merges. A branch name holds the ID of its own story only.

## Shell and File Writing

- Write each new file with the Write tool: a commit message, a script, a prompt for an agent. A hook blocks `cat > <file> <<EOF` and `tee <file> <<EOF`. Commit with `git commit -F <file>`. A `python3 - <<'EOF'` edit asserts each match count (`assert s.count(a) == 1`) before it writes.

- Before you start a command that runs more than 10 minutes, give its expected duration and the time it ends. Take the duration from a measured run: an earlier run, a CI job time or a resource log. Without one, say that you do not know it. When asked for progress, give the done and the remaining work as counts, such as tests or shards.

- Always use absolute paths in Bash commands; do not rely on the current working directory persisting between calls.

- If a tool that is not installed can help, ask me to install it. Give the `apt` or `mise` command. Do not install it yourself.

- Do not write a new shell script of more than 100 lines (soft limit). Use a better language, such as Go. More lines of code are acceptable: static typing, tooling and tests make the work easier and faster.
