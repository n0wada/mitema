package mitema

import (
	"reflect"
	"testing"
)

func TestMultiwordNames(t *testing.T) {
	for _, pair := range [][2]string{
		{"North  Wind -[blows\tat]-> weary traveler", `"North Wind" -["blows at"]-> "weary traveler"`},
		{"North \\\n Wind not -> cold air?", `"North Wind" not -> "cold air"?`},
		{"cloaked traveler =[strong wind]=> traveler holding on", `"cloaked traveler" =["strong wind"]=> "traveler holding on"`},
		{"old clock - minute hand + fine sand => still time", `"old clock" - "minute hand" + "fine sand" => "still time"`},
		{"first act.last scene ~> final act.first scene", `"first act"."last scene" ~> "final act"."first scene"`},
		{"**red apple** ~ [green apple, red pear?]", `**"red apple"** ~ ["green apple", "red pear"?]`},
		{"do not enter -> warning sign", `"do not enter" -> "warning sign"`},
		{"not take off(blue cloak)", `not "take off"("blue cloak")`},
		{"first person |> call by(last name)", `"first person" |> "call by"("last name")`},
		{"first name = keep  the\tspacing", `"first name" = keep  the` + "\tspacing"},
	} {
		var trees [2]*File
		for i, src := range pair {
			var err error
			trees[i], err = Parse("[[X]]\n" + src)
			if err != nil {
				t.Fatalf("%q: %v", src, err)
			}
		}
		if !reflect.DeepEqual(trees[0], trees[1]) {
			t.Errorf("different parses for %q", pair)
		}
	}
}

func TestNameBoundaries(t *testing.T) {
	f, err := Parse(`[[The North Wind and the Sun]]
[First act.Last scene]
@source text(English edition)
view North Wind {
  "view" -> "two  spaces"
  "A+B" -> "well-being"
}
define give directions(station guide, lost traveler) {
  station guide -[gives directions to]-> lost traveler
}
give directions(station attendant, young visitor)`)
	if err != nil {
		t.Fatal(err)
	}
	top := f.Documents[0].Tops[0]
	sec := top.Sections[0]
	v, def, call := sec.Entries[0], sec.Entries[1], sec.Entries[2]
	if top.Name != "The North Wind and the Sun" || !reflect.DeepEqual(sec.Path.Parts, []string{"First act", "Last scene"}) ||
		plainName(v.Left) != "North Wind" || v.Metadata[0].Name != "source text" || v.Metadata[0].Value != "English edition" {
		t.Fatal("incorrect heading, view or metadata")
	}
	if plainName(v.Children[0].Relation.Terms[1]) != "two  spaces" || plainName(v.Children[1].Left) != "A+B" {
		t.Fatal("quoted text changed")
	}
	b, err := def.Bind(call.Left.Items[0].Atoms[0])
	if err != nil || b["lost traveler"].Name != "young visitor" {
		t.Fatalf("bindings: %v, %v", b, err)
	}
}
