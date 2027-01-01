package mitema

import "testing"

func TestOrderedListsAndEmptyAssociations(t *testing.T) {
	f, err := Parse("[[X]]\n    球 -> [赤, 黒, 黒, 赤, 赤]\n    [A, B] -> C -> D\n    A -> []")
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	items := es[0].Relation.Terms[1].Items
	if len(items) != 5 {
		t.Fatal(items)
	}
	for i, want := range []string{"赤", "黒", "黒", "赤", "赤"} {
		if items[i].Atoms[0].Name.Parts[0] != want {
			t.Fatal(items)
		}
	}
	r := es[1].Relation
	if len(r.Operators) != 2 || len(r.Terms[0].Items) != 2 || plainName(r.Terms[1]) != "C" || plainName(r.Terms[2]) != "D" {
		t.Fatal(r)
	}
	if right := es[2].Relation.Terms[1]; !right.List || len(right.Items) != 0 {
		t.Fatal(right)
	}
}

func TestMissingAssociationTarget(t *testing.T) {
	for _, s := range []string{"A ->", "A ->\n", "A -> #保留"} {
		if _, err := Parse("[[X]]\n    " + s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestGroupedCombination(t *testing.T) {
	f, err := Parse("[[X]]\n    人間 + (馬 - 頭) -> 像\n    時計 - 針 : 針\n    F((A - (B + C))?)\n    X -> (A - B -> C)")
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	a := es[0].Relation.Terms[0].Items[0].Atoms
	if len(a) != 2 || a[1].Group == nil || a[1].Group.Atoms[0].Name.Parts[0] != "馬" || !a[1].Group.Atoms[1].Absent {
		t.Fatal(a)
	}
	r := es[1].Relation
	if !r.Terms[0].Items[0].Atoms[1].Absent || plainName(r.Terms[1]) != "針" {
		t.Fatal(r)
	}
	arg := es[2].Left.Items[0].Atoms[0].Arguments[0]
	if arg.Term.Items[0].Uncertainty != Uncertain || arg.Term.Items[0].Atoms[0].Group.Atoms[1].Group == nil ||
		es[3].Relation.Terms[1].Items[0].Atoms[0].RelationTerm == nil {
		t.Fatal(arg)
	}
	for _, s := range []string{"A -> (B - )", "A -> (B)", "A = [(B + C)]", "A -> B ->", "F(A ->)", "A -> B ~> C ->"} {
		if _, err := Parse("[[X]]\n    " + s); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
