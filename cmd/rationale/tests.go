package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	rationale "github.com/Blue-Rocket/br-rationale"
)

// The records of a passing run are files named for the tree that passed, in two
// directories of the git directory: shortRecords for a commit, fullRecords for a
// push. A pass of the full suite is recorded in both. The names and the place are
// the ones cogmer's scripts/test-and-record.sh writes, so that a project's own
// script that records there satisfies the hooks without rationale test.
const (
	shortRecords = "suite-passed-short"
	fullRecords  = "suite-passed"
)

// recorded reports whether the tests have passed on tree: the full suite when
// full is set, and otherwise either suite.
func recorded(gitDir, tree string, full bool) bool {
	dirs := []string{fullRecords}
	if !full {
		dirs = append(dirs, shortRecords)
	}
	for _, d := range dirs {
		if _, err := os.Stat(filepath.Join(gitDir, d, tree)); err == nil {
			return true
		}
	}
	return false
}

// record writes that command passed on tree, in the short records and, for the
// full suite, in the full records as well.
func record(gitDir, tree, command string, full bool) error {
	dirs := []string{shortRecords}
	if full {
		dirs = append(dirs, fullRecords)
	}
	body := fmt.Sprintf("passed: %s\nat: %s\n", command, time.Now().UTC().Format(time.RFC3339))
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(gitDir, d), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(gitDir, d, tree), []byte(body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// launcherName is how a message names the rationale command to a project: the
// launcher in its subtree, or the bare name where there is none.
func launcherName(cfg *rationale.Config) string {
	if cfg.Subtree != nil && cfg.Subtree.Dir != "" {
		return strings.TrimSuffix(cfg.Subtree.Dir, "/") + "/bin/rationale"
	}
	return "rationale"
}

// unlikeStaged says how the working tree differs from what is staged, or "" when
// the two hold the same files. A test runs on the working tree and its record names
// the staged tree, so the record is true only when they agree: no tracked file
// differs from the index, and no file that is not ignored is untracked.
func unlikeStaged(dir string) string {
	if err := exec.Command("git", "-C", dir, "diff", "--quiet").Run(); err != nil {
		return "a tracked file differs from what is staged; stage it, or set it aside, first"
	}
	stray, err := git(dir, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return "git cannot list the untracked files: " + err.Error()
	}
	if stray != "" {
		files := strings.Split(stray, "\n")
		if len(files) > 5 {
			files = append(files[:5], fmt.Sprintf("and %d more", len(files)-5))
		}
		return "files are untracked, and the tests may read them: " + strings.Join(files, ", ") +
			"; stage them, ignore them, or move them out of the repository first"
	}
	return ""
}

// testCommand runs the project's short suite, or with --full its whole suite, on
// the working tree, and when it passes records the staged tree as passed. It
// refuses to run when the working tree and the index differ, and records nothing
// when they come to differ while the tests run.
func testCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.SetOutput(stderr)
	full := fs.Bool("full", false, "run the whole suite, which a push needs")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		fmt.Fprintln(stderr, "usage: rationale test [--full]")
		return 2
	}
	fail := func(code int, format string, a ...any) int {
		fmt.Fprintf(stderr, "rationale test: "+format+"\n", a...)
		return code
	}
	root, err := rationale.FindRoot(".")
	if err != nil {
		return fail(2, "%v", err)
	}
	cfg, err := rationale.Load(root)
	if err != nil {
		return fail(2, "%v", err)
	}
	if cfg.Tests == nil {
		return fail(2, "%s names no tests; configure \"tests\" with the commands first", filepath.Join(root, rationale.ConfigFile))
	}
	command := cfg.Tests.Short
	if *full || command == "" {
		*full, command = true, cfg.Tests.Full
	}
	gitDir, err := git(root, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return fail(2, "%s is not in a git repository", root)
	}
	if problem := unlikeStaged(root); problem != "" {
		return fail(2, "%s", problem)
	}
	tree, err := git(root, "write-tree")
	if err != nil {
		return fail(2, "git write-tree failed: %v", err)
	}
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir, cmd.Stdout, cmd.Stderr = root, stdout, stderr
	if err := cmd.Run(); err != nil {
		return fail(1, "%s failed (%v), so nothing is recorded", command, err)
	}
	if after, err := git(root, "write-tree"); err != nil || after != tree || unlikeStaged(root) != "" {
		return fail(1, "the files changed while the tests ran, so nothing is recorded")
	}
	if err := record(gitDir, tree, command, *full); err != nil {
		return fail(2, "the tests passed, and the record could not be written: %v", err)
	}
	suite := "short suite; a push needs the whole suite, which --full runs"
	if *full {
		suite = "whole suite"
	}
	fmt.Fprintf(stdout, "rationale test: tree %s passed the %s\n", tree, suite)
	return 0
}

// hookGitPreCommit is the git pre-commit hook. It refuses a commit unless the
// tests have passed on the tree the commit records, which is the index git
// commits from: GIT_INDEX_FILE, which git sets for a hook, names it for
// git commit -a and for a commit of named paths. A project with no tests
// configured commits as before. A configuration it cannot read refuses the
// commit, since a check that silently does not run is what the hook exists to
// prevent; git commit --no-verify skips the hook.
func hookGitPreCommit(stderr io.Writer) int {
	refuse := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "rationale: "+format+"\n", a...)
		fmt.Fprintln(stderr, "rationale: git commit --no-verify commits without this check.")
		return 1
	}
	root, err := rationale.FindRoot(".")
	if err != nil {
		return refuse("%v", err)
	}
	cfg, err := rationale.Load(root)
	if err != nil {
		return refuse("%v", err)
	}
	if cfg.Tests == nil {
		return 0
	}
	gitDir, err := git("", "rev-parse", "--absolute-git-dir")
	if err != nil {
		return refuse("git cannot name the git directory: %v", err)
	}
	tree, err := git("", "write-tree")
	if err != nil {
		return refuse("git write-tree failed: %v", err)
	}
	if recorded(gitDir, tree, false) {
		return 0
	}
	command := cfg.Tests.Short
	if command == "" {
		command = cfg.Tests.Full
	}
	return refuse("the tests have not passed on what this commit records (tree %s).\n"+
		"Stage every change, run %s test as a command of its own, which runs %q and records the staged tree when it passes, and then commit.",
		tree, launcherName(cfg), command)
}

// hookGitPrePush is the git pre-push hook. It refuses a push unless the whole
// suite has passed on the tree of the commit at the head of each ref it sends.
// When no record says so, it checks that commit out into a temporary worktree,
// runs the whole suite there, and records the tree when the suite passes, so
// that a merge, a rebase and a commit that passed only the short suite can still
// be pushed. A project with no tests configured pushes as before.
func hookGitPrePush(stdin io.Reader, stderr io.Writer) int {
	say := func(format string, a ...any) { fmt.Fprintf(stderr, "rationale: "+format+"\n", a...) }
	root, err := rationale.FindRoot(".")
	if err != nil {
		say("%v", err)
		return 1
	}
	cfg, err := rationale.Load(root)
	if err != nil {
		say("%v", err)
		return 1
	}
	if cfg.Tests == nil {
		return 0
	}
	gitDir, err := git("", "rev-parse", "--absolute-git-dir")
	if err != nil {
		say("git cannot name the git directory: %v", err)
		return 1
	}
	top, err := git("", "rev-parse", "--show-toplevel")
	if err != nil {
		say("git cannot name the top of the working tree: %v", err)
		return 1
	}
	sub, err := filepath.Rel(top, root)
	if err != nil {
		sub = "."
	}
	status := 0
	lines := bufio.NewScanner(stdin)
	for lines.Scan() {
		f := strings.Fields(lines.Text())
		if len(f) != 4 || strings.Trim(f[1], "0") == "" {
			continue // not a ref update, or the deletion of a ref
		}
		commit := f[1]
		tree, err := git("", "rev-parse", commit+"^{tree}")
		if err != nil {
			say("git cannot find the tree of %s", commit)
			status = 1
			continue
		}
		if recorded(gitDir, tree, true) {
			continue
		}
		if !runFullOn(commit, tree, sub, gitDir, cfg.Tests.Full, say) {
			status = 1
		}
	}
	if status != 0 {
		say("git push --no-verify pushes without this check.")
	}
	return status
}

// runFullOn checks commit out into a temporary worktree, runs the whole suite in
// it, and records tree when the suite passes.
func runFullOn(commit, tree, sub, gitDir, command string, say func(string, ...any)) bool {
	work, err := os.MkdirTemp("", "rationale-push-")
	if err != nil {
		say("cannot make a directory to test %s in: %v", commit, err)
		return false
	}
	say("the whole suite has not passed on %s here; running %q on that commit", commit, command)
	checkout := filepath.Join(work, "tree")
	if out, err := exec.Command("git", "worktree", "add", "--quiet", "--detach", checkout, commit).CombinedOutput(); err != nil {
		say("git worktree add failed: %v: %s", err, bytes.TrimSpace(out))
		os.RemoveAll(work)
		return false
	}
	removeCheckout := func() { exec.Command("git", "worktree", "remove", "--force", checkout).Run() }
	logPath := filepath.Join(work, "test.log")
	log, err := os.Create(logPath)
	if err != nil {
		say("cannot write %s: %v", logPath, err)
		removeCheckout()
		return false
	}
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = filepath.Join(checkout, sub)
	cmd.Stdout, cmd.Stderr = log, log
	// Git sets GIT_DIR and its kin for a hook, and a git command the tests run
	// would then act on this repository instead of the one the test made.
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	// A tracker that cannot be reached is noted, not reported, inside a hook.
	cmd.Env = append(cmd.Env, rationale.InHookEnv+"=1")
	err = cmd.Run()
	log.Close()
	removeCheckout()
	if err != nil {
		say("the whole suite failed on %s (%v). The end of its log:", commit, err)
		if data, rerr := os.ReadFile(logPath); rerr == nil {
			lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
			if len(lines) > 20 {
				lines = lines[len(lines)-20:]
			}
			for _, l := range lines {
				say("  %s", l)
			}
		}
		say("the whole log is %s", logPath)
		return false
	}
	if err := record(gitDir, tree, command, true); err != nil {
		say("the whole suite passed on %s, and the record could not be written: %v", commit, err)
		return false
	}
	os.RemoveAll(work)
	say("the whole suite passed on %s", commit)
	return true
}
