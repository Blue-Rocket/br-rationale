---
name: decisions
description: Find the decisions that govern an area before proposing a change to how anything works, and to answer why something is the way it is. Use before changing, simplifying or redesigning any part of the system that the decision log's areas cover.
---

# Decisions

The decision log holds one file for each decision. Each says what is decided and why it
persuaded the project, and names the alternatives rejected and why. Some entries also
hold Limits, and a project's rules file can add fields of its own, which
`decisions.extra_fields` in `rationale.json` names. The rejected alternatives are what
stop a change proposing again something that was ruled out.

## Read the configuration

Read `rationale.json` at the repository root. `decisions` names the log's directory
(`<dir>` below), its prefix (`<P>`, such as `D-`) and its areas file. `external_decisions`
names other repositories' logs this one cites, each with the name its citations carry,
such as `public D-`, and the path of that repository's checkout. `roles.open` names the
open list, `open_items` whether the open items are kept in a tracker instead, and
`spec`, when present, the specification.

## Find the decisions for an area

1. Read the areas file. It lists the areas, each with what it covers, and a decision
   may belong to several. With no areas file, list the areas in use with
   `rg -o 'Areas:\*\* .*' <dir> | sort | uniq -c`.
2. List the active decisions in an area. The date line of each file ends with its areas.

   ```
   rg -l 'Status:\*\* (active|not built).*Areas:.*\b<area>\b' <dir>
   ```

   A file name carries the number and the title, so the list is readable without
   opening anything.
3. Read each file found, and read **Rejected.** and **Limits.** closely. A change that
   revives a rejected alternative needs a reason the file does not already answer.
4. A subject that spans areas is found by its words in the titles, with
   `ls <dir> | rg -i 'word'`.
5. To follow a citation such as `<P>054`, run `ls <dir> | rg <P>054`. A citation into
   another log, such as `public D-054`, is followed the same way in that repository's
   checkout. A file whose status is withdrawn, moved or removed names what replaced it.

If no decision covers the area, read the specification's section for it, when the
project has one, and read the open list for what is unfinished or undecided. In
tracker mode, list the open items with `rationale/bin/rationale items list` and read
the ones whose titles bear on the area with `rationale/bin/rationale items read <id>`.

## Before proposing a change

Say which decisions govern the area and whether the change reverses one. A reversal is
recorded: the earlier entry becomes a tombstone, and the reason goes in the replacing
decision's **Rejected.**, as W-37 in br-rationale's `writing.md` says.
