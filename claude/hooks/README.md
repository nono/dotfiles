# Claude Code hooks

`claude-hooks` runs the hooks that `~/.claude/settings.json` registers:

- `claude-hooks bash`, PreToolUse on Bash: blocks `pgrep -f`/`pkill -f` whose pattern matches its own command text,
  `git stash` with no message, `git stash pop`, a soft or mixed `git reset` onto main, `cat > FILE <<EOF`, `gh run
  watch` that polls more often than every 30 s, a command that does not parse as bash, and a test or build (`go test`,
  `vitest`, `ng`, `npm test`, `npm run build`) in a worktree of the adversarial-review skill that does not go through
  its `reviewrun`. It finds these commands
  behind wrappers such as `sudo`, `nice -n 19`, `xargs` or `watch`, and inside `bash -c`, `eval`, `env -S` and
  `flock -c`.
- `claude-hooks bash` also blocks `npm run verify` of tgx-ui and names `~/.local/bin/tgx-verify` instead, which runs one
  verify at a time on this laptop and logs its memory peak in `~/.claude/verify-log/`.
- `claude-hooks bash` also guards stef-vitry and stef-services, the production hosts (`prod.go`). Over `ssh`, it lets
  through only commands on a read-only list (`cat`, `grep`, `systemctl status`, `docker logs`, `journalctl` without
  `--vacuum`...), with no redirect to a file. It blocks all other commands, ssh without a command, port forwarding,
  `-o` options that can run a command, `scp` and `rsync` to the host, `sftp`, and other tools that name it as
  `user@host`, `host:path` or `ssh://host`. The message tells Claude to ask the user to run the command.
- HTTP requests to production: `curl` on the host, or a local `curl` whose URL names a production host, may send only
  GET or HEAD without a body (`-G --data-urlencode` is a GET). On the host, curl may not write a file (`-o`, `-O`).
  Other HTTP clients and tools that take a production URL are blocked.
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

For the production hosts, it lets through:

- a GET that changes data: the hook trusts the method;
- a request to a name that `--resolve`, `--connect-to`, a proxy or a tunnel sends to production;
- a request from a script, such as Python or Node, that the hook cannot read;
- another name, alias or IP address of the host;
- tools that reach the host by its bare name, such as `ansible stef-vitry`, `psql -h stef-vitry` or
  `mosquitto_pub -h stef-vitry`, and tools such as `tgxcli` whose config file names the host;
- a `DOCKER_HOST` that `export` sets in an earlier statement.

It blocks `ssh "$HOST"` for all hosts: the hook cannot know the host.

It blocks `pgrep -A -f` and `pgrep -x -f`, which do not match their own shell.
