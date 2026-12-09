# Claude Code hooks

`claude-hooks` runs the hooks that `~/.claude/settings.json` registers:

- `claude-hooks bash`, PreToolUse on Bash: blocks `pgrep -f`/`pkill -f` whose pattern matches its own command text,
  `git stash` with no message, `git stash pop`, a soft or mixed `git reset` onto main, `cat > FILE <<EOF`, `gh run
  watch` that polls more often than every 30 s, a command that does not parse as bash, and a test or build (`go test`,
  `vitest`, `ng`, `npm test`, `npm run build`) in a worktree of the adversarial-review skill that does not go through
  its `reviewrun`. It finds these commands
  behind wrappers such as `sudo`, `nice -n 19`, `xargs` or `watch`, and inside `bash -c`, `eval`, `env -S` and
  `flock -c`.
- `claude-hooks jactionlint`, Stop: lints the GitHub workflows, composite actions, Dependabot files and Actions lock
  file changed since the merge base with the default branch of the remote, and the uncommitted ones in a repository
  with no remote. When jactionlint is missing or fails, it says why without blocking.

Build after each change, and on a new machine: `go build -o bin/claude-hooks . && go test ./...`. The binary is not in
git. Without it, each hook fails with a non-blocking error and blocks nothing.

## Known limits

The hooks catch the forms Claude types; they are not a sandbox. They let through:

- wrappers that are not in the table of `bash.go`: `su -c`, `script -c`, `find -exec`, `sudo VAR=1 cmd`, `taskset`,
  `chrt`, `systemd-run`;
- a script that a shell reads on its standard input, such as `bash <<EOF`;
- a `pgrep -f` pattern that matches only the words Claude Code wraps around the command (`source`, `eval`): the hook
  tests the pattern against `bash -c <command>`, not the real command line;
- committed workflow changes when the remote has no known default branch: the hook names the changes since the
  upstream or HEAD, without blocking, and sees no pushed ones.

It blocks `pgrep -A -f` and `pgrep -x -f`, which do not match their own shell.
