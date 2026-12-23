package mitema_test

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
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

func TestJSONSpecExample(t *testing.T) {
	for _, path := range []string{"../SPEC.md", "../SPEC.ja.md"} {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			_, section, ok := strings.Cut(strings.ReplaceAll(string(data), "\r\n", "\n"), "### 10.3 ")
			if !ok {
				t.Fatal("missing section 10.3")
			}
			block := func(lang string) string {
				_, body, ok := strings.Cut(section, "```"+lang+"\n")
				if !ok {
					t.Fatalf("missing %s example", lang)
				}
				text, _, _ := strings.Cut(body, "\n```")
				return text
			}
			tables := parseTables(t, block("text"))
			want := decodeJSON(t, []byte(block("json"))).(map[string]any)
			// The example includes only referenced schemas and renumbers them.
			ids := make(map[int]int)
			var schemas []mitema.Schema
			for _, item := range want["schemas"].([]any) {
				row := item.(map[string]any)
				for _, s := range tables.Schemas {
					if s.Kind == row["kind"] && s.Name == row["name"] {
						id := int(row["id"].(float64))
						ids[s.ID], s.ID = id, id
						schemas = append(schemas, s)
					}
				}
			}
			tables.Schemas = schemas
			for i, s := range tables.Statements {
				tables.Statements[i].OwnerID = ids[s.OwnerID]
				tables.Statements[i].SchemaID = ids[s.SchemaID]
			}
			got, err := json.MarshalIndent(tables, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(decodeJSON(t, got), want) {
				t.Fatalf("output differs from section 10.3:\n%s", got)
			}
		})
	}
}

func TestJSONEmptyTables(t *testing.T) {
	got, err := json.Marshal(mitema.Tables{})
	if err != nil || string(got) != `{"schemas":[],"statements":[]}` {
		t.Fatal(string(got), err)
	}
}

func TestJSONNestedElements(t *testing.T) {
	tables := parseTables(t, `[[T]]
@important #review
@important #review ##
@source(book)
F()
X -> (A not =[F()]=> B?)
G(H(), [], W.R/T.X, A = [B])
**A not -> B?** #tag ## note`)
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
			for _, value := range x {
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
	nominal := elements(1)[1].(map[string]any)
	rel := nominal["elements"].([]any)[0].(map[string]any)
	if nominal["type"] != "nominalization" || rel["type"] != "relation" || rel["schema"] != "==>" {
		t.Fatal(nominal)
	}
	equal(rel["operators"], `[{"kind":"==>","negated":true,"label":"F"}]`)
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
	if last["status"] != "negative" || last["emphasis"] != float64(2) {
		t.Fatal(last)
	}
	equal(last["tags"], `["tag"]`)
	equal(last["notes"], `["note"]`)
	equal(elements(3)[1], `{"type":"name","value":"B","uncertain":true}`)
}
