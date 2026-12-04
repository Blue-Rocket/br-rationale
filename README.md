# br-rationale

br-rationale keeps a project's written reasoning true, consistent and findable, for
the people working on the project and for the AI agents working with them. It holds
the rules for how each kind of document is written and where each fact belongs, the
form of a decision record with its reasons and the alternatives it rejected, and the
tools that check the wording, the structure, the citations and the decisions. A
project takes it in as a git subtree and configures it with one file.

It is not yet published, and no project has taken it in yet. The license is to be
decided by the maintainer; until then no license is granted.

## What a project gets

- `writing.md`, the rules for every document, each with an ID, and a template for each
  kind of item: a decision, an item in the open list, a pattern, a value, an
  explanation and a commit message.
- A Go package that checks the rules a program can decide, called from one of the
  project's tests.
- Three Claude Code skills: `writing-review` reviews a document against the rules no
  program can decide, `decisions` finds the decisions that govern an area, and
  `decision-consistency` reads changed decisions against the others before a push.
- A push hook that stops a push changing the decision log until
  `decision-consistency` has run for that commit.
- `agent.md`, the working rules an agent needs in every session, for the project's
  `CLAUDE.md` to import.

A project keeps what is its own: its values, the patterns it has selected, its
specification, its decisions, its documents map, and a rules file for the documents
only it has, such as a registry of what it relies on in other software. The rules on
a specification are in `writing.md`, and apply only to a project that names one.

## Taking it in

Add the subtree at `rationale/`, from the project's root:

```sh
git subtree add --prefix=rationale <br-rationale repository> main --squash
```

The package is its own Go module, `github.com/Blue-Rocket/br-rationale`, so the
project's `go.mod` points at the subtree:

```
require github.com/Blue-Rocket/br-rationale v0.0.0
replace github.com/Blue-Rocket/br-rationale => ./rationale
```

`go test ./...` in the project does not run the package's own tests, because the
subtree is a separate module. They run in br-rationale.

Write `rationale.json` at the project's root (see "Configuration"), and a test that
calls the package, in the package `test_package` names:

```go
func TestRationale(t *testing.T)         { rationale.CheckTree(t, "../..") }
func TestRationaleReview(t *testing.T)   { rationale.ReviewDocuments(t, "../..") }
func TestRationaleFindings(t *testing.T) { rationale.VerifyFindings(t, "../..") }
```

The root is relative to the test's package directory. The skills run these three tests
by name. A project whose registry is held in code passes its IDs as an option, such as
`rationale.RegistryIDs("behavior registry", ids)`.

Link each skill into the project's skills directory, so that Claude Code finds it:

```sh
mkdir -p .claude/skills
for s in writing-review decisions decision-consistency; do
  ln -s ../../rationale/skills/$s .claude/skills/$s
done
```

Claude Code 2.1.328 listed a skill whose directory under `.claude/skills/` was a
symbolic link into the subtree, and did not list it once the link was removed (run on
2026-12-04 with `claude -p --model haiku`, asking for the skills available). A project
that cannot use links, such as one checked out on Windows without them, copies the
directories instead, and copies them again after each update.

Add the push hook to `.claude/settings.json`, merging `hooks/settings.json` into the
settings the project has. Import the agent's working rules in `CLAUDE.md`, with a line
that holds only `@rationale/agent.md`.

Last, with `subtree` set in `rationale.json`, run `rationale/scripts/record-sync.sh`.
It writes `rationale.sync`, which names the br-rationale commit the subtree holds and
that commit's tree. Commit it with the rest.

## Configuration

`rationale.json` is JSON, which Go reads without a dependency. Every field is
optional, and a check whose inputs are not configured does not run. Paths are relative
to the project's root, and globs match a segment at a time, with `**` matching any
number of directories.

| field | what it names |
|---|---|
| `guide` | br-rationale's `writing.md`; by default `writing.md` in the subtree |
| `rules_files` | the project's own rules files, layered on the guide |
| `rule_check_files` | the project's own checks, whose Go string literals cite the rules they report |
| `test_package` | the Go package whose tests call br-rationale, such as `./cmd/app` |
| `documents` | globs of the documents a person reads, which the word and structure checks read |
| `citation_sources` | globs of every file whose citations are checked, code included |
| `roles` | `open`, `work`, `explanations`, `patterns`, `values`, `agent`, a list of files loaded into every agent session, and `documents_map`, the file that holds the documents map |
| `decisions` | the project's decision log: `prefix` such as `D-`, `dir`, and `areas`, the areas file |
| `external_decisions` | other repositories' logs this one cites: `cite_as` such as `public D-`, `prefix`, `root` (that repository's checkout), `dir`, and `optional` |
| `spec` | `path`, the project's specification, whose numbered headings a § citation names; the rules on a specification, W-10 and W-80 to W-86, apply only when it is set |
| `registries` | lists of IDs that documents cite: `name`, `cite` (a regular expression), `ids_file` and `ids_pattern` to read the IDs, and `document` and `heading` for a generated document |
| `commit_citations` | whether each `<commit>:<path>` is checked against git |
| `words` | `banned` and `required` patterns, each with `message`, `rule` and optional `documents` |
| `exempt` | `never` (a document and the reason), `not_yet_rewritten`, `citations` and `spelling` |
| `project_names` | the names a pattern may not use |
| `subtree` | `dir`, where the subtree is, and `record`, the sync record |

A minimal configuration for a project with a decision log and an open list:

```json
{
  "rules_files": ["docs/writing.md"],
  "test_package": "./cmd/app",
  "documents": ["*.md", "docs/*.md", "docs/decisions/*.md", "docs/work/*.md"],
  "citation_sources": ["*.md", "docs/*.md", "docs/decisions/*.md", "cmd/**/*.go"],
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
"decisions": {"prefix": "H-", "dir": "docs/decisions"},
"external_decisions": [
  {"cite_as": "public D-", "prefix": "D-", "root": "../app", "dir": "docs/decisions"}
]
```

## Rule IDs across br-rationale and a project

An ID names one rule within a project, across `writing.md` and the project's rules
file, and is never renumbered, because documents and commits cite it. The rule index
check fails when two files index one ID.

- A rule for every project lives in `writing.md`. W-100 is retired and names no rule,
  so a new one takes the next number from W-101.
- A rule for the documents only one project has lives in that project's rules file. A
  rule that was project-specific when the rules were split out of that project keeps
  its number below W-100, and `writing.md` never gives that number to another rule. A
  project rule made general moves into `writing.md` under the same ID. A new project
  rule takes a number from W-500.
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
cites. No check compares the table with anything; the `writing-review` skill reads it
to judge W-25.

Writing the map as JSON in `rationale.json` alone would leave the agent instructions
without it, so an agent would have to open the configuration before writing, and the
citations in its rows would not be checked. Writing it in both places would need a
check that the two agree, and an edit to either would have to be made twice.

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
rationale/scripts/record-sync.sh
```

A change made in a project's subtree is sent back with:

```sh
git subtree push --prefix=rationale <br-rationale repository> <branch>
rationale/scripts/record-sync.sh "$(git subtree split --prefix=rationale)"
```

The edit has to be committed before `git subtree push` can send it, and the sync check
skips under `go test -short`, so a project that gates commits on the short suite can
commit the edit, push it back, record the new commit, and then pass the whole suite.

## The sync check

`CheckSync` compares the subtree directory on disk with `rationale.sync`. It hashes
the directory as git hashes a tree, and fails when the hash is not the recorded tree,
which is what an edit made in the project and not yet sent back looks like. It needs
neither git nor br-rationale's history at test time. `record-sync.sh` takes the tree
from the commit, refuses a subtree with uncommitted changes, and, when br-rationale's
commit is in the repository, refuses a record whose commit holds a different tree.

## The package

The package is `rationale`, at the module's root. A project's test calls the testing
functions with its root:

- `CheckTree(t, root, opts...)` runs every check below as a subtest.
- `CheckWriting`, `CheckCitations`, `CheckDecisions`, `CheckRuleIndex`,
  `CheckExplanations` and `CheckSync` run one check each.
- `ReviewDocuments(t, root, opts...)` runs the word and structure checks on the
  documents `WRITING_REVIEW` names, whether or not they are exempt, and skips when it
  is unset.
- `VerifyFindings(t, root)` keeps each finding in the file `WRITING_FINDINGS` names
  whose quote is in its document, writes them to that path with `.verified` appended,
  and fails listing those it dropped.

The same checks are methods of a `Checker`, made by `New(root, opts...)`, which return
problems as strings for a program that is not a test: `WritingProblems`,
`DocumentProblems`, `AllCitationProblems`, `AllDecisionProblems`, `RuleIndexProblems`,
`ExplanationProblems` and `SyncProblems`. `writing.md`, under
"Enforcement", says what each check reads and reports.
