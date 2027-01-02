package mitema_test

import (
	"encoding/json"
	"mitema"
	"testing"
)

func TestScopeOfApplication(t *testing.T) {
	f, err := mitema.Parse(`[[T]]
    外套を脱ぐこと -> 勝利 --太陽 #結果 ## note
    A -> B -> C-- North Wind
    F(A) --"a--b"
    "x--y" => Y
    A ~> B {
    X ~> Y --child
    U ~> V
} --parent
    left || right --pair
`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	a := entries[0].Annotations
	if entries[0].ScopeOfApplication != "太陽" || len(a) != 1 || len(a[0].Tags) != 1 || a[0].Tags[0] != "結果" ||
		a[0].Text == nil || *a[0].Text != "note" {
		t.Fatal(entries[0])
	}
	tables := f.Tables()
	want := []string{"太陽", "North Wind", "North Wind", "North Wind", "a--b", "", "parent", "child", "", "pair"}
	data, err := json.Marshal(tables)
	if err != nil {
		t.Fatal(err)
	}
	var out struct{ Statements []map[string]any }
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Statements) != len(want) {
		t.Fatal(string(data))
	}
	for i, v := range want {
		value, ok := out.Statements[i]["scope_of_application"]
		_, legacy := out.Statements[i]["view"]
		if legacy || tables.Statements[i].ScopeOfApplication != v || ok != (v != "") || ok && value != v {
			t.Fatalf("row %d: %v", i, out.Statements[i])
		}
	}
}

func TestScopeOfApplicationMarkerBoundaries(t *testing.T) {
	f, err := mitema.Parse(`---- W
=== R
[[T]]
  --literal
A-B-->C--V
A x--> B --V
X = A --> B ---- text --V
Y = "A -- B" --V
A-->B || C x--> D --V
"left -- text" || "right -- text" --V ## --note
--- || ---- --V
`)
	if err != nil {
		t.Fatal(err)
	}
	theme := f.Worlds[0].Realms[0].Themes[0]
	es := theme.Entries
	if len(es) != 7 || len(theme.Comments) != 1 || theme.Comments[0].Text != "--literal" {
		t.Fatal(theme)
	}
	for i, e := range es {
		if e.ScopeOfApplication != "V" {
			t.Fatalf("entry %d: %v", i, e)
		}
	}
	if es[0].Relation.Operators[0].Kind != "-->" || !es[0].Relation.Terms[0].Items[0].Atoms[1].Absent ||
		es[1].Relation.Operators[0].Kind != "x-->" {
		t.Fatal(es[:2])
	}
	if es[2].Description != "A --> B ---- text" || es[3].Description != `"A -- B"` {
		t.Fatal(es[2:4])
	}
	if es[4].Pair[0].Relation.Operators[0].Kind != "-->" || es[4].Pair[1].Relation.Operators[0].Kind != "x-->" ||
		es[5].Pair[0].Text != "left -- text" || es[5].Pair[1].Text != "right -- text" || *es[5].Annotations[0].Text != "--note" ||
		es[6].Pair[0].Text != "---" || es[6].Pair[1].Text != "----" {
		t.Fatal(es[4:])
	}
}

func TestCaretIsLiteral(t *testing.T) {
	rows := parseTables(t, "[[T]]\nx^2 -> B ^V\nX = text ^V\nleft || right ^V").Statements
	for _, row := range rows {
		if row.ScopeOfApplication != "" {
			t.Fatal(row)
		}
	}
	if rows[0].Elements[0].Value != "x^2" || rows[0].Elements[1].Value != "B ^V" ||
		rows[1].Elements[1].Value != "text ^V" || rows[2].Elements[1].Value != "right ^V" {
		t.Fatal(rows)
	}
}

func TestScopeOfApplicationDescriptions(t *testing.T) {
	f, err := mitema.Parse("[[T]]\n    A = old --X\n    A = other --Y\n    A = default\n    A = new --X")
	if err != nil {
		t.Fatal(err)
	}
	scope := mitema.Scope{Theme: "T"}
	if es := scope.Entries(f); len(es) != 3 || es[2].Description != "new" || es[2].ScopeOfApplication != "X" {
		t.Fatal(es)
	}
	g, err := mitema.Parse("[[T]]\n    A = final --Y")
	if err != nil {
		t.Fatal(err)
	}
	tables, err := mitema.BuildTables(f, g)
	if err != nil {
		t.Fatal(err)
	}
	es := scope.Entries(f, g)
	if len(es) != 3 || len(tables.Statements) != 3 {
		t.Fatal(es, tables.Statements)
	}
	for i, want := range []struct{ scope, text string }{{"", "default"}, {"X", "new"}, {"Y", "final"}} {
		row := tables.Statements[i]
		if es[i].ScopeOfApplication != want.scope || es[i].Description != want.text ||
			row.ScopeOfApplication != want.scope || row.Elements[1].Value != want.text {
			t.Fatalf("description %d: %v, %v", i, es[i], row)
		}
	}
}

func TestInvalidScopeOfApplication(t *testing.T) {
	if _, err := mitema.Parse("[[T]]\ndefine F(X) --X"); err == nil {
		t.Error("accepted a scope of application on a declaration")
	}
	for _, s := range []string{"A -> B --", "A -> B --X --Y", "A -> B --X.Y", "A --X -> B", "A = --X", "A || B --"} {
		if _, err := mitema.Parse("[[T]]\n    " + s); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
