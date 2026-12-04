package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBashHookDeniesACommitOrAPushJoinedToAnythingElse(t *testing.T) {
	allowed := []string{
		`git commit -m "Add the parser"`,
		`git push origin main`,
		`git push`,
		`git -c user.name='David Foote' -c user.email='david@example.com' commit -m "Add the parser"`,
		`git -C /tmp/project commit -m "Add the parser"`,
		`git -C /tmp/project push origin main`,
		`cd /tmp/project && git commit -m "Add the parser"`,
		`cd "/tmp/a project" && git push origin main`,
		`git commit -m "Run go test ./... && git commit; never | tail"`,
		`git commit -m 'go test ./... | tail && git commit'`,
		"git commit -m \"$(cat <<'EOF'\nAdd the parser\n\nIt reads && and || in a message.\nEOF\n)\"",
		"git commit -F - <<'EOF'\nAdd the parser; go test && git push\nEOF",
		`GIT_EDITOR=true git commit --amend`,
		`git commit -m "Add the parser" > /tmp/commit.log 2>&1`,
		`git commit -m x # a comment && not a command`,
		"\ngit commit -m x\n",
		`git status && git log --oneline | head`,
		`echo "git commit && git push"`,
		`grep -n "git push" README.md | head`,
		`git commit-tree HEAD^{tree} -m x && echo done`,
		`git stash push && git stash pop`,
		`go test ./... | tail`,
		`git commit -m "unbalanced`, // fails to parse, so it goes through
	}
	denied := []string{
		`go test ./... | tail && git commit -m x`,
		`go test ./... && git commit -m x`,
		`go test ./... ; git commit -m x`,
		`go test ./... || git commit -m x`,
		`git commit -m x && git push`,
		`git commit -m x; git push origin main`,
		`git add -A && git commit -m x`,
		`git commit -m x | tail`,
		`git push origin main 2>&1 | tail -3`,
		"go test ./...\ngit commit -m x",
		`(git commit -m x)`,
		`{ git commit -m x; }`,
		`(go test ./... && git commit -m x)`,
		`echo "$(git commit -m x)"`,
		`git commit -m "$(go test ./...)"`,
		`git commit -m x &`,
		`! git commit -m x`,
		`if go test ./...; then git commit -m x; fi`,
		`cd /tmp/project; git commit -m x`,
		`cd /tmp/project || git commit -m x`,
		`cd /tmp/project && go test ./... && git commit -m x`,
		`cd "$(mktemp -d)" && git commit -m x`,
		`env GIT_EDITOR=true git commit -m x && echo ok`,
		`command git push && echo ok`,
		`/usr/bin/git push | cat`,
		`git -c user.name=a commit -m x && git -c user.name=a push`,
		`go test ./... > /tmp/log && git -C /tmp/project commit -m x`,
		`git commit -m x > >(tee /tmp/log)`,
		`git commit -F "$(git rev-parse --git-dir)/MSG"`,
	}
	for _, c := range allowed {
		if r := notAlone(c); r != "" {
			t.Errorf("denied %q", c)
		}
	}
	for _, c := range denied {
		if r := notAlone(c); r == "" {
			t.Errorf("allowed %q", c)
		}
	}
	// Through the command, with Claude Code's input.
	stdin := func(c string) string {
		b, _ := jsonString(c)
		return `{"tool_name": "Bash", "tool_input": {"command": ` + b + `}}`
	}
	if r := denial(t, stdin(`go test ./... | tail && git commit -m x`)); !strings.Contains(r, "commits on the pipeline's last status") {
		t.Errorf("the denial reads %q", r)
	}
	if r := denial(t, stdin(`git commit -m "a && b"`)); r != "" {
		t.Errorf("a quoted && was denied: %q", r)
	}
	if r := denial(t, `{"tool_input": {"command": 7}}`); r != "" {
		t.Errorf("input it cannot read was denied: %q", r)
	}
}

func jsonString(s string) (string, error) {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String(), nil
}

// testRepo makes a git repository with tests configured whose short suite passes
// while the file "ok" exists and whose whole suite passes while "full-ok" does as
// well, and returns it with its git directory.
func testRepo(t *testing.T) (string, string) {
	t.Helper()
	needGit(t)
	// A failing run of the whole suite keeps its log in a temporary directory.
	t.Setenv("TMPDIR", t.TempDir())
	root := t.TempDir()
	write(t, root, "rationale.json", `{"tests": {"short": "test -f ok", "full": "test -f ok && test -f full-ok"}}`)
	write(t, root, "ok", "")
	gitT(t, root, "init", "-q", "-b", "main")
	gitT(t, root, "add", "-A")
	gitT(t, root, "commit", "-q", "--no-verify", "-m", "first")
	return root, filepath.Join(root, ".git")
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func TestTestRecordsTheStagedTreeOnlyWhenItPasses(t *testing.T) {
	root, gitDir := testRepo(t)
	tree := gitT(t, root, "write-tree")
	short := filepath.Join(gitDir, "suite-passed-short", tree)
	full := filepath.Join(gitDir, "suite-passed", tree)

	code, out, errOut := runIn(t, root, "", "test")
	if code != 0 || !strings.Contains(out, "tree "+tree+" passed the short suite") || !exists(short) || exists(full) {
		t.Fatalf("the short suite gave %d: %s%s", code, out, errOut)
	}
	if code, out, errOut := runIn(t, root, "", "test", "--full"); code != 1 || exists(full) {
		t.Errorf("the failing whole suite gave %d: %s%s", code, out, errOut)
	}
	write(t, root, "full-ok", "")
	if code, _, errOut := runIn(t, root, "", "test", "--full"); code != 2 || !strings.Contains(errOut, "untracked") {
		t.Errorf("with an untracked file, the test gave %d: %s", code, errOut)
	}
	gitT(t, root, "add", "full-ok")
	tree = gitT(t, root, "write-tree")
	code, out, errOut = runIn(t, root, "", "test", "--full")
	if code != 0 || !exists(filepath.Join(gitDir, "suite-passed", tree)) || !exists(filepath.Join(gitDir, "suite-passed-short", tree)) {
		t.Errorf("the whole suite gave %d: %s%s", code, out, errOut)
	}
	write(t, root, "ok", "changed")
	if code, _, errOut := runIn(t, root, "", "test"); code != 2 || !strings.Contains(errOut, "differs from what is staged") {
		t.Errorf("with an unstaged change, the test gave %d: %s", code, errOut)
	}
	gitT(t, root, "add", "ok")
	write(t, root, "rationale.json", `{"tests": {"full": "test -f ok && echo changed > ok"}}`)
	gitT(t, root, "add", "rationale.json")
	tree = gitT(t, root, "write-tree")
	if code, _, errOut := runIn(t, root, "", "test"); code != 1 || !strings.Contains(errOut, "changed while the tests ran") || exists(filepath.Join(gitDir, "suite-passed", tree)) {
		t.Errorf("when the tests change a file, the test gave %d: %s", code, errOut)
	}
	write(t, root, "rationale.json", `{}`)
	if code, _, errOut := runIn(t, root, "", "test"); code != 2 || !strings.Contains(errOut, "names no tests") {
		t.Errorf("with no tests configured, the test gave %d: %s", code, errOut)
	}
}

func TestGitPreCommitRefusesATreeTheTestsHaveNotPassed(t *testing.T) {
	root, _ := testRepo(t)
	write(t, root, "a.txt", "a")
	gitT(t, root, "add", "a.txt")
	code, _, errOut := runIn(t, root, "", "hook", "git-pre-commit")
	if code != 1 || !strings.Contains(errOut, "the tests have not passed") || !strings.Contains(errOut, `rationale test as a command of its own, which runs "test -f ok"`) || !strings.Contains(errOut, "--no-verify") {
		t.Errorf("with no record, the hook gave %d: %s", code, errOut)
	}
	if code, out, errOut := runIn(t, root, "", "test"); code != 0 {
		t.Fatalf("the test gave %d: %s%s", code, out, errOut)
	}
	if code, _, errOut := runIn(t, root, "", "hook", "git-pre-commit"); code != 0 {
		t.Errorf("after the test passed, the hook gave %d: %s", code, errOut)
	}
	write(t, root, "a.txt", "b")
	gitT(t, root, "add", "a.txt")
	if code, _, _ := runIn(t, root, "", "hook", "git-pre-commit"); code != 1 {
		t.Errorf("after an edit, the hook gave %d", code)
	}
	// A pass of the whole suite is also a pass of the short one.
	gitDir := filepath.Join(root, ".git")
	write(t, filepath.Join(gitDir, "suite-passed"), gitT(t, root, "write-tree"), "")
	if code, _, errOut := runIn(t, root, "", "hook", "git-pre-commit"); code != 0 {
		t.Errorf("with a record of the whole suite, the hook gave %d: %s", code, errOut)
	}
	write(t, root, "rationale.json", `{}`)
	gitT(t, root, "add", "rationale.json")
	if code, _, errOut := runIn(t, root, "", "hook", "git-pre-commit"); code != 0 {
		t.Errorf("with no tests configured, the hook gave %d: %s", code, errOut)
	}
	write(t, root, "rationale.json", `{"tests": {}}`)
	if code, _, errOut := runIn(t, root, "", "hook", "git-pre-commit"); code != 1 || !strings.Contains(errOut, "full command") {
		t.Errorf("with a configuration it cannot read, the hook gave %d: %s", code, errOut)
	}
}

func TestGitPrePushRunsTheWholeSuiteOnACommitWithNoRecord(t *testing.T) {
	root, gitDir := testRepo(t)
	head := gitT(t, root, "rev-parse", "HEAD")
	tree := gitT(t, root, "rev-parse", "HEAD^{tree}")
	push := "refs/heads/main " + head + " refs/heads/main 0000000000000000000000000000000000000000\n"

	// The whole suite fails on HEAD, which has no full-ok.
	code, _, errOut := runIn(t, root, push, "hook", "git-pre-push", "origin", "url")
	if code != 1 || !strings.Contains(errOut, "the whole suite failed on "+head) || exists(filepath.Join(gitDir, "suite-passed", tree)) {
		t.Errorf("a failing suite gave %d: %s", code, errOut)
	}
	if out, _ := exec.Command("git", "-C", root, "worktree", "list").Output(); strings.Count(string(out), "\n") != 1 {
		t.Errorf("the hook left a worktree:\n%s", out)
	}
	// A record of the short suite alone is not enough.
	write(t, filepath.Join(gitDir, "suite-passed-short"), tree, "")
	if code, _, _ := runIn(t, root, push, "hook", "git-pre-push", "origin", "url"); code != 1 {
		t.Errorf("with only the short record, the hook gave %d", code)
	}
	write(t, root, "full-ok", "")
	gitT(t, root, "add", "full-ok")
	gitT(t, root, "commit", "-q", "--no-verify", "-m", "second")
	head = gitT(t, root, "rev-parse", "HEAD")
	tree = gitT(t, root, "rev-parse", "HEAD^{tree}")
	push = "refs/heads/main " + head + " refs/heads/main 0000000000000000000000000000000000000000\n"
	// An edit in the working tree does not reach the commit's own checkout.
	write(t, root, "ok", "edited")
	code, _, errOut = runIn(t, root, push, "hook", "git-pre-push", "origin", "url")
	if code != 0 || !strings.Contains(errOut, "the whole suite passed on "+head) || !exists(filepath.Join(gitDir, "suite-passed", tree)) {
		t.Errorf("a passing suite gave %d: %s", code, errOut)
	}
	if code, _, errOut := runIn(t, root, push, "hook", "git-pre-push", "origin", "url"); code != 0 || errOut != "" {
		t.Errorf("with the record, the hook gave %d: %s", code, errOut)
	}
	del := "(delete) 0000000000000000000000000000000000000000 refs/heads/old " + head + "\n"
	if code, _, errOut := runIn(t, root, del, "hook", "git-pre-push", "origin", "url"); code != 0 {
		t.Errorf("a deletion gave %d: %s", code, errOut)
	}
}
