# Mitema

Mitema is a text language for describing relationships between concepts.

```text
[[The North Wind and the Sun]]
  The traveler loosens his grip on the cloak.
  Once he feels warm, he takes it off himself.

Removing the cloak -> Victory ^Sun
Sun => Persuasion
```

Use `->` for a **semantic association**. Under the rules of the contest, removing the cloak means victory for the Sun (`^Sun`). You can also use `->` for something the scene brings to mind. Use `=>` when a motif **symbolizes** a concept. Here the Sun’s actions represent persuasion.

Write headings and `define` in column one. Start each comment line with exactly two ASCII spaces. Expressions may use any other indentation, including none. A blank line between a comment and an expression is optional.

Comments create no statements. Comments directly inside `define` supply the declaration’s `note`. All other comments stay in the source only. The declaration accepts tags and metadata. You can attach `##` notes to headings and body expressions. See [the rules for comments](https://github.com/n0wada/mitema/blob/main/SPEC.md#24-comments-and-definitions).

- [Getting started](https://github.com/n0wada/mitema/blob/main/README.md)
- [Operator examples](https://github.com/n0wada/mitema/blob/main/training/operators.en.mitema)
- [Language specification](https://github.com/n0wada/mitema/blob/main/SPEC.md)
- [Go parser](https://github.com/n0wada/mitema/blob/main/parser/README.md)
- [日本語ガイド](/ja/)
