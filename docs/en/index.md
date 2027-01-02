# Mitema

Mitema is a text language for describing relationships between concepts.

```text
[[The North Wind and the Sun]]
  The traveler loosens his grip on the cloak.
  Once he feels warm, he takes it off himself.

Removing the cloak -> Victory --Sun
Sun => Persuasion
```

Use `->` for a **semantic association**. The suffix `--Sun` sets the **scope of application**. Under the rules of the contest, removing the cloak means victory for the Sun and defeat for the North Wind. You can also use `->` for something the scene brings to mind. Use `=>` when a motif **symbolizes** a concept. Here the Sun’s actions represent persuasion.

Write headings, `open` and `define` in column one. Start each comment line with exactly two ASCII spaces. Expressions may start at any other indentation, including none. If a comment starts with an operator like `>`, leave a blank line after the preceding expression to prevent a line continuation.

At the start of a statement, `[A]` alone in column one opens a section. For a one-item list on the left, keep the operator on the same line as the closing bracket, as in `[A] -> B`. You can break the line after the arrow.

The two indented lines form one comment. The first item in the JSON `statements` array has `type: "comment"` and stores both lines in `text`. The comment and both expressions have `depth: 0` because they sit directly under the theme. Their `owner_id` points to the theme’s declaration. Inside a mapping block, comments and expressions keep the same `owner_id` and have `depth: 1`.

Comments directly inside `define` go into the declaration’s `note`. The declaration accepts tags and metadata. You can attach `##` notes to headings and body expressions. See [the rules for comments](https://github.com/n0wada/mitema/blob/main/SPEC.md#24-comments-and-definitions).

- [Getting started](https://github.com/n0wada/mitema/blob/main/README.md)
- [Operator examples](https://github.com/n0wada/mitema/blob/main/training/operators.en.mitema)
- [Language specification](https://github.com/n0wada/mitema/blob/main/SPEC.md)
- [Go parser](https://github.com/n0wada/mitema/blob/main/parser/README.md)
- [日本語ガイド](/ja/)
