## How we keep the reasoning written down

- **Use the `decisions` skill before proposing a change to how anything here works.**
  It finds the decisions that govern an area. They record why each choice was made,
  and the alternatives somebody would be likely to propose again, and several choices
  that look awkward have something depending on them. Add an entry whenever a real
  choice about the system is made. Never renumber: a reversed decision becomes a
  tombstone, and the reason for reversing it goes in the replacing decision's
  Rejected field.
- **Read the writing rules before writing any document or commit message**, and
  follow them. They are br-rationale's `writing.md` and the project's rules file, which
  `rationale.json` names, and they hold a template for each kind of item.
- **Put each fact in the document the documents map names for its question.**
  Putting an answer in the wrong document is how documents rot. The map is the table
  in the file that `roles.documents_map` in `rationale.json` names.
- **Read the code before characterizing it.** A search result shows the line that
  mentions something, not what the function does, so read the function.
- **Check `git log` before concluding something was removed.** `git log -S` across
  all commits answers "was this ever written?", which is a different question from
  "is it here now?".
- **Cite nothing you have not confirmed exists, and check what the entry says.** A
  citation can name an entry that exists and holds something other than what the
  citing text says of it, and only reading the entry shows that.
- **Run the tests, `git commit` and `git push` each as a command of its own.** Run
  the tests first, commit only once they have passed, and then push, because a commit
  joined to a pipeline such as `go test ./... | tail && git commit` commits on the
  pipeline's last status, so a failing test does not stop it. A hook in the project's
  Claude Code settings denies a commit or a push joined to anything else. In a project
  whose `rationale.json` names its tests, `rationale test` runs them and records the
  tree that passed. A git pre-commit hook refuses a commit whose tree has no record,
  whoever runs it, and a pre-push hook runs the whole suite on a commit it sends that
  has none, and refuses the push when the suite fails.
- **Check changed decisions against the rest before pushing them.** Whether a
  decision contradicts another, revives an alternative another rejected, or leaves an
  earlier entry unrewritten takes reading both, which is a judgment and not a test. So
  a push that changes the decision log is stopped by a hook in the project's Claude
  Code settings until the `decision-consistency` skill has run for that commit, in a
  subagent, and its findings go to the person.
- **Review each push against the values.** Whether a change keeps a value is a
  judgment about what the change gives up and for whom, which no test can make. So in
  a project whose `rationale.json` names a values file that exists, every push that
  sends a commit is stopped by a hook in the project's Claude Code settings until the
  `values-review` skill has run for the commit at its head, in a subagent, and its
  findings go to the person.
- **Corrections are clean replacements.** Leave no superseded text, and do not narrate
  what the old text said.
- **Give every citation a few words**, such as "D-054 (verification gates sync)"
  rather than "D-054", in conversation as well as in files.
- **Record an open item in three steps: draft it, review it, then add it.** Draft the
  item in the form the writing rules give it, and run the `writing-review` skill on the
  draft. In file mode, add it to the open list. In tracker mode, which
  `open_items` in `rationale.json` names, create it with
  `rationale items create` only after the person approves the reviewed draft, because
  a posted item is visible to the whole team at once and cannot be quietly corrected.
- **An open item is removed when it is done, never marked done.** In file mode it is
  deleted from the open list, and in tracker mode it is closed by the tracker's
  convention. Items are grouped by milestone, and nothing records a milestone once its
  last item is gone (W-53).
- **The decision log holds only decisions about the system.** How documents are
  written, where a thing goes and how they are checked are rules in the writing rules
  (W-28).
- **Edit br-rationale's files in br-rationale, or send an edit made here back.** The
  sync check in the whole suite fails while the subtree differs from the br-rationale
  commit the project last synced to.
