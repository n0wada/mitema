package mitema_test

import (
	"mitema"
	"strings"
	"testing"
)

func TestRepeatedHeadingInfo(t *testing.T) {
	for _, src := range []string{
		"[[T]] #tag\n[[T]] #tag",
		"@source(a)\n[[T]]\n===\n[[T]]\n\"\"\"doc\"\"\"",
		"[[T]]\n[S.X] ## note\n[[T]]\n@id(x)\n[S.X]",
		"[[T]]\n[S]\n\"\"\"one\"\"\"\n[S]\n\"\"\"two\"\"\"",
	} {
		if _, err := mitema.Parse(src); err == nil || !strings.Contains(err.Error(), "一か所") {
			t.Errorf("expected heading conflict for %q, got %v", src, err)
		}
	}
}

func headings(t mitema.Tables) (rows []mitema.Schema) {
	for _, s := range t.Schemas {
		if s.Kind == "theme" || s.Kind == "section" {
			rows = append(rows, s)
		}
	}
	return
}

func TestSchemaKindsAndNamespaces(t *testing.T) {
	first, err := mitema.Parse(`[[T]]
[S]
F()
define F() like model
G()
---- A
"""first"""
=== R
"""one"""`)
	if err != nil {
		t.Fatal(err)
	}
	second, err := mitema.Parse(`---- A
"""second"""
=== R
"""two"""
---- B
=== R`)
	if err != nil {
		t.Fatal(err)
	}
	tables, err := mitema.BuildTables(first, second)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for i, s := range tables.Schemas {
		counts[s.Kind]++
		if s.ID != i+1 || (s.Elements == nil) != (s.Kind == "schema" && s.Name == "G") {
			t.Fatalf("unexpected ID or signature: %+v", s)
		}
		switch s.Kind {
		case "space":
			if s.Name != s.Space || (s.Space == "A" && strings.Join(s.Doc, ",") != "first,second") {
				t.Fatal(s)
			}
		case "realm":
			want := ""
			if s.Space == "A" {
				want = "one,two"
			}
			if s.Name != s.Realm || strings.Join(s.Doc, ",") != want {
				t.Fatal(s)
			}
		}
	}
	if len(counts) != 6 || counts["builtin"] == 0 || counts["space"] != 3 || counts["realm"] != 3 ||
		counts["theme"] != 1 || counts["section"] != 1 || counts["schema"] != 2 {
		t.Fatal(counts)
	}
}

func TestSectionRows(t *testing.T) {
	parse := func(src string) *mitema.File {
		t.Helper()
		f, err := mitema.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	a := parse(`=== R
"""realm"""
[[T]]
A -> B
[S.X.Y]
B -> C #entry
["S.X.Y"] #literal
[__top_level]
[[Empty]]`)
	b := parse(`=== R
"""again"""
[[T]] #theme
"""theme doc"""
@source(book)
[S.X.Y] #tag ## note
"""one"""
"""two"""
define F(X) {
 X -> B
}
C -> D
[S.X.Y]
=== Other
[[T]] #other`)
	tables, err := mitema.BuildTables(a, b)
	if err != nil {
		t.Fatal(err)
	}
	rows := headings(tables)
	if len(rows) != 6 || rows[0].Section != nil || rows[0].Doc[0] != "theme doc" || rows[0].Tags[0] != "theme" ||
		*rows[2].Section != "S.X.Y" || *rows[3].Section != "__top_level" || rows[4].Theme != "Empty" || rows[5].Realm != "Other" {
		t.Fatal(rows)
	}
	s := rows[1]
	if s.ID != rows[0].ID+1 || *s.Section != "S" || strings.Join(s.Subsections, ".") != "X.Y" || s.Metadata[0].Value != "book" ||
		s.Tags[0] != "tag" || s.Comment[0] != "note" || strings.Join(s.Doc, ",") != "one,two" {
		t.Fatal(s)
	}
	d := tables.Schemas[tables.Statements[2].SectionID-1]
	st := tables.Statements
	if len(st) != 4 || st[0].SectionID != rows[0].ID || st[1].Tags[0] != "entry" || d.Name != "F" || st[3].ID <= st[2].ID || st[1].SectionID != s.ID || st[3].SectionID != s.ID {
		t.Fatal(st)
	}
	for _, r := range []mitema.Row{d.Row, st[2].Row, st[3].Row} {
		if *d.Section != "S" || d.Subsections[1] != "Y" || len(r.Metadata)+len(r.Tags)+len(r.Comment) != 0 {
			t.Fatal(r)
		}
	}
	for _, src := range []string{"=== R\n[[T]] ## note", "=== R\n[[T]]\n[S.X.Y] #dup"} {
		c := parse(src)
		for _, pair := range [][]*mitema.File{{b, c}, {c, b}} {
			if _, err := mitema.BuildTables(pair...); err == nil || !strings.Contains(err.Error(), "ファイル2") || !strings.Contains(err.Error(), "ファイル1") {
				t.Errorf("expected both locations, got %v", err)
			}
		}
	}
}

func TestStatementTables(t *testing.T) {
	f, err := mitema.Parse(`=== R
[[T]]
[S.X]
define F(A => B, C) {
"""doc"""
 A -> C
}
@id(test)
[A,B] -> ?? -> C #tag ## note
A -> ??
?? -> C
A -> []
A not -> B?
A | B | C
F(A => B, G([X,Y]))
A ~> B {
 C -> D
}`)
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	d := tables.Schemas[tables.Statements[0].SectionID-1]
	if d.Name != "F" || d.Doc[0] != "doc" || len(d.Elements) != 2 || d.Elements[0].Elements[1].Type != "parameter" || tables.Statements[0].Elements[0].Type != "parameter" {
		t.Fatalf("schema: %+v", d)
	}
	rows := tables.Statements[1:]
	if len(rows) != 8 {
		t.Fatal(len(rows))
	}
	for i, seq := range []int{1, 2, 0, 0} {
		r := rows[i]
		if r.Sequence != seq || (seq == 0) != (r.ChainID == 0) || seq != 0 && r.ChainID != rows[0].ChainID {
			t.Fatal(i, r)
		}
	}
	owner := tables.Schemas[rows[0].SectionID-1]
	if owner.Realm != "R" || owner.Theme != "T" || owner.Subsections[0] != "X" || rows[0].Elements[0].Elements[1].Value != "B" || rows[1].Elements[0].Type != "unknown" || rows[1].Tags[0] != "tag" || rows[0].Comment[0] != "note" || rows[0].Metadata[0].Value != "test" {
		t.Fatal("scope, ordering or annotations")
	}
	if rows[4].Status != "uncertain" || !rows[4].Negated || len(rows[5].Elements) != 3 {
		t.Fatal("status or grouping")
	}
	if rows[7].Children[0].SectionID != owner.ID || rows[7].Children[0].SchemaID != rows[7].SchemaID {
		t.Fatal("mapping child IDs")
	}
	if rows[6].Elements[1].Elements[0].Type != "list" || rows[7].Children[0].Elements[1].Value != "D" {
		t.Fatal("nested elements")
	}
}

func TestCombinationApplications(t *testing.T) {
	f, err := mitema.Parse(`[[X]]
時計 - 針 + 砂 => 永遠
F(人間 + (馬 - 頭))
影 -> **火** + 人形? #タグ ## 注釈
define G(X) {
 X - (A + B) -> C
}`)
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	check := func(e mitema.Element, name string) {
		t.Helper()
		if e.Type != "application" || e.Schema != name || len(e.Elements) != 2 {
			t.Fatalf("expected %s: %+v", name, e)
		}
	}
	rows := tables.Statements
	if len(rows) != 4 {
		t.Fatal(len(rows))
	}
	clock := rows[0].Elements[0]
	check(clock, "組み合わせ")
	check(clock.Elements[0], "欠如")
	if clock.Elements[0].Elements[1].Value != "針" || clock.Elements[1].Value != "砂" {
		t.Fatal(clock)
	}
	human := rows[1].Elements[0]
	check(human, "組み合わせ")
	check(human.Elements[1], "欠如")
	fire := rows[2].Elements[1]
	check(fire, "組み合わせ")
	if !fire.Uncertain || fire.Elements[0].Emphasis != 2 || rows[2].Tags[0] != "タグ" {
		t.Fatal(fire)
	}
	if tables.Schemas[rows[3].SectionID-1].Name != "G" {
		t.Fatal("wrong declaration owner")
	}
	body := rows[3].Elements[0]
	check(body, "欠如")
	check(body.Elements[1], "組み合わせ")
	if body.Elements[0].Type != "parameter" {
		t.Fatal(body)
	}
}

func TestSchemaOwnershipAndResolution(t *testing.T) {
	a, err := mitema.Parse(`---- A
[[T]]
F()
[S]
G(F())
G(X,Y)
A =[G()]=> B
define F() like model.F
define H(X) {
 G(X)
}
---- B
[[T]]
F()`)
	if err != nil {
		t.Fatal(err)
	}
	other, err := mitema.Parse("---- A\n[[T]]\nF()")
	if err != nil {
		t.Fatal(err)
	}
	tables, err := mitema.BuildTables(a, other)
	if err != nil {
		t.Fatal(err)
	}
	rows := tables.Statements
	if len(rows) != 7 {
		t.Fatal(len(rows))
	}
	for _, r := range rows {
		if r.SectionID <= 0 || r.SchemaID <= 0 {
			t.Fatal(r)
		}
	}
	f := tables.Schemas[rows[0].SchemaID-1]
	g := tables.Schemas[rows[1].SchemaID-1]
	if f.Kind != "schema" || f.Elements == nil || len(f.Elements) != 0 || rows[1].Elements[0].AppliedSchemaID != f.ID {
		t.Fatal(f)
	}
	if g.Kind != "schema" || g.Elements != nil || g.Name != "G" || rows[2].SchemaID != g.ID || rows[3].Elements[2].AppliedSchemaID != g.ID || rows[4].SchemaID != g.ID {
		t.Fatal(g)
	}
	if tables.Schemas[rows[3].SchemaID-1].Operator != "==>" || tables.Schemas[rows[4].SectionID-1].Name != "H" {
		t.Fatal("wrong target or owner")
	}
	if rows[0].SectionID != rows[6].SectionID || rows[5].SchemaID == rows[6].SchemaID {
		t.Fatal("heading or declaration scope")
	}
	for _, r := range rows[5:] {
		if target := tables.Schemas[r.SchemaID-1]; target.Kind != "schema" || target.Elements != nil {
			t.Fatal("external declaration used")
		}
	}
	n := 0
	for _, s := range tables.Schemas {
		if s.Kind == "schema" && s.Elements == nil {
			n++
		}
	}
	if n != 3 {
		t.Fatal(n)
	}
}
