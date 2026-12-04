package rationale

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Every decision, section, registry entry and committed file cited anywhere in the
// project names something that exists. A number allocated while writing and never
// followed by its entry reads as a source, so a citation is checked, not trusted.

var (
	sectionCitation = regexp.MustCompile(`§(\d+[a-z]?(?:\.\d+)*)`)
	// A file as a commit holds it, the form evidence of a past run is cited in.
	committedCitation = regexp.MustCompile(`\b[0-9a-f]{7,40}:[\w./-]+\.(?:md|go|sh|json|html)\b`)
	specHeading       = regexp.MustCompile(`^#+ (\d+[a-z]?(?:\.\d+)*)\\?\.?(?:\s|$)`)
	specNumberedPoint = regexp.MustCompile(`^(\d+)\. `)
)

// Targets are the things a citation may name.
type Targets struct {
	Decisions map[string]bool            // the project's own, such as "D-054"
	External  []map[string]bool          // each external set's numbers, such as "054", in configuration order; nil for a set that is not available
	Sections  map[string]bool            // the specification's sections, such as "3.1"
	Registry  map[string]map[string]bool // each registry's IDs, by name
	Committed func(ref string) bool      // whether a commit holds a file
}

// LoadTargets reads every target from the project.
func (c *Checker) LoadTargets() (*Targets, []string, error) {
	var notes []string
	t := &Targets{Registry: map[string]map[string]bool{}}
	if c.Cfg.Decisions != nil {
		ids, err := c.decisionIDs(c.Root, c.Cfg.Decisions.Dir, c.Cfg.Decisions.Prefix)
		if err != nil {
			return nil, nil, err
		}
		if len(ids) == 0 {
			return nil, nil, fmt.Errorf("found no decisions in %s; the configuration no longer matches the project", c.Cfg.Decisions.Dir)
		}
		t.Decisions = map[string]bool{}
		for _, id := range ids {
			t.Decisions[id] = true
		}
	}
	for _, e := range c.externals {
		root := e.Root
		if !filepath.IsAbs(root) {
			root = filepath.Join(c.Root, root)
		}
		ids, err := c.decisionIDs(root, e.Dir, e.Prefix)
		if err == nil && len(ids) == 0 {
			err = fmt.Errorf("found no decisions in %s", filepath.Join(root, e.Dir))
		}
		if err != nil {
			if e.Optional {
				notes = append(notes, fmt.Sprintf("citations into %q are not checked: %v", e.CiteAs, err))
				t.External = append(t.External, nil)
				continue
			}
			return nil, nil, fmt.Errorf("external decisions %q: %w", e.CiteAs, err)
		}
		set := map[string]bool{}
		for _, id := range ids {
			set[strings.TrimPrefix(id, e.Prefix)] = true
		}
		t.External = append(t.External, set)
	}
	if c.Cfg.Spec != nil {
		spec, err := c.read(c.Cfg.Spec.Path)
		if err != nil {
			return nil, nil, err
		}
		t.Sections = SpecSections(string(spec))
		if len(t.Sections) == 0 {
			return nil, nil, fmt.Errorf("found no numbered sections in %s", c.Cfg.Spec.Path)
		}
	}
	for _, r := range c.registries {
		ids, ok := c.registryIDs[r.Name]
		if !ok && r.IDsFile != "" {
			src, err := c.read(r.IDsFile)
			if err != nil {
				return nil, nil, err
			}
			for _, m := range regexp.MustCompile(r.IDsPattern).FindAllStringSubmatch(string(src), -1) {
				ids = append(ids, m[len(m)-1])
			}
		}
		if len(ids) == 0 {
			return nil, nil, fmt.Errorf("found no IDs in the %s; supply them with RegistryIDs or ids_file and ids_pattern", r.Name)
		}
		set := map[string]bool{}
		for _, id := range ids {
			set[id] = true
		}
		t.Registry[r.Name] = set
	}
	if c.Cfg.Commits {
		root := c.Root
		t.Committed = func(ref string) bool {
			return exec.Command("git", "-C", root, "cat-file", "-e", ref).Run() == nil
		}
	}
	return t, notes, nil
}

// decisionIDs returns the numbers of the decision files in dir under root.
func (c *Checker) decisionIDs(root, dir, prefix string) ([]string, error) {
	matches, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(dir), prefix+"*.md"))
	if err != nil {
		return nil, err
	}
	name := regexp.MustCompile(`^(` + regexp.QuoteMeta(prefix) + `\d{3})-[a-z0-9-]+\.md$`)
	var ids []string
	for _, m := range matches {
		if id := name.FindStringSubmatch(filepath.Base(m)); id != nil {
			ids = append(ids, id[1])
		}
	}
	return ids, nil
}

// SpecSections returns every section a specification defines: its numbered
// headings, and the numbered points directly under a top-level section, which is
// how §36.10 names the tenth step of §36.
func SpecSections(spec string) map[string]bool {
	sections := map[string]bool{}
	top := ""
	inFence := false
	for _, line := range strings.Split(spec, "\n") {
		if strings.HasPrefix(line, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if m := specHeading.FindStringSubmatch(line); m != nil {
			sections[m[1]] = true
			if !strings.Contains(m[1], ".") {
				top = m[1]
			}
			continue
		}
		if m := specNumberedPoint.FindStringSubmatch(line); m != nil && top != "" {
			sections[top+"."+m[1]] = true
		}
	}
	return sections
}

// CitationProblems returns each citation in src that names nothing, as
// "line: problem".
func (c *Checker) CitationProblems(src string, t *Targets) []string {
	var problems []string
	report := func(offset int, format string, args ...any) {
		problems = append(problems, problemf([]byte(src), offset, format, args...))
	}
	// Citations into an external set, and the spans they cover, which the
	// project's own citations and the bare form of other sets do not match again.
	type span struct{ lo, hi int }
	var covered []span
	inside := func(lo int) bool {
		for _, s := range covered {
			if lo >= s.lo && lo < s.hi {
				return true
			}
		}
		return false
	}
	for i, e := range c.externals {
		for _, m := range e.qualified.FindAllStringIndex(src, -1) {
			covered = append(covered, span{m[0], m[1]})
			if t.External == nil || t.External[i] == nil {
				continue
			}
			num := src[m[1]-3 : m[1]]
			if !t.External[i][num] {
				report(m[0], "cites %s, which has no file in %s (W-09)", strings.Join(strings.Fields(src[m[0]:m[1]]), " "), filepath.ToSlash(filepath.Join(e.Root, e.Dir))+"/")
			}
		}
	}
	if t.Decisions != nil {
		for _, m := range c.decisionCite.FindAllStringIndex(src, -1) {
			if d := src[m[0]:m[1]]; !inside(m[0]) && !t.Decisions[d] {
				report(m[0], "cites %s, which has no file in %s/ (W-09)", d, strings.TrimSuffix(c.Cfg.Decisions.Dir, "/"))
			}
		}
	}
	for _, e := range c.externals {
		if c.Cfg.Decisions != nil && e.Prefix == c.Cfg.Decisions.Prefix {
			continue // a bare citation is the project's own
		}
		for _, m := range e.bare.FindAllStringIndex(src, -1) {
			if !inside(m[0]) {
				report(m[0], "cites %s without naming its set; write %s%s (W-09)", src[m[0]:m[1]], e.CiteAs, src[m[1]-3:m[1]])
			}
		}
	}
	if t.Sections != nil && c.Cfg.Spec.Rules.Citation != "" {
		for _, m := range sectionCitation.FindAllStringSubmatchIndex(src, -1) {
			if s := src[m[2]:m[3]]; !t.Sections[s] {
				report(m[0], "cites §%s, which is not a section of the specification (%s)", s, c.Cfg.Spec.Rules.Citation)
			}
		}
	}
	for _, r := range c.registries {
		ids := t.Registry[r.Name]
		if ids == nil {
			continue
		}
		for _, m := range r.cite.FindAllStringIndex(src, -1) {
			if b := src[m[0]:m[1]]; !ids[b] {
				report(m[0], "cites %s, which is not in the %s (W-09)", b, r.Name)
			}
		}
	}
	if t.Committed != nil {
		for _, m := range committedCitation.FindAllStringIndex(src, -1) {
			if ref := src[m[0]:m[1]]; !t.Committed(ref) {
				report(m[0], "cites %s, which no commit holds (W-09)", ref)
			}
		}
	}
	return sortByLine(problems)
}

// ExplanationCitations returns each citation in an explanation, as
// "line: citation". Code spans count: a citation in backticks goes stale the
// same way.
func (c *Checker) ExplanationCitations(src []byte) []string {
	res := []*regexp.Regexp{c.decisionCite}
	for _, e := range c.externals {
		res = append(res, e.qualified)
	}
	if c.Cfg.Spec != nil {
		res = append(res, sectionCitation)
	}
	for _, r := range c.registries {
		res = append(res, r.cite)
	}
	var found []string
	for i, line := range strings.Split(string(src), "\n") {
		seen := map[int]bool{}
		for _, re := range res {
			for _, m := range re.FindAllStringIndex(line, -1) {
				if seen[m[0]] {
					continue
				}
				seen[m[0]] = true
				found = append(found, fmt.Sprintf("%d: %s", i+1, strings.Join(strings.Fields(line[m[0]:m[1]]), " ")))
			}
		}
	}
	return found
}

// sortByLine orders "line: problem" strings by line, keeping the order of the
// problems on one line.
func sortByLine(problems []string) []string {
	line := func(p string) int {
		n := 0
		for _, r := range p {
			if r < '0' || r > '9' {
				break
			}
			n = n*10 + int(r-'0')
		}
		return n
	}
	sort.SliceStable(problems, func(i, j int) bool { return line(problems[i]) < line(problems[j]) })
	return problems
}
