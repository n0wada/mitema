package mitema

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestOpenExternalOverloads(t *testing.T) {
	local, err := Parse(`---- Mine
=== Notes
open Science.Sociology as S
open Arts.Other
[[Study]]
define F(X) like local
define Copy(X) like S::Theory.F
    F(A)
    S::F(A => B)
    Other::F(A)
    G(S::F(A))
    A =[S::F(B)]=> C
    S::Theory.X -> Other::Theme.Y
    Alias=[S::Theory.X]`)
	if err != nil {
		t.Fatal(err)
	}
	realm := local.Worlds[0].Realms[0]
	if len(realm.Opens) != 2 || realm.Opens[1].Alias != "Other" {
		t.Fatal(realm.Opens)
	}
	es := realm.Themes[0].Entries
	if es[1].Like.World != "Science" || es[1].Like.Realm != "Sociology" || !slices.Equal(es[1].Like.Parts, []string{"Theory", "F"}) {
		t.Fatal(es[1].Like)
	}
	paths := es[8].SynonymPaths
	if len(paths) != 1 || paths[0].World != "Science" || paths[0].Realm != "Sociology" || !slices.Equal(paths[0].Parts, []string{"Theory", "X"}) {
		t.Fatal(paths)
	}
	tables := local.Tables()
	row := tables.Statements[1]
	missing := tables.Declarations[row.SchemaID-1]
	if missing.World != "Science" || missing.Realm != "Sociology" || missing.Theme != TopLevel || row.SchemaID == tables.Statements[0].SchemaID {
		t.Fatal(missing)
	}
	if tables.Declarations[row.OwnerID-1].World != "Mine" {
		t.Fatal(row)
	}
	library, err := Parse(`---- Science
=== Sociology
[[Theory]]
define F(X) like general
define F(X => Y) like symbol
---- Arts
=== Other
[[Theme]]
define F(X) like other`)
	if err != nil {
		t.Fatal(err)
	}
	scope := Scope{World: "Mine", Realm: "Notes", Theme: "Study"}
	call := es[3].Left.Items[0].Atoms[0]
	if _, err := scope.Resolve(call, local); err == nil {
		t.Fatal("fell back to local declaration")
	}
	d, err := scope.Resolve(call, local, library)
	if err != nil || !slices.Equal(d.Like.Parts, []string{"symbol"}) {
		t.Fatal(d, err)
	}
	if len(scope.Entries(local, library)) != len(es) {
		t.Fatal("external entries leaked into local realm")
	}
	for _, files := range [][]*File{{local, library}, {library, local}} {
		tables, err = BuildTables(files...)
		if err != nil {
			t.Fatal(err)
		}
		rows := tables.Statements
		for i, want := range []string{"local", "symbol", "other"} {
			if modelName(tables.Declarations[rows[i].SchemaID-1].Like) != want {
				t.Fatal(rows[i])
			}
		}
		id := rows[3].Elements[0].SchemaID
		if modelName(tables.Declarations[id-1].Like) != "general" || rows[4].Elements[2].SchemaID != id {
			t.Fatal(rows)
		}
		if rows[5].Elements[0].Path.World != "Science" || rows[5].Elements[1].Path.World != "Arts" {
			t.Fatal(rows[5])
		}
		data, err := json.Marshal(tables)
		if err != nil || !strings.Contains(string(data), `"opens":[{"world":"Science","realm":"Sociology","alias":"S"}`) || !strings.Contains(string(data), `"like":{"world":"Science","realm":"Sociology","parts":["Theory"],"name":"F"}`) {
			t.Fatal(err, string(data))
		}
	}
}

func TestOpenScope(t *testing.T) {
	f, err := Parse(`open "W.1"."Law as practice" as "my::book"
[[T]]
    "my::book"::Read()
=== R
open W.R
[[T]]
    R::F()
=== R
open Other.R
[[T]]
    R::F()
---- Next
===
[[T]]
    open -> as`)
	if err != nil {
		t.Fatal(err)
	}
	rows := f.Tables()
	for i, w := range []string{"W.1", "W", "Other"} {
		if rows.Declarations[rows.Statements[i].SchemaID-1].World != w {
			t.Fatal(rows.Statements[i])
		}
	}
	for _, src := range []string{"open A", "open W. as X", "open W.R as", "open W.R as A\nopen Other.R as A", "open W.R\n=== X\n[[T]]\n    R::F()", "open W.R\n---- X\n[[T]]\n    R::F()", "[[T]]\n    open W.R", "[[T]]\n    W.R::F()", "open W.R\n[[T]]\n    R::T.F()", "open W.R\n[[T]]\ndefine R::F()"} {
		if _, err := Parse(src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestOpenSpecExamples(t *testing.T) {
	for _, path := range []string{"../SPEC.ja.md", "../SPEC.md"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		_, section, _ := strings.Cut(string(data), "### 1.4 ")
		_, block, _ := strings.Cut(section, "```text")
		src, _, _ := strings.Cut(block, "```")
		f, err := Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if len(f.Worlds[0].Realms[0].Opens) != 2 || len(f.Tables().Statements) != 2 {
			t.Fatalf("%s: missing open or application", path)
		}
	}
}
