# Taking br-rationale into cogmer

This file and `migration-cogmer/` serve one change, cogmer taking in br-rationale, and
are deleted from br-rationale once cogmer has. `migration-cogmer/` holds what cogmer's
files become: `writing.md` is cogmer's `docs/writing.md`, holding only cogmer's rules,
`rationale.json` goes at cogmer's root, `rationale_test.go.txt` is
`cmd/cogmer/rationale_test.go`, and `structure_test.go.txt` is
`cmd/cogmer/structure_test.go`, keeping only the W-71 check.

## Where each rule lives

Every ID keeps its meaning. "br-rationale" means `rationale/writing.md` once the
subtree is in place, and "cogmer" means cogmer's `docs/writing.md`.

| ID | rule | lives in | change to its text |
|---|---|---|---|
| W-01 | the words for the people involved | split: br-rationale and cogmer | br-rationale says a project fixes one word per role; cogmer's words (user, colleague, maintainer, person, peer, machine, never developer) are W-01a |
| W-02 | put the answer first | br-rationale | none |
| W-03 | plain, complete sentences | br-rationale | none |
| W-04 | state the fact | br-rationale | the example says "every check" for "every behavior check" |
| W-05 | leave out the process | br-rationale | none |
| W-06 | describe the system | br-rationale | none |
| W-07 | numbers with units | br-rationale | none |
| W-08 | name a mechanism by what it does | br-rationale | "our word" is "the project's word"; the example drops "the view" |
| W-09 | cite only what exists | br-rationale | none |
| W-10 | § names a section of the specification | br-rationale | none; it applies only where `rationale.json` names a specification |
| W-11 | give every reference a few words | br-rationale | none |
| W-12 | bullets only for real lists | br-rationale | none |
| W-13 | backticks only for code | br-rationale | none |
| W-14 | bold only for fields and openers | br-rationale | `open.md` and `CLAUDE.md` are "the open list" and "the agent instructions", which `rationale.json` names |
| W-15 | no header over three lines | br-rationale | none |
| W-16 | no restating close | br-rationale | none |
| W-17 | leave out kinds of detail | br-rationale | none |
| W-18 | every claim is true | br-rationale | none |
| W-19 | nothing durable cites working material | br-rationale | `docs/open.md` is "an open item"; it adds that in tracker mode each item's material is in a folder named for its ID |
| W-20 | no em-dash | br-rationale | none |
| W-21 | none of the words in the table | br-rationale | none |
| W-22 | a judgment word carries a marker | br-rationale | none |
| W-23 | none of the other listed words | br-rationale | none |
| W-24 | no status decoration | br-rationale | none |
| W-25 | each fact in one document | br-rationale | the table it points to is the documents map, in the file `roles.documents_map` names |
| W-26 | a file loaded every session holds what no check covers | br-rationale | "a test or a behavior check" is "a test" |
| W-27 | a present defect only as an open item | br-rationale | "the specification" is "a specification"; "in `open.md`" is "as an open item" |
| W-28 | the log holds only decisions | br-rationale | the guide is "this guide or the project's rules file" |
| W-29 | a rule says what to do and why | br-rationale | "a maintainer" is "somebody" |
| W-30 | a decision has its fields | br-rationale | its sentence allowing Support in an older entry moves to cogmer's W-34; a project's own fields are added by `decisions.extra_fields`; the template shows the Limits field and marks each optional field |
| W-31 | a decision's title states it | br-rationale | none |
| W-32 | a decision describes the present | br-rationale | none |
| W-33 | no history words | br-rationale | none |
| W-34 | an older decision's Support lists facts, each with a source | cogmer | it also holds the allowance for Support that W-30 and W-39 gave and the template's paragraph on it; `rationale.json` adds the field under `decisions.extra_fields`, citing W-34 |
| W-36 | Rejected names a likely alternative | br-rationale | "a maintainer" is "somebody" |
| W-37 | a reversed decision becomes a tombstone | br-rationale | a moved tombstone names `<rules file>` for `docs/writing.md` |
| W-38 | a partial change rewrites the earlier entry | br-rationale | none |
| W-39 | a rewrite keeps every fact | br-rationale | its sentence on dropping Support in a rewrite moves to cogmer's W-34 |
| W-40 | one decision per entry | br-rationale | none |
| W-41 | a decision never points to open work | br-rationale | its last sentence, on the specification, joins W-83; a tracker's item is named by its address or its reference, citing W-102 |
| W-42 | evidence is cited by its commit | br-rationale | "a behavior in `cmd/cogmer/behaviors.go`" is "recorded where the documents map says"; the map's row names `behaviors.go` |
| W-50 | an open item's form, naming the problem, step or question | br-rationale | the example is a neutral command; an item may be a step outside the program or a question, and the opening sentence names that step or question; in a tracker the title is the opening sentence, without bold |
| W-51 | a long open item holds other detail | br-rationale | none |
| W-52 | delete a finished open item | br-rationale | it adds that in a tracker an item is closed by the tracker's convention, with a closing comment in place of the deleting commit |
| W-53 | open items are grouped by milestone | br-rationale | it adds that in a tracker the grouping is the tracker's milestones or labels |
| W-55 | a pattern applies beyond the project | br-rationale | none |
| W-56 | a pattern names nothing here | br-rationale | "no section, no behavior" is "nothing else a document may cite" |
| W-57 | a pattern states one rule | br-rationale | none |
| W-58 | a value states a commitment | br-rationale | none |
| W-59 | nothing cites a value or a pattern | br-rationale | `CLAUDE.md` is "the agent instructions" |
| W-65 | an explanation cites nothing | br-rationale | "no section, no behavior" is "nothing else a document may cite" |
| W-70 | a behavior's Title | cogmer | none |
| W-71 | a behavior's Reliance | cogmer | none; `TestBehaviorRelianceStartsWithWhatBreaks` checks it |
| W-72 | a behavior check's error | cogmer | none |
| W-75 | `README.md` | cogmer | none |
| W-76 | `plugin/README.md` | cogmer | none |
| W-80 | one requirement per paragraph | br-rationale | the example is a neutral server |
| W-81 | the specification carries no dates | br-rationale | none |
| W-82 | every requirement has a benefit | split: br-rationale and cogmer | br-rationale keeps the benefit to the user or the product owner; the privacy and decentralization sentence, citing D-115, is cogmer's W-82a |
| W-83 | no status and no plan in the specification | br-rationale | gains W-41's sentence on the specification; `docs/open.md` is "open items" |
| W-84 | the specification cites no decision | br-rationale | none |
| W-85 | a change that makes the specification untrue, or adds to it, changes it in the same commit | br-rationale | narrowed: a change below the specification's grain, such as a message's wording, a page's layout or a limit's value, changes only the decision or the code |
| W-86 | the specification names no field | br-rationale | the example is a neutral order and account |
| W-90 | the form of a commit message | br-rationale | none |
| W-91 | a commit that records evidence | br-rationale | `docs/open.md` is "an open item" |

W-102, that no decision or specification cites a tracker item's reference, is new in
br-rationale and has no cogmer counterpart.

cogmer keeps its open items in file mode, and nothing changes for it.
`migration-cogmer/rationale.json` names `docs/open.md` in `roles.open` and has no
`open_items`, so the open list stays a file, working material stays directly in
`docs/work/`, every check that reads the open list runs as before, and the `open`
check has nothing to check. The rules that differ by mode say what holds in file mode
as cogmer's own rules did.

The rules on a specification apply in br-rationale only to a project whose
`rationale.json` names one, and cogmer's does. The sections without an ID move the same
way. "The reader", "Where a thing is written", the decision template with its paragraph
on "not built", and "Enforcement" are in br-rationale, in neutral words. cogmer's
`docs/writing.md` keeps "Enforcement in cogmer", which says what `rationale.json`
configures for the specification, the behavior registry and the Support field of
older decisions.

## Where everything else goes

| in cogmer | goes to |
|---|---|
| `writing_test.go`, `citations_test.go`, `review_test.go`, `decisionlog_test.go`, `writingrules_test.go` | the package; they are deleted, and `rationale_test.go` calls the package |
| `structure_test.go` | the package, except `TestBehaviorRelianceStartsWithWhatBreaks`, which stays |
| `readDecisionLog`, used by `decisions_test.go` | `rationale_test.go`, through the package |
| `TestCitationsNameThingsThatExist`, which `CLAUDE.md` names | `rationale_test.go`, calling `CheckCitations` |
| `.claude/skills/{writing-review,decisions,decision-consistency}` | links to `rationale/skills/` |
| `.claude/hooks/decisions-before-push.sh` | `rationale/bin/rationale hook bash`, which reads the log's directory from `rationale.json` and also denies a commit or a push joined to another command |
| `.githooks/pre-push` | `rationale/githooks/pre-push`, run from `.githooks/pre-push` |
| `scripts/test-and-record.sh` | stays, named as both test commands in `rationale.json` |
| the "How we work" items in `CLAUDE.md` that hold for any project | `rationale/agent.md`, imported with `@rationale/agent.md`; the cogmer items stay |
| the "Where a thing gets written down" table | stays in `CLAUDE.md`, the only copy, which `roles.documents_map` in `rationale.json` names |
| `docs/values.md`, `docs/patterns.md`, `docs/decisions/areas.md`, `docs/decisions/README.md` | stay in cogmer |

## Steps

1. `git subtree add --prefix=rationale <br-rationale> main --squash`.
2. Add the `require` and `replace` lines for `github.com/Blue-Rocket/br-rationale` to
   `go.mod`.
3. Put `migration-cogmer/rationale.json` at the root, `writing.md` at
   `docs/writing.md`, and the two test files in `cmd/cogmer/`, and delete the five
   test files above. Then run `rationale/bin/rationale record-sync`, which needs the
   `subtree` that `rationale.json` names, and commit `rationale.sync`.
4. Replace the three skill directories with links, add a link for
   `rationale/skills/values-review`, and point `.claude/settings.json`'s `PreToolUse`
   hook at `rationale/bin/rationale hook bash`, as `rationale/hooks/settings.json`
   does. `rationale.json` names `docs/values.md` in `roles.values`, so the hook then
   stops every push that sends a commit until `values-review` has run for the commit
   at its head. Run the skill once with the argument "existing decisions", and give
   its findings to the person.
5. Replace the general "How we work" items in `CLAUDE.md` with `@rationale/agent.md`,
   and keep the cogmer items: the gated commit through `scripts/test-and-record.sh`,
   rewritten as "Testing before each commit and push" below says, the words for people
   (W-01a), the number of participants, and "local-first".
6. Rewrite the `CLAUDE.md` item "A change to what the user experiences changes the
   spec in the same commit (W-85)" to the narrower rule: a change that makes a
   requirement in the spec untrue, or gives the user something no requirement covers
   at the spec's grain, changes the spec in the same commit, and a change below that
   grain, such as a message's wording, a page's layout or a limit's value, changes
   only the decision or the code that holds it.
7. Point citations of a general rule "in `docs/writing.md`" at `rationale/writing.md`:
   `CLAUDE.md` (W-42), `docs/CLAUDE.md`, and the working material in `docs/work/`.
   D-115 (a centralized component must trace to a disclosed tradeoff) cites "W-82 in
   `docs/writing.md`" for a compromise that benefits only its builders, which W-82a
   there covers.
8. Rewrite the six moved tombstones whose target is now in `rationale/writing.md` to
   name that file, keeping each date and target: D-125 (a judgment word's marker,
   W-22), D-128 (evidence cited by its commit, W-42), D-098 (a change to what the system
   is updates the specification, W-85), D-124 (the writing test reads Markdown,
   "Enforcement"), D-126 (rules that need a reader are reviewed by a skill,
   "Enforcement"), and D-100 (each document answers one question, "Where a thing is
   written"). D-122 (the two READMEs, W-75) names `docs/writing.md`, which holds W-75.
9. Make the git hooks rationale's, as "Testing before each commit and push" below
   says.
10. Run `go test ./cmd/cogmer -run 'TestRationale|TestCitations|TestBehaviorReliance|TestDecisionLog'`.

## Testing before each commit and push

cogmer keeps `scripts/test-and-record.sh`. It records where rationale's hooks read:
`.git/suite-passed-short/<tree>` after the short suite, and `.git/suite-passed/<tree>`
as well after `--full`, with `<tree>` the staged tree, which is what
`rationale/bin/rationale test` writes. `migration-cogmer/rationale.json` names the
script as both test commands, so `rationale test` runs it, and the pre-push hook runs
`scripts/test-and-record.sh --full` in a checkout of a commit that has no record of the
whole suite.

1. Add `.githooks/pre-commit`, made executable, which runs rationale's:

   ```sh
   #!/bin/sh
   exec rationale/githooks/pre-commit
   ```

   Every `git commit` then needs a record for its tree, whoever runs it. Without the
   hook, only the `CLAUDE.md` item asks for one.
2. Replace `.githooks/pre-push` with one that runs rationale's:

   ```sh
   #!/bin/sh
   exec rationale/githooks/pre-push "$@"
   ```

   rationale's hook does what cogmer's does: it lets through a commit whose tree has a
   record of the whole suite, and otherwise runs the whole suite in a temporary
   worktree of that commit without git's `GIT_` variables. It runs the suite through
   `scripts/test-and-record.sh --full` where cogmer's runs `cmd/suiterun` directly, and
   it has no fallback to `go test ./...` for a commit older than `cmd/suiterun`.
3. Keep the `SessionStart` hook in `.claude/settings.json` that sets `core.hooksPath`
   to `.githooks`. The sentence that says so in `CLAUDE.md` moves into the item step 4
   writes.
4. Rewrite the `CLAUDE.md` item "Never commit or push past a failing test" to hold
   only what is cogmer's, since `rationale/agent.md` holds the rule that the tests, a
   commit and a push each run as a command of their own:

   ```markdown
   - **Test with `scripts/test-and-record.sh`, as a command of its own, after staging
     every change.** It runs the suite with `-short` and records the staged tree as
     passed, which the pre-commit hook in `.githooks` requires. Before a push, run it
     with `--full`, since the pre-push hook requires the whole suite on the tree it
     pushes, and otherwise runs it then, for as long as the whole suite takes.
     `rationale/bin/rationale test` runs the same script, and refuses to run while a
     file that is not ignored is untracked, where the script refuses only for the files
     the build reads. Git runs the hooks in `.githooks` because the project's Claude
     Code settings set `core.hooksPath` to `.githooks` at each session start, so a
     clone used without Claude Code needs `git config core.hooksPath .githooks` once.
   ```
