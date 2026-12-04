package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestItemsReachTheTracker(t *testing.T) {
	root := fixture(t, "trackerlike")
	code, out, errOut := runIn(t, root, "", "items", "list")
	if code != 0 || out != `{"id":"2","title":"A note saved while the disk is full is lost without a message"}`+"\n"+`{"id":"3","title":"Whether a note's title may repeat another's is not decided"}`+"\n" {
		t.Errorf("list gave %d: %s%s", code, out, errOut)
	}
	code, out, errOut = runIn(t, root, "", "items", "read", "2")
	if code != 0 || !strings.HasPrefix(out, "# A note saved while the disk is full") {
		t.Errorf("read gave %d: %s%s", code, out, errOut)
	}
	// An item read or drafted is checked wherever it is saved.
	saved := filepath.Join(t.TempDir(), "2.md")
	if err := os.WriteFile(saved, []byte(out+"\nThe fix is robust.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runIn(t, root, "", "items", "check", saved)
	if code != 1 || !strings.Contains(out, saved+`:8: "robust" (W-23)`) {
		t.Errorf("check gave %d: %s", code, out)
	}
	body := filepath.Join(t.TempDir(), "body.md")
	if err := os.WriteFile(body, []byte("What happens now.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = runIn(t, root, "", "items", "create", "--title", "A note's tags are lost on export", "--body-file", body)
	if code != 0 || out != "4\n" {
		t.Errorf("create gave %d: %s%s", code, out, errOut)
	}
	if code, _, errOut := runIn(t, root, "", "items", "create", "--title", "x"); code != 2 || !strings.Contains(errOut, "usage") {
		t.Errorf("create without a body gave %d: %s", code, errOut)
	}
	// The whole check fails while the tracker cannot be reached.
	write(t, root, "tracker/down", "")
	code, out, _ = runIn(t, root, "", "check", "open")
	if code != 1 || !strings.Contains(out, "could not run: the tracker's list command failed") {
		t.Errorf("check with the tracker down gave %d: %s", code, out)
	}
	if code, _, errOut := runIn(t, root, "", "items", "list"); code != 2 || !strings.Contains(errOut, "the tracker cannot be reached") {
		t.Errorf("list with the tracker down gave %d: %s", code, errOut)
	}
}

func TestItemsRefuseInFileMode(t *testing.T) {
	root := fixture(t, "lendinglike")
	if code, _, errOut := runIn(t, root, "", "items", "list"); code != 2 || !strings.Contains(errOut, "keeps the open items in docs/open.md, not in a tracker") {
		t.Errorf("list in file mode gave %d: %s", code, errOut)
	}
	if code, _, errOut := runIn(t, root, "", "items", "check", filepath.Join(root, "docs/open.md")); code != 2 || !strings.Contains(errOut, "not in a tracker") {
		t.Errorf("check in file mode gave %d: %s", code, errOut)
	}
}

// The pre-push hook tells the suite it runs that it runs inside the hook, where a
// tracker that cannot be reached is noted rather than reported.
func TestGitPrePushTellsTheSuiteItRunsInTheHook(t *testing.T) {
	root, _ := testRepo(t)
	write(t, root, "rationale.json", `{"tests": {"full": "test -n \"$RATIONALE_IN_HOOK\""}}`)
	gitT(t, root, "add", "-A")
	gitT(t, root, "commit", "-q", "--no-verify", "-m", "second")
	head := gitT(t, root, "rev-parse", "HEAD")
	push := "refs/heads/main " + head + " refs/heads/main 0000000000000000000000000000000000000000\n"
	if code, _, errOut := runIn(t, root, push, "hook", "git-pre-push", "origin", "url"); code != 0 {
		t.Errorf("the hook gave %d: %s", code, errOut)
	}
	if code, _, _ := runIn(t, root, "", "test", "--full"); code != 1 {
		t.Errorf("outside the hook, the variable was set")
	}
}
