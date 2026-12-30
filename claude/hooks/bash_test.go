package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func runHook(t *testing.T, sub string, event any) (int, string) {
	t.Helper()
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	var stderr strings.Builder
	code := run([]string{sub}, bytes.NewReader(payload), &stderr)
	return code, stderr.String()
}

func runBashHook(t *testing.T, command string) (int, string) {
	t.Helper()
	return runHook(t, "bash", map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": command}})
}

const (
	pgrepHint   = "kill $pid"
	stashHint   = "push -u -m"
	resetHint   = "merge-base"
	heredocHint = "Write tool"
	watchHint   = "--interval 60"
	parseHint   = "cannot parse"
)

func TestBashBlocks(t *testing.T) {
	cases := map[string]struct{ command, hint string }{
		// pgrep -f and pkill -f
		"pkill -f":                {"pkill -f 'go test -race'", pgrepHint},
		"pgrep -fa":               {"pgrep -fa 'gridlab run --serve'", pgrepHint},
		"pgrep -af":               {"pgrep -af gridlab", pgrepHint},
		"pgrep --full":            {"pgrep --full gridlab", pgrepHint},
		"pgrep -if":               {"pgrep -if 'GO TEST'", pgrepHint},
		"pgrep with a value opt":  {"pgrep -u nono -f gridlab", pgrepHint},
		"pkill, -f after pattern": {"pkill zzz -f", pgrepHint},
		"pkill -O value":          {"pkill -O 0 -f x", pgrepHint},
		"pkill --older value":     {"pkill --older 5 -f x", pgrepHint},
		"pkill -q value":          {"pkill -q 5 -f x", pgrepHint},
		"pkill -STOP":             {"pkill -STOP -f x", pgrepHint},
		"pkill -TSTP":             {"pkill -TSTP -f x", pgrepHint},
		"pkill -9":                {"pkill -9 -f x", pgrepHint},
		"pkill --signal":          {"pkill --signal TERM -f x", pgrepHint},
		"pgrep -P parent":         {"pgrep -P 1 -f x", pgrepHint},
		"pgrep in until loop":     {"until ! pgrep -f 'go test'; do sleep 2; done", pgrepHint},
		"pgrep in a substitution": {"for p in $(pgrep -f golangci-lint); do kill $p; done", pgrepHint},
		"pgrep -fc in a test":     {`until [ "$(pgrep -fc 'quint run')" = 0 ]; do sleep 5; done`, pgrepHint},
		"bracket in one branch":   {"pgrep -f 'zzuniq|[x]xyz'", pgrepHint},
		"dynamic pattern":         {`pgrep -f "$PATTERN"`, pgrepHint},
		"invalid pattern":         {"pgrep -f 'a['", pgrepHint},
		"pkill on second line":    {"ls\npkill -f x", pgrepHint},
		// wrappers
		"pkill under sudo":                {"sudo pkill -f x", pgrepHint},
		"pkill under sudo -u":             {"sudo -u root pkill -f x", pgrepHint},
		"pkill under nice -n":             {"nice -n 19 pkill -f x", pgrepHint},
		"stash under nice -n10":           {"nice -n10 git stash", stashHint},
		"stash under env -C":              {"env -C /x git stash", stashHint},
		"stash under /usr/bin/env":        {"/usr/bin/env FOO=1 git stash", stashHint},
		"pkill after env, timeout":        {"X=1 timeout -s KILL 60 env -i pkill -f x", pgrepHint},
		"stash under timeout long":        {"timeout --signal KILL 60 git stash", stashHint},
		"stash under ionice -c3":          {"ionice -c3 git stash", stashHint},
		"pkill under stdbuf -oL":          {"stdbuf -oL pkill -f x", pgrepHint},
		"stash under flock":               {"flock /tmp/l git stash", stashHint},
		"stash under flock -c":            {"flock /tmp/l -c 'git stash'", stashHint},
		"stash under flock -w -c":         {"flock -w 5 -c 'git stash' /tmp/l", stashHint},
		"pkill under env -S":              {"env -S 'pkill -f x'", pgrepHint},
		"watch under xargs":               {"echo 1 | xargs gh run watch", watchHint},
		"watch under watch -n":            {"watch -n 60 gh run watch 1", watchHint},
		"stash under env --split-string=": {"env --split-string='git stash'", stashHint},
		"pkill under env --split-string":  {"env --split-string 'pkill -f x'", pgrepHint},
		"stash under flock --command=":    {"flock --command='git stash' /tmp/l", stashHint},
		"stash as a watch script":         {"watch 'git stash'", stashHint},
		"stash under watch -x":            {"watch -x git stash", stashHint},
		"nested wrappers":                 {"sudo nice -n 5 timeout 60 git stash", stashHint},
		// nested scripts
		"pkill in bash -c":                   {"bash -c 'pkill -f x'", pgrepHint},
		"pkill in zsh -lc":                   {"zsh -lc 'echo; pkill -f x'", pgrepHint},
		"stash in bash -c with $":            {`bash -c "cd $HOME && git stash"`, stashHint},
		"pkill in bash -c with $":            {`bash -c "pkill -f $NAME"`, pgrepHint},
		"watch in bash -c with $":            {`bash -c "gh run watch $id --exit-status"`, watchHint},
		"heredoc in bash -ce":                {"bash -ce 'cat > f <<EOF\nhi\nEOF'", heredocHint},
		"heredoc in bash -c, $file":          {"bash -c \"cat > $TARGET <<EOF\nhi\nEOF\"", heredocHint},
		"stash in sh -o -c":                  {"sh -o pipefail -c 'git stash'", stashHint},
		"stash in eval":                      {"eval 'git stash'", stashHint},
		"unclosed heredoc in bash -c, $file": {"bash -c \"cat > $f <<EOF\nhi\"", heredocHint},
		"stash before an error, with $x":     {"bash -c \"git stash\n) $x\"", stashHint},
		"stash at depth 3":                   {"bash -c \"bash -c 'bash -c git\\\\ stash'\"", stashHint},
		// parse errors
		"unclosed heredoc":      {"cat > f <<EOF\nhi", parseHint},
		"error after stash":     {"git stash\n)", parseHint},
		"unbalanced quote":      {"echo 'git stash", parseHint},
		"zsh-only expansion":    {"echo ${=WIT}", parseHint},
		"bash -c with an error": {"bash -c 'git stash\n)'", parseHint},
		// git stash
		"bare stash":               {"git stash", stashHint},
		"stash -u":                 {"git stash -u", stashHint},
		"stash push no message":    {"git stash push -u", stashHint},
		"stash push empty -m":      {"git stash push -m ''", stashHint},
		"stash push --message=":    {"git stash push --message=", stashHint},
		"stash -m as a path":       {"git stash push -- -m", stashHint},
		"stash pop":                {"git stash pop", stashHint},
		"stash save no message":    {"git stash save", stashHint},
		"stash with git -C":        {"git -C /home/nono/ts/x stash", stashHint},
		"stash with --config-env":  {"git --config-env core.editor=EDITOR stash", stashHint},
		"stash after cd":           {"cd /x && git stash && git pull", stashHint},
		"stash after a heredoc":    {"python3 - <<'EOF'\nprint(1)\nEOF\ngit stash", stashHint},
		"backslash command":        {`\git stash`, stashHint},
		"backslash subcommand":     {`git sta\sh`, stashHint},
		"ansi-c quoted subcommand": {`git $'sta\x73h'`, stashHint},
		"ansi-c quoted command":    {`$'gi\164' stash`, stashHint},
		"ansi-c script in bash -c": {`bash -c $'echo a\ngit stash'`, stashHint},
		"stash with --attr-source": {"git --attr-source HEAD stash", stashHint},
		"backslash pkill":          {`\pkill -f x`, pgrepHint},
		// git reset
		"reset soft main":           {"git reset --soft main", resetHint},
		"reset soft origin/main":    {"git reset --soft origin/main", resetHint},
		"reset soft main~1":         {"git reset --soft main~1", resetHint},
		"reset mixed main":          {"git reset --mixed main", resetHint},
		"reset default mode main":   {"git reset main", resetHint},
		"reset refs/heads/main":     {"git reset --soft refs/heads/main", resetHint},
		"reset soft main, bare --":  {"git reset --soft main --", resetHint},
		"reset main, bare --":       {"git reset main --", resetHint},
		"reset keep then soft main": {"git reset --keep --soft main", resetHint},
		// heredoc writes
		"cat > file heredoc":       {"cat > /x/f.py <<'EOF'\nimport os\nEOF", heredocHint},
		"cat heredoc then > file":  {"cat <<EOF >/x/f.txt\nhi\nEOF", heredocHint},
		"cat <<- heredoc":          {"cat > f <<-EOF\n\thi\n\tEOF", heredocHint},
		"cat heredoc &> file":      {"cat &>f <<EOF\nhi\nEOF", heredocHint},
		"cat heredoc >& file":      {"cat >& out.txt <<EOF\nhi\nEOF", heredocHint},
		"cat heredoc >| file":      {"cat >|f <<EOF\nhi\nEOF", heredocHint},
		"cat heredoc 1> file":      {"cat 1>f <<EOF\nhi\nEOF", heredocHint},
		"cat heredoc 01> file":     {"cat 01>f <<EOF\nhi\nEOF", heredocHint},
		"cat /dev/stdin heredoc":   {"cat /dev/stdin > f <<EOF\nx\nEOF", heredocHint},
		"cat /dev/fd/0 heredoc":    {"cat /dev/fd/0 > f <<EOF\nx\nEOF", heredocHint},
		"cat - heredoc":            {"cat - <<EOF > f\nhi\nEOF", heredocHint},
		"group redirect to file":   {"{ cat <<EOF; } > f\nhi\nEOF", heredocHint},
		"group heredoc to cat > f": {"{ cat > f; } <<EOF\nhi\nEOF", heredocHint},
		"tee file heredoc":         {"tee f.txt <<EOF >/dev/null\nhi\nEOF", heredocHint},
		"tee -- -notes":            {"tee -- -notes <<EOF\nhi\nEOF", heredocHint},
		"tee stdout to file":       {"tee /dev/null <<EOF > f\nhi\nEOF", heredocHint},
		"heredoc in bash -c":       {"bash -c 'cat > f <<EOF\nhi\nEOF'", heredocHint},
		// gh run watch
		"watch default interval":         {"gh run watch 123", watchHint},
		"watch exit status":              {"gh run watch 123 --exit-status", watchHint},
		"watch short interval":           {"gh run watch 123 -i 10", "--interval 10"},
		"watch short interval joined":    {"gh run watch 123 -i5", "--interval 5"},
		"watch --interval=3":             {"gh run watch --interval=3 123", "--interval 3"},
		"watch octal interval":           {"gh run watch --interval 030 1", "--interval 24"},
		"watch interval 0":               {"gh run watch 1 -i 0", "--interval 0"},
		"watch last interval wins":       {"gh run watch 1 -i 60 -i 5", "--interval 5"},
		"watch interval after --":        {"gh run watch 123 -- --interval=60", "default interval"},
		"watch interval set at run time": {`gh run watch 1 -i "$n"`, "set at run time"},
		"watch with -R":                  {"gh -R o/r run watch 123", watchHint},
		"watch with --repo":              {"gh --repo o/r run watch 123", watchHint},
		"watch after cd, before pipe":    {"cd /x && gh run watch 123 | tail -5", watchHint},
		"watch under timeout":            {"timeout 600 gh run watch 123 --exit-status", watchHint},
		"watch full path":                {"/home/nono/.local/bin/gh run watch 123", watchHint},
		"watch inside bash -c":           {"bash -c 'gh run watch 123 --exit-status'", watchHint},
		"watch on second line":           {"ls\ngh run watch 123", watchHint},
		"watch, interval elsewhere":      {"gh run watch 123; sleep 60 --interval 60", watchHint},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			code, stderr := runBashHook(t, c.command)
			if code != 2 || !strings.Contains(stderr, c.hint) || !strings.HasPrefix(stderr, blockedPrefix) {
				t.Errorf("got exit %d, stderr %q; want exit 2, %q and the prefix %q", code, stderr, c.hint, blockedPrefix)
			}
		})
	}
}

func TestBashAllows(t *testing.T) {
	cases := map[string]string{
		// pgrep -f and pkill -f
		"pgrep without -f":            "pgrep gridlab",
		"pgrep -a":                    "pgrep -a gridlab",
		"pgrep -f bracketed":          "pgrep -f '[g]o test -race'",
		"pgrep -f all branches":       "pgrep -f '[g]o test|[r]eplay.sh'",
		"pgrep -- -f":                 "pgrep -- -f",
		"pkill -O, bracketed pattern": "pkill -O 5 -f '[g]o test'",
		"pkill --older, bracketed":    "pkill --older 5 -f '[g]o test'",
		"pkill by name":               "pkill gridlab",
		"kill pid":                    "kill 1234",
		"pkill in a string":           "echo 'pkill -f x'",
		"pkill in a grep pattern":     "grep -n 'pkill -f' notes.md",
		"lookup with command -v":      "command -v git stash",
		"lookup with command -V":      "command -V pkill",
		// wrappers
		"nice -n make":   "nice -n 19 make test",
		"sudo -u ls":     "sudo -u root ls",
		"env assignment": "env FOO=1 make",
		"xargs echo":     "xargs -n1 echo",
		"watch ls":       "watch -n 5 ls",
		// nested scripts
		"bash runs a file":            "bash script.sh",
		"bash -c with only a var":     `bash -c "$CMD"`,
		"bash -c clean":               "bash -c 'echo ok'",
		"eval of a substitution":      `eval "$(ssh-agent)"`,
		"stash at depth 4":            "bash -c \"bash -c 'bash -c \\\"bash -c git\\\\ stash\\\"'\"",
		"bash -c with a substitution": "bash -c \"$(printf x)\"",
		"ansi-c script that parses":   "bash -c $'if true; then\\necho hi\\nfi'",
		"ansi-c script in eval":       "eval $'for i in 1; do\\necho $i\\ndone'",
		"line before an error, $x":    "bash -c \"echo ok\n) $x\"",
		"watch runtime then 60":       `gh run watch 1 -i "$n" -i 60`,
		"watch -x with a command":     "watch -x git status",
		"cat a file and stdin alias":  "cat a.txt > f",
		"zsh script with zsh syntax":  "zsh -c 'for f in ${=F}; do echo $f; done'",
		// git stash
		"stash push with message":     "git stash push -u -m 'wip-tag'",
		"stash -m joined":             "git stash -mtag",
		"stash -um":                   "git stash push -um tagged",
		"stash --message=":            "git stash push --message=tag",
		"stash -m and a path":         "git stash push -m tag -- file",
		"stash message from a var":    `git stash push -m "$TAG"`,
		"stash save with message":     "git stash save tag",
		"stash list":                  "git stash list --format='%H %gs'",
		"stash apply":                 "git stash apply abc123",
		"stash drop":                  "git stash drop stash@{2}",
		"git words as echo arguments": "echo git stash pop",
		// git reset
		"reset merge base":        "git reset --soft \"$(git merge-base HEAD origin/main)\"",
		"reset soft HEAD~1":       "git reset --soft HEAD~1",
		"reset hard main":         "git reset --hard origin/main",
		"reset keep main":         "git reset --keep main",
		"reset merge main":        "git reset --merge main",
		"reset soft then hard":    "git reset --soft --hard main",
		"reset paths from main":   "git reset main -- file.go",
		"reset main and a path":   "git reset main file.go",
		"reset patch":             "git reset -p main",
		"reset soft other branch": "git reset --soft maintenance",
		// heredocs
		"cat >> append heredoc":          "cat >> f <<EOF\nhi\nEOF",
		"cat &>> append heredoc":         "cat &>> f <<EOF\nhi\nEOF",
		"tee -a heredoc":                 "tee -a f <<EOF\nhi\nEOF",
		"tee /dev/null heredoc":          "tee /dev/null <<EOF\nhi\nEOF",
		"tee /dev/stderr heredoc":        "tee /dev/stderr <<EOF\nhi\nEOF",
		"python heredoc edit":            "python3 - <<'EOF'\ns = open('f').read()\nassert s.count('a') == 1\nEOF",
		"cat heredoc to a pipe":          "cat <<EOF | wc -l\na\nEOF",
		"cat heredoc to stderr":          "cat <<EOF >&2\nwarning\nEOF",
		"cat heredoc to /dev/stderr":     "cat <<EOF >/dev/stderr\nwarning\nEOF",
		"cat heredoc to /dev/null":       "cat <<EOF >/dev/null\nhi\nEOF",
		"cat heredoc, stderr to a file":  "cat <<EOF 2>err.txt\nhi\nEOF",
		"cat heredoc, fd 2 to /dev/null": "cat <<EOF 2>/dev/null\nhi\nEOF",
		"cat heredoc closed stdout":      "cat <<EOF >&-\nhi\nEOF",
		"cat a file, heredoc ignored":    "cat a.txt <<EOF > f\nhi\nEOF",
		"cat file > file":                "cat a.txt > b.txt",
		"group to a pipe":                "{ cat <<EOF; } | wc -l\nhi\nEOF",
		"pipe inside a group to file":    "{ cat <<EOF | wc -l; } > f\nhi\nEOF",
		"group reads a file":             "{ cat > f; } < in.txt",
		"heredoc in a substitution":      "x=$(cat <<EOF\nhi\nEOF\n)",
		"substitution, outer redirect":   "printf %s \"$(cat <<EOF\nhi\nEOF\n)\" > out",
		"cat reads a pipe in a group":    "{ echo hi | cat > f; } <<EOF\nhi\nEOF",
		"heredoc commit message":         "git commit -m \"$(cat <<'EOF'\nTitle\n\nBody\nEOF\n)\"",
		"banned words in a heredoc body": "python3 - <<'EOF'\nprint('pkill -f x; git stash')\nEOF",
		// gh run watch
		"watch interval 30":      "gh run watch 123 -i 30",
		"watch interval 60 long": "gh run watch 123 --interval 60 --exit-status",
		"watch interval joined":  "gh run watch --interval=120 123",
		"watch -i=60":            "gh run watch 123 -i=60",
		"watch hex interval":     "gh run watch 1 --interval 0x1e",
		"watch last 60 wins":     "gh run watch 1 -i 5 -i 60",
		"watch invalid interval": "gh run watch 1 -i abc",
		"watch --help":           "gh run watch --help",
		"other gh run command":   "gh run view 123 --json status",
		"watch in a string":      "echo 'see gh run watch'",
		// other
		"no command": "ls -la",
		"empty":      "",
	}
	for name, command := range cases {
		t.Run(name, func(t *testing.T) {
			if code, stderr := runBashHook(t, command); code != 0 {
				t.Errorf("got exit %d, stderr %q; want exit 0", code, stderr)
			}
		})
	}
}

func TestBashReviewWorktree(t *testing.T) {
	const (
		tree = "/tmp/claude-1000/s/978512473459/scratchpad/review-a"
		run  = "/home/nono/.claude/skills/adversarial-review/bin/reviewrun -log /r/resources.jsonl -label A -- "
	)
	cases := []struct {
		name, cwd, command string
		blocked            bool
	}{
		// blocked: a heavy command in a review worktree, without reviewrun
		{"cd and npx vitest", "/home/nono/ts/x", "cd " + tree + " && npx vitest run src/a.spec.ts", true},
		{"cwd and npx vitest", tree, "npx vitest run src/a.spec.ts", true},
		{"cwd under the worktree", tree + "/src", "npx vitest run a.spec.ts", true},
		{"mutate worktree", "/tmp/claude-1000/s/1/scratchpad/mutate", "npm test", true},
		{"worktree without scratchpad", "/tmp/claude-1000/s/212855389294/review-f", "npx vitest run", true},
		{"function under timeout and nice", tree, "run(){ timeout 300 nice -n 19 npx vitest run \"$@\"; }; run src/a", true},
		{"node_modules bin", tree, "node_modules/.bin/vitest run src/a", true},
		{"node runs vitest", tree, "node node_modules/.bin/vitest run", true},
		{"ng test", tree, "npx ng test", true},
		{"ng build direct", tree, "ng build", true},
		{"npm run test:ci", tree, "npm run test:ci -- --maxWorkers=1", true},
		{"npm --prefix run build", "/x", "npm --prefix " + tree + " run build", true},
		{"npm exec vitest", tree, "npm exec -- vitest run", true},
		{"npm run typecheck", tree, "npm run typecheck", true},
		{"go test", tree, "go test -count=1 ./...", true},
		{"go -C test", "/x", "go -C " + tree + " test ./...", true},
		{"inside bash -c", tree, "bash -c 'npx vitest run'", true},
		{"yarn script", tree, "yarn test:ci", true},
		// allowed
		{"through reviewrun", tree, run + "npx vitest run src/a.spec.ts", false},
		{"reviewrun under cd", "/x", "cd " + tree + " && " + run + "go test ./...", false},
		{"light command", tree, "git diff --stat && npx eslint src/a.ts", false},
		{"npm run lint", tree, "npm run lint", false},
		{"go vet", tree, "go vet ./...", false},
		{"go build", tree, "go build ./...", false},
		{"vitest outside review", "/home/nono/ts/ui-scratch", "npx vitest run src/a.spec.ts", false},
		{"review in a file name", "/home/nono/ts/x", "npx vitest run src/review-a.spec.ts", false},
		{"review-a outside a session dir", "/home/nono/review-a", "npm test", false},
		{"review-ab is not a worktree", "/tmp/claude-1000/s/1/review-ab", "npm test", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, stderr := runHook(t, "bash", map[string]any{"tool_name": "Bash", "cwd": c.cwd,
				"tool_input": map[string]string{"command": c.command}})
			want := 0
			if c.blocked {
				want = 2
			}
			if code != want || (c.blocked && !strings.Contains(stderr, "reviewrun")) {
				t.Errorf("got exit %d, stderr %q; want exit %d", code, stderr, want)
			}
		})
	}
}

func TestVerifyGoesThroughTgxVerify(t *testing.T) {
	for command, blocked := range map[string]bool{
		"npm run verify": true,
		"cd /x && npm run -s verify > /x/log 2>&1; echo $?": true,
		"npm run verify -- vitest build":                    true,
		"npm --prefix /x run verify":                        true,
		"timeout 900 nice npm run verify":                   true,
		"node scripts/verify/check-pr-review.mjs build":     true,
		"tgx-verify":                                   false,
		"tgx-verify vitest build":                      false,
		"npm run build -- verify":                      false,
		"npm run verify:other":                         false,
		"grep -n 'npm run verify' AGENTS.md":           false,
		"npx vitest run scripts/verify/gates.spec.mjs": false,
	} {
		event, err := json.Marshal(map[string]any{"cwd": "/x", "tool_input": map[string]string{"command": command}})
		if err != nil {
			t.Fatal(err)
		}
		var stderr strings.Builder
		code := runBash(strings.NewReader(string(event)), &stderr)
		if (code == 2) != blocked || blocked && !strings.Contains(stderr.String(), "tgx-verify") {
			t.Errorf("%q: exit %d, stderr %q; want blocked %v", command, code, stderr.String(), blocked)
		}
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"nope"}, {"bash", "extra"}} {
		var stderr strings.Builder
		if code := run(args, strings.NewReader("{}"), &stderr); code != 1 || !strings.Contains(stderr.String(), "usage") {
			t.Errorf("run(%q) = %d, %q; want 1 and the usage", args, code, stderr.String())
		}
	}
}

func TestBadInputAllows(t *testing.T) {
	for _, sub := range []string{"bash", "jactionlint"} {
		if code := run([]string{sub}, strings.NewReader("not json"), &strings.Builder{}); code != 0 {
			t.Errorf("%s on bad JSON exits %d; want 0", sub, code)
		}
	}
}
