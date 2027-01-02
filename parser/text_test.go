package mitema

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestSourceComments(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		src := strings.Join([]string{
			"  A -> B", "  || \"", "---- W", "  A = B", "=== R", "  define F()",
			"[[T]]", "  [S]", "[S]", "  'a' || b ## literal", "  more prose",
			"A -> B", "  ## note", "  A -> B", "## detached", "  more prose",
		}, nl)
		f, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if len(f.Worlds) != 2 || f.Worlds[0].Name != "" || f.Worlds[1].Name != "W" {
			t.Fatalf("missing initial unnamed world: %+v", f.Worlds)
		}
		es := f.Worlds[1].Realms[0].Themes[0].Sections[0].Entries
		if len(es) != 1 || es[0].Position != (Position{12, 1}) || len(f.Annotations) != 2 || f.source != src {
			t.Fatal(es)
		}
		tables := f.Tables()
		if len(tables.Statements) != 1 || tables.Statements[0].Note != "note" {
			t.Fatal(tables.Statements)
		}
		want := []struct{ kind, name, text string }{
			{"realm", "", "A -> B\n|| \""},
			{"world", "W", "A = B"},
			{"realm", "R", "define F()"},
			{"theme", "T", "[S]"},
			{"section", "S", "'a' || b ## literal\nmore prose"},
			{"section", "S", "A -> B"},
			{"section", "S", "more prose"},
		}
		if len(tables.Comments) != len(want) {
			t.Fatal(tables.Comments)
		}
		for i, c := range tables.Comments {
			d := tables.Declarations[c.OwnerID-1]
			if d.Kind != want[i].kind || d.Name != want[i].name || c.Text != want[i].text {
				t.Fatalf("comment %d: %+v, owner %+v", i, c, d)
			}
		}
		for _, d := range tables.Declarations {
			if d.Kind == "builtin" {
				if d.Name == "Text" || d.Note == "" {
					t.Fatal(d)
				}
			} else if d.Note != "" {
				t.Fatal(d)
			}
		}
		data, err := json.Marshal(tables)
		if err != nil || !strings.Contains(string(data), "literal") || strings.Contains(string(data), `"description":`) || !strings.Contains(string(data), `"note":"左辺から右辺への意味のつながりを表す。"`) {
			t.Fatal(err, string(data))
		}
	}
}

func TestDoubleSlashIsLiteralInProse(t *testing.T) {
	for _, line := range []string{"// memo", "    // memo"} {
		if _, err := Parse("[[T]]\n" + line); err == nil {
			t.Errorf("accepted %q as a comment", line)
		}
	}
	f, err := Parse("[[T]]\ndefine F() {\n  // literal\n  next line\n}")
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Worlds[0].Realms[0].Themes[0].Entries[0].Description; got != "// literal\nnext line" {
		t.Fatalf("description: %q", got)
	}
}

func TestStatementIndentation(t *testing.T) {
	for _, prefix := range []string{"", " ", "  ", "   ", "    ", "\t", "  \t"} {
		for _, gap := range []string{"\n", "\n\n", "\r\n", "\r\n\r\n"} {
			lines := []string{"A -> B", "F(X)", "A = B", "A || B", "A ~> B"}
			src := "[[T]]" + gap + prefix + strings.Join(lines, gap+prefix)
			f, err := Parse(src)
			if err != nil {
				t.Fatalf("%q: %v", src, err)
			}
			es := f.Worlds[0].Realms[0].Themes[0].Entries
			if prefix == "  " {
				if len(es) != 0 {
					t.Fatal(es)
				}
				continue
			}
			if len(es) != len(lines) {
				t.Fatal(es)
			}
			for i, kind := range []string{"relation", "application", "definition", "juxtaposition", "mapping"} {
				if es[i].Kind != kind || es[i].Position.Column != len(prefix)+1 {
					t.Fatal(es[i])
				}
			}
		}
	}
}

func TestInvalidStatementIndentation(t *testing.T) {
	for _, line := range []string{
		"plain prose", "   plain prose", "    plain prose", "    [[U]]", "    [S]",
		"    define F()", "    ---- W", "    === R", "@source(x)\n  prose",
		"define F() {\n    @role\n  text\n}", "A ~> B {\n@role\n  text\n}",
	} {
		if _, err := Parse("[[T]]\n" + line); err == nil {
			t.Errorf("accepted %q", line)
		}
	}
}

func TestDefineRejectsNotes(t *testing.T) {
	for _, src := range []string{
		"define F(X) ## inline", "define F(X) like G #tag ## inline",
		"define F(X)\n## below", "define F(X) #tag\n##",
		"define F(X) {\n  ## note\n}", "define F(X) {\n#tag ##\n}",
		"define F(X) {\n#tag\n  ## note\n  text\n}",
	} {
		if _, err := Parse("[[T]]\n" + src); err == nil || !strings.Contains(err.Error(), "define 宣言に ##") {
			t.Errorf("%q: %v", src, err)
		}
	}
}

func TestDefineNoteAndStatementAnnotations(t *testing.T) {
	f, err := Parse(`[[T]]
[S] ## section
@source(book) ## metadata
define F(X) {
  #tag
  Meaning of X.

    X -> Y ## relation
    X ~> Y {
        ## mapping
        A ~> B ## detail
    }
}`)
	if err != nil {
		t.Fatal(err)
	}
	tb := f.Tables()
	if len(tb.Statements) != 3 {
		t.Fatal(tb.Statements)
	}
	d := tb.Declarations[tb.Statements[0].OwnerID-1]
	if d.Note != "Meaning of X." || len(d.Tags) != 1 || d.Tags[0] != "tag" ||
		len(d.Metadata) != 1 || commentText(t, d.Metadata[0].Annotations[0]) != "metadata" {
		t.Fatal(d)
	}
	for i, want := range []string{"relation", "mapping", "detail"} {
		if tb.Statements[i].Note != want {
			t.Fatal(tb.Statements[i])
		}
	}
}

func TestProseOnlyDefinition(t *testing.T) {
	f, err := Parse(`[[居間]]
define 居心地のよい距離(人A, 人B) {
  お互いの存在を感じられるが、
  相手に応答することを求められない距離。
}`)
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	d := tables.Declarations[len(tables.Declarations)-1]
	if d.Note != "お互いの存在を感じられるが、\n相手に応答することを求められない距離。" || len(tables.Statements) != 0 {
		t.Fatal(d, tables.Statements)
	}
}

func TestDefinitionParagraphWhitespace(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		src := strings.Join([]string{
			"[[T]]", "define F(X) {", "  First  line.  ", "  Second.\t",
			"", "  Third.", "}", "  Outside.", "  Still outside.",
		}, nl)
		f, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		es := f.Worlds[0].Realms[0].Themes[0].Entries
		if len(es) != 1 || es[0].Description != "First  line.  \nSecond.\t\n\nThird." || f.source != src {
			t.Fatalf("unexpected entries or changed source: %+v, %q", es, f.source)
		}
	}
}

func TestProseInsideBlocks(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		f, err := Parse(strings.ReplaceAll(`[[T]]
define Text(X) {
  #example
  X -> Y
  literal || " #tag ## prose

  Second.
X ~> Y {
  mapping comment
    A ~> B
  another comment
C ~> D
}
  Third.
    X -> Y
}
Text(Z)`, "\n", nl))
		if err != nil {
			t.Fatal(err)
		}
		e := f.Worlds[0].Realms[0].Themes[0].Entries[0]
		want := "X -> Y\nliteral || \" #tag ## prose\n\nSecond.\n\nThird."
		if e.Description != want || len(e.Children) != 2 || len(e.Children[0].Children) != 2 {
			t.Fatal(e)
		}
		tables := f.Tables()
		rows := tables.Statements
		if len(rows) != 5 {
			t.Fatal(rows)
		}
		d := tables.Declarations[rows[4].SchemaID-1]
		if d.Name != "Text" || d.Kind != "schema" || d.Note != want || len(d.Tags) != 1 || d.Tags[0] != "example" || rows[4].Note != "" {
			t.Fatal(d)
		}
		if len(tables.Comments) != 2 ||
			tables.Comments[0] != (Comment{OwnerID: d.ID, Depth: 1, Text: "mapping comment", AfterStatements: 1}) ||
			tables.Comments[1] != (Comment{OwnerID: d.ID, Depth: 1, Text: "another comment", AfterStatements: 2}) {
			t.Fatal(tables.Comments)
		}
		for i, depth := range []int{0, 1, 1, 0, 0} {
			if rows[i].Depth != depth || (i < 4 && rows[i].OwnerID != d.ID) {
				t.Fatal(rows[i])
			}
		}
		refs := rows[0].Elements[2].Elements
		if len(refs) != 2 || refs[0].StatementID != 2 || refs[1].StatementID != 3 {
			t.Fatal(refs)
		}
	}
}

func TestDefineNoteAcrossFiles(t *testing.T) {
	var files []*File
	for _, src := range []string{"[[T]]\nF(A)\ndefine F(X) {\n  old\nX -> A\n}", "[[T]]\ndefine F(X) {\n  new\n}\ndefine F(X,Y) {\n#tag\n}"} {
		f, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	tb, err := BuildTables(files...)
	if err != nil || len(tb.Statements) != 1 {
		t.Fatal(tb, err)
	}
	if d := tb.Declarations[tb.Statements[0].SchemaID-1]; d.Note != "new" {
		t.Fatal(d)
	}
	if d := tb.Declarations[len(tb.Declarations)-1]; d.Note != "" || len(d.Tags) != 1 || d.Tags[0] != "tag" {
		t.Fatal(d)
	}
}

func TestProseBoundaries(t *testing.T) {
	f, err := Parse("[[T]]\n  A -> B\nA\n  -> B\n  => C\n|| D -> E\n  More.\n=== R\n[[U]]\n  End.")
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	if len(es) != 2 || len(es[0].Relation.Operators) != 2 || es[1].Kind != "juxtaposition" || len(f.Worlds[0].Realms[1].Themes[0].Entries) != 0 {
		t.Fatal(es)
	}
}

func TestDefineNoteSurvivesDescriptionReplacement(t *testing.T) {
	f, err := Parse(`[[T]]
define F(X) {
  First paragraph.
    A = old
  Second paragraph.
    A = new ## statement note
}`)
	if err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	if len(tables.Statements) != 1 {
		t.Fatal(tables.Statements)
	}
	row := tables.Statements[0]
	decl := tables.Declarations[row.OwnerID-1]
	if decl.Name != "F" || decl.Note != "First paragraph.\n\nSecond paragraph." {
		t.Fatal(decl)
	}
	if row.Note != "statement note" || row.Elements[1].Type != "text" || row.Elements[1].Value != "new" {
		t.Fatal(row)
	}
}

func TestProseAfterReplacingDescriptions(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		f, err := Parse(strings.Join([]string{"[[T]]", "  First.", "    A = old", "    B = old", "  Second."}, nl))
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Add("    B = new" + nl + "    A = new"); err != nil {
			t.Fatal(err)
		}
		es := f.Worlds[0].Realms[0].Themes[0].Entries
		if len(es) != 2 || !strings.Contains(f.source, "First."+nl+nl+"  Second.") {
			t.Fatalf("lost paragraph boundary: %q", f.source)
		}
		comments := f.Tables().Comments
		if len(comments) != 2 || comments[0].Text != "First." || comments[1].Text != "Second." || comments[1].AfterStatements != 0 {
			t.Fatal(comments)
		}
	}
}

func TestProseSpecExamples(t *testing.T) {
	for _, path := range []string{"../SPEC.md", "../SPEC.ja.md"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		_, section, _ := strings.Cut(string(data), "### 2.4 ")
		_, first, _ := strings.Cut(section, "```text")
		_, second, _ := strings.Cut(first, "```text")
		_, intro, _ := strings.Cut(string(data), "```text")
		for i, src := range []string{intro, first, second} {
			block, _, _ := strings.Cut(src, "```")
			f, err := Parse(block)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			tables := f.Tables()
			rows := tables.Statements
			if len(rows) != []int{3, 1, 4}[i] {
				t.Fatal(path, rows)
			}
			switch i {
			case 1:
				if rows[0].Note == "" {
					t.Fatal(path, "missing relation note")
				}
			case 2:
				owner := tables.Declarations[rows[0].OwnerID-1]
				if owner.Kind != "schema" || owner.Note == "" || len(rows[2].Elements[2].Elements) != 1 {
					t.Fatal(path, owner, rows)
				}
			}
		}
	}
}
