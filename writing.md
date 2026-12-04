# Writing

How every document in a project that takes in br-rationale is written. The rules
before the section "Templates" apply to every document. That section gives each kind
of item its own rules, with a template inside the rule on its form where the kind has
one.

Every rule has an ID, and a failing check ends its message with the ID of the rule
it enforces, so a failure leads to the rule. Each rule is either checked, meaning a
test fails when the rule is broken, or judgment, meaning no program can tell and
the writer applies it. The `writing-review` skill reviews the judgment rules.

A project's own rules file holds the rules for the documents only that project has,
in the same form as this guide, with an index of its own. `rationale.json` names it,
and every check and skill reads it with this guide, so an ID names one rule within a
project. IDs here are grouped by section, with gaps, and are never renumbered. A
number below W-100 that this index does not list is never given to a new rule here,
because a project's rules file may hold it. W-100 is retired and names no rule. A new
rule here takes the next number from W-103. A project's new rule takes a number from
W-500, or, where it narrows one rule here for that project, the ID of that rule with a
letter, such as W-01a.

Each entry in an index links to its rule, and each rule links back to its entry, so
that a reader can move between the two on GitHub. The entry for W-02 is
`| <a id="index-w-02"></a>[W-02](#w-02) | <rule> | <enforcement> |`. The rule's
paragraph starts with `W-02.`, and above it stands the line
`<a id="w-02" href="#index-w-02">↑ index</a>`, then a blank line. The rule's anchor is
the ID in lower case, and the entry's is the same with `index-` before it. Without the
blank line, Markdown reads the paragraph as part of the HTML and shows it unformatted.

The rules on a specification, W-10 and W-80 to W-86, apply only to a project whose
`rationale.json` names one under `spec`, and their checks run only then.

The paths below are the defaults. `rationale.json` can name others, and the checks
read the paths it names.

## Rule index

| ID | rule | enforcement |
|---|---|---|
| <a id="index-w-01"></a>[W-01](#w-01) | the words for the people involved | judgment |
| <a id="index-w-02"></a>[W-02](#w-02) | put the answer first, in each item, paragraph and list item | judgment |
| <a id="index-w-03"></a>[W-03](#w-03) | plain, complete sentences, one idea each | judgment |
| <a id="index-w-04"></a>[W-04](#w-04) | state the fact, not a saying about it | judgment |
| <a id="index-w-05"></a>[W-05](#w-05) | leave out the process | judgment |
| <a id="index-w-06"></a>[W-06](#w-06) | describe the system, not the change | judgment |
| <a id="index-w-07"></a>[W-07](#w-07) | numbers with units, dates for observations | judgment |
| <a id="index-w-08"></a>[W-08](#w-08) | name a mechanism by what it does | judgment |
| <a id="index-w-09"></a>[W-09](#w-09) | cite only what exists | checked |
| <a id="index-w-10"></a>[W-10](#w-10) | § names a section of the specification | checked |
| <a id="index-w-11"></a>[W-11](#w-11) | give every reference a few words | judgment |
| <a id="index-w-12"></a>[W-12](#w-12) | bullets only for real lists | judgment |
| <a id="index-w-13"></a>[W-13](#w-13) | backticks only for code | judgment |
| <a id="index-w-14"></a>[W-14](#w-14) | bold only for template fields, and openers in the open list and the agent instructions | checked |
| <a id="index-w-15"></a>[W-15](#w-15) | no header over a section of three lines or fewer | checked |
| <a id="index-w-16"></a>[W-16](#w-16) | do not restate in a closing sentence | judgment |
| <a id="index-w-17"></a>[W-17](#w-17) | keep an item short by leaving out kinds of detail | judgment |
| <a id="index-w-18"></a>[W-18](#w-18) | every claim is true of what it names | judgment |
| <a id="index-w-19"></a>[W-19](#w-19) | nothing durable cites working material | checked |
| <a id="index-w-20"></a>[W-20](#w-20) | no em-dash | checked |
| <a id="index-w-21"></a>[W-21](#w-21) | none of the words in the table | checked |
| <a id="index-w-22"></a>[W-22](#w-22) | a permitted judgment word carries a marker | checked |
| <a id="index-w-23"></a>[W-23](#w-23) | none of the other listed words | checked |
| <a id="index-w-24"></a>[W-24](#w-24) | no status decoration | checked |
| <a id="index-w-25"></a>[W-25](#w-25) | each fact is written in one document | judgment |
| <a id="index-w-26"></a>[W-26](#w-26) | a file loaded every session holds what no check covers | judgment |
| <a id="index-w-27"></a>[W-27](#w-27) | a present defect is written only as an open item | judgment |
| <a id="index-w-28"></a>[W-28](#w-28) | the decision log holds only decisions about the system | judgment |
| <a id="index-w-29"></a>[W-29](#w-29) | a rule says what to do and why | judgment |
| <a id="index-w-30"></a>[W-30](#w-30) | a decision has its fields, in order | checked |
| <a id="index-w-31"></a>[W-31](#w-31) | a decision's title states the decision | judgment |
| <a id="index-w-32"></a>[W-32](#w-32) | a decision describes only the present | judgment |
| <a id="index-w-33"></a>[W-33](#w-33) | a decision uses none of the history words | checked |
| <a id="index-w-36"></a>[W-36](#w-36) | **Rejected.** names only an alternative likely to be proposed again | judgment |
| <a id="index-w-37"></a>[W-37](#w-37) | a reversed decision becomes a tombstone | checked |
| <a id="index-w-38"></a>[W-38](#w-38) | a partial change rewrites the earlier entry | judgment |
| <a id="index-w-39"></a>[W-39](#w-39) | a rewrite keeps every fact | judgment |
| <a id="index-w-40"></a>[W-40](#w-40) | an entry records one decision | judgment |
| <a id="index-w-41"></a>[W-41](#w-41) | a decision never points to open work | checked |
| <a id="index-w-42"></a>[W-42](#w-42) | evidence is cited by the commit that recorded it | judgment |
| <a id="index-w-50"></a>[W-50](#w-50) | an open item's form, naming the problem, step or question rather than the fix | judgment |
| <a id="index-w-51"></a>[W-51](#w-51) | a long open item holds detail of another kind | judgment |
| <a id="index-w-52"></a>[W-52](#w-52) | delete or close a finished open item, and say what it found | judgment |
| <a id="index-w-53"></a>[W-53](#w-53) | open items are grouped by milestone, and a finished one leaves no record | judgment |
| <a id="index-w-55"></a>[W-55](#w-55) | a pattern applies beyond this project, and this project follows it | judgment |
| <a id="index-w-56"></a>[W-56](#w-56) | a pattern names nothing in this repository | checked |
| <a id="index-w-57"></a>[W-57](#w-57) | a pattern states one rule, then its reason | judgment |
| <a id="index-w-58"></a>[W-58](#w-58) | a value states a commitment, not a technique | judgment |
| <a id="index-w-59"></a>[W-59](#w-59) | nothing cites a value or a pattern | checked |
| <a id="index-w-65"></a>[W-65](#w-65) | an explanation cites nothing | checked |
| <a id="index-w-80"></a>[W-80](#w-80) | one requirement per paragraph of the specification | judgment |
| <a id="index-w-81"></a>[W-81](#w-81) | the specification carries no dates | checked |
| <a id="index-w-82"></a>[W-82](#w-82) | every requirement is grounded in a benefit | judgment |
| <a id="index-w-83"></a>[W-83](#w-83) | the specification carries no status and no plan | judgment |
| <a id="index-w-84"></a>[W-84](#w-84) | the specification cites no decision | checked |
| <a id="index-w-85"></a>[W-85](#w-85) | a change that makes the specification untrue, or adds to it, changes it in the same commit | judgment |
| <a id="index-w-86"></a>[W-86](#w-86) | the specification names no field | judgment |
| <a id="index-w-90"></a>[W-90](#w-90) | the form of a commit message | judgment |
| <a id="index-w-91"></a>[W-91](#w-91) | a commit that records evidence says how it was run | judgment |
| <a id="index-w-101"></a>[W-101](#w-101) | a commit message states a rule's substance, never its ID | judgment |
| <a id="index-w-102"></a>[W-102](#w-102) | no decision or specification cites a tracker item's reference | checked |

## The reader

The reader was not here when the work was done. They may be reading months later,
with no memory of the session, looking for one answer. They may not write code, and
they may be a person or a model working for one.

<a id="w-01" href="#index-w-01">↑ index</a>

W-01. Name the people involved with the words the project's rules file fixes, one
word for each role, and use no word for two roles. A word that names two roles makes
every sentence that uses it ambiguous. The project's rules file narrows this rule as
W-01a.

## Rules

<a id="w-02" href="#index-w-02">↑ index</a>

W-02. Put the answer first. The first sentence of any item, and of each paragraph
and list item within it, says what is true, what was decided or what is wrong.
Background, evidence and history come after it, and only if the reader needs them to
trust or apply the answer. Never make the reader infer the point of a paragraph from
its supporting details: state the point, then say why it is true.

<a id="w-03" href="#index-w-03">↑ index</a>

W-03. Write plain, complete sentences in paragraphs. Use one idea per sentence and
the active voice. When a sentence needs a second reading, split it. Use a pronoun only
where it can refer to one thing. Where it could refer to more than one, repeat the
noun. This holds inside a sentence as much as between sentences: where a sentence
holds a subject, an object or a noun in an earlier phrase, and the pronoun could mean
any of them, write the noun.

<a id="w-04" href="#index-w-04">↑ index</a>

W-04. State the fact rather than a saying about it. "A check that cannot fail reads
as protection" makes the reader work out the rule. "Every check has a test that
makes it fail" states the rule.

<a id="w-05" href="#index-w-05">↑ index</a>

W-05. Leave out the process. Do not describe how you got to the answer ("Asked
whether…", "Reading it closely turned up…", "The honest result is…"). If the route
matters, because something was tried and failed, record what was tried and what
happened.

<a id="w-06" href="#index-w-06">↑ index</a>

W-06. Describe what the system is, not what you changed. "The parser reads the
config at startup", not "Updated the parser to read the config at startup". Change
history belongs in commit messages.

<a id="w-07" href="#index-w-07">↑ index</a>

W-07. Give numbers with units, and dates for observations. "16s on 09-22", not "a
few seconds". Say whether something was observed or only read from the code.

<a id="w-08" href="#index-w-08">↑ index</a>

W-08. Name a mechanism by what it does, not by the project's word for it. If a term
of the project's own has to appear ("watermark", "fence"), say what it is the first
time it appears in that item.

<a id="w-09" href="#index-w-09">↑ index</a>

W-09. Cite only what you have checked exists.

<a id="w-10" href="#index-w-10">↑ index</a>

W-10. The mark § always names a section of the specification. Refer to a section of
the same document in words: "section 4", not "§4".

<a id="w-11" href="#index-w-11">↑ index</a>

W-11. Give every reference a few words. "D-054 (verification gates sync)", not
"D-054".

<a id="w-12" href="#index-w-12">↑ index</a>

W-12. Use bullets only for real lists: options, steps in order, items to compare.
Do not break an explanation into bullets.

<a id="w-13" href="#index-w-13">↑ index</a>

W-13. Use backticks only for things that appear in code or at a terminal:
identifiers, file names, commands, environment variables. Not for emphasis.

<a id="w-14" href="#index-w-14">↑ index</a>

W-14. Use bold only for an item's opening sentence in the open list, for the opening
sentence of a paragraph or a list item in the agent instructions, and for the field
names the templates define. Nowhere else. In particular, do not open a paragraph with
a bold label and a fragment ("**Where the code lives.** Signaling needs…"), and do
not use bold for emphasis inside a sentence. If a thing needs a name and an
explanation, write a sentence. The agent instructions, such as `CLAUDE.md`, are read
by the model at the start of every session, and a bold opening sentence lets the
model and a person who skims pick out each rule from its reasons.

<a id="w-15" href="#index-w-15">↑ index</a>

W-15. Use headers only on sections long enough to need one. A three-line section
does not.

<a id="w-16" href="#index-w-16">↑ index</a>

W-16. Stop when the item has said what it needs to. Do not restate it in a closing
sentence.

<a id="w-17" href="#index-w-17">↑ index</a>

W-17. Keep an item short by leaving out kinds of detail, never by compressing what
belongs in it. Each template says what an item holds, and process, history and
restated decisions are not among them. An item that holds only what belongs is not
too long, whatever its length. An allusion or an aphorism in place of an
explanation makes an item shorter and fails the reader.

<a id="w-18" href="#index-w-18">↑ index</a>

W-18. Every claim is true of what it names. A count, a line number, a quotation, and
what a citation says its source holds must each match the source. When the source
can change, as a line number or a count can, say which version the claim describes:
a commit, or a date. A citation that resolves to a real entry but attributes to it
something it does not say breaks this rule, although W-09's test passes.

<a id="w-19" href="#index-w-19">↑ index</a>

W-19. Working material lives in `docs/work/`. It serves one open item, such as a
checkpoint of a rewrite in progress, and is deleted with that item. In a project that
keeps its open items in a tracker, each item's material is in a folder named for the
item's ID, such as `docs/work/123/`, and the folder is deleted when the item closes.
Working material may use the **Run:** and **Result:** fields to record a run. Nothing
durable cites it, because the citation would outlive it: only an open item and other
working material may. A fact in it that stays true after its item is done moves to a
durable record or an open item before it is deleted.

## Words and marks to avoid

<a id="w-20" href="#index-w-20">↑ index</a>

W-20. Do not use an em-dash. The one allowed is the one in a decision's heading,
`# D-NNN — <title>`. The em-dash is banned for what it usually does: it lets a
finished sentence carry a second idea, often as a twist or a reveal ("handshakes —
seconds of work"), or holds a sentence open around an aside. Replacing it with a
comma or a semicolon keeps that structure and defeats the rule. Split the sentence
instead: use two sentences, or a colon only when what follows explains or lists what
came before.

<a id="w-21" href="#index-w-21">↑ index</a>

W-21. Do not use the words in this table.

| avoid | use instead |
|---|---|
| "load-bearing" | say what depends on it |
| "honest", "honestly" | drop it; state the fact |
| "the point", "is the point" | say what the thing is for |
| "not merely" | "also", or two sentences |
| a British spelling, such as "behaviour", "judgement" or "recognise" | the American spelling |

<a id="w-22" href="#index-w-22">↑ index</a>

W-22. Use "precisely" and "exactly" only where the word carries meaning, and
"deliberately" only where it contrasts with an accident; otherwise drop it. A use
that stays carries a marker directly after the word, giving the reason it stays.
The marker is an HTML comment, so it does not show when the document is rendered:

```markdown
The relay was chosen deliberately<!-- writing: contrasts with an accident -->.
```

No other word takes a marker. Nothing in the text separates a permitted use from an
emphatic one, so without a marker the test could only fail every use or none. A list
of exceptions by file and line in the test would move with every edit above them,
and would keep the reason away from the word it excuses. Nothing checks that a
marker's reason is true.

<a id="w-23" href="#index-w-23">↑ index</a>

W-23. Also avoid: leverage, utilize, robust, seamless, comprehensive, ensure,
nuanced, testament, tapestry, delve, crucial. Say what actually happens.

<a id="w-24" href="#index-w-24">↑ index</a>

W-24. No status decoration: no check marks, emoji, "Note:" or "Important:".

A project's `rationale.json` can ban more words, each with its message and the ID of
the project's rule that bans it.

## Where a thing is written

The documents map is a table that names each document and the question it answers.
It is written once, in the file that `roles.documents_map` in `rationale.json` names,
which is usually the agent instructions, so that an agent reads the map before writing
anything.

<a id="w-25" href="#index-w-25">↑ index</a>

W-25. Write each fact in the one document whose question it answers, and nowhere
else.

<a id="w-26" href="#index-w-26">↑ index</a>

W-26. A file loaded into every session, such as `CLAUDE.md`, holds only what no check
covers: a prohibition, a judgment, a residual risk. Where a test covers a fact, the
file points at the test and states the rule that depends on it, because the
unchecked copy is the one that goes wrong without anybody seeing.

<a id="w-27" href="#index-w-27">↑ index</a>

W-27. A defect in the present code is written only as an open item. A sentence
about what the code gets wrong is false once the defect is fixed, and in a decision
or a specification it makes the text around it false with it.

<a id="w-28" href="#index-w-28">↑ index</a>

W-28. The decision log holds only decisions about the system: what it does, and the
detail beneath any specification. How a document is written, where a thing is
written, and how the documents are checked are rules in this guide or the project's
rules file, where a rule and its reason can be corrected together. The log is a
directory, one file for each decision, which every check of decisions reads.

<a id="w-29" href="#index-w-29">↑ index</a>

W-29. A rule in this guide states what to do. It gives a reason only where the rule
would surprise a reader, and the reason says what the rule protects, in general
terms, never what happened while the rule was absent. It names an alternative only
where somebody would otherwise be likely to propose it again, in one sentence.

## Templates

### A decision (a file in `docs/decisions/`)

A decision entry reminds a reader what was decided and what persuaded the project, in
under a minute. It is not the story of how the decision was reached, and what was
observed on the way is cited under W-42.

`D-` stands for the project's decision prefix, which `rationale.json` names. A
project whose decisions cite another repository's decisions writes each such citation
with the name `rationale.json` gives that set, such as "public D-054", so that a reader
can tell which log it names.

<a id="w-30" href="#index-w-30">↑ index</a>

W-30. An entry has a **Date:** line whose status is "active" or "not built" and which
ends with **Areas:**, a comma-separated list of one or more areas from the areas file,
`docs/decisions/areas.md`, then **Decision.**, an optional **Rejected.**, an optional
**Limits.** and an optional **Revisit when**, in that order. A project's rules file
can define fields of its own, which `decisions.extra_fields` in `rationale.json`
names with the template field each follows, and each such field stands in that place.
Omit an optional field when it has nothing to hold. An entry follows this template, in
which `<!-- optional -->` marks each optional field:

```markdown
# D-NNN — <what was decided, as a statement>

**Date:** YYYY-MM-DD · **Status:** active | not built · **Areas:** <one or more>

**Decision.** <Two or three plain sentences: what we do, and the reason that
persuaded us. The first sentence must make sense on its own.>

<!-- optional -->
**Rejected.**
- *<Alternative.>* <Why not, in one or two sentences.>

<!-- optional -->
**Limits.** <What nothing checks that could hurt a reader who did not know it, such
as what the decision does not decide.>

<!-- optional -->
**Revisit when** <a condition somebody could observe>.
```

A decision is not built when the program built from the commit that holds it lacks
code that does what it decides, and active when that code is written and tested. A
decision whose code is written and tested is active even while what it decides waits
on a step outside the program, such as a key signed elsewhere, a file a server must
serve or a service somebody must run, and an open item names that step. A status
read this way changes with the code, and not with the step that lets users reach the
code.

**Limits.** is rare: an entry has one only when something that nothing checks could
hurt a reader who did not know it.

<a id="w-31" href="#index-w-31">↑ index</a>

W-31. The title is the decision, not the topic: "`stop` finds a daemon by the
addresses it holds", not "Stopping the daemon".

<a id="w-32" href="#index-w-32">↑ index</a>

W-32. An entry describes the decision as it stands now, so that a reader can
understand what the project does with as little to hold in mind as possible. It says
nothing about what was there before: not what the system used to do, not what this
replaced, not who asked or what happened on the way. A decision states only what it
decides. Something decided elsewhere appears only when the reader needs it to apply
this one, and then as a citation with a few words, not restated.

<a id="w-33" href="#index-w-33">↑ index</a>

W-33. Words that describe the system as it stood when the decision was made
("stays", "is kept", "continues to", "already", "no longer", "used to",
"previously", "replaced") are history whatever their tense, and an entry uses none
of them.

<a id="w-36" href="#index-w-36">↑ index</a>

W-36. **Rejected.** names an alternative only where somebody would otherwise be
likely to propose it again, which is the test W-29 sets for a rule. An alternative
that nobody would propose again is left out, and an entry with none omits the field.

<a id="w-37" href="#index-w-37">↑ index</a>

W-37. When a decision reverses an earlier one, the earlier entry is replaced by a
tombstone. A tombstone keeps the number and the title, so that references to it
still resolve, and nothing else:

```markdown
# D-NNN — <original title>

**Status:** withdrawn YYYY-MM-DD. Replaced by D-MMM (<words>).
```

The replacing decision's **Rejected.** names the withdrawn approach in words, not
by its number, and says why it does not hold, citing the evidence under W-42. A
withdrawn decision is the alternative most likely to be proposed again, and the
reason against it has to stay where it can be corrected.

A decision that W-28 places in a rules file becomes a tombstone of a second kind,
naming the rules file and the rule that holds it, or the section when no one rule
does:

```markdown
**Status:** moved YYYY-MM-DD to `<rules file>`, W-NN (<words>).
**Status:** moved YYYY-MM-DD to `<rules file>`, "<heading>".
```

A decision that is a plan for the work rather than a decision about the system, such as
an order to do things in, becomes a tombstone of a third kind. A plan is ephemeral
(W-53), so nothing replaces it and nothing records it elsewhere:

```markdown
**Status:** removed YYYY-MM-DD: a plan for the work, not a decision about the system (W-53).
```

<a id="w-38" href="#index-w-38">↑ index</a>

W-38. When a later decision changes only part of an earlier one, rewrite the earlier
entry so that it states only what still holds, and name the removed part in the
later decision's **Rejected.** in the same way. A later decision that makes an
exception to an earlier one for a narrower case changes no part of it, so the earlier
entry is left as it is, and the later one says it is an exception, citing the earlier
one. The later entry states only how it departs from the earlier one, and neither
restates the earlier one nor says where else it holds. An earlier entry then never has
to name every exception made after it.

<a id="w-39" href="#index-w-39">↑ index</a>

W-39. When rewriting an entry, keep every fact, reference and number from the
original, either in the entry or in the commit it now cites. Remove one
only by saying in the commit message what was removed and why.

<a id="w-40" href="#index-w-40">↑ index</a>

W-40. An entry records one decision. A second decision, one that has alternatives
of its own and could be reversed without reversing the first, gets its own entry.
Two signs that an entry holds more than one: a title joining two statements with a
semicolon or "and", and a paragraph opening with a bold statement that is not a
template field. When an entry is split, the decision most citations mean keeps the
number, each other decision takes the next number, and every
citation of the old number is checked against its few words (W-11) and pointed at
the entry that now holds what it describes. A second decision that another entry
already holds folds into that entry rather than taking a number. An entry that a later
decision has changed in part is rewritten to what still holds (W-38) before it is
split, so that nothing reversed is copied into a new entry.

<a id="w-41" href="#index-w-41">↑ index</a>

W-41. A decision never points to open work: not to the open list, not to working
material in `docs/work/`, and not to an item in a tracker, by its address or by its
reference (W-102). Open work is deleted or closed when it is resolved, so a pointer to
it is written knowing it will go stale.
**Limits.** states the decision's scope, what it does not decide, which stays true
after a later decision settles the question. The open item points the other way,
citing the decision it concerns: "D-123 (finding a daemon by the addresses it holds)
leaves undecided whether…".

<a id="w-42" href="#index-w-42">↑ index</a>

W-42. Evidence of a past run is cited by the commit that recorded it, as
`<commit>:<path>` for a file or `<commit>` for a message, and no document retells it.
What someone else's software does is recorded where the documents map says, and what
the project's own code does is a test. A commit never changes, so a citation of it
needs no upkeep, while a retelling is a new set of claims about the run that every
edit has to check against the original again. A findings document kept in the tree
is that retelling. A reader has to run `git show` to read the evidence, and evidence
has to be committed before anything can cite it.

### An open item

A project keeps its open items in one of two places, which `open_items` in
`rationale.json` names. In file mode, the default, they are the open list, the file
`docs/open.md`. In tracker mode, each is an item in an issue tracker, such as an issue
on GitHub, and `rationale.json` names the commands that list, read and create items.
The rules below hold in either mode, and say where the two differ.

<a id="w-50" href="#index-w-50">↑ index</a>

W-50. An item takes this form. An item is a problem, a step outside the program that
something waits on, such as a key somebody must sign, or a question not yet answered.
Its opening sentence names the problem, names the step with what waits on it, or states
the question, and never names a fix. In the open list, the opening sentence is bold and
the rest follows it. In a tracker, the item's title is the opening sentence, without
bold, and its body is the rest:

```markdown
**<The problem, step or question, in one sentence a reader could act on.>** <What
happens now, observed or read from the code, with the date. Who it affects and how.>

<What would fix it. If there are several options, list them, each with its cost.
If something is unknown, say what would answer it.>
```

An opening sentence such as "`status` on first use fails instead of answering" names
a problem, one such as "No install can check a release until the release key is signed
outside the project" names a step and what waits on it, and one such as "Make cli.sh
exit 0" names a fix.

<a id="w-51" href="#index-w-51">↑ index</a>

W-51. An item past about 25 lines usually holds detail of another kind: the record
of a run belongs in a commit message (W-42), and the reasoning for a choice in a
decision. A finding is something learned that bears on the item's problem, whether
from a run, a document, the code or reasoning. A finding that says why the item is
open, why a path is blocked or what an option costs stays in the item, with its
source.

<a id="w-52" href="#index-w-52">↑ index</a>

W-52. Remove an item when it is done; never mark it done. In file mode, the commit
that deletes an item from the open list says what the item's findings were and what ended the
item, and cites the commits that recorded the runs those findings rest on. A decision
the item produced cites the deleting commit. In a tracker, the item is closed by the
tracker's convention, such as closing an issue as completed or as not planned, and the
closing comment says what the findings were and what ended the item, citing the same
commits. A decision the item produced cites those commits, never the item.

<a id="w-53" href="#index-w-53">↑ index</a>

W-53. Open items are grouped by milestone: a set of related functionality. In the
open list, a sentence that opens the milestone's section names it, and the section is
deleted with its last item. In a tracker, the grouping is the tracker's own, its
milestones or its labels, and a milestone is closed with its last item. Nothing in
the repository records or refers to a milestone or a label once its last item is
gone. An order for the
remaining work, when one helps, is the order of the sections or the tracker's
ordering, and changes as the work does. A plan is ephemeral: the more of it is done,
and the more the work teaches, the less of it still holds.

<a id="w-102" href="#index-w-102">↑ index</a>

W-102. In tracker mode, neither a decision nor the specification cites an item's
reference, such as `#123` or `PROJ-123`. A reference is how a document points to an item, and the
item closes when it is done, so a reference in a durable record names finished work.
The item cites the decision or the section instead.

### A pattern (`docs/patterns.md`)

<a id="w-55" href="#index-w-55">↑ index</a>

W-55. The patterns are a selection: general techniques, each of which could apply to
hundreds of other projects, chosen because they suit this project and followed by it.
A pattern is stated in neutral, general terms. A pattern is a technique: a way of
building, with a mechanism a reader can apply to code or data. A commitment about
whom the project serves is a value, in `docs/values.md`. A choice that makes sense
only here is a decision. A pattern this project does not follow belongs in no list
of its.

<a id="w-56" href="#index-w-56">↑ index</a>

W-56. A pattern names nothing in this repository: no decision, nothing else a
document may cite, such as a section of a specification, and not the project's name.
A pattern stated in this project's terms goes stale when those terms change, and
cannot be read in another project.

<a id="w-57" href="#index-w-57">↑ index</a>

W-57. A pattern states one rule, as an instruction, and then the reason it holds,
never an example from this project:

```markdown
<The rule, as an instruction any project could follow.> <Why it holds, in general
terms.>
```

A pattern has no ID.

### A value (`docs/values.md`)

<a id="w-58" href="#index-w-58">↑ index</a>

W-58. A value states a commitment about whom this project serves and what it owes
them:

```markdown
<The commitment, as a statement of what this project holds itself to.>
```

It is not a technique, so no mechanism follows from it alone, and it may name
this project. A value has no ID.

<a id="w-59" href="#index-w-59">↑ index</a>

W-59. Nothing cites a value or a pattern. No decision, specification section, open
item or line of code refers to one: the agent instructions import both files, so
every session reads them whole. The `values-review` skill quotes a value's words in
its report, to say which value a change bears on. The report goes to a person and is
not kept, so this rule does not govern it. An open item or decision written from one
of its findings states the problem in that item's or decision's own words, and quotes
no value.

### An explanation (`docs/explanations/`)

An explanation walks a reader through how something works, in whatever form
teaches it best. W-65 is the only rule in this guide that applies to it.

<a id="w-65" href="#index-w-65">↑ index</a>

W-65. An explanation cites nothing: no decision, and nothing else a document may
cite. It says what the cited entry would have held instead. A citation has to be kept
in step with the entry it names, and an explanation is written once and read long
after.

### A requirement in the specification

<a id="w-80" href="#index-w-80">↑ index</a>

W-80. State one requirement per paragraph, in the present tense: "The server stops
only a process it has identified as one of its own." Give at most one sentence of
reason. No evidence and no history. Evidence has a method, a date and a version, and a
requirement has none, so evidence written as a requirement reads as timeless and goes
stale without anything in the sentence saying so.

<a id="w-81" href="#index-w-81">↑ index</a>

W-81. The specification carries no dates.

<a id="w-82" href="#index-w-82">↑ index</a>

W-82. Every requirement is grounded in a benefit to the user or to the product
owner, and its sentence of reason says what the benefit is and whose it is. A
requirement that benefits neither does not belong in the specification. A project's
rules file can narrow which benefit justifies a kind of requirement, as W-82a.

<a id="w-83" href="#index-w-83">↑ index</a>

W-83. The specification carries no status and no plan. Nothing in it says what is
built, finished, partial, deferred or next, nothing orders the work, and nothing points
to open work, as W-41 says of a decision: actions not yet taken are open items,
and what has been built is the code. A requirement is stated the same way whether or
not it is met yet. Status in the specification goes stale with every commit, and a
reader cannot tell a requirement from a report.

<a id="w-84" href="#index-w-84">↑ index</a>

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

<a id="w-85" href="#index-w-85">↑ index</a>

W-85. A change that makes a requirement in the specification untrue, or that gives
the user something no requirement covers and that is at the specification's grain
(W-84), changes the specification in the same commit as the decision or the code that
makes it. A change below that grain, such as a message's wording, a page's layout or a
limit's value, changes only the decision or the code that holds it.

<a id="w-86" href="#index-w-86">↑ index</a>

W-86. The specification names no field. It describes what a thing carries, such as
an order's identifier or the account that placed it, and the code names the fields.

### A commit message

<a id="w-90" href="#index-w-90">↑ index</a>

W-90. A commit message takes this form, for somebody reading `git log` who wants to
know whether this commit matters to them:

```text
<What changed, in the imperative, under about 60 characters>

<What was wrong or missing, and how it showed. What changed. How it was
checked, if it was.>

Co-Authored-By: …
```

Wrap the message at 72 columns. The body is usually 3 to 10 lines.

<a id="w-91" href="#index-w-91">↑ index</a>

W-91. A commit that records evidence for a decision to cite says, in its message or
in a file it adds, when the run happened, what was done, enough to repeat it, what was
seen, and what the run does not show. It names the machines the run used, the version
of the compiler or interpreter, the version of each dependency the run involved, and
the version of any other program the run drove. It records
observations, never instructions: what to do about them goes in an open item.

<a id="w-101" href="#index-w-101">↑ index</a>

W-101. A commit message never cites a rule of this guide or of a project's rules
file by its ID. Where a commit follows or fixes a rule, the message says what the
rule asks, such as "a pronoun that could mean two things" or "a decision's fields
out of order". A commit message cannot be rewritten once others hold it, and its
reader is in `git log` without the guide open, so an ID tells them nothing there and
would name the wrong rule if the rule ever moved to another file.

## Enforcement

The checks are the Go package at the root of br-rationale, which the `rationale`
command runs. `rationale check` reads `rationale.json` at the project's root and runs
each check below, and a project in any language runs it from its test command, its CI
or a git hook. A Go project's test can call the package instead:
`rationale.CheckTree` runs each check as a subtest, and a function for each check,
such as `CheckCitations`, runs that check alone, for a project that names its tests.

The writing check, `CheckWriting`, checks every document a person reads, which
`documents` in `rationale.json` names as globs. It reports each word and mark listed
above, with its line, except that working material is not checked for spelling, since
it quotes earlier text, and nor is a document `exempt.spelling` names. The project's
own banned and required words are checked the same way.

The check parses each document with `github.com/yuin/goldmark` and checks only the
prose, because the rules govern prose and the documents quote code that breaks them:
the decision template's own heading, with its em-dash, sits in a fenced block. Code
spans, code blocks and text inside HTML blocks are not checked. goldmark is pure Go,
so a project that builds with `CGO_ENABLED=0` still does. goldmark can split one
sentence into several text nodes, so the check joins a document's prose before
matching a phrase. Scanning lines with regular expressions would need its own handling
for indented code, code spans and table cells, and each one missed reports a problem
in text no rule governs.

A use of "precisely", "exactly" or "deliberately" passes only with a marker
directly after it (W-22). The check also reports a marker that gives no reason, and a
marker that follows no word it can excuse.

Documents not yet rewritten are listed in `exempt.not_yet_rewritten` and exempt. The
check fails when a listed document passes, so that it comes off the list in the
commit that rewrote it. A document that quotes every word it bans, such as a
project's rules file, is listed in `exempt.never` with the reason. The word and
structure checks skip the explanations directory. The explanations check,
`CheckExplanations`, checks only W-65 there, reading code spans as well as prose.

The citations check, `CheckCitations`, checks every citation in the files
`citation_sources` names, except those `exempt.citations` lists. Each citation of the
project's own decisions must have a file in the decision directory, and each citation
into another repository's decisions a file in that repository's checkout, which
`external_decisions` names. A citation written with another set's prefix and without
its name is reported, since a reader cannot tell which log it means. Each § must name
a numbered heading or numbered step in the specification, when `spec` names one
(W-10), and each citation of a registry an entry in it, when `registries` names one.
Each `<commit>:<path>` must be a file that commit holds, when `commit_citations` is
set. No document is exempt by default. A decision that was withdrawn keeps its
tombstone, so citations of it still resolve.

The structure check runs with the word check and on the same documents. Bold appears
only as a template's field names, in decisions and working material, as the opening of
an item in the open list, and as the opening of a paragraph or list item in the agent
instructions. No header sits over a section of three lines or fewer; a document's
title, the headers a template defines, a registry's generated headings and a
specification's numbered headings, which § citations name, are exempt. No document
other than the open list and working material cites working material. In tracker
mode, working material is any Markdown document under the working-material directory,
at any depth. The patterns
document names no decision, nothing else a document may cite and not the project
itself, and no document other than the agent instructions names the values or
patterns document. The specification, when `spec` names one, carries no date (W-81)
and cites no decision (W-84). No length limit
is checked, because a limit is met most cheaply by compressing, which is the failure
W-17 describes. The header rule is not such a limit: what it asks for is removing the
header.

The decisions check, `CheckDecisions`, checks every decision, reading the log as
Markdown so that a field name inside code does not count as the field. It checks
W-30, W-33 and W-41 on each, reading each area against the areas file; for W-41
it rejects a mention of the open list or the working-material directory, or a link to
a ClickUp, GitHub issue, Jira or Linear task, or, in tracker mode, to an item in the
tracker `rationale.json` names. Every tombstone, whatever its number,
must hold only its status line. A withdrawn entry must name the decision that
replaced it, and that decision must have a **Rejected.**. A moved entry must name a
rules file, and a rule or a heading that this guide or the project's rules file
holds. A removed entry must say that it was a plan, with W-53. It also checks that
each decision file holds one decision, that its name carries that decision's number
and a slug of its title, that no number appears twice, and that each row of the areas
file says what its area covers.

A field that `decisions.extra_fields` names is accepted after the template field it
follows. With `sourced_list` set, it must hold a list, and each item must name a
source: a decision, anything else `rationale.json` lets a document cite, a file named
in backticks, a commit or a URL. Each problem with the field cites the rule the
setting names, which the project's rules file indexes as checked.

The rules check, `CheckRuleIndex`, checks that the rule indexes and the checks agree.
Every rule in an index has a paragraph starting with its ID in the same file, and no
ID is indexed twice across the files. Every entry carries its own anchor and links to
the rule's, and every rule carries its anchor and links back to its entry, in the form
given at the top of this guide. No anchor appears twice in a file. Every rule marked
checked is reported by some check: this package's, one `rationale.json` gives an ID,
or one in the files `rule_check_files` names, which cite the ID inside a double-quoted
string, as Go and most other languages write one. Every ID a check reports is in an
index and marked checked.

In tracker mode, the citations check also reports each match of the tracker's
reference pattern in a decision or the specification (W-102), and the open-items
check, `CheckOpenItems`, runs the tracker's list command when the working-material
directory holds anything, and reports each entry in the
working-material directory that is not a folder named for the ID of an item the
tracker lists open (W-19). When the command fails, the check fails with the command's
error, except inside the git pre-push hook, where it notes that the folders were not
checked and passes. In file mode, the open-items check has nothing to check.

The sync check, `CheckSync`, checks that the subtree holds the br-rationale commit it
was last synced to, as the README describes.

The rules no test can decide are reviewed by the `writing-review` skill, which a
person or an agent runs. Run it on a document before taking it off the exemption
list, and on a change to a document before committing it. It runs the checks above on
the named documents whether or not they are exempt, reviews the rest, and reports
findings without changing anything. It reads this guide and the project's rules file
in full each time and restates none of their rules. Every finding quotes the text it
is about, and `rationale verify-findings` drops any finding whose quote is not in the
file, because a model's review can name text that does not exist. The review is not
part of the test suite, because it would need the network and a model, cost money on
every run, and give different results from run to run. Its judgment is not
reproducible, and nothing runs it unless somebody asks.