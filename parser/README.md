# Go parser

This repository contains a Go parser for the Mitema syntax described in
[SPEC.md](../SPEC.md). It uses only the Go standard library.

```go
file, err := mitema.Parse("[[北風と太陽]]\n北風 -> 冷気\n太陽 => 説得")
if err != nil { /* handle syntax error */ }
_ = file
```

`Metadata.Value` is empty for entries such as `@prototype` that omit the value.

`Atom.Absent` marks a component introduced by `-`. In `A + B - B`, `Item.Atoms`
retains all three components in order. Only the last has `Absent` set.

`Parse` returns a syntax tree in source order, with positions on entries and
annotations. Relations retain their terms and operators, including lists,
chains, labels, negation and uncertainty. `#` annotations are available on their
associated nodes and in `File.Annotations`, which includes unattached annotations.
Doc comments are stored in `DocComments` on their document, top level, section,
or enclosing `define` entry. `Document.Header` exposes the text of the first
document Doc comment. `Document.Title` holds the title from a line such as
`=== The Social Construction of Reality` or the empty string for an untitled document.
For `<>` (antonymy) and `|` (co-hyponymy), `Relation` preserves the operator
and the full sequence of terms. For a definition, `Entry.Synonym` is true when
one quoted string fills the entire right-hand side, ignoring surrounding whitespace
and a trailing annotation. `Entry.Description` holds the decoded synonym
or the description with any quotation marks preserved. A parameter reference uses `Entry.ParameterRef`.
An `ArgumentDefinition` always matches a quoted synonym.
`Item.Uncertain` applies to the whole item, including applications and
combinations. A direct argument such as `F(G()?)` preserves the application
in `Argument.Term` and sets `Argument.Uncertain`.
`Annotation.Tags` holds tag names in source order. For example, the annotation
`#寓話 太陽との対照は #教訓 を参照` has tags `寓話` and `教訓`. Its `Text` is
`寓話 太陽との対照は #教訓 を参照`.
The marked node's `Emphasis` field stores the number of asterisks on each side.
It ranges from `NoEmphasis` (0) through `Emphasized` (1), `StronglyEmphasized`
(2), and `EmphasisLevel3` through `EmphasisLevel5` (3–5). The field belongs to the atom
for a name or application, the item for a whole combination or unknown,
the term for a whole list, and the argument for a simple name in a call.
Definitions and repeated top-level and section markers remain in source order;
consumers can build merged or last-definition-wins views from the tree.

A nominalized relation such as `(A -> B)` is an `Atom.Nominal`. The parser
keeps it inside the term without asserting it. In `X = (A -> B)`, the entry
has kind `"binding"` and stores the relation in `RightRelation`.
Call `entry.LookupBinding("X")` to get the most recent relation bound before
that statement in its top level, section, and view, or nil if none exists.
Rebinding changes later lookups only. Each `define` body has its own scope.
The parser retains names as written and does not expand them recursively.

A `define` entry holds its signature in `Signature` and its ordered body in
`Children`. To interpret a call, select its declaration and call
`bindings, err := declaration.Bind(callAtom)`. For a body line such as
`外すもの = 道具`, use `bindings[line.ParameterRef]` to obtain the actual
argument. With `拘束解除([足の鎖, 首の鎖], 囚人)`, that value holds the entire
list in `Term`. A quoted right-hand side such as `"道具"` stays in `Description`.
`Parse` preserves the call as a term in its original chain. Applications can
also be recorded without a matching declaration.

For a transformation label such as `=[拘束解除([足の鎖, 首の鎖], 囚人)]=>`,
`Operator.Label` holds the name and `Operator.LabelApplication` holds the call
as an `*Atom`. Pass the dereferenced atom to `Bind` to resolve its arguments.
`Operator.LabelCall` also identifies calls with no arguments, such as `=[変化()]=>`.

From the repository root, run `go -C parser test ./...`.
