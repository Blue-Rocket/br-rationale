package main

import (
	"encoding/json"
	"io"
	"path"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// hookBash is the Claude Code PreToolUse hook on Bash. It denies a command that
// runs git commit or git push together with anything else, and then, before a
// push, asks for the reviews the push still needs. It fails open: input it cannot
// read or a command it cannot parse goes through, and it writes nothing unless it
// denies.
func hookBash(stdin io.Reader, stdout io.Writer) {
	var in struct {
		ToolInput struct {
			Command string `json:"command"`
		} `json:"tool_input"`
	}
	if err := json.NewDecoder(stdin).Decode(&in); err != nil {
		return
	}
	reason := notAlone(in.ToolInput.Command)
	if reason == "" {
		reason = reviewsBeforePush(in.ToolInput.Command)
	}
	if reason == "" {
		return
	}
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

// aloneRule is the reason given for denying a commit or a push joined to
// something else.
const aloneRule = "Run git commit and git push each as a Bash command of its own, with nothing joined to it by &&, ||, ;, |, &, a newline or a subshell; only cd <dir> && may come before it. " +
	"Run the tests first, as a command of their own, and commit only once they have passed. " +
	"A commit gated on a pipeline, such as go test ./... | tail && git commit, commits on the pipeline's last status, so a failing test does not stop it."

// notAlone returns aloneRule when command runs git commit or git push together
// with anything else, and "" when it does not, or when it cannot be parsed. A
// command is alone when the whole input is one statement that runs it, with
// nothing before it but cd and one directory joined by &&. Its own words may hold
// assignments, redirections, a heredoc, and command substitutions that run only
// cat, which is how a message is written from a heredoc.
func notAlone(command string) string {
	if !strings.Contains(command, "commit") && !strings.Contains(command, "push") {
		return ""
	}
	f, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(command), "")
	if err != nil {
		return ""
	}
	var gitCalls []*syntax.CallExpr
	syntax.Walk(f, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok {
			if sub := gitSubcommand(c); sub == "commit" || sub == "push" {
				gitCalls = append(gitCalls, c)
			}
		}
		return true
	})
	if len(gitCalls) == 0 {
		return ""
	}
	if len(gitCalls) == 1 && len(f.Stmts) == 1 && alone(f.Stmts[0], gitCalls[0]) {
		return ""
	}
	return aloneRule
}

// alone reports whether s runs call and nothing else, allowing cd <dir> && before
// it.
func alone(s *syntax.Stmt, call *syntax.CallExpr) bool {
	if !plain(s) {
		return false
	}
	if b, ok := s.Cmd.(*syntax.BinaryCmd); ok && len(s.Redirs) == 0 {
		cd, isCall := b.X.Cmd.(*syntax.CallExpr)
		if b.Op != syntax.AndStmt || !plain(b.X) || len(b.X.Redirs) > 0 || !isCall ||
			len(cd.Assigns) > 0 || len(cd.Args) != 2 || literal(cd.Args[0]) != "cd" || hasSubstitution(cd) {
			return false
		}
		s = b.Y
		if !plain(s) {
			return false
		}
	}
	if s.Cmd != call {
		return false
	}
	ok := true
	syntax.Walk(s, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.Stmt:
			if n != s {
				c, isCall := n.Cmd.(*syntax.CallExpr)
				if !plain(n) || !isCall || len(c.Args) == 0 || literal(c.Args[0]) != "cat" {
					ok = false
				}
			}
		case *syntax.ProcSubst:
			ok = false
		}
		return ok
	})
	return ok
}

// plain reports whether s is not negated, not run in the background and not a
// coprocess.
func plain(s *syntax.Stmt) bool {
	return s != nil && !s.Negated && !s.Background && !s.Coprocess && !s.Disown
}

// hasSubstitution reports whether c holds a command or process substitution.
func hasSubstitution(c *syntax.CallExpr) bool {
	found := false
	syntax.Walk(c, func(n syntax.Node) bool {
		switch n.(type) {
		case *syntax.CmdSubst, *syntax.ProcSubst:
			found = true
		}
		return !found
	})
	return found
}

// gitSubcommand returns the subcommand a git call runs, such as "commit", or ""
// when c does not run git or the subcommand is not a literal word. It looks past
// command and env before git, and past git's options before the subcommand.
func gitSubcommand(c *syntax.CallExpr) string {
	args := c.Args
	for len(args) > 0 {
		w := literal(args[0])
		switch {
		case w == "command":
			args = args[1:]
			continue
		case w == "env":
			args = args[1:]
			for len(args) > 0 && strings.Contains(literal(args[0]), "=") {
				args = args[1:]
			}
			continue
		}
		break
	}
	if len(args) == 0 || path.Base(literal(args[0])) != "git" {
		return ""
	}
	args = args[1:]
	for len(args) > 0 {
		w := literal(args[0])
		switch w {
		case "-c", "-C", "--git-dir", "--work-tree", "--namespace", "--config-env", "--super-prefix":
			if len(args) < 2 {
				return ""
			}
			args = args[2:]
			continue
		}
		if strings.HasPrefix(w, "-") {
			args = args[1:]
			continue
		}
		return w
	}
	return ""
}

// literal returns the text of a word made only of literal text and quoted literal
// text, and "" for a word that holds an expansion.
func literal(w *syntax.Word) string {
	var b strings.Builder
	for _, p := range w.Parts {
		switch p := p.(type) {
		case *syntax.Lit:
			b.WriteString(p.Value)
		case *syntax.SglQuoted:
			b.WriteString(p.Value)
		case *syntax.DblQuoted:
			for _, q := range p.Parts {
				l, ok := q.(*syntax.Lit)
				if !ok {
					return ""
				}
				b.WriteString(l.Value)
			}
		default:
			return ""
		}
	}
	return b.String()
}
