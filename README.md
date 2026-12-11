# Mitema

[日本語](README.ja.md)

<p align="center">
  <img src="mitema.png" alt="Mitema emblem with interwoven warp and weft threads" width="120">
</p>

Mitema is a plain-text language for describing relationships between concepts. You can use it to record who did what in a story, what a symbol brings to mind, or how a relationship in one setting corresponds to a relationship in another.

The name comes from the Spanish word *mitema*, meaning “mytheme,” a basic unit of a myth.

## Actions and a moral in “The North Wind and the Sun”

When the North Wind blows, the traveler clutches his cloak. When the Sun warms him, he takes it off. Start the body of a text file with `[[name]]`, then use `[section name]` to group what happens and how you read it. [Aesop’s fable](https://www.gutenberg.org/files/19994/19994-h/19994-h.htm)

```text
[["The North Wind and the Sun"]]

[Contest]
"winning condition" = get the traveler to take off his cloak
"North Wind" -["blows at"]-> traveler
Sun -[warms]-> traveler

[Changes]
"cloaked traveler" =["strong wind"]=> "traveler clutching the cloak"
"traveler clutching the cloak" =[sunlight]=> "traveler without a cloak"

[Moral]
"North Wind" => coercion
Sun => persuasion
```

`-[label]->` records who does what to whom. `=[label]=>` shows how the traveler responds to each action. `Sun => persuasion` records a symbolic reading of the Sun’s approach.

## Points of view in the Allegory of the Cave

In Plato’s allegory, the prisoners take the shadows on the wall for reality. A freed prisoner discovers the objects casting those shadows and sees things outside the cave that he has never seen before. Use `view` to record how each person understands the same scene. [Plato, *Republic*, Book VII](https://pressbooks.ulib.csuohio.edu/republic/chapter/book-7/)

```text
[["Allegory of the Cave"]]

[Perception]
view prisoner {
  shadow = reality itself
  shadow not -> imperfection
}
view "newly freed prisoner" {
  shadow -["cast by"]-> puppet
  "outside the cave" -> "real things"?
}

[Correspondences]
"ascent from the cave" map "ascent of the soul" {
  cave -> "visible world"
  "outside the cave" -> "intelligible world"
  Sun -> "Form of the Good"
}
```

The trailing `?` marks the newly freed prisoner’s uncertainty about what he sees outside. Inside the `map` block, each line records one correspondence. Together they connect the ascent from the cave with the soul’s journey toward understanding.

## Basic operators

| Operator | Meaning | Example |
|---|---|---|
| `=` | Record synonymy or give a description of the term on the left. | `cloak = mantle`, `shadow = an image cast by a puppet on the wall` |
| `:` | Meronymy. The terms on the right are parts of the whole on the left. | `cave : [wall, entrance]` |
| `>` | Hyponymy. The term on the right is a kind of the term on the left. | `clothing > cloak` |
| `<>` | Antonymy. The terms have opposite meanings. | `light <> darkness` |
| `\|\|` | List co-hyponyms without naming their common category. | `coercion \|\| persuasion` |
| `->` | Link terms through metonymy, association, or an attribute. | `"North Wind" -> cold` |
| `=>` | Express a metaphor or symbolism. | `Sun => "Form of the Good"` |
| `:=` | Predication. Attach an attribute or capability to the term on the left. | `prisoner := bound(chains)` |
| `-->`, `-[label]->` | Connect two terms in a relationship diagram. The optional label names the relationship. | `shadow -["cast by"]-> puppet` |
| `==>`, `=[label]=>` | The term on the left becomes the one on the right. The optional label names the event or process. | `prisoner =[release]=> "freed prisoner"` |

## Specification and license

The definition file format is under development. The first version focuses on recording relationships. Search and extraction are left to separate tools.

- [Syntax specification (Japanese)](SPEC.md) — operators, annotations, EBNF, and fuller examples of both stories.
- [MIT License](LICENSE)
