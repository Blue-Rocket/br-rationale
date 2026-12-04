# Writing in cogmer

The rules for the documents only cogmer has. They are layered on
`rationale/writing.md`, which holds the rules for every document and the template for
each kind of item that any project has. Every check and the `writing-review` skill read
the two together, and an ID names one rule across both.

## Rule index

| ID | rule | enforcement |
|---|---|---|
| W-01a | the words for the people involved in cogmer | judgment |
| W-10 | § names a section of the specification | checked |
| W-70 | a behavior's `Title` is an observed fact | judgment |
| W-71 | a behavior's `Reliance` starts with what breaks | checked |
| W-72 | a behavior check's error says what changed | judgment |
| W-75 | `README.md` is what somebody should know before installing it | judgment |
| W-76 | `plugin/README.md` is for somebody who has | judgment |
| W-80 | one requirement per paragraph of the specification | judgment |
| W-81 | the specification carries no dates | checked |
| W-82 | every requirement is grounded in a benefit | judgment |
| W-83 | the specification carries no status and no plan | judgment |
| W-84 | the specification cites no decision | checked |
| W-85 | a change to what the user experiences changes the specification with it | judgment |
| W-86 | the specification names no field | judgment |

## The people

W-01a. Say "user" for someone using cogmer, "colleague" for another user in the same
room, and "maintainer" for someone changing cogmer. Say "person" only where what
matters is a human as distinct from the model or a program: "a person sees only
what the model says". Never say "developer", since a user may not write code. Where
"user" could be read as the role of a message in an agent conversation, as in
a user turn, say which is meant. Say "peer" for a user as cogmer knows them, identified by
the user's key, and "machine" for one of a user's devices, which signs, listens and syncs
for its user. Never say "peer" for a machine.

## Citations

W-10. The mark § always names a section of the specification. Refer to a section of
the same document in words: "section 4", not "§4".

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

W-80. State one requirement per paragraph, in the present tense: "The daemon stops
only a process it has identified as a cogmer daemon." Give at most one sentence of
reason. No evidence and no history. Evidence has a method, a date and a version,
and a requirement has none, so evidence written as a requirement reads as timeless
and goes stale without anything in the sentence saying so.

W-81. The specification carries no dates.

W-83. The specification carries no status and no plan. Nothing in it says what is
built, finished, partial, deferred or next, nothing orders the work, and nothing points
to open work, as W-41 says of a decision: actions not yet taken are in
`docs/open.md`, and what has been built is the code. A requirement is stated the same
way whether or not it is met yet. Status in the specification goes stale with every
commit, and a reader cannot tell a requirement from a report.

W-84. The specification is upstream of the decisions, and cites none of them. It is
more concerned with describing the system as the user experiences it, constraining
the system's boundaries, and avoiding negative outcomes. Decisions are smaller
grained: they fill in what is too mundane for the specification, or too concerned
with minute technical detail. A decision need not relate to the specification; one
that does extends a requirement's implementation detail or details a necessary
exception to it, and cites the requirement's § section. Nothing in this rule requires
detail to be moved out of the specification. A requirement that pointed to a
decision for its reason would read as unfinished wherever the log says more, and
would point at a tombstone once the decision was withdrawn. Restating decisions in
the specification instead fills it with detail no user experiences, and the two
copies drift apart.

W-85. A change to what the user experiences changes the specification in the same
commit as the decision or the code that makes it.

W-86. The specification names no field. It describes what a thing carries, such as
a room's identifier or the session a turn came from, and the code names the fields.

W-82. Every requirement is grounded in a benefit to the user or to the product
owner, and its sentence of reason says what the benefit is and whose it is. A
requirement that benefits neither does not belong in the specification. Where a
requirement gives up privacy or decentralization, the benefit must be the user's,
and a benefit to the product owner alone does not justify it (D-115, a centralized
component must trace to a disclosed tradeoff that benefits the person).

## Enforcement in cogmer

`rationale.json` names the specification, so the citation check reads each § against
its numbered headings and steps under W-10, and the structure check reports a date in
it under W-81 and a decision cited in it under W-84. It names the behavior registry,
whose IDs the test reads from `AllBehaviors`, so each BNN must be an entry, and it
exempts each registry heading in `docs/relied-on-behaviors.md` from the header rule.
The files in `plugin/commands/` are instructions to the model and are not documents,
so `documents` leaves them out, while their citations are checked.

`TestBehaviorRelianceStartsWithWhatBreaks`, in `cmd/cogmer/structure_test.go`, checks
that each behavior's `Reliance` starts "If this changes".
