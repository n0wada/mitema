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
		{"鳥 :=\n \"#翼\"", "鳥 := \"#翼\""},
		{"[\nA,\n B\n]\n -> [\n C,\n D\n]", "[A,B] -> [C,D]"},
		{"X -> (A -> B\n,\n C)", "X -> (A -> B, C)"},
		{"[A] ->\n B", "[A] -> B"},
		{"[A, B]\n -> C", "[A, B] -> C"},
		{"*[A]* x->\n B", "*[A]* x-> B"},
		{"[\nA\n] ~>\n B", "[A] ~> B"},
		{"A ->\n[B]", "A -> [B]"},
		{"F([A]\n, [B]\n)", "F([A], [B])"},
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

func TestSectionEndsAtPhysicalLine(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		for _, next := range []string{"x->B", "x=>B", "x-[L]->B", "x=[L]=>B", "x=[B]", "    x->B"} {
			f, err := Parse(strings.Join([]string{"[[T]]", "[S]", "@source(book)", "[A]  ", next, "C -> D"}, nl))
			if err != nil {
				t.Fatalf("%q: %v", next, err)
			}
			th := f.Worlds[0].Realms[0].Themes[0]
			if len(th.Sections) != 2 || len(th.Sections[0].Entries) != 0 {
				t.Fatalf("%q: expected a new section after S", next)
			}
			a := th.Sections[1]
			if a.Path.Parts[0] != "A" || len(a.Metadata) != 1 || len(a.Entries) != 2 {
				t.Fatalf("%q: unexpected section %+v", next, a)
			}
			first := a.Entries[0]
			if next == "x=[B]" {
				if first.Kind != "definition" || plainName(first.Left) != "x" || len(first.SynonymPaths) != 1 {
					t.Fatal(first)
				}
			} else if first.Relation == nil || plainName(first.Relation.Terms[0]) != "x" ||
				strings.HasPrefix(first.Relation.Operators[0].Kind, "x") {
				t.Fatalf("%q: expected a positive relation from x", next)
			}
		}
	}
}

func TestSectionBeforeIndentedComment(t *testing.T) {
	f, err := Parse("[[T]]\n[A.\"B.C\"]\n  > 引用\n  - 補足\n[A] x-> B\n[A, B]\n-> C")
	if err != nil {
		t.Fatal(err)
	}
	sections := f.Worlds[0].Realms[0].Themes[0].Sections
	if len(sections) != 1 {
		t.Fatalf("expected one section, got %d", len(sections))
	}
	sec := sections[0]
	if !reflect.DeepEqual(sec.Path.Parts, []string{"A", "B.C"}) || len(sec.Comments) != 1 ||
		sec.Comments[0].Text != "> 引用\n- 補足" || len(sec.Entries) != 2 {
		t.Fatal(sec)
	}
	first, second := sec.Entries[0].Relation, sec.Entries[1].Relation
	if !first.Terms[0].List || first.Operators[0].Kind != "x->" || len(second.Terms[0].Items) != 2 {
		t.Fatal(first, second)
	}
}

func TestSingleItemLeftListRequiresSameLineOperator(t *testing.T) {
	for _, body := range []string{
		"[A]\n-> B", "[A.B]\n~> B", "[\"A\"]\n=[L]=> B", "    [A]\n -> B",
		"*[A]*\n-> B", "[F(X)]\n~> B", "[\nA\n]\n=> B",
		"define F(X) {\n    [X]\n    -> B\n}", "F([X]\n-> B)", "A -> ([X]\n-> B)", "F(([X]\n= [Y]))",
	} {
		if _, err := Parse("[[T]]\n" + body); err == nil || !strings.Contains(err.Error(), "同じ行に演算子") {
			t.Errorf("expected a same-line operator error for %q, got %v", body, err)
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
