package rationale

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The trackerlike fixture keeps its open items in a fake tracker, a script in
// testdata that serves list, read and create from files.

func TestTheTrackerIsReachedThroughItsCommands(t *testing.T) {
	root := copyFixture(t, "trackerlike")
	c, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	items, err := c.ListItems()
	if err != nil || len(items) != 2 || items[0].ID != "2" || items[1].ID != "3" || !strings.HasPrefix(items[0].Title, "A note saved") {
		t.Fatalf("ListItems gave %v, %v", items, err)
	}
	md, err := c.ReadItem("3")
	if err != nil || !strings.HasPrefix(string(md), "# Whether a note's title may repeat") {
		t.Fatalf("ReadItem gave %q, %v", md, err)
	}
	if _, err := c.ReadItem("9"); err == nil || !strings.Contains(err.Error(), "no item 9") {
		t.Errorf("reading an item that does not exist gave %v", err)
	}
	body := filepath.Join(t.TempDir(), "body.md")
	if err := os.WriteFile(body, []byte("What happens now.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	id, err := c.CreateItem("A note's tags are lost on export", body)
	if err != nil || id != "4" {
		t.Fatalf("CreateItem gave %q, %v", id, err)
	}
	if items, _ := c.ListItems(); len(items) != 3 || items[2].Title != "A note's tags are lost on export" {
		t.Errorf("after the create, ListItems gave %v", items)
	}
	// A list that is not JSON lines with an id and a title is refused.
	edit(t, root, "tracker/fake.sh", `printf '{"id": "%s", "title": "%s"}\n' "$id" "$title"`, `printf '{"id": "%s"}\n' "$id"`)
	if _, err := c.ListItems(); err == nil || !strings.Contains(err.Error(), "not a JSON object with an id and a title") {
		t.Errorf("a list without titles gave %v", err)
	}
}

func TestOpenItemsCheckNamesWorkForAClosedItem(t *testing.T) {
	root := copyFixture(t, "trackerlike")
	check := func() ([]string, []string, error) {
		c, err := New(root)
		if err != nil {
			t.Fatal(err)
		}
		return c.Run("open")
	}
	if p, n, err := check(); len(p) != 0 || len(n) != 0 || err != nil {
		t.Fatalf("the fixture gave %v, %v, %v", p, n, err)
	}
	// Item 2 closes, and its folder stays; a file sits outside any folder.
	if err := os.Rename(filepath.Join(root, "tracker/open/2.md"), filepath.Join(root, "tracker/closed/2.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs/work/loose.md"), []byte("# Loose\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, _, err := check()
	if err != nil || len(p) != 2 ||
		!strings.Contains(p[0], "docs/work/2/ is named for no item the tracker lists open") ||
		!strings.Contains(p[1], "docs/work/loose.md is working material outside a folder") {
		t.Errorf("got %q, %v", p, err)
	}
	// A tracker that cannot be reached fails the check, except inside the
	// pre-push hook, where it is noted.
	if err := os.WriteFile(filepath.Join(root, "tracker/down"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := check(); err == nil || !strings.Contains(err.Error(), "the tracker cannot be reached") {
		t.Errorf("with the tracker down, check gave %v", err)
	}
	t.Setenv(InHookEnv, "1")
	if p, n, err := check(); len(p) != 0 || len(n) != 1 || err != nil || !strings.Contains(n[0], "not checked against the tracker") {
		t.Errorf("with the tracker down inside the hook, check gave %v, %v, %v", p, n, err)
	}
}

func TestAReferenceToATrackerItemIsReportedInADecisionOrTheSpecification(t *testing.T) {
	root := copyFixture(t, "trackerlike")
	edit(t, root, "docs/decisions/N-001-a-note-is-kept-as-one-file.md", "(§1).", "(§1), until #2 is fixed.")
	edit(t, root, "docs/spec.md", "", "\nA note survives a full disk (#3).\n")
	// Elsewhere a reference is how a document points to an item, and an HTML
	// entity or an anchor is no reference.
	edit(t, root, "README.md", "", "\nAn em dash is &#8212; and a [link](#section-2).\n")
	c, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := c.Run("citations")
	if err != nil || len(p) != 2 ||
		p[0] != "docs/decisions/N-001-a-note-is-kept-as-one-file.md:6: cites the tracker item #2, which closes when it is done; state what the item asks in words, or the decision's scope (W-102)" ||
		!strings.HasPrefix(p[1], "docs/spec.md:7: cites the tracker item #3,") {
		t.Errorf("got %q, %v", p, err)
	}
	// A link to an item is open work in a decision too.
	edit(t, root, "docs/decisions/N-001-a-note-is-kept-as-one-file.md", "until #2 is fixed", "see https://tracker.example/acme/notes/items/2")
	c, _ = New(root)
	if p, _, _ := c.Run("decisions"); len(p) != 1 || !strings.Contains(p[0], "points to open work, \"https://tracker.example/acme/notes/items/2.\"") {
		t.Errorf("a link to an item gave %q", p)
	}
}

func TestFileModeHasNoTrackerChecks(t *testing.T) {
	root := copyFixture(t, "lendinglike")
	edit(t, root, "docs/decisions/L-002-the-branch-limits-reservations-on-each-card.md", "", "\nSee #2.\n")
	c, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"citations", "open"} {
		if p, n, err := c.Run(name); len(p) != 0 || len(n) != 0 || err != nil {
			t.Errorf("%s gave %v, %v, %v", name, p, n, err)
		}
	}
	if _, err := c.ListItems(); err == nil {
		t.Error("ListItems ran in file mode")
	}
}

// In tracker mode, a document in an item's folder is working material, with its
// fields, and the open list's bold openers are nowhere allowed.
func TestTrackerModeWorkingMaterialIsInFolders(t *testing.T) {
	c := fixture(t, "trackerlike")
	if !c.Cfg.isWork("docs/work/2/checkpoint.md") || !c.Cfg.isWork("docs/work/2/runs/one.md") || c.Cfg.isWork("docs/spec.md") {
		t.Error("isWork does not take an item's folder as working material")
	}
	l := fixture(t, "lendinglike")
	l.Cfg.Roles.Work = "docs/work"
	if l.Cfg.isWork("docs/work/2/checkpoint.md") {
		t.Error("in file mode, a document in a folder under docs/work is working material")
	}
	p := c.StructureProblems("README.md", []byte("# Title\n\n**A bold opener.** Text.\n"))
	if len(p) != 1 || !strings.Contains(p[0], "the opening sentence of a paragraph or list item in CLAUDE.md, may be (W-14)") {
		t.Errorf("got %q", p)
	}
}

func TestParseRefusesAnIncompleteTracker(t *testing.T) {
	full := `"kind": "github", "project": "o/r", "reference": "#(\\d+)", "link": "https://github.com/o/r/issues/{id}", "list": "l", "read": "r", "create": "c"`
	if _, err := Parse([]byte(`{"open_items": {"mode": "tracker", "tracker": {` + full + `}}}`)); err != nil {
		t.Fatalf("a complete tracker was refused: %v", err)
	}
	for _, src := range []string{
		`{"open_items": {"mode": "tracker"}}`,
		`{"open_items": {"mode": "tracker", "tracker": {"kind": "github"}}}`,
		`{"open_items": {"mode": "tracker", "tracker": {` + strings.Replace(full, `#(\\d+)`, `#\\d+`, 1) + `}}}`,
		`{"open_items": {"mode": "tracker", "tracker": {` + strings.Replace(full, `{id}`, `N`, 1) + `}}}`,
		`{"open_items": {"mode": "tracker", "tracker": {` + full + `}}, "roles": {"open": "docs/open.md"}}`,
		`{"open_items": {"tracker": {` + full + `}}}`,
		`{"open_items": {"mode": "jira"}}`,
	} {
		if _, err := Parse([]byte(src)); err == nil {
			t.Errorf("Parse(%s) accepted it", src)
		}
	}
}
