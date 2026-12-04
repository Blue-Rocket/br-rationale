package rationale

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// The rule indexes and the checks that cite their IDs must agree, so that a
// failing check always leads to a rule and a rule marked checked is always
// checked.

var (
	// An index row carries the anchor a rule links back to, and links its ID to
	// the rule: | <a id="index-w-02"></a>[W-02](#w-02) | … |. Both are optional
	// here, so that a row without them is reported rather than missed.
	ruleIndexRow = regexp.MustCompile(`^\| (?:<a id="([^"]*)"></a>)?(?:\[(W-\d{2,3}[a-z]?)\]\(#([^)\s]*)\)|(W-\d{2,3}[a-z]?)) \| .+ \| (checked|judgment) \|$`)
	// An anchor starts a line or an index cell, so that one quoted in code
	// inside a sentence is not counted.
	anchorID = regexp.MustCompile(`(?m)^(?:\| )?<a id="([^"]*)"`)
	// An ID inside a Go string literal is one a check reports.
	citedRule = regexp.MustCompile(`"[^"\n]*\b(W-\d{2,3}[a-z]?)\b[^"\n]*"`)
)

// builtinRules are the rules this package's checks report. The package's own
// test reads its sources and fails when this list and they disagree.
var builtinRules = []string{
	"W-09", "W-14", "W-15", "W-19", "W-20", "W-21", "W-22", "W-23", "W-24",
	"W-10", "W-30", "W-33", "W-37", "W-41", "W-56", "W-59", "W-65",
	"W-81", "W-84", "W-102",
}

// RulesCitedIn returns each rule ID cited inside a Go string literal in src.
func RulesCitedIn(src string) []string {
	var ids []string
	for _, m := range citedRule.FindAllStringSubmatch(src, -1) {
		ids = append(ids, m[1])
	}
	return ids
}

// RuleIndexProblems checks the rule index of the guide and of each of the
// project's rules files against the checks: the package's, those the
// configuration names, and those in the project's rule check files.
func (c *Checker) RuleIndexProblems() ([]string, error) {
	var problems []string
	indexed := map[string]string{} // ID to enforcement
	where := map[string]string{}   // ID to the file that indexes it
	for _, f := range c.rulesFiles() {
		src, err := c.read(f)
		if err != nil {
			return nil, err
		}
		anchors := map[string]int{}
		for _, a := range anchorID.FindAllStringSubmatch(string(src), -1) {
			anchors[a[1]]++
		}
		found := 0
		for _, line := range strings.Split(string(src), "\n") {
			m := ruleIndexRow.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			found++
			id, target, linked := m[2], m[3], m[2] != ""
			if !linked {
				id = m[4]
			}
			if other, dup := where[id]; dup {
				if other == f {
					problems = append(problems, fmt.Sprintf("%s indexes %s twice", f, id))
				} else {
					problems = append(problems, fmt.Sprintf("%s and %s both index %s", other, f, id))
				}
			}
			indexed[id], where[id] = m[5], f
			problems = append(problems, ruleLinkProblems(f, string(src), id, m[1], target, linked, anchors)...)
		}
		var ids []string
		for a, n := range anchors {
			if n > 1 {
				ids = append(ids, a)
			}
		}
		sort.Strings(ids)
		for _, a := range ids {
			problems = append(problems, fmt.Sprintf("%s has the anchor %q %d times", f, a, anchors[a]))
		}
		if found == 0 {
			problems = append(problems, fmt.Sprintf("found no rule index in %s", f))
		}
	}

	cited := map[string]string{} // ID to what reports it
	for _, id := range builtinRules {
		cited[id] = "br-rationale"
	}
	for _, w := range append(append([]WordRule{}, c.Cfg.Words.Banned...), c.Cfg.Words.Required...) {
		cited[w.Rule] = ConfigFile
	}
	if c.Cfg.Decisions != nil {
		for _, f := range c.Cfg.Decisions.ExtraFields {
			cited[f.Rule] = ConfigFile
		}
	}
	for _, f := range c.Cfg.RuleCheckFiles {
		src, err := c.read(f)
		if err != nil {
			return nil, err
		}
		for _, id := range RulesCitedIn(string(src)) {
			cited[id] = f
		}
	}
	var ids []string
	for id := range cited {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		switch indexed[id] {
		case "":
			problems = append(problems, fmt.Sprintf("%s reports %s, which no rules file indexes", cited[id], id))
		case "judgment":
			problems = append(problems, fmt.Sprintf("%s reports %s, which %s marks judgment; mark it checked", cited[id], id, where[id]))
		}
	}
	ids = ids[:0]
	for id := range indexed {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if indexed[id] == "checked" && cited[id] == "" {
			problems = append(problems, fmt.Sprintf("%s marks %s checked, but no check reports it", where[id], id))
		}
	}
	return problems, nil
}

// ruleAnchor returns the anchor a rule's index entry links to: its ID in lower
// case, so that W-01a has the anchor w-01a. The index entry's own anchor, which
// the rule links back to, is the same with "index-" before it.
func ruleAnchor(id string) string {
	return strings.ToLower(id)
}

// ruleAnchorLine returns the line that stands before a rule's paragraph: the
// rule's anchor, and a link back to its index entry.
func ruleAnchorLine(id string) string {
	a := ruleAnchor(id)
	return `<a id="` + a + `" href="#index-` + a + `">↑ index</a>`
}

// ruleLinkProblems checks that the index entry for id in the rules file f
// carries the anchor the rule links back to and links to the rule's anchor, and
// that the rule's anchor line stands on its own, then a blank line, then the
// paragraph that starts with the ID. Without the blank line, Markdown takes the
// paragraph into the HTML block and renders it as raw HTML.
func ruleLinkProblems(f, src, id, rowAnchor, target string, linked bool, anchors map[string]int) []string {
	var problems []string
	want := ruleAnchor(id)
	if rowAnchor != "index-"+want {
		problems = append(problems, fmt.Sprintf("%s gives the index entry for %s no anchor for its rule to link back to; start the cell with <a id=\"index-%s\"></a>", f, id, want))
	}
	switch {
	case !linked:
		problems = append(problems, fmt.Sprintf("%s indexes %s without a link to its rule; write [%s](#%s)", f, id, id, want))
	case target != want:
		problems = append(problems, fmt.Sprintf("%s links %s to #%s; link it to #%s", f, id, target, want))
	}
	line := ruleAnchorLine(id)
	switch {
	case !strings.Contains(src, "\n"+id+". "):
		problems = append(problems, fmt.Sprintf("%s indexes %s but has no paragraph starting %q", f, id, id+"."))
	case !strings.Contains(src, "\n"+line+"\n\n"+id+". "):
		if anchors[want] == 0 {
			problems = append(problems, fmt.Sprintf("%s has no anchor for %s; put %s on its own line, then a blank line, above the paragraph starting %q", f, id, line, id+"."))
		} else {
			problems = append(problems, fmt.Sprintf("%s has the anchor %q, but not as %s on its own line, then a blank line, above the paragraph starting %q", f, want, line, id+"."))
		}
	}
	return problems
}
