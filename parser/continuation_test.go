package mitema

import (
	"reflect"
	"strings"
	"testing"
)

func TestLineContinuation(t *testing.T) {
	for _, pair := range [][2]string{
		{"北風\n -> 寒さ\n => 孤独", "北風 -> 寒さ => 孤独"},
		{"A ->\n B\n x-> C", "A -> B x-> C"},
		{"A\n x->\n B", "A x-> B"},
		{"序盤 ==> 中盤\n ==> いれかえ(\n[B,C],\nD\n) ==> 終盤", "序盤 ==> 中盤 ==> いれかえ([B,C], D) ==> 終盤"},
		{"人間\n + (馬 -\n 頭)\n -> ケンタウロス", "人間 + (馬 - 頭) -> ケンタウロス"},
		{"A +\n B\n - C -> D", "A + B - C -> D"},
		{"太郎 -[否定する]-> (\n太郎 -[盗む]->\n 宝石\n)", "太郎 -[否定する]-> (太郎 -[盗む]-> 宝石)"},
		{"A\n =[変化(\nB, C\n)]=>\n D", "A =[変化(B, C)]=> D"},
		{"A\n ~>\n B", "A ~> B"},
		{"鳥 :=\n #翼", "鳥 := #翼"},
		{"[\nA,\n B\n]\n -> [\n C,\n D\n]", "[A,B] -> [C,D]"},
		{"X -> (A -> B\n,\n C)", "X -> (A -> B, C)"},
		{"[A]\n -> B", "[A] -> B"},
		{"F(\n (A =\n [説明]),\n G(\n [\nX,\nY\n]\n)\n)", "F((A = [説明]),G([X,Y]))"},
		{"define F(\nX,\nY\n)", "define F(X,Y)"},
	} {
		for _, nl := range []string{"\n", "\r\n"} {
			var trees [2]*File
			for i, src := range pair {
				if !strings.HasPrefix(src, "define ") {
					src = "    " + src
				}
				var err error
				trees[i], err = Parse("[[物語]]" + nl + strings.ReplaceAll(src, "\n", nl))
				if err != nil {
					t.Fatalf("%q: %v", src, err)
				}
			}
			if !reflect.DeepEqual(trees[0].Worlds, trees[1].Worlds) {
				t.Errorf("%q differs from %q", pair[0], pair[1])
			}
		}
	}
}

func TestContinuationBoundaries(t *testing.T) {
	f, err := Parse("[[X]]\n    A -> B\n => C\n #tag\n ## text\n    F()\n    説明 = 前半 \\\n    次 = \"前半 \\\n後半\" ## 注釈 \\\n---- S\n=== R\n[[Y]]\n    G()")
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	if len(f.Worlds) != 2 || len(es) != 4 || len(es[0].Annotations) != 2 || es[1].Kind != "application" ||
		es[2].Description != "前半 \\" || es[3].Description != "\"前半 \\\n後半\"" || commentText(t, es[3].Annotations[0]) != "注釈 \\" {
		t.Fatal(es)
	}
}

func TestInvalidLineContinuation(t *testing.T) {
	for _, s := range []string{"A -> B\n\n    -> C", "F(A\n\n -> B)", "X -> (A\n\n -> B)", "A ->\n\nB", "A -> B ## note\n    -> C", "A -> B\n#tag\n    -> C",
		"A -> B\n?", "A -> B\n---- S\n    -> C", "F(A,\n)", "A -> B\n    C", "A = text\n    -> C", "A =\ntext",
		"F(A, \\\nB)", "A -> B \\\nC", "A -> \"line\nbreak\"", "A ->\nB ?"} {
		if _, err := Parse("[[X]]\n    " + s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	_, err := Parse("[[X]]\n    序盤\n ==> 中盤\n ==> )")
	if err == nil || !strings.HasPrefix(err.Error(), "4:6:") {
		t.Fatal(err)
	}
}
