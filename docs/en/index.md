# Mitema

Mitema is a text language for describing relationships between concepts.

```text
[[The North Wind and the Sun]]
  The traveler loosens his grip on the cloak.
  Once he feels warm, he takes it off himself.

Sun => Persuasion
```

The first paragraph describes what the traveler does. The last line records one reading of that scene. The sun symbolizes persuasion.

Write headings and `define` in column one. Expressions may start in column one or use any indentation except exactly two ASCII spaces. Those two spaces mark prose. A blank line between prose and an expression is optional.

Prose comments stay in the source. Prose directly inside `define` supplies the declaration’s `note`. Neither creates a statement. The declaration accepts tags and metadata. You can attach `##` notes to headings and body expressions. See [the prose rules](https://github.com/n0wada/mitema/blob/main/SPEC.md#24-prose-comments-and-definitions).

- [Getting started](https://github.com/n0wada/mitema/blob/main/README.md)
- [Operator examples](https://github.com/n0wada/mitema/blob/main/training/operators.en.mitema)
- [Language specification](https://github.com/n0wada/mitema/blob/main/SPEC.md)
- [Go parser](https://github.com/n0wada/mitema/blob/main/parser/README.md)
- [日本語ガイド](/ja/)
