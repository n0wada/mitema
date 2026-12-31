package mitema

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func parseOverloads(t *testing.T, src string) *File {
	t.Helper()
	f, err := Parse("[[T]]\n" + src)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestRedeclarationDropsOldBodyStatements(t *testing.T) {
	f := parseOverloads(t, `    F(A)
define F(X) {
    X -> B
    X -> C
}`)
	if got := len(f.Tables().Statements); got != 3 {
		t.Fatalf("before edit: got %d statements", got)
	}
	if err := f.Add("[[Later]]\ndefine F(X) {\n    X -> D\n}"); err != nil {
		t.Fatal(err)
	}
	rows := f.Tables().Statements
	if len(rows) != 2 || rows[1].OwnerID != rows[0].SchemaID || rows[1].Elements[1].Value != "D" {
		t.Fatalf("after replacement: %+v", rows)
	}
	tables, err := BuildTables(f, parseOverloads(t, "define F(X)"))
	if err != nil {
		t.Fatal(err)
	}
	rows = tables.Statements
	if len(rows) != 1 || tables.Declarations[rows[0].SchemaID-1].Name != "F" {
		t.Fatalf("after removing body: %+v", rows)
	}
}

func TestOverloadResolution(t *testing.T) {
	f := parseOverloads(t, `    F(A => B)
    F(A -> B)
    F(A x-> B)
    F(A -[see]-> B)
    F(A <> B)
    F(A,B)
    F()
    F((A = [B]))
    F((A => B))
define F(X => Y) like symbol
define F(X -> Y) like association
define F(X x-> Y) like negative
define F(X -[see]-> Y) like labelled
define F(X,Y) like pair
define F(X = [B]) like synonym
define F(X) like general`)
	tables := f.Tables()
	for i, want := range []string{"symbol", "association", "negative", "labelled", "general", "pair", "", "synonym", "general"} {
		row := tables.Statements[i]
		schema := tables.Declarations[row.SchemaID-1]
		if modelName(schema.Like) != want || (schema.Theme == TopLevel) != (want == "") {
			t.Fatalf("call %d: %+v", i, schema)
		}
	}
}

func TestOverloadKeywords(t *testing.T) {
	f := parseOverloads(t, `define 贈与(贈る者, 受取人) like recipient
define 贈与(贈る者, 品物) like gift
    贈与(太郎, 受取人=花子)
    贈与(品物=[本, 花], 贈る者=太郎)
    贈与(太郎, 花子)
    贈与(太郎, 贈る者=花子)
    贈与(太郎, 場所=東京)
    贈与(品物=本, 品物=花)
    贈与(太郎)
    贈与(太郎, 品物=[])
    贈与(太郎, 品物=[G()])
    贈与(太郎, 品物=A => B)`)
	tables := f.Tables()
	entries := Scope{Theme: "T"}.Entries(f)
	for i, want := range []string{"recipient", "gift", "", "", "", "", "", "gift", "gift", "gift"} {
		call := entries[i+2].Left.Items[0].Atoms[0]
		decl, err := (Scope{}).Resolve(call, f)
		schema := tables.Declarations[tables.Statements[i].SchemaID-1]
		if modelName(schema.Like) != want || (err != nil) != (want == "") || (schema.Theme == TopLevel) != (want == "") {
			t.Fatalf("call %d: %+v, %v", i, schema, err)
		}
		if i == 1 {
			b, err := decl.Bind(call)
			if err != nil || b["贈る者"].Name != "太郎" || b["品物"].Term == nil || !b["品物"].Term.List {
				t.Fatal(b, err)
			}
		}
	}
	data, err := json.Marshal(tables)
	if err != nil || !strings.Contains(string(data), `"keyword":"品物"`) || tables.Statements[1].Elements[0].Keyword != "品物" {
		t.Fatal(string(data), err)
	}
	for _, bad := range []string{"F(X=A,B)", "F(X=)", "F(X=Y=Z)"} {
		if _, err := Parse("[[T]]\n    " + bad); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestOverloadSpecificityAcrossFiles(t *testing.T) {
	a := parseOverloads(t, `define F(X -> Y,Z) {
    Old(X)
}
define F(X,Y -> Z) {
    Y -> Z
}
    F(A -> B,C -> D)
    F(A,B -> C)
    F(A -> B,C)`)
	b := parseOverloads(t, `define F(X -> Y,Z) {
    X -> Y
}
define F(A,B)`)
	tables, err := BuildTables(a, b)
	if err != nil {
		t.Fatal(err)
	}
	rows := tables.Statements
	if len(rows) != 5 || tables.Declarations[rows[1].SchemaID-1].Theme != TopLevel ||
		rows[2].SchemaID != rows[0].OwnerID || rows[3].SchemaID != rows[4].OwnerID || rows[2].SchemaID == rows[3].SchemaID {
		t.Fatal(rows)
	}
	c := parseOverloads(t, `define F(X -> Y,Z -> W) like both
    G(F(A -> B,C -> D))
    A =[F(A -> B,C -> D)]=> B`)
	tables, err = BuildTables(a, b, c)
	if err != nil {
		t.Fatal(err)
	}
	rows = tables.Statements
	id := rows[1].SchemaID
	if modelName(tables.Declarations[id-1].Like) != "both" || rows[5].Elements[0].SchemaID != id || rows[6].Elements[2].SchemaID != id {
		t.Fatal(rows)
	}
}

func TestOverloadTrainingExamples(t *testing.T) {
	for _, tc := range []struct{ lang, name, keyword, pattern string }{
		{"en", "cast", "role", "meetingPoint"},
		{"ja", "配役", "役名", "集合地点"},
	} {
		data, err := os.ReadFile("../training/operators." + tc.lang + ".mitema")
		if err != nil {
			t.Fatal(err)
		}
		f, err := Parse(string(data))
		if err != nil {
			t.Fatal(tc.lang, err)
		}
		tables := f.Tables()
		var one, two, pattern int
		for _, row := range tables.Statements {
			d := tables.Declarations[row.SchemaID-1]
			if d.Theme == TopLevel {
				continue
			}
			switch d.Name {
			case tc.name:
				if len(d.Elements) == 1 {
					one = d.ID
				}
				if len(d.Elements) == 2 && row.Elements[1].Keyword == tc.keyword {
					two = d.ID
				}
			case tc.pattern:
				if row.Elements[0].Type == "definition" {
					pattern = d.ID
				}
			}
		}
		if one == 0 || two == 0 || one == two || pattern == 0 {
			t.Fatal(tc.lang, one, two, pattern)
		}
	}
}
