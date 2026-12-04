package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	rationale "github.com/Blue-Rocket/br-rationale"
)

// git runs git in dir and returns its output without the final newline.
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return strings.TrimRight(string(out), "\n"), err
}

var fullHash = regexp.MustCompile(`^[0-9a-f]{40}$`)

// recordSync writes the project's sync record: the br-rationale commit the
// subtree now holds and that commit's tree, so that the sync check can tell an
// edit made in the project from one that came from br-rationale. It runs on a
// clean subtree after git subtree add, pull or push. With no commit, it takes the
// one the latest subtree add or pull of the directory names; after git subtree
// push, the caller passes the commit that git subtree split prints.
func recordSync(args []string, stdout, stderr io.Writer) int {
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "rationale record-sync: "+format+"\n", a...)
		return 1
	}
	if len(args) > 1 {
		return fail("usage: rationale record-sync [<br-rationale commit>]")
	}
	root, err := rationale.FindRoot(".")
	if err != nil {
		return fail("%v", err)
	}
	cfg, err := rationale.Load(root)
	if err != nil {
		return fail("%v", err)
	}
	if cfg.Subtree == nil {
		return fail("%s names no subtree; configure \"subtree\" with the directory and the record first", filepath.Join(root, rationale.ConfigFile))
	}
	dir := strings.TrimSuffix(cfg.Subtree.Dir, "/")
	status, err := git(root, "status", "--porcelain", "--", dir)
	if err != nil {
		return fail("git status failed in %s: %v", root, err)
	}
	if status != "" {
		return fail("%s/ has changes that are not committed; commit them first", dir)
	}
	commit := ""
	if len(args) == 1 {
		commit = args[0]
	} else {
		msg, _ := git(root, "log", "-1", "--format=%B", "--grep=^git-subtree-dir: "+dir+"$")
		for _, line := range strings.Split(msg, "\n") {
			if rest, ok := strings.CutPrefix(line, "git-subtree-split:"); ok {
				commit = strings.TrimSpace(rest)
				break
			}
		}
		if commit == "" {
			return fail("no subtree add or pull of %s/ found in git log; pass the br-rationale commit", dir)
		}
	}
	if full, err := git(root, "rev-parse", "--verify", "--quiet", commit+"^{commit}"); err == nil {
		commit = full
	}
	if !fullHash.MatchString(commit) {
		return fail("%q is not a commit in this repository or a full 40-character hash", commit)
	}
	tree, err := git(root, "rev-parse", "HEAD:"+dir)
	if err != nil {
		return fail("HEAD holds no %s/", dir)
	}
	if upstream, err := git(root, "rev-parse", "--verify", "--quiet", commit+"^{tree}"); err == nil {
		if upstream != tree {
			return fail("%s/ holds tree %s, and br-rationale %s holds %s: they differ, so %s/ is not that commit", dir, tree, commit, upstream, dir)
		}
	} else {
		fmt.Fprintf(stderr, "br-rationale %s is not in this repository, so its tree is not compared\n", commit)
	}
	record := filepath.Join(root, filepath.FromSlash(cfg.Subtree.Record))
	if err := os.WriteFile(record, []byte(fmt.Sprintf("commit %s\ntree %s\n", commit, tree)), 0o644); err != nil {
		return fail("%v", err)
	}
	fmt.Fprintf(stdout, "recorded br-rationale %s, tree %s, in %s\n", commit, tree, cfg.Subtree.Record)
	return 0
}

// hookPrePush is a Claude Code PreToolUse hook on Bash. Before a git push that
// sends added or changed decisions, it denies the call and asks for the
// decision-consistency skill, unless that check has run for the commit being
// pushed. It reads the decision directory and prefix from rationale.json at the
// project's root. It fails open: anything it cannot work out lets the push
// through, and it writes nothing unless it denies.
func hookPrePush(stdin io.Reader, stdout io.Writer) {
	var in struct {
		ToolInput struct {
			Command string `json:"command"`
		} `json:"tool_input"`
	}
	if err := json.NewDecoder(stdin).Decode(&in); err != nil || !strings.Contains(in.ToolInput.Command, "git push") {
		return
	}
	start := os.Getenv("CLAUDE_PROJECT_DIR")
	if start == "" {
		start = "."
	}
	root, err := rationale.FindRoot(start)
	if err != nil {
		return
	}
	cfg, err := rationale.Load(root)
	if err != nil || cfg.Decisions == nil {
		return
	}
	gitDir, err := git(root, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return
	}
	dir := strings.TrimSuffix(cfg.Decisions.Dir, "/")
	base, err := git(root, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}")
	if err != nil || base == "" {
		base = "origin/main"
	}
	out, err := git(root, "diff", "--name-only", "--diff-filter=AMR", base+"..HEAD", "--", dir+"/")
	if err != nil {
		return
	}
	var changed []string
	for _, f := range strings.Split(out, "\n") {
		if strings.HasPrefix(f, dir+"/"+cfg.Decisions.Prefix) {
			changed = append(changed, f)
		}
	}
	if len(changed) == 0 {
		return
	}
	head, err := git(root, "rev-parse", "HEAD")
	if err != nil {
		return
	}
	if _, err := os.Stat(filepath.Join(gitDir, "decision-consistency", head)); err == nil {
		return
	}
	reason := "This push changes decisions that have not been checked against the other active decisions: " +
		strings.Join(changed, " ") +
		". Run the decision-consistency skill on them, which runs in a subagent and records that it ran, report its findings to the user, and push again only if the user still wants to."
	var deny struct {
		HookSpecificOutput struct {
			HookEventName            string `json:"hookEventName"`
			PermissionDecision       string `json:"permissionDecision"`
			PermissionDecisionReason string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	deny.HookSpecificOutput.HookEventName = "PreToolUse"
	deny.HookSpecificOutput.PermissionDecision = "deny"
	deny.HookSpecificOutput.PermissionDecisionReason = reason
	json.NewEncoder(stdout).Encode(deny)
}
