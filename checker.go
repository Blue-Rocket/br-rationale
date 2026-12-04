package rationale

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// A Checker holds a project's configuration with its patterns compiled.
type Checker struct {
	Root string
	Cfg  *Config

	registryIDs map[string][]string

	// The project's own decisions.
	decisionCite     *regexp.Regexp // a citation, such as D-054
	decisionTitle    *regexp.Regexp // a heading's text, "D-054 — <title>"
	decisionFile     *regexp.Regexp // a decision's file, relative to the root
	externals        []external
	registries       []registry
	itemSource       *regexp.Regexp // what an item of an extra decision field names as its source
	projectName      *regexp.Regexp // what a pattern may not name (W-56)
	openWork         *regexp.Regexp // open work a decision may not point to (W-41)
	valuesOrPatterns *regexp.Regexp
	workCitation     *regexp.Regexp
	banned           []compiledWord
	required         []compiledWord
}

type external struct {
	ExternalSet
	qualified *regexp.Regexp // the citation with its set's name, such as "public D-054"
	bare      *regexp.Regexp // the citation without it
}

type registry struct {
	Registry
	cite    *regexp.Regexp
	heading *regexp.Regexp
}

type compiledWord struct {
	WordRule
	re *regexp.Regexp
}

// An Option changes what New reads.
type Option func(*Checker)

// RegistryIDs supplies the IDs of the registry named name, for a project whose
// registry is held in code rather than read by a pattern.
func RegistryIDs(name string, ids []string) Option {
	return func(c *Checker) { c.registryIDs[name] = ids }
}

// New reads rationale.json at root and compiles it.
func New(root string, opts ...Option) (*Checker, error) {
	cfg, err := Load(root)
	if err != nil {
		return nil, err
	}
	return NewWithConfig(root, cfg, opts...)
}

// NewWithConfig compiles cfg for the project at root.
func NewWithConfig(root string, cfg *Config, opts ...Option) (*Checker, error) {
	c := &Checker{Root: root, Cfg: cfg, registryIDs: map[string][]string{}}
	for _, o := range opts {
		o(c)
	}
	never := `a^` // matches nothing
	c.decisionCite = regexp.MustCompile(never)
	c.decisionTitle = regexp.MustCompile(never)
	c.decisionFile = regexp.MustCompile(never)
	var sources []string
	var names []string
	if d := cfg.Decisions; d != nil {
		p := regexp.QuoteMeta(d.Prefix)
		c.decisionCite = regexp.MustCompile(`\b` + p + `\d{3}\b`)
		c.decisionTitle = regexp.MustCompile(`^` + p + `(\d{3}) — `)
		c.decisionFile = regexp.MustCompile(`^` + regexp.QuoteMeta(strings.TrimSuffix(d.Dir, "/")) + `/(` + p + `\d{3})-([a-z0-9-]+)\.md$`)
		sources = append(sources, `\b`+p+`\d{3}\b`)
		names = append(names, `\b`+p+`\d{3}\b`)
	}
	for _, e := range cfg.External {
		// The set's name matches in any case, as at the start of a sentence; the
		// prefix matches as written.
		words := strings.Fields(e.CiteAs)
		for i := range words {
			words[i] = regexp.QuoteMeta(words[i])
			if i < len(words)-1 {
				words[i] = "(?i:" + words[i] + ")"
			}
		}
		q := `\b` + strings.Join(words, `\s+`) + `\d{3}\b`
		c.externals = append(c.externals, external{
			ExternalSet: e,
			qualified:   regexp.MustCompile(q),
			bare:        regexp.MustCompile(`\b` + regexp.QuoteMeta(e.Prefix) + `\d{3}\b`),
		})
		sources = append(sources, q)
		names = append(names, q)
	}
	if cfg.Spec != nil {
		sources = append(sources, `§\d`)
		names = append(names, `§\d`)
	}
	for _, r := range cfg.Registry {
		reg := registry{Registry: r, cite: regexp.MustCompile(r.Cite)}
		if r.Heading != "" {
			reg.heading = regexp.MustCompile(r.Heading)
		}
		c.registries = append(c.registries, reg)
		sources = append(sources, r.Cite)
		names = append(names, r.Cite)
	}
	sources = append(sources, `https?://`, "`[^` ]*(/|\\.(md|go|sh|json|html))[^` ]*`")
	c.itemSource = regexp.MustCompile(strings.Join(sources, "|"))
	for _, n := range cfg.ProjectNames {
		names = append(names, `(?i)\b`+regexp.QuoteMeta(n)+`\b`)
	}
	if len(names) == 0 {
		names = []string{never}
	}
	c.projectName = regexp.MustCompile(strings.Join(names, "|"))

	open := []string{}
	if cfg.Roles.Open != "" {
		open = append(open, `\b`+regexp.QuoteMeta(path.Base(cfg.Roles.Open))+`\b`)
	}
	c.workCitation = regexp.MustCompile(never)
	if cfg.Roles.Work != "" {
		w := regexp.QuoteMeta(strings.TrimSuffix(cfg.Roles.Work, "/") + "/")
		open = append(open, w)
		c.workCitation = regexp.MustCompile(w)
	}
	// The task addresses of the trackers a project is likely to use.
	if l := c.trackerLink(); l != "" {
		open = append(open, l)
	}
	open = append(open, `app\.clickup\.com/t/\S+`, `github\.com/[\w.-]+/[\w.-]+/issues/\d+`, `atlassian\.net/browse/\S+`, `linear\.app/\S+/issue/\S+`)
	c.openWork = regexp.MustCompile(strings.Join(open, "|"))

	var vp []string
	for _, f := range []string{cfg.Roles.Values, cfg.Roles.Patterns} {
		if f != "" {
			vp = append(vp, regexp.QuoteMeta(strings.TrimSuffix(path.Base(f), ".md")))
		}
	}
	c.valuesOrPatterns = regexp.MustCompile(never)
	if len(vp) > 0 {
		c.valuesOrPatterns = regexp.MustCompile(`\b(` + strings.Join(vp, "|") + `)\.md\b`)
	}
	for _, w := range cfg.Words.Banned {
		c.banned = append(c.banned, compiledWord{w, regexp.MustCompile(w.Pattern)})
	}
	for _, w := range cfg.Words.Required {
		c.required = append(c.required, compiledWord{w, regexp.MustCompile(w.Pattern)})
	}
	return c, nil
}

// read returns the file at rel, relative to the root.
func (c *Checker) read(rel string) ([]byte, error) {
	return os.ReadFile(filepath.Join(c.Root, filepath.FromSlash(rel)))
}

// Glob returns the files under the root that match any of patterns, relative to
// the root, sorted. A pattern is matched a segment at a time as path.Match does,
// and a segment "**" matches any number of directories.
func (c *Checker) Glob(patterns []string) ([]string, error) {
	var files []string
	seen := map[string]bool{}
	err := filepath.WalkDir(c.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(c.Root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if d.Name() == ".git" || (rel != "." && !anyCouldMatch(patterns, rel)) {
				return filepath.SkipDir
			}
			return nil
		}
		for _, pat := range patterns {
			if globMatch(pat, rel) && !seen[rel] {
				seen[rel] = true
				files = append(files, rel)
			}
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

func globMatch(pattern, name string) bool {
	return matchSegments(strings.Split(pattern, "/"), strings.Split(name, "/"))
}

func matchSegments(pat, name []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			for i := 0; i <= len(name); i++ {
				if matchSegments(pat[1:], name[i:]) {
					return true
				}
			}
			return false
		}
		if len(name) == 0 {
			return false
		}
		if ok, _ := path.Match(pat[0], name[0]); !ok {
			return false
		}
		pat, name = pat[1:], name[1:]
	}
	return len(name) == 0
}

// anyCouldMatch reports whether a file under dir could match one of patterns, so
// that a walk can skip a directory none of them reaches.
func anyCouldMatch(patterns []string, dir string) bool {
	parts := strings.Split(dir, "/")
	for _, p := range patterns {
		segs := strings.Split(p, "/")
		ok := true
		for i, part := range parts {
			if i < len(segs) && segs[i] == "**" {
				break
			}
			if i >= len(segs)-1 {
				ok = false
				break
			}
			if m, _ := path.Match(segs[i], part); !m {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// matchesAny reports whether rel matches one of patterns, or every document when
// patterns is empty.
func matchesAny(patterns []string, rel string) bool {
	if len(patterns) == 0 {
		return true
	}
	for _, p := range patterns {
		if globMatch(p, rel) {
			return true
		}
	}
	return false
}

func lineOf(src []byte, offset int) int {
	n := 1
	for _, b := range src[:offset] {
		if b == '\n' {
			n++
		}
	}
	return n
}

func problemf(src []byte, offset int, format string, args ...any) string {
	return fmt.Sprintf("%d: %s", lineOf(src, offset), fmt.Sprintf(format, args...))
}
