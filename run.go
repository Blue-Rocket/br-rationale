package rationale

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The whole-project checks by name, and the review tools, for the rationale
// command and the testing functions alike, so that both run one implementation.

// Checks names each whole-project check, in the order CheckTree and the command's
// check run them.
var Checks = []string{"writing", "citations", "decisions", "rules", "explanations", "open", "sync"}

// Run runs the check named name, one of Checks. It returns the check's problems,
// and notes on what it could not check, such as an optional external set that is
// absent.
func (c *Checker) Run(name string) (problems, notes []string, err error) {
	switch name {
	case "writing":
		problems, err = c.WritingProblems()
	case "citations":
		problems, notes, err = c.AllCitationProblems()
		if err == nil {
			var refs []string
			refs, err = c.AllItemReferenceProblems()
			problems = append(problems, refs...)
		}
	case "decisions":
		problems, err = c.AllDecisionProblems()
	case "rules":
		problems, err = c.RuleIndexProblems()
	case "explanations":
		problems, err = c.ExplanationProblems()
	case "open":
		problems, notes, err = c.OpenItemProblems()
	case "sync":
		problems, err = c.SyncProblems()
	default:
		err = fmt.Errorf("no check is named %q; the checks are %s", name, strings.Join(Checks, ", "))
	}
	return problems, notes, err
}

// Review runs every word and structure check on each of docs, relative to the
// root, whether or not the configuration exempts it, so that a document can be
// checked while it is rewritten. Each problem starts with its document.
func (c *Checker) Review(docs []string) ([]string, error) {
	var problems []string
	for _, doc := range docs {
		src, err := c.read(doc)
		if err != nil {
			return nil, err
		}
		for _, p := range c.DocumentProblems(doc, src) {
			problems = append(problems, doc+":"+p)
		}
	}
	return problems, nil
}

// A Finding is one problem a review reports. Quote is copied from the document's
// source, so that it can be checked.
type Finding struct {
	File       string `json:"file"`
	Quote      string `json:"quote"`
	Rule       string `json:"rule"`
	Problem    string `json:"problem"`
	Suggestion string `json:"suggestion,omitempty"`
	Line       int    `json:"line,omitempty"`
}

// VerifyFindingsFile reads the findings in the JSON file at path and keeps only
// those whose quote appears in the named file, adding its line. A file is named
// from root, or by an absolute path for a commit message saved elsewhere. It
// writes the kept findings to path with ".verified" appended, and returns them
// with a line for each finding it dropped.
func VerifyFindingsFile(root, path string) (kept []Finding, dropped []string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var findings []Finding
	if err := json.Unmarshal(data, &findings); err != nil {
		return nil, nil, fmt.Errorf("%s is not a JSON array of findings: %w", path, err)
	}
	for _, f := range findings {
		name := f.File
		if !filepath.IsAbs(name) {
			name = filepath.Join(root, name)
		}
		src, err := os.ReadFile(name)
		if err != nil {
			dropped = append(dropped, fmt.Sprintf("dropped: %s does not exist (quote %q)", f.File, f.Quote))
			continue
		}
		line := QuoteLine(string(src), f.Quote)
		if line == 0 {
			dropped = append(dropped, fmt.Sprintf("dropped: %s does not contain %q", f.File, f.Quote))
			continue
		}
		f.Line = line
		kept = append(kept, f)
	}
	if kept == nil {
		kept = []Finding{}
	}
	out, err := json.MarshalIndent(kept, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	if err := os.WriteFile(path+".verified", append(out, '\n'), 0o644); err != nil {
		return nil, nil, err
	}
	return kept, dropped, nil
}

// FindRoot returns the nearest directory at or above dir that holds
// rationale.json.
func FindRoot(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for d := dir; ; {
		if _, err := os.Stat(filepath.Join(d, ConfigFile)); err == nil {
			return d, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(d)
		if parent == d {
			return "", fmt.Errorf("found no %s in %s or any directory above it", ConfigFile, dir)
		}
		d = parent
	}
}
