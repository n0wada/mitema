package mitema_test

import (
	"mitema"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLatestDescription(t *testing.T) {
	f, err := mitema.Parse("[[T]]\r\n[S]\r\n@id(old)\r\n    A = \"old\r\ntext\" #obsolete\r\n## old\r\n## obsolete\r\n    A = [B]\r\n    A -> B\r\n    A -> B")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Add("    \"A\" = new ## now"); err != nil {
		t.Fatal(err)
	}
	if err := f.Add("    A ="); err == nil {
		t.Fatal("invalid edit accepted")
	}
	path := filepath.Join(t.TempDir(), "test.mitema")
	if err := f.Save(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "[[T]]\r\n[S]\r\n    A = [B]\r\n    A -> B\r\n    A -> B\r\n    \"A\" = new ## now"
	if string(data) != want {
		t.Fatalf("saved %q", data)
	}
	again, err := mitema.Parse(string(data))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []*mitema.File{f, again} {
		rows := file.Tables().Statements
		if len(rows) != 4 || rows[3].Elements[1].Value != "new" || rows[3].Note != "now" {
			t.Fatal(rows)
		}
	}
}

func TestDescriptionScope(t *testing.T) {
	a, err := mitema.Parse("[[T]]\n[S]\n    A = one\n    A = [alias]\n[S]\n    *A* = two\n[Other]\n    A = other")
	if err != nil {
		t.Fatal(err)
	}
	b, err := mitema.Parse("[[T]]\n[S]\n    A = three")
	if err != nil {
		t.Fatal(err)
	}
	tables, err := mitema.BuildTables(a, b)
	if err != nil {
		t.Fatal(err)
	}
	rows := tables.Statements
	if len(rows) != 3 || rows[0].Elements[1].Type != "list" || rows[1].Elements[1].Value != "other" || rows[2].Elements[1].Value != "three" {
		t.Fatal(rows)
	}
	if got := a.Tables().Statements; len(got) != 3 || got[1].Elements[1].Value != "two" {
		t.Fatal(got)
	}
}

func TestDescriptionWithCallLabel(t *testing.T) {
	parse := func(body string) *mitema.File {
		t.Helper()
		f, err := mitema.Parse("[[T]]\n" + body)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	scope := mitema.Scope{Theme: "T"}
	for _, tc := range []struct {
		first, last string
		want        int
	}{
		{"F(*X*)", "F(X)", 1},
		{"F((X = [Y]))", "F((X = [Y ## note\n]))", 1},
		{"F(X)", "F(Y)", 2},
		{"F(X)", "F(X?)", 2},
		{"F", "F()", 2},
	} {
		first := "(A =[" + tc.first + "]=> B) = old"
		last := "(A =[" + tc.last + "]=> B) = new"
		combined := parse(first + "\n" + last)
		a, b := parse(first), parse(last)
		for _, files := range [][]*mitema.File{{combined}, {a, b}} {
			got := scope.Entries(files...)
			if len(got) != tc.want || got[len(got)-1].Description != "new" {
				t.Errorf("%s then %s (%d files): unexpected entries: %+v", tc.first, tc.last, len(files), got)
			}
			tables, err := mitema.BuildTables(files...)
			if err != nil {
				t.Fatal(err)
			}
			rows := tables.Statements
			if len(rows) != tc.want || rows[len(rows)-1].Elements[1].Value != "new" {
				t.Errorf("%s then %s (%d files): unexpected rows: %+v", tc.first, tc.last, len(files), rows)
			}
		}
	}
}

func TestDescriptionRepeatedFile(t *testing.T) {
	a, err := mitema.Parse("[[T]]\nA = first\nA -> B")
	if err != nil {
		t.Fatal(err)
	}
	b, err := mitema.Parse("[[T]]\nA = second\nB = other")
	if err != nil {
		t.Fatal(err)
	}
	tables, err := mitema.BuildTables(a, b, a)
	if err != nil {
		t.Fatal(err)
	}
	rows := tables.Statements
	if len(rows) != 4 || rows[0].Elements[1].Value != "B" || rows[1].Elements[1].Value != "other" ||
		rows[2].Elements[1].Value != "first" || rows[3].Elements[1].Value != "B" {
		t.Fatalf("unexpected descriptions or relation order: %+v", rows)
	}
}

func TestStatementEmphasisAndEnumeration(t *testing.T) {
	f, err := mitema.Parse(`[[T]]
    洞窟 : *****[岩壁, 入口]*****
    ***F(*A*)***
@source(book)
    A -> [
 B, ## item
 C?, D
] #tag ## whole
    **[A,B]** x-> ***[C,D]***
    A -> B, C`)
	if err != nil {
		t.Fatal(err)
	}
	rows := f.Tables().Statements
	if len(rows) != 5 || rows[0].Emphasis != 0 || rows[0].Elements[1].Emphasis != 5 || rows[0].Elements[1].Elements[0].Emphasis != 0 || rows[1].Emphasis != 3 || rows[1].Elements[0].Emphasis != 1 {
		t.Fatal(rows)
	}
	r := rows[2]
	items := r.Elements[1].Elements
	if len(items) != 3 || items[1].Uncertainty != mitema.Uncertain || r.Note != "whole" || r.Tags[0] != "tag" || r.Metadata[0].Value != "book" || items[0].Note != "item" || len(items[1].Note) != 0 {
		t.Fatal(r)
	}
	if rows[3].Emphasis != 0 || rows[3].Elements[1].Emphasis != 3 || rows[3].Elements[0].Emphasis != 2 || len(rows[4].Elements[1].Elements) != 2 {
		t.Fatal(rows)
	}
}
