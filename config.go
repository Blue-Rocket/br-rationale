// Package rationale checks a project's written reasoning against the rules in
// writing.md: the words and marks it bans, the structure its templates set, the
// citations it makes, and the form of its decision records. A project configures it
// with rationale.json at its root, and runs the checks with the rationale command
// or calls them from one of its own Go tests.
package rationale

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ConfigFile is the name of the configuration file at a project's root.
const ConfigFile = "rationale.json"

// Config is a project's rationale.json. Every field is optional; a check whose
// inputs are not configured does not run.
type Config struct {
	// Guide is the path of br-rationale's writing.md, relative to the root. It
	// defaults to writing.md inside Subtree.Dir, or writing.md at the root when no
	// subtree is configured.
	Guide string `json:"guide"`
	// RulesFiles are the project's own rules files, layered on the guide. Each has
	// a rule index in the guide's form.
	RulesFiles []string `json:"rules_files"`
	// RuleCheckFiles are the project's own checks, relative to the root. A rule ID
	// inside a double-quoted string in one of them is a rule that check reports.
	RuleCheckFiles []string `json:"rule_check_files"`

	// Documents are globs of the documents a person reads, which the word and
	// structure checks read. "**" matches any number of directories.
	Documents []string `json:"documents"`
	// CitationSources are globs of every file whose citations are checked.
	CitationSources []string `json:"citation_sources"`

	Roles Roles `json:"roles"`
	// OpenItems says where the project keeps its open items: in the open list,
	// the file Roles.Open names, or in a tracker.
	OpenItems OpenItems `json:"open_items"`
	Decisions *DecisionSet  `json:"decisions"`
	External  []ExternalSet `json:"external_decisions"`
	Spec      *Spec         `json:"spec"`
	Registry  []Registry    `json:"registries"`
	Commits   bool          `json:"commit_citations"`
	Words     Words         `json:"words"`
	Exempt    Exempt        `json:"exempt"`
	// ProjectNames are the names a pattern may not use (W-56), matched without
	// regard to case.
	ProjectNames []string `json:"project_names"`
	Subtree      *Subtree `json:"subtree"`
	// Tests are the commands that test the project, which rationale test runs
	// and the git hooks require a record of.
	Tests *Tests `json:"tests"`
}

// Tests names the project's test commands, each run with sh -c at the root. A
// commit needs a record that Short passed on the tree it commits, and a push a
// record that Full passed on the tree of each commit it sends.
type Tests struct {
	// Short is the suite a commit waits on. Without it, a commit waits on Full.
	Short string `json:"short"`
	// Full is the whole suite, which a push waits on.
	Full string `json:"full"`
}

// Roles names the documents whose rules differ from the rest.
type Roles struct {
	Open         string   `json:"open"`         // the list of open work, in file mode
	Work         string   `json:"work"`         // the directory of working material
	Explanations string   `json:"explanations"` // the directory of explanations
	Patterns     string   `json:"patterns"`     // the patterns document
	Values       string   `json:"values"`       // the values document
	Agent        []string `json:"agent"`        // files loaded into every agent session
	// DocumentsMap is the file that holds the documents map, the table of each
	// document and the question it answers: usually the agent instructions file.
	DocumentsMap string `json:"documents_map"`
}

// The modes of keeping open items.
const (
	// FileMode keeps the open items in the open list, the file Roles.Open names.
	FileMode = "file"
	// TrackerMode keeps them in a tracker, reached through the commands the
	// project supplies.
	TrackerMode = "tracker"
)

// OpenItems says how the project keeps its open items.
type OpenItems struct {
	// Mode is FileMode, the default, or TrackerMode.
	Mode    string   `json:"mode"`
	Tracker *Tracker `json:"tracker"`
}

// Tracker is an issue tracker that holds the project's open items. Each command
// runs with sh -c at the root, with its arguments after it, and with
// RATIONALE_TRACKER_KIND and RATIONALE_TRACKER_PROJECT set to Kind and Project,
// so that one script serves any project on that kind of tracker. Credentials stay
// with the tracker's own command-line tool.
type Tracker struct {
	// Kind names the tracker, such as "github"; Project names the project in
	// it, such as "owner/repo".
	Kind    string `json:"kind"`
	Project string `json:"project"`
	// Reference is the regular expression of a reference to an item as a
	// document writes it, such as `#(\d+)` or `\b(PROJ-\d+)\b`. Its first group
	// is the item's ID, which the commands take and print, and which names the
	// item's folder of working material.
	Reference string `json:"reference"`
	// Link is the address of an item, with {id} where its ID goes.
	Link string `json:"link"`
	// List prints each open item as a line of JSON: {"id", "title"}, and
	// optionally "group", the milestone or label the item is grouped under.
	List string `json:"list"`
	// Read takes an ID and prints the item as Markdown: "# <title>", a blank
	// line, and its body.
	Read string `json:"read"`
	// Create takes a title and the path of a file holding the body, creates the
	// item, and prints its ID.
	Create string `json:"create"`
}

// IsTracker reports whether the project keeps its open items in a tracker.
func (c *Config) IsTracker() bool { return c.OpenItems.Mode == TrackerMode }

// DecisionSet is the project's own decision log.
type DecisionSet struct {
	Prefix string `json:"prefix"` // such as "D-"
	Dir    string `json:"dir"`    // such as "docs/decisions"
	// Areas is the file whose table lists the areas a decision may name. Without
	// it, a decision must still name areas, but any area is accepted.
	Areas string `json:"areas"`
	// ExtraFields are fields the project's decisions may hold beyond the
	// template's, which the project's rules file defines.
	ExtraFields []ExtraField `json:"extra_fields"`
}

// ExtraField is a field a project adds to its decisions.
type ExtraField struct {
	// Name is the field's bold text, such as "Evidence.".
	Name string `json:"name"`
	// After is the template field it follows: "Decision.", "Rejected.",
	// "Limits." or "Revisit when".
	After string `json:"after"`
	// SourcedList requires a list under the field, each item of which names a
	// source, as a citation or a file, commit or URL does.
	SourcedList bool `json:"sourced_list"`
	// Rule is the ID of the project's rule that defines the field, which each
	// problem with it cites.
	Rule string `json:"rule"`
}

// ExternalSet is another repository's decision log that this project cites.
type ExternalSet struct {
	// CiteAs is how a citation into the set is written before its number, such
	// as "public D-".
	CiteAs string `json:"cite_as"`
	// Prefix is the set's own prefix, such as "D-". A citation with the prefix
	// and without CiteAs is reported, since a reader cannot tell which log it
	// names.
	Prefix string `json:"prefix"`
	// Root is the path of that repository's checkout, relative to this root or
	// absolute; Dir is its decision directory within it.
	Root string `json:"root"`
	Dir  string `json:"dir"`
	// Optional lets the checks pass without the checkout, with a log line, for a
	// machine that does not have it.
	Optional bool `json:"optional"`
}

// Spec is a specification whose numbered headings a § citation names. The
// rules on a specification in writing.md apply only when one is configured.
type Spec struct {
	Path string `json:"path"`
}

// Registry is a list of IDs, kept elsewhere, that documents cite.
type Registry struct {
	Name string `json:"name"` // such as "behavior registry"
	// Cite is the regular expression of a citation, such as `\bB\d{2}\b`.
	Cite string `json:"cite"`
	// IDsFile and IDsPattern read the IDs from a file: each first submatch of
	// IDsPattern is one. A project can supply the IDs from its code instead,
	// with the RegistryIDs option.
	IDsFile    string `json:"ids_file"`
	IDsPattern string `json:"ids_pattern"`
	// Document is a generated document with one heading per entry, and Heading
	// matches those headings, which the header rule does not apply to.
	Document string `json:"document"`
	Heading  string `json:"heading"`
}

// Words are the project's own words, beyond those writing.md bans.
type Words struct {
	Banned   []WordRule `json:"banned"`
	Required []WordRule `json:"required"`
}

// WordRule is a regular expression matched against the prose of the documents
// that Documents names (all documents when empty). A banned pattern is reported
// at each match, and a required one when a document has none.
type WordRule struct {
	Pattern   string   `json:"pattern"`
	Message   string   `json:"message"`
	Rule      string   `json:"rule"`
	Documents []string `json:"documents"`
}

// Exempt lists files the checks leave alone.
type Exempt struct {
	// Never are documents the word and structure checks cannot apply to, each
	// with the reason.
	Never map[string]string `json:"never"`
	// NotYetRewritten are documents exempt until they pass. The check fails when
	// one passes, so that it comes off the list in the commit that fixed it.
	NotYetRewritten []string `json:"not_yet_rewritten"`
	// Citations are files whose citations are not checked, such as the test
	// that holds cases citing what does not exist.
	Citations []string `json:"citations"`
	// Spelling are globs of documents not checked for British spelling, beyond
	// working material, which never is.
	Spelling []string `json:"spelling"`
}

// Subtree is where br-rationale sits in the project, and the file that records
// the br-rationale commit it was last synced to.
type Subtree struct {
	Dir    string `json:"dir"`
	Record string `json:"record"`
}

// Load reads rationale.json at root.
func Load(root string) (*Config, error) {
	data, err := os.ReadFile(filepath.Join(root, ConfigFile))
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// Parse reads a configuration and checks that its patterns compile.
func Parse(data []byte) (*Config, error) {
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	var c Config
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("%s: %w", ConfigFile, err)
	}
	if c.Guide == "" {
		c.Guide = "writing.md"
		if c.Subtree != nil && c.Subtree.Dir != "" {
			c.Guide = c.Subtree.Dir + "/writing.md"
		}
	}
	if c.Decisions != nil && (c.Decisions.Prefix == "" || c.Decisions.Dir == "") {
		return nil, fmt.Errorf("%s: decisions needs a prefix and a dir", ConfigFile)
	}
	if c.Decisions != nil {
		for _, f := range c.Decisions.ExtraFields {
			if f.Name == "" || isTemplateField(f.Name) || !isTemplateField(f.After) || f.After == "Date:" || !ruleID.MatchString(f.Rule) {
				return nil, fmt.Errorf("%s: each extra decision field needs a name the template does not use, a template field after Decision. to follow, and the ID of the rule that defines it", ConfigFile)
			}
		}
	}
	for _, e := range c.External {
		if e.CiteAs == "" || e.Prefix == "" || e.Root == "" || e.Dir == "" {
			return nil, fmt.Errorf("%s: each external decision set needs cite_as, prefix, root and dir", ConfigFile)
		}
	}
	for _, r := range c.Registry {
		if _, err := regexp.Compile(r.Cite); err != nil || r.Cite == "" || r.Name == "" {
			return nil, fmt.Errorf("%s: registry %q needs a name and a cite pattern that compiles", ConfigFile, r.Name)
		}
		for _, p := range []string{r.IDsPattern, r.Heading} {
			if _, err := regexp.Compile(p); err != nil {
				return nil, fmt.Errorf("%s: registry %q: %w", ConfigFile, r.Name, err)
			}
		}
	}
	for _, w := range append(append([]WordRule{}, c.Words.Banned...), c.Words.Required...) {
		if _, err := regexp.Compile(w.Pattern); err != nil || w.Pattern == "" {
			return nil, fmt.Errorf("%s: word pattern %q does not compile", ConfigFile, w.Pattern)
		}
		if !ruleID.MatchString(w.Rule) {
			return nil, fmt.Errorf("%s: word pattern %q needs the ID of the rule it enforces", ConfigFile, w.Pattern)
		}
	}
	switch c.OpenItems.Mode {
	case "", FileMode:
		if c.OpenItems.Tracker != nil {
			return nil, fmt.Errorf("%s: open_items names a tracker, so its mode is %q", ConfigFile, TrackerMode)
		}
	case TrackerMode:
		t := c.OpenItems.Tracker
		if t == nil || t.Kind == "" || t.Project == "" || t.Reference == "" || t.Link == "" || t.List == "" || t.Read == "" || t.Create == "" {
			return nil, fmt.Errorf("%s: open_items in tracker mode needs a tracker with kind, project, reference, link, list, read and create", ConfigFile)
		}
		if re, err := regexp.Compile(t.Reference); err != nil || re.NumSubexp() < 1 {
			return nil, fmt.Errorf("%s: the tracker's reference %q needs to compile, with a group that captures the item's ID", ConfigFile, t.Reference)
		}
		if !strings.Contains(t.Link, "{id}") {
			return nil, fmt.Errorf("%s: the tracker's link needs {id} where the item's ID goes", ConfigFile)
		}
		if c.Roles.Open != "" {
			return nil, fmt.Errorf("%s: roles.open names the open list, which a project keeping its open items in a tracker does not have", ConfigFile)
		}
	default:
		return nil, fmt.Errorf("%s: open_items mode %q is neither %q nor %q", ConfigFile, c.OpenItems.Mode, FileMode, TrackerMode)
	}
	if c.Tests != nil && c.Tests.Full == "" {
		return nil, fmt.Errorf("%s: tests needs a full command; short is optional and defaults to it", ConfigFile)
	}
	if c.Subtree != nil && (c.Subtree.Dir == "" || c.Subtree.Record == "") {
		return nil, fmt.Errorf("%s: subtree needs a dir and a record", ConfigFile)
	}
	return &c, nil
}

// ruleID is the form of a rule's ID: W- and a number, with a letter when the
// rule narrows a general one for one project.
var ruleID = regexp.MustCompile(`^W-\d{2,3}[a-z]?$`)

// isAgent reports whether doc is a file loaded into every agent session.
func (c *Config) isAgent(doc string) bool {
	for _, a := range c.Roles.Agent {
		if a == doc {
			return true
		}
	}
	return false
}

// isWork reports whether doc is working material: a document directly in the
// working-material directory, or in tracker mode, a document anywhere in the
// folder of one item.
func (c *Config) isWork(doc string) bool {
	if c.Roles.Work == "" {
		return false
	}
	dir := strings.TrimSuffix(c.Roles.Work, "/") + "/"
	if !strings.HasPrefix(doc, dir) || !strings.HasSuffix(doc, ".md") {
		return false
	}
	return c.IsTracker() || !strings.Contains(doc[len(dir):], "/")
}

// isExplanation reports whether doc is an explanation.
func (c *Config) isExplanation(doc string) bool {
	if c.Roles.Explanations == "" {
		return false
	}
	return strings.HasPrefix(doc, strings.TrimSuffix(c.Roles.Explanations, "/")+"/")
}
