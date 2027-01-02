# Go parser

This repository contains a Go parser for the Mitema syntax described in
[SPEC.md](../SPEC.md). It uses only the Go standard library.

```go
file, err := mitema.Parse("---- 寓話\n=== イソップ寓話\n[[北風と太陽]]\n[教訓]\n太陽 => 説得")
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
At a statement boundary, `[A]` alone in column one opens a section.
The next line `x->B` then starts a relation from `x` to `B` in that section.
For a one-item list on the left, keep the operator on the same line as the
end of the list. You can break after `[A] ->` or after `[A, B]`.

## Comments

Start headings, `open` and `define` in column one. At the start of a new
statement, exactly two ASCII spaces mark a comment. Expressions may use any
other indentation, including none. The same rules apply inside blocks and
to fragments passed to `Add`. Continuations take precedence.

Use comments to record prerequisite knowledge. Each paragraph appears as a
`Comment` in the JSON `statements` array, except directly inside `define`,
where it supplies the schema’s `note`.
Lines starting with `#` follow the tag and annotation rules at any indentation.

```text
[[Winter colors]]
  I noticed the red berries only after a long walk.

Rowan berries -> a touch of red in the weave
```

This example yields one relation. To attach a note, write `##` on the
relation or immediately below it. Comments take no annotations or metadata.
See [Section 2.4](../SPEC.md#24-comments-and-definitions).

```text
[[Living room]]
  First observed in the reading room.

define comfortable distance(A, B) {
  A and B can sense each other’s presence
  without feeling obliged to respond.
}
```

The two lines inside the braces form one paragraph in `Entry.Description`.
The table stores this definition in `Declaration.Note` (JSON `note`).
The reading-room comment belongs to the theme. This example produces one
`Comment` and no `Statement` rows. Without a comment directly inside `define`,
the schema’s `Note` is empty.

### Migrating existing files

Four-space expressions still work. If you indented comments by three spaces,
change the indent to two. Move annotations from paragraphs to the relevant
statement or heading. Put background information outside `define` to keep it
separate from the schema definition.

The built-in `Text` and the old text entries have been removed, along with
`Entry.Text`, `World.Entries` and `Realm.Entries`. Read schema definitions and
built-in meanings from `Declaration.Note`. The JSON `description` column has
been removed. Move `##` annotations formerly attached to `define` to a heading
or to a relevant body statement. Regenerate tables from source and resolve
IDs within each projection. The `text` element type for `=` and `||` remains.

### Migrating Go code that reads synonyms

The Go syntax tree now uses `SynonymPaths` for every synonym list. Replace
`entry.Synonym` with `len(entry.SynonymPaths) > 0`. When the list has exactly
one name, read `SynonymPaths[0]` on either `Entry` or `ArgumentDefinition`.
Both types have dropped `SynonymPath`. `ArgumentDefinition.Description` has
also been removed. The table and JSON representations are unchanged.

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
symbol or `Chain`. `Declaration.Note` holds the meaning defined in
[Section 9.2](../SPEC.md#92-declaration-table). These descriptions add no
statement rows. A call to `Chain(...)` follows ordinary name resolution.

`->` links a term to its meaning in context or to something it brings to mind.
`=>` links a motif to the concept it symbolizes. Each arrow keeps its own schema ID.
For `Sun => persuasion`, the parser emits one `=>` statement. It does not add
a separate `->` statement. The built-in parameter names for `->` and `x->`
are `連関元` (source) and `連関先` (target).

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
`Statement.Depth` and `Comment.Depth` count mapping blocks relative to that
owner. Direct children have depth 0, including expressions in a `define`
body. Opening a section or expanding a chain does not increase depth.

Comment paragraphs directly inside `define` are joined with `\n\n` in
`Declaration.Note`, preserving `\n` within paragraphs. Body expressions
use the declaration as their owner and keep their own notes.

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
to a `~>` row with two terms or two relations. Details and comments inside
the block share the parent’s `OwnerID` and have `Depth` one greater than the
parent. Comments never appear in the list of references.

IDs are local to one projection. For `[A,B] -> ?? -> C`, the two link rows
are followed by a built-in `Chain` row. Its ordered `Elements` have type
`"statement"` and refer to the links by `StatementID`. Adjacent links share
the intermediate occurrence of `??`. Only the chain row carries the whole
chain's metadata, tags and notes. Each link references its own operator schema.
The first link keeps the list as one element. A chain such as `A | B | C`
forms one grouped row when every operator is `|` and there are no lists.
In `A | B? | C` and `A | ?B | C`, the second element keeps its uncertainty
or prediction marker. Neither statement produces a `Chain` row.

Statement metadata
and annotations apply to the enumeration once. Item notes stay on the items.
`Statement.Emphasis` takes its level from `Entry.Emphasis` for a whole relation
and from `Atom.Emphasis` for a standalone call. Both `**A -> B**` and `**F(A)**`
produce a statement with level 2. In `A -> **[B,C]**` only the list has level 2.
All rows of an emphasized chain share its level.

The four negative arrows `x->`, `x=>`, `x-->` and `x==>` have their own
built-in schema IDs. Write whitespace before the arrow and keep the
lowercase `x` attached. In `A x-[R]-> B`, `Operator.Kind` is `x-->`
and `Operator.Label.Name.Parts[0]` is `R`. In `A x=[F()]=> B`, the kind is `x==>`.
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

JSON `statements` interleaves statements and comments in source order.
If the `Winter colors` theme has ID 24, the following object precedes its relation.

```json
{"type":"comment","owner_id":24,"depth":0,"text":"I noticed the red berries only after a long walk."}
```

Check for `type: "comment"` before reading statement fields. Comments have
no `id` or `schema_id`. Resolve `statement_id` by matching `id`, since a row’s
array index may change when you insert a comment. Both kinds of row always
include `depth`. A comment immediately before a mapping’s closing brace has
`depth: 1`. The next comment outside the block has `depth: 0`.

Go keeps `Tables.Statements` as `[]Statement`. Each `Tables.Comments` item
records its `OwnerID`, `Depth`, `Text` and `AfterStatements`, the count of preceding
statement rows. Marshaling merges the two slices and omits that count.
An initial comment belongs to the unnamed realm of the unnamed world.

`Tables.MarshalJSON` uses keys such as `owner_id`, writes required empty
arrays as `[]`, and omits unused optional element fields. Marshaling an
individual row, element or syntax tree directly still uses Go's default encoding.

## Syntax tree

`Metadata.Value` is empty for entries such as `@prototype` that omit the value.
`Annotation.Text` is a `*string`. Use `a.Text != nil` to check for a `##`
marker before reading `*a.Text`. This replaces the separate boolean flag.

| Source | Go syntax tree | Metadata annotation in the tables JSON |
| --- | --- | --- |
| `#tag` | `a.Text == nil` | `"text": ""` |
| `#tag ##` or `##` | `a.Text != nil` and `*a.Text == ""` | `"text": ""` |
| `#tag ## note` | `*a.Text == "note"` | `"text": "note"` |

When constructing an annotation in Go, leave `Text` nil for tags alone.
To supply a `##` note, set `Text` to the address of a string variable,
including an empty string for a bare `##`.

In the table projection, `A + B - B` becomes `-(+(A, B), B)`.
Both operations are binary elements of type `"application"`.

In the syntax tree, `Atom.Absent` marks a component introduced by `-`. In `A + B - B`, `Item.Atoms`
retains all three components in order. Only the last has `Absent` set.
`Atom.Group` holds the inner item in `human + (horse - head)`, keeping the
absence of the head local to the horse.

Lists preserve order and duplicates. `A -> []` records zero semantic associations.
`A ->` is a syntax error. Read a chain one link at a time.
In `[A, B] -> C -> D`, only the first link expands, so `C -> D` occurs once.
`Item.Uncertainty` distinguishes `NoUncertainty` (A), `Uncertain` (A?) and `Prediction` (?A). In `A -> B? -> C`, both
links share the marked item in `Relation.Terms[1]`.
The same holds for `A -> ?? -> B`. Both links share one unknown term.
Separate statements `A -> ??` and `?? -> B` retain independent occurrences.

`Parse` returns a syntax tree in source order, with positions on entries and
annotations. Worlds, realms, themes, sections and mapping entries store
paragraphs in `Comments` with their text and starting position.
Relations retain their terms and operators, including lists,
chains, labels, negative arrows and uncertainty. Tags and `##` annotations are available on their
associated nodes and in `File.Annotations`, which includes unattached annotations.

Use either `A -> [B, C, D]` or `A -> B, C, D`. Mixing the two forms, as in
`A -> *[B, C]*, D`, is a syntax error even inside a `||` cell. Quote the whole
cell to preserve the example as text. In `F(A -> [B, C], D)`, the comma after
`]` separates arguments, so the call remains valid.

Both inside and outside a mapping block, `A ~> B` stores the terms in
`Entry.Left` and `Entry.Right`. A mapping such as `A -> B ~> C -> D` stores
the two relations in `Entry.Relation` and `Entry.RightRelation`. Both forms
have `Kind` set to `"mapping"`. A standalone `A -> B` cannot serve as a detail.

Either cell of `||` can hold a complete definition or application.
In `cloak = [mantle] || cloak = a garment worn over other clothes`, each
`Cell.Definition` is an `*Entry`. Both elements have type `definition` and
schema `=`. The first pairs the name with a synonym list, the second with
a text description. In a `define` body the right side can also refer to a
parameter.

In `**F(X)** || G()`, each `Cell.Application` is an `*Atom`. The two
`application` elements use the same schema IDs and arguments as nested
calls. The emphasis stays on the first call, and the second has an empty
argument array. Quote a whole cell to preserve literal text, as in
`"F(X)" || "cloak = [mantle]"`.

In either cell, a complete mapping without a block sets
`Cell.Mapping` to an `*Entry` with the same fields as a standalone mapping.
The pair produces one statement. Its mapping element has `type: "mapping"`,
`schema: "~>"`, the built-in schema ID and two elements in source-to-target
order. In `A -> B ~> C -> D || example`, both elements are relations.
Quote the whole cell as in `"A ~> B" || example` to keep it as text.

When `Entry.Relation` is present, read its first term from
`Entry.Relation.Terms[0]`. `Entry.Left` stays empty in these cases.
Definitions with `=` and standalone calls also use `Entry.Left`.
For `**F(A)**`, read the call and its emphasis from
`Entry.Left.Items[0].Atoms[0]`. Only a whole relation can set `Entry.Emphasis`.

Place metadata above a statement and tags and notes at its end or on
consecutive lines below it. Put all tags before the first `##`. A blank line ends attachment.
A line with just `##` contributes an empty line to a multiline `note`.
Tag-only lines contribute no text.

In `bird := wing #classification`, the right term is `wing` and
`Statement.Tags` contains `classification`. A tag cannot fill a term position.
Quote a name that includes `#`, as in `bird := "#wing"`.

In `A || B -> C #example`, the right cell remains a relation and the tag
belongs to the whole statement. The same holds with `--morning #example`.
Tags cannot appear in the left cell. To keep a literal `#` in either cell,
quote the text, as in `"A #one" || "B #two"`.

Place tags and notes for a world or realm immediately below its header.
Start tags and notes for a mapping block immediately inside its opening brace.
For `define`, only tags may occupy this position. A bodyless `define` accepts
tags at the end of the declaration or immediately below it. A `##` annotation
on the declaration is a syntax error, even after tags. Body statements,
mapping details and metadata still accept `##`. Neither brace accepts trailing
annotations. Where allowed, consecutive `##` lines are joined with LF in `Note`.
`Realm.Name` holds the realm name or the empty string for the unnamed realm.
For `<>` (antonymy) and `|` (co-hyponymy), `Relation` preserves the operator
and the full sequence of terms.

For `Kind == "definition"`, the right-hand side uses one of three fields.

| Source | Field | Value |
|---|---|---|
| `coat = [cloak]` | `Entry.SynonymPaths` | A list containing one `Name` |
| `coat = cloak` | `Entry.Description` | The string `"cloak"` |
| `coat = X` inside `define F(X)` | `Entry.ParameterRef` | The parameter name `"X"` |

`Entry.Description` preserves quotation marks in descriptions and stays empty
for synonyms. Both `Entry.SynonymPaths` and `ArgumentDefinition.SynonymPaths`
preserve order and duplicates. Each `Name` retains its `World`, `Realm` and
`Parts`. In `[A.B]` the name has two parts. In `["A.B"]` it has one.
`Bind` compares synonym lists in order, component by component.

`SynonymAnnotations[i]` stores the annotations for the occurrence at
`SynonymPaths[i]`. They become tags and notes on that list element
in the tables, independently of annotations on the enclosing statement.

For `F(??)` and `F(X=??)`, `Argument.Term.Items[0].Unknown` is true.
The JSON element has `"type":"unknown"` and retains the keyword if present.
In `F("??")` the quoted argument is a name.

For simple names such as `F(A?)` and `F(?A)`, read `Argument.Name` and
`Argument.Uncertainty`. For `F(G()?)` or `F(?A + B)`, the marker belongs to
`Argument.Term.Items[0].Uncertainty` and `Argument.Uncertainty` stays
`NoUncertainty`. The same rule applies to arguments returned by `Bind`,
including terms extracted from a relation pattern such as `define H(X -> Y)`.

`Annotation.Tags` stores tag names in source order, including duplicates.
For `#寓話 #教訓 ## 太陽との対照は #教訓 を参照`, the tags are `寓話` and `教訓`.
The string pointed to by `Annotation.Text` is `太陽との対照は #教訓 を参照`.
Spaces and tabs immediately after `##` are stripped.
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

A `define` entry holds its signature in `Signature`, comments in `Description` and
ordered body expressions in `Children`. For `define F(X) like S.R::T.F`, `Entry.Like` retains the parsed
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

`Operator.Label` is an optional `*Atom`. Check the label before reading its arguments.

| Arrow | Syntax tree |
| --- | --- |
| `==>` or `=[]=>` | `op.Label == nil` |
| `=[変化]=>` | `op.Label.Name.Parts[0] == "変化"` and `op.Label.Arguments == nil` |
| `=[変化()]=>` | `op.Label.Arguments` is a non-nil empty slice |
| `=[変化(A)]=>` | `op.Label.Arguments` contains one argument |

For a call label, pass `*op.Label` to `Bind`. A bare label stays a literal
name even if it matches a parameter of the enclosing declaration.

From the repository root, run `go -C parser test ./...`.

## Scope of Application

In `West wind -> tailwind --eastbound ship`, `--eastbound ship` specifies
what the statement applies to. `Entry.ScopeOfApplication` and
`Statement.ScopeOfApplication` store the name `eastbound ship`. The JSON
field is `"scope_of_application": "eastbound ship"`. If omitted, the Go
value is `""` and the JSON field is absent.

`mitema.Scope` selects entries by world, realm, theme and section.
Statements under the same heading can have different scopes of application.
The marker `--` is distinct from the relationship arrow `-->`. Quote a name,
description or text cell containing a literal `--`.

When upgrading, change `Entry.View` and `Statement.View` to
`Entry.ScopeOfApplication` and `Statement.ScopeOfApplication`. In JSON,
rename `view` to `scope_of_application`. Existing `--name` syntax still
works. In older sources, replace the marker `^` with `--`. The parser
reads a caret as ordinary text.

## Updating descriptions and saving

```go
if err := file.Add("[[T]]\n[S]\nA = revised"); err != nil {
    return err
}
return file.Save("example.mitema")
```

Within each world, realm, theme and section path, `Parse` and `Add` keep
the last description for each combination of left term and scope of
application, including its annotations and metadata. Each schema body is
independent. The order of files passed to `BuildTables` or `Scope.Entries`
determines which description wins, without modifying the input files.

`Add` appends source in the current scope and reparses it. Failed edits
leave the file unchanged. Refresh any entry pointers after a successful edit.
`Save` writes the source retained by `Parse` and `Add`, omitting superseded
descriptions. Direct edits to exported tree fields are not serialized.
