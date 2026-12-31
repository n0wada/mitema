package mitema_test

import (
	"encoding/json"
	"mitema"
	"testing"
)

func TestResource(t *testing.T) {
	tables := parseTables(t, `[[素材]]
    北風 ~ <北風>
    <光><><闇>
    <動物> > <犬>
    <北風> x-> 旅人
    <椅子> + <机> => 読書
    居間 : [<椅子>, <"家具.机">]
define 比較(X) {
    X ~ <X>
}
    比較(<北風>)
    <北風>
    -> 寒さ
    "<北風>" ~ 北風`)
	rows := tables.Statements
	check := func(e mitema.Element, kind, key string) {
		t.Helper()
		if e.Type != kind || e.Value != key || e.Path != nil {
			t.Fatalf("want %s %q, got %+v", kind, key, e)
		}
	}
	check(rows[0].Elements[0], "name", "北風")
	check(rows[0].Elements[1], "resource", "北風")
	for i, op := range []string{"~", "<>", ">", "x->"} {
		if tables.Declarations[rows[i].SchemaID-1].Name != op {
			t.Fatal(rows[i])
		}
	}
	check(rows[4].Elements[0].Elements[0], "resource", "椅子")
	check(rows[5].Elements[1].Elements[1], "resource", "家具.机")
	check(rows[6].Elements[0], "parameter", "X")
	check(rows[6].Elements[1], "resource", "X")
	check(rows[7].Elements[0], "resource", "北風")
	check(rows[8].Elements[0], "resource", "北風")
	check(rows[9].Elements[0], "name", "<北風>")
}

func TestResourceCellsJSON(t *testing.T) {
	tables := parseTables(t, `[[劇]]
    <北風> || <太陽>
    "<北風>" || <北風>が吹いている
    <北風> => 強制 || <"A || B">
    || <足音>
    <映像> ||`)
	data, err := json.Marshal(tables)
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Statements []struct {
			Elements []struct{ Type, Value string }
		}
	}
	if err = json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	for i, want := range [][4]string{
		{"resource", "北風", "resource", "太陽"},
		{"text", "<北風>", "text", "<北風>が吹いている"},
		{"relation", "", "resource", "A || B"},
		{"text", "", "resource", "足音"},
		{"resource", "映像", "text", ""},
	} {
		e := out.Statements[i].Elements
		if len(e) != 2 || [4]string{e[0].Type, e[0].Value, e[1].Type, e[1].Value} != want {
			t.Fatalf("row %d: %+v", i, e)
		}
	}
	if tables.Statements[2].Elements[0].Elements[0].Type != "resource" {
		t.Fatal(tables.Statements[2])
	}
}

func TestInvalidResource(t *testing.T) {
	for _, s := range []string{"<>", "< >", "<A", "<A.B>", "<A::B>", "<A>.B", "<A>()", "<A\n>", "<<A>>"} {
		if _, err := mitema.Parse("[[T]]\n    " + s + " -> B"); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}
