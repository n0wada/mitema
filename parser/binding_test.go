package mitema

import "testing"

func TestNominalization(t *testing.T) {
	f, err := Parse(`[[例]]
(王 -[支配する]-> 民衆) ~ (父 -[支配する]-> 家族)
疑う((太郎 -> 宝石), 太郎 -> 宝石)
X -> [(A -> B, C)?, **(A not -> B?)** + C]
容疑 = ((太郎 -> 宝石) -> 疑い)
文 = 説明 (補足)`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Documents[0].Tops[0].Entries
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
	if es[3].Relation != nil || es[3].RightRelation.Terms[0].Items[0].Atoms[0].Nominal == nil ||
		es[4].Description != "説明 (補足)" {
		t.Fatal("binding must not assert its contents or alter descriptions")
	}
}

func TestBindingScope(t *testing.T) {
	f, err := Parse(`[[例]]
[事件]
@source(証言)
容疑 = (太郎 -[盗む]-> 宝石) # 最初
容疑 = 事件の仮説
容疑 = "疑い"
警察 -> 容疑
view 記者 {
  容疑 = (次郎 -> 時計)
}
[別件]
警察 -> 容疑
[事件]
"容疑"=(花子 -> 指輪)
警察 -> 容疑
view 記者 {
  警察 -> 容疑
}
[[別]]
[事件]
警察 -> 容疑`)
	if err != nil {
		t.Fatal(err)
	}
	tops := f.Documents[0].Tops
	ss := tops[0].Sections
	a, b := ss[0].Entries, ss[2].Entries
	if a[0].Kind != "binding" || len(a[0].Metadata) != 1 || len(a[0].Annotations) != 1 ||
		a[0].LookupBinding("容疑") != nil || a[3].LookupBinding("容疑") != a[0].RightRelation ||
		b[0].LookupBinding("容疑") != a[0].RightRelation || b[1].LookupBinding("容疑") != b[0].RightRelation {
		t.Fatal("rebinding must affect only subsequent references")
	}
	if ss[1].Entries[0].LookupBinding("容疑") != nil || tops[1].Sections[0].Entries[0].LookupBinding("容疑") != nil ||
		a[4].Children[0].LookupBinding("容疑") != nil ||
		b[2].Children[0].LookupBinding("容疑") != a[4].Children[0].RightRelation {
		t.Fatal("binding escaped its scope")
	}
}

func TestInvalidNominalization(t *testing.T) {
	for _, s := range []string{"(A -> B)", "X = ()", "X = (A)", "X = (A -> )", "X = (A -> B",
		"X = (A -> B) C", "A + B = (C -> D)", "F() = (A -> B)", "X -> (A, B)", "X -> (A = B)"} {
		if _, err := Parse("[[例]]\n" + s); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
