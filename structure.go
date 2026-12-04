package rationale

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
)

// The structural rules of writing.md: where bold may appear, where a header is
// needed, and what each template requires. No length limit is checked: a limit is
// met most cheaply by compressing an explanation into an allusion, which the guide
// forbids. The header rule is not a limit on content, since the fix it asks for is
// removing the header.

var (
	// The field names the templates define, which are the only bold text
	// allowed outside an open item's opening sentence.
	decisionFields = map[string]bool{
		"Date:": true, "Status:": true, "Decision.": true,
		"Areas:": true, "Rejected.": true, "Limits.": true, "Revisit when": true,
	}
	workFields = map[string]bool{"Run:": true, "Result:": true}
	isoDate    = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)
	// specSectionTitle is a numbered heading of the specification, which a §
	// citation names, so it stays however short its section is.
	specSectionTitle = regexp.MustCompile(`^\d+[a-z]?(\.\d+)*\\?\.? `)
)

// StructureProblems returns each structural rule src breaks, as "line: problem".
func (c *Checker) StructureProblems(doc string, src []byte) []string {
	cfg := c.Cfg
	root := parseMarkdown(src)
	var problems []string
	report := func(offset int, format string, args ...any) {
		problems = append(problems, problemf(src, offset, format, args...))
	}
	isSpec := cfg.Spec != nil && doc == cfg.Spec.Path
	isOpen := cfg.Roles.Open != "" && doc == cfg.Roles.Open

	fields := map[string]bool{}
	switch {
	case c.decisionFile.MatchString(doc):
		for f := range decisionFields {
			fields[f] = true
		}
		for _, f := range c.Cfg.Decisions.ExtraFields {
			fields[f.Name] = true
		}
	case cfg.isWork(doc):
		fields = workFields
	}

	ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.CodeSpan, *ast.CodeBlock, *ast.FencedCodeBlock, *ast.HTMLBlock, *ast.RawHTML:
			return ast.WalkSkipChildren, nil
		case *ast.Emphasis:
			if n.Level != 2 {
				return ast.WalkContinue, nil
			}
			label := inlineText(n, src)
			switch {
			case fields[label]:
			case isOpen && opensTopLevelParagraph(n):
			case cfg.isAgent(doc) && opensParagraphOrItem(n):
			default:
				if cfg.IsTracker() {
					report(firstOffset(n), "bold %q, which only a template field, or the opening sentence of a paragraph or list item in %s, may be (W-14)", label, c.agentName())
				} else {
					report(firstOffset(n), "bold %q, which only a template field, or the opening sentence of an item in %s or %s, may be (W-14)", label, c.openName(), c.agentName())
				}
			}
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			if isSpec {
				for _, m := range isoDate.FindAllIndex(n.Segment.Value(src), -1) {
					report(n.Segment.Start+m[0], "a date; the specification says what must be true, not when (W-81)")
				}
				for _, m := range c.decisionCite.FindAllIndex(n.Segment.Value(src), -1) {
					report(n.Segment.Start+m[0], "cites a decision; a requirement states what must be true without the log (W-84)")
				}
			}
		}
		return ast.WalkContinue, nil
	})

	// eachBlock calls f with the Markdown source, as written, of each paragraph and
	// heading outside code blocks, since a citation is usually a path in backticks.
	eachBlock := func(skipCode bool, f func(n ast.Node, s string)) {
		ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
			if !entering {
				return ast.WalkContinue, nil
			}
			switch n.(type) {
			case *ast.FencedCodeBlock, *ast.CodeBlock, *ast.HTMLBlock:
				if skipCode {
					return ast.WalkSkipChildren, nil
				}
			case *ast.Paragraph, *ast.TextBlock, *ast.Heading:
				f(n, nodeSource(n, src))
				return ast.WalkSkipChildren, nil
			}
			return ast.WalkContinue, nil
		})
	}

	// Nothing durable cites working material (W-19).
	if !isOpen && !cfg.isWork(doc) {
		eachBlock(true, func(n ast.Node, s string) {
			if c.workCitation.MatchString(s) {
				lo, _ := sourceRange(n)
				report(lo, "cites working material, which is deleted with its open item; cite a durable record instead (W-19)")
			}
		})
	}

	// Nothing cites a value or a pattern (W-59); the agent instructions import
	// both, and the two documents may describe themselves.
	if !cfg.isAgent(doc) && doc != cfg.Roles.Patterns && doc != cfg.Roles.Values {
		eachBlock(true, func(n ast.Node, s string) {
			if c.valuesOrPatterns.MatchString(s) {
				lo, _ := sourceRange(n)
				report(lo, "cites the values or patterns document, which nothing cites; %s imports both (W-59)", c.agentName())
			}
		})
	}

	// A pattern names nothing in this repository (W-56).
	if cfg.Roles.Patterns != "" && doc == cfg.Roles.Patterns {
		eachBlock(false, func(n ast.Node, s string) {
			for _, m := range c.projectName.FindAllString(s, -1) {
				lo, _ := sourceRange(n)
				report(lo, "a pattern names %q, part of this project; state it for any project (W-56)", m)
			}
		})
	}

	// A header over three lines or fewer is one the section does not need.
	// Headers a template defines are exempt: a decision's, a registry entry's in
	// its generated document, a numbered section of the specification, and each
	// finding in working material.
	for n := root.FirstChild(); n != nil; n = n.NextSibling() {
		h, ok := n.(*ast.Heading)
		if !ok {
			continue
		}
		title := inlineText(h, src)
		documentTitle := h.Level == 1 && n == root.FirstChild()
		registryEntry := false
		for _, r := range c.registries {
			if r.heading != nil && doc == r.Document && r.heading.MatchString(title) {
				registryEntry = true
			}
		}
		specSection := isSpec && specSectionTitle.MatchString(title)
		if documentTitle || c.decisionTitle.MatchString(title) || registryEntry || specSection || (cfg.isWork(doc) && h.Level == 3) {
			continue
		}
		first, last := 0, 0
		for s := n.NextSibling(); s != nil; s = s.NextSibling() {
			if _, heading := s.(*ast.Heading); heading {
				break
			}
			lo, hi := sourceRange(s)
			if lo < 0 {
				continue
			}
			if first == 0 {
				first = bytes.Count(src[:lo], []byte("\n")) + 1
			}
			last = bytes.Count(src[:hi-1], []byte("\n")) + 1
		}
		if first > 0 && last-first+1 <= 3 {
			report(firstOffset(h), "header %q over %d lines; a section this short needs no header (W-15)", title, last-first+1)
		}
	}

	return problems
}

// openName and agentName are how a message names the open list and the agent
// instructions.
func (c *Checker) openName() string {
	if c.Cfg.Roles.Open == "" {
		return "the open list"
	}
	return lastPart(c.Cfg.Roles.Open)
}

func (c *Checker) agentName() string {
	if len(c.Cfg.Roles.Agent) == 0 {
		return "the agent instructions"
	}
	return strings.Join(c.Cfg.Roles.Agent, " or ")
}

func lastPart(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

func opensTopLevelParagraph(n ast.Node) bool {
	p := n.Parent()
	if _, ok := p.(*ast.Paragraph); !ok || p.FirstChild() != n {
		return false
	}
	_, top := p.Parent().(*ast.Document)
	return top
}

// opensParagraphOrItem reports whether n opens a top-level paragraph or a list
// item, the only bold the agent instructions may hold.
func opensParagraphOrItem(n ast.Node) bool {
	p := n.Parent()
	switch p.(type) {
	case *ast.Paragraph, *ast.TextBlock:
	default:
		return false
	}
	if p.FirstChild() != n {
		return false
	}
	switch p.Parent().(type) {
	case *ast.Document, *ast.ListItem:
		return true
	}
	return false
}

// inlineText returns the text under n, with code spans kept as written.
func inlineText(n ast.Node, src []byte) string {
	var b strings.Builder
	ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := c.(*ast.Text); ok && entering {
			b.Write(t.Segment.Value(src))
			if t.SoftLineBreak() {
				b.WriteByte(' ')
			}
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

// firstOffset returns the source offset where n begins.
func firstOffset(n ast.Node) int {
	for c := n; c != nil; c = c.FirstChild() {
		if t, ok := c.(*ast.Text); ok {
			return t.Segment.Start
		}
		if c.Type() == ast.TypeBlock && c.Lines().Len() > 0 {
			return c.Lines().At(0).Start
		}
	}
	return 0
}

// nodeSource returns the Markdown source n covers, as written.
func nodeSource(n ast.Node, src []byte) string {
	lo, hi := sourceRange(n)
	if lo < 0 {
		return ""
	}
	return strings.TrimSpace(string(src[lo:hi]))
}

// sourceRange returns the first and last source offsets under n, or -1, -1.
func sourceRange(n ast.Node) (int, int) {
	lo, hi := -1, -1
	ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		note := func(start, stop int) {
			if lo < 0 || start < lo {
				lo = start
			}
			if stop > hi {
				hi = stop
			}
		}
		if c.Type() == ast.TypeBlock {
			for i := 0; i < c.Lines().Len(); i++ {
				note(c.Lines().At(i).Start, c.Lines().At(i).Stop)
			}
		}
		if t, ok := c.(*ast.Text); ok {
			note(t.Segment.Start, t.Segment.Stop)
		}
		return ast.WalkContinue, nil
	})
	return lo, hi
}

// proseText returns the text under n with code spans and code blocks left out.
func proseText(n ast.Node, src []byte) string {
	var b strings.Builder
	ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch c := c.(type) {
		case *ast.CodeSpan, *ast.CodeBlock, *ast.FencedCodeBlock, *ast.HTMLBlock, *ast.RawHTML:
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			b.Write(c.Segment.Value(src))
			b.WriteByte(' ')
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

func firstWords(s string) string {
	if f := strings.Fields(s); len(f) > 8 {
		return strings.Join(f[:8], " ") + " …"
	}
	return s
}
