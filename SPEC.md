# Mitema syntax specification

[日本語](SPEC.ja.md)

Mitema is a language for expressing relationships between concepts in compact notation. Its central aim is to make it possible to derive knowledge from the meanings of words and the relationships between them.

## 1. File structure

Organize statements by **World → Realm → Theme → Section**. A world groups realms. A realm is a namespace for themes. Write definitions and relations directly under a theme or group related statements in sections.

World and realm declarations are both optional. Prose may follow either declaration directly. Declare a theme (`[[name]]`) before writing expressions, declaring schemas or opening a section.

```text
---- Fables
  Look for the action that changes the course of the story.
=== Aesop’s Fables
  Strength alone does not always win the contest.
[[The North Wind and the Sun]]
    cloak = the garment the traveler is wearing

[Contest]
    North Wind -[blows at]-> traveler

[Moral]
    Sun => persuasion
```

### 1.1 World and realm declarations

At the start of a line, `----` opens a world and `===` opens a realm in the current world. Both may be reopened. Every file begins in the unnamed realm of the unnamed world. An existing file starting with `=== Aesop’s Fables` therefore selects that realm in the unnamed world.

A bare `----` opens the unnamed world. A bare `===` opens the unnamed realm of the current world. Both declarations close the active theme and section. After opening a world, explicitly declare a realm before any `open` or theme declaration, even if the realm is unnamed.

Write both markers at the start of the line. Separate an optional name from its marker with one or more spaces or tabs. Trim leading and trailing horizontal whitespace from the rest of the line. Internal whitespace, `#`, quotes, and operators are literal. Line continuation does not apply.

A world may contain prose (Section 2.4) and realm declarations. A realm may contain prose, `open` declarations and theme declarations. In the example above, the first paragraph belongs to Fables and the second to Aesop’s Fables. Prose requires an explicit heading. Use `----` or `===` even for prose in an unnamed world or realm.

Group tags and annotations for a world or realm immediately after its declaration (Section 7.1). Blank lines are allowed. Metadata may immediately precede the first theme declaration, including in the implicit realm at the start of a file. Standalone tags and annotations cannot precede the first theme.

### 1.2 Themes and sections

On a line of its own, `[[name]]` opens a theme and `[name]` opens a section within the current theme. Both require a name. `[[]]` and a line consisting of `[]` are invalid.

`[Cave.Ascent]` opens the section `Ascent` under `Cave`. Quote each part of a path separately, as in `["Cave"."Ascent"]`. To use a path as a term, omit the brackets, as in `Cave.Ascent ~> Perception.Change`.

A section stays open until the next section, theme, realm, or world begins. Reopening `[[name]]` in the same world and realm returns to the body of that theme, outside any section. Reopening a section under the same theme appends to that section.

Across files, merge same-named themes only when both world and realm names match. Unnamed levels match other unnamed levels at the same position.

For the rules on attaching information to a reopened heading, see Section 7.5.

### 1.3 Concept identity and reference paths

**The same name denotes the same concept.** Readers can consider different aspects of that concept together across worlds, realms, themes, sections, and files. Section 2.1 defines when names are identical.

Scope belongs to entries. Mitema does not track membership for individual identifiers. Qualifying a name with its location preserves the identity of the concept.

In a reference path, `::` separates the realm from the theme. A path without `::` starts with the theme in the current world and realm. A single name such as `traveler` still denotes a concept.

Write either a realm or `world.realm` before `::` and a theme immediately after it. Quote literal double colons in names, as in `"A::B"`. Section headings such as `[A.B]` remain relative to the current theme and cannot specify a namespace. Use an alias for external applications (Section 1.4).

| Path | World | Realm | Theme |
|---|---|---|---|
| `Fables.Aesop::Wind and Sun.Contest.traveler` | Fables | Aesop | Wind and Sun |
| `Aesop::Wind and Sun.Contest.traveler` | current world | Aesop | Wind and Sun |
| `Wind and Sun.Contest.traveler` | current world | current realm | Wind and Sun |

#### Unnamed namespaces and unresolved references

Only references from within the same world can target entries in an unnamed world. Only references from within the same unnamed realm of the same world can target entries in that realm. These rules apply across files. Omitting a world or realm name selects the current world or realm.

For example, from another realm in the unnamed world, `Aesop::Wind and Sun.traveler` refers to a term in the realm `Aesop` of that unnamed world. From a different world, the same path refers to `Aesop` in that world.

Preserve syntactically valid references even if they remain unresolved after reading all input files. An unresolved reference is not a read error. An external checker may report an error for any reference it cannot resolve within a specified set of files.

These rules also apply to model references in `like` clauses (Section 6.1).

#### References across files

Within the same world and realm, write `A.B.C` to refer to a term `C` in section `[B]` under theme `[[A]]`, even across files. For example, suppose `fable.mitema` contains this relation.

```text
[[The North Wind and the Sun]]
[Contest]
    North Wind -[blows at]-> traveler
```

In `notes.mitema`, refer to the left-hand name as `The North Wind and the Sun.Contest.North Wind` and the right-hand name as `The North Wind and the Sun.Contest.traveler`.

```text
[[Interpretation]]
    The North Wind and the Sun.Contest.North Wind => coercion
```

### 1.4 Opening a realm for reference

Write `open world.realm as alias` to reference another realm. Omitting `as alias` uses the realm name as the alias. Write each declaration on its own line at the start of the file or after a realm header, before the first theme.

```text
---- My research
=== Organizations
open Social sciences.Sociology as Soc
open Humanities.Anthropology

[[Workplace relations]]
    Soc::exchange(manager, employee, trust, loyalty)
    Anthropology::giving(manager, employee, extra leave)
define informal exchange(A, B, X, Y) like Soc::Exchange theory.exchange
```

`Soc::exchange(...)` directly applies a schema in the Sociology realm of Social sciences. The statement belongs to Organizations in My research. The local declaration of `informal exchange` uses the external schema as its model.

- An alias lasts until the next `===`, `----` or end of file. Duplicate aliases within that scope are errors. Reopening a realm requires redeclaring any aliases needed there. Quote a realm name containing the separate word `as`.
- In paths and `like`, an alias before `::` takes precedence over a realm of the same name in the current world. Explicit `world.realm::` prefixes bypass aliases.
- External calls use `alias::schema(...)` and require a declared alias, including in nested calls and transformation labels. Match only against declarations in the target realm (Section 6.2). Unqualified calls still match only within the current realm.
- `open` neither loads files automatically nor copies definitions or relations into the current realm. Preserve references and calls even when the target is absent from the inputs.

## 2. Lexical rules and lines

### 2.1 Names

Identifiers name concepts, labels, and other elements. They can include Japanese characters. Write multiword names directly, as in `North Wind -[blows at]-> weary traveler`. Consecutive unquoted words on the same logical line form one name. Each run of spaces or tabs between words becomes a single space.

Use double quotes around the entire name to include syntax symbols or preserve whitespace. For example, `North  Wind` and `"North Wind"` denote the same name, while `"North  Wind"` preserves both spaces and denotes a different name. A quoted name must be nonempty and fit on one line. A pair of double quotes `""` inside a quoted name represents one literal `"`. For example, `"the ""shadow"" on the wall"` denotes the name `the "shadow" on the wall`.

Identifiers with the same value after decoding are identical. For example, `Sun` and `"Sun"` denote the same name. Quoting makes syntax symbols part of the name. `"fire+puppet"` is a single name, while `fire+puppet` is a combination. An unquoted name or description cannot start with a single quote. A single quote within a name or at the end, as in `prisoner'`, is part of the name.

#### Keywords in names

Names that might be mistaken for schema declarations can be written by enclosing them in double quotes (e.g., '"define" = provides a definition').

#### Viewpoints

A statement can end with one `^name` before tags or notes, as in `Removing the cloak => Victory ^Sun`. Spaces around `^` are optional. The name is unscoped and requires no declaration. Omission leaves the viewpoint unspecified. Quote names or descriptions containing a literal `^`. Chain rows and all their edges share the view. Put a mapping block’s view after its closing `}`. Detail rows have independent views.

### 2.2 Whitespace and line endings

Horizontal whitespace consists of spaces (U+0020) and tabs (U+0009). An ideographic space (U+3000) cannot serve as a separator. LF and CRLF each count as one line break. A lone CR is invalid. Empty files, blank lines, and a final line without a line break are valid.

Operators follow the longest-match rule. For example, `=>`, `==>`, and the opening `=[` of a labeled transformation take precedence over the definition operator `=`. Names such as `notebook`, `roadmap`, and `viewer` each form a single identifier. Within descriptions, quoted identifiers, and annotations, the rules for that context determine which keywords and syntax symbols count as text.

### 2.3 Line continuation

A single line break may precede or follow a relation operator, `~>`, `+`, or `-`. Put the operator at the start of the next line or at the end of the previous one. Indentation of continuation lines is optional. A trailing backslash does not continue a line.

```text
    North Wind
        -> cold
        => loneliness

    human +
        (horse - head) => centaur

    Taro -[denies]-> (
        Taro -[steals]-> jewel
    )
```

Inside calls, schema signatures, parenthesized relations and combinations, and lists, line breaks may follow the opening delimiter, surround a separating comma, or precede the closing delimiter. A line break cannot replace a comma. If an operator starts the line immediately after `[A]`, the parser reads `[A]` as a one-item list on the left.

```text
    giving(
        Taro,
        Hanako,
        apple
    )
```

A blank line or a statement annotation ends a chain. Section 7.3 covers list item annotations. Keep each name and operator intact and each `?` adjacent to its term. Write an unquoted description on the same line as the definition operator `=`. For a multiline description, start with a double quote (Section 4.2).

### 2.4 Prose (Text)

Start headings and declarations in column one. Indent prose by two ASCII spaces and expressions by four, including inside `define` and mapping blocks. A single blank line between prose and expressions improves readability and is optional. Each paragraph is one statement applying the built-in `Text` schema.

```text
[[Winter living room]]
[Winter colors]

  I had walked a long way before I noticed the red berries in the woods.
  Let the red in the room catch my eye only when I unfold the blanket.
    ## Impression from the chair by the window.

    Rowan berries -> a small touch of red in the weave
```

The two lines of prose form one statement, followed by a relation. The `##` line supplies the paragraph's `note`. A section can contain prose alone or expressions alone. Adjacent statements do not implicitly reference one another.

| Indentation | Start of a statement |
|---|---|
| 0 spaces | World, realm, theme and section headings, `open` and `define` declarations |
| 2 spaces | Prose, including directly under a world or realm |
| 4 spaces | Relations, definitions, standalone applications, juxtaposition, mappings and their details. Expressions require a theme |

```text
[[Winter living room]]
define reflect light(window, wall, seat) {
  Before moving the chair, look for the wall that catches the light.

    window -[sends daylight to]-> wall
    wall -[reflects light toward]-> seat
}

    Winter woods ~> living room {

  Keep a little yellow in the wall color even when the snow turns blue at dusk.

    white snow -> warm white walls
    }
```

- Count consecutive ASCII spaces at the beginning of a new statement. Tabs and ideographic spaces do not count. Section depth and brace nesting do not change the prefixes. Apply Section 2.3 first for continuations and delimited expressions.
- With two or three spaces, strip the first two and keep any remaining space and trailing whitespace in the prose. Join consecutive prose lines with `\n`. A blank line (including spaces or tabs alone) or a non-prose line ends the paragraph. Arrows, `||`, `##`, quotes and parameter names in prose are literal.
- Four or more spaces introduce an expression. This allows alignment of juxtaposition rows with empty left cells. An expression starting in column one or a malformed expression indented by four spaces is a syntax error.
- Lines starting with `#` after indentation are tags or annotations at any depth. Place paragraph annotations immediately below the paragraph (Section 7.3). Align metadata with its target for readability. Metadata cannot precede prose. Align closing braces with their opening lines.
- To migrate older files, leave headings and `define` in column one. Indent expressions formerly starting in column one or after two spaces in blocks by four spaces. Move prose formerly indented by four or more spaces in blocks to two spaces. Using `·` for one ASCII space, `··A -> B` is prose at every depth and `····A -> B` is in expression position.

## 3. Terms

### 3.1 Lists, combinations, and privation

| Form | Meaning | Order and repetition |
|---|---|---|
| `[house, garden]` | Two individual items | Both order and repetitions matter. |
| `house + garden` | One combined term | Order does not affect meaning. Repetitions matter. |

The parser retains source order in both forms. `ball -> [red, black, black, red, red]` records five items in that order. `A + A + B` and `A + B` are distinct terms.

Enclose a list in square brackets and separate its elements with commas. An empty list `[]` is valid in a term position. A list cannot itself be an element of another list.

#### Signed components and grouping

`-` expresses privation. The single term `clock - hands + sand` describes a clock with sand and no hands. The operators `+` and `-` have equal precedence. Each applies to the name, application, parenthesized relation, or parenthesized combination immediately following it. The first component is always positive. Unary `-` is invalid.

Keep each sign with its component when reordering. For example, `clock - hands + sand` and `clock + sand - hands` mean the same thing. In `clock + hands - hands`, the presence and absence of hands are both recorded without cancellation. In `clock - hands => time standing still`, the clock without hands is a symbol. In `clock x-> hands`, `x->` negates the relation.

Enclose a combination in parentheses to use it as one component. In `human + (horse - head)`, the horse lacks a head. Groups can nest. The parser preserves the grouping and each sign. In `clock - hands : hands`, it keeps `clock - hands` on the left and `hands` on the right. Whether they contradict each other is a matter of interpretation.

`A-B->C` reads as `A - B -> C`. The parser recognizes `->`, `-->`, and `-[` before a single `-`. Quote names containing a hyphen, as in `"A-B"`.

### 3.2 Schemas and applications

In Mitema, a **schema** represents meaning through elements and their relationships.

An **application** supplies arguments to a name. The more specific structure that results from applying a schema is itself a schema. Expressions written with operators also represent schemas.

```text
    giving(Taro, Hanako, apple)
    giving(Taro, Hanako, apple) => affection
    witness(Jiro, giving(Taro, Hanako, apple))
```

Mitema specifies no return value for an application. The entire application serves as one term. In the second line, the act of giving symbolizes affection. In the third, that act is what Jiro witnesses.

A schema declaration using `define` can make the arguments and their relationships explicit (Section 6). Without a declaration, readers use the name, arguments, and context to interpret the application.

#### Application syntax

An application can stand alone as a statement, as in `prisoner(Alex)`, or serve as a term in a relation, as in `prisoner(Alex) -[sees]-> shadow`. Use `A()` for a call with no arguments.

In the syntax, a **formal parameter** in a declaration specifies how to receive an **actual argument** written in an application. The parser preserves the application name and the arguments in source order.

Arguments can be names, lists, applications, combinations, relation expressions, or definition expressions with synonym lists. A `?` immediately after an argument name marks that argument as uncertain, as in `projection(fire, puppet?, wall)`. A direct argument can carry `?` on a single name, an application, a parenthesized relation, or a combination. The same argument forms accept a prefix `?` for prediction, as in `move(?position)`.

Keyword arguments may follow positional arguments, as in `giving(Taro, object=apple, recipient=Hanako)`. All arguments may use keywords. A positional argument cannot follow a keyword argument. A direct `name = value` in a call is a keyword argument. `F(X = [Y])` passes a list by keyword and `F((X = [Y]))` passes a definition expression. A formal pattern still uses `define F(X = [Y])`. The arrow in `F(A =[change]=> B)` remains a relation operator.

Commas at the outermost level inside the parentheses separate arguments. To list several terms on the right of a relation within one argument, use brackets, as in `interpret(cave => [visible world, ignorance], shadow)`. The relation remains part of the call.

### 3.3 Emphasis

Enclose an expression in matching runs of asterisks (`*`). The number of asterisks on each side gives the level of emphasis, from one to five. Emphasis applies only to the enclosed occurrence. Other occurrences of the same name are independent.

```text
    *fire* + puppet -> shadow
    **fire + puppet** -> shadow
    North Wind -> [**gale**, *strength*?]
    cave : *****[rock wall, entrance]*****
```

The first line emphasizes only `fire`, the second emphasizes the entire combination, and the fourth emphasizes the entire list. In the third line, `?` follows the closing asterisk immediately. The opening and closing runs must have the same length. For example, `***fire***` has level 3 emphasis. To include an asterisk in a name, write `"fire*puppet"`. Asterisks in definition text, and annotations are literal text.

To emphasize an entire relation statement, enclose both sides and the operator. Put any trailing tags or comments after the closing asterisks.

```text
    **North Wind -> cold**
    **North Wind** -> cold
    **North Wind -> cold => loneliness**
    ** North Wind -> *****[cold, gale]***** **
```

The first line emphasizes the whole statement, the second only the left term, and the third the whole chain. The fourth gives the statement level 2 and the right-hand list level 5. Separate adjacent runs of asterisks with whitespace so the parser reads them as distinct markers.

### 3.4 Unknown terms

Use the constant `??` in a term position when the identity of the referent is unknown.

```text
    prisoner -[freed by]-> puppet carrier?  ## It is uncertain whether the puppet carrier freed the prisoner.
    prisoner -[freed by]-> ??                 ## Someone freed the prisoner. Their identity is unknown.
```

`??` does not change the operator or mark the relation as uncertain. Each occurrence represents an unknown term in its own right. If `??` stands for the person who freed the prisoner and another `??` stands for the person who led the prisoner outside, the two people may or may not be the same.

`Taro x-[meets]-> ??` means there is an unidentified person Taro did not meet. The negation applies to meeting that person. Taro may have met other people.

`??` can occur on either side of a relation or as a list item. It cannot be a direct argument of an application, a component joined by `+` or `-`, or a name in a position such as an arrow label. In unquoted term syntax, two consecutive question marks form a single token. `liberator??` and `???` are invalid. `"??"` is a two-character name. In descriptions and annotations, `??` is literal text.

#### Sharing an unknown in a chain

A single `??` in the middle of a chain represents one unknown term shared by both adjacent links.

```text
    Taro -[meets]-> ?? -[meets]-> Hanako
```

The person Taro met also met Hanako. The parser keeps both links in one chain. In the following two statements, the two occurrences of `??` may or may not refer to the same person.

```text
    Taro -[meets]-> ??
    ?? -[meets]-> Hanako
```

### 3.5 Term formation

**Term formation** turns a relation into a single term by enclosing it in parentheses. Term formation by itself neither affirms nor negates the relation. The following statement records Taro’s denial. It leaves open whether Taro stole the jewel.

```text
    Taro -[denies]-> (Taro -[steals]-> jewel)
```

Here, `jewel` remains the right term of the parenthesized relation. The inner relation produces no separate statement.

A parenthesized relation can appear on either side of a relation, in a list, as an argument, or within a combination. Parenthesized relations can nest. A bare `(A -> B)` cannot stand alone as a statement.

A parenthesized relation remains one term even when it contains a list. In the following statement, the right side of the “believes” arrow is a single term.

```text
    Taro -[believes]-> (A -> [B, C])
```

Depending on context, a reader may interpret this as Taro believing both of the following. Mitema does not expand the original statement into these two statements.

```text
    Taro -[believes]-> (A -> B)
    Taro -[believes]-> (A -> C)
```

`claim(A -> B)` passes a relation expression. `claim((A -> B))` passes a parenthesized relation as a single term. At runtime, the argument can be resolved within the call. Neither form registers the inner relation as a separate statement in the enclosing scope. When reading the file, an anonymous expression cannot be referenced directly from outside the call.

### 3.6 External data references

`<North Wind>` denotes a concept grounded in external data. Its name is a lookup key. Do not infer the contents from the spelling of the key. The ordinary name `North Wind`, the quoted name `"<North Wind>"` and the reference `<North Wind>` are distinct terms.

```text
[[Materials]]
    North Wind ~ <North Wind>
    <Light> <> <Darkness>
    <Room> : [<Chair>, <Desk>]
    Compare(<Chair>, <"Chair.Front">)
    <North Wind> || Recorded on the coast in winter
```

Enclose one name in angle brackets on a single physical line. Keys are flat, have no namespace and are unaffected by `open` or parameter substitution. Reject `<Chair.Front>` but accept `<"Chair.Front">` as one literal key containing a period. `<>` remains the antonymy operator. References are atoms usable in lists, combinations and actual arguments. A reference alone is not a statement.

Consumers manage the association between keys and data of any format. The parser performs no retrieval and retains unresolved references.

## 4. Definitions and relations

### 4.1 Relation operators

Write a relation as `left_term operator right_term`. The table also includes `+` and `-` for building terms (Section 3.1) and `=` for definitions (Section 4.2). In `clock - hands + sand => eternity`, the entire combination `clock - hands + sand` forms the left side of `=>`.

| Operator | Name | Meaning | Example |
|---|---|---|---|
| `=` | Definition | Give a synonym or description. | `shadow = the image a puppet casts on the wall` |
| `:` | Meronymy | The terms on the right are parts of the whole on the left. | `cave : [rock wall, entrance]` |
| `>` | Hyponymy | The general term is on the left and the more specific term on the right. | `clothing > cloak` |
| `:>` | Exemplification | Give the term on the right as an example of the term on the left. | `cloak :> the traveler’s cloak` |
| `<>` | Antonymy | The two terms have opposite meanings. | `light <> darkness` |
| `~` | Similarity | The two terms resemble each other. | `father ~ son` |
| `~>` | Mapping | Map terms or relations from left to right (Section 5). | `blue line on a map ~> river` |
| `\|` | Co-hyponymy | List co-hyponyms without naming their common category. | `coercion \| persuasion` |
| `->` | Association | The term on the left brings the term on the right to mind. | `North Wind -> cold` |
| `=>` | Symbolic relation | The term on the left symbolizes the concept on the right. | `North Wind => coercion`, `Sun => Form of the Good` |
| `:=` | Predication | Assign an attribute or capability to the term on the left. | `prisoner := bound(chains)` |
| `-->`, `-[label]->` | Relationship arrow | Connect two terms in a relationship diagram. | `North Wind -[blows at]-> traveler` |
| `==>`, `=[label]=>` | Transformation | The term on the left becomes the term on the right. | `cloaked traveler =[sunlight]=> traveler without a cloak` |
| `x->` | Negative association | The left term does not bring the right term to mind. | `dove x-> peace` |
| `x=>` | Negative symbolic relation | The left term does not symbolize the right term. | `dove x=> peace` |
| `x-->`, `x-[label]->` | Negative relationship arrow | Deny a relationship between the terms. | `Taro x-[meets]-> Hanako` |
| `x==>`, `x=[label]=>` | Negative transformation | The left term does not become the right term. | `pupa x=[emergence]=> butterfly` |
| `+` | Combination | Add a component to form a single term. | `house + garden` |
| `-` | Privation | Form a term that lacks the specified component. | `clock - hands` |

#### Categories, examples, and opposites

`clothing > cloak` classifies a cloak as a kind of clothing. `clothing :> cloak` gives a cloak as an example of clothing. An example can also be an individual item, as in `cloak :> the traveler’s cloak`. A list such as `clothing :> [cloak, shirt]` gives examples without claiming to cover every possibility.

An example need not be typical enough to warrant its own subcategory. An example can later become a category, and a category can serve as an example. Both `>` and `:>` can hold for the same pair.

`means of influence > [coercion, persuasion]` lists two co-hyponyms under a common category. `coercion | persuasion` leaves the category implicit. If every link in a chain uses `|`, the whole sequence forms one group in the same category. Use `<>` for an explicit opposition, as in `light <> darkness`. Spaces around `|` are optional. Quote a name containing `|`, as in `"A|B"`.

#### Parts and attributes

`cave : [rock wall, entrance]` identifies the rock wall and the entrance as parts of the cave. The list leaves open whether the cave has other parts. In `cave : wall with shadows`, the words after the colon name a part of the cave.

`subject := attribute` says that the subject has the given attribute or capability in the stated context. The right-hand side can also be an application or a list. Each assignment to the same subject is retained separately.

Use `:=` much like tagging a subject. `bird : wing` identifies a wing as part of a bird. `bird := #wing` tags the bird with `#wing`. `bird := wing` is also valid, though the convention for naming parts is to use `:`.

#### Similarity and mapping

`father ~ son` expresses similarity between father and son. Mitema preserves the written order in `(A ~ B)` and `(B ~ A)` without deciding whether they mean the same thing. A chain such as `A ~ B ~ C` relates adjacent pairs only. It leaves the similarity of A and C open. The mapping operator `~>` specifies a direction and is read as a single symbol even without spaces, as in `A~>B`. Quote a name containing `~`, as in `"A~B"`.

#### Association and symbolism

`dove -> peace` records that a dove brings peace to mind. `dove => peace` records that a dove symbolizes peace in a particular work or design. The `->` operator implies no time order.

Symbolism does not imply association. Someone can understand that the dove stands for peace without thinking of peace when seeing a dove. `dove => peace` and `dove x-> peace` can both hold.

Use `broken clock => attachment to the past` to interpret what a broken clock symbolizes or to find a motif that conveys attachment to the past. In both cases, write the motif on the left and the concept it symbolizes on the right.

### 4.2 Synonymy and descriptions

In a definition, skip horizontal whitespace after `=`. An opening `[` introduces a synonym list. Any other opening character starts a description. Definitions cannot take negative arrows or uncertainty markers (Section 4.5).

```text
    cloak = [clothing.mantle]
    cloak = a loose outer garment
```

#### Synonym lists

A right-hand side starting with `[` must consist of a nonempty synonym list. Quote names as in Section 2.1. Line breaks and annotations follow the rules for lists on the right of a relation. `=[label]=>` is a transformation arrow.

Synonymy is reflexive, symmetric, and transitive. Each name is synonymous with itself, and `A = [B]` implies `B = [A]`. Names in the same list are synonyms of one another, so `A = [B, C]` implies `B = [C]`. Separate definitions `A = [B]` and `B = [C]` also imply `A = [C]`. Synonyms can be used interchangeably when referring to a concept.

Applications may use metadata or other criteria to limit the scope of synonymy. In that case, select the applicable definitions before deriving synonym relationships.

Preserve the names and definitions as written. Derived relationships need not be stored as additional statements. Each synonym has its own description and does not inherit descriptions from other synonyms.

#### Descriptions

A description must be nonempty. Trim surrounding horizontal whitespace and preserve internal whitespace and punctuation. An initial double-quoted passage can contain `#` and line breaks and requires a closing quote. Outside it, stop at an annotation, the end of the logical line, or the end of input.

A quoted phrase on its own is a description, including its quotation marks. In `X = (A -> B)`, the description is the literal text `(A -> B)`, including the parentheses.

#### Repeated definitions

Adding a description for the same left term and viewpoint in the same world, realm, theme, and full section path replaces the previous description and its metadata and annotations. Keep only the last description in the parsed result and saved source. Process files in input order. Ignore emphasis and annotations when matching left terms. Other scopes and each `define` body are independent. Keep all synonym definitions and relations, including duplicates.

### 4.3 Enumerating relations

When both sides are lists, the relation covers every pairing of a left element with a right element. `[A, B] -> [C, D]` gives four pairs, A with C, A with D, B with C, and B with D. A relation involving a combination as a whole does not imply the same relation for each component.

`A -> []` records zero associations. It expresses neither negation nor uncertainty. Omitting the right-hand term as in `A ->` is a syntax error.

Only the right-hand side allows the shorthand `A -> B, C` for `A -> [B, C]`. A bracketed list on the right can span multiple lines, with line breaks between elements. Separate elements with commas and close the list after the last element. Section 7.3 describes where annotations can appear.

```text
    [fire, puppet] -> shadow  ## Fire and the puppet each relate to the shadow.
    fire + puppet -> shadow   ## Fire and the puppet together produce the shadow.
    shadow -> fire + puppet   ## The right-hand side is one combination.
```

### 4.4 Arrow labels and chains

Read `A ==> B` as “A becomes B.” It can express a change over time, as in `wood ==> ash`, or a conceptual transformation, as in `specific example ==> general rule`. The subject need not retain its identity through the transformation.

A diagram arrow can carry a name describing the relationship. A transformation arrow can carry a name identifying the event or process that brings about the change. The empty labels `-[]->` and `=[]=>` are equivalent to `-->` and `==>`, respectively. Pair `-[` with `]->` and `=[` with `]=>`. Spaces on either side of an affirmative arrow are optional. Negative arrows require preceding whitespace (Section 4.5).

A transformation label can also be an application, as in `prisoner =[unchain(prisoner)]=> freed prisoner`. Arguments follow Section 3.2. Write `unchain()` for a call with no arguments. Without parentheses, `unchain` is a name. A call in a label can match a schema declaration (Section 6).

#### Chains

```text
    prisoner =[release]=> freed prisoner =[adjusting to daylight]=> prisoner who sees the Sun
    clothing > outerwear > cloak
```

A chain normally relates adjacent terms. The first line describes the prisoner gaining freedom and then becoming able to see the Sun. For chains of co-hyponyms linked by `|`, see Section 4.1.

Each link can use a different relation operator. For example, `North Wind -> cold => loneliness` expresses `North Wind -> cold` and `cold => loneliness`. Each arrow can have its own label or omit it. Each link must have a single item on its right. A chain cannot include a right-hand enumeration.

A list at the start of a chain expands only the first link. `[A, B] -> C -> D` gives `A -> C`, `B -> C`, and `C -> D` in that order. The last link occurs once.

### 4.5 Affirmation, negation, uncertainty, and prediction

The four negative arrows are `x->`, `x=>`, `x-->` and `x==>`. Leave whitespace before the arrow and keep the lowercase ASCII `x` attached to it.

In either form, appending `?` to a term on either side marks each relation involving that occurrence as uncertain. In `A -> B? -> C` both links are uncertain. In `A x-> [B?, C]` only the link to B is uncertain.

A trailing `?` applies to an entire combination. It cannot mark a whole list or `??`. An unstated relation is undefined.

A leading `?` immediately before a term marks it as a **prediction target** whose value or state the runtime estimates from available information. For example, `ball -[landing point]-> ?position` predicts a position and `closed door =[pull]=> ?open door` predicts the state after an action. The parser records the marker and leaves estimation to the runtime.

Prefix and suffix markers are allowed in the same positions and are mutually exclusive. `?A?` is invalid. In `?A + B` the whole combination is predicted. In `[?A, B?]`, A is predicted and the relation involving B is uncertain. Both links in `A -> ?B -> C` share the same prediction target B. Neither a whole list nor `??` can be marked.

### 4.6 Juxtaposition

Use `||` to pair a relation with a plain-language explanation of its meaning or a description of how to implement the action it represents. For example, the same relation can describe tracking a ball with a camera or by reading its coordinates in a game.

```text
[[Bicycles]]
[Relations and explanations]
    bicycle : pedal || A pedal is part of a bicycle.
    bicycle > electric bicycle || An electric bicycle is a kind of bicycle.

[[Tracking a ball]]
[Relations and implementations]
    eye -[tracks]-> ?ball || Use a camera to track the ball’s motion.
    eye -[tracks]-> ?ball || Read the ball’s coordinates on every frame of the game.
```

Each row is an independent ordered pair. No column declarations are required. `||` itself implies no particular relationship or simultaneity. The parser records the implementation descriptions above as text and does not execute them.

Use exactly one unquoted pair of adjacent vertical bars on a single physical statement line. No continuation is allowed. Trim spaces and tabs from the ends of each cell. One side may be empty. Reject `A || B || C`, `A|||B` and `||`. A single `|` still denotes co-hyponymy. Ignore separators in world and realm declarations, annotations. A trailing `##` comment annotates the entire row.

A whole-cell external data reference retains its type. Do not interpolate references in prose such as `Listen to <North Wind>`. Otherwise, parse each complete cell as a relation statement if possible, otherwise as text. In `A | B || "A > B"`, the left cell is a relation and the right is text. Double quotes around the whole cell force text, including literal separators as in `"A || B"`. Double embedded quotes as in quoted names. A malformed relation can therefore become text.

Emit one Statement for the built-in `||` schema with two ordered Elements of type `text` (empty string for a blank), `resource` or `relation`. Do not expand embedded relations into separate statements.

## 5. Mappings

The mapping operator `~>` stands between two terms or two relation expressions. The source is on the left and the target on the right.

### 5.1 Mapping terms

```text
    ascent from the cave ~> intellectual ascent of the soul {
    cave -> visible world
    outside the cave -> intelligible world
    Sun -> Form of the Good
    }
```

A detail of the form `A -> B` maps the two terms within the outer pair. In a detail of the form `A -> B ~> C -> D`, the arrows remain relation operators and `~>` maps the two relations (Section 5.2). The example maps the journey out of the cave to a change in understanding. The cave corresponds to the visible world, the world outside to the intelligible world, and the Sun to the Form of the Good. To omit the details, write `ascent from the cave ~> intellectual ascent of the soul` on one line.

### 5.2 Mapping relations

```text
    prisoner -[takes for reality]-> shadow ~> person guided by the senses -[takes for reality]-> appearance
```

A mapping between relations can stand alone or appear alongside term pairs inside a term mapping block. Write a single `~>` between the expressions. A mapping between relations cannot have its own block.

```text
    Water system ~> Electric circuit {
    Water flow -> Current
    Pressure difference -> Voltage
    Pressure difference -[drives]-> Water flow
        ~> Voltage -[drives]-> Current
    }
```

## 6. Schema declarations and applications

### 6.1 The signature and body of `define`

A **schema declaration** starts with `define name(parameters)`. The signature alone declares the name and formal parameters. The `like` clause and the braced body are independently optional.

```text
define giving(giver, recipient, object)
```

To add a body, follow the signature or model path with `{ ... }`. The body can include definition statements using `=` to record synonyms or descriptions (Section 4.2).

A declaration can appear directly under a theme or within a section. Its body accepts prose, definitions, relations, standalone applications, and `~>` statements. Prose alone can form the body. Section 7 describes how to attach tags, notes, and metadata.

A schema declaration has meaning even without an application. The following declaration describes giving in general. The signature declares three formal parameters, and the body describes how they relate.

```text
define giving(giver, recipient, object) {
    giver -[gives]-> object
    recipient -[receives]-> object
}
```

In `giving(Taro, Hanako, apple)` from Section 3.2, the formal parameter `giver` receives the actual argument `Taro`. Both occurrences of `object` in the body refer to the same argument, `apple`.

#### Parameter references in the body

```text
define release(restraints, person) {
    things removed = restraints
    person freed = person
}

    bound prisoner =[release([ankle chains, neck chain], prisoner)]=> freed prisoner
```

In the call to `release` on the arrow, `restraints` receives the entire list `[ankle chains, neck chain]` and `person` receives `prisoner`. The two lines of the body describe a single act of release that brings about this change.

Parameter names are in scope within the body of their declaration. In a term, a parameter name refers to the value passed in the call. On the right of a definition, a parameter reference must occupy the entire unquoted right-hand side. For example, `things removed = restraints` refers to the first argument. `things removed = [restraints]` records `restraints` as a synonym for `things removed`.

#### Declarations without parameters

The next schema describes a single act of giving on Hanako’s birthday. The giver, recipient, and gift are all known, so this example needs no parameters.

```text
define giving on Hanako’s birthday() {
    Taro -[gives]-> apple
    Hanako -[receives]-> apple
}

    giving on Hanako’s birthday() => affection
```

When there are no parameters, keep the parentheses in both the signature and the application. The application `giving on Hanako’s birthday()` can stand alone as a statement or serve as a term, as it does above.

#### Model paths with `like`

After the parameter list, write `like` followed by one path to specify a model for an independent schema in the current theme or section.

```text
define giving(giver, recipient, object) like a.b::c.giving
define giving(giver, recipient, object) like a.b::c.Exchange.giving
define donation(donor, recipient, gift) like giving {
    donor -[supports]-> recipient
}
```

A `like` path must end with a schema name. A single name such as `like giving` refers to a schema in the current world and realm. For longer paths, the first component after `::` (or the first component overall if `::` is absent) names the theme. Any components between the theme and the schema name identify sections. For example, `like a.b::c.Exchange` names the schema `Exchange` in theme `c`, while `like a.b::c.Exchange.giving` names the schema `giving` in section `[Exchange]`. `like a.b::c` is a syntax error because the schema name is missing. The parser does not append the declaration name.

Quote components containing literal dots or double colons to distinguish them from separators. The model may be in an unloaded file. The declaration inherits neither parameters nor body. Applications match the local signature alone, which may differ from the model in parameter count and names. Only the position immediately after a declaration's parameter list treats `like` as a keyword.

#### Declaration scope and replacement

Within a world and realm, a name may have multiple signatures (overloads), each with its own body and model. A signature consists of the schema name and ordered formal parameters. Compare parameter count, names, order and the relation or definition patterns matched in Section 6.2. The body, model and declaration annotations do not affect identity.

Only a declaration with the same signature replaces an earlier declaration in full. Apply replacements across themes and sections in file input order and then source order within each file. Different worlds and realms are independent.

```text
=== Stories
[[Draft]]
define giving(giver, object)

[[Revision]]
define giving(giver, recipient, object)
```

Both the two- and three-argument forms are available in Draft and Revision.

### 6.2 Matching formal parameters and actual arguments

Consider declarations with the same name and number of arguments. A formal parameter is a name, a relation expression or a definition expression with a synonym list. Parameter names must be unique throughout the signature. Match positional arguments from the left and keyword arguments by name to simple named parameters. Each parameter receives exactly one argument. Unknown or duplicate assignments fail to match. Names inside patterns cannot be supplied individually by keyword.

| Signature | How a call matches |
|---|---|
| `define interpret(X => Y, Z)` | In `interpret(cave => visible world, shadow)`, X receives `cave`, Y receives `visible world`, and Z receives `shadow`. A relation must match the order of the links, their operators and labels. If a label is an application, its arguments must also match. |
| `define takeAsReal(X = [reality itself])` | In `takeAsReal((shadow = [reality itself]))`, the lists match in order, comparing each name component by component and X receives the left-hand term `shadow`. |

A simple name accepts any argument. Among matching declarations, prefer a declaration that constrains all the positions constrained by another with relation or definition patterns and at least one additional position. If no candidate matches or several remain after applying this preference, retain the unresolved application. Declaration order never breaks a tie.

```text
define interpret(X)
define interpret(X => Y)
define interpret(X -> Y)
    interpret(sun => good)
    interpret(sun <> moon)
define giving(giver, recipient)
define giving(giver, object)
    giving(Taro, object=apple)
    giving(Taro, Hanako)
```

The first interpretation selects the `=>` pattern and the second selects the general `interpret(X)`. The keyword `object` selects one giving declaration. The last call matches both and remains unresolved.

## 7. Tags, annotations, and metadata

| Form | Where to write it | What it documents |
|---|---|---|
| `#tag` or `## text` | On or below an ordinary statement or heading, below a world or realm header, or just inside `{` | The statement, heading, declaration, or block |
| `@name` or `@name(value)` | On consecutive lines immediately above a target | The target alone (Section 7.4) |

### 7.1 Descriptions in annotations

Join consecutive `##` lines, including an inline first line, with `\n` into one `note`. A bare `##` contributes an empty line. A real blank line ends attachment. Tag-only lines contribute no text.

| Placement | What the comment documents |
|---|---|
| Immediately after `----` | That world |
| Immediately after `===` | That realm |
| Immediately after `[[name]]` | That theme |
| Immediately after `[name]` | That section |
| Immediately below `{` in a `define` or mapping | The entire declaration or mapping |

Start world and realm tags and notes on the line immediately following the header.

```text
[[The Social Construction of Reality]]
[Three relationships]
## See Parts II and III. All three operate simultaneously in society.
    People -[produce through activity]-> Society
    ## Activity here includes working with others.
    People -[experience as an objective reality]-> Society
    Society -[shapes through socialization]-> People
```

The first note belongs to the section and the second to the first relation.

A note immediately below the opening `{` of a `define` block applies to the declaration as a whole.

```text
define release(restraints, person) {
  ## restraints are the objects holding the person captive.
  ## person is the individual who goes free.
}
```

Both lines go in the declaration’s `note`. The body is empty. The words `restraints` and `person` in the comment remain literal text when `release` is called. To define the schema in prose, write a paragraph without the `##` prefix (Section 2.4).

### 7.2 Tags and comments

Use `##` primarily to explain why you wrote a particular relation. Give the observation behind an interpretation or the reason for choosing an operator. You can also leave ordinary comments. Both cells of `||` are part of the recorded pair. A trailing `##` annotates the pair as a whole.

Write a tag as `#name` and a comment as `## text`. Either can appear alone. For each target, put all tags before the first comment, even across lines. Separate tags from one another and from `##` with spaces or tabs. The placement rules below use “annotation” for tags, a comment, or both.

A tag name contains at least one character and excludes spaces, tabs, line breaks, and `#`. Keep names without the leading `#` in source order, including duplicates. A lone `#`, `# text`, and `#tag text` are invalid.

Skip spaces and tabs immediately after `##` and preserve the rest of the line as comment text. Any `#` or `##` in the text is literal. Tags alone have empty comment text. These rules do not apply inside quoted identifiers, or initial quoted strings in definitions.

```text
    North Wind => coercion  #fable #moral ## The wind tries to force the cloak off regardless of the traveler's wishes.
    bicycle : pedal  ## A pedal is a component fitted to a bicycle, not a kind of bicycle.
    light => hope || A lighthouse beam appears over the dark sea.  ## Seeing the beam, the sailors believe rescue is possible and start rowing again.
```

The first line has the tags `fable` and `moral`. The second explains the choice of `:`. In the third, the right cell describes the scene and the note explains why the light symbolizes hope.

At the start of the right side of `:=`, a `#` immediately followed by one unquoted word forms a single name including the `#`. In `bird := #wing #classification ## A feature of birds`, `#wing` is the right-hand term, `classification` is the statement tag, and `A feature of birds` is the comment text.

### 7.3 Annotation placement

Write **metadata → statement → tags → comments**. Only the statement is required. Start tags or comments at the end of the statement line or immediately below it. For prose (Section 2.4), omit metadata and start tags or comments immediately below the paragraph. Consecutive annotation lines belong to the same statement. Indenting these lines does not affect ownership.

```text
    @source(aesop)
    North Wind => coercion  #fable
    #symbol
    ## The North Wind tries to force the traveler to remove his cloak.
    ##
    ## The harder the wind blows, the tighter the traveler holds it.
```

A line containing only `##` preserves an empty comment. Adding a tag to the same target after the first `##` is an error. A blank line ends attachment. Standalone annotations after a blank line retain their text and position without attaching to either neighboring statement.

The same rules apply to theme and section headings. Annotate metadata on its own line.

```text
    North Wind -> [
        gale,
            #weather
            ## The wind blowing at the traveler.
        cold?
            ## It is uncertain whether the traveler felt cold.
    ]
        ## Applies to the entire enumeration.
```

In a right-hand list or synonym list, annotations after an item or its separating comma belong to that item. Annotations cannot immediately follow a list opener. Notes on the last item or statement may extend up to the closing delimiter. Annotations after a `]` that completes a statement belong to the whole statement.

Place tags and notes for a `define` or mapping block on consecutive lines starting immediately below `{`. Neither brace accepts trailing annotations, even after a view. Annotations immediately below `}` are invalid. Statements inside follow the ordinary rules.

### 7.4 Metadata

Place `@name` or `@name(value)` immediately above its target, one entry per line. The name must immediately follow `@`. If a value is present, `(` must immediately follow the name. The name and value each consist of one identifier. Omit the parentheses when there is no value. Empty parentheses as in `@name()` are invalid.

Metadata can attach to themes, sections, schema declarations, definitions, relations, standalone applications, `~>` statements, and individual correspondences within a `~>` block. Users determine the meaning of each metadata name and whether its values must be unique.

Multiple metadata lines must be consecutive and retain their source order. Blank lines and standalone annotations cannot interrupt the sequence or separate it from its target. Metadata without a target is invalid. A bare name cannot stand alone as a statement, even when preceded by metadata.

```text
[[Typical examples]]
    @prototype
    bird :> sparrow
```

Here `@prototype` marks the right side as a typical example of the left side. The metadata attaches to the entire exemplification statement.

```text
[[The North Wind and the Sun]]
@topic(contest)
[Contest]
    @focus(goal)
    @source(aesop)
    winning condition = get the traveler to take off his cloak
    @source(aesop)
    North Wind -[blows at]-> traveler
```

`@topic(contest)` belongs to the section. `@focus(goal)` and the first `@source(aesop)` belong to the definition of the winning condition. The second `@source(aesop)` belongs to the relation below it. Child entries do not inherit metadata.

### 7.5 Reopening themes and sections

Apply this rule separately to each theme name within a world and realm and each full section path within a theme. When reading several files together, check all of them as a unit.

At most one occurrence of each heading may carry any metadata, tags, or annotations. It need not be the first occurrence. That heading may carry multiple items as specified in Sections 7.1–7.4. Attaching information to a second occurrence is an error even if the kinds differ or the contents are identical. Information attached to other targets, such as statements or schema declarations in the body, does not count.

```text
[[NorthWindAndSun]]
[Contest]
    NorthWind -> Gust

[[NorthWindAndSun]] #fable
@source(aesop)
[Contest]
## A contest to make the traveler take off his cloak.
    Sun -> Warmth
```

Here the second occurrence of each heading carries all the information for that target. Adding `#challenge` to the first `[Contest]` would be an error.

## 8. EBNF

Each rule has the form `name ::= definition ;`. Quoted strings represent literal input.

| Notation | Meaning |
|---|---|
| `A B` | A followed by B |
| `A \| B` | A or B |
| `[ A ]` | Optional A |
| `{ A }` | Zero or more occurrences of A |
| `( A )` | Grouping |

Sections 2.2–2.4 govern horizontal whitespace, continuation and indentation. Headings and declarations start in column one. The grammar operates on logical lines. `NL` marks the end of each logical line, including the final line when the input ends without a line break.

| Token | Meaning |
|---|---|
| `IDENT` | An unquoted name of one or more words (Section 2.1), excluding the path separators `.` and `::`. See Section 7.2 for names starting with `#` immediately after `:=`. |
| `QUOTED_IDENT` | A nonempty, single-line name in double quotes (Section 2.1) |
| `DEFINITION_TEXT` | A nonempty description after `=`. It cannot start with `[`. Outside the initial quoted passage, stop before a viewpoint, an annotation or the end of the line. |
| `EXPR_INDENT` | Four ASCII spaces at the start of an expression, optionally followed by horizontal whitespace (Section 2.4) |
| `TEXT_PARAGRAPH` | One paragraph of prose (Section 2.4), including internal line breaks but excluding the final line break |
| `ANNOTATION` | One or more tags with an optional `##` comment, or a `##` comment alone, excluding the line break (Section 7.2) |
| `WORLD_HEADER` | A line with `----` and an optional world name (Section 1.1) |
| `REALM_HEADER` | The content of a line with `===` and an optional realm name (Section 1.1) |
| `NL` | The end of a logical line. Line breaks within the initial quoted part of `DEFINITION_TEXT` are part of that token. |
| `EOF` | End of input |

### 8.1 Worlds, realms and blocks

```ebnf
file       ::= { NL | open_decl } { theme } { realm } { world } EOF ;
world      ::= WORLD_HEADER NL notes { NL | prose } { realm } ;
realm      ::= REALM_HEADER NL notes { NL | prose | open_decl } { theme } ;
open_decl  ::= "open" name "." name [ "as" name ] [ ANNOTATION ] NL ;
theme      ::= { metadata_line } "[[" name "]]" [ ANNOTATION ] NL notes
               { body_line } { section } ;
section    ::= { metadata_line } "[" dotted_name "]" [ ANNOTATION ] NL notes
               { body_line } ;
body_line  ::= spacer | prose | { metadata_line } ( define_decl | entry_end ) ;
prose      ::= TEXT_PARAGRAPH NL notes ;

define_decl  ::= "define" name "(" [ parameter { "," parameter } ] ")"
                 [ "like" model_path ] ( ending | define_body NL ) ;
define_body  ::= "{" NL notes
                 { spacer | prose | entry_line } "}" ;
parameter    ::= marked_name [ "=" synonym | edge marked_name { edge marked_name } ] ;
entry_line   ::= { metadata_line } entry_end ;
entry_end    ::= EXPR_INDENT ( entry ending | term "~>" term map_block [ view ] NL ) ;

spacer        ::= [ ANNOTATION ] NL ;
ending        ::= [ ANNOTATION ] NL notes ;
notes         ::= { ANNOTATION NL } ;
metadata_line ::= "@" name [ "(" name ")" ] [ ANNOTATION ] NL ;
```

A world or realm may have an empty body. Sections 7.1–7.3 govern attachment of `notes` and blank lines. Section 7.4 governs metadata whitespace.

### 8.2 Statements and relation expressions

```ebnf
entry      ::= ( definition | relation_statement | mapping | call_statement | juxtaposition ) [ view ] ;
view       ::= "^" name ;
juxtaposition ::= [ CELL ] "||" [ CELL ] ; (* §4.6 *)
relation_statement ::= relation | emphasis relation emphasis ;
definition ::= term "=" ( synonym | DEFINITION_TEXT ) ;
synonym    ::= "[" list_space synonym_item { "," item_gap synonym_item } "]" ;
synonym_item ::= path item_gap ;
mapping    ::= term "~>" term | relation "~>" relation ;
map_block  ::= "{" NL notes { spacer | prose | map_line } "}" ;
map_line   ::= { metadata_line } EXPR_INDENT ( term "->" term | relation "~>" relation ) [ view ] ending ;

relation   ::= single_edge { "," relation_item } | chain ;
single_edge ::= left_term edge right_term ;
chain      ::= left_term edge relation_item edge relation_item { edge relation_item } ;
edge       ::= operator ;
operator   ::= ":" | ">" | ":>" | "~" | "<>" | "|" | "=>" | "->" | "x->" | "x=>" | ":=" | diagram_arrow | transformation_arrow ;
diagram_arrow        ::= "-->" | "x-->" | ( "-[" | "x-[" ) [ name ] "]->" ;
transformation_arrow ::= "==>" | "x==>" | ( "=[" | "x=[" ) [ name | application ] "]=>" ;

call_statement ::= application | emphasis application emphasis ;
application    ::= [ name "::" ] name "(" [ arguments ] ")" ;
arguments      ::= argument_value { "," argument_value } [ "," keywords ] | keywords ;
keywords       ::= name "=" argument_value { "," name "=" argument_value } ;
argument_value ::= value | marked_list | uncertain_argument
                 | "(" term "=" synonym ")" | single_edge | chain ;
```

In the statement `A -> B, C`, the comma enumerates the terms on the right. In `F(A -> B, C)`, the comma separates two arguments, `A -> B` and `C`. Write `F(A -> [B, C])` to pass the entire relation as a single argument.

In chains and relation patterns in formal parameters, choose an `operator` and any arrow label independently for each link. Parameter names must be unique within each `define` signature.

### 8.3 Terms and lists

```ebnf
name        ::= IDENT | QUOTED_IDENT ;
model_path  ::= dotted_name | name [ "." name ] "::" name "." dotted_name ;
path        ::= [ name [ "." name ] "::" ] dotted_name ;
dotted_name ::= name { "." name } ;
atom        ::= path | resource | application | relation_term | group ;
resource    ::= "<" name ">" ;
group       ::= "(" ( factor join factor { join factor } | emphasis plain_sum emphasis ) ")" ;
relation_term ::= "(" relation ")" ;
emphasis    ::= "*" | "**" | "***" | "****" | "*****" ;
factor      ::= atom | emphasis atom emphasis ;
join        ::= "+" | "-" ;
plain_sum   ::= atom join atom { join atom } ;
value       ::= factor { join factor } | emphasis plain_sum emphasis ;
unknown     ::= "??" | emphasis "??" emphasis ;

marked_name    ::= name | emphasis name emphasis ;
uncertain_argument ::= "?" predictable | predictable "?" ;
predictable ::= ( marked_name | application | emphasis application emphasis
                         | relation_term | emphasis relation_term emphasis
                         | factor join factor { join factor } | emphasis plain_sum emphasis ) ;

term        ::= item | marked_list ;
item        ::= value | unknown ;
marked_list ::= list | emphasis list emphasis ;
list        ::= "[" [ item { "," item } ] "]" ;

left_term   ::= relation_item | left_list | emphasis left_list emphasis ;
left_list   ::= "[" [ relation_item { "," relation_item } ] "]" ;
right_term  ::= relation_item | marked_right_list ;
relation_item ::= value [ "?" ] | "?" value | unknown ;
marked_right_list ::= right_list | emphasis right_list emphasis ;
right_list  ::= "[" list_space [ list_item { "," item_gap list_item } ] "]" ;
list_space  ::= [ NL { spacer } ] ;
item_gap    ::= [ ANNOTATION ] list_space ;
list_item   ::= relation_item item_gap ;
```

The opening and closing `emphasis` markers must contain the same number of asterisks. Each run of asterisks forms one token. Runs of six or more are invalid.

`value` covers names, applications, parenthesized relations, and combinations of these joined by `+` or `-`. A `?` must immediately follow the item. A path on its own cannot take `?` when passed directly as an argument.

Lists on the right of a relation follow `right_list`. Section 7.3 governs line breaks and annotations within the list.

## 9. Data model

Mitema uses two logical tables, `Declaration` and `Statement`. A Declaration table may cover all worlds or one world. Each schema owns an ordered sequence of statements identified by its ID. Physical partitioning is implementation specific.

| Source construct | Representation |
|---|---|
| Scope or heading | A shared `Declaration` row (Section 9.1) |
| Built-in or named schema | A `Declaration` row for each built-in (including `Text` and `Chain`), declaration or undeclared target (Section 9.2) |
| Statement under a heading or in a schema body | `owner_id` identifies the owner and `schema_id` identifies the target (Section 9.3) |
| Nested expression | An inline Element (Section 9.4) |
| Enumeration or chain | A nonempty enumeration occupies one row. See Section 9.5 for empty lists, grouping and `Chain` references. |

An empty string (`""`) and an empty list (`[]`) are distinct values.

Lists preserve source order and duplicates. Section 1 determines scope and Section 7 determines annotation ownership. Applications do not inherit information attached to headings.

`Declaration` and `Statement` also store formal parameters and actual arguments, respectively, in `elements` (Element[], Section 9.4). This is an ordered, recursive list. There is no separate Element table.

### 9.1 Declaration rows for the hierarchy

The tuple `world`, `realm`, `theme`, `section` identifies a heading. `__top_level` is an ordinary name.

Use `TOP_LEVEL` (Go: `mitema.TopLevel`, JSON: `"__top_level__"`) for inapplicable levels in `world`, `realm` and `theme`. Unnamed worlds and realms use `""`. Built-ins use the constant in all three columns, world rows in `realm` and `theme`, and realm rows in `theme`.

To distinguish literal names beginning with `__top_level__`, prefix those names with one more copy of the constant in these three columns only. Use `mitema.ScopeName(name)` for literal name queries. The original `name` and `section` are unchanged.

`section` is a path relative to the theme. Declarations outside sections always use `[]`. Each component is the decoded name, with no `ScopeName` encoding even for the first component.

Store one row per world name and one per (world, realm) pair, including unnamed scopes and scopes without themes. Use the scope’s own name for `name`, or the empty string for an unnamed scope. Across repeated declarations and files, append tags in input order and join nonempty `note` values with `\n\n`.

Store each paragraph directly under a world or realm as a separate `Statement` row. Set `owner_id` to the ID of that world or realm declaration and `schema_id` to the ID of the built-in `Text` schema. Preserve input order and duplicate paragraphs when a scope is reopened. An annotation immediately below a paragraph goes in that statement’s `note`.

Store one row per distinct theme and explicitly opened section, including those with empty bodies.

Reopening a heading creates no additional row. Take `metadata`, `tags`, and `note` from a single occurrence as specified in Section 7.5. Default `note` to the empty string and the other fields to empty lists.

| Heading | world | realm | theme | section |
|---|---|---|---|---|
| `[[T]]` | W | R | T | `[]` |
| `[A]` | W | R | T | `["A"]` |
| `[A.B.C]` | W | R | T | `["A", "B", "C"]` |
| `["A.B"]` | W | R | T | `["A.B"]` |
| `[__top_level__]` | W | R | T | `["__top_level__"]` |

### 9.2 Declaration table

Use the theme name for a theme and the final path component for a section.

| Column | Type | Meaning |
|---|---|---|
| `id` | ID | Unique row identifier within the table, independent of user-supplied `@id` metadata |
| `world` | string | World name, or the empty string for the unnamed world. Use `TOP_LEVEL` when inapplicable |
| `realm` | string | Realm name, or the empty string for the unnamed realm. Use `TOP_LEVEL` when inapplicable |
| `theme` | string | Theme name. Use `TOP_LEVEL` when inapplicable |
| `section` | string[] | Full section path in order from outermost to innermost, or `[]` outside sections |
| `kind` | string | `builtin`, `world`, `realm`, `theme`, `section`, `schema` |
| `name` | string | Schema name. Built-ins use an operator symbol, `Text` or `Chain` |
| `elements` | Element[] | Formal parameters in signature order. Use `[]` for undeclared schemas |
| `metadata` | Metadata[] | Names and optional values, including annotations attached to the metadata itself |
| `tags` | string[] | Tag names without the leading `#` |
| `note` | string | Note with line breaks preserved. Defaults to the empty string. |
| `like` | object | Model reference. Omit when absent |

Labeled arrows use `-->` or `==>` as their `name` and carry the label as an argument. Nested expressions use the same symbols in `schema`. The row kind and ID distinguish built-ins from user schemas with the same name.

The optional `opens` array on realm rows preserves targets and aliases in input order. Omit it when empty. Store paths and `like` with aliases expanded to the target world and realm. An external application references a schema ID in the target world and realm even when unresolved.

When present, `like` has four fields. Use decoded names without `TOP_LEVEL` escaping.

- Expand aliases in `world` and `realm`. Default omitted qualifiers to the current world and realm. Use the empty string for unnamed scopes.
- `name` is the model schema name.
- `parts` contains the theme followed by the section names in order. Store the schema name only in `name`. Keep an explicit location even if the model is not loaded. For example, `like Gifts.giving` yields `["Gifts"]` in `parts`.
- For a bare name, consider all effective declarations of that name in the same world and realm after signature replacement across all inputs. If they share a single theme and section path, use that location. With no candidates or multiple locations, set `parts` to `[]`. The derived schema's parameters do not narrow the candidates.

#### Resolving named applications

Both declared and undeclared user schemas have `kind = schema`. Undeclared schemas retain their world and realm, with `theme = TOP_LEVEL`, `section = []` and `elements = []`. To find them, select `kind = schema` and `theme = TOP_LEVEL`. Worlds, realms, themes and sections use `elements = []`.

Create one Declaration row per effective signature. Resolve applications across all inputs under Section 6.2. Unresolved calls share an undeclared row per world, realm and name, separate from all declarations. Never infer parameters from actual arguments. Nested calls and arrow label calls follow the same rule. A `like` path alone is not an application.

Earlier calls reference the selected declaration’s ID. For repeated declarations of the same signature retain only the last location, parameters, model, body and annotations.

#### Signatures and bodies

`elements` holds the signature's formal parameters. For a user declaration, its length gives the number of direct arguments. For example, `define analogy(X => Y, Z)` takes two arguments and binds three names. Matching follows Section 6.2.

Select rows with the declaration’s ID in `owner_id` to read its body. For example, a call to schema 5 in section 2 has `owner_id = 2` and `schema_id = 5`. To recover top-level statements in order, skip rows referenced as mapping details or chain links and read them through the enclosing row (Sections 9.3 and 9.5).

The statements in a `define` body define the schema. Each paragraph of prose contributes one `Text` statement to that body. Applications in a declaration belong to its body and do not create independent applications in the enclosing scope.

Treat `note` as an annotation in all cases. An empty body stays empty even when the declaration has a note.

This specification defines the meaning of each built-in schema. Store a description for readers in the declaration’s `note` without generating any `Statement` rows for it. For example, `afternoon sun -> warmth` produces one relation statement. Its `schema_id` refers to the built-in `->` declaration, whose `note` explains that the left term brings the right term to mind.

### 9.3 Statement table

A standalone relation containing an empty list on either side generates no row. A nonempty enumeration occupies one row. For chains, see Section 9.5.

| Column | Type | Meaning |
|---|---|---|
| `id` | ID | Unique row identifier within the table, independent of user-supplied `@id` metadata |
| `schema_id` | ID | Target schema ID, including undefined targets |
| `owner_id` | ID | Declaration ID of the owning world, realm, theme, section or schema |
| `view` | string | Viewpoint name. Omitted in JSON when unspecified |
| `elements` | Element[] | Actual arguments in source order |
| `emphasis` | integer | Explicit emphasis on an entire relation statement or standalone application (0–5, default 0) |
| `metadata` | Metadata[] | Names and optional values, including annotations attached to the metadata itself |
| `tags` | string[] | Tag names without the leading `#` |
| `note` | string | Note with line breaks preserved. Defaults to the empty string. |

Read the scope from the Declaration row identified by `owner_id` and the application name from the one identified by `schema_id`. `elements` holds actual arguments. Binary operators take the left and right terms in that order, followed by the arrow label if present. The right side of `=` is a description (`text`), a synonym list (`list`) or a reference to a formal parameter in a declaration body (`parameter`, Section 6.1).

| Example | Operator | Meaning |
|---|---|---|
| `A -> B` | `->` | Affirmed |
| `A x-> B` | `x->` | Negated |
| `A -> B?` | `->` | Uncertain, affirmative form |
| `A x-> B?` | `x->` | Uncertain, negative form |

Each arrow has a distinct built-in schema identified by the Statement’s `schema_id`. Labelled `x-[label]->` and `x=[label]=>` reference `x-->` and `x==>` respectively. Keep `?` in each Element’s `uncertainty` field. Preserve both rows if both forms occur. An unstated relation is undefined and produces no row.
Use `"prediction"` for a prefix and `"uncertain"` for a suffix. Omit the field for unmarked items.

The built-in `~>` takes a source, a target and an optional list of mapping details. Without a block, including for mappings between relations, supply only the first two arguments. An explicit empty block gives an empty list as the third argument.

Each item in a mapping block follows the parent as a separate Statement row with the same owner. The third argument is a `list` of Statement references in source order, including prose. For example, `[A, B, [ref(2), ref(3)]]` points to rows 2 and 3. A correspondence uses the parent's `~>` schema and holds two terms or two relations. A paragraph uses `Text`. Follow the references when reconstructing the block and skip the referenced rows as standalone statements.

The built-in `Text` has one parameter, `本文` (body). Each paragraph has one Element, `{"type":"text","value":"the paragraph"}`. Keep `note` separate and `metadata` empty. Preserve the order of paragraphs among other statements in the same scope, including repeated paragraphs. Separate consecutive paragraphs with a blank line when writing source. An explicit `Text(...)` call follows ordinary name resolution.

### 9.4 Recursive elements

An Element has no scope of its own. Relations nested in arguments, enclosed in parentheses for term formation, or used on either side of a mapping stay inline, even when they form chains. They do not generate link rows or a `Chain` row.

Each Element has a `type` and carries information appropriate to that type.

| Kind | Information retained |
|---|---|
| Name, prose, description, formal parameter | `value` holds a name or original text |
| External data reference (`resource`) | `value` holds the decoded key without angle brackets or surrounding quotes. No path. |
| List | `elements` holds the items in source order |
| Path (`path`) | `path` is an object containing `world`, `realm` and `parts`. |
| Application or definition expression | `schema` and `schema_id` identify the target. `elements` holds arguments or the two sides of the definition. |
| Relation (`relation`) | `schema` and `schema_id` identify the first operator. Store terms in `elements` and operators in `operators`, each in source order. Each operator retains its kind and label. |
| Term formation | `type` is `"relation_term"`. `elements` contains one `relation`. The wrapper has no schema ID. |
| Statement reference (`statement`) | `statement_id` identifies a Statement row in the same projection. Array order preserves mapping details (Section 9.3) and chain links (Section 9.5) |
| Unknown term | An occurrence of `??`. Section 9.5 specifies sharing in chains |

Represent `+` and `-` as binary applications of the Combination and Privation schemas, respectively (`type` is `application`). Process parentheses first and fold each level from left to right. For example, `clock - hands + sand` becomes `+(-(clock, hands), sand)`, while `human + (horse - head)` becomes `+(human, -(horse, head))`. This preserves source order without changing the semantic reordering rules in Section 3.1.

Keep emphasis (`emphasis`), uncertainty markers (`uncertainty`), tags, and notes on the element where they occur. Lists have no fixed capacity. Sections 3–6 govern the elements and argument counts allowed in each construct.

Store a keyword argument’s name in `keyword` on the value Element. Omit it for positional arguments. Preserve the written order of actual arguments after matching.

In `giving(Taro --> Hanako, apple)`, the first element is a relation containing two names and the second is a name. In `imagine(Jiro, giving(Taro, Hanako, apple))`, the second element is an application containing three names. Both outer applications have two elements. Store nested content inline without generating separate rows. For mapping blocks, see Section 9.3.

### 9.5 Preserving enumerations and expanding chains

#### Enumerations

An enumeration denotes all pairs in Section 4.3. Store each list as a single Element. In `A -> [B, C, D] ## note`, the note and any statement metadata belong to a single Statement. Keep item annotations and emphasis on each item. In `Cave : *****[Wall, Entrance]*****`, the right-hand list Element has `emphasis = 5` and the Statement has `emphasis = 0`. List and item emphasis never changes statement emphasis. Each Statement produced by expanding a chain retains the emphasis specified for the whole chain.

Only pairs containing an item marked with a trailing `?` are uncertain.

Preserve lists passed as arguments, synonym lists, and parenthesized relations as units. A relation to an empty list expands to zero pairs. Retain the explicit empty list in the source syntax without generating any relations.

#### Chains

Expand an ordinary chain into adjacent pairs. Keep a leading list on the first link only. After the link rows, emit one Statement for the built-in `Chain` schema with the same owner. Its variadic parameter represents the ordered links. Its `elements` reference the emitted rows from left to right. Omit links with empty lists and emit no `Chain` if no links remain.

Each link references its own operator schema. Store whole-chain metadata, tags and notes only on `Chain`. Keep whole-chain emphasis on both the links and `Chain`. To reconstruct the source, follow the references instead of emitting the links again. This representation is internal. An explicit call named `Chain` follows ordinary name resolution.

Group a chain in one row only when every operator is `|`, no item has either marker and no term is a list. For example, `A | B | C` forms one row with three arguments. Both `[A, B] | C | D` and `A | B? | C` follow ordinary chain expansion.

```text
[[Example]]
    [A, B] -> ?? -> C
    A -> ??
    ?? -> C
```

The table abbreviates `elements` and omits the shared scope and other columns.

| id | schema | elements |
|---|---|---|
| 101 | `->` | `[[A, B], ??]` |
| 102 | `->` | `[??, C]` |
| 103 | `Chain` | `[ref(101), ref(102)]` |
| 104 | `->` | `[A, ??]` |
| 105 | `->` | `[??, C]` |

- `ref(n)` abbreviates an Element with `type = statement` and `statement_id = n`. Each chain occurrence has its own references.
- The right term at position n and the left term at position n+1 share the same intermediate occurrence. The right term of 101 and the left term of 102 share one `??`. The unknowns in 104 and 105 are independent. In `A -> ?? -> ?? -> B` the two intermediate terms occupy different positions. No separate `unknown_id` is needed.

#### Reconstructing source

When reconstructing text, preserve chain order and shared terms. Equivalent enumerations may be written as lists provided this preserves duplicates, the distinction between affirmation, negation, uncertainty, and prediction, and the ownership of annotations and metadata on individual items and on the whole statement.

## 10. JSON representation

### 10.1 Tables and columns

The JSON root is `Tables`. Read the TypeScript blocks as one module. A `?` marks an optional key.

```typescript
export interface Tables {
  declarations: Declaration[];
  statements: Statement[];
}

export const TOP_LEVEL = "__top_level__" as const;
export type ID = number;
export type Emphasis = 0 | 1 | 2 | 3 | 4 | 5;
export type DeclarationKind =
  | "builtin" | "world" | "realm" | "theme" | "section" | "schema";

export interface Declaration {
  opens?: { world: string; realm: string; alias: string }[];
  id: ID;
  world: string;
  realm: string;
  theme: string;
  section: string[];
  kind: DeclarationKind;
  name: string;
  elements: Element[];
  metadata: Metadata[];
  tags: string[];
  note: string;
  like?: {
    world: string;
    realm: string;
    parts: string[];
    name: string;
  };
}

export interface Statement {
  id: ID;
  schema_id: ID;
  owner_id: ID;
  view?: string;
  elements: Element[];
  emphasis: Emphasis;
  metadata: Metadata[];
  tags: string[];
  note: string;
}
```

Include every column from Section 9.2 or 9.3 under its exact column name. Object key order is immaterial. Arrays preserve order and duplicates. Encode an empty string as `""` and an empty list as `[]`. Both undeclared schemas and declarations with no parameters have `elements: []`.

IDs are positive integers scoped to the target table in the same document. Resolve `owner_id` and `schema_id` against `declarations` and `statement_id` against `statements` by `id`. IDs are independent of array indices. Forward references are allowed.

The Go parser produces this format with `json.Marshal(file.Tables())` or `json.MarshalIndent(file.Tables(), "", "  ")`. For multiple files, pass the `Tables` returned by `mitema.BuildTables`. The conversion applies to the whole `Tables` value.

### 10.2 Elements and metadata

#### Element types

Use `type` to distinguish variants. A `list` holds child elements in `elements`, while a `statement` references a row by `statement_id`. Each `unknown` represents an occurrence of `??`.

Only elements with `type: "path"` carry a `path` object. Expand aliases and fill omitted `world` and `realm` from the current scope. Use empty strings for unnamed scopes. Use decoded names without `TOP_LEVEL` escaping. The nonempty `parts` array starts with the theme. A dot inside a quoted name stays within one component.

An `application` stores the schema name in `schema`. Read the target world and realm from the declaration identified by `schema_id`, including for unresolved calls.

```typescript
export type Element =
  | ValueElement
  | PathElement
  | UnknownElement
  | ListElement
  | StatementReference
  | ApplicationElement
  | DefinitionElement
  | RelationElement
  | RelationTermElement;

interface ElementBase {
  keyword?: string;
  emphasis?: Emphasis;
  uncertainty?: "uncertain" | "prediction";
  tags?: string[];
  note?: string;
}

export interface ValueElement extends ElementBase {
  type: "name" | "resource" | "text" | "parameter";
  value: string;
}

export interface PathElement extends ElementBase {
  type: "path";
  path: { world: string; realm: string; parts: string[] };
}

export interface UnknownElement extends ElementBase {
  type: "unknown";
}

export interface ListElement extends ElementBase {
  type: "list";
  elements: Element[];
}

export interface StatementReference extends ElementBase {
  type: "statement";
  statement_id: ID;
}

interface ExpressionElement extends ElementBase {
  schema: string;
  schema_id: ID;
  elements: Element[];
}

export interface ApplicationElement extends ExpressionElement {
  type: "application";
}

export interface DefinitionElement extends ExpressionElement {
  type: "definition";
  schema: "=";
  elements: [Element, Element];
}

export interface RelationElement extends ExpressionElement {
  type: "relation";
  operators: Operator[];
}

export interface Operator {
  kind: string;
  label?: string | ApplicationElement;
}

export interface RelationTermElement extends ElementBase {
  type: "relation_term";
  elements: [RelationElement];
}
```

An Element may also carry `emphasis` (integer 0–5), `uncertainty` (string), `tags` (string array) and `note` (string). Their defaults are `0`, unmarked, `[]` and `""` respectively.

For `relation`, `schema` and `schema_id` identify the first operator. Each entry in `operators` corresponds to one adjacent pair of terms. It has a `kind` string and an optional `label`. Omit `label` for an unlabelled operator. Use a string for a name and an application Element for a call, including a call with no arguments. For example, `=[F]=>` has the string label `"F"`, while `=[F()]=>` has a label with `type: "application"`, `schema: "F"`, its `schema_id` and `elements: []`. A standalone arrow statement keeps its label as its third element.

#### Metadata and annotations

```typescript
export interface Metadata {
  name: string;
  value: string;
  annotations: Annotation[];
}

export interface Annotation {
  tags: string[];
  text: string;
}
```

Both `value` and `text` are required strings. Use `""` for metadata without an argument. A tag without `##` and a tag followed by an empty `##` both have `text: ""` in JSON. For example, `@important #review` and `@important #review ##` produce the same metadata object.

```json
{
  "name": "important",
  "value": "",
  "annotations": [{ "tags": ["review"], "text": "" }]
}
```
