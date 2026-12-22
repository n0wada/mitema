package mitema_test

import (
	"mitema"
	"strings"
	"testing"
)

func TestSpaceMarkerAndArrow(t *testing.T) {
	f, err := mitema.Parse("---- S\n=== R\n[[T]]\nA --> B\nC = ---- text")
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Spaces[0].Realms[0].Themes[0].Entries
	if len(entries) != 2 || entries[0].Relation.Operators[0].Kind != "-->" || entries[1].Description != "---- text" {
		t.Fatal(entries)
	}
}

func TestSpaceBoundaries(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		f, err := mitema.Parse(strings.Join([]string{
			"=== D", "[[T]]", "A = implicit",
			"  ----\tSocial  Science #1  ", `"""space"""`, "=== D", `"""realm"""`,
			"[[T]]", "A = named", "---- B", "[[T]]", "A = reset",
			"----", "[[T]]", "A==== text",
		}, nl))
		if err != nil {
			t.Fatal(err)
		}
		spaces := f.Spaces
		if len(spaces) != 4 || spaces[0].Name != "" || spaces[1].Name != "Social  Science #1" ||
			spaces[1].DocComments[0].Text != "space" || spaces[1].Realms[0].DocComments[0].Text != "realm" ||
			spaces[2].Realms[0].Name != "" || spaces[3].Name != "" {
			t.Fatalf("spaces: %+v", spaces)
		}
		tables := f.Tables()
		if len(headings(tables)) != 4 || len(tables.Statements) != 4 || tables.Statements[3].Elements[1].Value != "=== text" {
			t.Fatalf("statements: %+v", tables.Statements)
		}
	}
	for _, src := range []string{"====", "==== A", "--- A", "----Bad", "----- A", "[[T]]\n---- S\nA -> B", "[[T]]\n@id(a)\n---- S", "[[T]]\ndefine F(X) {\n---- S\n}"} {
		if _, err := mitema.Parse(src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestSpaceScopeAndTables(t *testing.T) {
	parse := func(src string) *mitema.File {
		t.Helper()
		f, err := mitema.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	a := parse(`---- A
=== D
[[T]] #one
[S.X] #first
X = old
---- B
=== D
[[T]] #two
[S.X] #second
X = keep
---- A
=== D
[[T]]
[S.X]
X = local`)
	b := parse("---- A\n=== D\n[[T]]\n[S.X]\nX = latest\ndefine F(X) {\nX -> Y\n}\nF(X)")
	scope := mitema.Scope{Space: "A", Realm: "D", Theme: "T", Section: mitema.Name{Parts: []string{"S", "X"}}}
	if entries := scope.Entries(a); len(entries) != 1 || entries[0].Description != "local" {
		t.Fatal(entries)
	}
	if entries := scope.Entries(a, b); len(entries) != 3 || entries[0].Description != "latest" {
		t.Fatal(entries)
	}
	tables, err := mitema.BuildTables(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(headings(tables)) != 4 || len(tables.Statements) != 4 || tables.Schemas[tables.Statements[0].SectionID-1].Space != "B" ||
		tables.Statements[0].Elements[1].Value != "keep" || tables.Statements[1].Elements[1].Value != "latest" {
		t.Fatal(tables.Statements)
	}
	d := tables.Schemas[len(tables.Schemas)-1]
	for _, r := range []mitema.Schema{headings(tables)[1], d, tables.Schemas[tables.Statements[2].SectionID-1], tables.Schemas[tables.Statements[3].SectionID-1]} {
		if r.Space != "A" || r.Realm != "D" || r.Theme != "T" || *r.Section != "S" || r.Subsections[0] != "X" {
			t.Fatal(r)
		}
	}
	if _, err := mitema.BuildTables(a, parse("---- A\n=== D\n[[T]]\n[S.X] #dup")); err == nil {
		t.Fatal("expected a conflict in the same space and realm")
	}
}
