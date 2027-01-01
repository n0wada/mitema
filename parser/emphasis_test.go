package mitema

import "testing"

func TestEmphasisScope(t *testing.T) {
	f, err := Parse(`[[X]]
    *剣* + **天秤** -> **剣 + 天秤**
    天秤 -> **[*公正*?, "**", *??*]**
    F(**"A*B"**?)
    説明 = **本文** ## *注釈*`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	r := entries[0].Relation
	atoms := r.Terms[0].Items[0].Atoms
	group := r.Terms[1].Items[0]
	if atoms[0].Emphasis != Emphasized || atoms[1].Emphasis != StronglyEmphasized || group.Emphasis != StronglyEmphasized || group.Atoms[0].Emphasis != NoEmphasis {
		t.Fatalf("wrong emphasis scope: %+v", r)
	}
	list := entries[1].Relation.Terms[1]
	if list.Emphasis != StronglyEmphasized || list.Items[0].Uncertainty != Uncertain || list.Items[0].Atoms[0].Emphasis != Emphasized || list.Items[1].Atoms[0].Name.Parts[0] != "**" || list.Items[1].Atoms[0].Emphasis != NoEmphasis || !list.Items[2].Unknown || list.Items[2].Emphasis != Emphasized {
		t.Fatalf("wrong list: %+v", list)
	}
	a := entries[2].Left.Items[0].Atoms[0].Arguments[0]
	if a.Name != "A*B" || a.Emphasis != StronglyEmphasized || a.Uncertainty != Uncertain {
		t.Fatalf("wrong argument: %+v", a)
	}
	if entries[3].Description != "**本文**" || commentText(t, entries[3].Annotations[0]) != "*注釈*" {
		t.Fatal("changed literal asterisks")
	}
	for _, rhs := range []string{"*A", "**A*", "*A**", "*****A****", "****A*****", "******A******", "*****A******", "A*B", "*A* ?", "**A+B** ?", "**[A]*", "**", "**A -> B**"} {
		if _, err := Parse("[[X]]\n    X -> " + rhs); err == nil {
			t.Errorf("accepted %q", rhs)
		}
	}
}

func TestHigherEmphasisLevels(t *testing.T) {
	f, err := Parse(`[[X]]
    ***A*** + ****B**** -> *****A + B*****
    A -> *****[****B****?, ***??***, "******"]*****
    *****F(***A***?)*****
    説明 = ******本文****** ## ******注釈******`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	r := entries[0].Relation
	atoms := r.Terms[0].Items[0].Atoms
	if atoms[0].Emphasis != EmphasisLevel3 || atoms[1].Emphasis != EmphasisLevel4 || r.Terms[1].Items[0].Emphasis != EmphasisLevel5 {
		t.Fatalf("wrong name or combination emphasis: %+v", r)
	}
	list := entries[1].Relation.Terms[1]
	if list.Emphasis != EmphasisLevel5 || list.Items[0].Uncertainty != Uncertain || list.Items[0].Atoms[0].Emphasis != EmphasisLevel4 || !list.Items[1].Unknown || list.Items[1].Emphasis != EmphasisLevel3 || list.Items[2].Atoms[0].Name.Parts[0] != "******" {
		t.Fatalf("wrong list emphasis: %+v", list)
	}
	call := entries[2].Left.Items[0].Atoms[0]
	arg := call.Arguments[0]
	if call.Emphasis != EmphasisLevel5 || arg.Emphasis != EmphasisLevel3 || arg.Uncertainty != Uncertain {
		t.Fatalf("wrong call or argument emphasis: %+v", call)
	}
	if entries[3].Description != "******本文******" || commentText(t, entries[3].Annotations[0]) != "******注釈******" {
		t.Fatal("changed literal asterisks")
	}
}

func TestListEmphasisInTables(t *testing.T) {
	f, err := Parse(`[[T]]
    **[A, B]** -> ***[*C*, *****D*****]***`)
	if err != nil {
		t.Fatal(err)
	}
	row := f.Tables().Statements[0]
	left, right := row.Elements[0], row.Elements[1]
	if row.Emphasis != 0 || left.Emphasis != 2 || right.Emphasis != 3 ||
		right.Elements[0].Emphasis != 1 || right.Elements[1].Emphasis != 5 {
		t.Fatal(row)
	}
}

func TestWholeRelationEmphasis(t *testing.T) {
	f, err := Parse(`[[T]]
    **A -> B**
    **A** -> B
@source(book)
    *** **[A,B]** x-> *****[*C*,D?]***** *** #tag
    ## note
    ****A -> B
    => C****
    *A | B | C*
    *****F(A)*****
define G(X) {
    **X -[sees]-> Y**
}
    **A -> B, C**`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	if entries[0].Emphasis != 2 || entries[1].Emphasis != 0 || entries[5].Emphasis != NoEmphasis ||
		entries[5].Left.Items[0].Atoms[0].Emphasis != EmphasisLevel5 {
		t.Fatal(entries)
	}
	rows := f.Tables().Statements
	want := []Emphasis{2, 0, 3, 4, 4, 4, 1, 5, 2, 2}
	if len(rows) != len(want) {
		t.Fatal(rows)
	}
	for i, level := range want {
		if rows[i].Emphasis != level {
			t.Errorf("row %d: got %d, want %d", i, rows[i].Emphasis, level)
		}
	}
	if rows[0].Elements[0].Emphasis != 0 || rows[1].Elements[0].Emphasis != 2 {
		t.Fatal(rows[:2])
	}
	r := rows[2]
	if r.Elements[0].Emphasis != 2 || r.Elements[1].Emphasis != 5 || r.Elements[1].Elements[0].Emphasis != 1 ||
		r.Tags[0] != "tag" || r.Note != "note" || r.Metadata[0].Value != "book" {
		t.Fatal(r)
	}
}

func TestInvalidWholeRelationEmphasis(t *testing.T) {
	for _, s := range []string{"**A -> B*", "*A -> B**", "******A -> B******", "**A -> B", "A -> B**", "**A -> B** -> C", "**A -> B**?", "F(**A -> B**)", "**A ~> B**", "**A = B**"} {
		if _, err := Parse("[[T]]\n    " + s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}
