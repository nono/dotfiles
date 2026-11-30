package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const emptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904" // the tree of a commit with no file

// Directories where jactionlint 2.6.0 does not look for composite actions, from its help and a run on a repository.
var skippedDirs = []string{".git", "node_modules", "vendor", "testdata", "dist", "target", "venv", ".venv"}

// finding is one finding of `jactionlint --format json`.
type finding struct {
	Filepath string `json:"filepath"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Message  string `json:"message"`
	ID       string `json:"id"`
}

// runJactionlint reads a Stop event, runs jactionlint on the GitHub workflows, composite actions, Dependabot files
// and Actions lock file that changed since the merge base with the default branch of the remote, pushed or not, and
// returns 2 with the findings on the changed lines on stderr. In a repository with no remote, it lints the
// uncommitted changes. It returns 1, which does not block, with the reason on stderr when jactionlint is missing or
// fails, or when the remote has no known default branch and a file changed since the upstream or HEAD.
//
// On a second stop in a row (stop_hook_active) it lets Claude stop, so a finding that stays for a reason blocks
// once per turn.
func runJactionlint(stdin io.Reader, stderr io.Writer) int {
	var event struct {
		Cwd            string `json:"cwd"`
		StopHookActive bool   `json:"stop_hook_active"`
	}
	if err := json.NewDecoder(stdin).Decode(&event); err != nil || event.StopHookActive {
		return 0
	}
	top, ok := git(event.Cwd, "rev-parse", "--show-toplevel")
	if !ok {
		return 0
	}
	remotes, _ := git(top, "remote")
	base := defaultBranch(top)
	switch {
	case base == "" && remotes != "":
		from := "HEAD"
		if _, ok := git(top, "rev-parse", "--verify", "--quiet", "@{upstream}"); ok {
			from = "@{upstream}"
		}
		if files, _ := changedFiles(top, from); len(files) > 0 {
			fmt.Fprintf(stderr, "jactionlint hook: the default branch of the remote of %s is not known, so these "+
				"changed files were not linted: %s. Set it with `git remote set-head origin --auto`.\n", top,
				strings.Join(files, ", "))
			return 1
		}
		return 0
	case base == "":
		base = "HEAD" // no remote: the uncommitted changes
	}
	files, since := changedFiles(top, base)
	if len(files) == 0 {
		return 0
	}
	if _, err := exec.LookPath("jactionlint"); err != nil {
		fmt.Fprintf(stderr, "jactionlint hook: jactionlint is not on the PATH, so these changed files were not "+
			"linted: %s\n", strings.Join(files, ", "))
		return 1
	}
	args := []string{"--strict-exit", "--format", "json", "--no-color"}
	if since != "" {
		args = append(args, "--changed-since="+since)
	}
	cmd := exec.Command("jactionlint", append(append(args, "--"), files...)...)
	cmd.Dir = top
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var findings []finding
	jsonErr := json.Unmarshal(out.Bytes(), &findings)
	switch {
	case err == nil && len(findings) == 0:
		return 0
	case jsonErr != nil || len(findings) == 0: // not a report of jactionlint, such as an error of a mise shim
		fmt.Fprintf(stderr, "jactionlint hook: jactionlint failed (%v), so the changed workflows were not linted:\n%s\n",
			err, strings.TrimSpace(out.String()+"\n"+errOut.String()))
		return 1
	}
	where := "since " + since
	if since == "" {
		where = "in these files"
	}
	fmt.Fprintf(stderr, "jactionlint reports these findings on the lines changed %s. Fix each one, or keep it with a "+
		"`# jactionlint ignore=<rule>` comment and give the reason in the PR body.\n", where)
	for _, f := range findings {
		fmt.Fprintf(stderr, "%s:%d:%d: %s [%s]\n", f.Filepath, f.Line, f.Column, f.Message, f.ID)
	}
	return 2
}

// git returns the trimmed stdout of git run in dir, and false when git fails.
func git(dir string, args ...string) (string, bool) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err == nil
}

// defaultBranch returns the remote-tracking branch of the default branch of origin, else of the remote of the
// upstream, or "" when it is not known.
func defaultBranch(top string) string {
	remotes := []string{"origin"}
	if upstream, ok := git(top, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}"); ok {
		if remote, _, found := strings.Cut(upstream, "/"); found && remote != "origin" {
			remotes = append(remotes, remote)
		}
	}
	for _, remote := range remotes {
		for _, branch := range []string{"HEAD", "main", "master"} {
			if _, ok := git(top, "rev-parse", "--verify", "--quiet", remote+"/"+branch); ok {
				return remote + "/" + branch
			}
		}
	}
	return ""
}

// changedFiles returns the existing lintable files that changed since the merge base of rev and HEAD, untracked
// files included, and the revision to give to --changed-since. When rev and HEAD have no merge base, as on an orphan
// branch, it returns every lintable file and no revision.
func changedFiles(top, rev string) ([]string, string) {
	from, since := emptyTree, ""
	if mergeBase, ok := git(top, "merge-base", rev, "HEAD"); ok {
		from, since = mergeBase, rev
	}
	diff, _ := git(top, "diff", "-z", "--name-only", "--no-renames", from)
	untracked, _ := git(top, "ls-files", "-z", "--others", "--exclude-standard")
	var files []string
	for name := range strings.SplitSeq(diff+"\x00"+untracked, "\x00") {
		if !lintable(name) || slices.Contains(files, name) {
			continue
		}
		if info, err := os.Stat(filepath.Join(top, name)); err == nil && info.Mode().IsRegular() {
			files = append(files, name)
		}
	}
	slices.Sort(files)
	return files, since
}

// lintable reports whether name, relative to the top of the repository, is a workflow, composite action, Dependabot
// file or Actions lock file that jactionlint checks.
func lintable(name string) bool {
	switch name {
	case ".github/dependabot.yml", ".github/dependabot.yaml", ".github/workflows/actions.lock":
		return true
	}
	if base := path.Base(name); base == "action.yml" || base == "action.yaml" {
		return !slices.ContainsFunc(strings.Split(path.Dir(name), "/"), func(dir string) bool {
			return slices.Contains(skippedDirs, dir)
		})
	}
	ext := path.Ext(name)
	return path.Dir(name) == ".github/workflows" && (ext == ".yml" || ext == ".yaml")
}
