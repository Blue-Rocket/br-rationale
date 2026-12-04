package rationale

import (
	"fmt"
	"path/filepath"
	"strings"
)

// The checks over a whole project. Each returns its problems as the strings a test
// reports, each starting with the file it is about.

// DocumentProblems returns every word and structure problem in one document,
// whatever the exemptions say.
func (c *Checker) DocumentProblems(doc string, src []byte) []string {
	return append(c.WordProblems(doc, src), c.StructureProblems(doc, src)...)
}

// WritingProblems checks every document the configuration names, except those it
// exempts, and reports the exemption lists themselves when they fall out of date.
func (c *Checker) WritingProblems() ([]string, error) {
	docs, err := c.Glob(c.Cfg.Documents)
	if err != nil {
		return nil, err
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("found no documents; the globs in %s no longer match the project", ConfigFile)
	}
	notYet := map[string]bool{}
	for _, d := range c.Cfg.Exempt.NotYetRewritten {
		notYet[d] = true
	}
	var problems []string
	present := map[string]bool{}
	for _, doc := range docs {
		present[doc] = true
		if _, skip := c.Cfg.Exempt.Never[doc]; skip || c.Cfg.isExplanation(doc) {
			continue
		}
		src, err := c.read(doc)
		if err != nil {
			return nil, err
		}
		found := c.DocumentProblems(doc, src)
		switch {
		case notYet[doc] && len(found) == 0:
			problems = append(problems, fmt.Sprintf("%s now follows the writing rules: remove it from not_yet_rewritten in %s", doc, ConfigFile))
		case !notYet[doc]:
			for _, p := range found {
				problems = append(problems, doc+":"+p)
			}
		}
	}
	for _, doc := range c.Cfg.Exempt.NotYetRewritten {
		if !present[doc] {
			problems = append(problems, fmt.Sprintf("not_yet_rewritten lists %s, which is not a document", doc))
		}
	}
	for doc := range c.Cfg.Exempt.Never {
		if !present[doc] {
			problems = append(problems, fmt.Sprintf("exempt.never lists %s, which is not a document", doc))
		}
	}
	return problems, nil
}

// CitationFiles returns every file whose citations are checked.
func (c *Checker) CitationFiles() ([]string, error) {
	files, err := c.Glob(c.Cfg.CitationSources)
	if err != nil {
		return nil, err
	}
	exempt := map[string]bool{}
	for _, f := range c.Cfg.Exempt.Citations {
		exempt[f] = true
	}
	var kept []string
	for _, f := range files {
		if !exempt[f] {
			kept = append(kept, f)
		}
	}
	return kept, nil
}

// AllCitationProblems checks the citations in every file that may cite. The notes
// say what could not be checked, such as an optional external set that is absent.
func (c *Checker) AllCitationProblems() (problems, notes []string, err error) {
	targets, notes, err := c.LoadTargets()
	if err != nil {
		return nil, nil, err
	}
	files, err := c.CitationFiles()
	if err != nil {
		return nil, nil, err
	}
	for _, f := range files {
		src, err := c.read(f)
		if err != nil {
			return nil, nil, err
		}
		for _, p := range c.CitationProblems(string(src), targets) {
			problems = append(problems, f+":"+p)
		}
	}
	return problems, notes, nil
}

// AllDecisionProblems checks the areas file, every decision against its template,
// and each decision file's name.
func (c *Checker) AllDecisionProblems() ([]string, error) {
	if c.Cfg.Decisions == nil {
		return nil, nil
	}
	areas, problems, err := c.Areas()
	if err != nil {
		return nil, err
	}
	log, err := c.DecisionLog()
	if err != nil {
		return nil, err
	}
	problems = append(problems, c.DecisionProblems(log, c.RuleNames(), areas)...)
	files, err := c.DecisionFiles()
	if err != nil {
		return nil, err
	}
	names, err := c.FileNameProblems(files)
	if err != nil {
		return nil, err
	}
	return append(problems, names...), nil
}

// ExplanationProblems reports each citation in an explanation (W-65).
func (c *Checker) ExplanationProblems() ([]string, error) {
	if c.Cfg.Roles.Explanations == "" {
		return nil, nil
	}
	files, err := filepath.Glob(filepath.Join(c.Root, filepath.FromSlash(c.Cfg.Roles.Explanations), "*.md"))
	if err != nil {
		return nil, err
	}
	var problems []string
	for _, f := range files {
		rel, _ := filepath.Rel(c.Root, f)
		src, err := c.read(filepath.ToSlash(rel))
		if err != nil {
			return nil, err
		}
		for _, cite := range c.ExplanationCitations(src) {
			problems = append(problems, fmt.Sprintf("%s:%s: an explanation cites nothing; say what the cited entry holds instead (W-65)", filepath.ToSlash(rel), cite))
		}
	}
	return problems, nil
}

// DocumentsTable renders the documents map as the Markdown table the agent
// instructions show.
func (c *Checker) DocumentsTable() string {
	var b strings.Builder
	b.WriteString("| document | answers |\n|---|---|\n")
	for _, r := range c.Cfg.Map {
		fmt.Fprintf(&b, "| %s | %s |\n", r.Document, r.Answers)
	}
	return b.String()
}

// MapProblems checks that the file the configuration names shows the documents
// map as rendered from the configuration (W-100).
func (c *Checker) MapProblems() ([]string, error) {
	if c.Cfg.MapIn == "" {
		return nil, nil
	}
	src, err := c.read(c.Cfg.MapIn)
	if err != nil {
		return nil, err
	}
	if !strings.Contains(string(src), c.DocumentsTable()) {
		return []string{fmt.Sprintf("%s does not show the documents map in %s; change the map only there, and show it as this table (W-100):\n%s", c.Cfg.MapIn, ConfigFile, c.DocumentsTable())}, nil
	}
	return nil, nil
}
