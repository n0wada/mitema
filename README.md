# Mitema

[日本語](README.ja.md)

<p align="center">
  <img src="mitema.png" alt="Mitema emblem with interwoven warp and weft threads" width="120">
</p>

Mitema is a language for expressing relationships between concepts in short lines of text. You can use it to derive knowledge from these relationships and to define and design motifs.

The name Mitema comes from the Spanish word *mitema*, meaning *mytheme*, a basic unit of myth.

## Basic operators

| Operator | Meaning | Example |
|---|---|---|
| `=` | A description or a list of synonyms | `cloak = a garment worn over other clothes`, `cloak = [mantle]` |
| `:` | Each item on the right is part of the whole on the left | `cloak : [collar, hem]` |
| `>` | The right side is a kind of the left side | `clothing > cloak` |
| `:>` | The right side is a specific example of the left side | `cloak :> the traveler’s cloak` |
| `<>` | Opposite meanings | `cold <> warmth` |
| `~` | Similarity | `father ~ son` |
| `~>` | Map a term or relation on the left to one on the right | `blue line on a map ~> actual river` |
| `\|` | List co-hyponyms without naming their common category | `coercion \| persuasion` |
| `->` | The term on the left means or brings to mind the term on the right | `North Wind -> cold air` |
| `=>` | The motif on the left symbolizes the concept on the right | `Sun => persuasion` |
| `:=` | Assign an attribute or function | `traveler := wearing(cloak)`, `bird := wing` |
| `-->`, `-[label]->` | Connect two terms in a diagram. An optional label names the relationship | `Sun -[warms]-> traveler` |
| `==>`, `=[label]=>` | The left side becomes the right side. An optional label names the event or process | `cloaked traveler =[sunlight]=> traveler without a cloak` |
| `x->`, `x=>`, `x-->`, `x==>` | Negate an arrow. Leave a space between the left term and the arrow | `draw x-> victory`, `Taro x-[meets]-> Hanako` |
| `\|\|` | Present the two sides together as a pair | `cloak : collar \|\| The collar is part of the cloak. #part` |

You can use a name containing spaces, such as `North Wind`, directly as a term.

Enclose a name in double quotes, as in `"#wing"`, if it contains syntax symbols or if you want to preserve consecutive spaces.

In `bird := wing #classification`, `wing` is an attribute of the bird and `#classification` tags the statement. In the `||` example above, the trailing `#part` tag applies to the entire pair.

## Schema declarations and applications

In Mitema, a schema is a pattern that conveys meaning through its elements and the relationships between them.

Use the `define` keyword to declare a schema.

For example, this schema for giving a gift shows how the giver, the recipient and the gift are related.

```text
define giving(giver, recipient, gift) {
    giver -[gives]-> gift
    recipient -[receives]-> gift
}
```

If you know Taro gave someone an apple but don't know who received it, write `giving(Taro, ??, apple)`.

## Mappings and chains

In a single `~>` block, you can map terms to terms and relations to relations.

```text
[[Water systems and electric circuits]]
Water system ~> Electric circuit {
    Water flow ~> Current
    Pressure difference ~> Voltage
    Pressure difference -[drives]-> Water flow
        ~> Voltage -[drives]-> Current
}
```

## The events and moral of “The North Wind and the Sun”

In [Aesop’s “The North Wind and the Sun”](https://www.gutenberg.org/files/19994/19994-h/19994-h.htm), the traveler takes off his cloak. Here’s how to describe that scene in Mitema.

```text
=== Aesop’s Fables
[[The North Wind and the Sun]]

[Contest]
winning condition = get the traveler to take off his cloak
North Wind -[blows at]-> traveler
Sun -[warms]-> traveler

[Outcome]
traveler =[strong wind]=> clutched his cloak --North Wind
traveler =[sunlight]=> took off his cloak --Sun

[Moral]
  The harder the North Wind tried to blow off the traveler’s cloak, the tighter the traveler gripped the collar.
  As the Sun warmed him, the traveler chose to take off his cloak.
pressure -> resistance
warmth -> voluntary action
```

In `[Outcome]`, `--North Wind` and `--Sun` set the **scope of application** of each statement. They tell us which contestant’s turn the traveler’s reaction belongs to.

The two lines indented by two spaces under `[Moral]` form one comment. In the JSON `statements` array, this `Comment` precedes the two relations.

## Specification, parser and license

- [English specification](SPEC.md) ([日本語](SPEC.ja.md)) — syntax, grammar (EBNF), data model, JSON interchange format and TypeScript type definitions.
- [Go parser](parser/README.md)
- [MIT License](LICENSE)
