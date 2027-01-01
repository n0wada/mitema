package mitema_test

import (
	"encoding/json"
	"mitema"
	"testing"
)

func TestView(t *testing.T) {
	f, err := mitema.Parse(`[[T]]
    外套を脱ぐこと -> 勝利 ^太陽 #結果 ## note
    A -> B -> C^ North Wind
    F(A) ^"a^b"
    "x^2" => Y
    A ~> B {
    X -> Y ^child
} ^parent
    left || right ^pair
`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	a := entries[0].Annotations
	if entries[0].View != "太陽" || len(a) != 1 || len(a[0].Tags) != 1 || a[0].Tags[0] != "結果" ||
		a[0].Text == nil || *a[0].Text != "note" {
		t.Fatal(entries[0])
	}
	tables := f.Tables()
	want := []string{"太陽", "North Wind", "North Wind", "North Wind", "a^b", "", "parent", "child", "pair"}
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
		value, ok := out.Statements[i]["view"]
		if tables.Statements[i].View != v || ok != (v != "") || ok && value != v {
			t.Fatalf("row %d: %v", i, out.Statements[i])
		}
	}
}

func TestViewDescriptions(t *testing.T) {
	f, err := mitema.Parse("[[T]]\n    A = old ^X\n    A = other ^Y\n    A = default\n    A = new ^X")
	if err != nil {
		t.Fatal(err)
	}
	scope := mitema.Scope{Theme: "T"}
	if es := scope.Entries(f); len(es) != 3 || es[2].Description != "new" {
		t.Fatal(es)
	}
	g, err := mitema.Parse("[[T]]\n    A = final ^Y")
	if err != nil {
		t.Fatal(err)
	}
	tables, err := mitema.BuildTables(f, g)
	if err != nil {
		t.Fatal(err)
	}
	if es := scope.Entries(f, g); len(es) != 3 || len(tables.Statements) != 3 || es[2].Description != "final" {
		t.Fatal(es, tables.Statements)
	}
}

func TestInvalidView(t *testing.T) {
	if _, err := mitema.Parse("[[T]]\ndefine F(X) ^X"); err == nil {
		t.Error("accepted view on a declaration")
	}
	for _, s := range []string{"A -> B ^", "A -> B ^X ^Y", "A -> B ^X.Y", "A ^X -> B", "A = ^X"} {
		if _, err := mitema.Parse("[[T]]\n    " + s); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
