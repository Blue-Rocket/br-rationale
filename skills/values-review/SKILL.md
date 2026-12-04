---
name: values-review
description: Review a change against the project's values file, reading the code as well as the documents, and report for each value where the change keeps it, where it may break it, and what the change gives up and for whose benefit. Use before a push, when the push hook asks for it, when asked to check a change against the values, and once over every active decision. Runs in a subagent and reports; it edits nothing.
context: fork
agent: general-purpose
background: false
---

# Values review

A project's values file states what the project holds itself to, and every session
reads it. Whether a change keeps a value is a judgment about what the change gives up
and for whom, which takes reading the change beside the value. This review reads a change beside
the values and reports, for each value, where the change keeps it, where it may break
it, and what it gives up and for whom. A value is most often broken in code: a new log
line, a new destination for data, a slower or noisier path, a removed check, or a
default that suits the maintainer more than the user. So this review reads the code a
change touches, not only its documents. It reports and never edits anything. The
person decides what to change.

## 1. Read the configuration and the values

Read `rationale.json` at the repository root. `roles.values` names the values file. If
it names none, or the file does not exist, say so and stop. `decisions` names the
decision log's directory (`<dir>`) and prefix (`<P>`), `spec` the specification,
`roles.open` the open list, `open_items` whether the open items are kept in a tracker
instead, `roles.agent` the files loaded into every session, and `citation_sources` the
files that may cite a decision, which is where the code that builds one is found.

In tracker mode, the open items are not files in the repository. Read them once into
`$d`, the directory section 2 makes for the run, and search it wherever this review
reads the open list:

```
rationale/bin/rationale items list > "$d/items.jsonl"
for id in $(sed 's/^{"id":"\([^"]*\)".*/\1/' "$d/items.jsonl"); do
  rationale/bin/rationale items read "$id" > "$d/item-$id.md"
done
```

In br-rationale's own repository, run `go run ./cmd/rationale` in place of
`rationale/bin/rationale`.

Read the values file whole. Each paragraph under its title is one value. A value has
no ID and no number, so name one in a finding only by quoting its words: the shortest
clause that holds the commitment the finding bears on, copied exactly, such as "the
user is told that it exists" or "made noisy". Never write "the first value" or "value
2". When a sentence lists several commitments, each item is its own, and a finding
quotes the item it is about. A finding that bears on two commitments is two findings.

Commands below run the rationale command through the launcher in the subtree,
`rationale/bin/rationale`; with another `subtree.dir`, put that directory in its
place. In br-rationale's own repository, run `go run ./cmd/rationale` in its place.

## 2. Choose the mode

- **A change**, the default. Review the commits named in the arguments, as a range
  such as `a1b2c3..HEAD` or a list of commits. With no arguments, review what the push
  would send, `@{upstream}..HEAD`, or `origin/main..HEAD` when there is no upstream.
  If the range holds no commit, say so and stop. Follow sections 3, 5, 6 and 7.
- **Existing decisions**, run once when a project starts using this review, or when
  its values change. The arguments say "existing decisions", and may name a range of
  decision numbers, such as `D-100..D-199`. Follow sections 4, 5, 6 and 7.

Keep every file this review writes in one directory made for the run, with
`d="$(mktemp -d)"`, since other reviews may be running at the same time.

## 3. Read the change

Save the diff in a directory of its own, so that a finding about removed text has a
file to quote:

```
git log --format='%h %s%n%b' <range>
git diff --stat <range>
git diff <range> > "$d/values-review.diff"
```

Read every commit message, then the diff, file by file, in this order, since a value
is broken most often in the first:

1. Code: every source file, script, hook, build file and configuration file.
2. The decisions the range adds or changes, each read whole.
3. The specification, the README, the agent instructions and any document that tells
   a user what the program does.
4. Everything else, such as the open list and working material. In tracker mode, the
   open items are not in the diff; read the ones the change names, or that name what
   it changes, from `$d`.

Read code as code, not as a diff. For each changed function, read the whole function
as it stands at the end of the range, and read its callers far enough to know when it
runs: at every start, on every request, only on a command a user types, or only in a
test. A new call whose effect matters to a value, such as a request, a write or a
wait, is followed to what it does. A change to a test is read for what it stops
checking as well as what it adds.

Leave out generated files, vendored code and lock files, and say which files were left
out. When the diff is too large to read whole, read the code and the decisions whole,
read the other documents by their changed lines, and say so in the report.

Look in what the change adds and in what it removes for each of these. They are where
values are kept or broken in any project; the values file says which of them matter
here.

- **A new destination for data.** A network request, a new host or service, telemetry,
  an error report, a file written outside the program's own state, or a log line that
  carries what a user wrote or did.
- **Something a person sees or must do.** A new message, prompt, warning, question,
  step, account, dependency or migration, or output added to a place that was quiet.
- **A slower or less reliable path.** A new call on a path that runs often, a wait, a
  retry, a longer timeout, a new way to fail, or a failure that now stops the program
  where it used to carry on.
- **A changed default.** Something on that was off, kept that was deleted, or shared
  that was private, and in each case whom the new default suits.
- **A removed protection.** A check, refusal, limit, test or confirmation taken out or
  weakened, or an error that is now ignored.
- **Who benefits.** What the change makes easier, cheaper or possible, and for whom:
  the user, another user, the maintainer, an operator, or a third party.
- **What the user is told.** Where a value asks that users be told something, whether
  the change tells them, in what the program shows or in the documents they read.

## 4. Read the existing decisions

List the active decisions, those whose status is "active" or "not built":

```
rg -l 'Status:\*\* (active|not built)' <dir> | sort
```

Keep only those in the range the arguments name, by the number in each file name, such
as with `awk -F'[-/]' '$3+0 >= 100 && $3+0 <= 199'` for `docs/decisions` and `D-`. With more than about 40, split the
list into batches of about 40 by number. Where the Agent tool is available, run each
batch in a subagent of its own, giving it the values file's path, the list of
commitments quoted as section 1 says, the batch's file names, and this section and
sections 5 and 6, and have it return its verified findings in the form of section 6,
its count of decisions that keep the values, and its questions. Every batch then
quotes the same commitments, so that the findings group under one heading each; otherwise read the batches in turn. Combine the batches' findings
before section 7.

For each decision, read every field: **Decision.**, **Rejected.**, **Limits.**,
**Revisit when** and any field the project adds, since the reasons a trade was made are
often in the later ones. For each value, ask:

- Does what the decision chooses keep the value, or give up some of it?
- When it gives something up, such as privacy, speed, quiet or a user's control, whose
  benefit do its reasons name? A reason that serves only the maintainer, such as less
  code to write, fewer cases to test, or data the maintainer wants, is the case to
  report.
- Does a rejected alternative name the choice the value favours, and does the reason
  for rejecting it rest on a benefit to someone other than the user?
- Does the decision say something the user is told, where a value asks for it, and is
  it told?

Read the code that builds a decision, found with `rg -l '<P>NNN\b'` over the files
`citation_sources` names, only where the decision's text leaves open how it bears on
a value: one that names a log, a destination, a default, a wait or a disclosure
without saying what it holds or when it runs. Do not read the code of every decision.
Whether the user is told about something is answered where users read, so read the
specification's section and the README on it before reporting that they are not. When a
decision rests on one outside the batch, name that decision with its few words and
leave it to its own batch.

Report a decision that keeps a value only where the decision is made for that value,
or trades something else away in its favour. Count the rest, rather than listing them.

## 5. Judge each finding

Every finding is one of three kinds:

- **keeps**: where the change or decision keeps the value, at a place in the text;
- **may break**: where it may break the value: what happens, to whom, and when;
- **gives up**: what it trades away, and for whose benefit, even where no value is
  broken.

Report a finding only when you can quote both the value's words and the text at the
place the finding is about. Before reporting that code breaks a value, confirm by
reading the code that the path runs in the situation the finding describes, by
default and not only in a test, and that nothing after it undoes the effect, such as a
log line that a level filters out or a request behind a setting that is off. Where
confirming needs a run you cannot make, report a question instead.

Where the maintainer also runs a service the change serves, as an operator, and the
values file does not say whether a benefit to that service counts as the maintainer's,
report the trade as a question that names both readings.

When an active decision records the trade-off a finding describes, name the decision
with its few words in the finding. The finding stands: the decision shows the choice
was made on purpose, and the person judges whether it keeps the value.

Report a reading that is arguable as a question, and give it a quote too, so that it
is verified with the findings. Do not report wording or style,
which the writing-review skill covers, disagreements between decisions, which the
decision-consistency skill covers, or a defect that bears on no value.

## 6. Verify the findings

Write every finding, of each kind, to a temporary file as a JSON array:

```json
[
  {
    "file": "src/server.go",
    "quote": "text copied exactly from the file, at the place the finding is about",
    "rule": "the value's words, quoted exactly from the values file",
    "problem": "may break: what happens, to whom and when, in one or two sentences",
    "suggestion": "optional: what would keep the value"
  }
]
```

`problem` starts with the finding's kind, `keeps:`, `may break:`, `gives up:` or
`question:`, and names any decision it bears on with its few words. Quote enough text to
occur once in the file, since the check gives the line of the first place it finds.
A quote may run across a line break in the file: write it with a space where the line breaks, since
the check compares text with its runs of white space made one space. A decision
counted in section 4 as keeping the values gets no entry.
`file` is relative to the repository root. For text the change removes, `file` is
the absolute path of the saved diff, the quote is copied from it, without the
leading `-`, and `problem` names the file the text was removed from. A finding that
rests on two places quotes the one where the effect happens, and names the other in
`problem` as `file:line`. Add one entry for each value a finding quotes, with the values file as
`file`, the value's words as `quote`, and `value` as `problem`, so that the value's
words are checked too.

Then run:

```
rationale/bin/rationale verify-findings <path>
```

It keeps each finding whose quote appears in its file, adds the line, and writes the
result to `<path>.verified`. It exits with status 1, listing them, for any finding
whose quote it could not find. Correct a dropped quote only by copying it again from
the file. If the text is not there, discard the finding, and when a value's words are
dropped, copy them again from the values file and check every finding that quotes
them.

## 7. Record that the review ran, and report

After a review of a change whose range ends at `HEAD`, record that it ran for the
commit being pushed, whatever it found, so that the push hook lets the push through:

```
mkdir -p "$(git rev-parse --git-dir)/values-review" &&
  touch "$(git rev-parse --git-dir)/values-review/$(git rev-parse HEAD)"
```

Record nothing after a review of existing decisions, or of a range that does not end
at `HEAD`, since neither reviewed what the push sends.

Then report from `<path>.verified`, grouped by value, with the value's words quoted
as the heading of each group. Under each, give the findings of each kind in the order
keeps, may break, gives up, each with its location as `file:line`, the quote, and what
it means. Where nothing in the change bears on a value, say so in one line. Then say
what was read: the commits or the decisions and how many, the files left out, and
whether any part was read by its changed lines only. Say how many findings were
dropped in section 6, so the person knows the review's error rate. End with the
questions, if any.

Apply nothing. The person decides what to change.
