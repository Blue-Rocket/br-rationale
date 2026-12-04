# br-rationale

br-rationale keeps a project's written reasoning true, consistent and findable, for
the people working on the project and for the AI agents working with them. It holds
the rules for how each kind of document is written and where each fact belongs, the
form of a decision record with its reasons and the alternatives it rejected, and the
tools that check the wording, the structure, the citations and the decisions. A
project in any language takes it in as a git subtree and configures it with one file.

It is not yet published, and no project has taken it in yet. It is licensed under the
Apache License 2.0, in `LICENSE`.

## What a project gets

- `writing.md`, the rules for every document, each with an ID, and a template for each
  kind of item: a decision, an open item, a pattern, a value, an explanation and a
  commit message.
- The `rationale` command, which checks the rules a program can decide, run through
  the launcher `bin/rationale`. A Go project can call the same checks from its tests
  as a Go package instead.
- Four Claude Code skills: `writing-review` reviews a document against the rules no
  program can decide, `decisions` finds the decisions that govern an area,
  `decision-consistency` reads changed decisions against the others before a push, and
  `values-review` reads a change against the project's values before a push.
- A Claude Code hook on Bash that denies a `git commit` or a `git push` joined to any
  other command, stops a push changing the decision log until
  `decision-consistency` has run for that commit, and, in a project that names a
  values file that exists, stops every push that sends a commit until `values-review`
  has run for the commit at its head.
- `rationale test`, which runs the project's tests and records the tree that passed,
  a git pre-commit hook that refuses a commit whose tree has no such record, and a git
  pre-push hook that runs the whole suite before a push on a commit that has none.
- `agent.md`, the working rules an agent needs in every session, for the project's
  `CLAUDE.md` to import.
- Scripts in `trackers/github/` for a project that keeps its open items as GitHub
  issues rather than in a file, as "Open items in a file or a tracker" describes.

A project keeps what is its own: its values, the patterns it has selected, its
specification, its decisions, its documents map, and a rules file for the documents
only it has, such as a registry of what it relies on in other software. The rules on
a specification are in `writing.md`, and apply only to a project that names one.

## Taking it in

Add the subtree at `rationale/`, from the project's root:

```sh
git subtree add --prefix=rationale <br-rationale repository> main --squash
```

Write `rationale.json` at the project's root (see "Configuration"), and run the
checks once to see where the project stands:

```sh
rationale/bin/rationale check
```

Link each skill into the project's skills directory, so that Claude Code finds it:

```sh
mkdir -p .claude/skills
for s in writing-review decisions decision-consistency values-review; do
  ln -s ../../rationale/skills/$s .claude/skills/$s
done
```

Claude Code 2.1.328 listed a skill whose directory under `.claude/skills/` was a
symbolic link into the subtree, and did not list it once the link was removed (run on
2026-12-04 with `claude -p --model haiku`, asking for the skills available). A project
that cannot use links, such as one checked out on Windows without them, copies the
directories instead, and copies them again after each update.

Add the Bash hook to `.claude/settings.json`, merging `hooks/settings.json` into the
settings the project has. Name the project's tests in `rationale.json` and install the
git hooks, as "Testing before each commit and push" describes. Import the agent's working rules in `CLAUDE.md`, with a line
that holds only `@rationale/agent.md`.

Last, with `subtree` set in `rationale.json`, run
`rationale/bin/rationale record-sync`. It writes `rationale.sync`, which names the
br-rationale commit the subtree holds and that commit's tree. Commit it with the
rest.

## Running the checks

`rationale/bin/rationale check` runs every check on the project, prints each problem
on a line of its own, most as `<file>:<line>: <problem> (<rule>)`, under a line
naming the check that found it, and exits with status 1 when it finds one, so it can
gate whatever the project already runs. `rationale check citations decisions` runs
only the checks named, and `-short` leaves out the sync check, so that an edit to the
subtree can be committed before it is sent back (see "Updating, and sending changes
back"). Run it from anywhere in the project: it reads `rationale.json` from the
nearest directory at or above the current one.

In a Go project's tests, either run the command:

```go
func TestRationale(t *testing.T) {
	out, err := exec.Command("../../rationale/bin/rationale", "check").CombinedOutput()
	if err != nil {
		t.Fatalf("%s", out)
	}
}
```

or call the package, as "The Go package" describes. In a Node project, add it to the
test script in `package.json`:

```json
"scripts": {
  "test": "rationale/bin/rationale check && node --test"
}
```

In a Makefile:

```make
check-docs:
	rationale/bin/rationale check
```

To run the check before each commit, put it in the short test command. The git
pre-commit hook requires a pass of that command, as "Testing before each commit and
push" describes:

```json
"tests": {"short": "rationale/bin/rationale check -short && npm test", "full": "rationale/bin/rationale check && npm test"}
```

In CI, run `rationale/bin/rationale check` as a step of its own. The launcher keeps the
build it downloads in its cache directory, so a CI system that keeps
`~/.cache/br-rationale` between runs downloads each version once.

## Testing before each commit and push

A commit waits on a pass of the project's short suite on the tree it records, and a
push waits on a pass of the whole suite on the tree of the commit at the head of each
ref it sends. The test
result gates the commit only when the tests run as a command of their own: a commit
joined to a pipeline, such as `go test ./... | tail && git commit`, commits on the
pipeline's last status, so a failing test does not stop it. The git hooks read a
record of the tree that passed, so they hold whoever commits, an agent or a person,
and whatever command came before.

The flow, each step a command of its own:

1. Stage every change.
2. Run `rationale/bin/rationale test`.
3. Run `git commit`.
4. Before pushing, run `rationale/bin/rationale test --full`.
5. Run `git push`.

### The record

`rationale test` runs the `short` command from `tests` in `rationale.json`, and
`rationale test --full` runs the `full` one, each with `sh -c` at the project's root.
Before it runs anything, it refuses when a tracked file differs from what is staged or
when a file that is not ignored is untracked, because the tests read the working tree
and the record names the staged tree, and the two must hold the same files. It takes
the staged tree with `git write-tree`, runs the command, and records nothing when the
command fails or when the files changed while it ran. When the short suite passes, it
writes a file named for the tree in `suite-passed-short/` in the git directory. When
the whole suite passes, it writes one in `suite-passed/` as well, so a pass of the
whole suite also lets a commit through. The file holds the command and the time, and
the hooks read only whether it exists. The git directory is the one
`git rev-parse --git-dir` names, so each linked worktree keeps its own records.

After a commit, the staged tree is the commit's tree, so `rationale test --full` run
after committing records the tree the pre-push hook checks.

A project that runs its tests through a script of its own, which also records its
passes, keeps the script. It names the script as the test command, or runs the script
in place of `rationale test`, as long as the script writes the same files:
`<git dir>/suite-passed-short/<tree>` for the short suite, and
`<git dir>/suite-passed/<tree>` for the whole one, with `<tree>` the full hash
`git write-tree` prints. The hooks accept a file of any content.

Examples of `tests` in other languages:

```json
"tests": {"short": "npm test", "full": "npm test && npm run e2e"}
```

```json
"tests": {"short": "python -m pytest -q -m 'not slow'", "full": "python -m pytest -q"}
```

```json
"tests": {"full": "make test"}
```

### The git hooks

`rationale hook git-pre-commit` refuses a commit unless the short suite, or the whole
one, has passed on the tree the commit records. That tree is the index git commits
from, which for `git commit -a` or a commit of named paths includes what was not
staged. `rationale hook git-pre-push` refuses a push unless the whole suite has passed
on the tree of the commit at the head of each ref it sends. A project whose
`rationale.json` has no `tests` commits and pushes as before, and one whose
`rationale.json` cannot be read is refused.

The hooks are the scripts in `rationale/githooks/`. In a project with no hooks directory of
its own, point git at it, once in each clone:

```sh
git config core.hooksPath rationale/githooks
```

A setting in `.git/config` is not committed, so a project that wants every clone set
can set it from a Claude Code `SessionStart` hook, as a command that ends with
`exit 0`, and say in its README that a clone used without Claude Code needs the
command once.

A project that already sets `core.hooksPath` to a directory of its own, such as
`.githooks`, runs rationale's hooks from its own. A pre-commit hook runs rationale's
and stops when it refuses:

```sh
#!/bin/sh
rationale/githooks/pre-commit || exit 1
# the project's own pre-commit checks follow
```

Git gives a pre-push hook the refs it pushes on standard input, which can be read only
once, so a pre-push hook that runs more than one check saves the input first:

```sh
#!/bin/sh
refs=$(cat)
printf '%s\n' "$refs" | rationale/githooks/pre-push "$@" || exit 1
# the project's own pre-push checks follow, reading "$refs"
```

Git 2.43.0 ran the pre-commit hook for `git commit`, including `--amend`, `-a` and the
commit that concludes a merge with conflicts, and ran it for no clean merge, rebase,
cherry-pick or revert (run on 2026-12-04 in a throwaway repository whose hooks
directory held a pre-commit and a pre-merge-commit hook that each wrote a line to a
log; the clean merge ran only the pre-merge-commit hook). Those commits are checked when they are
pushed: their trees are new, and the pre-push hook tests the commit at the head of the
push.

The pre-push hook checks only the commit at the head of each ref, not each commit
before it. Every commit made with `git commit` and without `--no-verify` passed the
short suite already, and
running the whole suite on each commit of a rebased branch would take one run for
each commit. When the commit at the head has no record of the whole suite, the hook
checks it out into a temporary worktree, runs the `full` command there without git's
`GIT_` variables, and records the tree when the suite passes. When it fails, the hook
prints the end of the log and the log's path, and refuses the push. A commit that is
not checked out, such as the head of a branch pushed from another worktree, can be
tested only in a checkout of that commit, which `rationale test` cannot make, and a
merge or a rebase that nobody ran the tests on afterwards has no record either, so
refusing without running the suite would leave such a push no way through. A push then takes as long as the whole suite, so run
`rationale test --full` before it when the suite is slow.

`git commit --no-verify` skips the pre-commit hook, for a commit a person means to make
without the tests, such as work in progress that is not pushed. `git push --no-verify`
skips the pre-push hook, for a push a person means to send without the whole suite.

### The Claude Code check

`rationale hook bash`, the hook in `hooks/settings.json`, denies a Bash command that
runs `git commit` or `git push` together with anything else, joined by `&&`, `||`,
`;`, `|`, `&`, a newline, a subshell or a command substitution. It parses the command
as bash, so `&&` inside a quoted message or a heredoc is text and not an operator. It
lets through:

- a commit or a push alone, with assignments before it, git options such as
  `-c user.name=…` or `-C <dir>`, and redirections such as `> log 2>&1`;
- a message from a heredoc, given with `-F - <<'EOF'` or with `-m "$(cat <<'EOF' … EOF)"`,
  since a command substitution that runs only `cat` is allowed;
- `cd <dir> && git commit`.

`cd <dir> &&` before a commit is allowed, rather than requiring `git -C <dir>`. The
status of `cd` says only whether the directory exists, and `&&` stops the commit when
the directory does not exist, so that status cannot stand in for a test result. An agent whose working directory
does not carry over from one command to the next, such as a subagent, needs one of the
two forms, and `cd` is the one an agent writes most often. `cd <dir>; git commit` is
denied, since it commits in the wrong directory when `cd` fails.

`rationale hook bash` lets through a command it cannot parse, and does not look inside
`sh -c '…'`, an alias, or a wrapper such as `timeout`. The git hooks still refuse a
commit from any of those whose tree has no record, and still run the whole suite
before a push of one.

## The launcher

`bin/rationale` is a POSIX shell script that needs only `sh`, `curl` or `wget`, and
`sha256sum` or `shasum`. It reads the version from `VERSION`, picks the build for the
machine (Linux or macOS on amd64 or arm64, or Windows on amd64), and looks for it in
`${XDG_CACHE_HOME:-~/.cache}/br-rationale/<version>/`. When the build is not there,
it downloads `rationale_<version>_<os>_<arch>`, with `.exe` on Windows, from the
GitHub release `v<version>` at the address in `release-url.txt`. It checks the
download's SHA-256 against the line for that build in `checksums.txt`, deletes it on
a mismatch, and keeps it only when the two agree. It checks the cached build again
before every run, and removes and refuses a build whose hash has changed, so that the
next run downloads it again. The build runs only when its hash is the one that
`checksums.txt` gives, and that file is committed in the project.

On Windows, run the launcher under Git Bash, which Git for Windows installs with
`sh`, `curl` and `sha256sum`. `.gitattributes` keeps the subtree's line endings as
committed, so the script runs and the sync check hashes each file as git holds it.

The launcher does not build from source when the download fails, even where Go is
installed. A build from source is not a build `checksums.txt` names, so running it
would run something the project never checked, and it would hide a failed download on
one machine that every other machine would meet. A Go project that wants no download
calls the package from its tests.

Run as the Claude Code hook, `hook bash`, the launcher lets the command through when it
cannot obtain a build that matches, as the hook does for anything it cannot work out.
Run as a git hook, `hook git-pre-commit` or `hook git-pre-push`, it refuses the commit
or the push instead, because a git hook exists to stop what it cannot check, and git's
`--no-verify` is the way past it.

## Configuration

`rationale.json` is JSON, which Go reads without a dependency. Every field is
optional, and a check whose inputs are not configured does not run. Paths are relative
to the project's root, and globs match a segment at a time, with `**` matching any
number of directories.

| field | what it names |
|---|---|
| `guide` | br-rationale's `writing.md`; by default `writing.md` in the subtree |
| `rules_files` | the project's own rules files, layered on the guide |
| `rule_check_files` | the project's own checks, whose double-quoted strings cite the rules they report |
| `documents` | globs of the documents a person reads, which the word and structure checks read |
| `citation_sources` | globs of every file whose citations are checked, code included |
| `roles` | `open`, which names the open list in file mode; `work`, `explanations`, `patterns`, `values`, `agent`, a list of files loaded into every agent session; and `documents_map`, the file that holds the documents map |
| `open_items` | where the open items are kept: `mode`, `file` by default or `tracker`, and in tracker mode `tracker`, as "Open items in a file or a tracker" describes |
| `decisions` | the project's decision log: `prefix` such as `D-`, `dir`, `areas`, the areas file, and `extra_fields`, fields the project's rules file adds to the template, each with `name`, `after` (the template field it follows), `sourced_list` (a list whose items each name a source) and `rule` (the ID of the rule that defines it) |
| `external_decisions` | other repositories' logs this one cites: `cite_as` such as `public D-`, `prefix`, `root` (that repository's checkout), `dir`, and `optional` |
| `spec` | `path`, the project's specification, whose numbered headings a § citation names; the rules on a specification, W-10 and W-80 to W-86, apply only when it is set |
| `registries` | lists of IDs that documents cite: `name`, `cite` (a regular expression), `ids_file` and `ids_pattern`, whose last group matches an ID, to read the IDs, and `document` and `heading` for a generated document |
| `commit_citations` | whether each `<commit>:<path>` is checked against git |
| `words` | `banned` and `required` patterns, each with `message`, `rule` and optional `documents` |
| `exempt` | `never` (a document and the reason), `not_yet_rewritten`, `citations` and `spelling` |
| `project_names` | the names a pattern may not use |
| `subtree` | `dir`, where the subtree is, and `record`, the sync record |
| `tests` | `full`, the command that runs the whole suite, which a push waits on, and `short`, the suite a commit waits on, which defaults to `full`; each runs with `sh -c` at the project's root |

A minimal configuration for a project with a decision log and an open list:

```json
{
  "rules_files": ["docs/writing.md"],
  "documents": ["*.md", "docs/*.md", "docs/decisions/*.md", "docs/work/*.md"],
  "citation_sources": ["*.md", "docs/*.md", "docs/decisions/*.md", "src/**/*"],
  "roles": {"open": "docs/open.md", "work": "docs/work", "agent": ["CLAUDE.md"], "documents_map": "CLAUDE.md"},
  "decisions": {"prefix": "D-", "dir": "docs/decisions", "areas": "docs/decisions/areas.md"},
  "commit_citations": true,
  "exempt": {"never": {"docs/writing.md": "it quotes every word and mark it bans"}},
  "project_names": ["app"],
  "subtree": {"dir": "rationale", "record": "rationale.sync"}
}
```

A project whose decisions cite another repository's decisions names that repository's
checkout, and writes each such citation with the set's name, such as "public D-054":

```json
"decisions": {"prefix": "P-", "dir": "docs/decisions"},
"external_decisions": [
  {"cite_as": "public D-", "prefix": "D-", "root": "../app", "dir": "docs/decisions"}
]
```

## Open items in a file or a tracker

A project keeps its open items, the problems, steps and questions not yet settled, in
one of two modes, which `open_items` in `rationale.json` names. The rules in
`writing.md` apply to an open item in either mode, and say where the two differ.

In file mode, the default, the items are the open list, the file `roles.open` names,
such as `docs/open.md`, and working material is a document directly in the directory
`roles.work` names. A configuration without `open_items` is in file mode.

In tracker mode, each item is an item in an issue tracker. br-rationale reaches the
tracker only through three commands that `rationale.json` names, so it knows no
tracker's interface, and the credentials stay with the tracker's own command-line
tool. Working material for an
item is in a folder named for the item's ID under `roles.work`, such as
`docs/work/123/`. `roles.open` is not set.

| field of `open_items.tracker` | what it names |
|---|---|
| `kind` and `project` | the tracker, such as `github`, and the project in it, such as `owner/repo` |
| `reference` | the regular expression of a reference to an item as a document writes it, such as `(?:^\|[\s(])#(\d+)\b` for `#123` or `\b(PROJ-\d+)\b`; its first group is the item's ID |
| `link` | an item's address, with `{id}` where the ID goes |
| `list` | a command that prints each open item as a line of JSON, `{"id": "123", "title": "…", "group": "…"}`, where `group` is the optional milestone or label the item is grouped under |
| `read` | a command that takes an ID and prints the item as Markdown: `# <title>`, a blank line, and the body |
| `create` | a command that takes a title and the path of a file holding the body, creates the item, and prints its ID |

Each command runs with `sh -c` at the project's root, with its arguments after it, and
with `RATIONALE_TRACKER_KIND` and `RATIONALE_TRACKER_PROJECT` set to `kind` and
`project`. `rationale items list`, `rationale items read <id>` and
`rationale items create --title <title> --body-file <file>` run them, and
`rationale items check <file>` runs the word and structure checks on an item saved as
Markdown, such as one read from the tracker or a draft not yet created.

For GitHub Issues, the scripts in `trackers/github/` run `gh`:

```json
"roles": {"work": "docs/work", "agent": ["CLAUDE.md"], "documents_map": "CLAUDE.md"},
"open_items": {
  "mode": "tracker",
  "tracker": {
    "kind": "github",
    "project": "owner/repo",
    "reference": "(?:^|[\\s(])#(\\d+)\\b",
    "link": "https://github.com/owner/repo/issues/{id}",
    "list": "rationale/trackers/github/list.sh",
    "read": "rationale/trackers/github/read.sh",
    "create": "rationale/trackers/github/create.sh"
  }
}
```

`list.sh` runs `gh issue list --json number,title,state,milestone,labels` and prints
each issue's number as its ID and its milestone as its group, `read.sh` runs
`gh issue view <n> --json title,body`, and `create.sh` runs
`gh issue create --title … --body-file …` and prints the number at the end of the
address `gh` prints. A project that groups its issues by label
copies `list.sh` and sets `group` from `.labels` instead.

Another tracker plugs in with three scripts of the same form, each calling that
tracker's own command-line tool or API with the credentials the tool keeps, and a
`reference` and `link` for its items, such as `\b(PROJ-\d+)\b` and
`https://example.atlassian.net/browse/{id}` for Jira.

What each check reports in tracker mode is in `writing.md`, under "Enforcement". Only
the `open` check runs a tracker command, and only when the working-material directory
holds anything. When that command fails, as it does offline or when the tracker is
down, `rationale check` fails, so that the check never passes without having checked.
Inside the git pre-push hook, the check passes with a note instead, because the change
being pushed can do nothing about an outage of the tracker. The hook sets
`RATIONALE_IN_HOOK` in the environment of the suite it runs, which is how the check
knows. A project whose short suite runs `rationale check -short` and that commits
offline runs `rationale check -short writing citations decisions rules explanations`
instead, which leaves out the `open` check.

## Rule IDs across br-rationale and a project

An ID names one rule within a project, across `writing.md` and the project's rules
file, and is never renumbered, because documents and commits cite it. The rule index
check fails when two files index one ID.

- A rule for every project lives in `writing.md`. W-100 is retired and names no rule,
  so a new one takes the next number from W-103.
- A rule for the documents only one project has lives in that project's rules file. A
  rule that was project-specific when the rules were split out of that project keeps
  its number below W-100, and `writing.md` never gives that number to another rule. A
  project rule made general moves into `writing.md` under the same ID, and a rule in
  `writing.md` that turns out to serve one project moves into that project's rules
  file under the same ID, which `writing.md` then never reuses. A new project rule
  takes a number from W-500.
- A rule split in two keeps its ID in `writing.md` for the general half, and the
  project's half takes the same ID with a letter, such as W-01a for the words a
  project uses for the people involved.

A decision moved into the rules names the file that holds it in its tombstone, and the
check resolves the rule or heading it names in the guide and the project's rules files
together.

## The documents map

The documents map is the table of each document and the question it answers. A
project writes it once, in its agent instructions, and `roles.documents_map` in
`rationale.json` names that file. The agent instructions are loaded into every
session, so an agent has the table before it writes without opening another file. A
person edits it as Markdown, and when `citation_sources` includes the file, the
citation check resolves each decision, section, registry entry and commit the table
cites. Whether a fact sits in the document whose question it answers is a judgment, so
the `writing-review` skill reads the table to judge W-25 (each fact is written in one
document).

Writing the map as JSON in `rationale.json` alone would leave the agent instructions
without it, so an agent would have to open the configuration before writing, and the
citations in its rows would not be checked. Writing it in both places would need a
check that the two agree, and an edit to either would have to be made twice.

## Reviewing a change against the values

The `values-review` skill reads each change beside the project's values file, which
says what the project holds itself to, such as what it owes the people who use it.
The agent instructions import the values file, so every session reads it. Whether a
change keeps a value is a judgment about what the change gives up and for whom, which
takes reading the change beside the value. The skill reads the code as well as the documents, because a value is most often broken in
code: a new log line, a new destination for data, a slower or noisier path, a removed
check, or a default that suits the maintainer more than the user.

It runs in a subagent and edits nothing. For each value, the skill reports where the
change keeps the value, where the change may break the value, and what the change
gives up and for whose benefit, each at a `file:line` with the text quoted. A finding
names a value by quoting its words, since a value has no ID.
`rationale verify-findings` drops any finding whose quote is not in its file, as it
does for `writing-review`.

The push hook asks for `values-review` before every push that sends a commit, in a
project whose `rationale.json` names a file in `roles.values` that exists. It asks for
every push, not only one that changes code or decisions, because a value can be broken
by any file, such as a README that promises users something, and telling which files
bear on a value is the judgment the review exists to make. A review of a push that
bears on no value is short, and says so. The skill records that it ran for the commit
at the head of the push, in `values-review/<commit>` in the git directory, as
`decision-consistency` does in `decision-consistency/<commit>`, and the hook lets that
commit's push through.

When a project starts using `values-review`, run the skill once with the argument
"existing decisions". It then reads every decision whose status is "active" or "not
built" against the values instead of a change, in batches of about 40, and records
nothing for the hook.

## Sharing another project's patterns or values

br-rationale ships no patterns and no values. A list of patterns is the selection one
project follows (W-55), and a value is one project's commitment (W-58). A project that
follows every pattern in another project's list, or holds another project's values,
imports that file into its agent instructions with an `@` line naming it in a checkout
of the other project, such as `@../app/docs/patterns.md`, and keeps no copy. Each
machine then needs a checkout of the other project at that path, as
`external_decisions` needs one at its `root`, and picks up a change on its next pull. Claude Code 2.1.328 keeps a setting for each
project, `hasClaudeMdExternalIncludesApproved` in `~/.claude.json`, which by its name
records whether the user approved imports from outside the project (read on
2026-12-04 from the file, not observed in a run). A project that follows
only part of a list writes its own, since a pattern it does not follow belongs in no
list of its. `roles.patterns` and `roles.values` name the project's own files, and the
other project's checks cover the imported ones.

## Updating, and sending changes back

Make a change to br-rationale in br-rationale, run its tests there, and take it into
each project with:

```sh
git subtree pull --prefix=rationale <br-rationale repository> main --squash
rationale/bin/rationale record-sync
```

A pull that moves `VERSION` moves the project to that release's build, which the
launcher downloads on its next run. The build for each version is cached apart, so
two projects on different versions each run their own.

A change made in a project's subtree is sent back with:

```sh
git subtree push --prefix=rationale <br-rationale repository> <branch>
rationale/bin/rationale record-sync "$(git subtree split --prefix=rationale)"
```

The edit has to be committed before `git subtree push` can send it, and
`rationale check -short` leaves out the sync check, so a project that gates commits on
it can commit the edit, push it back, record the new commit, and then pass the whole
check. A change to the command's source reaches the project's launcher only in a
release, since the launcher runs the build `VERSION` names.

## The sync check

The sync check compares the subtree directory on disk with `rationale.sync`. It
hashes the directory as git hashes a tree, and fails when the hash is not the recorded
tree, which is what an edit made in the project and not yet sent back looks like. It
needs neither git nor br-rationale's history when it runs. `rationale record-sync`
takes the tree from the commit, refuses a subtree with uncommitted changes, and, when
br-rationale's commit is in the repository, refuses a record whose commit holds a
different tree.

## The Go package

A Go project can call the checks from its tests instead of running the command. The
package is `rationale`, at the module's root, in its own Go module,
`github.com/Blue-Rocket/br-rationale`, so the project's `go.mod` points at the
subtree:

```
require github.com/Blue-Rocket/br-rationale v0.0.0
replace github.com/Blue-Rocket/br-rationale => ./rationale
```

`go test ./...` in the project does not run the package's own tests, because the
subtree is a separate module. They run in br-rationale.

A project's test calls the testing functions with its root, relative to the test's
package directory:

```go
func TestRationale(t *testing.T) { rationale.CheckTree(t, "../..") }
```

- `CheckTree(t, root, opts...)` runs every check as a subtest.
- `CheckWriting`, `CheckCitations`, `CheckDecisions`, `CheckRuleIndex`,
  `CheckExplanations`, `CheckOpenItems` and `CheckSync` run one check each.
  `CheckSync` skips under `go test -short`.
- `ReviewDocuments(t, root, opts...)` runs the word and structure checks on the
  documents `WRITING_REVIEW` names, as `rationale review` does, and skips when it is
  unset.
- `VerifyFindings(t, root)` does what `rationale verify-findings` does for the file
  `WRITING_FINDINGS` names, and skips when it is unset.

A project whose registry is held in Go code passes its IDs as an option to each
function that takes `opts`, such as
`rationale.RegistryIDs("behavior registry", ids)`. The command cannot read code, so a
project that also runs the command or the skills names a file that lists the IDs in
`ids_file` and `ids_pattern`, such as a document generated from the code.

The same checks are methods of a `Checker`, made by `New(root, opts...)`, for a
program that is not a test: `Run(name)` runs one check by the name the command gives
it, `Review` and `VerifyFindingsFile` are what `review` and `verify-findings` run,
and `WritingProblems`, `DocumentProblems`, `AllCitationProblems`,
`AllDecisionProblems`, `RuleIndexProblems`, `ExplanationProblems`,
`OpenItemProblems` and `SyncProblems` return each check's problems as strings.
`ListItems`, `ReadItem` and `CreateItem` run the tracker's commands. `writing.md`, under "Enforcement", says what
each check reads and reports.

## Making a release

A release is two steps, in this order, from br-rationale's repository:

1. Run `scripts/release.sh <version>` on a clean tree. The script names the Go
   toolchain it builds with, and refuses to run when the `toolchain` line in `go.mod`
   pins another. It sets `GOTOOLCHAIN` to that toolchain, so the go command downloads
   the toolchain when the machine does not have it, and it refuses to build when
   `go version` names another toolchain. It builds the command for the five targets with
   `CGO_ENABLED=0` and `-trimpath` into `dist/`, which git ignores, writes
   `checksums.txt` from the bytes it just built, and writes the version to `VERSION`.
   Commit those two files, and push the commit to `main`.
2. Run `scripts/publish.sh` on that commit. It checks `dist/` against the commit's
   `checksums.txt`, and reads the Go version embedded in each build with
   `go version <file>`, refusing a build made with any toolchain but the one the commit's `go.mod`
   pins. It creates the GitHub release `v<version>` at the commit, uploads the builds,
   and downloads them back to check both again.

Never edit `checksums.txt` by hand. It is the only thing that authorizes the launcher
to run a downloaded build, and a hash typed rather than computed authorizes something
nobody has seen. A test fails when `VERSION` and `checksums.txt` name different
versions, and another when `scripts/release.sh` and `go.mod` name different
toolchains. Publishing builds that `release.sh` did not make for that commit is refused,
because they do not match its hashes, and that is the correct failure. A release that
was published is never replaced: a rebuild takes the next version.

A release is built only with the pinned toolchain because the committed
`checksums.txt` is what authorizes each build to run, so the builds have to be
reproducible from the commit. Another Go version gives other bytes from the same
source, and the pin fixes the version in the commit before anything is built, where a
version recorded only after the build would hold whatever the releaser had installed.
The builds also leave out the machine's paths and the repository's state, so anyone
who runs `scripts/release.sh <version>` on the commit gets the bytes `checksums.txt`
names.
