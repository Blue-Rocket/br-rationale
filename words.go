package rationale

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

// The word and mark rules of writing.md. Documents are parsed as Markdown so that
// code spans and code blocks are skipped: the rules govern prose, and an
// identifier or a quoted template is not prose.

var (
	bannedWords = regexp.MustCompile(`(?i)\b(load-bearing|honest|honestly|not merely|leverage|leveraged|leverages|utilise|utilised|utilize|utilized|utilizes|robust|robustly|seamless|seamlessly|comprehensive|ensure|ensured|ensures|ensuring|nuanced|testament|tapestry|delve|delves|delving|crucial|crucially)\b`)
	// The guide permits some uses of these, so a use can carry an exception
	// marker, <!-- writing: <reason> -->, directly after the word.
	judgmentWords = regexp.MustCompile(`(?i)\b(deliberately|exactly|precisely)\b`)
	writingMarker = regexp.MustCompile(`(?s)^<!--\s*writing:(.*?)-->$`)
	// The words of W-21's table; the rest of bannedWords is W-23's list.
	tableWords = regexp.MustCompile(`(?i)^(load-bearing|honest|honestly|not merely)$`)
	// The guide uses American spelling. Each stem names the endings that are
	// British, so that "optimism" and "organism" are not read as "optimise" and
	// "organise".
	britishSpelling = regexp.MustCompile(`(?i)\b(?:behaviours?|judgements?|defences?|honour(?:s|ed|ing|able)?|labelled|unlabelled|travell(?:ed|ing|er|ers)|signalling|sceptic(?:al|ism|s)?|greyed|modelling|enrols|fulfils|(?:recognis|authoris|summaris|generalis|organis|synchronis|optimis|sanitis|characteris|capitalis|normalis)(?:e|es|ed|ing|able|ation|ations))\b`)
	thePoint        = regexp.MustCompile(`(?i)\bthe point\b`)
	// "the point at which" and "the point where" name a moment, not a purpose.
	thePointOfTime = regexp.MustCompile(`(?i)^\s+(at which|where)\b`)
	decoration     = regexp.MustCompile(`\b(Note|NOTE|Important|IMPORTANT):`)
)

func parseMarkdown(src []byte) ast.Node {
	return goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser().Parse(text.NewReader(src))
}

// WordProblems returns each banned word or mark in the prose of src, as
// "line: problem". doc is the document's path relative to the root.
func (c *Checker) WordProblems(doc string, src []byte) []string {
	root := parseMarkdown(src)

	// goldmark splits a sentence across several text nodes, so the prose is
	// joined into one string before matching, with the source offset of every
	// byte. A separator stands in for each block boundary and each piece of
	// code, so that no phrase is matched across them.
	var prose []byte
	var offsets []int
	allowed := map[int]bool{} // positions of em-dashes a decision heading may carry
	separate := func() {
		prose = append(prose, 0)
		offsets = append(offsets, -1)
	}
	type marker struct {
		at, offset int // position in prose, offset in src
		reason     string
		used       bool
	}
	var markers []*marker
	allowedDashes := 0
	ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.RawHTML:
			var html []byte
			for i := 0; i < n.Segments.Len(); i++ {
				seg := n.Segments.At(i)
				html = append(html, seg.Value(src)...)
			}
			if m := writingMarker.FindSubmatch(html); m != nil {
				markers = append(markers, &marker{
					at: len(prose), offset: n.Segments.At(0).Start, reason: strings.TrimSpace(string(m[1]))})
			}
			separate()
			return ast.WalkSkipChildren, nil
		case *ast.CodeSpan, *ast.CodeBlock, *ast.FencedCodeBlock, *ast.HTMLBlock:
			separate()
			return ast.WalkSkipChildren, nil
		case *ast.Heading:
			separate()
			allowedDashes = 0
			// A decision heading, "# D-NNN — <title>", may carry one em-dash.
			if c.decisionFile.MatchString(doc) && n.Level == 1 && c.decisionTitle.MatchString(headingText(n, src)) {
				allowedDashes = 1
			}
		case *ast.Text:
			seg := n.Segment
			for i, b := range seg.Value(src) {
				if allowedDashes > 0 && bytes.HasPrefix(src[seg.Start+i:], []byte("—")) {
					allowed[len(prose)] = true
					allowedDashes--
				}
				prose = append(prose, b)
				offsets = append(offsets, seg.Start+i)
			}
			if n.SoftLineBreak() || n.HardLineBreak() {
				prose = append(prose, ' ')
				offsets = append(offsets, seg.Stop)
			}
		default:
			if n.Type() == ast.TypeBlock {
				separate()
			}
		}
		return ast.WalkContinue, nil
	})

	var problems []string
	reportOffset := func(offset int, format string, args ...any) {
		problems = append(problems, problemf(src, offset, format, args...))
	}
	report := func(at int, format string, args ...any) {
		reportOffset(offsets[at], format, args...)
	}
	s := string(prose)
	for i, r := range s {
		switch {
		case r == '—' && !allowed[i]:
			report(i, "em-dash (W-20)")
		case isDecoration(r):
			report(i, "status decoration %q (W-24)", r)
		}
	}
	for _, m := range bannedWords.FindAllStringIndex(s, -1) {
		if w := s[m[0]:m[1]]; tableWords.MatchString(w) {
			report(m[0], "%q (W-21)", w)
		} else {
			report(m[0], "%q (W-23)", w)
		}
	}
	if !c.Cfg.isWork(doc) && !inList(c.Cfg.Exempt.Spelling, doc) {
		for _, m := range britishSpelling.FindAllStringIndex(s, -1) {
			report(m[0], "%q is a British spelling, and the guide uses the American (W-21)", s[m[0]:m[1]])
		}
	}
	for _, m := range judgmentWords.FindAllStringIndex(s, -1) {
		excused := false
		for _, mk := range markers {
			if mk.at >= m[1] && strings.TrimSpace(s[m[1]:mk.at]) == "" {
				mk.used, excused = true, true
			}
		}
		if !excused {
			report(m[0], "%q, which needs rephrasing or a marker giving the reason it stays (W-22)", s[m[0]:m[1]])
		}
	}
	for _, mk := range markers {
		switch {
		case mk.reason == "":
			reportOffset(mk.offset, "exception marker gives no reason (W-22)")
		case !mk.used:
			reportOffset(mk.offset, "exception marker does not follow a word it can excuse (W-22)")
		}
	}
	for _, m := range thePoint.FindAllStringIndex(s, -1) {
		if !thePointOfTime.MatchString(s[m[1]:]) {
			report(m[0], "%q (W-21)", s[m[0]:m[1]])
		}
	}
	for _, m := range decoration.FindAllStringIndex(s, -1) {
		report(m[0], "%q (W-24)", s[m[0]:m[1]])
	}
	// The project's own words.
	for _, w := range c.banned {
		if !matchesAny(w.Documents, doc) {
			continue
		}
		for _, m := range w.re.FindAllStringIndex(s, -1) {
			report(m[0], "%q, %s (%s)", s[m[0]:m[1]], w.Message, w.Rule)
		}
	}
	for _, w := range c.required {
		if matchesAny(w.Documents, doc) && !w.re.MatchString(s) {
			problems = append(problems, fmt.Sprintf("1: %s (%s)", w.Message, w.Rule))
		}
	}
	return problems
}

// inList reports whether rel matches one of patterns; an empty list
// matches nothing.
func inList(patterns []string, rel string) bool {
	return len(patterns) > 0 && matchesAny(patterns, rel)
}

func headingText(h *ast.Heading, src []byte) string {
	var b strings.Builder
	for c := h.FirstChild(); c != nil; c = c.NextSibling() {
		if t, ok := c.(*ast.Text); ok {
			b.Write(t.Segment.Value(src))
		}
	}
	return b.String()
}

// isDecoration reports check marks, crosses and emoji.
func isDecoration(r rune) bool {
	switch {
	case r >= 0x2700 && r <= 0x27BF: // dingbats: ✓ ✔ ✗ ✘ ❌
		return true
	case r >= 0x2600 && r <= 0x26FF: // miscellaneous symbols: ⚠ ☑
		return true
	case r == 0x2705 || r == 0x2B50 || r == 0x2B55:
		return true
	case r >= 0x1F300 && r <= 0x1FAFF: // pictographs and emoji
		return true
	}
	return false
}
