# Go parser

This repository contains a Go parser for the Mitema syntax described in
[SPEC.md](../SPEC.md). It uses only the Go standard library.

```go
file, err := mitema.Parse("---- 寓話\n=== イソップ寓話\n[[北風と太陽]]\n[教訓]\n太陽 => 説得")
if err != nil {
    panic(err)
}
scope := mitema.Scope{
    Space:   "寓話",
    Realm:  "イソップ寓話",
    Theme:   "北風と太陽",
    Section: mitema.Name{Parts: []string{"教訓"}},
}
entries := scope.Entries(file)
fmt.Println(entries[0] == &file.Spaces[0].Realms[0].Themes[0].Sections[0].Entries[0]) // true
```

`File.Spaces` and `Space.Realms` preserve each namespace declaration.
`----` selects a space and resets the realm. `===` selects a realm within
the current space. Omitted names default to empty strings. Each `Realm.Themes` and
`Theme.Sections` slice retains repeated headings and their own metadata.
Use `scope.Entries(first, second)` to collect statements across parsed files
in argument order and source order. The lookup scans the trees and returns
pointers to the original entries. Only the last description of each term
survives. Relations and synonym definitions retain duplicates. Omit `Realm` for the
unnamed realm or `Section` for entries directly under a theme. Section paths
match exactly, so `[A.B]` and `["A.B"]` are distinct.

For files written before spaces were introduced, access `file.Realms[i]`
through `file.Spaces[0].Realms[i]`. The `Space` field on `Scope` and `Row`
defaults to the unnamed space.

## Reference paths

In `S.R/T.A.X`, `Name.Space` is `S`, `Name.Realm` is `R`, and `Name.Parts`
contains `T`, `A`, `X`. Omitted qualifiers stay empty. `R/T.A.X` uses the
current space and `T.A.X` starts with the theme in the current realm.
Quote a literal slash as in `"A/B"`. Section headings remain relative to
the current theme. The projection preserves explicit qualifiers in
`Element.PathSpace` and `Element.PathRealm`, or `Schema.LikeSpace` and
`Schema.LikeRealm` for a model path.

## Schema and Statement tables

Call `file.Tables()` after a successful parse to project the syntax tree into
the two logical tables in [Section 9](../SPEC.md#9-data-model).

```go
tables := file.Tables()
for _, statement := range tables.Statements {
    owner := tables.Schemas[statement.SectionID-1]
    target := tables.Schemas[statement.SchemaID-1]
    fmt.Println(owner.Name, target.Name, statement.Elements, statement.Status)
}
```

`Parse` checks that at most one heading per theme or full section path carries
metadata, tags, annotations, or doc comments. When combining files, use
`tables, err := mitema.BuildTables(first, second)`. It checks the same rule
across files and assigns IDs once for the collection. Errors identify both
headings by file number (starting at 1), line and column. For validation
without projection, call `mitema.ValidateHeadings(first, second)` before using
`scope.Entries` across files.

Filtering `Tables.Schemas` by `Kind` (`theme` or `section`) yields one row per theme and explicitly opened section
in first appearance order, including empty headings. The row's position
points to the heading carrying information, or the first heading if none
does. Heading notes stay on the heading schema.

Rows of kind `space` and `realm` include unnamed and empty scopes. Spaces
are shared by name and realms by (space, realm) across files. Their
`Doc` slices collect comments from all occurrences in input order.

Only schemas carry scope fields. `Schema.Section` is a `*string` holding the first path
component (nil at theme level). `Schema.Subsections` holds the remaining components.
The AST and `Scope.Section` still use the full path. Access `Elements` on
`Schema` or `Statement` directly.

Schema IDs start at 1. Look up an ID with `tables.Schemas[id-1]`.
Built-ins come first. Named calls share a row within a file and space.
`Schema.FileIndex` is one-based for local rows and zero for shared rows.
User schemas always have `Kind == "schema"`. Only undeclared schemas have
`Elements == nil`. A later declaration fills that slot without changing its ID. A declared zero-argument
schema has a non-nil empty slice. A model path alone creates no row.

`Statement.SectionID` identifies the owning theme, section or declaration.
`Statement.SchemaID` identifies the applied schema, including undefined targets.
To read a body, iterate over `Tables.Statements` in order and select rows
with `statement.SectionID == owner.ID`. Nested applications
use `Element.AppliedSchemaID`. Nested relation labels are indexed by operator
position in `Element.LabelApplications`. Mapping details stay in
`Statement.Children`.

IDs are local to one projection. Zero chain ID and sequence mean no chain.
For `[A,B] -> ?? -> C`, the two rows share a chain ID and have sequences
1 and 2. The first row keeps the list as one element. Statement metadata
and annotations apply to the enumeration once. Item notes stay on the items.
`Statement.Emphasis` holds the standalone call level or the larger whole-list
level. Each list also retains its own level. Any uncertain item makes the
row uncertain. Evaluate each pair using only its items and the row's negation.
Status is `affirmed`, `negated`,
`uncertain`, or empty when inapplicable. Keep the original tree for source
details such as empty enumerations, which produce no rows. Treat shared
metadata and paths as read-only.

## Syntax tree

`Metadata.Value` is empty for entries such as `@prototype` that omit the value.

In the table projection, `A + B - B` becomes `欠如(組み合わせ(A, B), B)`.
Both operations are binary elements of type `"application"`.

In the syntax tree, `Atom.Absent` marks a component introduced by `-`. In `A + B - B`, `Item.Atoms`
retains all three components in order. Only the last has `Absent` set.
`Atom.Group` holds the inner item in `human + (horse - head)`, keeping the
absence of the head local to the horse.

Lists preserve order and duplicates. `A -> []` records zero associations.
`A ->` is a syntax error. Read a chain one link at a time.
In `[A, B] -> C -> D`, only the first link expands, so `C -> D` occurs once.
`Item.Uncertain` preserves `?` on either side. In `A -> B? -> C`, both
links share the marked item in `Relation.Terms[1]`.
The same holds for `A -> ?? -> B`. Both links share one unknown term.
Separate statements `A -> ??` and `?? -> B` retain independent occurrences.

`Parse` returns a syntax tree in source order, with positions on entries and
annotations. Relations retain their terms and operators, including lists,
chains, labels, negation and uncertainty. Tags and comments are available on their
associated nodes and in `File.Annotations`, which includes unattached annotations.
Doc comments are stored in `DocComments` on their space, realm, theme, section,
or enclosing `define` entry. `Realm.Header` exposes the first realm Doc comment.
`Realm.Name` holds the realm name or the empty string for the unnamed realm.
For `<>` (antonymy) and `|` (co-hyponymy), `Relation` preserves the operator
and the full sequence of terms. For a definition, `Entry.Synonym` is true when
the right-hand side is a nonempty list of names. `Entry.SynonymPaths` and
`ArgumentDefinition.SynonymPaths` preserve the names in order. Each name's
`Parts` distinguishes `[A.B]` (two components) from `["A.B"]` (one component).
`SynonymAnnotations[i]` stores the annotations for the occurrence at
`SynonymPaths[i]`. They become tags and comments on that list element
in the tables, independently of annotations on the enclosing statement.
For a single synonym, `SynonymPath` also holds that name and `Description`
holds its components joined with dots. Both fields are empty for multiple
synonyms. A description preserves quotation marks. A parameter reference uses
`Entry.ParameterRef`. `Bind` compares synonym lists in order, component by component.
`Item.Uncertain` applies to the whole item, including applications and
combinations. A direct argument such as `F(G()?)` preserves the application
in `Argument.Term` and sets `Argument.Uncertain`.
`Annotation.Tags` stores tag names in source order, including duplicates.
For `#寓話 #教訓 ## 太陽との対照は #教訓 を参照`, the tags are `寓話` and `教訓`.
`Annotation.Text` contains only `太陽との対照は #教訓 を参照`. Use `##` for comments, including those without tags.
The marked node's `Emphasis` field stores the number of asterisks on each side.
It ranges from `NoEmphasis` (0) through `Emphasized` (1), `StronglyEmphasized`
(2), and `EmphasisLevel3` through `EmphasisLevel5` (3–5). The field belongs to the atom
for a name or application, the item for a whole combination or unknown,
the term for a whole list, and the argument for a simple name in a call.
Repeated theme and section headings remain in source order.

A nominalized relation such as `(A -> B)` is an `Atom.Nominal`. The parser
keeps it inside the term without asserting it. In `X = (A -> B)`, the parser
stores the literal text `(A -> B)` in the definition’s `Description` field.
In `claim(A -> B)` the argument uses `Argument.Relation`. In `claim((A -> B))`
it uses `Argument.Term` with an `Atom.Nominal`. Neither adds an outer entry.
An inner list stays inside the nominal, and the parser preserves operand order.

A `define` entry represents a schema declaration. The schema can be concrete or abstract.
`Bind` matches actual arguments to formal parameters and returns the correspondence
for interpreting the body. Mitema specifies no return value for the application.

A `define` entry holds its signature in `Signature` and its ordered body in
`Children`. For `define F(X) like a.b.c`, `Entry.Like.Parts` and `Schema.Like`
retain the model path as three components. The body is optional with `like`.
The parser does not load the model or inherit its parameters or body.
To interpret a call, select its declaration and call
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

## Updating descriptions and saving

```go
if err := file.Add("[[T]]\n[S]\nA = revised"); err != nil {
    return err
}
return file.Save("example.mitema")
```

`Parse` and `Add` keep the last description for the same left term and full
scope, including its own annotations and metadata. Each schema body is
independent. The order of files passed to `BuildTables` or `Scope.Entries`
determines which description wins, without modifying the input files.

`Add` appends source in the current scope and reparses it. Failed edits
leave the file unchanged. Refresh any entry pointers after a successful edit.
`Save` writes the source retained by `Parse` and `Add`, omitting superseded
descriptions. Direct edits to exported tree fields are not serialized.
