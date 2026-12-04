---
name: writing-review
description: Review documents or a commit message in this repository against the writing rules (br-rationale's writing.md and the project's rules file), for the rules that need a reader's judgment. Use when asked to review writing, before committing a change to a document, and as the last step of rewriting a document. Reports findings for a person to decide on; applies nothing.
---

# Writing review

This review covers the writing rules that need a reader. The deterministic rules are
enforced by the checks, and this skill runs those checks rather than repeating their
work. It
reports; it never edits the documents it reviews.

## 1. Read the configuration

Read `rationale.json` at the repository root. It names:

- `guide`, br-rationale's `writing.md` (by default `<subtree dir>/writing.md`), and
  `rules_files`, the project's own rules layered on it;
- `documents`, the globs of the documents a person reads;
- `roles`, which document is the open list, the agent instructions, the patterns and
  values documents, and where working material and explanations live, and in
  `documents_map` the file whose table says which document answers which question;
- `open_items`, whose `mode` is `tracker` when the open items are kept in an issue
  tracker rather than in the open list;
- `subtree`, whose `dir` is where br-rationale sits in the project, usually
  `rationale`.

The commands below run the rationale command through the launcher in the subtree,
`rationale/bin/rationale`; with another `subtree.dir`, put that directory in its
place. Run them from the repository root. In br-rationale's own repository, which
has no subtree, run `go run ./cmd/rationale` in its place.

## 2. Decide what to review

Review what the person named: files, a commit, or a commit message. If they named
nothing, review the Markdown files changed in the working tree and the index
(`git diff --name-only HEAD -- '*.md'`), and say which files that was.

Only documents a person reads are in scope: the files `documents` matches, commit
messages, and in tracker mode, open items. Instructions to a model, such as skills and
command prompts, are out of scope.

In tracker mode, an open item is reviewed from a file in a directory made for the run,
with `d="$(mktemp -d)"`:

- An item in the tracker, named by its ID: save it with
  `rationale/bin/rationale items read <id> > "$d/item-<id>.md"`, and review that file.
- A drafted item not yet created: save the draft as `$d/draft.md`, holding
  `# <title>`, a blank line, and the body, and review it before anybody runs
  `rationale/bin/rationale items create`. A created item is visible to the whole team,
  so the review comes first.

The title is the item's opening sentence, under W-50.

## 3. Read the rules

Read the guide and every rules file in full, every time. They are the only statement
of the rules; this skill says how to review against them, never what they are. If
something here seems to disagree with them, they win, and say so in the report.

Identify the kind of each document (decision, open item, pattern, value, explanation,
README, a kind the project's rules file defines, commit message) and read the
template for it, in the guide or the project's rules file.

## 4. Run the deterministic checks

```
rationale/bin/rationale review <file> <file>
rationale/bin/rationale check
```

The first runs the word, mark and structure checks on the named files even when
they are exempt, and the second runs every check on the whole project. For an open
item saved in `$d`, run `rationale/bin/rationale items check "$d/item-<id>.md"` in
place of `review`. Report their
output under its own heading, as check results, and do not report those problems
again as findings. Each rule index marks each rule checked or judgment; the checked
rules are the checks' job, and every judgment rule is this review's.

## 5. Review

Read each document whole before judging any part of it. For each rule an index marks
judgment, look for places the text breaks it. Report a finding only when you can name
the rule's ID and point to the sentence of the rules that the text breaks. When a
reading is arguable, report it as a question rather than a finding.

Read each pronoun against every noun before it in its own sentence as well as in the
sentences before. A pronoun that could mean the subject or the object, or a noun in an
earlier phrase, breaks W-03 even when nothing earlier than the sentence is in doubt,
and only a reader can tell which noun the pronoun means.

Check every citation's few words against what it cites. Open the decision, the
section or the file and confirm the words describe it and the fact attributed to
it is there. A citation that resolves but says something the source does not
support is a W-18 finding; the tests only prove the number exists. Check counts,
line numbers and quotations the same way, against the version the document says it
describes.

Check that each fact sits in the document whose question it answers, as the
documents map's table says (W-25).

### Length

A long item is not a finding. An item holds what its template says it holds, and
the rules keep items short by leaving out kinds of detail, never by compressing
what belongs. When an item is long because it holds detail of another kind, the
finding names that kind and where it belongs: what happened on the way goes in a
commit, the reasoning for a choice in a decision, what changed in the commit
message. Never propose a shorter wording of an explanation. An allusion or an
aphorism in place of an explanation is a failure, and a suggestion that
introduces one is worse than none.

### Suggestions

A suggestion is optional. When you give one, it must follow every rule itself, keep
every fact and reference of the text it replaces, and be no less explicit. If a fix
needs a fact you do not have, say what is missing instead of inventing it.

## 6. Verify the findings

Write the findings to a temporary file as a JSON array:

```json
[
  {
    "file": "docs/open.md",
    "quote": "text copied exactly from the source, Markdown included",
    "rule": "the rule's ID from an index, then the sentence it breaks, quoted",
    "problem": "what is wrong, in one or two sentences",
    "suggestion": "optional replacement text"
  }
]
```

`file` is relative to the repository root. For a commit message, save the message
to a temporary file and give its absolute path, and for an open item saved in `$d`,
give that file's absolute path.

Then run:

```
rationale/bin/rationale verify-findings <path>
```

It keeps each finding whose quote appears in its file, adds the line, and writes
the result to `<path>.verified`. It exits with status 1, listing them, for any
finding whose quote it could not find. Correct a dropped quote only by copying it again from the
file. If the text is not there, the finding was about text that does not exist:
discard it.

## 7. Report

Report from `<path>.verified`, grouped by file and in line order. Give each finding
its location as `file:line`, the quote, the rule's ID and sentence, the problem
and any suggestion.
Put the check results and any questions after the findings. Say how many findings
were dropped in step 6, so the person knows the review's error rate.

Apply nothing. The person decides what to change.
