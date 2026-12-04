package rationale

import (
	"os"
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
// explanations, open and sync.
func CheckTree(t *testing.T, root string, opts ...Option) {
	for _, name := range Checks {
		t.Run(name, func(t *testing.T) { runCheck(t, root, name, opts) })
	}
}

// runCheck runs the check named name, logging its notes and reporting each
// problem. The sync check skips under -short, so that an edit to the subtree can
// be committed and then sent back before the whole suite runs.
func runCheck(t testing.TB, root, name string, opts []Option) {
	t.Helper()
	if name == "sync" && testing.Short() {
		t.Skip("the sync check runs only in the whole suite")
	}
	p, notes, err := load(t, root, opts).Run(name)
	for _, n := range notes {
		t.Log(n)
	}
	report(t, p, err)
}

// CheckWriting checks the words, marks and structure of every document.
func CheckWriting(t testing.TB, root string, opts ...Option) {
	t.Helper()
	runCheck(t, root, "writing", opts)
}

// CheckCitations checks that every citation names something that exists.
func CheckCitations(t testing.TB, root string, opts ...Option) {
	t.Helper()
	runCheck(t, root, "citations", opts)
}

// CheckDecisions checks every decision against the template, and each file's name.
func CheckDecisions(t testing.TB, root string, opts ...Option) {
	t.Helper()
	runCheck(t, root, "decisions", opts)
}

// CheckRuleIndex checks that the rule indexes and the checks agree.
func CheckRuleIndex(t testing.TB, root string, opts ...Option) {
	t.Helper()
	runCheck(t, root, "rules", opts)
}

// CheckExplanations checks that no explanation cites anything.
func CheckExplanations(t testing.TB, root string, opts ...Option) {
	t.Helper()
	runCheck(t, root, "explanations", opts)
}

// CheckOpenItems checks, in tracker mode, that each folder of working material
// is named for an item the tracker lists open.
func CheckOpenItems(t testing.TB, root string, opts ...Option) {
	t.Helper()
	runCheck(t, root, "open", opts)
}

// CheckSync checks that the subtree directory is the tree of the br-rationale
// commit the record names. It skips under -short.
func CheckSync(t testing.TB, root string, opts ...Option) {
	t.Helper()
	runCheck(t, root, "sync", opts)
}

// ReviewDocuments runs every word and structure check on the documents named in
// WRITING_REVIEW, a comma-separated list relative to the root, whether or not
// they are exempt. It skips when WRITING_REVIEW is unset. The rationale command's
// review does the same for the documents it is given.
func ReviewDocuments(t testing.TB, root string, opts ...Option) {
	t.Helper()
	docs := os.Getenv("WRITING_REVIEW")
	if docs == "" {
		t.Skip("set WRITING_REVIEW to a comma-separated list of documents")
	}
	var names []string
	for _, doc := range strings.Split(docs, ",") {
		names = append(names, strings.TrimSpace(doc))
	}
	p, err := load(t, root, opts).Review(names)
	report(t, p, err)
}

// VerifyFindings runs VerifyFindingsFile on the JSON file WRITING_FINDINGS names,
// and fails listing every finding it dropped. It skips when WRITING_FINDINGS is
// unset. The rationale command's verify-findings does the same.
func VerifyFindings(t testing.TB, root string) {
	t.Helper()
	path := os.Getenv("WRITING_FINDINGS")
	if path == "" {
		t.Skip("set WRITING_FINDINGS to a JSON file of review findings")
	}
	kept, dropped, err := VerifyFindingsFile(root, path)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dropped {
		t.Error(d)
	}
	t.Logf("kept %d of %d findings in %s.verified", len(kept), len(kept)+len(dropped), path)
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
