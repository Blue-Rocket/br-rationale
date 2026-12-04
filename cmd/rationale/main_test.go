package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fixture copies br-rationale's testdata and writing.md into a temporary
// directory, and returns the copy of the named fixture project.
func fixture(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	err := filepath.Walk("../../testdata", func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel("../../testdata", p)
		dst := filepath.Join(dir, "testdata", rel)
		if info.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile("../../writing.md")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "writing.md"), guide, 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "testdata", name)
}

func appendTo(t *testing.T, path, text string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

// runIn runs the command in dir and returns its exit status and output.
func runIn(t *testing.T, dir, stdin string, args ...string) (int, string, string) {
	t.Helper()
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestCheckExitsOneOnAProblemAndNamesItsLine(t *testing.T) {
	root := fixture(t, "lendinglike")
	code, out, errOut := runIn(t, root, "", "check")
	if code != 0 || !strings.Contains(out, "rationale check: no problems in writing, citations, decisions, rules, explanations, open, sync") {
		t.Fatalf("the fixture gave %d:\n%s%s", code, out, errOut)
	}
	appendTo(t, filepath.Join(root, "README.md"), "\nIt is robust, as L-404 says.\n")
	// From a directory below the root, which the command finds by walking up.
	code, out, _ = runIn(t, filepath.Join(root, "docs"), "", "check")
	for _, want := range []string{"== writing: 1 problem\n", `README.md:8: "robust" (W-23)`, "README.md:8: cites L-404, which has no file in docs/decisions/ (W-09)", "rationale check: 2 problems (writing 1, citations 1)"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if code, out, _ := runIn(t, root, "", "check", "decisions"); code != 0 || !strings.Contains(out, "no problems in decisions\n") {
		t.Errorf("check decisions gave %d: %s", code, out)
	}
	if code, _, errOut := runIn(t, root, "", "check", "spelling"); code != 2 || !strings.Contains(errOut, "no check is named") {
		t.Errorf("an unknown check gave %d: %s", code, errOut)
	}
}

func TestCheckFailsWithNoConfiguration(t *testing.T) {
	code, _, errOut := runIn(t, t.TempDir(), "", "check")
	if code != 2 || !strings.Contains(errOut, "found no rationale.json") {
		t.Errorf("got %d: %s", code, errOut)
	}
}

func TestReviewChecksANamedDocument(t *testing.T) {
	root := fixture(t, "lendinglike")
	appendTo(t, filepath.Join(root, "docs/open.md"), "\nThis is robust.\n")
	code, out, _ := runIn(t, filepath.Join(root, "docs"), "", "review", "open.md", "../README.md")
	if code != 1 || !strings.Contains(out, `docs/open.md:9: "robust" (W-23)`) || !strings.Contains(out, "1 problem in 2 documents") {
		t.Errorf("got %d:\n%s", code, out)
	}
	if code, _, errOut := runIn(t, root, "", "review", "../outside.md"); code != 2 || !strings.Contains(errOut, "not inside the project") {
		t.Errorf("a document outside the project gave %d: %s", code, errOut)
	}
}

func TestVerifyFindingsKeepsOnlyQuotesThatExist(t *testing.T) {
	root := fixture(t, "lendinglike")
	findings := filepath.Join(t.TempDir(), "findings.json")
	data := `[{"file": "docs/open.md", "quote": "leaves undecided whether that holds", "rule": "W-03", "problem": "p"},
	          {"file": "docs/open.md", "quote": "text that is not there", "rule": "W-03", "problem": "p"}]`
	if err := os.WriteFile(findings, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := runIn(t, root, "", "verify-findings", findings)
	if code != 1 || !strings.Contains(out, `dropped: docs/open.md does not contain "text that is not there"`) || !strings.Contains(out, "kept 1 of 2 findings") {
		t.Errorf("got %d:\n%s", code, out)
	}
	verified, err := os.ReadFile(findings + ".verified")
	if err != nil {
		t.Fatal(err)
	}
	var kept []struct {
		Quote string
		Line  int
	}
	if err := json.Unmarshal(verified, &kept); err != nil || len(kept) != 1 || kept[0].Line != 6 {
		t.Errorf("verified %s: %v", verified, err)
	}
}

func gitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func needGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
}

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestHookDeniesAPushOfUncheckedDecisions(t *testing.T) {
	needGit(t)
	root := t.TempDir()
	write(t, root, "rationale.json", `{"decisions": {"prefix": "D-", "dir": "docs/decisions"}}`)
	write(t, root, "docs/decisions/D-001-a.md", "# D-001 — A\n")
	gitT(t, root, "init", "-q", "-b", "main")
	gitT(t, root, "add", "-A")
	gitT(t, root, "commit", "-q", "-m", "first")
	gitT(t, root, "update-ref", "refs/remotes/origin/main", "HEAD")
	t.Setenv("CLAUDE_PROJECT_DIR", root)
	push := `{"tool_name": "Bash", "tool_input": {"command": "git push origin main"}}`

	hook := func(stdin string) string {
		t.Helper()
		code, out, errOut := runIn(t, t.TempDir(), stdin, "hook", "bash")
		if code != 0 || errOut != "" {
			t.Fatalf("the hook exited %d: %s", code, errOut)
		}
		return out
	}
	if out := hook(push); out != "" {
		t.Errorf("with no change, the hook wrote %s", out)
	}
	write(t, root, "docs/decisions/areas.md", "| a | b |\n")
	gitT(t, root, "add", "-A")
	gitT(t, root, "commit", "-q", "-m", "areas")
	if out := hook(push); out != "" {
		t.Errorf("for a change to the areas file, the hook wrote %s", out)
	}
	write(t, root, "docs/decisions/D-001-a.md", "# D-001 — A, changed\n")
	gitT(t, root, "commit", "-q", "-am", "change")
	out := hook(push)
	var got struct {
		HookSpecificOutput struct {
			HookEventName, PermissionDecision, PermissionDecisionReason string
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("the hook wrote %q: %v", out, err)
	}
	h := got.HookSpecificOutput
	if h.HookEventName != "PreToolUse" || h.PermissionDecision != "deny" || !strings.Contains(h.PermissionDecisionReason, "docs/decisions/D-001-a.md") {
		t.Errorf("the hook wrote %s", out)
	}
	if out := hook(`{"tool_input": {"command": "git status"}}`); out != "" {
		t.Errorf("for another command, the hook wrote %s", out)
	}
	if out := hook("not JSON"); out != "" {
		t.Errorf("for input it cannot read, the hook wrote %s", out)
	}
	marker := filepath.Join(root, ".git", "decision-consistency", gitT(t, root, "rev-parse", "HEAD"))
	write(t, filepath.Dir(marker), filepath.Base(marker), "")
	if out := hook(push); out != "" {
		t.Errorf("once the check had run, the hook wrote %s", out)
	}
}

// denial runs the hook with stdin, and returns the reason it gave for denying the
// call, or "" when it let the call through.
func denial(t *testing.T, stdin string) string {
	t.Helper()
	code, out, errOut := runIn(t, t.TempDir(), stdin, "hook", "bash")
	if code != 0 || errOut != "" {
		t.Fatalf("the hook exited %d: %s", code, errOut)
	}
	if out == "" {
		return ""
	}
	var got struct {
		HookSpecificOutput struct {
			HookEventName, PermissionDecision, PermissionDecisionReason string
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("the hook wrote %q: %v", out, err)
	}
	h := got.HookSpecificOutput
	if h.HookEventName != "PreToolUse" || h.PermissionDecision != "deny" || h.PermissionDecisionReason == "" {
		t.Fatalf("the hook wrote %s", out)
	}
	return h.PermissionDecisionReason
}

func TestHookAsksForAValuesReviewOfEveryPush(t *testing.T) {
	needGit(t)
	root := t.TempDir()
	write(t, root, "rationale.json", `{"roles": {"values": "docs/values.md"}, "decisions": {"prefix": "D-", "dir": "docs/decisions"}}`)
	write(t, root, "docs/values.md", "# Values\n\nA session is never worse for having it installed.\n")
	write(t, root, "docs/decisions/D-001-a.md", "# D-001 — A\n")
	gitT(t, root, "init", "-q", "-b", "main")
	gitT(t, root, "add", "-A")
	gitT(t, root, "commit", "-q", "-m", "first")
	gitT(t, root, "update-ref", "refs/remotes/origin/main", "HEAD")
	t.Setenv("CLAUDE_PROJECT_DIR", root)
	push := `{"tool_name": "Bash", "tool_input": {"command": "git push origin main"}}`
	marker := func(review string) {
		t.Helper()
		write(t, filepath.Join(root, ".git", review), gitT(t, root, "rev-parse", "HEAD"), "")
	}

	if r := denial(t, push); r != "" {
		t.Errorf("with no commit to push, the hook denied: %s", r)
	}

	// A push that touches neither code nor decisions still needs the review.
	write(t, root, "README.md", "# A\n")
	gitT(t, root, "add", "-A")
	gitT(t, root, "commit", "-q", "-m", "readme")
	r := denial(t, push)
	if !strings.Contains(r, "values-review") || !strings.Contains(r, "docs/values.md") || strings.Contains(r, "decision-consistency") {
		t.Errorf("for a change to the README, the hook gave %q", r)
	}
	if r := denial(t, `{"tool_input": {"command": "git status"}}`); r != "" {
		t.Errorf("for another command, the hook denied: %s", r)
	}
	marker("values-review")
	if r := denial(t, push); r != "" {
		t.Errorf("once the review had run, the hook denied: %s", r)
	}

	// A push that changes a decision needs both, and names both in one denial.
	write(t, root, "docs/decisions/D-001-a.md", "# D-001 — A, changed\n")
	gitT(t, root, "commit", "-q", "-am", "change")
	r = denial(t, push)
	if !strings.Contains(r, "values-review") || !strings.Contains(r, "decision-consistency") || !strings.Contains(r, "docs/decisions/D-001-a.md") {
		t.Errorf("for a changed decision, the hook gave %q", r)
	}
	marker("decision-consistency")
	if r = denial(t, push); !strings.Contains(r, "values-review") || strings.Contains(r, "decision-consistency") {
		t.Errorf("once decision-consistency had run, the hook gave %q", r)
	}
	marker("values-review")
	if r := denial(t, push); r != "" {
		t.Errorf("once both had run, the hook denied: %s", r)
	}

	// A values file that rationale.json names and the project does not hold asks for
	// nothing, as anything else the hook cannot work out does.
	gitT(t, root, "rm", "-q", "docs/values.md")
	gitT(t, root, "commit", "-q", "-m", "no values")
	marker("decision-consistency")
	if r := denial(t, push); r != "" {
		t.Errorf("with the values file missing, the hook denied: %s", r)
	}

	// With no upstream and no origin/main, it lets the push through.
	gitT(t, root, "update-ref", "-d", "refs/remotes/origin/main")
	write(t, root, "docs/values.md", "# Values\n\nA session is never worse.\n")
	gitT(t, root, "add", "-A")
	gitT(t, root, "commit", "-q", "-m", "values again")
	if r := denial(t, push); r != "" {
		t.Errorf("with nothing to compare with, the hook denied: %s", r)
	}
}

func TestRecordSyncRecordsTheSubtreesCommit(t *testing.T) {
	needGit(t)
	root := t.TempDir()
	write(t, root, "rationale.json", `{"guide": "rationale/writing.md", "documents": ["*.md"], "subtree": {"dir": "rationale", "record": "rationale.sync"}}`)
	write(t, root, "rationale/writing.md", "# Writing\n")
	gitT(t, root, "init", "-q", "-b", "main")
	gitT(t, root, "add", "-A")
	gitT(t, root, "commit", "-q", "-m", "first")
	// The commit git subtree add --squash names: one whose tree is the subtree's.
	upstream := gitT(t, root, "commit-tree", "-m", "br-rationale", gitT(t, root, "rev-parse", "HEAD:rationale"))
	gitT(t, root, "commit", "-q", "--allow-empty", "-m", "Squashed 'rationale/' content\n\ngit-subtree-dir: rationale\ngit-subtree-split: "+upstream)

	code, out, errOut := runIn(t, root, "", "record-sync")
	if code != 0 || !strings.Contains(out, "recorded br-rationale "+upstream) {
		t.Fatalf("record-sync gave %d: %s%s", code, out, errOut)
	}
	if code, out, _ := runIn(t, root, "", "check", "sync"); code != 0 {
		t.Errorf("the sync check after record-sync gave %d: %s", code, out)
	}
	appendTo(t, filepath.Join(root, "rationale/writing.md"), "edited\n")
	if code, _, errOut := runIn(t, root, "", "record-sync"); code != 1 || !strings.Contains(errOut, "not committed") {
		t.Errorf("with an edit not committed, record-sync gave %d: %s", code, errOut)
	}
	if code, out, _ := runIn(t, root, "", "check", "sync"); code != 1 || !strings.Contains(out, "it was edited here") {
		t.Errorf("the sync check after an edit gave %d: %s", code, out)
	}
	gitT(t, root, "commit", "-q", "-am", "edit")
	if code, _, errOut := runIn(t, root, "", "record-sync", upstream); code != 1 || !strings.Contains(errOut, "they differ") {
		t.Errorf("with the subtree no longer that commit, record-sync gave %d: %s", code, errOut)
	}
}

// The launcher runs a build only when its hash is the one checksums.txt gives,
// whether the build was just downloaded or was already in the cache.
func TestTheLauncherRunsOnlyAMatchingBuild(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the launcher is run under sh")
	}
	for _, tool := range []string{"sh", "curl"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("no %s", tool)
		}
	}
	dir := t.TempDir()
	const version = "9.9.9"
	name := fmt.Sprintf("rationale_%s_%s_%s", version, runtime.GOOS, runtime.GOARCH)
	served := filepath.Join(dir, "served", "v"+version, name)
	build := exec.Command("go", "build", "-trimpath", "-ldflags", "-X main.version="+version, "-o", served, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	data, err := os.ReadFile(served)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)

	sub := filepath.Join(dir, "project", "rationale")
	launcher, err := os.ReadFile("../../bin/rationale")
	if err != nil {
		t.Fatal(err)
	}
	write(t, sub, "bin/rationale", string(launcher))
	if err := os.Chmod(filepath.Join(sub, "bin/rationale"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, sub, "VERSION", version+"\n")
	write(t, sub, "release-url.txt", "# nowhere\nhttps://example.invalid/releases/download\n")
	write(t, sub, "checksums.txt", fmt.Sprintf("# hashes\n%s  %s\n", hex.EncodeToString(sum[:]), name))

	cache := filepath.Join(dir, "cache")
	launch := func(args ...string) (int, string) {
		t.Helper()
		cmd := exec.Command(filepath.Join(sub, "bin/rationale"), args...)
		cmd.Env = append(os.Environ(), "XDG_CACHE_HOME="+cache, "RATIONALE_RELEASE_URL=file://"+filepath.Join(dir, "served"))
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if e, ok := err.(*exec.ExitError); ok {
			return e.ExitCode(), string(out)
		} else if err != nil {
			t.Fatal(err)
		}
		return 0, string(out)
	}
	cached := filepath.Join(cache, "br-rationale", version, name)

	if code, out := launch("version"); code != 0 || out != "rationale "+version+"\n" {
		t.Fatalf("the launcher gave %d: %s", code, out)
	}
	if _, err := os.Stat(cached); err != nil {
		t.Fatalf("the build is not in the cache: %v", err)
	}

	appendTo(t, cached, "x")
	if code, out := launch("version"); code != 1 || !strings.Contains(out, "refusing "+cached) {
		t.Errorf("with the cached build altered, the launcher gave %d: %s", code, out)
	}
	if _, err := os.Stat(cached); !os.IsNotExist(err) {
		t.Errorf("the altered build is still in the cache: %v", err)
	}

	appendTo(t, served, "x")
	if code, out := launch("version"); code != 1 || !strings.Contains(out, "refusing file://") {
		t.Errorf("with the served build altered, the launcher gave %d: %s", code, out)
	}
	if entries, _ := os.ReadDir(filepath.Dir(cached)); len(entries) != 0 {
		t.Errorf("a refused download left %v in the cache", entries)
	}
	// As the hook, it lets the tool call through.
	if code, _ := launch("hook", "bash"); code != 0 {
		t.Errorf("as the hook, the launcher exited %d", code)
	}
	// As a git hook, it refuses the commit or the push.
	if code, out := launch("hook", "git-pre-commit"); code != 1 || !strings.Contains(out, "refusing file://") {
		t.Errorf("as the git hook, the launcher gave %d: %s", code, out)
	}
}
