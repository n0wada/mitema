# Mitema syntax specification

[日本語](SPEC.ja.md)

Mitema is a compact language for describing relationships between concepts. Readers can draw on the meanings of individual words and the connections between them to infer what a text conveys.

## 1. File structure

Start the body of a document with `[[name]]`. Write definitions and relations below it and use `[section]` to group related statements. Quote names that contain spaces, as in the example below.

```text
===
[[The North Wind and the Sun]]
cloak = the garment the traveler is wearing

[Contest]
North Wind -[blows at]-> traveler

[Moral]
Sun => persuasion
```

### 1.1 Document delimiters

A line starting with `===` after optional horizontal whitespace opens a new document. For an untitled document, write `===` alone. The delimiter line is optional for an untitled document at the start of a file.

To give the document a title, follow the delimiter with one or more spaces or tabs and the title, as in `=== The Social Construction of Reality`. The title is the rest of the physical line with leading and trailing horizontal whitespace removed. Internal whitespace, `#`, quotes, and operators are literal. Line continuation does not apply. The title is independent of `[[name]]`.

Each document must open its own top level with `[[name]]` before any statements. Before the first top level, a document may contain doc comments immediately after `===` (Section 7.1), blank lines, annotations, and metadata for the top level.

### 1.2 Top levels and sections

On a line of its own, `[[name]]` opens a top level and `[name]` opens a section within the current top level. Both require a name. `[[]]` and a line consisting of `[]` are invalid.

A section stays open until the next section, top level, or document begins. Reopening a section under the same top level appends to that section. Reopening `[[name]]` returns to the body of that top level, outside any section. When files are read together as a single sequence, top levels with the same name also accumulate entries.

`[Cave.Ascent]` opens the section `Ascent` under `Cave`. Quote each part of a path separately, as in `["Cave"."Ascent"]`. To use a path as a term, omit the brackets, as in `Cave.Ascent ~> Perception.Change`. Individual concept names are shared across sections, documents, and concatenated files.

## 2. Lexical rules and lines

### 2.1 Names

Identifiers name concepts, labels, and other elements. They can include Japanese characters. Write multiword names directly, as in `North Wind -[blows at]-> weary traveler`. Consecutive unquoted words on the same logical line form one name. Each run of spaces or tabs between words becomes a single space.

Use double quotes around the entire name to include syntax symbols or preserve whitespace. For example, `North  Wind` and `"North Wind"` denote the same name, while `"North  Wind"` preserves both spaces and denotes a different name. A quoted name must be nonempty and fit on one line. A pair of double quotes `""` inside a quoted name represents one literal `"`. For example, `"the ""shadow"" on the wall"` denotes the name `the "shadow" on the wall`.

Quote a name when it would otherwise start a `view` block, a negated statement, or a `define` declaration, as in `"view" = a way of seeing something`. In `North Wind not -> cold air`, the word `not` immediately before the relation operator negates the relation. In `do not enter -> warning sign`, the whole phrase `do not enter` is a name. Since `map` is an ordinary word, the middle term of `A -> B map C -> D` is `B map C`. Use `~>` to map relations.

Identifiers with the same value after decoding are identical. For example, `Sun` and `"Sun"` denote the same name. Quoting makes syntax symbols part of the name. `"fire+puppet"` is a single name, while `fire+puppet` is a combination. An unquoted name or description cannot start with a single quote. A single quote within a name or at the end, as in `prisoner'`, is part of the name.

### 2.2 Whitespace and line endings

Horizontal whitespace consists of spaces (U+0020) and tabs (U+0009). An ideographic space (U+3000) cannot serve as a separator. LF and CRLF each count as one line break. A lone CR is invalid. Empty files, blank lines, and a final line without a line break are valid.

Operators follow the longest-match rule. For example, `=>`, `==>`, and the opening `=[` of a labeled transformation take precedence over the definition operator `=`. Names such as `notebook`, `roadmap`, and `viewer` each form a single identifier. Within descriptions, quoted identifiers, and annotations, the rules for that context determine which keywords and syntax symbols count as text.

### 2.3 Line continuation

To continue a statement on the next line, end the line with a space (U+0020) followed by a backslash (`\`, U+005C).

```text
prisoner ==> freed prisoner \
    ==> prisoner who sees the Sun
```

The backslash must be followed immediately by LF or CRLF and then by a continuation line. Whitespace and annotations cannot follow the backslash on the same line. The parser keeps the preceding space and skips the backslash, the line break, and the indentation on the next line. The example is equivalent to `prisoner ==> freed prisoner ==> prisoner who sees the Sun`.

The same rule applies to unquoted descriptions. Line continuation is disabled inside quoted identifiers, quoted synonyms, annotations, and doc comments.

## 3. Terms

### 3.1 Lists, combinations, and privation

`+` expresses combination. `[house, garden]` lists the house and garden individually. `house + garden` combines them into a single term. In both forms, reordering the elements preserves the meaning, and the parser retains the source order. In a combination, the number of occurrences of each element matters. For example, `A + A + B` and `A + B` are distinct terms.

`-` expresses privation. The single term `clock - hands + sand` describes a clock with sand and no hands. The operators `+` and `-` have equal precedence. Each applies to the name, application, or nominalized relation immediately following it. The first component is always positive. Unary `-` is invalid.

Keep each sign with its component when reordering. For example, `clock - hands + sand` and `clock + sand - hands` mean the same thing. In `clock + hands - hands`, the presence and absence of hands are both recorded without cancellation. In `clock - hands => time standing still`, the clock without hands is a symbol. In `clock not -> hands`, `not` negates the relation.

`A-B->C` reads as `A - B -> C`. The parser recognizes `->`, `-->`, and `-[` before a single `-`. Quote names containing a hyphen, as in `"A-B"`.

Enclose a list in square brackets and separate its elements with commas. An empty list `[]` is valid in a term position. A list cannot itself be an element of another list.

### 3.2 Applications

`name(arguments)` forms a term by applying a name to its arguments. For example, `prisoner(Alex)` can express a role, `cold(North Wind)` a property, and `projection(fire, puppet, wall)` an arrangement of elements. The parser preserves the name and arguments. Context determines what the application means.

An application can stand alone as a statement, as in `prisoner(Alex)`, or serve as a term in a relation, as in `prisoner(Alex) -[sees]-> shadow`. Both forms work without a declaration. Use `A()` for a call with no arguments. An unnamed argument list such as `(A, B)` and a call written with square brackets such as `A[...]` are invalid.

Arguments can be names, lists, applications, combinations, relation expressions, or definition expressions with quoted synonyms. A `?` immediately after an argument name marks that argument as uncertain, as in `projection(fire, puppet?, wall)`. A direct argument can carry `?` on a single name, an application, a nominalized relation, or a combination.

Commas at the outermost level inside the parentheses separate arguments. To list several terms on the right of a relation within one argument, use brackets, as in `interpret(cave => [visible world, ignorance], shadow)`. The relation remains part of the call.

### 3.3 Emphasis

Enclose an expression in matching runs of asterisks (`*`). The number of asterisks on each side gives the level of emphasis, from one to five. Emphasis applies only to the enclosed occurrence. Other occurrences of the same name are independent.

```text
*fire* + puppet -> shadow
**fire + puppet** -> shadow
North Wind -> [**gale**, *strength*?]
cave : *****[rock wall, entrance]*****
```

The first line emphasizes only `fire`, the second emphasizes the entire combination, and the fourth emphasizes the entire list. In the third line, `?` follows the closing asterisk immediately. The opening and closing runs must have the same length. For example, `***fire***` has level 3 emphasis. To include an asterisk in a name, write `"fire*puppet"`. Asterisks in definition text, doc comments, and annotations are literal text.

### 3.4 Unknown terms

Use the constant `??` in a term position when the identity of the referent is unknown.

```text
prisoner -[freed by]-> puppet carrier?  # It is uncertain whether the puppet carrier freed the prisoner.
prisoner -[freed by]-> ??                 # Someone freed the prisoner. Their identity is unknown.
```

`??` leaves the status of the relation intact. Each occurrence represents an unknown term in its own right. If `??` stands for the person who freed the prisoner and another `??` stands for the person who led the prisoner outside, the two people may or may not be the same.

`??` can occur on either side of a relation or as a list item. It cannot be a direct argument of an application, a component joined by `+` or `-`, or a name in a position such as an arrow label. In unquoted term syntax, two consecutive question marks form a single token. `liberator??` and `???` are invalid. `"??"` is a two-character name. In descriptions and annotations, `??` is literal text.

### 3.5 Nominalization

Enclose a relation in parentheses to use it as a single term without asserting that the relation holds. The following statement records Taro’s denial. It leaves open whether Taro stole the jewel.

```text
Taro -[denies]-> (Taro -[steals]-> jewel)
```

A nominalized relation can appear on either side of a relation, in a list, as an argument, or within a combination. Nominalizations can nest. `F(A -> B)` passes a relation expression, while `F((A -> B))` passes a nominalized term. A bare `(A -> B)` cannot stand alone as a statement.

## 4. Definitions and relations

### 4.1 Synonymy, descriptions, and binding

Only a single double-quoted string covering the entire right-hand side of `=` gives a synonym for the term on the left. An opening `(` at the start of the right-hand side introduces a binding. Other text describes the term.

```text
cloak = "mantle"  # Synonym
cloak = "mantle" or a similar garment  # Description
cloak = a loose outer garment
shadow = the image a puppet casts on the wall
```

- Outside an initial quoted string, a description ends at the first line break, end of input, or `#`, whichever comes first. Leading and trailing horizontal whitespace is trimmed. Internal whitespace, commas, parentheses, operators, `not`, and `?` are part of the text.
- If the right-hand side begins with `"`, only horizontal whitespace and an optional trailing annotation may follow the closing quote for the string to count as a synonym. If more text follows, the description includes the entire right-hand side with its quotation marks. The initial quoted string can contain line breaks, whitespace, and `#`. Double a `"` inside it. A closing quote is required.

All forms require a nonempty right-hand side. `term = ""` is invalid. A definition with `=` cannot carry a relation status (Section 4.5).

Within a file, if several descriptions apply to the same term at the same top level, in the same section, and under the same view, the last description takes effect. Descriptions in different locations or views apply independently. The parser retains all descriptions in source order. All synonyms are retained independently of descriptions.

`name = (relation)` binds a single identifier to a nominalized relation. The closing parenthesis ends the binding and may be followed by an annotation. Parentheses can occur within a description. `X = (note)` is invalid because it lacks a relation.

```text
allegation = (Taro -[steals]-> jewel)
police -[investigate]-> allegation
allegation = (Jiro -[steals]-> jewel)
detective -[investigates]-> allegation
```

Rebinding the same name in the same file, top level, section, and view replaces its binding for subsequent references. The police investigate the allegation about Taro and the detective investigates the one about Jiro. Reopening the same location and view resumes its latest bindings. Each `define` body has its own scope. Descriptions and synonyms leave bindings intact. The parser preserves all bindings in source order.

### 4.2 Relation operators

Write a relation as `left_term operator right_term`. The table also includes `+` and `-` for building terms (Section 3.1) and `=` for definitions (Section 4.1). In `clock - hands + sand => eternity`, the entire combination `clock - hands + sand` forms the left side of `=>`.

| Operator | Meaning | Example |
|---|---|---|
| `=` | Give a synonym or description, or bind a name to a relation. | `cloak = "mantle"`, `shadow = the image a puppet casts on the wall` |
| `:` | Meronymy. The terms on the right are parts of the whole on the left. | `cave : [rock wall, entrance]` |
| `>` | Hyponymy. The general term is on the left and the more specific term on the right. | `clothing > cloak` |
| `:>` | Exemplification. Give the term on the right as an example of the term on the left. | `cloak :> the traveler’s cloak` |
| `<>` | Antonymy. The two terms have opposite meanings. | `light <> darkness` |
| `~` | Similarity. The two terms resemble each other. | `father ~ son` |
| `~>` | Mapping. Map the left side to the right side (Section 5.1). | `blue line on a map ~> river` |
| `\|` | List co-hyponyms without naming their common category. | `coercion \| persuasion` |
| `->` | Association. The term on the left brings the term on the right to mind. | `North Wind -> cold` |
| `=>` | Symbolic relation. The term on the left symbolizes the concept on the right. | `North Wind => coercion`, `Sun => Form of the Good` |
| `:=` | Predication. Assign an attribute or capability to the term on the left. | `prisoner := bound(chains)` |
| `-->`, `-[label]->` | Connect two terms in a relationship diagram. | `North Wind -[blows at]-> traveler` |
| `==>`, `=[label]=>` | The term on the left becomes the term on the right. | `cloaked traveler =[sunlight]=> traveler without a cloak` |
| `+` | Combination. Add a component to form a single term. | `house + garden` |
| `-` | Privation. Form a term that lacks the specified component. | `clock - hands` |

`means of influence > [coercion, persuasion]` lists two co-hyponyms under a common category. `coercion | persuasion` leaves the category implicit. If every link in a `|` chain is affirmed, the whole sequence forms one group in the same category. Use `<>` for an explicit opposition, as in `light <> darkness`. Spaces around `|` are optional. Quote a name containing `|`, as in `"A|B"`.

`clothing > cloak` classifies a cloak as a kind of clothing. `clothing :> cloak` gives a cloak as an example of clothing. An example can also be an individual item, as in `cloak :> the traveler’s cloak`. A list such as `clothing :> [cloak, shirt]` gives examples without claiming to cover every possibility.

`father ~ son` and `son ~ father` express the same similarity. A chain such as `A ~ B ~ C` relates adjacent pairs only. It leaves the similarity of A and C open. The mapping operator `~>` specifies a direction and is read as a single symbol even without spaces, as in `A~>B`. Quote a name containing `~`, as in `"A~B"`.

`dove -> peace` records that a dove brings peace to mind. `dove => peace` records that a dove symbolizes peace in a particular work or design. The `->` operator implies no time order.

Use `broken clock => attachment to the past` to interpret what a broken clock symbolizes or to find a motif that conveys attachment to the past. In both cases, write the motif on the left and the concept it symbolizes on the right.

`cave : [rock wall, entrance]` identifies the rock wall and the entrance as parts of the cave. The list leaves open whether the cave has other parts. In `cave : wall with shadows`, the words after the colon name a part of the cave.

`subject := attribute` says that the subject has the given attribute or capability in the stated context. The right-hand side can also be an application or a list. Each assignment to the same subject is retained separately. Section 5.2 covers assignments inside a `view`.

### 4.3 Enumerating relations

When both sides are lists, the relation covers every pairing of a left element with a right element. `[A, B] -> [C, D]` gives four pairs, A with C, A with D, B with C, and B with D. A relation involving a combination as a whole does not imply the same relation for each component.

Only the right-hand side allows the shorthand `A -> B, C` for `A -> [B, C]`. A bracketed list on the right can span multiple lines, with line breaks between elements. Separate elements with commas and close the list after the last element. Section 7.3 describes where annotations can appear.

```text
[fire, puppet] -> shadow  # Fire and the puppet each relate to the shadow.
fire + puppet -> shadow   # Fire and the puppet together produce the shadow.
shadow -> fire + puppet   # The right-hand side is one combination.
```

### 4.4 Arrow labels and chains

A diagram arrow can carry a name describing the relationship. A transformation arrow can carry a name identifying the event or process that brings about the change. The empty labels `-[]->` and `=[]=>` are equivalent to `-->` and `==>`, respectively. Pair `-[` with `]->` and `=[` with `]=>`. Spaces between an arrow and the terms on either side are optional.

A transformation label can also be an application, as in `prisoner =[unchain(prisoner)]=> freed prisoner`. Arguments follow Section 3.2. Write `unchain()` for a call with no arguments. Without parentheses, `unchain` is a name. A call in a label can match a `define` declaration (Section 6).

```text
prisoner =[release]=> freed prisoner =[adjusting to daylight]=> prisoner who sees the Sun
clothing > outerwear > cloak
```

A chain normally relates adjacent terms. The first line describes the prisoner gaining freedom and then becoming able to see the Sun. For chains of co-hyponyms linked by `|`, see Section 4.2.

All links in a chain must use the same kind of operator. All diagram arrows count as one kind, and all transformation arrows count as another. Each arrow can have its own label or omit it. Each link must have a single item on its right. A chain cannot include a right-hand enumeration.

### 4.5 Affirmed, negated, and uncertain relations

A relation is affirmed by default. To negate it, put the lowercase word `not` immediately before the operator as a separate word. To leave the relation uncertain, append `?` directly to the name, path, application, nominalized relation, or combination on the right. For `+` and `-`, the uncertainty applies to the relation with the entire combination. Within a list, mark individual items. Neither a whole list nor `??` can take `?`.

| Statement | Reading |
|---|---|
| `shadow -> imperfection` | The shadow is interpreted as an imperfect image. |
| `shadow not -> imperfection` | The interpretation of the shadow as an imperfect image is rejected. |
| `shadow -> imperfection?`, `shadow not -> imperfection?` | Whether to interpret the shadow as an imperfect image remains uncertain. |
| `shadow not -> [color, depth]` | The relations to color and depth are both negated. |
| `shadow not -> [color?, depth]` | The relation to color is uncertain and the relation to depth is negated. |
| `person := owner(key)?` | Whether the person owns the key is uncertain. |
| `shadow -> fire + puppet?` | The association with the combination of fire and puppet is uncertain. |

`not` applies to the next operator and, for an enumeration, to every item governed by that operator. An item marked `?` remains uncertain whether or not `not` is present. In `cloaked traveler =[strong wind]=> traveler clutching the cloak not =[strong wind]=> traveler without a cloak`, the first change is affirmed and the second is negated. To negate a standalone application, write `not freed(prisoner)`.

An unstated relation is undefined. The parser distinguishes this from explicit uncertainty marked by `?`. It retains each occurrence of a relation, even if the same view both affirms and negates it.

## 5. Mappings and views

### 5.1 Mapping terms and relations

The mapping operator `~>` stands between two terms or two relation expressions. The source is on the left and the target on the right.

```text
ascent from the cave ~> intellectual ascent of the soul {
  cave -> visible world
  outside the cave -> intelligible world
  Sun -> Form of the Good
}

prisoner -[takes for reality]-> shadow ~> person guided by the senses -[takes for reality]-> appearance
```

In a mapping between terms, each `->` inside the braces records a correspondence within the outer pair. The example maps the journey out of the cave to a change in understanding. The cave corresponds to the visible world, the world outside to the intelligible world, and the Sun to the Form of the Good. To omit the details, write `ascent from the cave ~> intellectual ascent of the soul` on one line.

A mapping between relations is a standalone statement with a single `~>` between the two expressions and no block. The last line draws a parallel between the prisoner taking a shadow for reality and a person guided by the senses taking an appearance for reality.

### 5.2 Statements within a view

`view name { ... }` groups statements from a named point of view. Open a view directly under a top level or within a section. Its body can contain definitions, bindings, relations, standalone applications, and `~>` statements.

```text
[[Allegory of the Cave]]
[Perception]
shadow -[cast by]-> puppet
outside the cave -> real things

view prisoner {
  shadow = reality itself
  shadow not -> imperfection
}
view newly freed prisoner {
  shadow -[cast by]-> puppet
  outside the cave -> real things?
}
```

Each view contains only the statements written inside it. This also applies to attributes and capabilities assigned with `:=` to the same subject in different views. The relation between the shadow and the puppet appears outside the views and is undefined in the prisoner's view. The newly freed prisoner is explicitly uncertain whether the things seen outside the cave are real. The closing `}` ends the view and returns to the enclosing top level or section.

## 6. Declaring applications

### 6.1 The signature and body of `define`

`define name(parameters) { ... }` describes the role of each argument when the name is applied. A declaration can appear directly under a top level or within a section. Its body accepts the same statements, annotations, and metadata as a view, as well as doc comments belonging to the declaration (Section 7.1).

```text
define release(restraints, person) {
  things removed = restraints
  person freed = person
}
bound prisoner =[release([ankle chains, neck chain], prisoner)]=> freed prisoner
```

In the call to `release` on the arrow, `restraints` receives the entire list `[ankle chains, neck chain]` and `person` receives `prisoner`. The two lines of the body describe a single act of release that brings about this change.

Parameter names are in scope within the body of their declaration. In a term, a parameter name refers to the value passed in the call. On the right of a definition, a parameter reference must occupy the entire unquoted right-hand side. For example, `things removed = restraints` refers to the first argument. `things removed = "restraints"` records `restraints` as a synonym for `things removed`.

A declaration with no parameters begins with a signature such as `define unchain() {`. The call `unchain()` can stand alone as a statement or serve as a term.

### 6.2 Matching arguments

Each parameter in a signature takes the form of a name, a relation expression, or a definition expression with a quoted synonym. Parameter names must be unique throughout the signature.

| Signature | How a call matches |
|---|---|
| `define interpret(X => Y, Z)` | In `interpret(cave => visible world, shadow)`, X receives `cave`, Y receives `visible world`, and Z receives `shadow`. A relation must match the order of the links, their operators, labels, and negation. If a label is an application, its arguments must also match. |
| `define takeAsReal(X = "reality itself")` | In `takeAsReal(shadow = "reality itself")`, the synonym matches by value and X receives the left-hand term `shadow`. |

## 7. Doc comments, annotations, and metadata

### 7.1 Doc comments

Write a single-line doc comment as `"""description"""`. To write a multiline comment, start with `"""` on a line of its own and close with the next `"""` on a line of its own. The text between the delimiters is preserved verbatim, including whitespace and line breaks.

| Placement | What the comment documents |
|---|---|
| Immediately after `===` | The document starting at that delimiter, which can be the entire file |
| Immediately after `[[name]]` | That top level |
| Immediately after `[name]` | That section |
| Inside the body of `define` | The enclosing declaration |

**To cite a source or explain a whole section, put a doc comment immediately below its heading.** Leave no blank lines or annotations between a document delimiter or heading and its doc comments. Consecutive doc comments attach to the same target.

```text
[[The Social Construction of Reality]]
[Three relationships]
"""See Parts II and III. All three operate simultaneously in society."""
# Activity here includes working with others.
People -[produce through activity]-> Society
People -[experience as an objective reality]-> Society
Society -[shapes through socialization]-> People
```

Here `"""..."""` documents the whole section. The `#` annotation attaches only to the first relation.

Inside `define`, doc comments can explain the parameters or the application. They can appear alongside relations and definitions or form the entire body.

```text
define release(restraints, person) {
"""
  restraints are the objects holding the person captive.
  person is the individual who goes free.
"""
}
```

The words `restraints` and `person` in the comment remain literal text when `release` is called.

### 7.2 Annotation text and tags

In a statement, the first `#` outside quoted identifiers and initial quoted strings in definitions starts an annotation that extends to the end of the line. The text following the first `#` is preserved. For example, `## Note` has the annotation text `# Note`.

To extract tags, split the entire annotation, including the opening `#`, on spaces and tabs. If a word starts with exactly one `#` followed by at least one character, the rest of that word is the tag name.

```text
North Wind => coercion  #fable See #moral for the contrast with the Sun.
fire + puppet -> shadow  # Record the fire#shadow connection.
```

The tags on the first line are `fable` and `moral`. Writing `#moralOfTheStory` makes the entire string `moralOfTheStory` the tag name. A lone `#`, `fire#shadow`, and the `##` in `## Note` yield no tags. Tags belong to the same target as their annotation and retain their source order, including duplicates. Extracting tags leaves the annotation text intact. Tag extraction does not apply to doc comments.

### 7.3 Annotation placement

**A standalone `#` annotation attaches to the target immediately below it.** To annotate the heading itself, write `[name] # note` on one line. To describe the whole section, use a doc comment (Section 7.1).

An end-of-line annotation attaches to the target on that line. An annotation on a line of its own attaches to the target immediately below it. Consecutive annotation lines attach to that target as a group. If a blank line or the end of the document leaves an annotation unattached, its text and position are still preserved. An annotation immediately above a metadata line attaches to the metadata.

```text
North Wind -> [
  gale,   # The wind blowing at the traveler
  # It is uncertain whether the traveler felt cold.
  cold?
] # Applies to the entire enumeration.
```

In a right-hand list, an annotation can go immediately above an item, after the item, or after its separating comma. An end-of-line annotation cannot immediately follow the opening `[` of a right-hand list or the opening `{` of a `view`, `~>`, or `define` block. A standalone annotation line cannot appear immediately before a closing `]` or `}` or immediately before a separating comma in a right-hand list. An annotation at the end of a line where a closing delimiter completes a statement attaches to the whole statement.

### 7.4 Metadata

Place `@name` or `@name(value)` immediately above its target, one entry per line. The name must immediately follow `@`. If a value is present, `(` must immediately follow the name. The name and value each consist of one identifier. Omit the parentheses when there is no value. Empty parentheses as in `@name()` are invalid.

Multiple metadata lines must be consecutive and retain their source order. Blank lines and standalone annotations cannot interrupt the sequence or separate it from its target. Metadata without a target is invalid. A bare name cannot stand alone as a statement, even when preceded by metadata.

```text
[[Typical examples]]
@prototype
bird :> sparrow
```

Here `@prototype` marks the right side as a typical example of the left side. The metadata attaches to the entire exemplification statement.

```text
[[The North Wind and the Sun]]
@id(contest)
[Contest]
@focus(goal)
@source(aesop)
winning condition = get the traveler to take off his cloak
@id(north_wind)
view North Wind {
  @source(aesop)
  North Wind -[blows at]-> traveler
}
```

`@id(contest)` belongs to the section. `@focus(goal)` and the first `@source(aesop)` belong to the definition of the winning condition. `@id(north_wind)` belongs to the view block, and the inner `@source(aesop)` belongs to the relation inside it. Placement and braces determine ownership. Child entries do not inherit metadata.

Metadata can attach to top levels, sections, views, `define` declarations, definitions, bindings, relations, standalone applications, `~>` statements, and individual correspondences within a `~>` block. Users determine the meaning of each metadata name and whether its values must be unique.

## 8. EBNF

Each rule has the form `name ::= definition ;`. Quoted strings represent literal input.

| Notation | Meaning |
|---|---|
| `A B` | A followed by B |
| `A \| B` | A or B |
| `[ A ]` | Optional A |
| `{ A }` | Zero or more occurrences of A |
| `( A )` | Grouping |

Sections 2.2 and 2.3 govern horizontal whitespace and line continuation. The grammar operates on logical lines. `NL` marks the end of each logical line, including the final line when the input ends without a line break.

| Token | Meaning |
|---|---|
| `IDENT` | An unquoted name of one or more words (Section 2.1), excluding the path separator `.` |
| `QUOTED_IDENT` | A nonempty, single-line name in double quotes (Section 2.1) |
| `STRING` | A nonempty synonym in double quotes, possibly spanning lines (Section 4.1) |
| `DEFINITION_TEXT` | A nonempty description after `=`, including an initial quoted string if followed by further text. It cannot start with `(`. Process line continuations and stop before an annotation or the end of the line. |
| `ANNOTATION` | An annotation from `#` up to the end of the line, excluding the line break |
| `DELIMITER` | The content of a line with `===` and an optional document title (Section 1.1) |
| `DOC_COMMENT` | A single-line or multiline doc comment (Section 7.1). The following `NL` accounts for the end of the closing line. |
| `NL` | The end of a logical line. Line breaks within a `STRING` or multiline `DOC_COMMENT` are part of that token. |
| `EOF` | End of input |

### 8.1 Documents and blocks

```ebnf
file       ::= body { DELIMITER NL { doc_line } body } EOF ;
body       ::= { spacer } { top_level } ;
top_level  ::= { metadata_line } "[[" name "]]" [ ANNOTATION ] NL { doc_line }
               { body_line } { section } ;
section    ::= { metadata_line } "[" path "]" [ ANNOTATION ] NL { doc_line }
               { body_line } ;
body_line  ::= spacer | { metadata_line } ( view_block | define_block | entry ) [ ANNOTATION ] NL ;

view_block   ::= "view" name "{" NL { blank | [ notes ] entry_line } "}" ;
define_block ::= "define" name "(" [ parameter { "," parameter } ] ")" "{" NL
                 { blank | [ notes ] ( entry_line | doc_line ) } "}" ;
parameter    ::= marked_name [ "=" STRING | edge marked_name { edge marked_name } ] ;
entry_line   ::= { metadata_line } entry [ ANNOTATION ] NL ;
doc_line     ::= DOC_COMMENT NL ;

spacer        ::= [ ANNOTATION ] NL ;
notes         ::= ANNOTATION NL { ANNOTATION NL } ;
blank         ::= [ notes ] NL ;
metadata_line ::= "@" name [ "(" name ")" ] [ ANNOTATION ] NL ;
```

A document's `body` may be empty. Consecutive `doc_line` entries immediately following a document delimiter or either kind of heading attach to the corresponding document, top level, or section. In a `define_block`, each `doc_line` attaches to the declaration. `notes` attach to the target immediately below them. In `blank`, the empty line separates the notes from the next target. See Section 7.4 for whitespace rules in metadata.

### 8.2 Statements and relation expressions

```ebnf
entry      ::= definition | binding | relation | mapping | [ "not" ] call_statement ;
definition ::= term "=" ( STRING | DEFINITION_TEXT ) ;
binding    ::= name "=" nominal ;
mapping    ::= term "~>" term [ map_block ] | relation "~>" relation ;
map_block  ::= "{" NL { blank | [ notes ] map_line } "}" ;
map_line   ::= { metadata_line } term "->" term [ ANNOTATION ] NL ;

relation   ::= single_edge { "," right_item } | chain ;
single_edge ::= term edge right_term ;
chain      ::= term edge right_item edge right_item { edge right_item } ;
edge       ::= [ "not" ] operator ;
operator   ::= ":" | ">" | ":>" | "~" | "<>" | "|" | "=>" | "->" | ":=" | diagram_arrow | transformation_arrow ;
diagram_arrow        ::= "-->" | "-[" [ name ] "]->" ;
transformation_arrow ::= "==>" | "=[" [ name | application ] "]=>" ;

call_statement ::= application | emphasis application emphasis ;
application    ::= name "(" [ argument { "," argument } ] ")" ;
argument       ::= value | marked_list | uncertain_argument
                 | term "=" STRING | single_edge | chain ;
```

In the statement `A -> B, C`, the comma enumerates the terms on the right. In `F(A -> B, C)`, the comma separates two arguments, `A -> B` and `C`. Write `F(A -> [B, C])` to pass the entire relation as a single argument.

Every link in a chain or in a relation used as a parameter pattern must use the same kind of operator. All `diagram_arrow` forms count as one kind, and all `transformation_arrow` forms count as another. Labels and `not` can vary by link. Parameter names must be unique within each `define` signature.

### 8.3 Terms and lists

```ebnf
name        ::= IDENT | QUOTED_IDENT ;
path        ::= name { "." name } ;
atom        ::= path | application | nominal ;
nominal     ::= "(" relation ")" ;
emphasis    ::= "*" | "**" | "***" | "****" | "*****" ;
factor      ::= atom | emphasis atom emphasis ;
join        ::= "+" | "-" ;
plain_sum   ::= atom join atom { join atom } ;
value       ::= factor { join factor } | emphasis plain_sum emphasis ;
unknown     ::= "??" | emphasis "??" emphasis ;

marked_name    ::= name | emphasis name emphasis ;
uncertain_argument ::= ( marked_name | application | emphasis application emphasis
                         | nominal | emphasis nominal emphasis
                         | factor join factor { join factor } | emphasis plain_sum emphasis ) "?" ;

term        ::= item | marked_list ;
item        ::= value | unknown ;
marked_list ::= list | emphasis list emphasis ;
list        ::= "[" [ item { "," item } ] "]" ;

right_term  ::= right_item | marked_right_list ;
right_item  ::= value [ "?" ] | unknown ;
marked_right_list ::= right_list | emphasis right_list emphasis ;
right_list  ::= "[" ( [ list_space ] | list_item { "," [ ANNOTATION ] list_item } ) "]" ;
list_space  ::= NL { blank } ;
list_item   ::= [ list_space [ notes ] ] right_item [ ANNOTATION ] [ list_space ] ;
```

The opening and closing `emphasis` markers must contain the same number of asterisks. Each run of asterisks forms one token. Runs of six or more are invalid.

`value` covers names, applications, nominalized relations, and combinations of these joined by `+` or `-`. A `?` must immediately follow the item. A path on its own cannot take `?` when passed directly as an argument.

Lists on the right of a relation follow `right_list`. Section 7.3 governs line breaks and annotations within the list.
