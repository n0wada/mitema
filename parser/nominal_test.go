package mitema

import "testing"

func TestNominalization(t *testing.T) {
	f, err := Parse(`[[例]]
(王 -[支配する]-> 民衆) ~ (父 -[支配する]-> 家族)
疑う((太郎 -> 宝石), 太郎 -> 宝石)
X -> [(A -> B, C)?, **(A not -> B?)** + C]
警察 -> ((太郎 -> 宝石) -> 疑い)
文 = 説明 (補足)`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	r := es[0].Relation
	if len(es) != 5 || r.Operators[0].Kind != "~" ||
		r.Terms[0].Items[0].Atoms[0].Nominal.Operators[0].Label != "支配する" ||
		plainName(r.Terms[1].Items[0].Atoms[0].Nominal.Terms[0]) != "父" {
		t.Fatal("nominal relations must stay inside their terms")
	}
	args := es[1].Left.Items[0].Atoms[0].Arguments
	if args[0].Term.Items[0].Atoms[0].Nominal == nil || args[0].Relation != nil || args[1].Relation == nil {
		t.Fatal("a nominal and a relation argument must remain distinct")
	}
	items := es[2].Relation.Terms[1].Items
	if !items[0].Uncertain || len(items[0].Atoms[0].Nominal.Terms[1].Items) != 2 ||
		!items[1].Atoms[0].Nominal.Operators[0].Negated || len(items[1].Atoms) != 2 {
		t.Fatal("lost nominal structure")
	}
	if es[3].Relation.Terms[1].Items[0].Atoms[0].Nominal.Terms[0].Items[0].Atoms[0].Nominal == nil ||
		es[4].Description != "説明 (補足)" {
		t.Fatal("lost nested nominal or description")
	}
}

func TestNominalKeepsListAndOperandOrder(t *testing.T) {
	f, err := Parse(`[[例]]
太郎 -[信じる]-> (A -> [B, C])
主張((A ~ B))
主張((B ~ A))`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	if len(es) != 3 {
		t.Fatalf("expected three outer statements, got %d", len(es))
	}
	right := es[0].Relation.Terms[1]
	if right.List || len(right.Items) != 1 || len(right.Items[0].Atoms) != 1 {
		t.Fatal(right)
	}
	inner := right.Items[0].Atoms[0].Nominal
	if inner == nil || !inner.Terms[1].List || len(inner.Terms[1].Items) != 2 {
		t.Fatal(inner)
	}
	for i, want := range [][2]string{{"A", "B"}, {"B", "A"}} {
		arg := es[i+1].Left.Items[0].Atoms[0].Arguments[0]
		r := arg.Term.Items[0].Atoms[0].Nominal
		if plainName(r.Terms[0]) != want[0] || plainName(r.Terms[1]) != want[1] {
			t.Fatal(r)
		}
	}
}

func TestParenthesizedDescription(t *testing.T) {
	f, err := Parse(`[[例]]
容疑 = (太郎 -[盗む]-> 宝石) ## 説明
証拠 = (補足) 証言を参照`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	for i, want := range []string{"(太郎 -[盗む]-> 宝石)", "(補足) 証言を参照"} {
		e := es[i]
		if e.Kind != "definition" || e.Description != want || e.Synonym || e.RightRelation != nil {
			t.Fatalf("unexpected definition: %+v", e)
		}
	}
}

func TestInvalidNominalization(t *testing.T) {
	for _, s := range []string{"(A -> B)", "X -> ()", "X -> (A)", "X -> (A -> )", "X -> (A -> B",
		"X -> (A -> B) C", "X -> (A, B)", "X -> (A = B)"} {
		if _, err := Parse("[[例]]\n" + s); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
