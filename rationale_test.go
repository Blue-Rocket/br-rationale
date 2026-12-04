package rationale

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// fixture returns a Checker for one of the fixture projects in testdata.
func fixture(t *testing.T, name string) *Checker {
	t.Helper()
	c, err := New(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// copyFixture copies a fixture project, and the projects beside it, into a
// temporary directory, so that a test can break it.
func copyFixture(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	err := filepath.Walk("testdata", func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel("testdata", p)
		dst := filepath.Join(dir, "testdata", rel)
		if info.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile("writing.md")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "writing.md"), guide, 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "testdata", name)
}

func edit(t *testing.T, root, rel, old, new string) {
	t.Helper()
	p := filepath.Join(root, rel)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if old != "" && !strings.Contains(string(data), old) {
		t.Fatalf("%s does not hold %q", rel, old)
	}
	s := string(data) + new
	if old != "" {
		s = strings.Replace(string(data), old, new, 1)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTheFixturesPass(t *testing.T) {
	for _, name := range []string{"cogmerlike", "lendinglike", "trackerlike"} {
		t.Run(name, func(t *testing.T) { CheckTree(t, filepath.Join("testdata", name)) })
	}
}

// A check that cannot fail reads as protection, so each rule is shown to fire,
// and shown to stay quiet inside code.
func TestWordProblemsCatchesEachRule(t *testing.T) {
	c := fixture(t, "cogmerlike")
	cases := []struct {
		name string
		doc  string
		src  string
		want int
	}{
		{"em-dash in prose", "x.md", "One idea — and another.\n", 1},
		{"em-dash in a code span", "x.md", "Write `a — b` there.\n", 0},
		{"em-dash in a fenced block", "x.md", "```\n## D-001 — t\n```\n", 0},
		{"em-dash in an indented block", "x.md", "Text.\n\n    a — b\n", 0},
		{"decision heading", "docs/decisions/D-124-a-title.md", "# D-124 — A title\n", 0},
		{"second dash in a decision heading", "docs/decisions/D-124-a-title.md", "# D-124 — A — title\n", 1},
		{"decision heading outside the log", "x.md", "# D-124 — A title\n", 1},
		{"dash in a table cell", "x.md", "| a | b |\n|---|---|\n| c — d | e |\n", 1},
		{"banned word", "x.md", "It is load-bearing.\n", 1},
		{"banned word, any case", "x.md", "Honestly, no.\n", 1},
		{"banned word in a heading", "x.md", "# Exactly this\n", 1},
		{"banned word in a link", "x.md", "See [a robust thing](http://x).\n", 1},
		{"banned word in a code span", "x.md", "Run `ensure_dir`.\n", 0},
		{"word containing a banned word", "x.md", "Dishonesty and ensurer.\n", 0},
		{"the point as purpose", "x.md", "That is the point.\n", 1},
		{"phrase across a line wrap", "x.md", "It is not\nmerely that.\n", 1},
		{"phrase across a code span", "x.md", "Say not `x` merely.\n", 0},
		{"phrase across paragraphs", "x.md", "Say not\n\nmerely.\n", 0},
		{"the point as a moment", "x.md", "The point at which it fails, the point where it stops.\n", 0},
		{"status label", "x.md", "Note: this.\n", 1},
		{"check mark", "x.md", "Done ✓\n", 1},
		{"arrow", "x.md", "a → b\n", 0},
		{"British spelling", "x.md", "The behaviour of a colleague.\n", 1},
		{"British spelling, recognised", "x.md", "It was recognised.\n", 1},
		{"American spelling", "x.md", "The behavior of a colleague, recognized.\n", 0},
		{"a word that only begins like a British one", "x.md", "An organism, and optimism.\n", 0},
		{"British spelling in code", "x.md", "`behaviour` here.\n", 0},
		{"British spelling in working material", "docs/work/x.md", "The behaviour of a colleague.\n", 0},
		{"judgment word", "x.md", "Chosen deliberately.\n", 1},
		{"judgment word with a marker", "x.md", "Chosen deliberately<!-- writing: not by accident --> here.\n", 0},
		{"marker after a space", "x.md", "It is exactly <!-- writing: a measurement --> 16s.\n", 0},
		{"marker with no reason", "x.md", "Chosen deliberately<!-- writing: --> here.\n", 1},
		{"marker away from its word", "x.md", "Chosen deliberately, then kept<!-- writing: why --> here.\n", 2},
		{"marker on a banned word", "x.md", "It is load-bearing<!-- writing: why -->.\n", 2},
		{"marker in a code span", "x.md", "Chosen deliberately`<!-- writing: why -->`.\n", 1},
		{"other comment", "x.md", "Chosen deliberately<!-- todo -->.\n", 1},
		{"a word the project bans", "x.md", "A developer reads it.\n", 1},
		{"a word the project bans, in code", "x.md", "Run `developer`.\n", 0},
	}
	for _, tc := range cases {
		got := c.WordProblems(tc.doc, []byte(tc.src))
		if len(got) != tc.want {
			t.Errorf("%s: got %d problems %q, want %d", tc.name, len(got), got, tc.want)
		}
	}
}

func TestWordProblemsReportsTheLineAndTheRule(t *testing.T) {
	c := fixture(t, "cogmerlike")
	got := c.WordProblems("x.md", []byte("Fine.\n\nAlso fine.\nNot — fine.\n"))
	if len(got) != 1 || !strings.HasPrefix(got[0], "4: ") || !strings.HasSuffix(got[0], "(W-20)") {
		t.Errorf("got %q, want one W-20 problem on line 4", got)
	}
	got = c.WordProblems("x.md", []byte("A developer.\n"))
	if len(got) != 1 || got[0] != `1: "developer", say user, since a user may not write code (W-01a)` {
		t.Errorf("got %q, want the project's own message and rule", got)
	}
}

func TestRequiredWordsAreReportedWhenAbsent(t *testing.T) {
	cfg, err := Parse([]byte(`{"words": {"required": [{"pattern": "\\bAcme\\b", "message": "a README names the project", "rule": "W-501", "documents": ["README.md"]}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewWithConfig(".", cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.WordProblems("README.md", []byte("Nothing here.\n")); len(got) != 1 || got[0] != "1: a README names the project (W-501)" {
		t.Errorf("got %q", got)
	}
	if got := c.WordProblems("README.md", []byte("Acme does it.\n")); len(got) != 0 {
		t.Errorf("got %q for a README that names it", got)
	}
	if got := c.WordProblems("other.md", []byte("Nothing here.\n")); len(got) != 0 {
		t.Errorf("got %q for a document the rule does not name", got)
	}
}

func TestIsDecorationSeparatesMarksFromTypography(t *testing.T) {
	for _, r := range "✓✔✅❌⚠🚀" {
		if !isDecoration(r) {
			t.Errorf("%q is decoration and was not reported", r)
		}
	}
	for _, r := range "→·§×≤é" {
		if isDecoration(r) {
			t.Errorf("%q is typography and was reported", r)
		}
	}
}

func TestStructureProblemsCatchesEachRule(t *testing.T) {
	c := fixture(t, "cogmerlike")
	spec, patterns, registryDoc := "docs/spec.md", "docs/patterns.md", "docs/registry.md"
	cases := []struct {
		name string
		doc  string
		src  string
		want int
	}{
		{"bold in prose", "x.md", "Some **bold** text.\n", 1},
		{"bold label opening a paragraph", "x.md", "**Where it lives.** In a file.\n", 1},
		{"bold in a code span", "x.md", "Write `**x**` there.\n", 0},
		{"italic", "x.md", "Some *emphasis*.\n", 0},
		{"decision field", "docs/decisions/D-124-t.md", "**Date:** 2026-09-23 · **Status:** active\n\n**Decision.** X.\n", 0},
		{"decision field elsewhere", "x.md", "**Decision.** X.\n", 1},
		{"bold label in the log", "docs/decisions/D-124-t.md", "**Where it lives.** In a file.\n", 1},
		{"open item", "docs/open.md", "**The command fails.** It exits 1.\n", 0},
		{"open item bold mid-paragraph", "docs/open.md", "It **fails**.\n", 1},
		{"open item bold in a list", "docs/open.md", "- **Fails.** Yes.\n", 1},
		{"agent file opening a paragraph", "CLAUDE.md", "**Read the code first.** Always.\n", 0},
		{"agent file opening a list item", "CLAUDE.md", "- **Read the code first.** Always.\n- **Cite only what exists.** Check.\n", 0},
		{"agent file bold mid-sentence", "CLAUDE.md", "Say **user** for someone using it.\n", 1},
		{"agent file bold mid-item", "CLAUDE.md", "- Say **user** for someone using it.\n", 1},
		{"a long open item", "docs/open.md", "**An item.** " + strings.Repeat("Line.\n", 60), 0},
		{"a document title over a short introduction", "x.md", "# T\n\nOne line.\n", 0},
		{"header over one line", "x.md", "Intro.\n\n## T\n\nOne line.\n", 1},
		{"header over four lines", "x.md", "Intro.\n\n## T\n\na\nb\nc\nd\n", 0},
		{"header over a subsection", "x.md", "Intro.\n\n## T\n\n### U\n\na\nb\nc\nd\n", 0},
		{"header over a short list", "x.md", "Intro.\n\n## T\n\n- a\n- b\n", 1},
		{"a second level-1 header over one line", "x.md", "# T\n\na\nb\nc\nd\n\n# U\n\nOne line.\n", 1},
		{"decision heading", "docs/decisions/D-124-t.md", "# D-124 — T\n\n**Date:** 2026-09-23 · **Status:** active\n", 0},
		{"numbered specification heading", spec, "Intro.\n\n## 3.3 No authoritative peer\n\nOne line.\n", 0},
		{"numbered top-level specification heading", spec, "Intro.\n\n# 16\\. Propagation\n\nOne line.\n", 0},
		{"unnumbered specification heading", spec, "Intro.\n\n## No authoritative peer\n\nOne line.\n", 1},
		{"registry heading", registryDoc, "Intro.\n\n### B01: A behavior\n\nIf this changes, it breaks.\n", 0},
		{"registry heading elsewhere", "x.md", "Intro.\n\n### B01: A behavior\n\nIf this changes, it breaks.\n", 1},
		{"date in the specification", spec, "The daemon started on 2026-09-22 and\nis still running today, over\nseveral lines, with no header.\n", 1},
		{"date in a code span in the specification", spec, "Write `2026-09-22` there.\n", 0},
		{"date elsewhere", "x.md", "Run on 2026-09-22.\n", 0},
		{"a decision cited in the specification", spec, "Names collide, so a room is keyed on its id (D-017).\n", 1},
		{"a decision in a code span in the specification", spec, "Write `D-017` there.\n", 0},
		{"a durable record citing working material", "x.md", "Taken from `docs/work/split.md`.\n", 1},
		{"open list citing working material", "docs/open.md", "**Split the log.** See `docs/work/split.md`.\n", 0},
		{"working material with the findings fields", "docs/work/split.md", "# T\n\n**Run:** a\n\n**Result:** b\n", 0},
		{"working material citing itself", "docs/work/split.md", "Also in `docs/work/other.md`.\n", 0},
		{"a general pattern", patterns, "Key on stable identifiers. Names collide.\n", 0},
		{"a pattern citing a decision", patterns, "Key on stable identifiers (D-017).\n", 1},
		{"a pattern naming the project", patterns, "Acme keys on stable identifiers.\n", 1},
		{"a pattern citing a section in backticks", patterns, "Fail open, as `§3.1` says.\n", 1},
		{"a pattern citing a registry entry", patterns, "Fail open, as B01 shows.\n", 1},
		{"a decision elsewhere is fine", "x.md", "As D-017 decides.\n", 0},
		{"a document citing a pattern", "x.md", "As `docs/patterns.md` says.\n", 1},
		{"an open item citing a value", "docs/open.md", "**Fix it.** As `docs/values.md` says.\n", 1},
		{"agent file importing both", "CLAUDE.md", "Read them.\n\n@docs/values.md\n\n@docs/patterns.md\n", 0},
		{"the values document naming itself", "docs/values.md", "# Values\n\nThis file, values.md, holds them.\n", 0},
	}
	for _, tc := range cases {
		if got := c.StructureProblems(tc.doc, []byte(tc.src)); len(got) != tc.want {
			t.Errorf("%s: got %d problems %q, want %d", tc.name, len(got), got, tc.want)
		}
	}
}

func TestDecisionProblemsCatchesEachRule(t *testing.T) {
	c := fixture(t, "cogmerlike")
	// Built at run time, so that the rule index check does not read these samples
	// as rules this package enforces.
	rule := "W-"
	names := map[string]bool{rule + "42": true, "Enforcement": true}
	date := "**Date:** 2026-09-23 · **Status:** active · **Areas:** rooms, sync\n\n"
	areas := map[string]bool{"rooms": true, "sync": true}
	basis := "**Basis.**\n- A fact. `84a0751:docs/x-findings.md`, \"Why it went\".\n- Another, over\n  two lines. D-001 (Go).\n\n"
	complete := date + "**Decision.** x\n\n" + basis + "**Rejected.** y\n\n**Revisit when** z.\n"
	tombstone := "**Status:** withdrawn 2026-09-20. Replaced by D-126\n(words).\n"
	// The decision that replaced the tombstone's, which holds the reason.
	replacement := "\n\n# D-126 — R\n\n" + complete
	cases := []struct {
		name  string
		entry string
		want  []string
	}{
		{"complete", "# D-124 — T\n\n" + complete, nil},
		{"complete, with Limits", "# D-124 — T\n\n" + strings.Replace(complete, "**Revisit when**", "**Limits.** Some.\n\n**Revisit when**", 1), nil},
		{"no Areas", "# D-124 — T\n\n" + strings.Replace(complete, " · **Areas:** rooms, sync", "", 1), []string{"D-124 has no **Areas:** on its **Date:** line"}},
		{"an area the areas file does not list", "# D-124 — T\n\n" + strings.Replace(complete, "rooms, sync", "rooms, elsewhere", 1), []string{"D-124 names the area \"elsewhere\""}},
		{"not built", "# D-124 — T\n\n" + strings.Replace(complete, "active", "not built", 1), nil},
		{"no Revisit when", "# D-124 — T\n\n" + strings.Replace(complete, "\n\n**Revisit when** z.", "", 1), nil},
		{"no Rejected", "# D-124 — T\n\n" + strings.Replace(complete, "**Rejected.** y\n\n", "", 1), nil},
		{"no extra field", "# D-124 — T\n\n" + strings.Replace(complete, basis, "", 1), nil},
		{"only a Decision", "# D-124 — T\n\n" + date + "**Decision.** x\n", nil},
		{"no Decision", "# D-124 — T\n\n" + date + "**Rejected.** y\n", []string{"D-124 has no **Decision.**"}},
		{"an extra field with no list", "# D-124 — T\n\n" + strings.Replace(complete, basis, "**Basis.** It is so.\n\n", 1), []string{"D-124 has **Basis.** with no list of facts under it (W-501)"}},
		{"an extra field out of order", "# D-124 — T\n\n" + strings.Replace(strings.Replace(complete, basis, "", 1), "**Revisit when** z.", "**Revisit when** z.\n\n"+basis, 1), []string{"D-124 has **Basis.** out of order"}},
		{"superseded status", "# D-124 — T\n\n" + strings.Replace(complete, "active", "superseded by D-126", 1), []string{"D-124 has no **Date:** line whose status"}},
		{"a date that is not one", "# D-124 — T\n\n" + strings.Replace(complete, "2026-09-23", "d", 1), []string{"D-124 has no **Date:** line whose status"}},
		{"out of order", "# D-124 — T\n\n" + strings.Replace(complete, "**Revisit when** z.", "**Revisit when** z.\n\n**Decision.** Again.", 1), []string{"D-124 has **Decision.** out of order"}},
		{"a field only in a code block", "# D-124 — T\n\n" + strings.Replace(complete, "**Decision.** x\n\n", "```\n**Decision.** x\n```\n\n", 1), []string{"D-124 has no **Decision.**"}},
		{"an item with no source", "# D-124 — T\n\n" + strings.Replace(complete, "D-001 (Go).", "It is so.", 1), []string{"D-124 has a basis item with no source: \"Another, over"}},
		{"an item citing a registry entry", "# D-124 — T\n\n" + strings.Replace(complete, "D-001 (Go).", "B01 (stdout).", 1), nil},
		{"an item citing a section", "# D-124 — T\n\n" + strings.Replace(complete, "D-001 (Go).", "§1.1 (reading).", 1), nil},
		{"history word", "# D-124 — T\n\n" + strings.Replace(complete, "**Decision.** x", "**Decision.** It stays as it is.", 1), []string{"D-124 says \"stays\""}},
		{"history word in code", "# D-124 — T\n\n" + strings.Replace(complete, "**Decision.** x", "**Decision.** Run `stays`.", 1), nil},
		{"Limits pointing at the open list", "# D-124 — T\n\n" + strings.Replace(complete, "**Revisit when**", "**Limits.** Three questions are open in `docs/open.md`.\n\n**Revisit when**", 1), []string{"D-124 points to open work"}},
		{"Limits pointing at a tracker task", "# D-124 — T\n\n" + strings.Replace(complete, "**Revisit when**", "**Limits.** Tracked in https://app.clickup.com/t/86abc123.\n\n**Revisit when**", 1), []string{"D-124 points to open work"}},
		{"Limits pointing at working material", "# D-124 — T\n\n" + strings.Replace(complete, "**Revisit when**", "**Limits.** Detail in `docs/work/split.md`.\n\n**Revisit when**", 1), []string{"D-124 points to open work"}},
		{"Limits stating scope", "# D-124 — T\n\n" + strings.Replace(complete, "**Revisit when**", "**Limits.** It does not decide whether stop restarts the daemon.\n\n**Revisit when**", 1), nil},

		{"tombstone", "# D-076 — T\n\n" + tombstone + replacement, nil},
		{"tombstone with more", "# D-076 — T\n\n" + tombstone + "\nMore history.\n" + replacement, []string{"D-076 is a tombstone and has more"}},
		{"tombstone with a Why", "# D-076 — T\n\n**Status:** withdrawn 2026-09-20. Replaced by D-126 (words). Why: `05f89c4`.\n" + replacement, []string{"D-076 is a tombstone whose status line"}},
		{"replacement with no Rejected", "# D-076 — T\n\n" + tombstone + strings.Replace(replacement, "**Rejected.** y\n\n", "", 1), []string{"D-076 is replaced by D-126, which has no **Rejected.**"}},
		{"replacement missing", "# D-076 — T\n\n" + tombstone, []string{"D-076 is replaced by D-126, which has no **Rejected.**"}},
		{"moved to a rule", "# D-128 — T\n\n**Status:** moved 2026-09-25 to `docs/writing.md`, " + rule + "42\n(evidence is cited).\n", nil},
		{"moved to the shared guide", "# D-128 — T\n\n**Status:** moved 2026-09-25 to `../../writing.md`, " + rule + "42 (evidence is cited).\n", nil},
		{"moved to a section", "# D-124 — T\n\n**Status:** moved 2026-09-25 to `docs/writing.md`, \"Enforcement\".\n", nil},
		{"moved to a file that holds no rules", "# D-124 — T\n\n**Status:** moved 2026-09-25 to `docs/other.md`, \"Enforcement\".\n", []string{"D-124 moved to `docs/other.md`, which is not a rules file"}},
		{"moved to a missing rule", "# D-124 — T\n\n**Status:** moved 2026-09-25 to `docs/writing.md`, " + rule + "99 (x).\n", []string{"D-124 moved to " + rule + "99"}},
		{"moved to a missing section", "# D-124 — T\n\n**Status:** moved 2026-09-25 to `docs/writing.md`, \"Elsewhere\".\n", []string{"D-124 moved to \"Elsewhere\""}},
		{"removed as a plan", "# D-002 — T\n\n**Status:** removed 2026-09-29: a plan for the work, not a decision\nabout the system (" + rule + "53).\n", nil},
		{"removed without its reason", "# D-002 — T\n\n**Status:** removed 2026-09-29.\n", []string{"D-002 is a removed tombstone without"}},
		{"removed with more", "# D-002 — T\n\n**Status:** removed 2026-09-29: a plan for the work, not a decision about the system (" + rule + "53).\n\nMore.\n", []string{"D-002 is a tombstone and has more"}},
		{"moved with more", "# D-124 — T\n\n**Status:** moved 2026-09-25 to `docs/writing.md`, \"Enforcement\".\n\nMore.\n", []string{"D-124 is a tombstone and has more"}},
	}
	for _, tc := range cases {
		got := c.DecisionProblems("# Log\n\n"+tc.entry, names, areas)
		if len(got) != len(tc.want) {
			t.Errorf("%s: got %q, want %d problems", tc.name, got, len(tc.want))
			continue
		}
		for i, w := range tc.want {
			if !strings.HasPrefix(got[i], w) {
				t.Errorf("%s: got %q, want it to start %q", tc.name, got[i], w)
			}
		}
	}
}

func TestDecisionProblemsUseTheProjectsPrefix(t *testing.T) {
	c := fixture(t, "lendinglike")
	log := "# Log\n\n# L-001 — T\n\n**Status:** withdrawn 2026-09-20. Replaced by L-002 (words).\n\n" +
		"# L-002 — R\n\n**Date:** 2026-09-23 · **Status:** active · **Areas:** anything\n\n**Decision.** x\n\n**Rejected.** y\n\n" +
		"# L-003 — S\n\n**Date:** 2026-09-23 · **Status:** active · **Areas:** lending\n\n**Rejected.** y\n"
	got := c.DecisionProblems(log, nil, nil)
	if len(got) != 1 || !strings.HasPrefix(got[0], "L-003 has no **Decision.**") {
		t.Errorf("got %q, want only L-003's missing Decision", got)
	}
}

func TestAreasEachSayWhatTheyCover(t *testing.T) {
	cases := []struct {
		name     string
		src      string
		wantArea string
		problems int
	}{
		{"described", "| Area | What |\n|---|---|\n| rooms | what a room is |\n", "rooms", 0},
		{"no description", "| rooms | |\n", "rooms", 1},
		{"no second column", "| rooms |\n", "rooms", 1},
	}
	for _, tc := range cases {
		areas, problems := ParseAreas("areas.md", tc.src)
		if !areas[tc.wantArea] || len(problems) != tc.problems {
			t.Errorf("%s: got areas %v and problems %q", tc.name, areas, problems)
		}
	}
}

func TestFileNameProblemsCatchEachKind(t *testing.T) {
	root := copyFixture(t, "cogmerlike")
	dir := filepath.Join(root, "docs", "decisions")
	write := func(name, src string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("D-006-wrong-slug.md", "# D-006 — The right slug\n")
	write("D-007-two.md", "# D-007 — Two\n\n# D-008 — Three\n")
	write("D-009-the-heading-of-another.md", "# D-010 — The heading of another\n")
	write("D-001-a-second-file.md", "# D-001 — A second file\n")
	c, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	files, err := c.DecisionFiles()
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.FileNameProblems(files)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"docs/decisions/D-001-the-parser-reads-the-config-at-startup.md and docs/decisions/D-001-a-second-file.md both hold D-001",
		"docs/decisions/D-006-wrong-slug.md should be named docs/decisions/D-006-the-right-slug.md, for its title",
		"docs/decisions/D-007-two.md holds 2 decision headings, and a file holds one",
		"docs/decisions/D-009-the-heading-of-another.md holds the heading of D-010",
	}
	sort.Strings(got)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if s := DecisionSlug("`stop` finds a daemon by the addresses it holds, and the user's key"); s != "stop-finds-a-daemon-by-the-addresses-it-holds-and-the-users" {
		t.Errorf("DecisionSlug gave %q", s)
	}
}

func TestCitationProblemsCatchesEachKind(t *testing.T) {
	c := fixture(t, "cogmerlike")
	sections := SpecSections("# 3\\. Principles\n\n## 3.1 First\n\n# 36\\. Task\n\n1. One\n2. Two\n\n```\n# 99\\. Fenced\n```\n")
	for _, want := range []string{"3", "3.1", "36", "36.1", "36.2"} {
		if !sections[want] {
			t.Errorf("SpecSections missed §%s", want)
		}
	}
	if sections["99"] {
		t.Error("SpecSections read a heading inside a code block")
	}
	targets := &Targets{
		Decisions: map[string]bool{"D-001": true},
		Sections:  sections,
		Registry:  map[string]map[string]bool{"behavior registry": {"B01": true}},
		Committed: func(ref string) bool { return ref == "84a0751:docs/a.md" },
	}
	cases := []struct {
		src  string
		want int
	}{
		{"See D-001 (Go) and §3.1 (do no harm) and B01.", 0},
		{"See D-002.", 1},
		{"See §3.2.", 1},
		{"See §36.2 and §36.3.", 1},
		{"See B02.", 1},
		{"D-0012 and XB01 and ED-001 are not citations.", 0},
		{"See `84a0751:docs/a.md`.", 0},
		{"See `84a0751:docs/b.md`.", 1},
		{"Run `git show 84a0751` and read docs/a.md.", 0},
		{"Line one.\nSee D-002 and §9.\nSee B03.", 3},
	}
	for _, tc := range cases {
		if got := c.CitationProblems(tc.src, targets); len(got) != tc.want {
			t.Errorf("%q: got %d problems %q, want %d", tc.src, len(got), got, tc.want)
		}
	}
	got := c.CitationProblems("Line one.\nSee B03 and D-002.\n", targets)
	want := []string{"2: cites D-002, which has no file in docs/decisions/ (W-09)", "2: cites B03, which is not in the behavior registry (W-09)"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestExternalCitationsCatchEachKind(t *testing.T) {
	c := fixture(t, "lendinglike")
	targets, notes, err := c.LoadTargets()
	if err != nil || len(notes) > 0 {
		t.Fatalf("LoadTargets: %v %q", err, notes)
	}
	cases := []struct {
		src  string
		want []string
	}{
		{"L-001 and public D-001 and public\nD-002.", nil},
		{"Public D-001 opens the sentence.", nil},
		{"See L-009.", []string{"1: cites L-009, which has no file in docs/decisions/ (W-09)"}},
		{"See public D-009.", []string{"1: cites public D-009, which has no file in ../publiclike/docs/decisions/ (W-09)"}},
		{"See D-001.", []string{"1: cites D-001 without naming its set; write public D-001 (W-09)"}},
		{"See D-0012 and HD-001.", nil},
	}
	for _, tc := range cases {
		if got := c.CitationProblems(tc.src, targets); fmt.Sprint(got) != fmt.Sprint(tc.want) {
			t.Errorf("%q: got %q, want %q", tc.src, got, tc.want)
		}
	}
	if got := c.ExplanationCitations([]byte("As public D-001 says, and L-002.\n")); fmt.Sprint(got) != fmt.Sprint([]string{"1: L-002", "1: public D-001"}) {
		t.Errorf("ExplanationCitations = %q", got)
	}
}

func TestAnAbsentExternalSetFailsUnlessOptional(t *testing.T) {
	root := copyFixture(t, "lendinglike")
	if err := os.RemoveAll(filepath.Join(filepath.Dir(root), "publiclike")); err != nil {
		t.Fatal(err)
	}
	c, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.LoadTargets(); err == nil || !strings.Contains(err.Error(), "public D-") {
		t.Errorf("LoadTargets with no checkout gave %v, want an error naming the set", err)
	}
	c.Cfg.External[0].Optional = true
	c, _ = NewWithConfig(root, c.Cfg)
	targets, notes, err := c.LoadTargets()
	if err != nil || len(notes) != 1 {
		t.Fatalf("an optional set gave %v and notes %q", err, notes)
	}
	if got := c.CitationProblems("See public D-009 and D-001.", targets); len(got) != 1 || !strings.Contains(got[0], "without naming its set") {
		t.Errorf("got %q, want only the bare citation reported", got)
	}
}

func TestExplanationCitationsCatchesEachKind(t *testing.T) {
	c := fixture(t, "cogmerlike")
	got := c.ExplanationCitations([]byte("The header check (D-087) holds.\nSee §25 and `B09`.\nNothing here.\n"))
	want := []string{"1: D-087", "2: §25", "2: B09"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("ExplanationCitations = %q, want %q", got, want)
	}
}

func TestQuoteLineFindsQuotesAcrossWraps(t *testing.T) {
	src := "# Title\n\nThe daemon reads the\nconfig at startup.\n\nIt holds   two ports.\n"
	cases := []struct {
		quote string
		want  int
	}{
		{"The daemon reads the config", 3},
		{"the\nconfig at startup", 3},
		{"config at startup.", 4},
		{"holds two ports", 6},
		{"The daemon reads a config", 0},
		{"the daemon reads the config", 0},
		{"   ", 0},
	}
	for _, tc := range cases {
		if got := QuoteLine(src, tc.quote); got != tc.want {
			t.Errorf("QuoteLine(%q) = %d, want %d", tc.quote, got, tc.want)
		}
	}
	if got := QuoteLine("\n\n  Leading space.\n", "Leading space."); got != 3 {
		t.Errorf("a document starting with whitespace put the quote on line %d, want 3", got)
	}
}

// Each whole-project check is shown to fail on a fixture broken for it.
func TestTreeChecksFailOnABrokenFixture(t *testing.T) {
	cases := []struct {
		name      string
		rel, old  string
		new       string
		check     func(c *Checker) ([]string, error)
		wantFirst string
	}{
		{"a word", "README.md", "", "\nIt is robust.\n", (*Checker).WritingProblems, `README.md:8: "robust" (W-23)`},
		{"a rewritten document still listed", "docs/old.md", "A robust document — not yet rewritten.", "A document.", (*Checker).WritingProblems, "docs/old.md now follows the writing rules"},
		{"a citation", "README.md", "", "\nSee D-404 (nothing).\n", func(c *Checker) ([]string, error) { p, _, err := c.AllCitationProblems(); return p, err }, "README.md:8: cites D-404, which has no file in docs/decisions/ (W-09)"},
		{"a decision", "docs/decisions/D-003-the-config-is-served-as-it-is-written.md", "**Areas:** config, project", "**Areas:** config, elsewhere", (*Checker).AllDecisionProblems, `D-003 names the area "elsewhere", which docs/decisions/areas.md does not list (W-30)`},
		{"an area", "docs/decisions/areas.md", "| project | what acme is for |", "| project | |", (*Checker).AllDecisionProblems, "docs/decisions/areas.md lists project with no description of what it covers"},
		{"a rule marked judgment", "docs/writing.md", "| <a id=\"index-w-500\"></a>[W-500](#w-500) | a behavior's reliance starts with what breaks | checked |", "| <a id=\"index-w-500\"></a>[W-500](#w-500) | a behavior's reliance starts with what breaks | judgment |", (*Checker).RuleIndexProblems, "checks/reliance_test.go.txt reports W-500, which docs/writing.md marks judgment; mark it checked"},
		{"a rule checked by nothing", "docs/writing.md", "| <a id=\"index-w-500\"></a>[W-500](#w-500) |", "| <a id=\"index-w-502\"></a>[W-502](#w-502) |", (*Checker).RuleIndexProblems, "docs/writing.md indexes W-502 but has no paragraph starting \"W-502.\""},
		{"an extra field's rule indexed nowhere", "docs/writing.md", "| <a id=\"index-w-501\"></a>[W-501](#w-501) | a decision's **Basis.** lists facts, each with a source | checked |\n", "", (*Checker).RuleIndexProblems, "rationale.json reports W-501, which no rules file indexes"},
		{"an index entry without a link", "docs/writing.md", "| <a id=\"index-w-500\"></a>[W-500](#w-500) |", "| <a id=\"index-w-500\"></a>W-500 |", (*Checker).RuleIndexProblems, "docs/writing.md indexes W-500 without a link to its rule; write [W-500](#w-500)"},
		{"an index entry linked elsewhere", "docs/writing.md", "| <a id=\"index-w-500\"></a>[W-500](#w-500) |", "| <a id=\"index-w-500\"></a>[W-500](#w-501) |", (*Checker).RuleIndexProblems, "docs/writing.md links W-500 to #w-501; link it to #w-500"},
		{"an index entry no rule can link back to", "docs/writing.md", "| <a id=\"index-w-500\"></a>[W-500](#w-500) |", "| [W-500](#w-500) |", (*Checker).RuleIndexProblems, "docs/writing.md gives the index entry for W-500 no anchor for its rule to link back to"},
		{"a rule without its anchor", "docs/writing.md", "<a id=\"w-500\" href=\"#index-w-500\">↑ index</a>\n\n", "", (*Checker).RuleIndexProblems, "docs/writing.md has no anchor for W-500"},
		{"a rule that does not link back", "docs/writing.md", "<a id=\"w-500\" href=\"#index-w-500\">↑ index</a>", "<a id=\"w-500\"></a>", (*Checker).RuleIndexProblems, "docs/writing.md has the anchor \"w-500\", but not as <a id=\"w-500\" href=\"#index-w-500\">↑ index</a>"},
		{"a rule that links back elsewhere", "docs/writing.md", "<a id=\"w-500\" href=\"#index-w-500\">↑ index</a>", "<a id=\"w-500\" href=\"#index-w-501\">↑ index</a>", (*Checker).RuleIndexProblems, "docs/writing.md has the anchor \"w-500\", but not as"},
		{"an anchor run into its rule", "docs/writing.md", "<a id=\"w-500\" href=\"#index-w-500\">↑ index</a>\n\n", "<a id=\"w-500\" href=\"#index-w-500\">↑ index</a>\n", (*Checker).RuleIndexProblems, "docs/writing.md has the anchor \"w-500\", but not as"},
		{"an anchor given twice", "docs/writing.md", "", "\n<a id=\"w-500\"></a>\n", (*Checker).RuleIndexProblems, "docs/writing.md has the anchor \"w-500\" 2 times"},
		{"a rule indexed twice", "docs/writing.md", "| <a id=\"index-w-01a\"></a>[W-01a](#w-01a) |", "| <a id=\"index-w-09\"></a>[W-09](#w-09) |", (*Checker).RuleIndexProblems, "../../writing.md and docs/writing.md both index W-09"},
		{"an explanation", "docs/explanations/startup.md", "", "\nAs D-001 decides.\n", (*Checker).ExplanationProblems, "docs/explanations/startup.md:7: D-001: an explanation cites nothing; say what the cited entry holds instead (W-65)"},
	}
	for _, tc := range cases {
		root := copyFixture(t, "cogmerlike")
		c, err := New(root)
		if err != nil {
			t.Fatal(err)
		}
		if p, err := tc.check(c); err != nil || len(p) != 0 {
			t.Fatalf("%s: the fixture fails before it is broken: %v %q", tc.name, err, p)
		}
		edit(t, root, tc.rel, tc.old, tc.new)
		got, err := tc.check(c)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if len(got) == 0 || !strings.HasPrefix(got[0], tc.wantFirst) {
			t.Errorf("%s: got %q, want a first problem starting %q", tc.name, got, tc.wantFirst)
		}
	}
}

// git gives a tree the same hash TreeHash does, so a record written from git's
// answer matches the directory on disk.
func TestTreeHashMatchesGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	files := map[string]string{
		"writing.md":           "# Writing\n",
		"skills/a/SKILL.md":    "a\n",
		"skills/a-b/SKILL.md":  "ab\n",
		"skills.md":            "s\n",
		"hooks/run.sh":         "#!/bin/sh\n",
		"testdata/x/y/deep.md": "",
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(filepath.Join(dir, "hooks/run.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../writing.md", filepath.Join(dir, "skills", "link.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	run("add", "-A")
	want := run("write-tree")
	got, err := TreeHash(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("TreeHash = %s, git write-tree = %s", got, want)
	}
}

func TestSyncProblemsNoticeAnEdit(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "rationale")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "writing.md"), []byte("# Writing\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tree, err := TreeHash(sub)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &Config{Subtree: &Subtree{Dir: "rationale", Record: "rationale.sync"}}
	c, _ := NewWithConfig(root, cfg)
	if got, _ := c.SyncProblems(); len(got) != 1 || !strings.Contains(got[0], "is missing") {
		t.Errorf("with no record, got %q", got)
	}
	record := fmt.Sprintf("commit %s\ntree %s\n", strings.Repeat("a", 40), tree)
	if err := os.WriteFile(filepath.Join(root, "rationale.sync"), []byte(record), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := c.SyncProblems(); err != nil || len(got) != 0 {
		t.Errorf("with a matching record, got %q %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(sub, "writing.md"), []byte("# Writing, edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.SyncProblems(); len(got) != 1 || !strings.Contains(got[0], "it was edited here") {
		t.Errorf("after an edit, got %q", got)
	}
}

func TestGlobMatchesSegments(t *testing.T) {
	cases := []struct {
		pattern, name string
		want          bool
	}{
		{"*.md", "README.md", true},
		{"*.md", "docs/a.md", false},
		{"docs/*.md", "docs/a.md", true},
		{"plugin/**/*.md", "plugin/a.md", true},
		{"plugin/**/*.md", "plugin/commands/x/a.md", true},
		{"plugin/**/*.md", "other/a.md", false},
		{"scripts/*", "scripts/release.sh", true},
	}
	for _, tc := range cases {
		if got := globMatch(tc.pattern, tc.name); got != tc.want {
			t.Errorf("globMatch(%q, %q) = %v", tc.pattern, tc.name, got)
		}
	}
	for _, tc := range []struct {
		dir  string
		want bool
	}{{"plugin", true}, {"plugin/commands", true}, {"docs", true}, {"docs/decisions", false}, {"bin", false}} {
		if got := anyCouldMatch([]string{"docs/*.md", "plugin/**/*.md"}, tc.dir); got != tc.want {
			t.Errorf("anyCouldMatch(%q) = %v", tc.dir, got)
		}
	}
}

func TestParseRefusesAnIncompleteConfiguration(t *testing.T) {
	for _, src := range []string{
		`{"decisions": {"prefix": "D-"}}`,
		`{"external_decisions": [{"cite_as": "public D-"}]}`,
		`{"registries": [{"name": "r", "cite": "("}]}`,
		`{"words": {"banned": [{"pattern": "x", "message": "m"}]}}`,
		`{"subtree": {"dir": "rationale"}}`,
		`{"decisions": {"prefix": "D-", "dir": "d", "extra_fields": [{"name": "Basis.", "after": "Decision."}]}}`,
		`{"decisions": {"prefix": "D-", "dir": "d", "extra_fields": [{"name": "Rejected.", "after": "Decision.", "rule": "W-501"}]}}`,
		`{"decisions": {"prefix": "D-", "dir": "d", "extra_fields": [{"name": "Basis.", "after": "Elsewhere.", "rule": "W-501"}]}}`,
		`{"unknown": true}`,
	} {
		if _, err := Parse([]byte(src)); err == nil {
			t.Errorf("Parse(%s) accepted it", src)
		}
	}
}

// The list of rules this package reports is the list its sources cite, so the
// rule index check holds every project to the checks that exist.
func TestBuiltinRulesAreTheRulesTheSourcesReport(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	cited := map[string]bool{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "rules.go" {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range RulesCitedIn(string(src)) {
			cited[id] = true
		}
	}
	listed := map[string]bool{}
	for _, id := range builtinRules {
		listed[id] = true
		if !cited[id] {
			t.Errorf("builtinRules lists %s, which no check reports", id)
		}
	}
	for id := range cited {
		if !listed[id] {
			t.Errorf("a check reports %s, which builtinRules does not list", id)
		}
	}
}

// br-rationale follows its own rules.
func TestThisRepositoryFollowsItsRules(t *testing.T) {
	CheckTree(t, ".")
}

// On Windows a checkout keeps no executable bit, so a file is taken as
// executable by its "#!", and the sync check still hashes the launcher as git
// holds it.
func TestExecutableFollowsTheBitOrOnWindowsTheShebang(t *testing.T) {
	cases := []struct {
		goos string
		mode os.FileMode
		data string
		want bool
	}{
		{"linux", 0o755, "#!/bin/sh\n", true},
		{"linux", 0o644, "#!/bin/sh\n", false},
		{"darwin", 0o755, "# Writing\n", true},
		{"windows", 0o666, "#!/bin/sh\n", true},
		{"windows", 0o666, "# Writing\n", false},
	}
	for _, tc := range cases {
		if got := executable(tc.goos, tc.mode, []byte(tc.data)); got != tc.want {
			t.Errorf("executable(%s, %v, %q) = %v", tc.goos, tc.mode, tc.data, got)
		}
	}
}

// The launcher downloads the build VERSION names and runs it only when
// checksums.txt gives its hash, so a checksums.txt written for another version
// leaves every project unable to run the command.
func TestVersionAndChecksumsNameTheSameRelease(t *testing.T) {
	v, err := os.ReadFile("VERSION")
	if err != nil {
		t.Fatal(err)
	}
	version := strings.TrimSpace(string(v))
	sums, err := os.ReadFile("checksums.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sums), "Generated by scripts/release.sh for v"+version+",") {
		t.Errorf("checksums.txt was not generated for v%s", version)
	}
	want := map[string]bool{}
	for _, target := range []string{"linux_amd64", "linux_arm64", "darwin_amd64", "darwin_arm64", "windows_amd64.exe"} {
		want["rationale_"+version+"_"+target] = true
	}
	line := regexp.MustCompile(`^[0-9a-f]{64}  (\S+)$`)
	for _, l := range strings.Split(strings.TrimSpace(string(sums)), "\n") {
		if strings.HasPrefix(l, "#") {
			continue
		}
		m := line.FindStringSubmatch(l)
		switch {
		case m == nil:
			t.Errorf("checksums.txt holds %q, which is not \"<sha256>  <build>\"", l)
		case !want[m[1]]:
			t.Errorf("checksums.txt names %s, which is not a build of v%s", m[1], version)
		default:
			delete(want, m[1])
		}
	}
	for name := range want {
		t.Errorf("checksums.txt has no hash for %s", name)
	}
}

// checksums.txt authorizes the release builds, so they must be reproducible from
// the commit, which holds only when every release is built with the one toolchain
// go.mod pins: scripts/release.sh names it and refuses any other.
func TestReleaseBuildsWithTheToolchainGoModPins(t *testing.T) {
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile("scripts/release.sh")
	if err != nil {
		t.Fatal(err)
	}
	pinned := regexp.MustCompile(`(?m)^toolchain (go\d+\.\d+\.\d+)$`).FindSubmatch(mod)
	named := regexp.MustCompile(`(?m)^toolchain=(\S+)$`).FindSubmatch(script)
	switch {
	case pinned == nil:
		t.Fatal("go.mod pins no exact toolchain, such as toolchain go1.27.4")
	case named == nil:
		t.Fatal("scripts/release.sh names no toolchain=<version>")
	case string(pinned[1]) != string(named[1]):
		t.Fatalf("go.mod pins %s, and scripts/release.sh builds with %s", pinned[1], named[1])
	}
}

// A field the template does not define is bold that W-14 reports, unless the
// project's configuration adds it.
func TestAnExtraDecisionFieldIsBoldOnlyWhereConfigured(t *testing.T) {
	src := []byte("# D-001 — T\n\n**Date:** 2026-09-20 · **Status:** active · **Areas:** config\n\n**Decision.** x\n\n**Basis.**\n- D-001 (T).\n")
	doc := "docs/decisions/D-001-t.md"
	if got := fixture(t, "cogmerlike").StructureProblems(doc, src); len(got) != 0 {
		t.Errorf("with Basis. configured, got %q", got)
	}
	c := fixture(t, "lendinglike")
	got := c.StructureProblems("docs/decisions/L-001-t.md", src)
	if len(got) != 1 || !strings.Contains(got[0], `bold "Basis."`) {
		t.Errorf("with no extra field configured, got %q", got)
	}
}
