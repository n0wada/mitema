# Mitema

[日本語](README.ja.md)

<p align="center">
  <img src="mitema.png" alt="Mitema emblem with interwoven warp and weft threads" width="120">
</p>

Mitema is a language for describing concepts through their relationships. It is designed to help you derive knowledge from those relationships and define motifs for use in your designs.

The name comes from the Spanish word *mitema*, meaning “mytheme,” a basic unit of a myth.

Start headings and `define` in column one. Expressions can start there too. Reserve exactly two ASCII spaces for [prose](SPEC.md#24-prose-comments-and-definitions). Use prose comments for the knowledge a relation assumes. Blank lines around prose are optional.

## Actions and a moral in “The North Wind and the Sun”

When the North Wind blows, the traveler clutches his cloak. When the Sun warms him, he takes it off. Use `----` to open a world, `===` to open a realm, `[[name]]` to select a theme, and `[name]` to group statements in sections. [Aesop’s fable](https://www.gutenberg.org/files/19994/19994-h/19994-h.htm)

```text
=== Aesop’s Fables
[[The North Wind and the Sun]]

[Contest]
winning condition = get the traveler to take off his cloak
North Wind -[blows at]-> traveler
Sun -[warms]-> traveler

[Changes]
cloaked traveler =[strong wind]=> traveler clutching the cloak
traveler clutching the cloak =[sunlight]=> traveler without a cloak

[Outcome]
Removing the cloak => Victory ^Sun
Removing the cloak => Defeat ^North Wind
Removing the cloak => Comfort ^Traveler

[Moral]
North Wind => coercion
Sun => persuasion
```

`-[label]->` records who does what to whom. `=[label]=>` shows how the traveler responds to each action. `Sun => persuasion` records a symbolic reading of the Sun’s approach.

Append `^name` to specify whose viewpoint the statement expresses. No declaration is required.

## Basic operators

Write multiword names directly, as in `North Wind`. Use double quotes for names containing syntax symbols, such as `"well-being"`, or to preserve repeated spaces.

Use `+` (combination) and `-` (privation) to build a single term. In `clock - hands + sand => eternity`, a clock with sand and no hands symbolizes eternity.

| Operator | Meaning | Example |
|---|---|---|
| `=` | Write a description or a list of synonyms. | `cloak = a loose outer garment`, `cloak = [mantle]` |
| `:` | Meronymy. The terms on the right are parts of the whole on the left. | `cloak : [collar, hem]` |
| `>` | Hyponymy. The term on the right is a kind of the term on the left. | `clothing > cloak` |
| `:>` | Exemplification. Give the term on the right as an example of the term on the left. | `cloak :> the traveler’s cloak` |
| `<>` | Antonymy. The terms have opposite meanings. | `cold <> warmth` |
| `~` | Similarity. The two terms resemble each other. | `father ~ son` |
| `~>` | Mapping. Map the left side to the right side. | `blue line on a map ~> river` |
| `\|` | List co-hyponyms without naming their common category. | `coercion \| persuasion` |
| `->` | Association. The term on the left brings the term on the right to mind. | `North Wind -> cold` |
| `=>` | Symbolic relation. The term on the left symbolizes the concept on the right. | `Sun => persuasion` |
| `:=` | Predication. Tag the subject with an attribute or capability. | `traveler := wearing(cloak)`, `bird := #wing` |
| `-->`, `-[label]->` | Connect two terms in a relationship diagram. The optional label names the relationship. | `Sun -[warms]-> traveler` |
| `==>`, `=[label]=>` | The term on the left becomes the one on the right. The optional label names the event or process. | `cloaked traveler =[sunlight]=> traveler without a cloak` |
| `x->`, `x=>`, `x-->`, `x==>` | Negative association, symbolism, relationship and transformation arrows. Leave a space before the arrow. | `dove x-> peace`, `Taro x-[meets]-> Hanako` |

A `define` declaration accepts tags and metadata. Indent its prose definition by exactly two spaces inside the braces.

```text
  Hanako’s birthday prompted this example.

define giving(giver, recipient, gift) {
  #sociology
  The giver gives a gift to the recipient.
}
```

Prose directly inside `define` supplies the declaration’s `note`. This example produces no body statements. The birthday comment before the declaration stays in the source. Use `##` on body expressions only, never on the declaration itself.

## Schema declarations and applications

In Mitema, a schema represents meaning through elements and their relationships. The general pattern of giving connects a giver, a recipient, and a gift. Both this pattern and the specific act described by `giving(Taro, Hanako, apple)` are schemas.

A definition uses `=` to give synonyms or a description. A schema declaration uses `define` to name a schema and describe its roles and their relationships. You can also start with examples without writing a declaration first.

## Mappings and chains

A `~>` block can pair individual terms and map entire relations.

```text
[[Water systems and electric circuits]]
Water system ~> Electric circuit {
    Water flow -> Current
    Pressure difference -> Voltage
    Pressure difference -[drives]-> Water flow
        ~> Voltage -[drives]-> Current
}
```

Inside the block, `Water flow -> Current` pairs two terms in the outer mapping. The final `~>` maps the relationship between a flow and what drives it.

In the chain `A -> ?? -> B`, both links share the same unknown term `??`. In `A -> B?`, the single `?` leaves open whether the relation holds.

## Parser, specification and license

Use the [Go parser](parser/README.md) to build a syntax tree with `mitema.Parse` and project it into `Declaration` and `Statement` tables with `file.Tables()`. The third argument of `~>` lists references to the mapping details. A built-in `Chain` row references the links of an ordinary chain.

- [Specification](SPEC.md) ([日本語](SPEC.ja.md)) — syntax, EBNF, data model, JSON interchange format and TypeScript types.
- [MIT License](LICENSE)
