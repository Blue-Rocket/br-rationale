package rationale

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/yuin/goldmark/ast"
)

// The decision log is a directory, one file per decision. Every check of decisions
// reads it through these functions.

var (
	// Words that describe the system as it stood when a decision was made.
	historyWords = regexp.MustCompile(`(?i)\b(stays|stay|is kept|are kept|continues to|continue to|already|used to|previously|formerly|no longer|replaced|replaces)\b`)
	// A decision placed in a rules file names the file, and the rule or the
	// section that holds it.
	movedTo = regexp.MustCompile("^\\*\\*Status:\\*\\* moved \\d{4}-\\d{2}-\\d{2} to `([^`]+)`,\\s+(?:(W-\\d{2,3}[a-z]?)\\s+\\((?s:[^)]+)\\)|\"((?s:[^\"]+))\")\\.$")
	// A decision that was a plan for the work is removed, and nothing replaces it.
	// The rule it names is assembled, so that the rule index check does not read it
	// as a rule this package enforces.
	removedPlan    = regexp.MustCompile(`^\*\*Status:\*\* removed \d{4}-\d{2}-\d{2}:\s+a\s+plan\s+for\s+the\s+work,\s+not\s+a\s+decision\s+about\s+the\s+system\s+\(` + "W-" + `53\)\.$`)
	decisionStatus = regexp.MustCompile(`^\*\*Date:\*\* \d{4}-\d{2}-\d{2} · \*\*Status:\*\* (?:active|not built)(?: · \*\*Areas:\*\* ([a-z-]+(?:, [a-z-]+)*))?$`)
	ruleOpening    = regexp.MustCompile(`^(W-\d{2,3}[a-z]?)\. `)
	areaRow        = regexp.MustCompile(`(?m)^\| ([a-z-]+) \|(.*)$`)
	slugBreak      = regexp.MustCompile(`[^a-z0-9]+`)
)

// decisionField is a field of a decision after its **Date:** line.
type decisionField struct {
	name     string
	required bool
	extra    *ExtraField // a field the project adds, or nil
}

// templateOrder is the order of the template's fields after the **Date:** line.
var templateOrder = []decisionField{
	{name: "Decision.", required: true},
	{name: "Rejected."},
	{name: "Limits."},
	{name: "Revisit when"},
}

// isTemplateField reports whether name is a field the decision template defines.
func isTemplateField(name string) bool {
	if name == "Date:" || name == "Status:" || name == "Areas:" {
		return true
	}
	for _, f := range templateOrder {
		if f.name == name {
			return true
		}
	}
	return false
}

// fieldOrder returns the order of a decision's fields, with each of the
// project's extra fields after the template field it names.
func (c *Checker) fieldOrder() []decisionField {
	var order []decisionField
	for _, f := range templateOrder {
		order = append(order, f)
		if c.Cfg.Decisions == nil {
			continue
		}
		for i := range c.Cfg.Decisions.ExtraFields {
			if x := &c.Cfg.Decisions.ExtraFields[i]; x.After == f.name {
				order = append(order, decisionField{name: x.Name, extra: x})
			}
		}
	}
	return order
}

// DecisionFiles returns every decision file, relative to the root, in order of
// number.
func (c *Checker) DecisionFiles() ([]string, error) {
	d := c.Cfg.Decisions
	matches, err := filepath.Glob(filepath.Join(c.Root, filepath.FromSlash(d.Dir), d.Prefix+"*.md"))
	if err != nil {
		return nil, err
	}
	var files []string
	for _, m := range matches {
		rel, err := filepath.Rel(c.Root, m)
		if err != nil {
			return nil, err
		}
		files = append(files, filepath.ToSlash(rel))
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("found no decision files; %s no longer holds them", d.Dir)
	}
	return files, nil
}

// DecisionLog returns every decision, in order of number, as one Markdown
// document, so that a check can read the whole log as it reads any document.
func (c *Checker) DecisionLog() (string, error) {
	files, err := c.DecisionFiles()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, f := range files {
		src, err := c.read(f)
		if err != nil {
			return "", err
		}
		b.Write(src)
		b.WriteString("\n")
	}
	return b.String(), nil
}

// Areas returns the areas the areas file lists, one in each row of its table,
// and a problem for each row that says nothing about what its area covers. It
// returns nil when no areas file is configured.
func (c *Checker) Areas() (map[string]bool, []string, error) {
	if c.Cfg.Decisions == nil || c.Cfg.Decisions.Areas == "" {
		return nil, nil, nil
	}
	src, err := c.read(c.Cfg.Decisions.Areas)
	if err != nil {
		return nil, nil, err
	}
	areas, problems := ParseAreas(c.Cfg.Decisions.Areas, string(src))
	if len(areas) == 0 {
		return nil, nil, fmt.Errorf("%s lists no areas", c.Cfg.Decisions.Areas)
	}
	return areas, problems, nil
}

// ParseAreas reads the table of areas in the file named file.
func ParseAreas(file, src string) (map[string]bool, []string) {
	areas := map[string]bool{}
	var problems []string
	for _, m := range areaRow.FindAllStringSubmatch(src, -1) {
		areas[m[1]] = true
		if strings.Trim(m[2], "| \t") == "" {
			problems = append(problems, file+" lists "+m[1]+" with no description of what it covers")
		}
	}
	return areas, problems
}

// RuleNames returns the headings of the guide and of the project's rules files,
// and the ID of each rule, which a moved tombstone may name. A file that cannot be
// read holds none.
func (c *Checker) RuleNames() map[string]bool {
	names := map[string]bool{}
	for _, f := range c.rulesFiles() {
		src, err := c.read(f)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(src), "\n") {
			if strings.HasPrefix(line, "#") {
				names[strings.TrimSpace(strings.TrimLeft(line, "#"))] = true
			}
			if m := ruleOpening.FindStringSubmatch(line); m != nil {
				names[m[1]] = true
			}
		}
	}
	return names
}

// rulesFiles returns the guide and the project's rules files.
func (c *Checker) rulesFiles() []string {
	return append([]string{c.Cfg.Guide}, c.Cfg.RulesFiles...)
}

// DecisionProblems reads the log as Markdown, so that a field name inside a code
// block or quoted in a sentence is not mistaken for the field. An entry runs from
// its heading to the next heading of level 2 or above. areas is nil when any
// area is accepted.
func (c *Checker) DecisionProblems(log string, ruleNames, areas map[string]bool) []string {
	src := []byte(log)
	root := parseMarkdown(src)
	prefix := c.Cfg.Decisions.Prefix
	var problems []string
	report := func(id, format string, args ...any) {
		problems = append(problems, id+" "+fmt.Sprintf(format, args...))
	}
	withdrawnBy := regexp.MustCompile(`^\*\*Status:\*\* withdrawn \d{4}-\d{2}-\d{2}\.\s+Replaced\s+by\s+(` + regexp.QuoteMeta(prefix) + `\d{3})\s+\((?s:[^)]+)\)\.$`)
	rulesFiles := map[string]bool{}
	for _, f := range c.rulesFiles() {
		rulesFiles[f] = true
	}
	mainRules := c.Cfg.Guide
	if len(c.Cfg.RulesFiles) > 0 {
		mainRules = c.Cfg.RulesFiles[0]
	}

	type entry struct {
		id   string
		body []ast.Node
	}
	var entries []*entry
	var current *entry
	for n := root.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.Heading); ok && h.Level <= 1 {
			current = nil
			if m := c.decisionTitle.FindStringSubmatch(inlineText(h, src)); m != nil && h.Level == 1 {
				current = &entry{id: prefix + m[1]}
				entries = append(entries, current)
			}
			continue
		}
		if _, rule := n.(*ast.ThematicBreak); rule || current == nil {
			continue
		}
		current.body = append(current.body, n)
	}

	hasRejected := func(id string) bool {
		for _, e := range entries {
			if e.id != id {
				continue
			}
			for _, n := range e.body {
				if label, ok := boldOpener(n, src); ok && label == "Rejected." {
					return true
				}
			}
		}
		return false
	}
	for _, e := range entries {
		status := ""
		if len(e.body) > 0 {
			status = nodeSource(e.body[0], src)
		}
		if strings.HasPrefix(status, "**Status:** removed") {
			switch {
			case len(e.body) > 1:
				report(e.id, "is a tombstone and has more than its status line (W-37)")
			case !removedPlan.MatchString(status):
				report(e.id, "is a removed tombstone without \"removed YYYY-MM-DD: a plan for the work, not a decision about the system ("+"W-"+"53).\" (W-37)")
			}
			continue
		}
		if strings.HasPrefix(status, "**Status:** moved") {
			moved := movedTo.FindStringSubmatch(status)
			switch {
			case len(e.body) > 1:
				report(e.id, "is a tombstone and has more than its status line (W-37)")
			case moved == nil:
				report(e.id, "is a moved tombstone without \"to `%s`, W-NN (<words>).\" or a quoted heading (W-37)", mainRules)
			case !rulesFiles[moved[1]]:
				report(e.id, "moved to `%s`, which is not a rules file (W-37)", moved[1])
			case moved[2] != "" && !ruleNames[moved[2]]:
				report(e.id, "moved to %s, which %s does not hold (W-37)", moved[2], moved[1])
			case moved[3] != "" && !ruleNames[strings.Join(strings.Fields(moved[3]), " ")]:
				report(e.id, "moved to %q, which is not a heading of %s (W-37)", moved[3], moved[1])
			}
			continue
		}
		if strings.HasPrefix(status, "**Status:** withdrawn") {
			by := withdrawnBy.FindStringSubmatch(status)
			switch {
			case len(e.body) > 1:
				report(e.id, "is a tombstone and has more than its status line; the reason belongs in the replacing decision's **Rejected.** (W-37)")
			case by == nil:
				report(e.id, "is a tombstone whose status line is not \"withdrawn YYYY-MM-DD. Replaced by %sMMM (<words>).\" (W-37)", prefix)
			case !hasRejected(by[1]):
				report(e.id, "is replaced by %s, which has no **Rejected.** saying why (W-37)", by[1])
			}
			continue
		}
		if len(e.body) == 0 || !decisionStatus.MatchString(status) {
			report(e.id, "has no **Date:** line whose status is active or not built (W-30)")
		} else if m := decisionStatus.FindStringSubmatch(status); m[1] == "" {
			report(e.id, "has no **Areas:** on its **Date:** line (W-30)")
		} else if areas != nil {
			for _, a := range strings.Split(m[1], ", ") {
				if !areas[a] {
					report(e.id, "names the area %q, which %s does not list (W-30)", a, c.Cfg.Decisions.Areas)
				}
			}
		}
		order := c.fieldOrder()
		next := 0
		for i, n := range e.body {
			label, ok := boldOpener(n, src)
			if !ok {
				continue
			}
			at := -1
			for j, f := range order {
				if f.name == label {
					at = j
				}
			}
			if at < 0 {
				continue // StructureProblems reports any other bold
			}
			if at < next {
				report(e.id, "has **%s** out of order (W-30)", label)
				continue
			}
			for _, f := range order[next:at] {
				if f.required {
					report(e.id, "has no **%s** field (W-30)", f.name)
				}
			}
			next = at + 1
			x := order[at].extra
			if x == nil || !x.SourcedList {
				continue
			}
			var list *ast.List
			if i+1 < len(e.body) {
				list, _ = e.body[i+1].(*ast.List)
			}
			if list == nil {
				report(e.id, "has **%s** with no list of facts under it (%s)", x.Name, x.Rule)
				continue
			}
			item := strings.ToLower(strings.TrimRight(x.Name, ".:"))
			for li := list.FirstChild(); li != nil; li = li.NextSibling() {
				if s := nodeSource(li, src); !c.itemSource.MatchString(s) {
					report(e.id, "has a %s item with no source: %q (%s)", item, firstWords(s), x.Rule)
				}
			}
		}
		for _, f := range order[next:] {
			if f.required {
				report(e.id, "has no **%s** field (W-30)", f.name)
			}
		}
		for _, n := range e.body {
			for _, w := range historyWords.FindAllString(proseText(n, src), -1) {
				report(e.id, "says %q, which describes the system before the decision (W-33)", w)
			}
			for _, w := range c.openWork.FindAllString(nodeSource(n, src), -1) {
				report(e.id, "points to open work, %q, which goes stale when it is resolved; state the decision's scope instead (W-41)", w)
			}
		}
	}
	return problems
}

// boldOpener returns the bold text a paragraph opens with.
func boldOpener(n ast.Node, src []byte) (string, bool) {
	p, ok := n.(*ast.Paragraph)
	if !ok {
		return "", false
	}
	e, ok := p.FirstChild().(*ast.Emphasis)
	if !ok || e.Level != 2 {
		return "", false
	}
	return inlineText(e, src), true
}

// DecisionSlug is the part of a decision file's name that follows its number: the
// title in lower case, without apostrophes and backticks, with each run of other
// marks as one hyphen, cut to 60 characters at a hyphen.
func DecisionSlug(title string) string {
	s := strings.ToLower(title)
	s = strings.NewReplacer("`", "", "'", "", "’", "").Replace(s)
	s = strings.Trim(slugBreak.ReplaceAllString(s, "-"), "-")
	if len(s) > 60 {
		s = s[:60]
		if i := strings.LastIndex(s, "-"); i >= 0 {
			s = s[:i]
		}
	}
	return s
}

// FileNameProblems checks that each decision file is named for the number and the
// title its heading carries, holds one decision, and that no number appears twice.
func (c *Checker) FileNameProblems(files []string) ([]string, error) {
	prefix := c.Cfg.Decisions.Prefix
	dir := strings.TrimSuffix(c.Cfg.Decisions.Dir, "/")
	heading := regexp.MustCompile(`(?m)^# (` + regexp.QuoteMeta(prefix) + `\d{3}) — (.+)$`)
	seen := map[string]string{}
	var problems []string
	for _, f := range files {
		src, err := c.read(f)
		if err != nil {
			return nil, err
		}
		ids := heading.FindAllStringSubmatch(string(src), -1)
		if len(ids) != 1 {
			problems = append(problems, fmt.Sprintf("%s holds %d decision headings, and a file holds one", f, len(ids)))
			continue
		}
		m := c.decisionFile.FindStringSubmatch(f)
		if m == nil {
			problems = append(problems, fmt.Sprintf("%s is not named %sNNN-<slug>.md", f, prefix))
			continue
		}
		id := m[1]
		if ids[0][1] != id {
			problems = append(problems, fmt.Sprintf("%s holds the heading of %s", f, ids[0][1]))
		}
		if want := dir + "/" + id + "-" + DecisionSlug(ids[0][2]) + ".md"; f != want {
			problems = append(problems, fmt.Sprintf("%s should be named %s, for its title", f, want))
		}
		if other, dup := seen[id]; dup {
			problems = append(problems, fmt.Sprintf("%s and %s both hold %s", f, other, id))
		}
		seen[id] = f
	}
	return problems, nil
}
