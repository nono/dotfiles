package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

const (
	minWatchInterval = 30                         // seconds between two polls of `gh run watch`
	maxDepth         = 3                          // nesting of `bash -c` and `eval` scripts that are parsed
	dynamic          = "\x00"                     // stands for the part of a word that is known only at run time
	placeholder      = "__claude_hooks_dynamic__" // dynamic, in a nested script that is parsed again
)

const (
	pgrepMsg = "`pgrep -f` and `pkill -f` match the shell of the Bash tool itself, because its command line holds " +
		"the pattern. Wait on a background task through its notification or its PID (`wait $pid`, `kill -0 $pid`), " +
		"stop it with TaskStop or `kill $pid`, and test a lock with `flock -n FILE true`. If a pattern is " +
		"unavoidable, bracket one letter: `pgrep -f '[g]o test'`."
	stashMsg = "All worktrees and sessions share one stash stack. Use `git stash push -u -m \"<unique tag>\"`, note " +
		"the entry's SHA from `git stash list --format='%H %gs'`, restore with `git stash apply <sha>`, then drop " +
		"the entry found by its tag. In a throwaway worktree, run `git worktree remove --force <path>` instead."
	resetMsg = "Worktrees share refs, so local main can be ahead of this branch's base, and a soft or mixed reset " +
		"onto it keeps the old tree on the new parent: the next commit reverts the PRs merged since. Reset onto " +
		"the merge base: `git reset --soft \"$(git merge-base HEAD origin/main)\"`, then check that " +
		"`git diff --stat origin/main...HEAD` lists only the files of the change."
	heredocMsg = "Write a whole file with the Write tool, not a heredoc; for a multi-line commit message, write it " +
		"with Write and run `git commit -F <file>`."
	watchMsg = "`gh run watch` with %s sends too many GitHub API requests: at 3 s it sends about 2400 an hour, and " +
		"all gh clients and Claude Code sessions share one limit of 5000 an hour. Add `--interval 60` (at least " +
		"%d) to the command."
	parseMsg = "The hook cannot parse this command as bash (%v). Bash runs the lines before a syntax error, so the " +
		"hook does not let it through: fix the syntax."
	reviewrunMsg = "This command runs a test or a build in a review worktree. Up to six reviewers run at once, and one " +
		"vitest or ng run alone takes 2 GiB or more, so run it through reviewrun, which caps its memory and logs its " +
		"peak: `<skill dir>/bin/reviewrun -log <resource log> -label <your letter> -- <command>`. Give all spec paths " +
		"to one vitest run: each run pays the 2 GiB again."
	verifyMsg = "Two `npm run verify` at once slow each other until tests time out, and other sessions run it too. In " +
		"the worktree, run `tgx-verify [check]...` in the background: it runs the same checks, waits while another " +
		"run is active, and logs the memory peak."
)

// wrapper describes a command that runs the command named by its arguments.
type wrapper struct {
	values   string   // short options that take a value
	long     []string // long options that take a value, also as --name=value
	script   string   // short option whose value is a shell script, or the words of one
	scripts  []string // long options whose value is a shell script, or the words of one
	lookup   string   // short options that look the command up instead of running it
	operands int      // words between the options and the command: the duration of timeout, the file of flock
	joins    string   // short option that runs the operands as a command; without it, they are joined into a script
}

var (
	mainRef    = regexp.MustCompile(`^(refs/heads/|refs/remotes/)?((origin|upstream)/)?(main|master)([~^@].*)?$`)
	assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
	signal     = regexp.MustCompile(`^-([0-9]+|[A-Z][A-Z0-9+-]+)$`) // a signal of pkill: -9, -STOP, -SIGRTMIN+1
	wrappers   = map[string]wrapper{
		"builtin": {},
		"command": {lookup: "vV"},
		"doas":    {values: "uC"},
		"env": {values: "uCSfa", script: "S", scripts: []string{"--split-string"},
			long: []string{"--unset", "--chdir", "--split-string", "--file", "--argv0"}},
		"exec":    {values: "a"},
		"flock":   {values: "wEc", script: "c", operands: 1, scripts: []string{"--command"}, long: []string{"--wait", "--timeout", "--conflict-exit-code", "--command"}},
		"ionice":  {values: "cnpPu", long: []string{"--class", "--classdata", "--pid", "--pgid", "--uid"}},
		"nice":    {values: "n", long: []string{"--adjustment"}},
		"nohup":   {},
		"setsid":  {},
		"stdbuf":  {values: "ioe", long: []string{"--input", "--output", "--error"}},
		"sudo":    {values: "CDgpRrtTUu", long: []string{"--close-from", "--chdir", "--group", "--prompt", "--chroot", "--role", "--type", "--command-timeout", "--other-user", "--user"}},
		"time":    {values: "fo", long: []string{"--format", "--output"}},
		"timeout": {values: "sk", operands: 1, long: []string{"--signal", "--kill-after"}},
		"watch":   {values: "nq", joins: "x", long: []string{"--interval", "--equexit"}},
		"xargs":   {values: "adEILnPs", long: []string{"--arg-file", "--delimiter", "--max-lines", "--max-args", "--max-procs", "--max-chars", "--process-slot-var"}},
	}
	shells = map[string]bool{"sh": true, "bash": true, "zsh": true, "dash": true, "ksh": true}
	// Options of git itself, before the subcommand, that take their value as the next word.
	gitValueOpts = map[string]bool{"-C": true, "-c": true, "--git-dir": true, "--work-tree": true, "--namespace": true,
		"--config-env": true, "--super-prefix": true, "--attr-source": true}
	// Long options of pgrep and pkill that take their value as the next word.
	pgrepLongValues = map[string]bool{"--delimiter": true, "--pgroup": true, "--group": true, "--parent": true,
		"--session": true, "--terminal": true, "--euid": true, "--uid": true, "--pidfile": true, "--signal": true,
		"--runstates": true, "--ns": true, "--nslist": true, "--env": true, "--cgroup": true, "--older": true, "--queue": true}
	// Operands of cat that read its standard input.
	stdinFiles      = map[string]bool{"-": true, "/dev/stdin": true, "/dev/fd/0": true, "/proc/self/fd/0": true}
	unclosedHeredoc = regexp.MustCompile("unclosed here-document `(.+)`")
	// Files that a redirect writes to without writing a file.
	notFiles = map[string]bool{"/dev/null": true, "/dev/stdout": true, "/dev/stderr": true, "/dev/tty": true,
		"/dev/fd/1": true, "/dev/fd/2": true}
	// A worktree of the adversarial-review skill: <scratchpad>/review-<letter> or <scratchpad>/mutate, under the
	// session directory of Claude Code.
	reviewTree = regexp.MustCompile(`/claude-[0-9]+/\S*/(review-[a-z]|mutate)(/|$|[^A-Za-z0-9_-])`)
	// Tools whose one run takes gigabytes of memory.
	heavyTools = map[string]bool{"vitest": true, "ng": true, "playwright": true, "storybook": true, "jest": true}
	// npm scripts that run one of heavyTools.
	heavyScript = regexp.MustCompile(`^(test|build|start|storybook|typecheck|e2e)(:|$)`)
	// Options of npm, pnpm and yarn that take their value as the next word.
	npmValueOpts = map[string]bool{"--prefix": true, "-C": true, "--dir": true, "-w": true, "--workspace": true,
		"--filter": true, "--cwd": true}
)

// runBash reads a PreToolUse event of the Bash tool and returns 2, with the reason on stderr, when its command
// must not run.
func runBash(stdin io.Reader, stderr io.Writer) int {
	var event struct {
		Cwd       string `json:"cwd"`
		ToolInput struct {
			Command string `json:"command"`
		} `json:"tool_input"`
	}
	if err := json.NewDecoder(stdin).Decode(&event); err != nil {
		return 0
	}
	root := event.ToolInput.Command
	c := checker{root: root, review: reviewTree.MatchString(event.Cwd+"/") || reviewTree.MatchString(root)}
	msg := c.check(c.root, 0, false)
	if msg == "" {
		return 0
	}
	fmt.Fprintln(stderr, blockedPrefix+msg)
	return 2
}

// blockedPrefix starts each block message. The hook blocks the whole command, so an agent that chained several
// steps must know that none of them ran, the steps before the blocked one included.
const blockedPrefix = "Blocked: nothing in this command ran, not even the steps before the blocked one. "

// checker checks one command of the Bash tool.
type checker struct {
	root   string // the whole command; the shell that runs it has it on its command line
	review bool   // the command runs in, or names, a worktree of the adversarial-review skill
	remote bool   // the command runs on another host, through ssh
}

// check returns why the first command of script that must not run is blocked, or "" when none is. lenient lets a
// script through that does not parse, for a nested script whose expansions were replaced by a placeholder.
func (c checker) check(script string, depth int, lenient bool) string {
	file, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(script), "")
	if err != nil {
		if lenient {
			return c.checkUnparsed(script, err, depth)
		}
		return fmt.Sprintf(parseMsg, err)
	}
	var stack []syntax.Node // the node being visited and its ancestors
	msg := ""
	syntax.Walk(file, func(node syntax.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, node)
		if stmt, ok := node.(*syntax.Stmt); ok && msg == "" {
			msg = c.checkStmt(stmt, stack, depth)
		}
		return msg == ""
	})
	return msg
}

// checkUnparsed checks a nested script that does not parse, as bash runs it: bash ends an unclosed heredoc at the end
// of the script, and runs the lines before a syntax error.
func (c checker) checkUnparsed(script string, err error, depth int) string {
	var pe syntax.ParseError
	if !errors.As(err, &pe) {
		return ""
	}
	if m := unclosedHeredoc.FindStringSubmatch(pe.Text); m != nil && !strings.HasSuffix(script, "\n"+m[1]) {
		return c.check(script+"\n"+m[1], depth, true)
	}
	if line := int(pe.Pos.Line()); line > 1 {
		return c.check(strings.Join(strings.Split(script, "\n")[:line-1], "\n"), depth, true)
	}
	return ""
}

// nested checks a script that a command runs, such as the argument of `bash -c`. notBash lets it through when it
// does not parse, as the script of zsh or ksh may not be bash.
func (c checker) nested(script string, depth int, notBash bool) string {
	if depth >= maxDepth {
		return ""
	}
	lenient := notBash || strings.Contains(script, dynamic)
	return c.check(strings.ReplaceAll(script, dynamic, placeholder), depth+1, lenient)
}

func (c checker) checkStmt(stmt *syntax.Stmt, stack []syntax.Node, depth int) string {
	call, ok := stmt.Cmd.(*syntax.CallExpr)
	if !ok {
		return ""
	}
	args := make([]string, len(call.Args))
	for i, w := range call.Args {
		args[i] = wordString(w)
	}
	if len(args) == 0 && mentionsProd(nil, call.Assigns) {
		return fmt.Sprintf(prodFixMsg, "a variable holds the address of a production host. Write the address in the "+
			"command that uses it")
	}
	i, msg := c.commandIndex(args, depth)
	if i < 0 {
		return msg
	}
	name, rest := path.Base(args[i]), args[i+1:]
	switch name {
	case "ssh":
		return c.checkSSH(rest, depth)
	case "scp", "rsync":
		return checkCopy(name, rest)
	case "curl":
		if mentionsProd(rest, call.Assigns) || slices.ContainsFunc(rest, prodBare.MatchString) {
			if !curlReadOnly(rest, false) {
				return prodBlock("this request can change data: only GET and HEAD without a body may go there")
			}
			return ""
		}
	case "sftp", "sshfs", "mosh", "ssh-copy-id":
		if slices.ContainsFunc(rest, prodDest.MatchString) {
			return prodBlock(fmt.Sprintf("`%s` can write to it", name))
		}
	}
	if mentionsProd(args[i:], call.Assigns) {
		return prodBlock("this command reaches it without ssh, so the hook cannot check it")
	}
	if c.remote && name != "eval" && !shells[name] {
		return "" // the local checks do not apply on another host
	}
	if runsVerify(name, rest) {
		return verifyMsg
	}
	if c.review && heavy(name, rest) {
		return reviewrunMsg
	}
	switch name {
	case "pgrep", "pkill":
		return c.checkPgrep(rest)
	case "git":
		return checkGit(rest)
	case "gh":
		return checkWatch(rest)
	case "cat", "tee":
		return checkHeredoc(name, rest, fdTable(stack))
	case "eval":
		return c.nested(strings.Join(rest, " "), depth, false)
	}
	if script, ok := shellScript(rest); ok && shells[name] {
		return c.nested(script, depth, name == "zsh" || name == "ksh")
	}
	return ""
}

// wordString returns the text of w after quote removal, with dynamic in place of each expansion.
func wordString(w *syntax.Word) string {
	var b strings.Builder
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(unescape(p.Value, false))
		case *syntax.SglQuoted:
			if !p.Dollar {
				b.WriteString(p.Value)
			} else if s, err := expand.Literal(nil, &syntax.Word{Parts: []syntax.WordPart{p}}); err == nil {
				b.WriteString(s) // $'...' with its escapes decoded
			} else {
				b.WriteString(dynamic)
			}
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				if lit, ok := inner.(*syntax.Lit); ok {
					b.WriteString(unescape(lit.Value, true))
				} else {
					b.WriteString(dynamic)
				}
			}
		default:
			b.WriteString(dynamic)
		}
	}
	return strings.ReplaceAll(b.String(), placeholder, dynamic)
}

// unescape removes the backslashes that quote a character, as bash does outside quotes or, with inDouble, inside
// double quotes.
func unescape(s string, inDouble bool) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 == len(s) {
			b.WriteByte(s[i])
			continue
		}
		next := s[i+1]
		switch {
		case next == '\n':
			i++
		case !inDouble || strings.IndexByte("$`\"\\", next) >= 0:
			b.WriteByte(next)
			i++
		default:
			b.WriteByte('\\')
		}
	}
	return b.String()
}

// commandIndex returns the index of the command that args runs, after wrappers such as sudo, nice or xargs and
// their options. It returns -1 when args runs no command of its own, with the verdict on the script of a wrapper
// such as `flock -c` or `env -S`.
func (c checker) commandIndex(args []string, depth int) (int, string) {
	i := 0
	for i < len(args) {
		name := path.Base(args[i])
		w, ok := wrappers[name]
		if !ok {
			return i, ""
		}
		next, script, lookup := skipWrapper(name, w, args, i+1)
		switch {
		case lookup:
			return -1, ""
		case script != "":
			return -1, c.nested(script, depth, false)
		}
		i = next
	}
	return -1, ""
}

// skipWrapper returns the index of the command after the options and operands of wrapper w, which start at i. It
// also returns the script the wrapper runs, if any, and whether the wrapper only looks the command up.
func skipWrapper(name string, w wrapper, args []string, i int) (int, string, bool) {
	script, lookup, runs := "", false, false
	for i < len(args) && strings.HasPrefix(args[i], "-") && args[i] != "-" {
		a := args[i]
		i++
		if a == "--" {
			break
		}
		if strings.HasPrefix(a, "--") {
			opt, value, joined := strings.Cut(a, "=")
			if slices.Contains(w.long, opt) && !joined && i < len(args) {
				value = args[i]
				i++
			}
			if slices.Contains(w.scripts, opt) {
				script = value
			}
			runs = runs || opt == "--exec"
			continue
		}
		for k, r := range a[1:] {
			if strings.ContainsRune(w.lookup, r) {
				lookup = true
			}
			runs = runs || strings.ContainsRune(w.joins, r)
			if !strings.ContainsRune(w.values, r) {
				continue
			}
			value := a[k+2:]
			if value == "" && i < len(args) {
				value = args[i]
				i++
			}
			if strings.ContainsRune(w.script, r) {
				script = value
			}
			break
		}
	}
	for name == "env" && i < len(args) && assignment.MatchString(args[i]) {
		i++
	}
	i += w.operands
	if name == "flock" && i+1 < len(args) && (args[i] == "-c" || args[i] == "--command") {
		script = args[i+1]
	}
	if w.joins != "" && !runs && i < len(args) {
		script = strings.Join(args[i:], " ") // watch runs its operands with sh -c
	}
	return i, script, lookup
}

// shellScript returns the script of a shell command line such as `bash -lc SCRIPT`, and false when it has none.
func shellScript(args []string) (string, bool) {
	hasC := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			if hasC && i+1 < len(args) {
				return args[i+1], true
			}
			return "", false
		case a == "--rcfile" || a == "--init-file":
			i++
		case strings.HasPrefix(a, "--"):
		case len(a) > 1 && (a[0] == '-' || a[0] == '+'):
			if a[0] == '-' && strings.ContainsRune(a[1:], 'c') {
				hasC = true
			}
			if strings.ContainsAny(a[1:], "oO") {
				i++ // the name of the option
			}
		default:
			return a, hasC
		}
	}
	return "", false
}

// checkPgrep blocks `pgrep -f` and `pkill -f` when their pattern matches the command line of the shell that runs
// them.
func (c checker) checkPgrep(args []string) string {
	full, ignoreCase, pattern, havePattern := false, false, "", false
	for i := 0; i < len(args); i++ { // procps reads options after the pattern too
		a := args[i]
		switch {
		case a == "--":
			if i+1 < len(args) && !havePattern {
				pattern, havePattern = args[i+1], true
			}
			i = len(args)
		case !strings.HasPrefix(a, "-") || a == "-":
			if !havePattern {
				pattern, havePattern = a, true
			}
		case signal.MatchString(a):
		case strings.HasPrefix(a, "--"):
			opt, _, joined := strings.Cut(a, "=")
			full = full || opt == "--full"
			ignoreCase = ignoreCase || opt == "--ignore-case"
			if pgrepLongValues[opt] && !joined {
				i++
			}
		default:
			for k, r := range a[1:] {
				full = full || r == 'f'
				ignoreCase = ignoreCase || r == 'i'
				if strings.ContainsRune("dgGPstuUFrOq", r) {
					if k == len(a)-2 {
						i++ // the value is the next word
					}
					break
				}
			}
		}
	}
	if !full || !havePattern {
		return ""
	}
	if ignoreCase {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil || strings.Contains(pattern, dynamic) || re.MatchString("bash -c "+c.root) {
		return pgrepMsg
	}
	return ""
}

func checkGit(args []string) string {
	i := 0
	for i < len(args) && strings.HasPrefix(args[i], "-") {
		if gitValueOpts[args[i]] {
			i++
		}
		i++
	}
	if i >= len(args) {
		return ""
	}
	switch args[i] {
	case "stash":
		return checkStash(args[i+1:])
	case "reset":
		return checkReset(args[i+1:])
	}
	return ""
}

func checkStash(args []string) string {
	sub, rest := "push", args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub, rest = args[0], args[1:]
	}
	switch sub {
	case "pop":
		return stashMsg
	case "push":
		if !stashHasMessage(rest) {
			return stashMsg
		}
	case "save":
		var words []string
		for _, a := range rest {
			if !strings.HasPrefix(a, "-") {
				words = append(words, a)
			}
		}
		if strings.Join(words, "") == "" {
			return stashMsg
		}
	}
	return ""
}

// stashHasMessage reports whether the options of `git stash push` give a message that is not empty.
func stashHasMessage(args []string) bool {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			return false
		case a == "--message" || a == "-m":
			return i+1 < len(args) && args[i+1] != ""
		case strings.HasPrefix(a, "--message="):
			return a != "--message="
		case a == "--pathspec-from-file":
			i++
		case strings.HasPrefix(a, "--"):
		case strings.HasPrefix(a, "-"):
			if k := strings.IndexByte(a, 'm'); k > 0 {
				if a[k+1:] != "" {
					return true
				}
				return i+1 < len(args) && args[i+1] != ""
			}
		}
	}
	return false
}

// checkReset blocks a soft or mixed reset of the branch onto main.
func checkReset(args []string) string {
	before := args
	if k := slices.Index(args, "--"); k >= 0 {
		if k+1 < len(args) {
			return "" // a path reset does not move HEAD
		}
		before = args[:k]
	}
	mode, targets := "--mixed", []string(nil)
	for _, a := range before {
		switch {
		case a == "--soft" || a == "--mixed" || a == "--hard" || a == "--keep" || a == "--merge":
			mode = a
		case a == "-p" || a == "--patch" || strings.HasPrefix(a, "--pathspec-from-file"):
			return ""
		case !strings.HasPrefix(a, "-"):
			targets = append(targets, a)
		}
	}
	if (mode == "--soft" || mode == "--mixed") && len(targets) == 1 && mainRef.MatchString(targets[0]) {
		return resetMsg
	}
	return ""
}

func checkWatch(args []string) string {
	var positional []string
	interval, given, runtime := int64(0), false, false
	for i := 0; i < len(args); i++ {
		a := args[i]
		value, hasValue := "", false
		switch {
		case a == "--":
			positional = append(positional, args[i+1:]...)
			i = len(args)
		case a == "-h" || a == "--help":
			return ""
		case a == "-R" || a == "--repo":
			i++
		case a == "-i" || a == "--interval":
			if i+1 < len(args) {
				i++
				value, hasValue = args[i], true
			}
		case strings.HasPrefix(a, "--interval="):
			value, hasValue = strings.TrimPrefix(a, "--interval="), true
		case strings.HasPrefix(a, "-i"):
			value, hasValue = strings.TrimPrefix(a[2:], "="), true
		case strings.HasPrefix(a, "-"):
		default:
			positional = append(positional, a)
		}
		if hasValue && strings.Contains(value, dynamic) {
			interval, given, runtime = 0, true, true
		} else if hasValue {
			n, err := strconv.ParseInt(value, 0, 64) // as pflag reads an int: 030 is 24
			if err != nil {
				return "" // gh rejects the value and does not poll
			}
			interval, given, runtime = n, true, false
		}
	}
	if len(positional) < 2 || positional[0] != "run" || positional[1] != "watch" {
		return ""
	}
	if interval >= minWatchInterval {
		return ""
	}
	now := "the default interval of 3 s"
	switch {
	case runtime:
		now = "an --interval set at run time"
	case given:
		now = fmt.Sprintf("--interval %d", interval)
	}
	return fmt.Sprintf(watchMsg, now, minWatchInterval)
}

// fdKind is what a file descriptor of a command reads or writes.
type fdKind int

const (
	fdOther   fdKind = iota // a terminal, a pipe, an append, /dev/null, or unknown
	fdHeredoc               // reads a heredoc
	fdFile                  // replaces the content of a file
)

// fdTable returns the file descriptors of the innermost statement of stack, after the redirects of the statements
// that enclose it, and the pipes and command substitutions between them.
func fdTable(stack []syntax.Node) map[int]fdKind {
	fds := map[int]fdKind{}
	for k, node := range stack {
		switch n := node.(type) {
		case *syntax.Stmt:
			applyRedirects(fds, n.Redirs)
		case *syntax.CmdSubst, *syntax.ProcSubst:
			fds = map[int]fdKind{}
		case *syntax.BinaryCmd:
			if (n.Op != syntax.Pipe && n.Op != syntax.PipeAll) || k+1 == len(stack) {
				continue
			}
			if stack[k+1] == syntax.Node(n.X) {
				fds[1] = fdOther
				if n.Op == syntax.PipeAll {
					fds[2] = fdOther
				}
			} else {
				fds[0] = fdOther
			}
		}
	}
	return fds
}

func applyRedirects(fds map[int]fdKind, redirs []*syntax.Redirect) {
	for _, r := range redirs {
		fd := func(def int) int {
			if r.N != nil {
				if n, err := strconv.Atoi(r.N.Value); err == nil {
					return n
				}
			}
			return def
		}
		switch r.Op {
		case syntax.Hdoc, syntax.DashHdoc:
			fds[fd(0)] = fdHeredoc
		case syntax.RdrIn, syntax.RdrInOut, syntax.WordHdoc:
			fds[fd(0)] = fdOther
		case syntax.DplIn:
			n, err := strconv.Atoi(wordString(r.Word))
			fds[fd(0)] = fdOther
			if err == nil {
				fds[fd(0)] = fds[n]
			}
		case syntax.RdrOut, syntax.RdrClob:
			fds[fd(1)] = target(r.Word)
		case syntax.AppOut:
			fds[fd(1)] = fdOther
		case syntax.RdrAll:
			fds[1], fds[2] = target(r.Word), target(r.Word)
		case syntax.AppAll:
			fds[1], fds[2] = fdOther, fdOther
		case syntax.DplOut:
			word := wordString(r.Word)
			n, err := strconv.Atoi(word)
			switch {
			case err == nil:
				fds[fd(1)] = fds[n]
			case word == "-":
				fds[fd(1)] = fdOther
			case r.N == nil: // `>&FILE` is `&>FILE`
				fds[1], fds[2] = target(r.Word), target(r.Word)
			default:
				fds[fd(1)] = target(r.Word)
			}
		}
	}
}

// target returns what a redirect to w writes.
func target(w *syntax.Word) fdKind {
	if notFiles[wordString(w)] {
		return fdOther
	}
	return fdFile
}

func checkHeredoc(name string, args []string, fds map[int]fdKind) string {
	if fds[0] != fdHeredoc {
		return ""
	}
	options, operands := splitOperands(args)
	switch name {
	case "cat":
		if fds[1] == fdFile && (len(operands) == 0 || slices.ContainsFunc(operands, func(a string) bool { return stdinFiles[a] })) {
			return heredocMsg
		}
	case "tee":
		appends := slices.ContainsFunc(options, func(a string) bool {
			return a == "--append" || (!strings.HasPrefix(a, "--") && strings.ContainsRune(a, 'a'))
		})
		writes := slices.ContainsFunc(operands, func(a string) bool { return !notFiles[a] })
		if fds[1] == fdFile || (writes && !appends) {
			return heredocMsg
		}
	}
	return ""
}

// heavy reports whether the command name with arguments args runs a test suite or a build that takes gigabytes of
// memory: vitest, ng and the like, directly or through npx, npm or node, and `go test`. reviewrun is not heavy: it
// caps what it runs.
func heavy(name string, args []string) bool {
	first := func(skipValues map[string]bool) (string, []string) {
		for i := 0; i < len(args); i++ {
			switch {
			case skipValues[args[i]]:
				i++
			case !strings.HasPrefix(args[i], "-"):
				return args[i], args[i+1:]
			}
		}
		return "", nil
	}
	switch name {
	case "go":
		sub, _ := first(gitValueOpts)
		return sub == "test"
	case "npx", "pnpx", "bunx", "node":
		tool, _ := first(nil)
		return heavyTools[path.Base(tool)]
	case "npm", "pnpm", "yarn":
		sub, rest := first(npmValueOpts)
		switch sub {
		case "test", "t":
			return true
		case "exec", "x", "dlx":
			return slices.ContainsFunc(rest, func(a string) bool { return heavyTools[path.Base(a)] })
		case "run", "run-script":
			script := ""
			for _, a := range rest {
				if !strings.HasPrefix(a, "-") {
					script = a
					break
				}
			}
			return heavyScript.MatchString(script)
		}
		return name == "yarn" && heavyScript.MatchString(sub) // yarn runs a script without `run`
	}
	return heavyTools[name]
}

// runsVerify reports whether the command name with arguments args runs the `verify` script of tgx-ui.
func runsVerify(name string, args []string) bool {
	_, operands := splitOperands(args)
	switch name {
	case "npm", "pnpm", "yarn":
		i := slices.IndexFunc(operands, func(a string) bool { return a == "run" || a == "run-script" })
		return i >= 0 && i+1 < len(operands) && operands[i+1] == "verify"
	case "node":
		return len(operands) > 0 && strings.HasSuffix(operands[0], "scripts/verify/check-pr-review.mjs")
	}
	return false
}

// splitOperands splits args into options and operands; the words after `--` are operands.
func splitOperands(args []string) ([]string, []string) {
	var options, operands []string
	for i, a := range args {
		switch {
		case a == "--":
			return options, append(operands, args[i+1:]...)
		case strings.HasPrefix(a, "-") && a != "-":
			options = append(options, a)
		default:
			operands = append(operands, a)
		}
	}
	return options, operands
}
