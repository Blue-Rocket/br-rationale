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
	ruleIndexRow = regexp.MustCompile(`^\| (W-\d{2,3}[a-z]?) \| .+ \| (checked|judgment) \|$`)
	// An ID inside a Go string literal is one a check reports.
	citedRule = regexp.MustCompile(`"[^"\n]*\b(W-\d{2,3}[a-z]?)\b[^"\n]*"`)
)

// builtinRules are the rules this package's checks report. The package's own
// test reads its sources and fails when this list and they disagree.
var builtinRules = []string{
	"W-09", "W-14", "W-15", "W-19", "W-20", "W-21", "W-22", "W-23", "W-24",
	"W-30", "W-33", "W-34", "W-37", "W-41", "W-56", "W-59", "W-65", "W-100",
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
		found := 0
		for _, line := range strings.Split(string(src), "\n") {
			m := ruleIndexRow.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			found++
			if other, dup := where[m[1]]; dup {
				if other == f {
					problems = append(problems, fmt.Sprintf("%s indexes %s twice", f, m[1]))
				} else {
					problems = append(problems, fmt.Sprintf("%s and %s both index %s", other, f, m[1]))
				}
			}
			indexed[m[1]], where[m[1]] = m[2], f
			if !strings.Contains(string(src), "\n"+m[1]+". ") {
				problems = append(problems, fmt.Sprintf("%s indexes %s but has no paragraph starting %q", f, m[1], m[1]+"."))
			}
		}
		if found == 0 {
			problems = append(problems, fmt.Sprintf("found no rule index in %s", f))
		}
	}

	cited := map[string]string{} // ID to what reports it
	for _, id := range builtinRules {
		cited[id] = "br-rationale"
	}
	if s := c.Cfg.Spec; s != nil {
		for _, id := range []string{s.Rules.Citation, s.Rules.Dates, s.Rules.Decisions} {
			if id != "" {
				cited[id] = ConfigFile
			}
		}
	}
	for _, w := range append(append([]WordRule{}, c.Cfg.Words.Banned...), c.Cfg.Words.Required...) {
		cited[w.Rule] = ConfigFile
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
