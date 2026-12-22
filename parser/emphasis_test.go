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
	entries := f.Spaces[0].Realms[0].Themes[0].Entries
	r := entries[0].Relation
	atoms := r.Terms[0].Items[0].Atoms
	group := r.Terms[1].Items[0]
	if atoms[0].Emphasis != Emphasized || atoms[1].Emphasis != StronglyEmphasized || group.Emphasis != StronglyEmphasized || group.Atoms[0].Emphasis != NoEmphasis {
		t.Fatalf("wrong emphasis scope: %+v", r)
	}
	list := entries[1].Relation.Terms[1]
	if list.Emphasis != StronglyEmphasized || !list.Items[0].Uncertain || list.Items[0].Atoms[0].Emphasis != Emphasized || list.Items[1].Atoms[0].Name.Parts[0] != "**" || list.Items[1].Atoms[0].Emphasis != NoEmphasis || !list.Items[2].Unknown || list.Items[2].Emphasis != Emphasized {
		t.Fatalf("wrong list: %+v", list)
	}
	a := entries[2].Left.Items[0].Atoms[0].Arguments[0]
	if a.Name != "A*B" || a.Emphasis != StronglyEmphasized || !a.Uncertain {
		t.Fatalf("wrong argument: %+v", a)
	}
	if entries[3].Description != "**本文**" || entries[3].Annotations[0].Text != "*注釈*" {
		t.Fatal("changed literal asterisks")
	}
	for _, rhs := range []string{"*A", "**A*", "*A**", "*****A****", "****A*****", "******A******", "*****A******", "A*B", "*A* ?", "**A+B** ?", "**[A]*", "**", "**A -> B**"} {
		if _, err := Parse("[[X]]\nX -> " + rhs); err == nil {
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
	entries := f.Spaces[0].Realms[0].Themes[0].Entries
	r := entries[0].Relation
	atoms := r.Terms[0].Items[0].Atoms
	if atoms[0].Emphasis != EmphasisLevel3 || atoms[1].Emphasis != EmphasisLevel4 || r.Terms[1].Items[0].Emphasis != EmphasisLevel5 {
		t.Fatalf("wrong name or combination emphasis: %+v", r)
	}
	list := entries[1].Relation.Terms[1]
	if list.Emphasis != EmphasisLevel5 || !list.Items[0].Uncertain || list.Items[0].Atoms[0].Emphasis != EmphasisLevel4 || !list.Items[1].Unknown || list.Items[1].Emphasis != EmphasisLevel3 || list.Items[2].Atoms[0].Name.Parts[0] != "******" {
		t.Fatalf("wrong list emphasis: %+v", list)
	}
	call := entries[2].Left.Items[0].Atoms[0]
	arg := call.Arguments[0]
	if call.Emphasis != EmphasisLevel5 || arg.Emphasis != EmphasisLevel3 || !arg.Uncertain {
		t.Fatalf("wrong call or argument emphasis: %+v", call)
	}
	if entries[3].Description != "******本文******" || entries[3].Annotations[0].Text != "******注釈******" {
		t.Fatal("changed literal asterisks")
	}
}
