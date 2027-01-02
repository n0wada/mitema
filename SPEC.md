# Mitema syntax specification

[日本語](SPEC.ja.md)

Mitema is a language for expressing relationships between concepts in compact notation. Its central aim is to make it possible to derive knowledge from the meanings of words and the relationships between them.

## 1. File structure

Organize statements by **World → Realm → Theme → Section**. A world groups realms. A realm is a namespace for themes. Write definitions and relations directly under a theme or group related statements in sections.

World and realm declarations are both optional. Declare a theme (`[[name]]`) before writing expressions, declaring schemas or opening a section.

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

In column one, `----` opens a world and `===` opens a realm in the current world. Both may be reopened. Files start in the unnamed realm of the unnamed world.

Omitting the name opens an unnamed world or realm. Both declarations close the current theme and section. After `----`, declare a realm before any `open` or theme declaration. Use `===` even for the unnamed realm.

Write both markers at the start of the line. Separate an optional name from its marker with one or more spaces or tabs. Trim leading and trailing horizontal whitespace from the rest of the line. Internal whitespace, `#`, quotes, and operators are literal. Line continuation does not apply.

Comments may appear before or under any heading (Section 2.4). Start world and realm tags and notes on the very next line, with no intervening blank line. Metadata may directly precede the first theme. Standalone tags and notes are invalid before it (Section 7).

### 1.2 Themes and sections

On a line of its own, `[[name]]` opens a theme and `[name]` opens a section within the current theme. Both require a name. `[[]]` and a line consisting of `[]` are invalid.

At the start of a new statement in a theme or section, `[name]` alone in column one establishes the section at the end of that physical line. Trailing tags and notes are allowed. For example, `[A]` followed by `x->B` on the next line opens section A and records a positive relation from `x` to B there.

`[Cave.Ascent]` opens the section `Ascent` under `Cave`. Quote each part separately, as in `["Cave"."Ascent"]`. Omit the brackets in term references. Under the theme `[[Allegory]]`, use `Allegory.Cave.Ascent.prisoner` to refer to `prisoner` in that section.

A section stays open until the next section, theme, realm, or world begins. Reopening `[[name]]` in the same world and realm returns to the body of that theme, outside any section. Reopening a section under the same theme appends to that section.

Across files, merge same-named themes only when both world and realm names match. Unnamed levels match other unnamed levels at the same position. Section 7.5 covers annotations and metadata on reopened headings.

### 1.3 Concept identity and reference paths

**The same name denotes the same concept** across worlds, realms, themes, sections and files. Each entry has a scope. Individual identifiers have none. Section 2.1 defines name identity.

A single name such as `traveler` denotes a concept. In a path, `::` separates the realm from the theme. A path without `::` starts with a theme in the current world and realm.

Write either a realm or `world.realm` before `::` and a theme immediately after it. Quote literal separators as in `"A.B"` and `"A::B"`. Section headings such as `[A.B]` remain relative to the current theme and cannot specify a namespace. Use an alias for external applications (Section 1.4).

| Path | World | Realm | Theme |
|---|---|---|---|
| `Fables.Aesop::Wind and Sun.Contest.traveler` | Fables | Aesop | Wind and Sun |
| `Aesop::Wind and Sun.Contest.traveler` | current world | Aesop | Wind and Sun |
| `Wind and Sun.Contest.traveler` | current world | current realm | Wind and Sun |

#### Unnamed namespaces and unresolved references

Omitted qualifiers default to the current world and realm. An unnamed world is accessible only from within that world. An unnamed realm is accessible only from that realm in the same world.

Preserve syntactically valid references without a parse error even if they remain unresolved across all inputs. External checkers may report them as errors. These rules also apply to models in `like` clauses (Section 6.1).

#### References across files

File boundaries do not affect resolution. From another file in the same world and realm, `The North Wind and the Sun.Contest.traveler` refers to `traveler` in the opening example.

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
- External calls use `alias::schema(...)` and require a declared alias, including in nested calls and transformation labels. Match within the target realm for qualified calls and the current realm otherwise (Section 6.2).
- `open` neither loads files automatically nor copies definitions or relations into the current realm. Preserve references and calls even when the target is absent from the inputs.

## 2. Lexical rules and lines

### 2.1 Names

Identifiers name concepts, labels, and other elements. They can include Japanese characters. Write multiword names directly, as in `North Wind -[blows at]-> weary traveler`. Consecutive unquoted words on the same logical line form one name. Each run of spaces or tabs between words becomes a single space.

Use double quotes around the entire name to include syntax symbols or preserve whitespace. For example, `North  Wind` and `"North Wind"` denote the same name, while `"North  Wind"` preserves both spaces and denotes a different name. A quoted name must be nonempty and fit on one line. A pair of double quotes `""` inside a quoted name represents one literal `"`. For example, `"the ""shadow"" on the wall"` denotes the name `the "shadow" on the wall`.

Identifiers with the same value after decoding are identical. For example, `Sun` and `"Sun"` denote the same name. Quoting makes syntax symbols part of the name. `"fire+puppet"` is a single name, while `fire+puppet` is a combination. An unquoted name or description cannot start with a single quote. A single quote within a name or at the end, as in `prisoner'`, is part of the name.

#### Keywords in names

Quote a name that could start a declaration, as in `"define giving"(Taro)`.

#### Scope of Application

`--name` sets the **scope of application** of the whole statement. It specifies who or what the statement applies to, or the context in which it holds. In `Removing the cloak -> Victory --Sun`, the traveler taking off his cloak counts as a victory for the Sun.

A statement can end with one `--name` before tags or notes. The name has no enclosing scope and requires no declaration. Omitting it leaves the scope of application unspecified. Spaces around `--` are optional. We recommend a space only before the marker.

The parser recognizes `-->` before `--`. In descriptions and juxtaposition cells, runs of three or more hyphens remain literal text. Use double quotes to include a literal `--` in a name, description or text cell.

A `Chain` row and its links share the same scope of application. Specify the scope of application for a mapping block after the closing `}`. Each detail row has its own optional `--name` and does not inherit the parent’s setting.

### 2.2 Whitespace and line endings

Horizontal whitespace consists of spaces (U+0020) and tabs (U+0009). An ideographic space (U+3000) cannot serve as a separator. LF and CRLF each count as one line break. A lone CR is invalid. Empty files, blank lines, and a final line without a line break are valid.

Match the longest operator first. `=>`, `==>` and `=[` take precedence over `=`. Section 4.2 distinguishes `A=[B]` from `A=[B]=>C`.

### 2.3 Line continuation

A single line break may precede or follow a relation operator, `~>`, `+`, or `-`. When the left operand is a one-item list, the operator must appear on the line where the list ends. Indentation of continuation lines is optional. A trailing backslash does not continue a line.

```text
North Wind
    -> cold
    => loneliness

human +
    (horse - head) -> centaur

Taro -[denies]-> (
    Taro -[steals]-> jewel
)
```

In `[A] -> B`, a line break may follow `->`. A line containing only `[A]` in column one opens a section (Section 1.2). Indenting a one-item list still requires the operator on the same line. With multiple items, as in `[A, B]`, a line break may also precede the operator.

Inside calls, schema signatures, parenthesized relations and combinations, and lists, line breaks may follow the opening delimiter, surround a separating comma, or precede the closing delimiter. A line break cannot replace a comma.

```text
giving(
    Taro,
    Hanako,
    apple
)
```

A blank line, statement tag or note ends a chain. Section 7.3 covers list item annotations. Keep each name and operator intact and each `?` adjacent to its term. Write an unquoted description on the same line as the definition operator `=`. For a multiline description, start with a double quote (Section 4.2).

### 2.4 Comments and definitions

Use comments to record **prerequisite knowledge**, such as the conditions or criteria a relation assumes. A comment may repeat information in the relation. At a statement boundary, **exactly two ASCII spaces** mark a comment. Blank lines between comments and expressions are optional.

```text
[[A beach house in Southern California]]
[Light and space]

  A shelf close to the sofa may sit below a seated person's line of sight. The same shelf by the window may block the view of the lawn.
  When estimating the clear space by the window, allow for the width of the curtains gathered on either side.

Low furniture + clear space by the window -> a sense of openness
## In this room I checked the view while sitting back on the sofa.
```

The two lines describing how to judge height and space form one `Comment`. The JSON `statements` array contains that `Comment` followed by the relation’s `Statement`. The `##` line supplies the relation’s `note`.

| Construct | Indentation and meaning |
|---|---|
| Headers, `open` and `define` | Start in column one |
| Relations, definitions, calls, juxtaposition, mappings and mapping details | Any indentation except exactly two spaces. A theme is required |
| Comments | Exactly two ASCII spaces. Directly inside `define`, comments supply the schema definition. Elsewhere each paragraph produces one `Comment` |
| Tags and annotations starting with `#` | Any indentation. Section 7 determines attachment |

```text
[[Winter living room]]
define reflect light(window, wall, seat) {
  Direct daylight from a window to a seat by reflecting it off a wall.

    window -[sends daylight to]-> wall
    wall -[reflects light toward]-> seat
}

Winter woods ~> living room {

  Snow takes on the blue of the sky at dusk. Light reflected off a wooden floor can give a white wall a yellow tint.

    white snow ~> warm white walls
}
```

- Continuations and delimited expressions take precedence (Section 2.3). Check the full indent at any block depth. Three spaces or an indent containing a tab do not mark a comment. Ideographic spaces do not count as indentation. Lines of horizontal whitespace alone are blank.
- Check for `#` immediately after indentation first. Within a comment, `##`, `||`, arrows and quotes are literal. Comments take no tags, notes or metadata. Tags and notes after a comment cannot attach to the preceding statement.
- Strip only the two leading ASCII spaces from each comment line, preserving trailing whitespace. Join consecutive lines with `\n` to form one paragraph. Keep paragraphs separated by blank lines, expressions or other interruptions distinct.
- Only for comments directly inside `define`, join paragraphs in source order with `\n\n` and store the result in `Declaration.note` without parameter substitution. Do not emit a duplicate `Comment`. Comments inside mapping blocks still produce `Comment` objects, even within `define`.

## 3. Terms

### 3.1 Lists, combinations, and privation

| Form | Meaning | Order and repetition |
|---|---|---|
| `[house, garden]` | Two individual items | Both order and repetitions matter. |
| `house + garden` | One combined term | Order does not affect meaning. Repetitions matter. |

The parser retains source order in both forms. `ball -> [red, black, black, red, red]` records five items in that order. `A + A + B` and `A + B` are distinct terms.

Enclose a list in square brackets and separate its elements with commas. An empty list `[]` is valid in a term position. A list cannot itself be an element of another list.

#### Signed components and grouping

`-` expresses privation. The term `clock - hands + sand` describes a clock with sand and no hands. `+` and `-` have equal precedence. Each applies to the next name, external data reference, application, parenthesized relation or grouped combination. The first component is always positive. Unary `-` is invalid.

Moving each sign with its component gives the equivalent `clock + sand - hands`. In `clock + hands - hands`, presence and absence do not cancel. Whether `clock - hands : hands` is contradictory is a matter of interpretation. In `clock x-> hands`, `x->` negates the relation.

A parenthesized combination forms one component. In `human + (horse - head)`, the horse lacks a head. Groups can nest. The parser preserves grouping and signs.

`A-B->C` reads as `A - B -> C`. The parser recognizes `->`, `-->`, `--` and `-[` before a single `-`. Quote names containing a hyphen, as in `"A-B"`.

### 3.2 Schemas and applications

In Mitema, a **schema** represents meaning through elements and their relationships.

An **application** supplies arguments to a name. The more specific structure that results from applying a schema is itself a schema. Expressions written with operators also represent schemas.

```text
giving(Taro, Hanako, apple)
giving(Taro, Hanako, apple) => affection
witness(Jiro, giving(Taro, Hanako, apple))
```

An application can stand alone as a statement or serve as a single term. It has no specified return value. A `define` declaration (Section 6) can specify how arguments relate. Without one, readers use the name, arguments and context.

#### Application syntax

A **formal parameter** in a declaration specifies how to receive an **actual argument** in a call. Write `A()` for a call with no arguments. Preserve the name and arguments in source order.

Arguments may be terms, relations or definitions with synonym lists. Direct arguments accept `?` on simple names, external data references, applications, parenthesized relations and combinations. `move(?position)` marks prediction and `move(position?)` marks uncertainty (Section 4.5).

A direct `name = value` in a call is a keyword argument. All arguments may use keywords, or keyword arguments may follow positional arguments as in `giving(Taro, object=apple, recipient=Hanako)`. Positional arguments cannot follow keyword arguments.

`F(X = [Y])` passes a list by keyword and `F((X = [Y]))` passes a definition expression. Write a formal definition pattern as `define F(X = [Y])`. The arrow in `F(A =[change]=> B)` is a relation operator.

Commas at the outermost level inside the parentheses separate arguments. To list several terms on the right of a relation within one argument, use brackets, as in `interpret(cave => [visible world, ignorance], shadow)`. The relation remains part of the call.

### 3.3 Emphasis

Enclose an expression in matching runs of asterisks (`*`). The number of asterisks on each side gives the level of emphasis, from one to five. Emphasis applies only to the enclosed occurrence. Other occurrences of the same name are independent.

```text
*fire* + puppet -> shadow
**fire + puppet** -> shadow
North Wind -> [**gale**, *strength*?]
cave : *****[rock wall, entrance]*****
```

The first line emphasizes only `fire`, the second the combination and the fourth the list. A trailing `?` immediately follows the closing asterisks, as in the third line. Quote a name containing an asterisk, as in `"fire*puppet"`. Asterisks in descriptions and notes are literal.

To emphasize an entire relation statement, enclose both sides and the operator. Put any trailing tags or notes after the closing asterisks.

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

`??` leaves the polarity and uncertainty of the relation unchanged. `Taro x-[meets]-> ??` means there is an unidentified person Taro did not meet. He may have met others.

`??` can occur on either side of a relation, as a list item or as the value of a positional or keyword argument. Both `giving(Taro, ??, apple)` and `giving(Taro, recipient=??, object=apple)` indicate that the recipient is unknown.

`??` cannot stand for a name such as a formal parameter or an arrow label, or for a component joined by `+` or `-`. In unquoted term syntax, two consecutive question marks form a single token. `liberator??` and `???` are invalid. `"??"` is a two-character name. In descriptions and annotations, `??` is literal text.

#### Sharing an unknown in a chain

In `Taro -[meets]-> ?? -[meets]-> Hanako`, the person Taro met also met Hanako. Both links share one occurrence of `??`. Separate occurrences may or may not refer to the same person (Section 9.5).

### 3.5 Term formation

**Term formation** turns a relation into a single term by enclosing it in parentheses. Term formation by itself neither affirms nor negates the relation. The following statement records Taro’s denial. It leaves open whether Taro stole the jewel.

```text
Taro -[denies]-> (Taro -[steals]-> jewel)
```

A parenthesized relation can nest or appear on either side of a relation, in a list, as an argument or in a combination. A bare `(A -> B)` cannot stand alone as a statement. In `Taro -[believes]-> (A -> [B, C])` the entire right side remains one term. The list does not expand into two statements.

`claim(A -> B)` passes a relation and `claim((A -> B))` passes a relation as a term. Both can be resolved within the call. The inner relation creates no separate statement. An anonymous expression cannot be referenced directly from outside the call.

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
| `->` | Semantic association | The left term means or evokes the right term in context. | `Removing the cloak -> Victory --Sun`, `North Wind -> cold` |
| `=>` | Symbolic relation | The motif on the left symbolizes the concept on the right. | `North Wind => coercion`, `Sun => Form of the Good` |
| `:=` | Predication | Assign an attribute or capability to the term on the left. | `prisoner := bound(chains)` |
| `-->`, `-[label]->` | Relationship arrow | Connect two terms in a relationship diagram. | `North Wind -[blows at]-> traveler` |
| `==>`, `=[label]=>` | Transformation | The term on the left becomes the term on the right. | `cloaked traveler =[sunlight]=> traveler without a cloak` |
| `x->` | Negative semantic association | Deny the link in meaning from left to right. | `draw x-> victory` |
| `x=>` | Negative symbolic relation | The left term does not symbolize the right term. | `dove x=> peace` |
| `x-->`, `x-[label]->` | Negative relationship arrow | Deny a relationship between the terms. | `Taro x-[meets]-> Hanako` |
| `x==>`, `x=[label]=>` | Negative transformation | The left term does not become the right term. | `pupa x=[emergence]=> butterfly` |
| `+` | Combination | Add a component to form a single term. | `house + garden` |
| `-` | Privation | Form a term that lacks the specified component. | `clock - hands` |

#### Categories, examples, and opposites

`clothing > cloak` classifies a cloak, while `clothing :> cloak` gives an example. Both can hold for the same pair. Examples may include individual items or cases too atypical to warrant a subcategory. `clothing :> [cloak, shirt]` leaves room for other examples.

Omitting the common category in `means of influence > [coercion, persuasion]` gives `coercion | persuasion`. Terms joined only by `|` form one group if none is a list, even when a term carries `?` (Section 9.5). Use `<>` to express opposition. Spaces around `|` are optional. Quote a literal bar as in `"A|B"`.

#### Parts and attributes

`bird : wing` identifies a part and leaves other parts unspecified. In `bird := wing #classification`, `wing` is an attribute of the bird and `classification` is a tag on the statement (Section 7.2). `:=` also accepts applications and lists on the right. Keep each assignment separately.

#### Similarity and mapping

`father ~ son` expresses similarity between father and son. Mitema preserves the written order in `(A ~ B)` and `(B ~ A)` without deciding whether they mean the same thing. A chain such as `A ~ B ~ C` relates adjacent pairs only. It leaves the similarity of A and C open. The mapping operator `~>` specifies a direction and is read as a single symbol even without spaces, as in `A~>B`. Quote a name containing `~`, as in `"A~B"`.

#### Semantic association and symbolism

Use `A -> B` when A means B in context or brings B to mind. The arrow does not imply time order. In `Removing the cloak -> Victory --Sun`, the traveler taking off his cloak means victory for the Sun under the rules of the contest.

Symbolism is a kind of semantic association. Use `->` by default. Use `=>` when the term on the left serves as a motif representing the concept on the right. In `Sun => persuasion`, the Sun’s actions symbolize persuasion in the fable.

`x=>` denies only the symbolic role. `x->` denies the semantic link itself. Given the same context and scope of application, `A -> B` and `A x=> B` can both hold, but `A => B` and `A x-> B` cannot. The parser preserves the operator as written. It generates no additional `A -> B` row for `A => B`.

### 4.2 Synonymy and descriptions

Skip horizontal whitespace after `=`. A leading `[` introduces a synonym list. Anything else starts a description. Definitions themselves take no polarity, uncertainty or prediction markers (Section 4.5).

```text
cloak = [clothing.mantle]
cloak = a loose outer garment
```

#### Synonym lists

Enclose one or more comma-separated names or paths in brackets. Each item is a synonym of the left term. Line breaks and annotations follow the rules for right-hand lists in relations. `A=[B]` defines a synonym. `A=[B]=>C` is a labeled transformation.

Synonymy is reflexive, symmetric, and transitive. Each name is synonymous with itself, and `A = [B]` implies `B = [A]`. Names in the same list are synonyms of one another, so `A = [B, C]` implies `B = [C]`. Separate definitions `A = [B]` and `B = [C]` also imply `A = [C]`. Synonyms can be used interchangeably when referring to a concept.

Applications may use metadata or other criteria to select definitions and derive synonym relationships from those definitions alone.

Preserve the names and definitions as written. Derived relationships need not be stored as additional statements. Each synonym has its own description and does not inherit descriptions from other synonyms.

#### Descriptions

A description must be nonempty. Trim surrounding horizontal whitespace and keep the remaining text verbatim. An initial double-quoted passage can include `#`, `--` and line breaks and requires a closing quote. Outside it, stop at a scope of application marker, annotation, line break or end of input. The quotes in `X = "A"` and parentheses in `X = (A -> B)` are part of the description.

#### Repeated definitions

Within the same world, realm, theme and full section path, a new description with the same left term and scope of application replaces the previous description and its metadata and annotations. Keep only the last description in the parsed result and saved source. Process files in input order. Ignore emphasis and annotations when matching left terms. Other scopes and each `define` body are independent. Keep all synonym definitions and relations, including duplicates.

### 4.3 Enumerating relations

When both sides are lists, the relation covers every pairing of a left element with a right element. `[A, B] -> [C, D]` gives four pairs, A with C, A with D, B with C, and B with D. A relation involving a combination as a whole does not imply the same relation for each component.

`A -> []` records zero associations. It expresses neither negation nor uncertainty. Omitting the right-hand term as in `A ->` is a syntax error.

Only the right side allows `A -> B, C` as shorthand for `A -> [B, C]`. Mixing a bracketed list with shorthand on the same right-hand side is a syntax error. This rules out `A -> [B, C], D`, `A -> *[B, C]*, D` and `A -> B, [C, D]`. A bracketed list cannot end in a comma.

In `F(A -> [B, C], D)`, the comma after `]` separates two arguments, so the call is valid (Section 3.2). See Sections 2.3 and 7.3 for line breaks and list annotations.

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

A leading `?` marks a **prediction target** whose value or state is to be estimated. `closed door =[pull]=> ?open door` predicts the state after an action. The parser records the marker and leaves estimation to the runtime.

Both markers are allowed in the same positions. They attach directly to a term and apply to a whole combination (`?A + B`, `A + B?`). They cannot occur together (`?A?`) or mark a whole list or `??`. In `[?A, B?]`, A is predicted and the relation to B is uncertain. Both links in `A -> ?B -> C` share prediction target B. An unstated relation is undefined.

### 4.6 Juxtaposition

`||` records an ordered pair. For example, a relation can be paired with an explanation of its meaning or a description of how to perform an action.

```text
[[Bicycles]]
[Relations and explanations]
bicycle : pedal || A pedal is part of a bicycle.
bicycle > electric bicycle || An electric bicycle is a kind of bicycle.

[[Clothing]]
cloak = [mantle] || cloak = a garment worn over other clothes

[[Gifts]]
giving(Taro, Hanako, apple) || Taro gave Hanako an apple.
The recipient is unknown. || giving(Taro, ??, apple)

[[Plumbing and electric circuits]]
water flow ~> electric current || Compare flow rates.
Compare what drives the flow. || pressure difference -[drives]-> water flow ~> voltage difference -[drives]-> electric current

[[Tracking a ball]]
[Relations and implementations]
eye -[tracks]-> ?ball || Use a camera to track the ball’s motion.
eye -[tracks]-> ?ball || Read the ball’s coordinates on every frame of the game.
```

Each row is independent and needs no column declaration. `||` implies no relationship or simultaneity. The parser does not execute actions.

Use exactly one unquoted `||` on a single physical line. Trim horizontal whitespace around each cell. One side may be empty. Reject `A || B || C`, `A|||B` and `||`. Ignore `||` in world and realm declarations and notes.

The right cell ends at the first unquoted scope marker `--name`, tag `#name`, note marker `##` or the end of the line. The scope, tags and note apply to the entire pair. In both `A || B #example` and `A || B --morning #example`, the right cell is `B` and the statement carries the tag `example`. A tag in the left cell, as in `A #one || B #two`, is invalid. Quote literal `#` characters as in `"A #one" || "B #two"`.

Either cell retains its structure when the entire cell parses as one of the following forms.

- An external data reference (`resource`).
- A relation statement (`relation`).
- A definition (`definition`). Distinguish a synonym list from a description as in Section 4.2. Inside a `define` body, the right side can also refer to a parameter.
- A standalone application (`application`). Match schemas as in Section 6.2 and retain unresolved calls with their arguments.
- A mapping without a block (`mapping`, Section 5). A mapping can pair two terms (`A ~> B`) or two relations (`A -> B ~> C -> D`).

Schema declaration headers such as `define F(X)` and `define F(X) like G` remain text. Both `define(X)` and `"define F"(X)` are applications.

Other content is text (`text`, an empty string for a blank). Do not interpolate references embedded in text such as `Listen to <North Wind>`. Double quotes around the whole cell force text, as in `"cloak = [mantle]"`, `"F(X)"`, `"water flow ~> electric current"` or `"A || B"`. Double embedded quotes as in quoted names. A malformed expression can therefore become text.

Mixing the two enumeration forms in Section 4.3 is a syntax error in either cell. To keep such an example as text, quote the entire cell as in `"A -> [B, C], D" || example`.

Emit one Statement for the built-in `||` schema with two ordered Elements. Do not expand embedded expressions into separate statements. Descriptions inside cells do not participate in the replacement rule in Section 4.2.

## 5. Mappings

The mapping operator `~>` stands between two terms or two relation expressions. The source is on the left and the target on the right.

### 5.1 Mapping terms

```text
ascent from the cave ~> intellectual ascent of the soul {
    cave ~> visible world
    outside the cave ~> intelligible world
    Sun ~> Form of the Good
}
```

Write `A ~> B` to map terms both inside and outside a block. A standalone `A -> B` is invalid as a mapping detail. In `A -> B ~> C -> D`, both `->` operators express semantic associations (Section 5.2). A detail cannot have its own block. Omit the block when no details are needed.

### 5.2 Mapping relations

```text
prisoner -[takes for reality]-> shadow ~> person guided by the senses -[takes for reality]-> appearance
```

A mapping between relations can stand alone or appear alongside term pairs inside a term mapping block. Write a single `~>` between the expressions. A mapping between relations cannot have its own block.

```text
Water system ~> Electric circuit {
    Water flow ~> Current
    Pressure difference ~> Voltage
    Pressure difference -[drives]-> Water flow
        ~> Voltage -[drives]-> Current
}
```

## 6. Schema declarations and applications

### 6.1 The signature and body of `define`

Write a **schema declaration** as `define name(parameters)` under a theme or section. The `like` clause and the braced body are independently optional. A declaration has meaning even without an application.

The body can contain comments (Section 2.4), definitions, relations, standalone applications, mappings and juxtapositions. Comments alone can define a schema. The declaration accepts tags and metadata (Section 7).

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

Here `restraints` receives the whole list and `person` receives `prisoner`. A parameter used as a term in the body refers to its argument. A bare arrow label stays literal.

In a definition, only an entire unquoted right side matching a parameter name refers to its value. `things removed = restraints` refers to the first argument. `things removed = [restraints]` records `restraints` as a synonym for `things removed`.

#### Declarations without parameters

Keep `()` in both the declaration and the call even without parameters, as in `define giving on Hanako’s birthday()` and `giving on Hanako’s birthday()`.

#### Model paths with `like`

After the parameter list, write `like` followed by one path to specify a model for an independent schema in the current theme or section.

```text
define giving(giver, recipient, object) like a.b::c.Exchange.giving
define donation(donor, recipient, gift) like giving {
    donor -[supports]-> recipient
}
```

The path must end with a schema name. `like giving` refers to a schema in the current world and realm. For a qualified model, write the theme, any section names and the schema name in order (Section 1.3). `like a.b::c` is invalid because the schema name is missing. The parser never supplies the declaration name.

The model need not be loaded. The declaration inherits neither parameters nor body. Match calls against the declaration’s own signature, which may differ in parameter count and names. `like` is a keyword only immediately after the parameter list.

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

Section 2.4 covers comments. Write metadata directly above its target (Section 7.4). Place tags and notes as follows.

| Target | Placement of `#tag` and `## note` |
|---|---|
| World or realm | Immediately below the declaration |
| Theme, section, ordinary statement (including a juxtaposition as a whole) or mapping detail | Inline or immediately below |
| Entire mapping block | Immediately below `{` |
| `define` declaration | Tags only. Immediately below `{` with a body, inline or immediately below the signature otherwise |
| Metadata itself | Inline only |
| Right-hand list item or synonym | After the item or its separating comma (Section 7.3) |

### 7.1 Descriptions in annotations

Join consecutive `##` lines, including an inline first line, with `\n` into one `note`. A bare `##` contributes an empty line. A real blank line ends attachment. Tag-only lines contribute no text.

A `##` note on a `define` declaration is a syntax error, even after tags or with no text. Statements inside the body can have notes.

```text
define release(restraints, person) {
  #story
  Free the person by removing the restraints.

    things removed = restraints  ## Ankle and neck chains can be passed together.
    person freed = person
}
```

The declaration’s `tags` are `["story"]`. Its `note` contains the comment directly inside `define`. The inline `##` belongs to the first definition statement.

### 7.2 Tags and notes

Write `#name` for a tag and `## text` for a note. Either may appear alone. A note can explain an interpretation, justify a choice of operator or add other details. Put all tags for a target before its first `##`. Adding tags on subsequent lines for that target is an error. Separate tags from each other and from `##` with horizontal whitespace.

A tag name contains at least one character and excludes spaces, tabs, line breaks, and `#`. Keep names without the leading `#` in source order, including duplicates. A lone `#`, `# text`, and `#tag text` are invalid.

Skip horizontal whitespace immediately after `##` and retain the rest of the line. Further `#` and `##` are literal. Inside a quoted name or the initial quoted part of a description, `#` starts neither a tag nor a note.

```text
North Wind => coercion  #fable #moral ## The wind tries to force the cloak off regardless of the traveler's wishes.
light => hope || A lighthouse beam appears over the dark sea.  #symbolism ## Seeing the beam, the sailors believe rescue is possible and start rowing again.
```

The `#symbolism` tag and `##` note on the second line apply to the entire pair.

A tag cannot serve as a term. `bird := #wing` is invalid because the right-hand term is missing. Enclose a name containing `#` in double quotes, as in `bird := "#wing"`.

### 7.3 Annotation placement

For ordinary statements, use the order **metadata → statement → tags → notes**. Only the statement is required. Consecutive lines of tags and notes attach to the same target regardless of indentation.

```text
@source(aesop)
North Wind => coercion  #fable
#symbol
## The North Wind tries to force the traveler to remove his cloak.
##
## The harder the wind blows, the tighter the traveler holds it.
```

Here the bare `##` inserts a blank line in `note`. Standalone tags and notes after a real blank line retain their content and position without attaching to either neighboring statement.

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

In a right-hand relation list or a synonym list, tags and notes following an item or a comma belong to the preceding item. They cannot immediately follow `[`. After a `]` that ends the statement they apply to the whole statement.

Neither brace accepts trailing tags or notes, even after `--name`. Tags and notes immediately below `}` are also invalid.

### 7.4 Metadata

Place `@name` or `@name(value)` immediately above its target, one entry per line. The name must immediately follow `@`. If a value is present, `(` must immediately follow the name. The name and value each consist of one identifier. Omit the parentheses when there is no value. Empty parentheses as in `@name()` are invalid.

Metadata can attach to themes, sections, schema declarations, statements (including juxtapositions) and mapping details. Users determine its meaning and any uniqueness constraints. Preserve source order. No blank lines, standalone tags or notes may interrupt the sequence or separate it from its target. Metadata without a target and bare names as statements are invalid.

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

Across all inputs, at most one occurrence of a theme within a world and realm, or of a full section path within a theme, may carry metadata, tags or notes. That occurrence may carry multiple items and need not be the first. A second annotated heading is invalid even if the kinds differ or the contents match. This restriction excludes statements and declarations in the body.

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
| `IDENT` | An unquoted name of one or more words (Section 2.1), excluding `#` and the path separators `.` and `::` |
| `QUOTED_IDENT` | A nonempty, single-line name in double quotes (Section 2.1) |
| `DEFINITION_TEXT` | A nonempty description after `=`. It cannot start with `[`. Outside the initial quoted passage, stop before the `--` marker, an annotation or the end of the line. |
| `COMMENT` | One comment paragraph (Section 2.4), excluding its final line break |
| `CELL` | Nonempty contents of one side of a juxtaposition, excluding unquoted `#` characters (Section 4.6) |
| `ANNOTATION` | One or more tags with an optional `##` note, or a `##` note alone, excluding the line break (Section 7.2) |
| `TAGS` | An `ANNOTATION` consisting only of tags, without `##` |
| `WORLD_HEADER` | A line with `----` and an optional world name (Section 1.1) |
| `REALM_HEADER` | The content of a line with `===` and an optional realm name (Section 1.1) |
| `NL` | The end of a logical line. Line breaks within the initial quoted part of `DEFINITION_TEXT` are part of that token. |
| `EOF` | End of input |

### 8.1 Worlds, realms and blocks

```ebnf
file       ::= { NL | comment | open_decl } { theme } { realm } { world } EOF ;
world      ::= WORLD_HEADER NL notes { NL | comment } { realm } ;
realm      ::= REALM_HEADER NL notes { NL | comment | open_decl } { theme } ;
open_decl  ::= "open" name "." name [ "as" name ] [ ANNOTATION ] NL ;
theme      ::= { metadata_line } "[[" name "]]" [ ANNOTATION ] NL notes
               { body_line } { section } ;
section    ::= { metadata_line } "[" dotted_name "]" [ ANNOTATION ] NL notes
               { body_line } ;
body_line  ::= spacer | comment | { metadata_line } ( define_decl | entry_end ) ;
comment    ::= COMMENT NL ;

define_decl  ::= "define" name "(" [ parameter { "," parameter } ] ")"
                 [ "like" model_path ] ( [ TAGS ] NL { TAGS NL } | define_body NL ) ;
define_body  ::= "{" NL { TAGS NL }
                 { spacer | comment | entry_line } "}" ;
parameter    ::= marked_name [ "=" synonym | edge marked_name { edge marked_name } ] ;
entry_line   ::= { metadata_line } entry_end ;
entry_end    ::= ( entry ending | term "~>" term map_block [ scope_of_application ] NL ) ;

spacer        ::= [ ANNOTATION ] NL ;
ending        ::= [ ANNOTATION ] NL notes ;
notes         ::= { ANNOTATION NL } ;
metadata_line ::= "@" name [ "(" name ")" ] [ ANNOTATION ] NL ;
```

A world or realm may have an empty body. Sections 7.1–7.3 govern attachment of `notes` and blank lines. Section 7.4 governs metadata whitespace.

Apply Section 7.1 to the full run of tags and annotations attached to a declaration. A `##` attached to `define` cannot be parsed as a standalone `spacer`.

### 8.2 Statements and relation expressions

```ebnf
entry      ::= ( definition | relation_statement | mapping | call_statement | juxtaposition ) [ scope_of_application ] ;
scope_of_application ::= "--" name ;
juxtaposition ::= CELL "||" [ CELL ] | "||" CELL ;
relation_statement ::= relation | emphasis relation emphasis ;
definition ::= term "=" ( synonym | DEFINITION_TEXT ) ;
synonym    ::= "[" list_space synonym_item { "," item_gap synonym_item } "]" ;
synonym_item ::= path item_gap ;
mapping    ::= term "~>" term | relation "~>" relation ;
map_block  ::= "{" NL notes { spacer | comment | map_line } "}" ;
map_line   ::= { metadata_line } mapping [ scope_of_application ] ending ;

relation   ::= left_term edge ( marked_right_list | relation_item { "," relation_item } )
             | chain ;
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
argument_value ::= term | uncertain_argument
                 | "(" term "=" synonym ")" | single_edge | chain ;
```

A comma enumerates the right side in `A -> B, C` and separates arguments in `F(A -> B, C)` (Section 3.2). Relation patterns in formal parameters also allow a separate operator and label per link (Section 6.2).

### 8.3 Terms and lists

```ebnf
name        ::= IDENT | QUOTED_IDENT ;
model_path  ::= dotted_name | name [ "." name ] "::" name "." dotted_name ;
path        ::= [ name [ "." name ] "::" ] dotted_name ;
dotted_name ::= name { "." name } ;
atom        ::= path | non_path ;
non_path    ::= resource | application | relation_term | group ;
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
predictable ::= marked_name | non_path | emphasis non_path emphasis
              | factor join factor { join factor } | emphasis plain_sum emphasis ;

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

A prefix `?` (prediction) or suffix `?` (uncertainty) must touch its term. In direct arguments, neither marker is allowed on a path alone or on items of a list. Section 7.3 covers line breaks and annotations in `right_list`.

## 9. Data model

Mitema uses two logical tables. `Declaration` records scopes and schemas. `Statement` records applications in those scopes. For example, a call to schema 5 in section 2 has `owner_id = 2` and `schema_id = 5`.

`Declaration` and `Statement` store `elements` as recursive lists preserving order and duplicates. There is no separate Element table. A `Declaration` table may cover all worlds or one world. Physical partitioning is implementation specific.

Statements and applications do not inherit metadata, tags or notes from headings.

### 9.1 Declaration rows for the hierarchy

Identify a heading by `world`, `realm`, `theme` and `section`. Use `TOP_LEVEL` (`"__top_level__"`) for inapplicable levels in the first three columns. This covers all three for built-ins, `realm` and `theme` for world rows, and `theme` for realm rows. Unnamed worlds and realms use `""`.

In those three columns only, prefix literal names starting with `__top_level__` with one more copy of the constant. `__top_level` is an ordinary name. Use decoded names directly in `name` and in `section`, the path relative to the theme. Use `[]` outside sections. In Go, use `mitema.TopLevel` for the constant and `mitema.ScopeName(name)` to compare a literal name with these three columns.

Store one row per world name and one per (world, realm) pair, including unnamed scopes and scopes without themes. Across repeated declarations and files, append tags in input order and join nonempty `note` values with `\n\n`.

Store one row per distinct theme and explicitly opened section, including empty ones. Take `metadata`, `tags` and `note` from a single occurrence (Section 7.5). Default `metadata` and `tags` to `[]` and `note` to `""`.

| Heading | world | realm | theme | section |
|---|---|---|---|---|
| `[[T]]` | W | R | T | `[]` |
| `[A]` | W | R | T | `["A"]` |
| `[A.B.C]` | W | R | T | `["A", "B", "C"]` |
| `["A.B"]` | W | R | T | `["A.B"]` |
| `[__top_level__]` | W | R | T | `["__top_level__"]` |

### 9.2 Declaration table

| Column | Type | Meaning |
|---|---|---|
| `id` | ID | Unique row identifier within the table, independent of user-supplied `@id` metadata |
| `world`, `realm`, `theme` | string | Names of the enclosing levels (Section 9.1) |
| `section` | string[] | Path relative to the theme |
| `kind` | string | `builtin`, `world`, `realm`, `theme`, `section`, `schema` |
| `name` | string | Scope name (`""` if unnamed, final component for sections) or schema name. Built-ins use an operator symbol or `Chain` |
| `elements` | Element[] | Formal parameters in order. Use `[]` for scopes, undeclared schemas and parameterless declarations |
| `metadata` | Metadata[] | Names and optional values, including annotations attached to the metadata itself |
| `tags` | string[] | Tag names without the leading `#` |
| `note` | string | A heading’s `##` annotation, comments directly inside `define` or the meaning of a built-in. Use the empty string for absent notes and unresolved targets |
| `opens` | object[] | Targets and aliases of `open` on a realm, in input order. Omit when empty |
| `like` | object | Model reference. Omit when absent |

Create one `kind = builtin` row per built-in, including `Chain`. The row kind and ID distinguish built-ins from same-named user schemas. For example, the `note` for the built-in `->` describes the semantic link from the left term to the right.

In `like`, expand aliases in `world` and `realm` and default omitted qualifiers to the current values (`""` for unnamed scopes). Use decoded names without `TOP_LEVEL` escaping. Store the model schema name in `name` and the path from theme through sections in `parts`.

- Keep an explicit location even if the model is unloaded. `like Gifts.giving` yields `["Gifts"]` in `parts`.
- For a bare name, consider all effective declarations of that name in the same world and realm after replacement. Use the path if there is exactly one location. Use `[]` for no candidates or multiple locations. The derived schema’s parameters do not narrow the candidates.

#### Resolving named applications

Apply Section 6 across all inputs and create one `kind = schema` row per effective signature. Calls before the declaration, nested calls and label calls all reference the selected ID. A `like` path alone creates no row.

Unresolved applications share a separate row per target world, realm and name. Set `kind = schema`, `theme = TOP_LEVEL` and `section = []`. Never infer parameters from arguments.

#### Signatures and bodies

For a user schema, the length of `elements` counts direct parameters. `define analogy(X => Y, Z)` binds three names but has length 2.

Body statements use the declaration’s ID as `owner_id` and produce no duplicate rows in the enclosing scope. Notes on expressions and metadata stay with those items. A body containing only comments produces no `Statement` rows (Section 2.4).

### 9.3 Statement table

| Column | Type | Meaning |
|---|---|---|
| `id` | ID | Unique row identifier within the table, independent of user-supplied `@id` metadata |
| `schema_id` | ID | Target schema ID, including undefined targets |
| `owner_id` | ID | Declaration ID of the owning theme, section or schema |
| `depth` | integer | Depth relative to the declaration identified by `owner_id`. Direct children have depth 0 |
| `scope_of_application` | string | Name following `--`. Omitted in JSON when the scope of application is unspecified |
| `elements` | Element[] | Actual arguments in source order |
| `emphasis` | integer | Explicit emphasis on an entire relation statement or standalone application (0–5, default 0) |
| `metadata` | Metadata[] | Names and optional values, including annotations attached to the metadata itself |
| `tags` | string[] | Tag names without the leading `#` |
| `note` | string | Note with line breaks preserved. Defaults to the empty string. |

Binary operators take the left and right terms in order in `elements`. The right side of `=` is a description (`text`), a synonym list (`list`) or a parameter reference in a declaration body (`parameter`).

The labeled forms `-[label]->`, `=[label]=>`, `x-[label]->` and `x=[label]=>` refer to `-->`, `==>`, `x-->` and `x==>` respectively. Store the label as the third element of a `Statement` or in the corresponding operator’s `label` within a nested relation (Section 10.2).

Affirmative and negative forms have distinct `schema_id` values. Keep both rows if both occur. An unstated relation generates no row. A `?` marks the term and leaves the operator unchanged (Section 9.4).

The built-in `~>` declares three parameters for the source, target and mapping details. Without a block, supply only two arguments. A block adds a third argument, a `list` of references to child rows in source order. An empty block gives an empty list.

Store one row per detail in source order after the parent, with the same `owner_id` and `schema_id`. Each row holds two terms or two relations.

#### Depth relative to the owner

For both `Statement` and `Comment`, `depth` starts at 0 directly inside the owner and increases by 1 on entering a mapping block. The parent mapping has depth 0. Details and comments inside the block have depth 1. Indentation, heading levels and reopening a heading do not affect depth. Always emit `depth` in JSON, including zero.

A `define` declaration owns its body, so expressions directly inside it start at depth 0. The links and the `Chain` row produced by expanding a chain retain the original expression’s depth.

#### Comment

The `statements` array contains `Statement` and `Comment` objects in source order. Each `Comment` has four required fields, `type: "comment"`, `owner_id`, `depth` and `text`. The text is one paragraph as defined in Section 2.4. Comments have no `id` or `schema_id`. They do not consume statement IDs or serve as reference targets.

Set `owner_id` to the declaration ID of the innermost open section, theme, realm or world. At the start of a file, use the unnamed realm of the unnamed world. Preserve this owner even when a named world or realm follows.

Inside a mapping block, use the parent statement’s `owner_id` and interleave comments with the details in source order. For mappings inside `define`, this is the schema declaration’s ID. Comments contribute neither mapping details nor chain links.

### 9.4 Recursive elements

An Element has no scope of its own. Expressions nested in arguments, parenthesized relations, mappings and juxtaposition cells stay inline, even when they form chains. They generate no separate statements or `Chain` rows.

| `type` | Information retained |
|---|---|
| `name`, `text`, `parameter` | Name or original text in `value` |
| `resource` | Decoded key without angle brackets or quotes in `value` |
| `list` | Items in source order in `elements` |
| `path` | Scope and path components in `path` (Section 10.2) |
| `application`, `definition` | Target in `schema` and `schema_id`, arguments or both sides of a definition in `elements` |
| `mapping` | A mapping in a juxtaposition cell. `schema` is `~>` and `schema_id` refers to its built-in declaration. `elements` holds two terms or two `relation` elements, source first and target second |
| `relation` | First operator in `schema` and `schema_id`, terms in `elements`, operators and labels in `operators`, all in source order |
| `relation_term` | One `relation` in `elements`. The wrapper has no schema ID |
| `statement` | ID of the referenced row in the same Statement table in `statement_id` |
| `unknown` | One occurrence of `??`. See Section 9.5 for sharing in chains |

Represent `+` and `-` as binary applications of the Combination and Privation schemas, respectively (`type` is `application`). Process parentheses first and fold each level from left to right. For example, `clock - hands + sand` becomes `+(-(clock, hands), sand)`, while `human + (horse - head)` becomes `+(human, -(horse, head))`. This preserves source order without changing the semantic reordering rules in Section 3.1.

Keep emphasis, tags and notes on the element where they occur. Set `uncertainty` to `"prediction"` for a prefix `?` and `"uncertain"` for a suffix. Omit it for unmarked items. Lists have no fixed capacity.

Store a keyword argument’s name in `keyword` on the value Element. Omit it for positional arguments. Preserve argument order after matching.

### 9.5 Preserving enumerations and expanding chains

#### Enumerations

An enumeration denotes all pairs (Section 4.3). Only pairs containing an item with a trailing `?` are uncertain. Store a standalone binary relation in one row with one Element per list. If either side is an empty list, keep the syntax tree but emit no row.

Statement notes and metadata apply once to the whole relation. List and item annotations and emphasis stay on their elements. In `cave : *****[rock wall, entrance]*****`, `emphasis` is 5 on the list and 0 on the statement.

#### Chains

Expand an ordinary chain into adjacent pairs. Keep a leading list on the first link only. After the link rows, emit one Statement for the built-in `Chain` schema with the same owner. Its variadic parameter represents the ordered links. Its `elements` reference the emitted rows from left to right. Omit links with empty lists and emit no `Chain` if no links remain.

Each link references its own operator. Store whole-chain metadata, tags and notes only on `Chain`. Record the emphasis and scope of application on each link and on the `Chain` row. An explicit `Chain(...)` call follows ordinary name resolution.

When every operator is `|` and no term is a list, group all terms in one `|` row and omit the `Chain` row. Each of `A | B? | C` and `A | ?B | C` forms one row with three arguments. The second argument retains its uncertainty or prediction marker, respectively. `[A, B] | C | D` follows ordinary chain expansion.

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
- Each link shares its right term with the next link’s left term. Rows 101 and 102 share one `??`. Rows 104 and 105 contain separate occurrences. In `A -> ?? -> ?? -> B`, the two intermediate terms are distinct by position. There is no separate `unknown_id`.

#### Reconstructing source

When reconstructing source from JSON, the original order of declarations relative to statements need not be preserved. Within each theme or section, we recommend emitting `define` declarations before the expressions and comments directly under that heading.

After merging repeated headings, read rows with the same `owner_id` in source order. Follow mapping details and chain links in reference order from their parent, skipping the referenced rows as independent statements. Preserve each `Comment`’s `depth` and position relative to expressions. A comment immediately before a mapping block’s closing brace has `depth: 1`. One immediately after it has `depth: 0`.

Equivalent enumerations may be grouped into lists if this preserves chain order, shared terms, duplicates, comment placement, annotation and metadata ownership, and the distinctions among affirmation, negation, uncertainty and prediction.

## 10. JSON representation

### 10.1 Tables and columns

The JSON root is `Tables`. Read the TypeScript blocks as one module. A `?` marks an optional key.

```typescript
export interface Tables {
  declarations: Declaration[];
  statements: (Statement | Comment)[];
}

export interface Comment {
  type: "comment";
  owner_id: ID;
  depth: number;
  text: string;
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
  depth: number;
  scope_of_application?: string;
  elements: Element[];
  emphasis: Emphasis;
  metadata: Metadata[];
  tags: string[];
  note: string;
}
```

Use the column names from Section 9 as keys. Include every key without a `?`. Object key order is immaterial. Arrays preserve order and duplicates. Encode empty strings as `""` and empty lists as `[]`.

IDs are positive integers scoped to the target table in the same document. Resolve `owner_id` and `schema_id` against `declarations` and `statement_id` against `Statement` objects in `statements` by `id`. IDs are independent of array indices. Forward references are allowed.

In Go, marshal the entire `Tables` value from `file.Tables()` or `mitema.BuildTables` ([example](parser/README.md#json-interchange)).

### 10.2 Elements and metadata

#### Element types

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
  | MappingElement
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

export interface MappingElement extends ExpressionElement {
  type: "mapping";
  schema: "~>";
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

The defaults for `emphasis`, `uncertainty`, `tags` and `note` are `0`, unmarked, `[]` and `""`, respectively.

In a `relation`, each entry of `operators` gives the `kind` and optional `label` for one adjacent pair of terms. Omit `label` when absent. Store a name as a string and a call as an `application`. `=[F]=>` has the string label `"F"`, while `=[F()]=>` has a zero-argument `application` with `elements: []`.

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
