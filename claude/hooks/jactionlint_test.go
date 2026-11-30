package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	cleanWorkflow = "on: push\npermissions: {}\nconcurrency:\n  group: ci\n  cancel-in-progress: true\njobs:\n  a:\n" +
		"    runs-on: ubuntu-latest\n    timeout-minutes: 5\n    steps:\n      - run: echo hi\n"
	workflowPath    = ".github/workflows/w.yml"
	injectionAction = "name: s\nruns:\n  using: composite\n  steps:\n" +
		"    - shell: bash\n      run: echo \"${{ github.event.head_commit.message }}\"\n"
)

var injectionWorkflow = strings.Replace(cleanWorkflow, "echo hi", `echo "${{ github.event.head_commit.message }}"`, 1)

type repo struct {
	t   *testing.T
	dir string // the clone
}

// newRepo returns a clone of a bare origin whose default branch holds one empty commit.
func newRepo(t *testing.T, defaultBranch string) *repo {
	t.Helper()
	if _, err := exec.LookPath("jactionlint"); err != nil {
		t.Skip("jactionlint is not installed")
	}
	root := t.TempDir()
	r := &repo{t: t, dir: filepath.Join(root, "clone")}
	r.sh(root, "git", "init", "-q", "--bare", "-b", defaultBranch, "origin")
	r.sh(root, "git", "clone", "-q", "origin", "clone")
	r.sh(r.dir, "git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "i")
	r.sh(r.dir, "git", "push", "-q", "-u", "origin", "HEAD:"+defaultBranch)
	return r
}

func (r *repo) sh(dir string, args ...string) {
	r.t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		r.t.Fatalf("%q: %v\n%s", args, err, out)
	}
}

func (r *repo) write(name, text string) {
	r.t.Helper()
	p := filepath.Join(r.dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *repo) commit() {
	r.t.Helper()
	r.sh(r.dir, "git", "add", "-A")
	r.sh(r.dir, "git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "c")
}

// want runs the hook and checks its exit code and that stderr holds each of hints.
func (r *repo) want(active bool, code int, hints ...string) {
	r.t.Helper()
	got, stderr := runHook(r.t, "jactionlint", map[string]any{"cwd": r.dir, "stop_hook_active": active})
	if got != code {
		r.t.Errorf("got exit %d, stderr %q; want exit %d", got, stderr, code)
	}
	for _, h := range hints {
		if !strings.Contains(stderr, h) {
			r.t.Errorf("stderr %q does not hold %q", stderr, h)
		}
	}
}

func (r *repo) wantBlock(rule string) { r.t.Helper(); r.want(false, 2, rule) }
func (r *repo) wantAllow()            { r.t.Helper(); r.want(false, 0) }

func TestJactionlintBlocksUntrackedWorkflowWithFinding(t *testing.T) {
	r := newRepo(t, "main")
	r.write(workflowPath, injectionWorkflow)
	r.wantBlock("template-injection")
}

func TestJactionlintBlocksUnpushedCommitWithFinding(t *testing.T) {
	r := newRepo(t, "main")
	r.write(workflowPath, injectionWorkflow)
	r.commit()
	r.wantBlock("template-injection")
}

func TestJactionlintBlocksYamlWorkflow(t *testing.T) {
	r := newRepo(t, "main")
	r.write(".github/workflows/w.yaml", injectionWorkflow)
	r.wantBlock("template-injection")
}

func TestJactionlintBlocksCompositeActionInASubdirectory(t *testing.T) {
	r := newRepo(t, "main")
	r.write("ci/setup/action.yml", injectionAction)
	r.wantBlock("template-injection")
}

func TestJactionlintBlocksCompositeActionYaml(t *testing.T) {
	r := newRepo(t, "main")
	r.write("ci/setup/action.yaml", injectionAction)
	r.wantBlock("template-injection")
}

func TestJactionlintBlocksDependabotFile(t *testing.T) {
	r := newRepo(t, "main")
	r.write(".github/dependabot.yml", "version: 2\nupdates: banana\n")
	r.wantBlock("dependabot")
}

func TestJactionlintBlocksWorkflowWhoseNameGitQuotes(t *testing.T) {
	r := newRepo(t, "main")
	r.write(`.github/workflows/a"b.yml`, injectionWorkflow)
	r.commit()
	r.wantBlock("template-injection")
}

func TestJactionlintBlocksWorkPushedToAFeatureBranch(t *testing.T) {
	r := newRepo(t, "main")
	r.sh(r.dir, "git", "switch", "-q", "-c", "feature")
	r.write(workflowPath, injectionWorkflow)
	r.commit()
	r.sh(r.dir, "git", "push", "-q", "-u", "origin", "feature")
	r.wantBlock("template-injection")
}

func TestJactionlintAllowsSecondStopInARow(t *testing.T) {
	r := newRepo(t, "main")
	r.write(workflowPath, injectionWorkflow)
	r.want(true, 0)
}

func TestJactionlintAllowsCleanWorkflow(t *testing.T) {
	r := newRepo(t, "main")
	r.write(workflowPath, cleanWorkflow)
	r.wantAllow()
}

func TestJactionlintAllowsChangeOutsideLintedFiles(t *testing.T) {
	r := newRepo(t, "main")
	r.write("README.md", injectionWorkflow)
	r.write(".github/workflows/sub/w.yml", injectionWorkflow)
	r.write("vendor/x/action.yml", injectionAction)
	r.write("dist/action.yml", injectionAction)
	r.wantAllow()
}

func TestJactionlintAllowsDeletedWorkflow(t *testing.T) {
	r := newRepo(t, "main")
	r.write(workflowPath, cleanWorkflow)
	r.commit()
	r.sh(r.dir, "git", "push", "-q", "origin", "HEAD:main")
	r.sh(r.dir, "git", "rm", "-q", workflowPath)
	r.wantAllow()
}

func TestJactionlintAllowsFindingOnUnchangedLine(t *testing.T) {
	r := newRepo(t, "main")
	r.write(workflowPath, injectionWorkflow)
	r.commit()
	r.sh(r.dir, "git", "push", "-q", "origin", "HEAD:main")
	r.write(workflowPath, injectionWorkflow+"      - run: echo bye\n")
	r.wantAllow()
}

func TestJactionlintAllowsWorkMergedIntoTheDefaultBranch(t *testing.T) {
	r := newRepo(t, "main")
	r.write(workflowPath, injectionWorkflow)
	r.commit()
	r.sh(r.dir, "git", "push", "-q", "-u", "origin", "HEAD:main")
	r.wantAllow()
}

func TestJactionlintReportsFailureWithoutBlocking(t *testing.T) {
	r := newRepo(t, "main")
	r.write(".github/jactionlint.yaml", "profile: nope\n")
	r.write(workflowPath, injectionWorkflow)
	r.want(false, 1, "jactionlint failed")
}

func TestJactionlintReportsMissingLinterWithoutBlocking(t *testing.T) {
	r := newRepo(t, "main")
	r.write(workflowPath, injectionWorkflow)
	pathWithGit(t)
	r.want(false, 1, "not on the PATH", workflowPath)
}

// pathWithGit sets PATH to a new directory that holds only git, and returns the directory.
func pathWithGit(t *testing.T) string {
	t.Helper()
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.Symlink(gitPath, filepath.Join(bin, "git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	return bin
}

func TestJactionlintReportsMissingDefaultBranchWithoutBlocking(t *testing.T) {
	r := newRepo(t, "trunk")
	r.write(workflowPath, injectionWorkflow)
	r.want(false, 1, "set-head")
}

func TestJactionlintBlocksUncommittedChangeWithoutRemote(t *testing.T) {
	r := newRepo(t, "main")
	r.sh(r.dir, "git", "remote", "remove", "origin")
	r.write(workflowPath, injectionWorkflow)
	r.wantBlock("template-injection")
}

func TestJactionlintBlocksWithARemoteNotNamedOrigin(t *testing.T) {
	r := newRepo(t, "main")
	r.sh(r.dir, "git", "remote", "rename", "origin", "github")
	r.write(workflowPath, injectionWorkflow)
	r.commit()
	r.wantBlock("template-injection")
}

func TestJactionlintBlocksOnAnOrphanBranch(t *testing.T) {
	r := newRepo(t, "main")
	r.sh(r.dir, "git", "switch", "-q", "--orphan", "orphan")
	r.write(workflowPath, injectionWorkflow)
	r.sh(r.dir, "git", "add", workflowPath)
	r.want(false, 2, "template-injection", "in these files")
}

func TestJactionlintBlocksActionsLockFile(t *testing.T) {
	r := newRepo(t, "main")
	r.write(".github/workflows/actions.lock", "x: [\n")
	r.wantBlock("actions-lock")
}

func TestJactionlintReportsShimFailureWithoutBlocking(t *testing.T) {
	r := newRepo(t, "main")
	r.write(workflowPath, injectionWorkflow)
	bin := pathWithGit(t)
	shim := "#!/bin/sh\necho 'mise ERROR Failed to install jactionlint@9.9.9' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "jactionlint"), []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	r.want(false, 1, "jactionlint failed", "mise ERROR")
}

func TestJactionlintAllowsOutsideARepository(t *testing.T) {
	if code, stderr := runHook(t, "jactionlint", map[string]any{"cwd": t.TempDir()}); code != 0 {
		t.Errorf("got exit %d, stderr %q; want exit 0", code, stderr)
	}
}
