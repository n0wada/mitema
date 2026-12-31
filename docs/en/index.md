# Mitema

Mitema is a text language for describing relationships between concepts.

```text
[[The North Wind and the Sun]]
  The traveler loosens his grip on the cloak.
  Once he feels warm, he takes it off himself.
Sun => Persuasion
```

The indented paragraph describes what the traveler does. The last line records one reading of that scene. The sun symbolizes persuasion.

Start each line of prose under a heading with two ASCII spaces. Consecutive lines form one paragraph. A blank line or an expression ends it. Keep expressions flush left under a theme or section. Inside a single block, use two spaces for expressions and four for prose.

The parser stores each paragraph as a `Text` statement in source order. To annotate a paragraph, start a new line with `##` immediately below it. See [the prose rules](https://github.com/n0wada/mitema/blob/main/SPEC.md#24-prose-text) for examples.

- [Getting started](https://github.com/n0wada/mitema/blob/main/README.md)
- [Operator examples](https://github.com/n0wada/mitema/blob/main/training/operators.en.mitema)
- [Language specification](https://github.com/n0wada/mitema/blob/main/SPEC.md)
- [Go parser](https://github.com/n0wada/mitema/blob/main/parser/README.md)
- [日本語ガイド](/ja/)
