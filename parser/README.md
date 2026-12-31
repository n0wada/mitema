# Go parser

This repository contains a Go parser for the Mitema syntax described in
[SPEC.md](../SPEC.md). It uses only the Go standard library.

```go
file, err := mitema.Parse("---- 寓話\n=== イソップ寓話\n[[北風と太陽]]\n[教訓]\n    太陽 => 説得")
if err != nil {
    panic(err)
}
scope := mitema.Scope{
    World:   "寓話",
    Realm:  "イソップ寓話",
    Theme:   "北風と太陽",
    Section: mitema.Name{Parts: []string{"教訓"}},
}
entries := scope.Entries(file)
fmt.Println(entries[0] == &file.Worlds[0].Realms[0].Themes[0].Sections[0].Entries[0]) // true
```

`File.Worlds` and `World.Realms` preserve each namespace declaration.
`----` selects a world and requires an explicit realm declaration before any `open` or theme. `===` selects a realm within
the current world. Use a bare `===` for the unnamed realm. Omitted names default to empty strings. Each `Realm.Themes` and
`Theme.Sections` slice retains repeated headings and their own metadata.
Use `scope.Entries(first, second)` to collect statements across parsed files
in argument order and source order. The lookup scans the trees and returns
pointers to the original entries. Only the last description of each term
survives. Relations and synonym definitions retain duplicates. Omit `Realm` for the
unnamed realm or `Section` for entries directly under a theme. Section paths
match exactly, so `[A.B]` and `["A.B"]` are distinct.

For files without a world declaration, access realms through
`file.Worlds[0].Realms[i]`. In `Scope`, omit `World` to select the unnamed world.
Pass literal source names to `Scope.Entries`. The encoding described below
applies only to the projected declaration columns.

Line breaks follow [Section 2.3](../SPEC.md#23-line-continuation).

## Prose

Write headings, `open` and `define` in column one. Indent prose by two ASCII
spaces and expressions by four, including in `define` and mapping blocks.
The same rule applies to fragments passed to `Add`. At a statement boundary
the parser strips two spaces from prose and preserves a third. Four or more
spaces introduce an expression. Consecutive prose lines form one `Entry`
with `Kind == "text"` and the paragraph in `Text`. A blank line between
prose and an expression is optional. Continuation lines keep their usual rules.

Use an explicit `----` or `===` header even for prose in an unnamed world
or realm. Read these paragraphs from `World.Entries` or `Realm.Entries`.
Each paragraph produces a `Text` statement whose `OwnerID` points to that
world or realm declaration. Reopening a scope reuses the declaration ID
and keeps each paragraph in input order. Expressions still require a theme.

```text
[[Winter colors]]
  I noticed the red berries only after a long walk.
    ## Field notes

    Rowan berries -> a touch of red in the weave
```

The first row applies the built-in `Text` schema. Read its paragraph from
`Elements[0].Value` and its attached comment from `Note`. Prose takes
no metadata. See [Section 2.4](../SPEC.md#24-prose-text).

## Reference paths

In `S.R::T.A.X`, `Name.World` is `S`, `Name.Realm` is `R`, and `Name.Parts`
contains `T`, `A`, `X`. Omitted qualifiers stay empty. `R::T.A.X` uses the
current world unless `R` is an open alias, and `T.A.X` starts with the theme in the current realm.
Quote literal separators as in `"A::B"`. The old `/` separator is invalid outside quotes in paths. Section headings remain relative to
the current theme.
In projected tables, only elements of type `path` have a non-nil `Element.Path`
(`*Path`). It fills omitted qualifiers from the current scope, using empty
strings for unnamed scopes. For example, `T."A.B"` in world W and realm R
produces `{"type":"path","path":{"world":"W","realm":"R","parts":["T","A.B"]}}`.

For a nested application or a call in an arrow label, use `Element.Schema`
and `tables.Declarations[element.SchemaID-1]`. The declaration identifies
the target world and realm even for unresolved external calls. A top-level
call uses `Statement.SchemaID`.

`Declaration.Like` is a `*ModelReference`. A nil pointer omits `like` from JSON.
The reference stores decoded names and fills omitted world and realm from the
current scope. An explicit theme fixes the section path even without a loaded
model. For a bare name, all effective declarations across the input files must
share one location. `Parts` holds the theme followed by the section names.
It is empty if no declarations exist or their locations differ. The schema
name always stays in `Name`, even when `Parts` is empty.

## Opening another realm

```text
open Science.Sociology as Soc
[[Notes]]
    Soc::exchange(A, B)
define Local(X, Y) like Soc::Theory.exchange
```

Before the first theme, `open` binds an alias until the next world or realm
header or end of file. The realm name is the default alias. `Realm.Opens`
records the bindings. Parsed names and `Declaration.Like` expand aliases to their
target world and realm. Realm rows include `opens` in JSON when present.

`Parse` does not load libraries. Pass both files to
`BuildTables(notes, library)` or `scope.Resolve(call, notes, library)` to
resolve external overloads. With only the notes, the statement still belongs
to Notes and points to an unresolved schema in Science.Sociology.

## Declaration and Statement tables

Call `file.Tables()` after a successful parse to project the syntax tree into
the two logical tables in [Section 9](../SPEC.md#9-data-model).

```go
tables := file.Tables()
for _, statement := range tables.Statements {
    owner := tables.Declarations[statement.OwnerID-1]
    target := tables.Declarations[statement.SchemaID-1]
    fmt.Println(owner.Name, target.Name, statement.Elements)
}
```

`Parse` checks that at most one heading per theme or full section path carries
metadata, tags, or annotations. When combining files, use
`tables, err := mitema.BuildTables(first, second)`. It checks the same rule
across files and assigns IDs once for the collection. Errors identify both
headings by file number (starting at 1), line and column. For validation
without projection, call `mitema.ValidateHeadings(first, second)` before using
`scope.Entries` across files.

Filtering `Tables.Declarations` by `Kind` (`theme` or `section`) yields one row per theme and explicitly opened section
in first appearance order, including empty headings. Heading notes stay on the heading declaration.
Declaration rows, statement rows and elements expose tags and note text through
`Tags` and `Note`. Source positions remain on the syntax tree.

Rows of kind `world` and `realm` include unnamed and empty scopes. Worlds
are shared by name and realms by (world, realm) across files.
Nonempty notes are joined in input order with a blank line between occurrences.

Only declarations carry scope fields. The string fields `World`, `Realm` and
`Theme` use `mitema.TopLevel` (`"__top_level__"`) where a level does not apply.
Unnamed worlds and realms use the empty string. Use `mitema.ScopeName(name)`
to compare literal names with these three fields.

`Declaration.Section` is a `[]string` containing the full path. For example,
`[A.B]` produces `"section": ["A", "B"]`, while `["A.B"]` produces
`"section": ["A.B"]`. Outside a section the array is empty. Compare path
components directly, including a literal `__top_level__`. The lookup API
still takes a `mitema.Name` in `Scope.Section`. Access `Elements` on
`Declaration` or `Statement` directly.

Declaration IDs start at 1. Look up an ID with `tables.Declarations[id-1]`.
Built-ins come first. For `Kind == "builtin"`, `Declaration.Name` holds the operator
symbol, `Text` or `Chain`. The [language specification](../SPEC.md#92-declaration-table)
defines their meaning. `Declaration.Note` explains it to readers without adding
any rows to `Statements`. Explicit calls to `Text(...)` and `Chain(...)` use ordinary name resolution.
Each overload has a separate row and body. Within a world and realm,
only a later declaration with the same name, ordered parameter names
and patterns replaces the previous declaration. Unresolved calls share
a separate row per name in that namespace. `Scope.Entries` applies this rule
before filtering by theme and section. The original trees and saved source
retain the declarations as written.
User schemas always have `Kind == "schema"`. Both undeclared schemas and
zero-argument declarations have a non-nil empty `Elements` slice.
For `Kind == "schema"`, `Theme == mitema.TopLevel` identifies an undeclared
or unresolved target. Earlier calls also see declarations in later files.
A model path alone creates no row.

`Statement.OwnerID` identifies the owning theme, section or declaration.
`Statement.SchemaID` identifies the applied schema, including undefined targets.
Each prose paragraph in a `define` body contributes one `Text` statement
owned by that declaration. `Declaration.Note` is always an annotation.
A declaration with only a note has no body statements.

Selecting rows with `statement.OwnerID == owner.ID` includes mapping details
and chain links. To read each source statement once, first collect the IDs
referenced by mappings and chains. Then iterate in order, skipping those IDs
and following their references from the enclosing rows.

Both `Statement.SchemaID` and `Element.SchemaID` serialize as `schema_id`.
On elements, `uncertainty` is `"prediction"` for `?A` and `"uncertain"` for
`A?`. Unmarked elements omit this field. For nested relations,
`Element.Operators` retains the operators in order. Each `ElementOperator.Label` is
nil for an unlabelled operator, a string for a name, or an application
`*Element` for a call. JSON omits an absent label and places a string or
the full application object directly in `operators[i].label`. Nested chains
stay inside the relation element. Standalone arrow statements keep the
label in `Elements[2]` when present.

Mapping details follow their parent in
`Tables.Statements` in source order. The parent’s optional third element is
a list of ordered statement references. Read each `StatementID` from
`parent.Elements[2].Elements`. An empty block gives an empty list.
Without a block the mapping has just two elements. Each reference points
to either a `Text` paragraph or a `~>` row with two terms or two relations.

IDs are local to one projection. For `[A,B] -> ?? -> C`, the two link rows
are followed by a built-in `Chain` row. Its ordered `Elements` have type
`"statement"` and refer to the links by `StatementID`. Adjacent links share
the intermediate occurrence of `??`. Only the chain row carries the whole
chain's metadata, tags and notes. Each link references its own operator schema.
The first link keeps the list as one element. A chain such as `A | B | C`
forms one grouped row when every operator is `|` and there are no lists
or items marked for uncertainty or prediction. No `Chain` row is added in that case.

Statement metadata
and annotations apply to the enumeration once. Item notes stay on the items.
`Statement.Emphasis` holds only the explicit whole-statement level from
`Entry.Emphasis`. In `**A -> B**` the statement has level 2. In `A -> **[B,C]**`
only the list has level 2. All rows of an emphasized chain share its level.

The four negative arrows `x->`, `x=>`, `x-->` and `x==>` have their own
built-in schema IDs. Write whitespace before the arrow and keep the
lowercase `x` attached. In `A x-[R]-> B`, `Operator.Kind` is `x-->`
and `Operator.Label` is `R`. In `A x=[F()]=> B`, the kind is `x==>`.
Check each item's `Element.Uncertainty` independently of the operator.

Keep the original tree for source
details such as empty enumerations, which produce no rows. Treat shared
metadata and paths as read-only.

### JSON interchange

[Section 10](../SPEC.md#10-json-representation) defines the interchange
format with TypeScript types and JSON examples. Use `encoding/json` on the
whole `Tables` value from `file.Tables()` or `mitema.BuildTables`.

```go
data, err := json.MarshalIndent(tables, "", "  ")
if err != nil {
    return err
}
fmt.Println(string(data))
```

`Tables.MarshalJSON` uses keys such as `owner_id`, writes required empty
arrays as `[]`, and omits unused optional element fields. Marshaling an
individual row, element or syntax tree directly still uses Go's default encoding.

## Syntax tree

`Metadata.Value` is empty for entries such as `@prototype` that omit the value.
`Annotation.Text` is empty for both `#tag` and `#tag ##`. The syntax tree
distinguishes the latter with `Annotation.HasComment`.

In the table projection, `A + B - B` becomes `-(+(A, B), B)`.
Both operations are binary elements of type `"application"`.

In the syntax tree, `Atom.Absent` marks a component introduced by `-`. In `A + B - B`, `Item.Atoms`
retains all three components in order. Only the last has `Absent` set.
`Atom.Group` holds the inner item in `human + (horse - head)`, keeping the
absence of the head local to the horse.

Lists preserve order and duplicates. `A -> []` records zero associations.
`A ->` is a syntax error. Read a chain one link at a time.
In `[A, B] -> C -> D`, only the first link expands, so `C -> D` occurs once.
`Item.Uncertainty` distinguishes `NoUncertainty` (A), `Uncertain` (A?) and `Prediction` (?A). In `A -> B? -> C`, both
links share the marked item in `Relation.Terms[1]`.
The same holds for `A -> ?? -> B`. Both links share one unknown term.
Separate statements `A -> ??` and `?? -> B` retain independent occurrences.

`Parse` returns a syntax tree in source order, with positions on entries and
annotations. Relations retain their terms and operators, including lists,
chains, labels, negative arrows and uncertainty. Tags and comments are available on their
associated nodes and in `File.Annotations`, which includes unattached annotations.

Place metadata above a statement and tags and comments at its end or on
consecutive lines below it. Put all tags before the first `##`. A blank line ends attachment. A line with just `##`
keeps an empty comment (`Annotation.HasComment`).
Place tags and notes for a world or realm immediately below its header.
For a define or mapping block, place them on consecutive lines immediately
inside the opening brace. Neither brace accepts trailing annotations.
The AST preserves each line and its position. Tables join comment lines with
LF in `Note` (JSON `note`), using the empty string when absent.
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
joins the parts with dots, preserving explicit qualifiers such as `S.R::`.
Use `SynonymPath` to distinguish literal dots from path separators.
Both fields are empty for multiple
synonyms. A description preserves quotation marks. A parameter reference uses
`Entry.ParameterRef`. `Bind` compares synonym lists in order, component by component.
`Item.Uncertainty` applies to the whole item, including applications and
combinations. A direct argument such as `F(G()?)` preserves the application
in `Argument.Term` and sets `Argument.Uncertainty`.
`Annotation.Tags` stores tag names in source order, including duplicates.
For `#寓話 #教訓 ## 太陽との対照は #教訓 を参照`, the tags are `寓話` and `教訓`.
`Annotation.Text` contains only `太陽との対照は #教訓 を参照`. Use `##` for comments, including those without tags.
The marked node's `Emphasis` field stores the number of asterisks on each side.
It ranges from `NoEmphasis` (0) through `Emphasized` (1), `StronglyEmphasized`
(2), and `EmphasisLevel3` through `EmphasisLevel5` (3–5). The field belongs to the atom
for a name or application, the item for a whole combination or unknown,
the term for a whole list, and the argument for a simple name in a call.
Repeated theme and section headings remain in source order.

A parenthesized relation such as `(A -> B)` is a `Atom.RelationTerm`. Its
`relation_term` element contains a single `relation` element. The parser
keeps it inside the term without asserting it. In `X = (A -> B)`, the parser
stores the literal text `(A -> B)` in the definition’s `Description` field.
In `claim(A -> B)` the argument uses `Argument.Relation`. In `claim((A -> B))`
it uses `Argument.Term` with a `Atom.RelationTerm`. Neither adds an outer entry.
An inner list stays inside the parenthesized relation, and the parser preserves operand order.

A `define` entry represents a schema declaration. The schema can be concrete or abstract.
`Bind` matches actual arguments to formal parameters and returns the correspondence
for interpreting the body. Mitema specifies no return value for the application.

A `define` entry holds its signature in `Signature` and its ordered body in
`Children`. For `define F(X) like S.R::T.F`, `Entry.Like` retains the parsed
name and `Declaration.Like` serializes as
`{"world":"S","realm":"R","parts":["T"],"name":"F"}`. Both `like` and the braced body are optional.
A bare `define F(X)` declares the signature alone. A model path always ends
with a schema name. After `::`, both a theme and a schema are required.
The parser never appends the local name.
The parser does not load the model or inherit its parameters or body.
Use `declaration, err := scope.Resolve(callAtom, files...)` to select an
overload across the world and realm, then call `declaration.Bind(callAtom)`.
Matching requires equal arity. Prefer a matching pattern over a simple name
when it constrains a strict superset of argument positions. Ambiguous and
unmatched calls remain in the tables and return an error from `Resolve`.

Positional arguments precede keyword arguments. A keyword selects a simple
formal parameter by name. `Argument.Keyword` and `Element.Keyword` preserve
the keyword in source order (JSON `keyword`). In calls, change a definition
argument such as `F(X = [Y])` to `F((X = [Y]))` to keep passing a definition.
The original spelling now passes a list by keyword.

For a body line such as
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
if err := file.Add("[[T]]\n[S]\n    A = revised"); err != nil {
    return err
}
return file.Save("example.mitema")
```

`Entry.View` and `Statement.View` hold the unscoped name following `^`. An empty string means the view was omitted. JSON omits `view` in that case.

`Parse` and `Add` keep the last description for the same left term, viewpoint and full
scope, including its own annotations and metadata. Each schema body is
independent. The order of files passed to `BuildTables` or `Scope.Entries`
determines which description wins, without modifying the input files.

`Add` appends source in the current scope and reparses it. Failed edits
leave the file unchanged. Refresh any entry pointers after a successful edit.
`Save` writes the source retained by `Parse` and `Add`, omitting superseded
descriptions. Direct edits to exported tree fields are not serialized.
