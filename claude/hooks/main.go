// Command claude-hooks runs the Claude Code hooks of the user.
//
//	claude-hooks bash         PreToolUse hook of the Bash tool: blocks commands that must not run
//	claude-hooks jactionlint  Stop hook: lints the changed GitHub workflows
//
// Each reads the hook event as JSON on stdin. Exit 2 blocks, and stderr tells Claude why.
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stderr))
}

func run(args []string, stdin io.Reader, stderr io.Writer) int {
	if len(args) == 1 {
		switch args[0] {
		case "bash":
			return runBash(stdin, stderr)
		case "jactionlint":
			return runJactionlint(stdin, stderr)
		}
	}
	fmt.Fprintln(stderr, "usage: claude-hooks bash|jactionlint")
	return 1
}
