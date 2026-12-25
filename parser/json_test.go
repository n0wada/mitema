package mitema_test

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"mitema"
)

func parseTables(t *testing.T, source string) mitema.Tables {
	t.Helper()
	f, err := mitema.Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	return f.Tables()
}

func decodeJSON(t *testing.T, data []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestJSONMappingAndChain(t *testing.T) {
	tables := parseTables(t, `[[T]]
A ~> B {
    C -> D
}
A -> ?? x-> B?`)
	// Keep only the declarations used here and give them stable IDs.
	ids := make(map[int]int)
	var declarations []mitema.Declaration
	for i, name := range []string{"T", "~>", "->", "Chain", "x->"} {
		for _, d := range tables.Declarations {
			if d.Name == name {
				ids[d.ID], d.ID = i+1, i+1
				declarations = append(declarations, d)
			}
		}
	}
	tables.Declarations = declarations
	for i, s := range tables.Statements {
		tables.Statements[i].OwnerID = ids[s.OwnerID]
		tables.Statements[i].SchemaID = ids[s.SchemaID]
	}
	checkJSONFile(t, tables, "testdata/mapping_chain.json")
}

func TestJSONDetailedTables(t *testing.T) {
	tables := parseTables(t, `---- Mine
=== Notes
open Science.Sociology as S
open Arts.Other
[[Study]]
@source(book) #review ## confirmed
[Examples.Gifts.Local] #sample ## section note
"""贈与の例"""
define 贈与(贈る者, 受取人) like recipient
define 贈与(贈る者, 品物) like gift
define F(X) {
    X -> B
}
贈与(太郎, 受取人=花子)
贈与(品物=[本, 花], 贈る者=太郎)
@source(book) #review ## page 3
**A -> ?? x-> B?** #tag ## note
A ~> B {
    C -> D
}
F([火, 人形, S::Theory.X])
影 -> **火** + 人形?
F([])
F((A = [B]))
X -> (A -> B x=[F(C)]=> D?)`)
	checkJSONFile(t, tables, "testdata/detailed_tables.json")
}

func checkJSONFile(t *testing.T, tables mitema.Tables, path string) {
	t.Helper()
	got, err := json.MarshalIndent(tables, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decodeJSON(t, got), decodeJSON(t, want)) {
		t.Fatalf("output differs from %s:\n%s", path, got)
	}
}

func TestJSONEmptyTables(t *testing.T) {
	got, err := json.Marshal(mitema.Tables{})
	if err != nil || string(got) != `{"declarations":[],"statements":[]}` {
		t.Fatal(string(got), err)
	}
}

func TestJSONNestedElements(t *testing.T) {
	tables := parseTables(t, `[[T]]
@important #review
@important #review ##
@source(book)
F()
X -> (A x=[F()]=> B?)
G(H(), [], W.R::T.X, (A = [B]))
**A x-> B?** #tag ## note`)
	data, err := json.Marshal(tables)
	if err != nil {
		t.Fatal(err)
	}
	root := decodeJSON(t, data).(map[string]any)
	var check func(any)
	check = func(v any) {
		switch x := v.(type) {
		case nil:
			t.Fatal("unexpected null in tables")
		case map[string]any:
			for key, value := range x {
				if key == "status" || key == "negated" {
					t.Fatalf("unexpected field %q", key)
				}
				check(value)
			}
		case []any:
			for _, value := range x {
				check(value)
			}
		}
	}
	check(root)
	equal := func(got any, want string) {
		t.Helper()
		if !reflect.DeepEqual(got, decodeJSON(t, []byte(want))) {
			t.Fatalf("got %#v, want %s", got, want)
		}
	}
	rows := root["statements"].([]any)
	first := rows[0].(map[string]any)
	equal(first["elements"], "[]")
	equal(first["metadata"], `[
		{"name":"important","value":"","annotations":[{"tags":["review"],"text":""}]},
		{"name":"important","value":"","annotations":[{"tags":["review"],"text":""}]},
		{"name":"source","value":"book","annotations":[]}
	]`)
	elements := func(i int) []any {
		return rows[i].(map[string]any)["elements"].([]any)
	}
	relationTerm := elements(1)[1].(map[string]any)
	rel := relationTerm["elements"].([]any)[0].(map[string]any)
	if relationTerm["type"] != "relation_term" || rel["type"] != "relation" || rel["schema"] != "x==>" {
		t.Fatal(relationTerm)
	}
	equal(rel["operators"], `[{"kind":"x==>","label":"F"}]`)
	label := rel["label_applications"].(map[string]any)["0"].(map[string]any)
	if label["type"] != "application" || label["applied_schema_id"] != first["schema_id"] {
		t.Fatal(label)
	}
	equal(label["elements"], "[]")
	equal(elements(2)[0].(map[string]any)["elements"], "[]")
	equal(elements(2)[1], `{"type":"list","elements":[]}`)
	equal(elements(2)[2], `{"type":"path","path":["T","X"],"path_world":"W","path_realm":"R"}`)
	def := elements(2)[3].(map[string]any)
	if def["type"] != "definition" || def["schema"] != "=" || def["applied_schema_id"] == nil {
		t.Fatal(def)
	}
	last := rows[3].(map[string]any)
	if last["emphasis"] != float64(2) {
		t.Fatal(last)
	}
	equal(last["tags"], `["tag"]`)
	equal(last["notes"], `["note"]`)
	equal(elements(3)[1], `{"type":"name","value":"B","uncertain":"uncertain"}`)
}
