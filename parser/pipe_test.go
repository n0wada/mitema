package mitema

import (
	"reflect"
	"testing"
)

func TestPipeDesugaring(t *testing.T) {
	for _, pair := range [][2]string{
		{"山田|>先生()|>語り手()", "語り手(先生(山田))"},
		{"剣 + 天秤 |> 象徴() -> 正義", "象徴(剣 + 天秤) -> 正義"},
		{"中盤 ==> [B, C] |> メンバーいれかえ(D) ==> 終盤", "中盤 ==> メンバーいれかえ([B, C], D) ==> 終盤"},
		{"F(A |> G(B => C, D), X)", "F(G(A, B => C, D), X)"},
		{"X -> [A |> F(), B], C |> G()", "X -> [F(A), B], G(C)"},
		{"A -> B + C |> F(D) -> E", "A -> F(B + C, D) -> E"},
		{"**A**? |> F(B,C)", "F(**A**?,B,C)"},
		{"A|B|>F()", "A | F(B)"},
		{`"A|>B" |> "F|>G"()`, `"F|>G"("A|>B")`},
	} {
		var trees [2]*File
		for i, source := range pair {
			f, err := Parse("[[X]]\n" + source)
			if err != nil {
				t.Fatalf("%s: %v", source, err)
			}
			trees[i] = f
		}
		if !reflect.DeepEqual(trees[0], trees[1]) {
			t.Errorf("%s differs from %s", pair[0], pair[1])
		}
	}
}
func TestPipeRequiresCall(t *testing.T) {
	for _, s := range []string{"A |> F", "A |>", "|> F()", "A |> F(B,)", "A |> F |> G()", "?? |> F()", "A |> [F]"} {
		if _, err := Parse("[[X]]\n" + s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}
