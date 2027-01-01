package mitema

import "testing"

func TestJuxtaposition(t *testing.T) {
	f, err := Parse("[[劇]]\r\n[一]\r\n    A -> B\r\n    || 戸枠 -[動く]-> 上手\r\n    律「待った」||\r\n[二]\r\n    A | B || \"A || B\"\r\n    \"A > B\" || It's over.\r\n    C -> D ## || note")
	if err != nil {
		t.Fatal(err)
	}
	sections := f.Worlds[0].Realms[0].Themes[0].Sections
	a, b := sections[0].Entries, sections[1].Entries
	if len(a) != 3 || len(b) != 3 || a[1].Kind != "juxtaposition" || a[1].Pair[0].Raw != "" ||
		!isNameLabel(a[1].Pair[1].Relation.Operators[0].Label, "動く") || a[2].Pair[1].Raw != "" {
		t.Fatal(a, b)
	}
	if b[0].Pair[0].Relation.Operators[0].Kind != "|" || b[0].Pair[1].Text != "A || B" || b[1].Pair[0].Relation != nil || b[1].Pair[1].Text != "It's over." {
		t.Fatal(b)
	}
	tables := f.Tables()
	rows := tables.Statements
	if len(rows) != 6 || tables.Declarations[rows[1].SchemaID-1].Name != "||" || len(rows[1].Elements) != 2 || rows[1].Elements[0].Type != "text" || rows[1].Elements[1].Type != "relation" || rows[2].Elements[0].Value != "律「待った」" {
		t.Fatal(rows)
	}
}

func TestJuxtapositionInDefine(t *testing.T) {
	f, err := Parse(`open W.R as S
[[T]]
define F(X -> Y, Z = [alias], W) {
    X -> Y
    "左 || 右" || X -> S::G(Y, Z, W, alias) --lesson ## note
}`)
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	row := tables.Statements[1]
	if row.Elements[0].Value != "左 || 右" || row.ScopeOfApplication != "lesson" || row.Note != "note" {
		t.Fatal(row)
	}
	terms := row.Elements[1].Elements
	call := terms[1]
	decl := tables.Declarations[call.SchemaID-1]
	if decl.World != "W" || decl.Realm != "R" || decl.Name != "G" || terms[0].Type != "parameter" || len(call.Elements) != 4 {
		t.Fatal(terms, decl)
	}
	for i, want := range []string{"parameter", "parameter", "parameter", "name"} {
		if call.Elements[i].Type != want {
			t.Fatalf("argument %d: got %s, want %s", i, call.Elements[i].Type, want)
		}
	}
}

func TestInvalidJuxtaposition(t *testing.T) {
	for _, line := range []string{" || ", "A || B || C", "A|||B", "A ->\nB || C", "A || B\n -> C"} {
		if _, err := Parse("[[T]]\n    " + line); err == nil {
			t.Errorf("accepted %q", line)
		}
	}
}
