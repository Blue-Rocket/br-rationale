# Writing in cogmer

The rules for the documents only cogmer has. They are layered on
`rationale/writing.md`, which holds the rules for every document and the template for
each kind of item that any project has. Every check and the `writing-review` skill read
the two together, and an ID names one rule across both.

## Rule index

| ID | rule | enforcement |
|---|---|---|
| W-01a | the words for the people involved in cogmer | judgment |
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
`rationale/writing.md` apply to it, and their checks run. It names the behavior
registry, whose IDs the test reads from `AllBehaviors`, so each BNN must be an entry,
and it exempts each registry heading in `docs/relied-on-behaviors.md` from the header
rule. The files in `plugin/commands/` are instructions to the model and are not
documents, so `documents` leaves them out, while their citations are checked.

`TestBehaviorRelianceStartsWithWhatBreaks`, in `cmd/cogmer/structure_test.go`, checks
that each behavior's `Reliance` starts "If this changes".
