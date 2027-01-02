package mitema_test

import (
	"mitema"
	"slices"
	"strings"
	"testing"
)

func TestLiteralLabelInDefine(t *testing.T) {
	tables := parseTables(t, `[[T]]
define F(X) {
    X -[X]-> B
    G(X =[X]=> B =[X()]=> C)
}`)
	edge := tables.Statements[0].Elements
	if edge[0].Type != "parameter" || edge[2].Type != "name" || edge[2].Value != "X" {
		t.Fatal(edge)
	}
	ops := tables.Statements[1].Elements[0].Operators
	call, ok := ops[1].Label.(*mitema.Element)
	if ops[0].Label != "X" || !ok || call.Type != "application" || call.Schema != "X" || len(call.Elements) != 0 {
		t.Fatal(ops)
	}
}

func TestMappingRelationChildren(t *testing.T) {
	f, err := mitema.Parse(`[[類推]]
    水道系 ~> 電気回路 {
    水 ~> 電荷
    水流 ~> 電流
    水圧差 ~> 電位差
    ポンプ ~> 電池

    水圧差 -[生じさせる]-> 水流
      ~> 電位差 -[生じさせる]-> 電流

    ポンプ -[生み出す]-> 水圧差
      ~> 電池 -[生み出す]-> 電位差
}`)
	if err != nil {
		t.Fatal(err)
	}
	rows := f.Tables().Statements
	parent, children := rows[0], rows[1:]
	if len(children) != 6 || children[0].Elements[1].Value != "電荷" {
		t.Fatal(parent)
	}
	for i, label := range []string{"生じさせる", "生み出す"} {
		child := children[i+4]
		if parent.Elements[2].Elements[i+4].StatementID != child.ID || child.SchemaID != parent.SchemaID || len(child.Elements) != 2 {
			t.Fatal(child)
		}
		for _, side := range child.Elements {
			if side.Type != "relation" || side.Operators[0].Label != label {
				t.Fatal(side)
			}
		}
	}
	if children[4].Elements[1].Elements[1].Value != "電流" {
		t.Fatal(children[4])
	}
}

func TestMappingOptionalDetails(t *testing.T) {
	f, err := mitema.Parse("[[T]]\n    A ~> B\n    A ~> B {\n}\n    A -> B ~> C -> D")
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	rows := tables.Statements
	if len(rows) != 3 || len(rows[0].Elements) != 2 || len(rows[1].Elements) != 3 || len(rows[2].Elements) != 2 {
		t.Fatal(rows)
	}
	details := rows[1].Elements[2]
	params := tables.Declarations[rows[0].SchemaID-1].Elements
	if details.Type != "list" || details.Elements == nil || len(details.Elements) != 0 || len(params) != 3 || params[2].Value != "対応内訳" {
		t.Fatal(details, params)
	}
}

func TestMappingReferences(t *testing.T) {
	f, err := mitema.Parse(`[[T]]
    A ~> B {
    C ~> D
    E ~> F
}
    A ~> B {
    C ~> G
}`)
	if err != nil {
		t.Fatal(err)
	}
	rows := f.Tables().Statements
	if len(rows) != 5 || rows[0].ID == rows[3].ID {
		t.Fatalf("expected two distinct mappings: %+v", rows)
	}
	for _, group := range [][]mitema.Statement{rows[:3], rows[3:]} {
		parent, children := group[0], group[1:]
		if len(parent.Elements) != 3 || parent.Elements[2].Type != "list" || len(parent.Elements[2].Elements) != len(children) {
			t.Fatalf("unexpected mapping: %+v", parent)
		}
		for i, child := range children {
			ref := parent.Elements[2].Elements[i]
			if ref.Type != "statement" || ref.StatementID != child.ID || child.OwnerID != parent.OwnerID {
				t.Fatalf("mapping %d has child %+v", parent.ID, child)
			}
		}
	}
}

func TestRepeatedHeadingInfo(t *testing.T) {
	for _, src := range []string{
		"[[T]] #tag\n[[T]] #tag",
		"@source(a)\n[[T]]\n===\n[[T]]\n## doc",
		"[[T]]\n[S.X] ## note\n[[T]]\n@id(x)\n[S.X]",
		"[[T]]\n[S]\n## one\n[S]\n## two",
	} {
		if _, err := mitema.Parse(src); err == nil || !strings.Contains(err.Error(), "一か所") {
			t.Errorf("expected heading conflict for %q, got %v", src, err)
		}
	}
}

func headings(t mitema.Tables) (rows []mitema.Declaration) {
	for _, s := range t.Declarations {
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
#a ## first
=== R
## one`)
	if err != nil {
		t.Fatal(err)
	}
	second, err := mitema.Parse(`---- A
#b ## second
=== R
## two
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
	for i, s := range tables.Declarations {
		counts[s.Kind]++
		if s.ID != i+1 || s.Elements == nil || s.Section == nil {
			t.Fatalf("unexpected ID or signature: %+v", s)
		}
		switch s.Kind {
		case "world":
			if s.Name != s.World || (s.World == "A" && (s.Note != "first\n\nsecond" || !slices.Equal(s.Tags, []string{"a", "b"}))) {
				t.Fatal(s)
			}
		case "realm":
			want := ""
			if s.World == "A" {
				want = "one\n\ntwo"
			}
			if s.Name != s.Realm || s.Note != want {
				t.Fatal(s)
			}
		}
	}
	if len(counts) != 6 || counts["builtin"] == 0 || counts["world"] != 3 || counts["realm"] != 3 ||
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
## realm
[[T]]
    A -> B
[S.X.Y]
    B -> C #entry
["S.X.Y"] #literal
[__top_level]
[[Empty]]`)
	b := parse(`=== R
## again
[[T]] #theme
## theme doc
@source(book)
[S.X.Y] #tag ## note
## one
## two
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
	if len(rows) != 6 || len(rows[0].Section) != 0 || rows[0].Note != "theme doc" || rows[0].Tags[0] != "theme" ||
		!slices.Equal(rows[2].Section, []string{"S.X.Y"}) || !slices.Equal(rows[3].Section, []string{"__top_level"}) || rows[4].Theme != "Empty" || rows[5].Realm != "Other" {
		t.Fatal(rows)
	}
	s := rows[1]
	if s.ID != rows[0].ID+1 || !slices.Equal(s.Section, []string{"S", "X", "Y"}) || s.Metadata[0].Value != "book" ||
		s.Tags[0] != "tag" || s.Note != "note\none\ntwo" {
		t.Fatal(s)
	}
	d := tables.Declarations[tables.Statements[2].OwnerID-1]
	st := tables.Statements
	if len(st) != 4 || st[0].OwnerID != rows[0].ID || st[1].Tags[0] != "entry" || d.Name != "F" || st[3].ID <= st[2].ID || st[1].OwnerID != s.ID || st[3].OwnerID != s.ID {
		t.Fatal(st)
	}
	for _, r := range []mitema.Row{d.Row, st[2].Row, st[3].Row} {
		if !slices.Equal(d.Section, []string{"S", "X", "Y"}) || len(r.Metadata)+len(r.Tags)+len(r.Note) != 0 {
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

func TestRepeatedChainReferences(t *testing.T) {
	f, err := mitema.Parse(`[[T]]
define Chain(X)
    Chain(A)
    A -> ?? -> B
    A -> ?? -> B`)
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	rows := tables.Statements
	if len(rows) != 7 || rows[0].SchemaID == rows[3].SchemaID || rows[3].SchemaID != rows[6].SchemaID {
		t.Fatal(rows)
	}
	for _, i := range []int{3, 6} {
		refs := rows[i].Elements
		if len(refs) != 2 || refs[0].StatementID != rows[i-2].ID || refs[1].StatementID != rows[i-1].ID {
			t.Fatal(refs)
		}
	}
}

func TestMarkedCoHyponymGroups(t *testing.T) {
	tables := parseTables(t, `[[T]]
A | B? | C
A | ?B | C
@source(book)
**?A | B | C?** --V #tag ## note`)
	rows := tables.Statements
	want := [][3]mitema.Uncertainty{
		{mitema.NoUncertainty, mitema.Uncertain, mitema.NoUncertainty},
		{mitema.NoUncertainty, mitema.Prediction, mitema.NoUncertainty},
		{mitema.Prediction, mitema.NoUncertainty, mitema.Uncertain},
	}
	if len(rows) != len(want) {
		t.Fatalf("expected %d groups, got %d rows", len(want), len(rows))
	}
	for i, markers := range want {
		row := rows[i]
		if tables.Declarations[row.SchemaID-1].Name != "|" || len(row.Elements) != 3 {
			t.Fatal(row)
		}
		for j, name := range []string{"A", "B", "C"} {
			if e := row.Elements[j]; e.Value != name || e.Uncertainty != markers[j] {
				t.Fatalf("row %d, item %d: %+v", i, j, e)
			}
		}
	}
	if r := rows[2]; r.Emphasis != 2 || r.ScopeOfApplication != "V" || len(r.Metadata) != 1 ||
		!slices.Equal(r.Tags, []string{"tag"}) || r.Note != "note" {
		t.Fatal(r)
	}
}

func TestCoHyponymChainWithList(t *testing.T) {
	tables := parseTables(t, "[[T]]\n[A, B?] | C | D")
	rows := tables.Statements
	if len(rows) != 3 || tables.Declarations[rows[2].SchemaID-1].Name != "Chain" ||
		rows[0].Elements[0].Type != "list" || rows[0].Elements[0].Elements[1].Uncertainty != mitema.Uncertain {
		t.Fatal(rows)
	}
}

func TestMixedChainTables(t *testing.T) {
	f, err := mitema.Parse(`[[T]]
    A -> B > C
    A | B | C x=> D`)
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	rows := tables.Statements
	if len(rows) != 7 {
		t.Fatal(len(rows))
	}
	for _, group := range [][]mitema.Statement{rows[:3], rows[3:]} {
		chain := group[len(group)-1]
		schema := tables.Declarations[chain.SchemaID-1]
		if schema.Kind != "builtin" || schema.Name != "Chain" || len(chain.Elements) != len(group)-1 {
			t.Fatal(chain)
		}
		for i, ref := range chain.Elements {
			if ref.Type != "statement" || ref.StatementID != group[i].ID || group[i].OwnerID != chain.OwnerID {
				t.Fatal(ref)
			}
		}
	}
	for i, op := range []string{"->", ">", "Chain", "|", "|", "x=>", "Chain"} {
		r := rows[i]
		if tables.Declarations[r.SchemaID-1].Name != op {
			t.Fatal(i, r)
		}
	}
	if rows[0].Elements[1].Value != "B" || rows[1].Elements[0].Value != "B" {
		t.Error("lost shared term")
	}
}

func TestStatementTables(t *testing.T) {
	f, err := mitema.Parse(`=== R
[[T]]
[S.X]
define F(A => B, C) {
  doc
    A -> C
}
@id(test)
    [A,B] -> ?? -> C #tag ## note
    A -> ??
    ?? -> C
    A -> []
    A x-> B?
    A | B | C
    F(A => B, G([X,Y]))
    A ~> B {
    C ~> D
}`)
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	d := tables.Declarations[tables.Statements[0].OwnerID-1]
	if d.Name != "F" || d.Note != "doc" || len(d.Elements) != 2 || d.Elements[0].Elements[1].Type != "parameter" || tables.Statements[0].Elements[0].Type != "parameter" {
		t.Fatalf("schema: %+v", d)
	}
	rows := tables.Statements[1:]
	if len(rows) != 10 {
		t.Fatal(len(rows))
	}
	if len(rows[0].Metadata)+len(rows[1].Metadata)+len(rows[0].Tags)+len(rows[1].Tags)+len(rows[0].Note)+len(rows[1].Note) != 0 {
		t.Fatal("duplicated chain annotations")
	}
	owner := tables.Declarations[rows[0].OwnerID-1]
	if owner.Realm != "R" || owner.Theme != "T" || !slices.Equal(owner.Section, []string{"S", "X"}) || rows[0].Elements[0].Elements[1].Value != "B" || rows[1].Elements[0].Type != "unknown" || rows[2].Tags[0] != "tag" || rows[2].Note != "note" || rows[2].Metadata[0].Value != "test" {
		t.Fatal("scope, ordering or annotations")
	}
	if tables.Declarations[rows[5].SchemaID-1].Name != "x->" || len(rows[6].Elements) != 3 {
		t.Fatal("schema or grouping")
	}
	if rows[9].OwnerID != owner.ID || rows[9].SchemaID != rows[8].SchemaID {
		t.Fatal("mapping child IDs")
	}
	if rows[7].Elements[1].Elements[0].Type != "list" || rows[9].Elements[1].Value != "D" {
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
	check(clock, "+")
	check(clock.Elements[0], "-")
	if clock.Elements[0].Elements[1].Value != "針" || clock.Elements[1].Value != "砂" {
		t.Fatal(clock)
	}
	human := rows[1].Elements[0]
	check(human, "+")
	check(human.Elements[1], "-")
	fire := rows[2].Elements[1]
	check(fire, "+")
	if fire.Uncertainty != mitema.Uncertain || fire.Elements[0].Emphasis != 2 || rows[2].Tags[0] != "タグ" {
		t.Fatal(fire)
	}
	if tables.Declarations[rows[3].OwnerID-1].Name != "G" {
		t.Fatal("wrong declaration owner")
	}
	body := rows[3].Elements[0]
	check(body, "-")
	check(body.Elements[1], "+")
	if body.Elements[0].Type != "parameter" {
		t.Fatal(body)
	}
}

func TestSchemaOwnershipAndResolution(t *testing.T) {
	a, err := mitema.Parse(`---- A
===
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
===
[[T]]
    F()`)
	if err != nil {
		t.Fatal(err)
	}
	other, err := mitema.Parse("---- A\n===\n[[T]]\n    F()")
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
		if r.OwnerID <= 0 || r.SchemaID <= 0 {
			t.Fatal(r)
		}
	}
	f := tables.Declarations[rows[0].SchemaID-1]
	g := tables.Declarations[rows[1].SchemaID-1]
	if f.Kind != "schema" || f.Elements == nil || len(f.Elements) != 0 || rows[1].Elements[0].SchemaID != f.ID {
		t.Fatal(f)
	}
	if g.Kind != "schema" || g.Elements == nil || len(g.Elements) != 0 || g.Theme != mitema.TopLevel || g.Name != "G" || rows[2].SchemaID != g.ID || rows[3].Elements[2].SchemaID != g.ID || rows[4].SchemaID != g.ID {
		t.Fatal(g)
	}
	if tables.Declarations[rows[3].SchemaID-1].Name != "==>" || tables.Declarations[rows[4].OwnerID-1].Name != "H" {
		t.Fatal("wrong target or owner")
	}
	if rows[0].OwnerID != rows[6].OwnerID || rows[0].SchemaID != rows[6].SchemaID || rows[5].SchemaID == rows[6].SchemaID {
		t.Fatal("heading or declaration scope")
	}
	if target := tables.Declarations[rows[5].SchemaID-1]; target.Kind != "schema" || target.Elements == nil || len(target.Elements) != 0 || target.Theme != mitema.TopLevel {
		t.Fatal("declaration from another world used")
	}
	n := 0
	for _, s := range tables.Declarations {
		if s.Kind == "schema" && s.Theme == mitema.TopLevel {
			n++
		}
	}
	if n != 2 {
		t.Fatal(n)
	}
}

func TestRealmDeclarationOverride(t *testing.T) {
	parse := func(src string) *mitema.File {
		t.Helper()
		f, err := mitema.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	a := parse(`---- S
=== R
[[A]]
    F(X,Y)
define F(X,Y) like old {
    OldOnly(X)
}
[[B]]
define F(X,Y) {
    X -> old
}
=== Other
[[A]]
define F()
    F()
    G()
---- Else
=== R
[[A]]
    F(X)`)
	b := parse(`---- S
=== R
[[C]]
[New]
@id(last)
define F(X,Y) like model {
    X -> Y
}
    F(X,Y)`)
	one := a.Tables()
	first := one.Declarations[one.Statements[0].SchemaID-1]
	if first.Theme != "B" || first.Like != nil || len(one.Statements) != 5 || one.Statements[1].OwnerID != first.ID {
		t.Fatal(first, one.Statements)
	}
	tables, err := mitema.BuildTables(a, b)
	if err != nil {
		t.Fatal(err)
	}
	rows := tables.Statements
	if len(rows) != 6 {
		t.Fatal(rows)
	}
	d := tables.Declarations[rows[0].SchemaID-1]
	if d.Theme != "C" || !slices.Equal(d.Section, []string{"New"}) || d.Like == nil || d.Like.Name != "model" || len(d.Elements) != 2 || d.Metadata[0].Value != "last" ||
		rows[4].OwnerID != d.ID || rows[5].SchemaID != d.ID || rows[1].SchemaID == d.ID || rows[3].SchemaID == d.ID {
		t.Fatal(d, rows)
	}
	if other := tables.Declarations[rows[1].SchemaID-1]; other.Realm != "Other" || other.Elements == nil || len(other.Elements) != 0 {
		t.Fatal(other)
	}
	if tables.Declarations[rows[2].SchemaID-1].Realm != "Other" || tables.Declarations[rows[3].SchemaID-1].Theme != mitema.TopLevel {
		t.Fatal(rows)
	}
	for _, schema := range tables.Declarations {
		if schema.Name == "OldOnly" || (schema.Name == "F" && schema.World == "S" && schema.Realm == "R" && schema.ID != d.ID) {
			t.Fatal(schema)
		}
	}
	scope := mitema.Scope{World: "S", Realm: "R", Theme: "B"}
	if len(scope.Entries(a)) != 1 || len(scope.Entries(a, b)) != 0 {
		t.Fatal("wrong visible declaration")
	}
}

func TestBuiltinSchemaNames(t *testing.T) {
	f, err := mitema.Parse(`[[T]]
define ":"(A, B)
    ":"(鳥, 翼)
    鳥 : 翼
    A -[sees]-> B
    A =[change]=> B
    X = [Y]
    A | B | C
    F(A -> B, (X = [Y]), A + B - C)`)
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	rows := tables.Statements
	for i, name := range []string{":", ":", "-->", "==>", "=", "|"} {
		d := tables.Declarations[rows[i].SchemaID-1]
		if d.Name != name || (d.Kind == "builtin") != (i != 0) {
			t.Fatal(i, d)
		}
	}
	for i, name := range []string{"->", "=", "-"} {
		e := rows[6].Elements[i]
		if e.Schema != name || tables.Declarations[e.SchemaID-1].Name != name {
			t.Fatal(e)
		}
	}
}

func TestArrowSchemas(t *testing.T) {
	f, err := mitema.Parse(`[[T]]
    A -> B
    A x-> B
    A? -> B
    A x-> B?
    A = text
    A ~> B {
    C ~> D
    E x-> F ~> G -> H
}
    F(A)
    A | B | C
    A x-> B -> C`)
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	rows := tables.Statements
	want := []string{"->", "x->", "->", "x->", "=", "~>", "~>", "~>", "F", "|", "x->", "->", "Chain"}
	if len(rows) != len(want) {
		t.Fatal(rows)
	}
	for i, row := range rows {
		if got := tables.Declarations[row.SchemaID-1].Name; got != want[i] {
			t.Errorf("row %d: got %q, want %q", i, got, want[i])
		}
	}
	if rows[2].Elements[0].Uncertainty != mitema.Uncertain || rows[3].Elements[1].Uncertainty != mitema.Uncertain {
		t.Fatal(rows)
	}
}

func TestTopLevelScope(t *testing.T) {
	f, err := mitema.Parse("[[T]]\ndefine F()\n    G()\n[" + mitema.TopLevel + "]\n    F()")
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	top := mitema.TopLevel
	for _, s := range tables.Declarations {
		if s.Like != nil {
			t.Fatalf("%s %q: expected nil Like, got %+v", s.Kind, s.Name, s.Like)
		}
		want := [3]string{"", "", "T"}
		wantSection := []string{}
		switch s.Kind {
		case "builtin":
			want = [3]string{top, top, top}
		case "world":
			want = [3]string{"", top, top}
		case "realm":
			want = [3]string{"", "", top}
		case "schema":
			if s.Name == "G" {
				want[2] = top
			}
			if s.Elements == nil || len(s.Elements) != 0 {
				t.Fatal(s)
			}
		case "section":
			wantSection = []string{top}
			if s.Name != top {
				t.Fatal(s)
			}
		}
		if s.Section == nil || !slices.Equal(s.Section, wantSection) {
			t.Fatalf("%s %q: section %q, want %q", s.Kind, s.Name, s.Section, wantSection)
		}
		if got := [3]string{s.World, s.Realm, s.Theme}; got != want {
			t.Fatalf("%s %q: %q, want %q", s.Kind, s.Name, got, want)
		}
	}
}

func TestMappingBlockNote(t *testing.T) {
	rows := parseTables(t, `[[T]]
    A ~> B {
    #mapping ## first
    ## second
    C ~> D ## child
} --V`).Statements
	if len(rows) != 2 || rows[1].Note != "child" || rows[0].Note != "first\nsecond" || !slices.Equal(rows[0].Tags, []string{"mapping"}) || rows[0].ScopeOfApplication != "V" {
		t.Fatal(rows)
	}
}
