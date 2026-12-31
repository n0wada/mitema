package mitema

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestTextParagraphs(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		src := strings.Join([]string{
			"[[冬の居間]]", "  窓の外が青くなる。", "[冬の色]",
			"  赤い実を見つけた。", "  A -> B || C = D ^夜 #赤 ## 本文", "    ## 旅行記から",
			"  赤い糸を一本。", "  \t", "  赤い糸を一本。",
			"    ナナカマドの実 -> 織り柄", "  ## 試作", "  '手触り' と \"色", "   余白も残す。",
		}, nl)
		f, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		theme := f.Worlds[0].Realms[0].Themes[0]
		es := theme.Sections[0].Entries
		if len(es) != 5 || es[0].Kind != "text" || es[0].Position != (Position{4, 3}) ||
			es[0].Text != "赤い実を見つけた。\nA -> B || C = D ^夜 #赤 ## 本文" ||
			es[4].Text != "'手触り' と \"色\n 余白も残す。" {
			t.Fatalf("paragraphs: %+v", es)
		}
		tables := f.Tables()
		rows := tables.Statements
		if len(rows) != 6 || rows[0].OwnerID == rows[1].OwnerID || rows[1].Note != "旅行記から" ||
			rows[4].Note != "試作" || rows[5].Note != "" || len(f.Annotations) != 2 {
			t.Fatalf("owners or notes: %+v", rows)
		}
		for i, want := range []string{"窓の外が青くなる。", es[0].Text, "赤い糸を一本。", "赤い糸を一本。", "", es[4].Text} {
			row := rows[i]
			schema := tables.Declarations[row.SchemaID-1]
			if i == 4 {
				if schema.Name != "->" {
					t.Fatal(schema)
				}
				continue
			}
			if schema.Kind != "builtin" || schema.Name != "Text" || len(schema.Elements) != 1 ||
				schema.Elements[0].Value != "本文" || len(row.Elements) != 1 || row.Elements[0].Type != "text" ||
				row.Elements[0].Value != want || len(row.Metadata) != 0 {
				t.Fatalf("row %d: %+v", i, row)
			}
		}
		data, err := json.Marshal(tables)
		if err != nil || strings.Contains(string(data), "context_id") ||
			!strings.Contains(string(data), `"type":"text","value":"赤い糸を一本。"`) {
			t.Fatalf("JSON: %v %s", err, data)
		}
	}
}

func TestStatementIndentation(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		for _, gap := range []string{nl, nl + nl} {
			src := strings.Join([]string{
				"[[T]]", "[S]", "  A -> B", "    A -> B", "  F(X)", "    F(X)",
				"  A = B", "    A = B", "  A || B", "    A || B", "  End.",
			}, gap)
			f, err := Parse(src)
			if err != nil {
				t.Fatal(err)
			}
			es := f.Worlds[0].Realms[0].Themes[0].Sections[0].Entries
			want := []string{"text", "relation", "text", "application", "text", "definition", "text", "juxtaposition", "text"}
			if len(es) != len(want) {
				t.Fatal(es)
			}
			for i, kind := range want {
				column := 5
				if kind == "text" {
					column = 3
				}
				if es[i].Kind != kind || es[i].Position.Column != column {
					t.Fatalf("entry %d: %+v", i, es[i])
				}
			}
		}
	}
}

func TestLiteralStatementMarkers(t *testing.T) {
	f, err := Parse(`[[T]]
  ---- W
  === R
  [S]
  define F()
  || empty
        || empty
  09:10  青   貸出   原
    貸出("09:10", 青, 原)`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	if len(es) != 4 || es[0].Text != "---- W\n=== R\n[S]\ndefine F()\n|| empty" ||
		es[1].Kind != "juxtaposition" || es[1].Pair[0].Raw != "" ||
		es[2].Text != "09:10  青   貸出   原" || es[3].Kind != "application" {
		t.Fatal(es)
	}
}

func TestInvalidStatementIndentation(t *testing.T) {
	for _, line := range []string{
		"A -> B", " A -> B", "\tA -> B", " \t   A -> B", "　A -> B",
		"F()", "A = B", "A ~> B", "A || B", "    plain prose",
		"    [[U]]", "    [S]", "    define F()", "    ---- W", "    === R",
		"define F() {\nA -> B\n}", "    A ~> B {\nX -> Y\n    }",
	} {
		if _, err := Parse("[[T]]\n" + line); err == nil {
			t.Errorf("accepted %q", line)
		}
	}
}

func TestTextInsideBlocks(t *testing.T) {
	f, err := Parse(`[[T]]
define Text(X) {
  X -> Y
  X is literal here.
    X ~> Y {
  First pair.
        ## source
    A -> B
  Last pair.
    C -> D ~> E -> F
    }
  End of body.
}
  Outside.
    Text(Z)`)
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	rows := tables.Statements
	want := []string{"Text", "~>", "Text", "~>", "Text", "~>", "Text", "Text", "Text"}
	if len(rows) != len(want) {
		t.Fatal(rows)
	}
	for i, name := range want {
		d := tables.Declarations[rows[i].SchemaID-1]
		if d.Name != name || (d.Kind == "builtin") != (i != 8) ||
			(rows[i].OwnerID == rows[8].SchemaID) != (i < 7) {
			t.Fatalf("row %d: %+v %+v", i, rows[i], d)
		}
	}
	if rows[0].Elements[0].Value != "X -> Y\nX is literal here." || rows[2].Note != "source" ||
		len(rows[1].Elements[2].Elements) != 4 || rows[5].Elements[0].Type != "relation" {
		t.Fatal(rows)
	}
	for i, ref := range rows[1].Elements[2].Elements {
		if ref.StatementID != rows[i+2].ID {
			t.Fatal(ref)
		}
	}
}

func TestNamespaceTextOrder(t *testing.T) {
	first, err := Parse(`---- W
## world note
  W1
  second line
    ## paragraph note
=== R
  R1
open Book.Other
  R2
[[T]]
  T1
    A -> B
=== S
  S1
---- W
  W2
=== R
  R3`)
	if err != nil {
		t.Fatal(err)
	}
	w := first.Worlds[0]
	if len(w.Entries) != 1 || w.Entries[0].Text != "W1\nsecond line" ||
		len(w.Realms[0].Entries) != 2 || w.Realms[0].Entries[1].Text != "R2" {
		t.Fatal(w)
	}
	second, err := Parse("---- W\r\n  W3\r\n=== R\r\n  R4")
	if err != nil {
		t.Fatal(err)
	}
	tables, err := BuildTables(first, second)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct{ kind, name, text string }{
		{"world", "W", "W1\nsecond line"},
		{"realm", "R", "R1"}, {"realm", "R", "R2"},
		{"theme", "T", "T1"}, {"theme", "T", ""},
		{"realm", "S", "S1"}, {"world", "W", "W2"},
		{"realm", "R", "R3"}, {"world", "W", "W3"}, {"realm", "R", "R4"},
	}
	rows := tables.Statements
	if len(rows) != len(want) {
		t.Fatal(rows)
	}
	for i, v := range want {
		row := rows[i]
		owner := tables.Declarations[row.OwnerID-1]
		schema := tables.Declarations[row.SchemaID-1]
		if owner.Kind != v.kind || owner.Name != v.name || owner.World != "W" {
			t.Fatalf("row %d owner: %+v", i, owner)
		}
		if v.text == "" {
			if schema.Name != "->" {
				t.Fatal(schema)
			}
		} else if schema.Kind != "builtin" || schema.Name != "Text" || len(row.Elements) != 1 ||
			row.Elements[0].Type != "text" || row.Elements[0].Value != v.text {
			t.Fatalf("row %d: %+v", i, row)
		}
	}
	if rows[0].OwnerID != rows[6].OwnerID || rows[0].OwnerID != rows[8].OwnerID ||
		rows[1].OwnerID != rows[7].OwnerID || rows[1].OwnerID != rows[9].OwnerID ||
		rows[0].Note != "paragraph note" || tables.Declarations[rows[0].OwnerID-1].Note != "world note" ||
		len(tables.Declarations[rows[1].OwnerID-1].Opens) != 1 {
		t.Fatal("namespace reuse, notes or opens")
	}
}

func TestNamespaceTextWithoutThemes(t *testing.T) {
	for _, tc := range []struct{ header, kind string }{
		{"----", "world"}, {"===", "realm"}, {"---- W", "world"}, {"=== R", "realm"},
	} {
		f, err := Parse(tc.header + "\n  A -> B\n\n  A -> B")
		if err != nil {
			t.Fatal(err)
		}
		tables := f.Tables()
		if len(tables.Statements) != 2 {
			t.Fatal(tables.Statements)
		}
		for _, s := range tables.Statements {
			if tables.Declarations[s.OwnerID-1].Kind != tc.kind ||
				tables.Declarations[s.SchemaID-1].Name != "Text" || s.Elements[0].Value != "A -> B" {
				t.Fatal(tc.header, s)
			}
		}
		for _, line := range []string{"X -> Y", "define F()", "[S]", "@source(x)\n  paragraph"} {
			if _, err := Parse(tc.header + "\n  prose\n" + line); err == nil {
				t.Errorf("accepted %q under %q", line, tc.header)
			}
		}
	}
}

func TestTextBoundaries(t *testing.T) {
	for _, src := range []string{
		"  before theme", "[[T]]\nplain prose", "[[T]]\n@source(x)\n  paragraph",
		"[[T]]\ndefine F() {\n    @role\n  text\n}",
		"[[T]]\n    A ~> B {\n    @role\n  text\n}",
	} {
		if _, err := Parse(src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
	f, err := Parse("[[T]]\n  A -> B\n    A\n  -> B\n  => C\n    || D -> E\n  More.\n=== R\n[[U]]\n  End.")
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	if len(es) != 4 || es[0].Text != "A -> B" || len(es[1].Relation.Operators) != 2 ||
		es[2].Kind != "juxtaposition" || es[3].Text != "More." || f.Worlds[0].Realms[1].Themes[0].Entries[0].Text != "End." {
		t.Fatal(es)
	}
}

func TestTextAfterReplacingDescriptions(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		f, err := Parse(strings.Join([]string{"[[T]]", "  First.", "    A = old", "    B = old", "  Second."}, nl))
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Add("    B = new" + nl + "    A = new"); err != nil {
			t.Fatal(err)
		}
		es := f.Worlds[0].Realms[0].Themes[0].Entries
		if len(es) != 4 || es[0].Text != "First." || es[1].Text != "Second." ||
			!strings.Contains(f.source, "First."+nl+nl+"  Second.") {
			t.Fatalf("lost paragraph boundary: %q", f.source)
		}
	}
}

func TestTextSpecExamples(t *testing.T) {
	for _, path := range []string{"../SPEC.md", "../SPEC.ja.md"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		_, intro, _ := strings.Cut(string(data), "```text")
		example, _, _ := strings.Cut(intro, "```")
		file, err := Parse(example)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		tables := file.Tables()
		if len(tables.Statements) < 2 {
			t.Fatalf("%s: expected world and realm paragraphs", path)
		}
		for i, kind := range []string{"world", "realm"} {
			s := tables.Statements[i]
			if tables.Declarations[s.OwnerID-1].Kind != kind || tables.Declarations[s.SchemaID-1].Name != "Text" {
				t.Fatalf("%s: expected prose under %s, got %+v", path, kind, s)
			}
		}

		_, section, _ := strings.Cut(string(data), "### 2.4 ")
		_, block, _ := strings.Cut(section, "```text")
		src, rest, _ := strings.Cut(block, "```")
		f, err := Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		rows := f.Tables().Statements
		if len(rows) != 2 || rows[0].Elements[0].Type != "text" || rows[0].Note == "" || len(rows[1].Elements) != 2 {
			t.Fatalf("%s: %+v", path, rows)
		}
		_, block, _ = strings.Cut(rest, "```text")
		src, _, _ = strings.Cut(block, "```")
		f, err = Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		rows = f.Tables().Statements
		if len(rows) != 6 || rows[0].Elements[0].Type != "text" || rows[4].Elements[0].Type != "text" {
			t.Fatalf("%s: expected prose in both blocks: %+v", path, rows)
		}
	}
}
