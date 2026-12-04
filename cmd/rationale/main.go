// Command rationale runs br-rationale's checks and tools on the project whose
// rationale.json is at or above the current directory. A project in any language
// runs it through the launcher in the subtree, rationale/bin/rationale, which
// fetches the release build the subtree names and checks it against
// checksums.txt.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	rationale "github.com/Blue-Rocket/br-rationale"
)

// version is set by scripts/release.sh; a build from source says "dev".
var version = "dev"

const usage = `usage: rationale <command> [arguments]

  check [-short] [<check>...]   run the whole-project checks, or the ones named:
                                writing, citations, decisions, rules,
                                explanations, open, sync; -short skips sync
  review <document>...          run the word and structure checks on the named
                                documents, whether or not they are exempt
  verify-findings <path>        keep each review finding in the JSON file at
                                <path> whose quote is in its document, and
                                write them to <path>.verified
  items <command>               reach the tracker that holds the open items, in
                                tracker mode: list, read, check, create; run
                                rationale items for each one's arguments
  record-sync [<commit>]        record the br-rationale commit the subtree holds
  test [--full]                 run the project's short suite, or its whole
                                suite, and record the staged tree when it passes
  hook bash                     the Claude Code PreToolUse hook on Bash: denies
                                a git commit or git push joined to anything
                                else, and asks for decision-consistency and
                                values-review before a push
  hook git-pre-commit           the git pre-commit hook: refuses a commit whose
                                tree the tests have not passed
  hook git-pre-push             the git pre-push hook: refuses a push whose
                                trees the whole suite has not passed, running it
                                on a commit that has no record
  version                       print the version

Every command but version reads rationale.json from the nearest directory at or
above the current one. check, review and verify-findings exit 1 when they find a
problem, and 2 when they cannot run. test exits 1 when the tests fail or the
files change while they run, and 2 when it cannot run them.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	cmd, args := args[0], args[1:]
	switch cmd {
	case "check":
		return check(args, stdout, stderr)
	case "review":
		return review(args, stdout, stderr)
	case "verify-findings":
		return verifyFindings(args, stdout, stderr)
	case "items":
		return items(args, stdout, stderr)
	case "record-sync":
		return recordSync(args, stdout, stderr)
	case "test":
		return testCommand(args, stdout, stderr)
	case "hook":
		name := ""
		if len(args) > 0 {
			name = args[0]
		}
		switch {
		case name == "bash" && len(args) == 1:
			hookBash(stdin, stdout)
			return 0
		case name == "git-pre-commit" && len(args) == 1:
			return hookGitPreCommit(stderr)
		case name == "git-pre-push":
			// Git passes the remote's name and address, which the hook does not need.
			return hookGitPrePush(stdin, stderr)
		}
		// Never 2: Claude Code reads exit status 2 from a PreToolUse hook as a
		// refusal of the tool call. Git refuses on any status but 0.
		fmt.Fprintln(stderr, "rationale: the hooks are bash, git-pre-commit and git-pre-push")
		return 1
	case "version", "-version", "--version":
		fmt.Fprintf(stdout, "rationale %s\n", version)
		return 0
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "rationale: no command %q\n\n%s", cmd, usage)
	return 2
}

// project finds the project's root and reads its configuration.
func project(stderr io.Writer) (*rationale.Checker, bool) {
	root, err := rationale.FindRoot(".")
	if err == nil {
		var c *rationale.Checker
		if c, err = rationale.New(root); err == nil {
			return c, true
		}
	}
	fmt.Fprintf(stderr, "rationale: %v\n", err)
	return nil, false
}

func check(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	short := fs.Bool("short", false, "skip the sync check, as go test -short does")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	names := fs.Args()
	if len(names) == 0 {
		names = rationale.Checks
	}
	for _, n := range names {
		if !contains(rationale.Checks, n) {
			fmt.Fprintf(stderr, "rationale: no check is named %q; the checks are %s\n", n, strings.Join(rationale.Checks, ", "))
			return 2
		}
	}
	c, ok := project(stderr)
	if !ok {
		return 2
	}
	total := 0
	var failed, passed []string
	for _, n := range names {
		if n == "sync" && *short {
			continue
		}
		problems, notes, err := c.Run(n)
		if err != nil {
			problems = append(problems, "could not run: "+err.Error())
		}
		if len(problems) > 0 || len(notes) > 0 {
			fmt.Fprintf(stdout, "== %s: %s\n", n, count(len(problems), "problem"))
			for _, note := range notes {
				fmt.Fprintf(stdout, "note: %s\n", note)
			}
			for _, p := range problems {
				fmt.Fprintln(stdout, p)
			}
		}
		if len(problems) > 0 {
			failed = append(failed, fmt.Sprintf("%s %d", n, len(problems)))
			total += len(problems)
		} else {
			passed = append(passed, n)
		}
	}
	if total > 0 {
		fmt.Fprintf(stdout, "rationale check: %s (%s)\n", count(total, "problem"), strings.Join(failed, ", "))
		return 1
	}
	fmt.Fprintf(stdout, "rationale check: no problems in %s\n", strings.Join(passed, ", "))
	return 0
}

func review(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: rationale review <document>...")
		return 2
	}
	c, ok := project(stderr)
	if !ok {
		return 2
	}
	var docs []string
	for _, a := range args {
		rel, err := fromRoot(c.Root, a)
		if err != nil {
			fmt.Fprintf(stderr, "rationale: %v\n", err)
			return 2
		}
		docs = append(docs, rel)
	}
	problems, err := c.Review(docs)
	if err != nil {
		fmt.Fprintf(stderr, "rationale: %v\n", err)
		return 2
	}
	for _, p := range problems {
		fmt.Fprintln(stdout, p)
	}
	fmt.Fprintf(stdout, "rationale review: %s in %s\n", count(len(problems), "problem"), count(len(docs), "document"))
	if len(problems) > 0 {
		return 1
	}
	return 0
}

// fromRoot names a document given on the command line, relative to the current
// directory or absolute, relative to the root instead.
func fromRoot(root, arg string) (string, error) {
	abs, err := filepath.Abs(arg)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is not inside the project at %s", arg, root)
	}
	return filepath.ToSlash(rel), nil
}

func verifyFindings(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: rationale verify-findings <path>")
		return 2
	}
	root, err := rationale.FindRoot(".")
	if err != nil {
		fmt.Fprintf(stderr, "rationale: %v\n", err)
		return 2
	}
	kept, dropped, err := rationale.VerifyFindingsFile(root, args[0])
	if err != nil {
		fmt.Fprintf(stderr, "rationale: %v\n", err)
		return 2
	}
	for _, d := range dropped {
		fmt.Fprintln(stdout, d)
	}
	fmt.Fprintf(stdout, "rationale verify-findings: kept %d of %d findings in %s.verified\n", len(kept), len(kept)+len(dropped), args[0])
	if len(dropped) > 0 {
		return 1
	}
	return 0
}

func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
