package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// The production hosts: only read-only commands and requests may run there. prodHosts is a regexp of their names.
const (
	prodName  = "stef-vitry or stef-services"
	prodHosts = `(stef-vitry|stef-services|100\.85\.14\.88)`
)

const prodMsg = "stef-vitry and stef-services are production: the hook lets only read-only commands run there, and %s. Do not look " +
	"for another way to run it. Give the user the exact command and ask them to run it with `! <command>`."

var (
	// prodDest matches the destination of ssh: host, user@host, ssh://user@host:port, host.domain.
	prodDest = regexp.MustCompile(`(?i)^(ssh://)?([^@/]*@)?` + prodHosts + `(\.[a-z0-9.-]+)?(:[0-9]*)?/?$`)
	// prodBare matches a production host at the start of a word, as curl reads a URL without a scheme.
	prodBare = regexp.MustCompile(`(?i)^` + prodHosts + `([/.:]|$)`)
	// prodRef matches a remote address in a word of another command: user@host, host:path, ssh://host. An address
	// has no space, so a message such as "stef-vitry: fix x" does not match.
	prodRef = regexp.MustCompile(`(?i)^\S*((@|//)` + prodHosts + `\b|(^|[^a-z0-9.-])` + prodHosts + `(\.[a-z0-9-]+)*:)\S*$`)

	sshValues = "BbcDEeFIiJLlmOoPpQRSWw" // options of ssh with a value
	// Options of ssh that forward, run a local command, open a subsystem or read another config.
	sshDenied = "ADFLMNORWXYfsw"
	// Keys of `ssh -o` that run, forward or change nothing.
	sshSafeKeys = map[string]bool{"connecttimeout": true, "batchmode": true, "serveraliveinterval": true,
		"serveralivecountmax": true, "loglevel": true, "stricthostkeychecking": true, "connectionattempts": true}

	// Commands that have no write mode.
	prodReadOnly = map[string]bool{
		"cat": true, "head": true, "tail": true, "ls": true, "grep": true, "egrep": true, "fgrep": true,
		"zgrep": true, "zcat": true, "xzcat": true, "bzcat": true, "rg": true, "wc": true, "stat": true,
		"file": true, "du": true, "df": true, "free": true, "uptime": true, "ps": true, "pgrep": true,
		"whoami": true, "id": true, "uname": true, "echo": true, "printf": true, "pwd": true, "which": true,
		"type": true, "test": true, "[": true, "true": true, "false": true, "cut": true, "tr": true,
		"jq": true, "column": true, "lsblk": true, "lscpu": true, "lsof": true, "netstat": true, "w": true,
		"who": true, "last": true, "getent": true, "readlink": true, "realpath": true, "basename": true,
		"dirname": true, "md5sum": true, "sha256sum": true, "printenv": true, "nproc": true, "vmstat": true,
		"iostat": true, "sleep": true, "cd": true, "diff": true, "cmp": true,
	}
	// Wrappers that may run a read-only command on the host.
	prodWrappers = map[string]bool{"sudo": true, "timeout": true, "nice": true, "ionice": true,
		"stdbuf": true, "xargs": true, "env": true, "command": true, "builtin": true, "nohup": true, "exec": true}
	systemctlRead = map[string]bool{"status": true, "show": true, "cat": true, "is-active": true,
		"is-enabled": true, "is-failed": true, "list-units": true, "list-unit-files": true, "list-timers": true,
		"list-sockets": true, "list-dependencies": true}
	dockerRead = map[string]bool{"ps": true, "logs": true, "inspect": true, "images": true, "stats": true,
		"top": true, "version": true, "info": true, "port": true, "diff": true, "history": true}
	composeRead = map[string]bool{"ps": true, "logs": true, "config": true, "images": true, "top": true, "ls": true}
	gitRead     = map[string]bool{"log": true, "status": true, "diff": true, "show": true, "rev-parse": true,
		"ls-files": true, "blame": true, "describe": true, "shortlog": true}
	journalctlWrites = []string{"--vacuum", "--rotate", "--flush", "--sync", "--relinquish-var",
		"--smart-relinquish-var", "--setup-keys", "--update-catalog"}
	dmesgWrites = []string{"-c", "-C", "-D", "-E", "-n", "--clear", "--read-clear", "--console-off",
		"--console-on", "--console-level"}
	findWrites = []string{"-delete", "-exec", "-execdir", "-ok", "-okdir", "-fprint", "-fprint0", "-fprintf", "-fls"}
)

// prodFixMsg blocks a command that the hook cannot check, but that the agent can write again in a form it can.
const prodFixMsg = "The hook cannot check this command for " + prodName + ", the production hosts: %s."

func prodBlock(reason string) string { return fmt.Sprintf(prodMsg, reason) }

// checkSSH checks `ssh ARGS`: on production, its remote command must be read-only. On another host, the remote
// command gets the local checks, so a hop such as `ssh other ssh stef-vitry rm x` is blocked too.
func (c checker) checkSSH(args []string, depth int) string {
	host, command, denied := "", []string(nil), ""
	i := 0
	for i < len(args) {
		a := args[i]
		i++
		switch {
		case a == "--":
			if host == "" && i < len(args) {
				host = args[i]
				i++
			}
			command = args[i:]
			i = len(args)
		case strings.HasPrefix(a, "-") && len(a) > 1:
			for k, r := range a[1:] {
				if r == 'G' || r == 'V' {
					return "" // prints the config or the version, and connects to nothing
				}
				if strings.ContainsRune(sshDenied, r) && denied == "" {
					denied = fmt.Sprintf("`ssh -%c` forwards, runs or reads what the hook cannot check", r)
				}
				if !strings.ContainsRune(sshValues, r) {
					continue
				}
				value := a[k+2:]
				if value == "" && i < len(args) {
					value = args[i]
					i++
				}
				key, _, _ := strings.Cut(strings.ReplaceAll(value, "=", " "), " ")
				if r == 'o' && !sshSafeKeys[strings.ToLower(key)] && denied == "" {
					denied = fmt.Sprintf("`ssh -o %s` can run or forward what the hook cannot check", key)
				}
				break
			}
		case host == "":
			host = a // ssh reads options after the host too, up to the first word of the command
		default:
			command = args[i-1:]
			i = len(args)
		}
	}
	switch {
	case strings.Contains(host, dynamic):
		return fmt.Sprintf(prodFixMsg, "the host of this ssh is known only at run time. Write the host literally")
	case !prodDest.MatchString(host):
		if len(command) == 0 {
			return ""
		}
		c.remote = true
		return c.nested(strings.Join(command, " "), depth, true)
	case denied != "":
		return prodBlock(denied)
	case len(command) == 0:
		return prodBlock("ssh without a command opens a shell that the hook cannot check")
	}
	return checkProdScript(strings.Join(command, " ")) // ssh joins its words with spaces for the remote shell
}

// checkProdScript checks a script that runs on production: each command must be read-only, and no redirect may
// write to a file.
func checkProdScript(script string) string {
	if strings.Contains(script, dynamic) {
		return fmt.Sprintf(prodFixMsg, "a part of the remote command is expanded on this machine. Put the "+
			"remote command in single quotes")
	}
	file, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(script), "")
	if err != nil {
		return prodBlock(fmt.Sprintf("the hook cannot parse the remote command (%v)", err))
	}
	msg := ""
	syntax.Walk(file, func(node syntax.Node) bool {
		switch n := node.(type) {
		case *syntax.Redirect:
			if writesFile(n) {
				msg = prodBlock("the remote command writes to a file")
			}
		case *syntax.CoprocClause:
			msg = prodBlock("the remote command starts a coprocess")
		case *syntax.CallExpr:
			msg = checkProdCall(n)
		}
		return msg == ""
	})
	return msg
}

// writesFile reports whether redirect r writes to a file.
func writesFile(r *syntax.Redirect) bool {
	switch r.Op {
	case syntax.RdrOut, syntax.AppOut, syntax.RdrAll, syntax.AppAll, syntax.RdrClob, syntax.RdrInOut:
		return !notFiles[wordString(r.Word)]
	case syntax.DplOut:
		w := wordString(r.Word)
		return w != "-" && strings.Trim(w, "0123456789") != "" && !notFiles[w]
	}
	return false
}

// checkProdCall checks one simple command of a production script, after its wrappers.
func checkProdCall(call *syntax.CallExpr) string {
	args := make([]string, len(call.Args))
	for i, w := range call.Args {
		args[i] = wordString(w)
	}
	i := 0
	for i < len(args) {
		w, ok := wrappers[args[i]]
		if !ok {
			break
		}
		if !prodWrappers[args[i]] {
			return prodBlock(fmt.Sprintf("`%s` is not on its read-only list", args[i]))
		}
		next, script, lookup := skipWrapper(args[i], w, args, i+1)
		switch {
		case lookup:
			return ""
		case script != "":
			return prodBlock(fmt.Sprintf("`%s` runs a script that the hook cannot check", args[i]))
		case next >= len(args) && args[i] == "env":
			return ""
		case next >= len(args):
			return prodBlock(fmt.Sprintf("`%s` without a command opens a shell or reads its input", args[i]))
		}
		i = next
	}
	if i >= len(args) {
		return "" // an assignment alone
	}
	name, rest := args[i], args[i+1:]
	if !readOnlyCall(name, rest) {
		return prodBlock(fmt.Sprintf("`%s` is not on its read-only list with these arguments",
			strings.Join(args[i:], " ")))
	}
	return ""
}

// readOnlyCall reports whether command name with arguments args only reads. A path such as ./ls is not read-only.
func readOnlyCall(name string, args []string) bool {
	shortHas := func(letters string) bool {
		return slices.ContainsFunc(args, func(a string) bool {
			return len(a) > 1 && a[0] == '-' && a[1] != '-' && strings.ContainsAny(a[1:], letters)
		})
	}
	hasPrefix := func(prefixes []string) bool {
		return slices.ContainsFunc(args, func(a string) bool {
			return slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(a, p) })
		})
	}
	_, operands := splitOperands(args)
	sub, after := "", []string(nil)
	if len(operands) > 0 {
		sub = operands[0]
		after = args[slices.Index(args, sub)+1:]
	}
	switch name {
	case "systemctl":
		return sub == "" || systemctlRead[sub]
	case "docker":
		if sub == "compose" {
			_, ops := splitOperands(after)
			return len(ops) > 0 && composeRead[ops[0]]
		}
		return dockerRead[sub]
	case "git":
		k := 0
		for k < len(args) && strings.HasPrefix(args[k], "-") {
			if args[k] == "-c" || strings.HasPrefix(args[k], "--config-env") {
				return false // a config value can run a command
			}
			if gitValueOpts[args[k]] {
				k++
			}
			k++
		}
		return k < len(args) && gitRead[args[k]] && !hasPrefix([]string{"--output"})
	case "journalctl":
		return !hasPrefix(journalctlWrites)
	case "dmesg":
		return !hasPrefix(dmesgWrites) && !shortHas("cCDEn")
	case "find":
		return !hasPrefix(findWrites) && !slices.ContainsFunc(args, func(a string) bool {
			return strings.Contains(a, dynamic)
		})
	case "sort":
		return !shortHas("o") && !hasPrefix([]string{"--output"})
	case "uniq":
		return len(operands) <= 1 // the second operand is the output file
	case "date":
		return !shortHas("s") && !hasPrefix([]string{"--set"})
	case "hostname":
		return len(operands) == 0
	case "ss":
		return !shortHas("K") && !slices.Contains(args, "--kill")
	case "curl":
		return curlReadOnly(args, true)
	}
	return prodReadOnly[name]
}

// checkCopy blocks scp and rsync that write to production; a copy from it only reads.
func checkCopy(name string, args []string) string {
	_, operands := splitOperands(args)
	if len(operands) > 0 && prodRef.MatchString(operands[len(operands)-1]) {
		return prodBlock(fmt.Sprintf("`%s` copies to it", name))
	}
	if name == "rsync" && slices.Contains(args, "--remove-source-files") && slices.ContainsFunc(operands, prodRef.MatchString) {
		return prodBlock("`rsync --remove-source-files` deletes the files it copies")
	}
	return ""
}

// mentionsProd reports whether a word or an assignment of a command names production as a remote address.
func mentionsProd(args []string, assigns []*syntax.Assign) bool {
	if slices.ContainsFunc(args, prodRef.MatchString) {
		return true
	}
	return slices.ContainsFunc(assigns, func(a *syntax.Assign) bool {
		return a.Value != nil && prodRef.MatchString(wordString(a.Value))
	})
}

// curlValues are the short options of curl that take a value.
const curlValues = "AbcCdDeEFHKmoPQrtTuUwxXyYz"

// curlReadOnly reports whether curl with arguments args sends only GET or HEAD requests without a body. GET is
// read-only only by convention: an API with a GET that changes data passes. With remote, curl runs on production
// and may write no file.
func curlReadOnly(args []string, remote bool) bool {
	get, body := false, false
	check := func(opt rune, long, value string) bool {
		switch {
		case opt == 'X' || long == "--request":
			return strings.EqualFold(value, "GET") || strings.EqualFold(value, "HEAD")
		case opt == 'G' || long == "--get":
			get = true
		case opt == 'd' || opt == 'F' || strings.HasPrefix(long, "--data") || strings.HasPrefix(long, "--form") ||
			long == "--json":
			body = true
		case opt == 'T' || opt == 'K' || opt == 'Q' || opt == ':':
			return false
		case opt == 'O' || long == "--remote-name" || long == "--remote-name-all" || long == "--output-dir":
			return !remote
		case opt == 'o' || opt == 'D' || opt == 'c' || long == "--output" || long == "--dump-header" ||
			long == "--cookie-jar" || long == "--trace" || long == "--trace-ascii" || long == "--libcurl" ||
			long == "--etag-save" || long == "--stderr" || long == "--hsts" || long == "--alt-svc":
			return !remote || value == "-" || notFiles[value]
		}
		return true
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case strings.HasPrefix(a, "--"):
			value := ""
			switch {
			case curlLongValues[a] && i+1 < len(args):
				value = args[i+1]
				i++
			case !curlLongFlags[a]:
				return false
			}
			if !check(0, a, value) {
				return false
			}
		case strings.HasPrefix(a, "-") && len(a) > 1:
			for k, r := range a[1:] {
				value := ""
				takes := strings.ContainsRune(curlValues, r)
				if takes {
					value = a[k+2:]
					if value == "" && i+1 < len(args) {
						value = args[i+1]
						i++
					}
				}
				if !check(r, "", value) {
					return false
				}
				if takes {
					break
				}
			}
		}
	}
	return get || !body
}

// Long options of curl that the hook knows, without and with a value. curlReadOnly rejects all others, because
// some send data or another request (--next, --quote) and curl accepts an abbreviation such as --req.
var (
	curlLongFlags = map[string]bool{"--get": true, "--head": true, "--silent": true, "--show-error": true,
		"--fail": true, "--fail-with-body": true, "--location": true, "--insecure": true, "--verbose": true,
		"--include": true, "--compressed": true, "--remote-name": true, "--remote-name-all": true, "--http1.1": true,
		"--http2": true, "--globoff": true, "--no-buffer": true, "--fail-early": true, "--create-dirs": true,
		"--location-trusted": true, "--no-progress-meter": true, "--progress-bar": true, "--ipv4": true,
		"--ipv6": true, "--raw": true, "--path-as-is": true, "--no-keepalive": true, "--no-sessionid": true}
	curlLongValues = map[string]bool{"--max-time": true, "--connect-timeout": true, "--header": true,
		"--write-out": true, "--data-urlencode": true, "--url": true, "--output": true, "--request": true,
		"--user-agent": true, "--user": true, "--retry": true, "--retry-delay": true, "--cacert": true,
		"--cookie": true, "--max-filesize": true, "--url-query": true, "--oauth2-bearer": true, "--dump-header": true,
		"--output-dir": true}
)
