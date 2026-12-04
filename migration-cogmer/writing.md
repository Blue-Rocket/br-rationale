# Writing in cogmer

The rules for the documents only cogmer has. They are layered on
`rationale/writing.md`, which holds the rules for every document and the template for
each kind of item that any project has. Every check and the `writing-review` skill read
the two together, and an ID names one rule across both.

## Rule index

| ID | rule | enforcement |
|---|---|---|
| W-01a | the words for the people involved in cogmer | judgment |
| W-34 | an older decision's **Support.** lists facts, each with a source | checked |
| W-70 | a behavior's `Title` is an observed fact | judgment |
| W-71 | a behavior's `Reliance` starts with what breaks | checked |
| W-72 | a behavior check's error says what changed | judgment |
| W-75 | `README.md` is what somebody should know before installing it | judgment |
| W-76 | `plugin/README.md` is for somebody who has | judgment |
| W-82a | a requirement that gives up privacy or decentralization benefits the user | judgment |

## The people

W-01a. Say "user" for someone using cogmer, "colleague" for another user in the same
room, and "maintainer" for someone changing cogmer. Say "person" only where what
matters is a human as distinct from the model or a program: "a person sees only
what the model says". Never say "developer", since a user may not write code. Where
"user" could be read as the role of a message in an agent conversation, as in
a user turn, say which is meant. Say "peer" for a user as cogmer knows them, identified by
the user's key, and "machine" for one of a user's devices, which signs, listens and syncs
for its user. Never say "peer" for a machine.

## An older decision's Support list

W-34. An older decision may have **Support.** after **Decision.**: a list of facts, each naming where the fact is kept, which is a
decision, a section of the specification, an entry in the behavior registry, a file
named in backticks, a commit, or a URL. A commit is cited as `<commit>` for its
message, or as `<commit>:<path>` for a file as that commit holds it. If the only
record of a fact would be the decision itself, commit it first, usually in a commit
message under W-91, and cite that commit. A new decision has no **Support.**, and an
older one keeps its list until somebody rewrites the entry to the template, which
drops the list; the commit message says so, as W-39 asks of anything a rewrite
removes.

## A behavior-registry entry (`cmd/cogmer/behaviors.go`)

W-70. `Title` states the behavior as an observed fact, in the present tense:
"UserPromptSubmit stdout is injected into the pending turn".

W-71. `Reliance` is for somebody debugging at 2am. It starts with what breaks: "If
this changes, <what breaks>. <How it shows up, or that it fails silently>."

W-72. The error the check returns says what changed and where to look next.

## The two READMEs

W-75. `README.md` is what somebody should know to use cogmer or to work on it, before
they have installed it. It must say whether cogmer is ready for general use, what
cogmer is, how to install it, and what it does not do. It holds no history: what was
tried, and what it showed, is in the commits (W-42). A README that serves both
audiences serves neither in its first screen, since one reader wants the install
lines and the other wants what is unfinished.

W-76. `plugin/README.md` is for somebody who has installed cogmer. It must include
the command reference and where the hooks look for the binary. Neither README
repeats the other. Apart from whether cogmer is ready for general use, neither says
what is built or unfinished, which is in `open.md` (W-25).

## A requirement in the specification (`Shared Claude Sessions.md`)

W-82a. Where a requirement gives up privacy or decentralization, the benefit that
grounds it under W-82 must be the user's, and a benefit to the product owner alone
does not justify it (D-115, a centralized component must trace to a disclosed tradeoff
that benefits the person).

## Enforcement in cogmer

`rationale.json` names the specification, so the rules on a specification in
`rationale/writing.md` apply to it, and their checks run. It adds **Support.** to the
decision template under `decisions.extra_fields`, so the decisions check accepts it
after **Decision.** and reports each item with no source under W-34. It names the
behavior registry, whose IDs the test reads from `AllBehaviors` and the command reads
from `docs/relied-on-behaviors.md`, so each BNN must be an entry,
and it exempts each registry heading in `docs/relied-on-behaviors.md` from the header
rule. The files in `plugin/commands/` are instructions to the model and are not
documents, so `documents` leaves them out, while their citations are checked.

`TestBehaviorRelianceStartsWithWhatBreaks`, in `cmd/cogmer/structure_test.go`, checks
that each behavior's `Reliance` starts "If this changes".
