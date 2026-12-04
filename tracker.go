package rationale

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// A project in tracker mode keeps its open items in an issue tracker, and
// reaches it only through the three commands its configuration names, so that
// br-rationale knows no tracker's interface and holds no credentials.

// InHookEnv is set in the environment of the whole suite that the git pre-push
// hook runs. A tracker that cannot be reached there is noted rather than
// reported, since a hook exists to stop what it can check, and a tracker that is
// down or a machine that is offline is neither the change's fault nor something
// the change can fix.
const InHookEnv = "RATIONALE_IN_HOOK"

// An Item is one open item, as the tracker's list command prints it.
type Item struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Group is the milestone or label the item is grouped under, if any.
	Group string `json:"group,omitempty"`
}

// trackerCommand runs one of the tracker's commands with args at the root, and
// returns what it prints.
func (c *Checker) trackerCommand(name, command string, args ...string) ([]byte, error) {
	t := c.Cfg.OpenItems.Tracker
	cmd := exec.Command("sh", append([]string{"-c", command + ` "$@"`, "sh"}, args...)...)
	cmd.Dir = c.Root
	cmd.Env = append(os.Environ(), "RATIONALE_TRACKER_KIND="+t.Kind, "RATIONALE_TRACKER_PROJECT="+t.Project)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if i := strings.LastIndex(msg, "\n"); i >= 0 {
			msg = msg[i+1:]
		}
		if msg != "" {
			return nil, fmt.Errorf("the tracker's %s command failed: %v: %s", name, err, msg)
		}
		return nil, fmt.Errorf("the tracker's %s command failed: %v", name, err)
	}
	return out, nil
}

// ListItems runs the tracker's list command and returns the open items.
func (c *Checker) ListItems() ([]Item, error) {
	if !c.Cfg.IsTracker() {
		return nil, fmt.Errorf("the project keeps its open items in a file, not a tracker")
	}
	out, err := c.trackerCommand("list", c.Cfg.OpenItems.Tracker.List)
	if err != nil {
		return nil, err
	}
	var items []Item
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var it Item
		if err := json.Unmarshal([]byte(line), &it); err != nil || it.ID == "" || it.Title == "" {
			return nil, fmt.Errorf("the tracker's list command printed line %d, %q, which is not a JSON object with an id and a title", n, firstWords(line))
		}
		items = append(items, it)
	}
	return items, sc.Err()
}

// ReadItem runs the tracker's read command for the item id, and returns the
// item as Markdown.
func (c *Checker) ReadItem(id string) ([]byte, error) {
	if !c.Cfg.IsTracker() {
		return nil, fmt.Errorf("the project keeps its open items in a file, not a tracker")
	}
	out, err := c.trackerCommand("read", c.Cfg.OpenItems.Tracker.Read, id)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(out, []byte("# ")) {
		return nil, fmt.Errorf("the tracker's read command printed no \"# <title>\" line first for %s", id)
	}
	return out, nil
}

// CreateItem runs the tracker's create command with the title and the file
// holding the body, and returns the new item's ID.
func (c *Checker) CreateItem(title, bodyFile string) (string, error) {
	if !c.Cfg.IsTracker() {
		return "", fmt.Errorf("the project keeps its open items in a file, not a tracker")
	}
	out, err := c.trackerCommand("create", c.Cfg.OpenItems.Tracker.Create, title, bodyFile)
	if err != nil {
		return "", err
	}
	id := strings.TrimSpace(string(out))
	if id == "" || strings.ContainsAny(id, " \n/") {
		return "", fmt.Errorf("the tracker's create command printed %q, which is not an item's ID", firstWords(id))
	}
	return id, nil
}

// OpenItemProblems checks, in tracker mode, that each entry in the
// working-material directory is a folder named for the ID of an item the
// tracker lists open (W-19). It returns a note instead of a problem when the
// tracker cannot be reached inside the git pre-push hook.
func (c *Checker) OpenItemProblems() (problems, notes []string, err error) {
	if !c.Cfg.IsTracker() || c.Cfg.Roles.Work == "" {
		return nil, nil, nil
	}
	work := strings.TrimSuffix(c.Cfg.Roles.Work, "/")
	entries, err := os.ReadDir(filepath.Join(c.Root, filepath.FromSlash(work)))
	if os.IsNotExist(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if len(entries) == 0 {
		return nil, nil, nil
	}
	items, err := c.ListItems()
	if err != nil {
		if os.Getenv(InHookEnv) != "" {
			return nil, []string{fmt.Sprintf("the working material in %s/ is not checked against the tracker: %v", work, err)}, nil
		}
		return nil, nil, err
	}
	open := map[string]bool{}
	for _, it := range items {
		open[it.ID] = true
	}
	for _, e := range entries {
		name := work + "/" + e.Name()
		switch {
		case !e.IsDir():
			problems = append(problems, fmt.Sprintf("%s is working material outside a folder; put it in %s/<ID>/, named for the item it serves (W-19)", name, work))
		case !open[e.Name()]:
			problems = append(problems, fmt.Sprintf("%s/ is named for no item the tracker lists open; move what stays true to a durable record or an open item, and delete the folder (W-19)", name))
		}
	}
	sort.Strings(problems)
	return problems, nil, nil
}

// trackerReference returns the tracker's reference pattern, or nil in file mode.
func (c *Checker) trackerReference() *regexp.Regexp {
	if !c.Cfg.IsTracker() {
		return nil
	}
	return regexp.MustCompile(c.Cfg.OpenItems.Tracker.Reference)
}

// trackerLink returns a pattern matching the address of any of the tracker's
// items, or "" in file mode.
func (c *Checker) trackerLink() string {
	if !c.Cfg.IsTracker() {
		return ""
	}
	parts := strings.SplitN(c.Cfg.OpenItems.Tracker.Link, "{id}", 2)
	return regexp.QuoteMeta(parts[0]) + `\S+`
}

// ItemReferenceProblems returns each reference to a tracker item in src, a
// decision or the specification, as "line: problem" (W-102).
func (c *Checker) ItemReferenceProblems(src string) []string {
	re := c.trackerReference()
	if re == nil {
		return nil
	}
	var problems []string
	for _, m := range re.FindAllStringSubmatchIndex(src, -1) {
		ref := strings.TrimLeft(strings.TrimSpace(src[m[0]:m[1]]), "([")
		problems = append(problems, problemf([]byte(src), m[2], "cites the tracker item %s, which closes when it is done; state what the item asks in words, or the decision's scope (W-102)", ref))
	}
	return problems
}

// AllItemReferenceProblems checks every decision and the specification for a
// reference to a tracker item (W-102).
func (c *Checker) AllItemReferenceProblems() ([]string, error) {
	if !c.Cfg.IsTracker() {
		return nil, nil
	}
	var files []string
	if c.Cfg.Decisions != nil {
		d, err := c.DecisionFiles()
		if err != nil {
			return nil, err
		}
		files = append(files, d...)
	}
	if c.Cfg.Spec != nil {
		files = append(files, c.Cfg.Spec.Path)
	}
	var problems []string
	for _, f := range files {
		src, err := c.read(f)
		if err != nil {
			return nil, err
		}
		for _, p := range c.ItemReferenceProblems(string(src)) {
			problems = append(problems, f+":"+p)
		}
	}
	return problems, nil
}
