package rationale

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

// The functions a project's test calls with the project's root. Each loads
// rationale.json from the root and reports every problem with t.Error.

func load(t testing.TB, root string, opts []Option) *Checker {
	t.Helper()
	c, err := New(root, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func report(t testing.TB, problems []string, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// CheckTree runs every check as a subtest: writing, citations, decisions, rules,
// explanations, map and sync.
func CheckTree(t *testing.T, root string, opts ...Option) {
	t.Run("writing", func(t *testing.T) { CheckWriting(t, root, opts...) })
	t.Run("citations", func(t *testing.T) { CheckCitations(t, root, opts...) })
	t.Run("decisions", func(t *testing.T) { CheckDecisions(t, root, opts...) })
	t.Run("rules", func(t *testing.T) { CheckRuleIndex(t, root, opts...) })
	t.Run("explanations", func(t *testing.T) { CheckExplanations(t, root, opts...) })
	t.Run("map", func(t *testing.T) { CheckDocumentsMap(t, root, opts...) })
	t.Run("sync", func(t *testing.T) { CheckSync(t, root, opts...) })
}

// CheckWriting checks the words, marks and structure of every document.
func CheckWriting(t testing.TB, root string, opts ...Option) {
	t.Helper()
	p, err := load(t, root, opts).WritingProblems()
	report(t, p, err)
}

// CheckCitations checks that every citation names something that exists.
func CheckCitations(t testing.TB, root string, opts ...Option) {
	t.Helper()
	p, notes, err := load(t, root, opts).AllCitationProblems()
	for _, n := range notes {
		t.Log(n)
	}
	report(t, p, err)
}

// CheckDecisions checks every decision against the template, and each file's name.
func CheckDecisions(t testing.TB, root string, opts ...Option) {
	t.Helper()
	p, err := load(t, root, opts).AllDecisionProblems()
	report(t, p, err)
}

// CheckRuleIndex checks that the rule indexes and the checks agree.
func CheckRuleIndex(t testing.TB, root string, opts ...Option) {
	t.Helper()
	p, err := load(t, root, opts).RuleIndexProblems()
	report(t, p, err)
}

// CheckExplanations checks that no explanation cites anything.
func CheckExplanations(t testing.TB, root string, opts ...Option) {
	t.Helper()
	p, err := load(t, root, opts).ExplanationProblems()
	report(t, p, err)
}

// CheckDocumentsMap checks that the agent instructions show the documents map.
func CheckDocumentsMap(t testing.TB, root string, opts ...Option) {
	t.Helper()
	p, err := load(t, root, opts).MapProblems()
	report(t, p, err)
}

// CheckSync checks that the subtree directory is the tree of the br-rationale
// commit the record names. It skips under -short, so that an edit to the subtree
// can be committed and then sent back before the whole suite runs.
func CheckSync(t testing.TB, root string, opts ...Option) {
	t.Helper()
	if testing.Short() {
		t.Skip("the sync check runs only in the whole suite")
	}
	p, err := load(t, root, opts).SyncProblems()
	report(t, p, err)
}

// ReviewDocuments runs every word and structure check on the documents named in
// WRITING_REVIEW, a comma-separated list relative to the root, whether or not
// they are exempt, so that a document can be checked while it is rewritten. It
// skips when WRITING_REVIEW is unset.
func ReviewDocuments(t testing.TB, root string, opts ...Option) {
	t.Helper()
	docs := os.Getenv("WRITING_REVIEW")
	if docs == "" {
		t.Skip("set WRITING_REVIEW to a comma-separated list of documents")
	}
	c := load(t, root, opts)
	for _, doc := range strings.Split(docs, ",") {
		doc = strings.TrimSpace(doc)
		src, err := c.read(doc)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range c.DocumentProblems(doc, src) {
			t.Errorf("%s:%s", doc, p)
		}
	}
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

// VerifyFindings reads the findings in the JSON file WRITING_FINDINGS names and
// keeps only those whose quote appears in the named file, adding its line. It
// writes the kept findings to the same path with ".verified" appended, and fails
// listing every finding it dropped. A file is named from the root, or by an
// absolute path for a commit message saved elsewhere. It skips when
// WRITING_FINDINGS is unset.
func VerifyFindings(t testing.TB, root string) {
	t.Helper()
	path := os.Getenv("WRITING_FINDINGS")
	if path == "" {
		t.Skip("set WRITING_FINDINGS to a JSON file of review findings")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var findings []Finding
	if err := json.Unmarshal(data, &findings); err != nil {
		t.Fatalf("%s is not a JSON array of findings: %v", path, err)
	}
	var kept []Finding
	for _, f := range findings {
		name := f.File
		if !filepath.IsAbs(name) {
			name = filepath.Join(root, name)
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Errorf("dropped: %s does not exist (quote %q)", f.File, f.Quote)
			continue
		}
		line := QuoteLine(string(src), f.Quote)
		if line == 0 {
			t.Errorf("dropped: %s does not contain %q", f.File, f.Quote)
			continue
		}
		f.Line = line
		kept = append(kept, f)
	}
	out, err := json.MarshalIndent(kept, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".verified", out, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("kept %d of %d findings in %s.verified", len(kept), len(findings), path)
}

// QuoteLine returns the line of src on which quote starts, or 0 if src does not
// contain it. Runs of whitespace match each other, so a quote may cross a line
// wrap; nothing else is loosened.
func QuoteLine(src, quote string) int {
	q := collapseSpace(quote)
	if q.text == "" {
		return 0
	}
	s := collapseSpace(src)
	i := strings.Index(s.text, q.text)
	if i < 0 {
		return 0
	}
	return strings.Count(src[:s.offsets[i]], "\n") + 1
}

type collapsed struct {
	text    string
	offsets []int // offset in the original of each byte of text
}

func collapseSpace(s string) collapsed {
	var b strings.Builder
	var offsets []int
	space := false
	for i, r := range strings.TrimSpace(s) {
		if unicode.IsSpace(r) {
			space = true
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
			offsets = append(offsets, i)
		}
		space = false
		start := b.Len()
		b.WriteRune(r)
		for range b.Len() - start {
			offsets = append(offsets, i)
		}
	}
	// TrimSpace moved the start; shift offsets back into the original.
	shift := len(s) - len(strings.TrimLeftFunc(s, unicode.IsSpace))
	for i := range offsets {
		offsets[i] += shift
	}
	return collapsed{b.String(), offsets}
}
