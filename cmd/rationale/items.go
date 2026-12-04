package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	rationale "github.com/Blue-Rocket/br-rationale"
)

const itemsUsage = `usage: rationale items <command>

  list                              print each open item as a line of JSON
  read <id>                         print the item as Markdown
  check <file>                      run the word and structure checks on an item
                                    saved as Markdown, such as one read, or a draft
  create --title <title> --body-file <file>
                                    create the item in the tracker and print its ID

Each works only in tracker mode. list, read and create run the commands
rationale.json names under open_items.tracker. In file mode, rationale review checks
the open list.
`

// items runs the tracker's commands for a project in tracker mode, so that the
// skills and the agent reach the tracker one way.
func items(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, itemsUsage)
		return 2
	}
	c, ok := project(stderr)
	if !ok {
		return 2
	}
	cmd, args := args[0], args[1:]
	if !c.Cfg.IsTracker() {
		fmt.Fprintf(stderr, "rationale: %s keeps the open items in %s, not in a tracker\n", rationale.ConfigFile, openListName(c))
		return 2
	}
	switch {
	case cmd == "list" && len(args) == 0:
		list, err := c.ListItems()
		if err != nil {
			fmt.Fprintf(stderr, "rationale: %v\n", err)
			return 2
		}
		enc := json.NewEncoder(stdout)
		for _, it := range list {
			enc.Encode(it)
		}
		return 0
	case cmd == "read" && len(args) == 1:
		md, err := c.ReadItem(args[0])
		if err != nil {
			fmt.Fprintf(stderr, "rationale: %v\n", err)
			return 2
		}
		stdout.Write(md)
		return 0
	case cmd == "check" && len(args) == 1:
		src, err := os.ReadFile(args[0])
		if err != nil {
			fmt.Fprintf(stderr, "rationale: %v\n", err)
			return 2
		}
		problems := c.DocumentProblems(args[0], src)
		for _, p := range problems {
			fmt.Fprintf(stdout, "%s:%s\n", args[0], p)
		}
		fmt.Fprintf(stdout, "rationale items check: %s\n", count(len(problems), "problem"))
		if len(problems) > 0 {
			return 1
		}
		return 0
	case cmd == "create":
		fs := flag.NewFlagSet("items create", flag.ContinueOnError)
		fs.SetOutput(stderr)
		title := fs.String("title", "", "the item's title")
		body := fs.String("body-file", "", "the file holding the item's body")
		if err := fs.Parse(args); err != nil || *title == "" || *body == "" || fs.NArg() != 0 {
			fmt.Fprint(stderr, itemsUsage)
			return 2
		}
		if _, err := os.Stat(*body); err != nil {
			fmt.Fprintf(stderr, "rationale: %v\n", err)
			return 2
		}
		id, err := c.CreateItem(*title, *body)
		if err != nil {
			fmt.Fprintf(stderr, "rationale: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, id)
		return 0
	}
	fmt.Fprint(stderr, itemsUsage)
	return 2
}

func openListName(c *rationale.Checker) string {
	if c.Cfg.Roles.Open == "" {
		return "a file"
	}
	return c.Cfg.Roles.Open
}
