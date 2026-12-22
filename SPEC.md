# Mitema syntax specification

[日本語](SPEC.ja.md)

Mitema is a compact language for describing relationships between concepts. Readers can draw on the meanings of individual words and the connections between them to infer what a text conveys.

A syntactically valid statement can be meaningless. Mitema preserves what was written. Readers decide whether it makes sense and whether two expressions mean the same thing.

## 1. File structure

Organize statements by **Space → Realm → Theme → Section**. A space groups realms. A realm is a namespace for themes. Write definitions and relations directly under a theme or group related statements in sections.

Space and realm declarations are both optional. A theme declaration (`[[name]]`) is required before writing any statement or schema declaration or opening a section.

```text
---- Fables
=== Aesop’s Fables
[[The North Wind and the Sun]]
cloak = the garment the traveler is wearing

[Contest]
North Wind -[blows at]-> traveler

[Moral]
Sun => persuasion
```

### 1.1 Space and realm declarations

At the start of a line, `----` opens a space and `===` opens a realm in the current space. Both may be reopened. Every file begins in the unnamed realm of the unnamed space. An existing file starting with `=== Aesop’s Fables` therefore selects that realm in the unnamed space.

Opening a space always resets the realm to the unnamed realm. A bare `----` opens the unnamed space. A bare `===` opens the unnamed realm of the current space. Both declarations close the active theme and section. Select a theme with `[[name]]` before writing further statements.

Horizontal whitespace may precede either marker. Separate an optional name from its marker with one or more spaces or tabs. Trim leading and trailing horizontal whitespace from the rest of the line. Internal whitespace, `#`, quotes, and operators are literal. Line continuation does not apply. Doc comments may immediately follow either declaration (Section 7.1). Blank lines, annotations, and metadata for the next theme are also allowed before the theme.

### 1.2 Themes and sections

On a line of its own, `[[name]]` opens a theme and `[name]` opens a section within the current theme. Both require a name. `[[]]` and a line consisting of `[]` are invalid.

A section stays open until the next section, theme, realm, or space begins. Reopening `[[name]]` in the same space and realm returns to the body of that theme, outside any section. Reopening a section under the same theme appends to that section.

Across files, merge same-named themes only when both space and realm names match. Unnamed levels match other unnamed levels at the same position.

A theme or section may be reopened any number of times. All metadata, tags, annotations, and doc comments for that theme or section must accompany a single occurrence of its heading (Section 7.5).

`[Cave.Ascent]` opens the section `Ascent` under `Cave`. Quote each part of a path separately, as in `["Cave"."Ascent"]`. To use a path as a term, omit the brackets, as in `Cave.Ascent ~> Perception.Change`.

**The same name denotes the same concept.** Readers can consider different aspects of that concept together across spaces, realms, themes, sections, and files. Section 2.1 defines when names are identical.

Scope belongs to entries. Mitema does not track membership for individual identifiers. Qualifying a name with its location preserves the identity of the concept.

In a reference path, `/` separates the realm from the theme. A path without `/` starts with the theme in the current space and realm. A single name such as `traveler` still denotes a concept.

| Path | Space | Realm | Theme |
|---|---|---|---|
| `Fables.Aesop/Wind and Sun.Contest.traveler` | Fables | Aesop | Wind and Sun |
| `Aesop/Wind and Sun.Contest.traveler` | current space | Aesop | Wind and Sun |
| `Wind and Sun.Contest.traveler` | current space | current realm | Wind and Sun |

Write either a realm or `space.realm` before `/` and a theme immediately after it. Quote literal slashes in names, as in `"A/B"`. Section headings such as `[A.B]` remain relative to the current theme and cannot specify a namespace. Application names remain simple names.

Within the same space and realm, write `A.B.C` to refer to a term `C` in section `[B]` under theme `[[A]]`, even across files. For example, suppose `fable.mitema` contains this relation.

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

## 2. Lexical rules and lines

### 2.1 Names

Identifiers name concepts, labels, and other elements. They can include Japanese characters. Write multiword names directly, as in `North Wind -[blows at]-> weary traveler`. Consecutive unquoted words on the same logical line form one name. Each run of spaces or tabs between words becomes a single space.

Use double quotes around the entire name to include syntax symbols or preserve whitespace. For example, `North  Wind` and `"North Wind"` denote the same name, while `"North  Wind"` preserves both spaces and denotes a different name. A quoted name must be nonempty and fit on one line. A pair of double quotes `""` inside a quoted name represents one literal `"`. For example, `"the ""shadow"" on the wall"` denotes the name `the "shadow" on the wall`.

Quote a name when it would otherwise start a negated statement or a schema declaration, as in `"not" = negation`. In `North Wind not -> cold air`, the word `not` immediately before the relation operator negates the relation. In `do not enter -> warning sign`, the whole phrase `do not enter` is a name. Since `map` is an ordinary word, the middle term of `A -> B map C -> D` is `B map C`. Use `~>` to map relations.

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

The same rule applies to unquoted descriptions. Line continuation is disabled inside quoted identifiers, initial quoted passages in descriptions, annotations, and doc comments.

## 3. Terms

### 3.1 Lists, combinations, and privation

`+` expresses combination. `[house, garden]` lists the house and garden individually. `house + garden` combines them into a single term. List order and repetitions matter. `ball -> [red, black, black, red, red]` records five items in that order. Reordering a combination preserves its meaning. The parser retains source order in both forms. In a combination, the number of occurrences of each element matters. For example, `A + A + B` and `A + B` are distinct terms.

`-` expresses privation. The single term `clock - hands + sand` describes a clock with sand and no hands. The operators `+` and `-` have equal precedence. Each applies to the name, application, nominalized relation, or parenthesized combination immediately following it. The first component is always positive. Unary `-` is invalid.

Keep each sign with its component when reordering. For example, `clock - hands + sand` and `clock + sand - hands` mean the same thing. In `clock + hands - hands`, the presence and absence of hands are both recorded without cancellation. In `clock - hands => time standing still`, the clock without hands is a symbol. In `clock not -> hands`, `not` negates the relation.

Enclose a combination in parentheses to use it as one component. In `human + (horse - head)`, the horse lacks a head. Groups can nest. The parser preserves the grouping and each sign. In `clock - hands : hands`, it keeps `clock - hands` on the left and `hands` on the right. Whether they contradict each other is a matter of interpretation.

`A-B->C` reads as `A - B -> C`. The parser recognizes `->`, `-->`, and `-[` before a single `-`. Quote names containing a hyphen, as in `"A-B"`.

Enclose a list in square brackets and separate its elements with commas. An empty list `[]` is valid in a term position. A list cannot itself be an element of another list.

### 3.2 Schemas and applications

In Mitema, a **schema** represents meaning through elements and their relationships. A schema can be as abstract as the general pattern of giving or as concrete as a single gift given on a particular day. A **role** describes what an element means within a schema.

An **application** supplies arguments to a name. The more specific structure that results from applying a schema is itself a schema. Expressions written with operators also represent schemas. In the second line below, for example, `=>` links the act of giving to the affection it symbolizes.

In cognitive semantics, a **frame** refers to the background knowledge a description evokes. For example, a reader might think of the custom of giving a gift in return, even though the first line below says nothing about whether the recipient reciprocates.

```text
giving(Taro, Hanako, apple)
giving(Taro, Hanako, apple) => affection
witness(Jiro, giving(Taro, Hanako, apple))
```

The three roles in the `giving` schema are the giver, the recipient, and the gift, in that order. In the first line, Taro, Hanako, and the apple fill those roles respectively. Swapping the first two arguments reverses who gives and who receives.

Mitema specifies no return value for an application. The entire application serves as one term. In the second line, the act of giving symbolizes affection. In the third, that act is what Jiro witnesses.

Schemas can also express a role in `prisoner(Alex)`, a property in `cold(North Wind)`, or an arrangement in `projection(fire, puppet, wall)`. A schema declaration using `define` can describe roles and their relationships explicitly (Section 6). Without a declaration, readers use the name, arguments, and context to interpret the application.

In the syntax, a **formal parameter** in a declaration specifies how to receive an **actual argument** written in an application. The parser preserves the application name and the arguments in source order.

An application can stand alone as a statement, as in `prisoner(Alex)`, or serve as a term in a relation, as in `prisoner(Alex) -[sees]-> shadow`. Both forms work without a declaration. Use `A()` for a call with no arguments. An unnamed argument list such as `(A, B)` and a call written with square brackets such as `A[...]` are invalid.

Arguments can be names, lists, applications, combinations, relation expressions, or definition expressions with synonym lists. A `?` immediately after an argument name marks that argument as uncertain, as in `projection(fire, puppet?, wall)`. A direct argument can carry `?` on a single name, an application, a nominalized relation, or a combination.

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
prisoner -[freed by]-> puppet carrier?  ## It is uncertain whether the puppet carrier freed the prisoner.
prisoner -[freed by]-> ??                 ## Someone freed the prisoner. Their identity is unknown.
```

`??` leaves the status of the relation intact. Each occurrence represents an unknown term in its own right. If `??` stands for the person who freed the prisoner and another `??` stands for the person who led the prisoner outside, the two people may or may not be the same.

`Taro not -[meets]-> ??` means there is an unidentified person Taro did not meet. The negation applies to meeting that person. Taro may have met other people.

A single `??` in the middle of a chain represents one unknown term shared by both adjacent links.

```text
Taro -[meets]-> ?? -[meets]-> Hanako
```

The person Taro met also met Hanako. The parser keeps both links in one chain. In the following two statements, the two occurrences of `??` may or may not refer to the same person.

```text
Taro -[meets]-> ??
?? -[meets]-> Hanako
```

`??` can occur on either side of a relation or as a list item. It cannot be a direct argument of an application, a component joined by `+` or `-`, or a name in a position such as an arrow label. In unquoted term syntax, two consecutive question marks form a single token. `liberator??` and `???` are invalid. `"??"` is a two-character name. In descriptions and annotations, `??` is literal text.

### 3.5 Nominalization

Enclose a relation in parentheses to use it as a single term without asserting that the relation holds. The following statement records Taro’s denial. It leaves open whether Taro stole the jewel.

```text
Taro -[denies]-> (Taro -[steals]-> jewel)
```

Here, `jewel` remains the right term of the nominalized relation. The inner relation produces no separate statement.

A nominalized relation can appear on either side of a relation, in a list, as an argument, or within a combination. Nominalizations can nest. A bare `(A -> B)` cannot stand alone as a statement.

A nominalized relation remains one term even when it contains a list. In the following statement, the right side of the “believes” arrow is a single term.

```text
Taro -[believes]-> (A -> [B, C])
```

Depending on context, a reader may interpret this as Taro believing both of the following. Mitema does not expand the original statement into these two statements.

```text
Taro -[believes]-> (A -> B)
Taro -[believes]-> (A -> C)
```

`claim(A -> B)` passes a relation expression. `claim((A -> B))` passes one nominalized term. At runtime, the argument can be resolved within the call. Neither form registers the inner relation as a separate statement in the enclosing scope. When reading the file, an anonymous expression cannot be referenced directly from outside the call.

## 4. Definitions and relations

### 4.1 Synonymy and descriptions

A bracketed list of one or more names or paths after `=` makes each element a synonym of the left-hand term. Separate the names with commas. A quoted phrase on its own is a description, including its quotation marks.

```text
cloak = [clothing.mantle]
cloak = a loose outer garment
```

- A right-hand side starting with `[` must consist of a nonempty synonym list. Quote names as in Section 2.1. Line breaks and annotations follow the rules for lists on the right of a relation. `=[label]=>` is a transformation arrow.
- A description must be nonempty. Trim surrounding horizontal whitespace and preserve internal whitespace and punctuation. An initial double-quoted passage can contain `#` and line breaks and requires a closing quote. Outside it, stop at an annotation, the end of the logical line, or the end of input.
- A definition with `=` cannot carry a relation status (Section 4.5).

Names in the same synonym list are also synonyms of one another. For example, `A = [B, C]` implies `B = [C]`. Each synonym has its own description and does not inherit descriptions from other synonyms.

Adding a description for the same left term in the same space, realm, theme, and full section path replaces the previous description and its metadata and annotations. Keep only the last description in the parsed result and saved source. Process files in input order. Ignore emphasis and annotations when matching left terms. Other scopes and each `define` body are independent. Keep all synonym definitions and relations, including duplicates.

For example, in `X = (A -> B)`, the description is the literal text `(A -> B)`, including the parentheses.

### 4.2 Relation operators

Write a relation as `left_term operator right_term`. The table also includes `+` and `-` for building terms (Section 3.1) and `=` for definitions (Section 4.1). In `clock - hands + sand => eternity`, the entire combination `clock - hands + sand` forms the left side of `=>`.

| Operator | Name | Meaning | Example |
|---|---|---|---|
| `=` | Definition | Give a synonym or description. | `shadow = the image a puppet casts on the wall` |
| `:` | Meronymy | The terms on the right are parts of the whole on the left. | `cave : [rock wall, entrance]` |
| `>` | Hyponymy | The general term is on the left and the more specific term on the right. | `clothing > cloak` |
| `:>` | Exemplification | Give the term on the right as an example of the term on the left. | `cloak :> the traveler’s cloak` |
| `<>` | Antonymy | The two terms have opposite meanings. | `light <> darkness` |
| `~` | Similarity | The two terms resemble each other. | `father ~ son` |
| `~>` | Mapping | Map the left side to the right side (Section 5.1). | `blue line on a map ~> river` |
| `\|` | Co-hyponymy | List co-hyponyms without naming their common category. | `coercion \| persuasion` |
| `->` | Association | The term on the left brings the term on the right to mind. | `North Wind -> cold` |
| `=>` | Symbolic relation | The term on the left symbolizes the concept on the right. | `North Wind => coercion`, `Sun => Form of the Good` |
| `:=` | Predication | Assign an attribute or capability to the term on the left. | `prisoner := bound(chains)` |
| `-->`, `-[label]->` | Relationship arrow | Connect two terms in a relationship diagram. | `North Wind -[blows at]-> traveler` |
| `==>`, `=[label]=>` | Transformation | The term on the left becomes the term on the right. | `cloaked traveler =[sunlight]=> traveler without a cloak` |
| `+` | Combination | Add a component to form a single term. | `house + garden` |
| `-` | Privation | Form a term that lacks the specified component. | `clock - hands` |

`means of influence > [coercion, persuasion]` lists two co-hyponyms under a common category. `coercion | persuasion` leaves the category implicit. If every link in a `|` chain is affirmed, the whole sequence forms one group in the same category. Use `<>` for an explicit opposition, as in `light <> darkness`. Spaces around `|` are optional. Quote a name containing `|`, as in `"A|B"`.

`clothing > cloak` classifies a cloak as a kind of clothing. `clothing :> cloak` gives a cloak as an example of clothing. An example can also be an individual item, as in `cloak :> the traveler’s cloak`. A list such as `clothing :> [cloak, shirt]` gives examples without claiming to cover every possibility.

An example need not be typical enough to warrant its own subcategory. An example can later become a category, and a category can serve as an example. Both `>` and `:>` can hold for the same pair.

`father ~ son` expresses similarity between father and son. Mitema preserves the written order in `(A ~ B)` and `(B ~ A)` without deciding whether they mean the same thing. A chain such as `A ~ B ~ C` relates adjacent pairs only. It leaves the similarity of A and C open. The mapping operator `~>` specifies a direction and is read as a single symbol even without spaces, as in `A~>B`. Quote a name containing `~`, as in `"A~B"`.

`dove -> peace` records that a dove brings peace to mind. `dove => peace` records that a dove symbolizes peace in a particular work or design. The `->` operator implies no time order.

Symbolism does not imply association. Someone can understand that the dove stands for peace without thinking of peace when seeing a dove. `dove => peace` and `dove not -> peace` can both hold.

Use `broken clock => attachment to the past` to interpret what a broken clock symbolizes or to find a motif that conveys attachment to the past. In both cases, write the motif on the left and the concept it symbolizes on the right.

`cave : [rock wall, entrance]` identifies the rock wall and the entrance as parts of the cave. The list leaves open whether the cave has other parts. In `cave : wall with shadows`, the words after the colon name a part of the cave.

Use `:=` much like tagging a subject. `bird : wing` identifies a wing as part of a bird. `bird := #wing` tags the bird with `#wing`. `bird := wing` is also valid, though the convention for naming parts is to use `:`.

`subject := attribute` says that the subject has the given attribute or capability in the stated context. The right-hand side can also be an application or a list. Each assignment to the same subject is retained separately.

Read `==>` as the left side becoming the right side. It can express a change over time (`wood ==> ash`) or a conceptual transformation (`specific example ==> general rule`). The subject need not retain its identity through the change.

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

A diagram arrow can carry a name describing the relationship. A transformation arrow can carry a name identifying the event or process that brings about the change. The empty labels `-[]->` and `=[]=>` are equivalent to `-->` and `==>`, respectively. Pair `-[` with `]->` and `=[` with `]=>`. Spaces between an arrow and the terms on either side are optional.

A transformation label can also be an application, as in `prisoner =[unchain(prisoner)]=> freed prisoner`. Arguments follow Section 3.2. Write `unchain()` for a call with no arguments. Without parentheses, `unchain` is a name. A call in a label can match a schema declaration (Section 6).

```text
prisoner =[release]=> freed prisoner =[adjusting to daylight]=> prisoner who sees the Sun
clothing > outerwear > cloak
```

A chain normally relates adjacent terms. The first line describes the prisoner gaining freedom and then becoming able to see the Sun. For chains of co-hyponyms linked by `|`, see Section 4.2.

All links in a chain must use the same kind of operator. All diagram arrows count as one kind, and all transformation arrows count as another. Each arrow can have its own label or omit it. Each link must have a single item on its right. A chain cannot include a right-hand enumeration.

A list at the start of a chain expands only the first link. `[A, B] -> C -> D` gives `A -> C`, `B -> C`, and `C -> D` in that order. The last link occurs once.

### 4.5 Affirmed, negated, and uncertain relations

A relation is affirmed by default. To negate it, put the lowercase word `not` immediately before the operator as a separate word. To leave the relation uncertain, append `?` directly to the name, path, application, nominalized relation, or combination on either or both sides. For `+` and `-`, the uncertainty applies to the relation with the entire combination. Within a list, mark individual items. Neither a whole list nor `??` can take `?`.

Each occurrence keeps its own `?`. In `A? -> B` it marks the left side, in `A -> B?` the right side, and in `A? -> B?` both sides. Adjacent links share their middle term, so `A -> B? -> C` reads as `A -> B?` and `B? -> C`. In `[A?, B] -> C`, only `A? -> C` is uncertain.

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

An unstated relation is undefined. The parser distinguishes this from explicit uncertainty marked by `?`. It retains each occurrence of a relation, even if it is both affirmed and negated.

## 5. Mappings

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

## 6. Schema declarations and applications

### 6.1 The signature and body of `define`

A **schema declaration** with a body normally takes the form `define name(parameters) { ... }`. It names a schema and makes its content explicit. Its body can include definition statements using `=` to record synonyms or descriptions (Section 4.1).

A schema declaration has meaning even without an application. The following declaration describes giving in general. The signature names three roles, and the body describes how they relate.

```text
define giving(giver, recipient, object) {
  giver -[gives]-> object
  recipient -[receives]-> object
}
```

In `giving(Taro, Hanako, apple)` from Section 3.2, the formal parameter `giver` receives the actual argument `Taro`. Both occurrences of `object` in the body refer to the same argument, `apple`.

A declaration can appear directly under a theme or within a section. Its body accepts definitions, relations, standalone applications, `~>` statements, annotations, and metadata, as well as doc comments belonging to the declaration (Section 7.1).

```text
define release(restraints, person) {
  things removed = restraints
  person freed = person
}
bound prisoner =[release([ankle chains, neck chain], prisoner)]=> freed prisoner
```

In the call to `release` on the arrow, `restraints` receives the entire list `[ankle chains, neck chain]` and `person` receives `prisoner`. The two lines of the body describe a single act of release that brings about this change.

Parameter names are in scope within the body of their declaration. In a term, a parameter name refers to the value passed in the call. On the right of a definition, a parameter reference must occupy the entire unquoted right-hand side. For example, `things removed = restraints` refers to the first argument. `things removed = [restraints]` records `restraints` as a synonym for `things removed`.

The next schema describes a single act of giving on Hanako’s birthday. The giver, recipient, and gift are all known, so this example needs no parameters.

```text
define giving on Hanako’s birthday() {
  Taro -[gives]-> apple
  Hanako -[receives]-> apple
}
giving on Hanako’s birthday() => affection
```

When there are no parameters, keep the parentheses in both the signature and the application. The application `giving on Hanako’s birthday()` can stand alone as a statement or serve as a term, as it does above.

After the parameter list, write `like` followed by one path to name a model for an independent schema in the current theme or section. Only declarations with `like` may omit the entire body including the braces.

```text
define giving(giver, recipient, object) like a.b.c
define donation(donor, recipient, gift) like giving {
    donor -[supports]-> recipient
}
```

Model paths follow Section 1. For example, in `like Sociology.Exchange/Gifts.giving`, store the explicit space and realm separately from the path starting at the theme. The model may be in an unloaded file. The declaration inherits neither parameters nor body. Applications match the local signature alone, which may differ from the model in parameter count and names. Only the position immediately after a declaration's parameter list treats `like` as a keyword.

### 6.2 Matching formal parameters and actual arguments

When the name and argument count match, compare formal parameters with actual arguments in source order. Each parameter takes the form of a name, a relation expression, or a definition expression with a synonym list. Parameter names must be unique throughout the signature. A single actual argument can supply values for several roles.

| Signature | How a call matches |
|---|---|
| `define interpret(X => Y, Z)` | In `interpret(cave => visible world, shadow)`, X receives `cave`, Y receives `visible world`, and Z receives `shadow`. A relation must match the order of the links, their operators, labels, and negation. If a label is an application, its arguments must also match. |
| `define takeAsReal(X = [reality itself])` | In `takeAsReal(shadow = [reality itself])`, the lists match in order, comparing each name component by component and X receives the left-hand term `shadow`. |

## 7. Doc comments, annotations, and metadata

### 7.1 Doc comments

Write a single-line doc comment as `"""description"""`. To write a multiline comment, start with `"""` on a line of its own and close with the next `"""` on a line of its own. The text between the delimiters is preserved verbatim, including whitespace and line breaks.

| Placement | What the comment documents |
|---|---|
| Immediately after `----` | That space |
| Immediately after `===` | That realm |
| Immediately after `[[name]]` | That theme |
| Immediately after `[name]` | That section |
| Inside the body of `define` | The enclosing declaration |

**To cite a source or explain a whole section, put a doc comment immediately below its heading.** Leave no blank lines or annotations between a space or realm declaration or heading and its doc comments. Consecutive doc comments attach to the same target.

```text
[[The Social Construction of Reality]]
[Three relationships]
"""See Parts II and III. All three operate simultaneously in society."""
## Activity here includes working with others.
People -[produce through activity]-> Society
People -[experience as an objective reality]-> Society
Society -[shapes through socialization]-> People
```

Here `"""..."""` documents the whole section. The `##` comment attaches only to the first relation.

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

### 7.2 Tags and comments

Write a tag as `#name` and a comment as `## text`. Either can appear alone. When both occur on the same line, put all tags first. Separate tags from one another and from `##` with spaces or tabs. The placement rules below use “annotation” for tags, a comment, or both.

A tag name contains at least one character and excludes spaces, tabs, line breaks, and `#`. Keep names without the leading `#` in source order, including duplicates. A lone `#`, `# text`, and `#tag text` are invalid.

Skip spaces and tabs immediately after `##` and preserve the rest of the line as comment text. Any `#` or `##` in the text is literal. Tags alone have empty comment text. These rules do not apply inside doc comments, quoted identifiers, or initial quoted strings in definitions.

```text
North Wind => coercion  #fable #moral ## See #moral for the contrast with the Sun.
fire + puppet -> shadow  ## Record the fire#shadow connection.
```

The first line has tags `fable` and `moral` and the comment text “See #moral for the contrast with the Sun.” The second line has no tags.

At the start of the right side of `:=`, a `#` immediately followed by one unquoted word forms a single name including the `#`. In `bird := #wing #classification ## A feature of birds`, `#wing` is the right-hand term, `classification` is the statement tag, and `A feature of birds` is the comment text.

### 7.3 Annotation placement

**Tags and comments on a line of their own attach to the target immediately below.** To annotate the heading itself, write `[name] #tag ## note` on one line. To describe the whole section, use a doc comment (Section 7.1).

An end-of-line annotation attaches to the target on that line. An annotation on a line of its own attaches to the target immediately below it. Consecutive annotation lines attach to that target as a group. If a blank line or the end of the space or realm leaves an annotation unattached, its text and position are still preserved. An annotation immediately above a metadata line attaches to the metadata.

```text
North Wind -> [
  gale,   ## The wind blowing at the traveler
  ## It is uncertain whether the traveler felt cold.
  cold?
] ## Applies to the entire enumeration.
```

In a right-hand list, an annotation can go immediately above an item, after the item, or after its separating comma. An end-of-line annotation cannot immediately follow the opening `[` of a right-hand list or the opening `{` of a `~>` or `define` block. A standalone annotation line cannot appear immediately before a closing `]` or `}` or immediately before a separating comma in a right-hand list. An annotation at the end of a line where a closing delimiter completes a statement attaches to the whole statement.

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
@source(aesop)
North Wind -[blows at]-> traveler
```

`@id(contest)` belongs to the section. `@focus(goal)` and the first `@source(aesop)` belong to the definition of the winning condition. `@id(north_wind)` and the second `@source(aesop)` belong to the relation below them. Child entries do not inherit metadata.

Metadata can attach to themes, sections, schema declarations, definitions, relations, standalone applications, `~>` statements, and individual correspondences within a `~>` block. Users determine the meaning of each metadata name and whether its values must be unique.

### 7.5 Reopening themes and sections

Apply this rule separately to each theme name within a space and realm and each full section path within a theme. When reading several files together, check all of them as a unit.

At most one occurrence of each heading may carry any metadata, tags, annotations, or doc comments. It need not be the first occurrence. That heading may carry multiple items as specified in Sections 7.1–7.4. Attaching information to a second occurrence is an error even if the kinds differ or the contents are identical. Information attached to other targets, such as statements or schema declarations in the body, does not count.

```text
[[NorthWindAndSun]]
[Contest]
NorthWind -> Gust

[[NorthWindAndSun]] #fable
@source(aesop)
[Contest]
"""A contest to make the traveler take off his cloak."""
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

Sections 2.2 and 2.3 govern horizontal whitespace and line continuation. The grammar operates on logical lines. `NL` marks the end of each logical line, including the final line when the input ends without a line break.

| Token | Meaning |
|---|---|
| `IDENT` | An unquoted name of one or more words (Section 2.1), excluding the path separators `.` and `/`. See Section 7.2 for names starting with `#` immediately after `:=`. |
| `QUOTED_IDENT` | A nonempty, single-line name in double quotes (Section 2.1) |
| `DEFINITION_TEXT` | A nonempty description after `=`. It cannot start with `[`. Process line continuations and stop before an annotation or the end of the line. |
| `ANNOTATION` | One or more tags with an optional `##` comment, or a `##` comment alone, excluding the line break (Section 7.2) |
| `SPACE_HEADER` | A line with `----` and an optional space name (Section 1.1) |
| `REALM_HEADER` | The content of a line with `===` and an optional realm name (Section 1.1) |
| `DOC_COMMENT` | A single-line or multiline doc comment (Section 7.1). The following `NL` accounts for the end of the closing line. |
| `NL` | The end of a logical line. Line breaks within the initial quoted part of `DEFINITION_TEXT` or multiline `DOC_COMMENT` are part of that token. |
| `EOF` | End of input |

### 8.1 Spaces, realms and blocks

```ebnf
file       ::= body { ( SPACE_HEADER | REALM_HEADER ) NL { doc_line } body } EOF ;
body       ::= { spacer } { theme } ;
theme      ::= { metadata_line } "[[" name "]]" [ ANNOTATION ] NL { doc_line }
               { body_line } { section } ;
section    ::= { metadata_line } "[" dotted_name "]" [ ANNOTATION ] NL { doc_line }
               { body_line } ;
body_line  ::= spacer | { metadata_line } ( define_decl | entry ) [ ANNOTATION ] NL ;

define_decl  ::= "define" name "(" [ parameter { "," parameter } ] ")"
                 ( define_body | "like" path [ define_body ] ) ;
define_body  ::= "{" NL
                 { blank | [ notes ] ( entry_line | doc_line ) } "}" ;
parameter    ::= marked_name [ "=" synonym | edge marked_name { edge marked_name } ] ;
entry_line   ::= { metadata_line } entry [ ANNOTATION ] NL ;
doc_line     ::= DOC_COMMENT NL ;

spacer        ::= [ ANNOTATION ] NL ;
notes         ::= ANNOTATION NL { ANNOTATION NL } ;
blank         ::= [ notes ] NL ;
metadata_line ::= "@" name [ "(" name ")" ] [ ANNOTATION ] NL ;
```

A realm's `body` may be empty. Consecutive `doc_line` entries immediately following a space or realm declaration or either kind of heading attach to the corresponding space, realm, theme, or section. In a `define_decl`, each `doc_line` attaches to the declaration. `notes` attach to the target immediately below them. In `blank`, the empty line separates the notes from the next target. See Section 7.4 for whitespace rules in metadata.

### 8.2 Statements and relation expressions

```ebnf
entry      ::= definition | relation | mapping | [ "not" ] call_statement ;
definition ::= term "=" ( synonym | DEFINITION_TEXT ) ;
synonym    ::= "[" synonym_item { "," [ ANNOTATION ] synonym_item } "]" ;
synonym_item ::= [ list_space [ notes ] ] path [ ANNOTATION ] [ list_space ] ;
mapping    ::= term "~>" term [ map_block ] | relation "~>" relation ;
map_block  ::= "{" NL { blank | [ notes ] map_line } "}" ;
map_line   ::= { metadata_line } term "->" term [ ANNOTATION ] NL ;

relation   ::= single_edge { "," relation_item } | chain ;
single_edge ::= left_term edge right_term ;
chain      ::= left_term edge relation_item edge relation_item { edge relation_item } ;
edge       ::= [ "not" ] operator ;
operator   ::= ":" | ">" | ":>" | "~" | "<>" | "|" | "=>" | "->" | ":=" | diagram_arrow | transformation_arrow ;
diagram_arrow        ::= "-->" | "-[" [ name ] "]->" ;
transformation_arrow ::= "==>" | "=[" [ name | application ] "]=>" ;

call_statement ::= application | emphasis application emphasis ;
application    ::= name "(" [ argument { "," argument } ] ")" ;
argument       ::= value | marked_list | uncertain_argument
                 | term "=" synonym | single_edge | chain ;
```

In the statement `A -> B, C`, the comma enumerates the terms on the right. In `F(A -> B, C)`, the comma separates two arguments, `A -> B` and `C`. Write `F(A -> [B, C])` to pass the entire relation as a single argument.

Every link in a chain or in a relation used as a parameter pattern must use the same kind of operator. All `diagram_arrow` forms count as one kind, and all `transformation_arrow` forms count as another. Labels and `not` can vary by link. Parameter names must be unique within each `define` signature.

### 8.3 Terms and lists

```ebnf
name        ::= IDENT | QUOTED_IDENT ;
path        ::= [ name [ "." name ] "/" ] dotted_name ;
dotted_name ::= name { "." name } ;
atom        ::= path | application | nominal | group ;
group       ::= "(" ( factor join factor { join factor } | emphasis plain_sum emphasis ) ")" ;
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

left_term   ::= relation_item | left_list | emphasis left_list emphasis ;
left_list   ::= "[" [ relation_item { "," relation_item } ] "]" ;
right_term  ::= relation_item | marked_right_list ;
relation_item ::= value [ "?" ] | unknown ;
marked_right_list ::= right_list | emphasis right_list emphasis ;
right_list  ::= "[" ( [ list_space ] | list_item { "," [ ANNOTATION ] list_item } ) "]" ;
list_space  ::= NL { blank } ;
list_item   ::= [ list_space [ notes ] ] relation_item [ ANNOTATION ] [ list_space ] ;
```

The opening and closing `emphasis` markers must contain the same number of asterisks. Each run of asterisks forms one token. Runs of six or more are invalid.

`value` covers names, applications, nominalized relations, and combinations of these joined by `+` or `-`. A `?` must immediately follow the item. A path on its own cannot take `?` when passed directly as an argument.

Lists on the right of a relation follow `right_list`. Section 7.3 governs line breaks and annotations within the list.

## 9. Data model

Mitema uses two logical tables, `Schema` and `Statement`. A schema catalog may cover all spaces or one space. Each schema owns an ordered sequence of statements identified by its ID. Physical partitioning is implementation specific.

### 9.1 Shared columns

| Column | Type | Meaning |
|---|---|---|
| `id` | ID | Unique row identifier within the table, independent of user-supplied `@id` metadata |
| `metadata` | Metadata[] | Names and optional values, including annotations attached to the metadata itself |
| `tags` | string[] | Tag names without the leading `#` |
| `comment` | string[] | Comment text following `##` |

Lists preserve source order and duplicates. Section 1 determines scope and Section 7 determines annotation ownership. Applications do not inherit information attached to headings.

The tuple `space`, `realm`, `theme`, `section`, `subsections` identifies a heading. `__top_level` is an ordinary name.

`Schema` and `Statement` also store formal parameters and actual arguments, respectively, in `elements` (Element[], Section 9.5). This is an ordered, recursive list. There is no separate Element table.

### 9.2 Schema rows for the hierarchy

Store one row per space name and one per (space, realm) pair, including unnamed scopes and scopes without themes. Use the scope’s own name for `name`, or the empty string for an unnamed scope. Append doc comments from repeated declarations in input order, including across files.

Store one row per distinct theme and explicitly opened section, including those with empty bodies.

Reopening a heading creates no additional row. Take `metadata`, `tags`, `comment`, and `doc` from a single occurrence as specified in Section 7.5. Use an empty list for each absent field.

| Heading | space | realm | theme | section | subsections |
|---|---|---|---|---|---|
| `[[T]]` | S | D | T | `NULL` | `[]` |
| `[A]` | S | D | T | A | `[]` |
| `[A.B.C]` | S | D | T | A | `["B", "C"]` |
| `["A.B"]` | S | D | T | A.B | `[]` |

### 9.3 Schema table

Built-ins have null scope fields. Use the theme name for a theme and the final path component for a section.

| Additional column | Type | Meaning |
|---|---|---|
| `space` | string | Space name, or the empty string for the unnamed space |
| `realm` | string | Realm name, or the empty string for the unnamed realm |
| `theme` | string | Theme name |
| `section` | string or NULL | First component of the section path. `NULL` for a theme and entries directly under it |
| `subsections` | string[] | Remaining path components in order, or an empty list if none |
| `kind` | string | `builtin`, `space`, `realm`, `theme`, `section`, `schema` |
| `file_index` | integer or NULL | One-based input file number for rows of kind `schema`. Shared rows use `NULL` |
| `name` | string | Schema name |
| `like_space`, `like_realm` | each string or NULL | Explicit space and realm of the model, each `NULL` if omitted |
| `like` | string[] or NULL | Model path components excluding space and realm, or `NULL` when omitted |
| `operator` | string or NULL | Built-in operator symbol, or `NULL` for user declarations |
| `doc` | string[] | Documentation for headings, declarations or built-ins |

Both declared and undeclared user schemas have `kind = schema`. Only undeclared schemas have `elements = NULL`. Spaces, realms, themes and sections use `elements = []`.

Register named applications by name within the same file and space, separately from headings and built-in operators. Never infer parameters from actual arguments. A zero-parameter declaration uses `[]`. Nested calls and arrow label calls follow the same rule. A `like` path alone is not an application.

A later declaration in the same projection fills the existing row with the signature and declaration details, preserving its ID and `kind = schema`. For example, `giving(A,B,C)` followed by `define giving(X,Y,Z) like a.b.c` produces one giving row. Keep repeated declarations separately and use the first declaration for the application ID.

`elements` holds the signature's formal parameters. Its length gives the number of direct arguments. For example, `define analogy(X => Y, Z)` takes two arguments and binds three names. Matching follows Section 6.2.

To read a schema’s body, select the Statement rows whose `section_id` equals its ID in source order. For example, applying schema 5 in section 2 gives `section_id = 2` and `schema_id = 5`.

When the body is empty, `doc` supplies the natural-language definition. This is how built-in operators describe their meaning. When the body contains statements, they define the schema and `doc` provides supplementary comments. For a `define` with both empty, only the signature is declared. Applications in a declaration belong to its body and do not create independent applications in the enclosing scope.

### 9.4 Statement table

Store an enumeration in one `Statement` row. An ordinary chain produces one row per operator (Section 9.6).

| Additional column | Type | Meaning |
|---|---|---|
| `section_id` | ID | Owning theme, section or declaration ID |
| `schema_id` | ID | Target schema ID, including undefined targets |
| `emphasis` | integer | Emphasis on a standalone application or a whole list in a relation (0–5, default 0) |
| `status` | Status or NULL | Affirmed, negated, or uncertain. Use `NULL` for statements without a status, such as definitions |
| `chain_id` | ID or NULL | Identifies a single occurrence of a chain |
| `sequence` | Positive integer or NULL | Operator position in the chain, starting at 1 from the left |

Read the scope from the Schema row identified by `section_id` and the application name from the one identified by `schema_id`. `elements` holds actual arguments. Binary operators take the left and right terms in that order, followed by the arrow label if present. On the right of `=`, distinguish a description from a synonym list.

`status` follows Section 4.5. A relation with no occurrence in the search scope is undefined. No row is generated for that absence. Retain both affirmed and negated occurrences. When `?` makes a relation uncertain, also retain whether `not` was written so the expression can be reconstructed.

### 9.5 Recursive elements

Elements have no scope of their own. For references, store only explicit qualifiers in `path_space` and `path_realm`, and the components starting at the theme in `path`. Nested applications identify their target by `applied_schema_id`.

Each Element has a `type` and carries information appropriate to that type.

| Kind | Information retained |
|---|---|
| Name, description, formal parameter | `value` holds a name or original text |
| List | `elements` holds the items in source order |
| Application, relation expression, definition expression, nominalization | `schema` and `elements` describe the structure. Preserve term order and each operator's label, negation, and relation status |
| Unknown term | An occurrence of `??`. Section 9.6 specifies sharing in chains |

Represent `+` and `-` as binary applications of the Combination and Privation schemas, respectively (`type` is `application`). Process parentheses first and fold each level from left to right. For example, `clock - hands + sand` becomes `Combination(Privation(clock, hands), sand)`, while `human + (horse - head)` becomes `Combination(human, Privation(horse, head))`. This preserves source order without changing the semantic reordering rules in Section 3.1.

Keep emphasis (`emphasis`), uncertainty markers (`uncertain`), tags, and comments on the element where they occur. Lists have no fixed capacity. Sections 3–6 govern the elements and argument counts allowed in each construct.

In `giving(Taro --> Hanako, apple)`, the first element is a relation containing two names and the second is a name. In `imagine(Jiro, giving(Taro, Hanako, apple))`, the second element is an application containing three names. Both outer applications have two elements. Store nested content inline without generating separate rows or a `parent_id`. Keep the correspondences in a mapping block as ordered child applications of the enclosing mapping (Section 5.1).

### 9.6 Preserving enumerations and expanding chains

An enumeration denotes all pairs in Section 4.3. Store each list as a single Element. In `A -> [B, C, D] ## note`, the note and any statement metadata belong to a single Statement. Keep item annotations and emphasis on each item. `Cave : *****[Wall, Entrance]*****` sets `emphasis = 5` on the whole–part statement. Retain both list emphasis levels on their Elements and use the larger level for the statement.

If any item carries `?`, the row status is uncertain. Evaluate individual pairs using their own uncertainty markers and the row negation as specified in Section 4.5. Expand ordinary chains into adjacent pairs, keeping a leading list only on the first edge. Set both `chain_id` and `sequence` to `NULL` outside a chain.

```text
[[Example]]
[A, B] -> ?? -> C
A -> ??
?? -> C
```

The table abbreviates `elements` and omits the shared scope and other columns.

| id | schema | elements | chain_id | sequence |
|---|---|---|---|---|
| 101 | Association | `[[A, B], ??]` | C1 | 1 |
| 103 | Association | `[??, C]` | C1 | 2 |
| 104 | Association | `[A, ??]` | NULL | NULL |
| 105 | Association | `[??, C]` | NULL | NULL |

- Give all rows from a single chain the same `chain_id`. A repeated occurrence of the same chain receives a different ID.
- `sequence` identifies the operator position from the left and is unique within a chain.
- The right term at position n and the left term at position n+1 share the same intermediate occurrence. The right term of 101 and the left term of 103 share one `??`. The unknowns in 104 and 105 are independent. In `A -> ?? -> ?? -> B` the two intermediate terms occupy different positions. No separate `unknown_id` is needed.

Preserve lists passed as arguments, synonym lists, and nominalized relations as units. Store an all-affirmed co-hyponym chain as a single grouped application (Section 4.2). A relation to an empty list expands to zero pairs. Retain the explicit empty list in the source syntax without generating an affirmed relation.

When reconstructing text, preserve chain order and shared terms. Equivalent enumerations may be written as lists provided this preserves duplicates, relation status, and the ownership of annotations and metadata on individual items and on the whole statement.
