package mitema

import (
	"reflect"
	"testing"
)

func TestRealmSeparatorAndColonOperators(t *testing.T) {
	f, err := Parse(`[[T]]
    R::T.X:S::U.Y
    R::T.X:=属性
    R::T.X:>例
define F() like "A::B"::T."C::D"`)
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	for i, op := range []string{":", ":=", ":>"} {
		row := tables.Statements[i]
		if tables.Declarations[row.SchemaID-1].Name != op || row.Elements[0].Path.Realm != "R" {
			t.Fatal(row)
		}
	}
	if tables.Statements[0].Elements[1].Path.Realm != "S" ||
		!matchesModel(tables.Declarations[len(tables.Declarations)-1].Like, "", "A::B", []string{"T"}, "C::D") {
		t.Fatal("lost a realm qualifier or a quoted separator")
	}
}

func TestQualifiedPaths(t *testing.T) {
	f, err := Parse(`[[T]]
[A.B]
    S.R::Theme.Section.X -> R::Theme.X
    Theme.Section.X -> "A/B"
    [R::Theme] -> X
define F(X = [S.R::Theme.X]) like "S.1"."R/2"::Theme.Model
    F((A = [S.R::Theme.X]))
    F((A = [S.Q::Theme.X]))
    F((A = [R::Theme.X]))
    X = [S.R::Theme.X]`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Sections[0].Entries
	want := []Name{{World: "S", Realm: "R", Parts: []string{"Theme", "X"}}}
	if !reflect.DeepEqual(es[7].SynonymPaths, want) || es[7].Description != "" {
		t.Fatal(es[7])
	}
	formal := es[3].Signature.Arguments[0].Definition
	actual := es[4].Left.Items[0].Atoms[0].Arguments[0].Definition
	if formal == nil || actual == nil || !reflect.DeepEqual(formal.SynonymPaths, want) || !reflect.DeepEqual(actual.SynonymPaths, want) {
		t.Fatal(formal, actual)
	}
	for i, e := range es[4:7] {
		_, err := es[3].Bind(e.Left.Items[0].Atoms[0])
		if (err == nil) != (i == 0) {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	tables := f.Tables()
	rows := tables.Statements
	left, right := rows[0].Elements[0], rows[0].Elements[1]
	if left.Path.World != "S" || left.Path.Realm != "R" || !reflect.DeepEqual(left.Path.Parts, []string{"Theme", "Section", "X"}) ||
		right.Path.World != "" || right.Path.Realm != "R" || !reflect.DeepEqual(right.Path.Parts, []string{"Theme", "X"}) {
		t.Fatal(left, right)
	}
	local := rows[1].Elements[0]
	if local.Path.World != "" || local.Path.Realm != "" || !reflect.DeepEqual(local.Path.Parts, left.Path.Parts) || rows[1].Elements[1].Value != "A/B" ||
		rows[2].Elements[0].Elements[0].Type != "path" {
		t.Fatal(rows[1:3])
	}
	d := tables.Declarations[rows[3].SchemaID-1]
	if !matchesModel(d.Like, "S.1", "R/2", []string{"Theme"}, "Model") {
		t.Fatal(d)
	}
}

func TestQualifiedPathIdentity(t *testing.T) {
	f, err := Parse("[[T]]\n    F(R::A) = old\n    F(S.R::A) = keep\n    F(R::A) = new")
	if err != nil {
		t.Fatal(err)
	}
	if rows := f.Tables().Statements; len(rows) != 2 || rows[0].Elements[1].Value != "keep" || rows[1].Elements[1].Value != "new" {
		t.Fatal(rows)
	}
}

func TestInvalidQualifiedPaths(t *testing.T) {
	for _, src := range []string{"    R/T.X -> Y", "define F() like R/T.F", "[R::T]", "    ::T -> X", "    R:: -> X", "    S.R.Q::T -> X", "R::T::X -> X", "    R::T()", "    F(R::T?)", "define F() like R::"} {
		if _, err := Parse("[[T]]\n" + src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestMultiwordNames(t *testing.T) {
	for _, pair := range [][2]string{
		{"North  Wind -[blows\tat]-> weary traveler", `"North Wind" -["blows at"]-> "weary traveler"`},
		{"North Wind\n x-> cold air?", `"North Wind" x-> "cold air"?`},
		{"cloaked traveler =[strong wind]=> traveler holding on", `"cloaked traveler" =["strong wind"]=> "traveler holding on"`},
		{"old clock - minute hand + fine sand => still time", `"old clock" - "minute hand" + "fine sand" => "still time"`},
		{"first act.last scene ~> final act.first scene", `"first act"."last scene" ~> "final act"."first scene"`},
		{"**red apple** ~ [green apple, red pear?]", `**"red apple"** ~ ["green apple", "red pear"?]`},
		{"do not enter -> warning sign", `"do not enter" -> "warning sign"`},
		{"not take off(blue cloak)", `"not take off"("blue cloak")`},
		{"call by(first person, last name)", `"call by"("first person", "last name")`},
		{"first name = keep  the\tspacing", `"first name" = keep  the` + "\tspacing"},
	} {
		var trees [2]*File
		for i, src := range pair {
			var err error
			trees[i], err = Parse("[[X]]\n    " + src)
			if err != nil {
				t.Fatalf("%q: %v", src, err)
			}
		}
		if !reflect.DeepEqual(trees[0].Worlds, trees[1].Worlds) || !reflect.DeepEqual(trees[0].Annotations, trees[1].Annotations) {
			t.Errorf("different parses for %q", pair)
		}
	}
}

func TestNameBoundaries(t *testing.T) {
	f, err := Parse(`[[The North Wind and the Sun]]
[First act.Last scene]
@source text(English edition)
    North Wind -> "two  spaces"
    "A+B" -> "well-being"
define give directions(station guide, lost traveler) {
    station guide -[gives directions to]-> lost traveler
}
    give directions(station attendant, young visitor)`)
	if err != nil {
		t.Fatal(err)
	}
	theme := f.Worlds[0].Realms[0].Themes[0]
	sec := theme.Sections[0]
	v, def, call := sec.Entries[0], sec.Entries[2], sec.Entries[3]
	if theme.Name != "The North Wind and the Sun" || !reflect.DeepEqual(sec.Path.Parts, []string{"First act", "Last scene"}) ||
		plainName(v.Relation.Terms[0]) != "North Wind" || v.Metadata[0].Name != "source text" || v.Metadata[0].Value != "English edition" {
		t.Fatal("incorrect heading, name or metadata")
	}
	if plainName(v.Relation.Terms[1]) != "two  spaces" || plainName(sec.Entries[1].Relation.Terms[0]) != "A+B" {
		t.Fatal("quoted text changed")
	}
	b, err := def.Bind(call.Left.Items[0].Atoms[0])
	if err != nil || b["lost traveler"].Name != "young visitor" {
		t.Fatalf("bindings: %v, %v", b, err)
	}
}
