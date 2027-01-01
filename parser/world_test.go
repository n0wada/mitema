package mitema_test

import (
	"mitema"
	"slices"
	"strings"
	"testing"
)

func TestWorldMarkerAndArrow(t *testing.T) {
	f, err := mitema.Parse("---- S\n=== R\n[[T]]\n    A --> B\n    C = ---- text")
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	if len(entries) != 2 || entries[0].Relation.Operators[0].Kind != "-->" || entries[1].Description != "---- text" {
		t.Fatal(entries)
	}
}

func TestWorldBoundaries(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		f, err := mitema.Parse(strings.Join([]string{
			"=== D", "[[T]]", "    A = implicit",
			"----\tSocial  Science #1  ", `## world`, "=== D", `## realm`,
			"[[T]]", "    A = named", "---- B", "===", "[[T]]", "    A = reset",
			"----", "===", "[[T]]", "    A==== text",
		}, nl))
		if err != nil {
			t.Fatal(err)
		}
		worlds := f.Worlds
		if len(worlds) != 4 || worlds[0].Name != "" || worlds[1].Name != "Social  Science #1" ||
			worlds[1].Annotations[0].Text == nil || *worlds[1].Annotations[0].Text != "world" ||
			worlds[1].Realms[0].Annotations[0].Text == nil || *worlds[1].Realms[0].Annotations[0].Text != "realm" ||
			worlds[2].Realms[0].Name != "" || worlds[3].Name != "" {
			t.Fatalf("worlds: %+v", worlds)
		}
		tables := f.Tables()
		if len(headings(tables)) != 4 || len(tables.Statements) != 4 || tables.Statements[3].Elements[1].Value != "=== text" {
			t.Fatalf("statements: %+v", tables.Statements)
		}
	}
	for _, src := range []string{"====", "==== A", "--- A", "----Bad", "----- A", "[[T]]\n---- S\n    A -> B", "[[T]]\n@id(a)\n---- S", "[[T]]\ndefine F(X) {\n---- S\n}"} {
		if _, err := mitema.Parse(src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestNamespaceContents(t *testing.T) {
	for _, prefix := range []string{"", "=== R\n", "---- W\n", "---- W\n=== R\nopen A.B\n"} {
		for _, body := range []string{"\n## note", "\n#tag", "@id(x)", "@id(x)\nopen C.D", "@id(x)\n=== S", "@id(x)\n\n[[T]]", "[S]", "    A -> B"} {
			if _, err := mitema.Parse(prefix + body); err == nil {
				t.Errorf("accepted %q", prefix+body)
			}
		}
	}
	for _, body := range []string{"[[T]]", "@id(x)\n[[T]]", "open A.B", "open A.B\n[[T]]"} {
		if _, err := mitema.Parse("=== R\n[[Old]]\n---- W\n## doc\n\n" + body); err == nil {
			t.Errorf("accepted %q directly in world", body)
		}
	}
	if _, err := mitema.Parse(`---- W
## world

===
## realm
open A.B
[[T]] ## note
    B::F()`); err != nil {
		t.Fatal(err)
	}
}

func TestFirstThemeMetadata(t *testing.T) {
	for _, prefix := range []string{"", "=== R\n", "---- W\n=== R\nopen A.B\n"} {
		f, err := mitema.Parse(prefix + "@id(grade1)\n@source(book)\n[[小学1年]]")
		if err != nil {
			t.Fatal(err)
		}
		meta := f.Worlds[0].Realms[0].Themes[0].Metadata
		if len(meta) != 2 || meta[0].Name != "id" || meta[0].Value != "grade1" ||
			meta[1].Name != "source" || meta[1].Value != "book" {
			t.Errorf("prefix %q: unexpected theme metadata %+v", prefix, meta)
		}
	}
}

func TestWorldScopeAndTables(t *testing.T) {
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
	b := parse("---- A\n=== D\n[[T]]\n[S.X]\n    X = latest\ndefine F(X) {\n    X -> Y\n}\n    F(X)")
	scope := mitema.Scope{World: "A", Realm: "D", Theme: "T", Section: mitema.Name{Parts: []string{"S", "X"}}}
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
	if len(headings(tables)) != 4 || len(tables.Statements) != 4 || tables.Declarations[tables.Statements[0].OwnerID-1].World != "B" ||
		tables.Statements[0].Elements[1].Value != "keep" || tables.Statements[1].Elements[1].Value != "latest" {
		t.Fatal(tables.Statements)
	}
	d := tables.Declarations[len(tables.Declarations)-1]
	for _, r := range []mitema.Declaration{headings(tables)[1], d, tables.Declarations[tables.Statements[2].OwnerID-1], tables.Declarations[tables.Statements[3].OwnerID-1]} {
		if r.World != "A" || r.Realm != "D" || r.Theme != "T" || !slices.Equal(r.Section, []string{"S", "X"}) {
			t.Fatal(r)
		}
	}
	if _, err := mitema.BuildTables(a, parse("---- A\n=== D\n[[T]]\n[S.X] #dup")); err == nil {
		t.Fatal("expected a conflict in the same world and realm")
	}
}
