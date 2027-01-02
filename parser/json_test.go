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

func TestJSONUnknownArguments(t *testing.T) {
	tables := parseTables(t, `[[T]]
define F(A, B, C, D)
    F(??, "??", [??], D=*??*)`)
	data, err := json.Marshal(tables)
	if err != nil {
		t.Fatal(err)
	}
	want := `[
		{"type":"unknown"},
		{"type":"name","value":"??"},
		{"type":"list","elements":[{"type":"unknown"}]},
		{"type":"unknown","keyword":"D","emphasis":1}
	]`
	rows := decodeJSON(t, data).(map[string]any)["statements"].([]any)
	got := rows[0].(map[string]any)["elements"]
	if !reflect.DeepEqual(got, decodeJSON(t, []byte(want))) {
		t.Fatalf("unexpected arguments: %v", got)
	}
}

func TestJSONMappingAndChain(t *testing.T) {
	tables := parseTables(t, `[[T]]
    A ~> B {
    C ~> D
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

func TestJSONJuxtaposedMappings(t *testing.T) {
	checkJSONJuxtaposedExpressions(t, "mapping", "~>", `[[類推]]
水流 ~> 電流
水圧差 -[生じさせる]-> 水流 ~> 電位差 -[生じさせる]-> 電流
水流 ~> 電流 || 水圧差 -[生じさせる]-> 水流 ~> 電位差 -[生じさせる]-> 電流`)
}

func TestJSONJuxtaposedDefinitions(t *testing.T) {
	checkJSONJuxtaposedExpressions(t, "definition", "=", `[[衣装]]
外套 = [マント]
外套 = 衣服の上に着る上着
外套 = [マント] || 外套 = 衣服の上に着る上着`)
}

func checkJSONJuxtaposedExpressions(t *testing.T, kind, schema, source string) {
	t.Helper()
	tables := parseTables(t, source)
	data, err := json.Marshal(tables)
	if err != nil {
		t.Fatal(err)
	}
	rows := decodeJSON(t, data).(map[string]any)["statements"].([]any)
	if len(rows) != 3 {
		t.Fatalf("expected two standalone statements and one pair, got %d rows", len(rows))
	}
	cells := rows[2].(map[string]any)["elements"].([]any)
	if len(cells) != 2 {
		t.Fatal(cells)
	}
	for i, cell := range cells {
		standalone := rows[i].(map[string]any)
		want := map[string]any{
			"type": kind, "schema": schema,
			"schema_id": standalone["schema_id"], "elements": standalone["elements"],
		}
		if !reflect.DeepEqual(cell, want) {
			t.Errorf("cell %d: got %#v, want %#v", i, cell, want)
		}
	}
}

func TestJSONJuxtaposedApplications(t *testing.T) {
	tables := parseTables(t, `[[贈り物]]
define 贈与(贈る者, 受取人, 贈り物)
記録(贈与(太郎, 受取人=??, 贈り物=箱([本, 花])), 終了())
贈与(太郎, 受取人=??, 贈り物=箱([本, 花])) || 終了()`)
	data, err := json.Marshal(tables)
	if err != nil {
		t.Fatal(err)
	}
	rows := decodeJSON(t, data).(map[string]any)["statements"].([]any)
	if len(rows) != 2 {
		t.Fatalf("expected one call and one pair, got %d rows", len(rows))
	}
	args := rows[0].(map[string]any)["elements"]
	cells := rows[1].(map[string]any)["elements"].([]any)
	if !reflect.DeepEqual(cells, args) {
		t.Fatalf("calls in cells differ from nested calls: got %#v, want %#v", cells, args)
	}
	if empty := cells[1].(map[string]any); empty["type"] != "application" || !reflect.DeepEqual(empty["elements"], []any{}) {
		t.Fatal(empty)
	}
}

func TestJSONDetailedTables(t *testing.T) {
	tables := parseTables(t, `---- Mine
=== Notes
open Science.Sociology as S
open Arts.Other
[[Study]]
@source(book) #review ## confirmed
[Examples.Gifts.Local] #sample ## section note
## 贈与の例
define 贈与(贈る者, 受取人) like recipient
define 贈与(贈る者, 品物) like gift
define F(X) {
  X brings B to mind.
    X -> B
}
    贈与(太郎, 受取人=花子)
    贈与(品物=[本, 花], 贈る者=太郎)
@source(book) #review ## page 3
    **A -> ?? x-> B?** #tag ## note
    A ~> B {
    C ~> D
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

func TestJSONCommentsOnly(t *testing.T) {
	tables := parseTables(t, "  intro\n\n  intro")
	data, err := json.Marshal(tables)
	if err != nil {
		t.Fatal(err)
	}
	rows := decodeJSON(t, data).(map[string]any)["statements"].([]any)
	if len(rows) != 2 || !reflect.DeepEqual(rows[0], rows[1]) {
		t.Fatal(rows)
	}
	owner := int(rows[0].(map[string]any)["owner_id"].(float64))
	if d := tables.Declarations[owner-1]; d.Kind != "realm" || d.World != "" || d.Realm != "" {
		t.Fatal(d)
	}
	tables.Comments[0].OwnerID = 0
	if _, err := json.Marshal(tables); err == nil {
		t.Fatal("accepted a comment without an owner")
	}
}

func TestJSONCommentOrder(t *testing.T) {
	const source = "[[T]]\n[S]\n  first  \r\n  second\t\r\n\n  first\n" +
		"A -> B -> C ## chain\n  after chain\n" +
		"A ~> B {\n  before\n    X ~> Y\n  between\n    U ~> V\n  after\n}\n" +
		"  outside\nA -> D\n  last"
	tables := parseTables(t, source)
	plain := parseTables(t, "[[T]]\n[S]\nA -> B -> C ## chain\nA ~> B {\n    X ~> Y\n    U ~> V\n}\nA -> D")
	if !reflect.DeepEqual(tables.Statements, plain.Statements) || !reflect.DeepEqual(tables.Declarations, plain.Declarations) {
		t.Fatal("comments changed statements, references or declarations")
	}
	data, err := json.Marshal(tables)
	if err != nil {
		t.Fatal(err)
	}
	root := decodeJSON(t, data).(map[string]any)
	rows := root["statements"].([]any)
	want := []struct {
		text  string // Empty for a Statement.
		depth int
	}{
		{"first  \nsecond\t", 0}, {"first", 0},
		{"", 0}, {"", 0}, {"", 0}, {"after chain", 0},
		{"", 0}, {"before", 1}, {"", 1}, {"between", 1}, {"", 1}, {"after", 1},
		{"outside", 0}, {"", 0}, {"last", 0},
	}
	if len(root) != 2 || len(rows) != len(want) {
		t.Fatal(string(data))
	}
	owner := float64(plain.Statements[0].OwnerID)
	id := 0
	for i, expected := range want {
		row := rows[i].(map[string]any)
		if row["depth"] != float64(expected.depth) || row["owner_id"] != owner {
			t.Fatalf("wrong depth or owner at %d: %v", i, row)
		}
		if expected.text == "" {
			id++
			if row["id"] != float64(id) || row["type"] != nil {
				t.Fatalf("expected statement %d at %d: %v", id, i, row)
			}
		} else if len(row) != 4 || row["type"] != "comment" || row["text"] != expected.text {
			t.Fatalf("comment at %d: %v", i, row)
		}
	}
}

func TestDepthInReopenedSection(t *testing.T) {
	tables := parseTables(t, "[[T]]\n[S.Sub]\nA ~> B {\n  same\n}\n  same\n[S.Sub]\n    C -> D")
	rows, comments := tables.Statements, tables.Comments
	if len(rows) != 2 || len(comments) != 2 || len(rows[0].Elements[2].Elements) != 0 {
		t.Fatal(rows, comments)
	}
	owner := rows[0].OwnerID
	if rows[1].OwnerID != owner || rows[0].Depth != 0 || rows[1].Depth != 0 {
		t.Fatal(rows)
	}
	for i, depth := range []int{1, 0} {
		if comments[i] != (mitema.Comment{OwnerID: owner, Depth: depth, Text: "same", AfterStatements: 1}) {
			t.Fatal(comments)
		}
	}
}

func TestCommentsAcrossFiles(t *testing.T) {
	var files []*mitema.File
	for _, src := range []string{
		"  preamble\n=== R\n[[T]]\nA = old\n  kept\ndefine F() {\nX ~> Y {\n  discarded\n}\n}\nA -> B",
		"=== R\n  next file\n[[T]]\n  kept\nA = new\ndefine F() {\n  definition\n}\n---- W\n  world\n=== S\n  realm",
	} {
		f, err := mitema.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	tables, err := mitema.BuildTables(files...)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		kind, name, text string
		after            int
	}{
		{"realm", "", "preamble", 0},
		{"theme", "T", "kept", 0},
		{"realm", "R", "next file", 1},
		{"theme", "T", "kept", 1},
		{"world", "W", "world", 2},
		{"realm", "S", "realm", 2},
	}
	if len(tables.Comments) != len(want) || len(tables.Statements) != 2 {
		t.Fatal(tables.Comments, tables.Statements)
	}
	for i, c := range tables.Comments {
		d := tables.Declarations[c.OwnerID-1]
		if d.Kind != want[i].kind || d.Name != want[i].name || c.Text != want[i].text || c.AfterStatements != want[i].after || c.Depth != 0 {
			t.Fatalf("comment %d: %+v, owner %+v", i, c, d)
		}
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
    **A x-> B?** #tag ## note
    A -> ?B`)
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
				if key == "label_applications" || key == "status" || key == "negated" || key == "applied_schema_id" || key == "uncertain" {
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
	op := rel["operators"].([]any)[0].(map[string]any)
	if op["kind"] != "x==>" {
		t.Fatal(op)
	}
	label := op["label"].(map[string]any)
	if label["type"] != "application" || label["schema_id"] != first["schema_id"] {
		t.Fatal(label)
	}
	equal(label["elements"], "[]")
	equal(elements(2)[0].(map[string]any)["elements"], "[]")
	equal(elements(2)[1], `{"type":"list","elements":[]}`)
	equal(elements(2)[2], `{"type":"path","path":{"world":"W","realm":"R","parts":["T","X"]}}`)
	def := elements(2)[3].(map[string]any)
	if def["type"] != "definition" || def["schema"] != "=" || def["schema_id"] == nil {
		t.Fatal(def)
	}
	last := rows[3].(map[string]any)
	if last["emphasis"] != float64(2) {
		t.Fatal(last)
	}
	equal(last["tags"], `["tag"]`)
	equal(last["note"], `"note"`)
	equal(elements(4)[1], `{"type":"name","value":"B","uncertainty":"prediction"}`)
	equal(elements(3)[1], `{"type":"name","value":"B","uncertainty":"uncertain"}`)
}

func TestModelLocations(t *testing.T) {
	parse := func(src string) *mitema.File {
		f, err := mitema.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	local := parse(`---- W
=== R
[[Local]]
define Copy() like Base
define Explicit() like Other."A.B".Base
define Missing() like Unknown
define Root() like Plain
define Plain()
define Base(X)
`)
	library := parse(`---- W
=== R
[[Library]]
[A.B]
define Base(X)
define Base(X,Y)
`)
	extra := parse(`---- W
=== R
[[Library]]
[C]
define Base(X,Y,Z)
`)
	for _, tc := range []struct {
		files []*mitema.File
		want  string
	}{
		{[]*mitema.File{local, library}, `{"world":"W","realm":"R","parts":["Library","A","B"],"name":"Base"}`},
		{[]*mitema.File{local, library, extra}, `{"world":"W","realm":"R","parts":[],"name":"Base"}`},
	} {
		tables, err := mitema.BuildTables(tc.files...)
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(tables)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]any{}
		for _, raw := range decodeJSON(t, data).(map[string]any)["declarations"].([]any) {
			row := raw.(map[string]any)
			if ref, ok := row["like"]; ok {
				got[row["name"].(string)] = ref
			}
		}
		want := decodeJSON(t, []byte(`{
 "Copy":`+tc.want+`,
 "Explicit":{"world":"W","realm":"R","parts":["Other","A.B"],"name":"Base"},
 "Missing":{"world":"W","realm":"R","parts":[],"name":"Unknown"},
 "Root":{"world":"W","realm":"R","parts":["Local"],"name":"Plain"}
 }`))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	}
}

func TestPathNamespacesAndApplications(t *testing.T) {
	tables := parseTables(t, `---- W
=== R
open Library.One as A
open Library.Two as B
[[T]]
    T."X.Y" -> Other::Theme
    X = [T.Y, A::Theme.Z]
    G(A::F(X), B::F(X))
    A::F(X) = first
    B::F(X) = second`)
	data, err := json.Marshal(tables)
	if err != nil {
		t.Fatal(err)
	}
	rows := decodeJSON(t, data).(map[string]any)["statements"].([]any)
	if len(rows) != 5 {
		t.Fatalf("expected both descriptions, got %d statements", len(rows))
	}
	elements := func(i int) []any { return rows[i].(map[string]any)["elements"].([]any) }
	for _, tc := range []struct {
		got  any
		want string
	}{
		{elements(0)[0], `{"type":"path","path":{"world":"W","realm":"R","parts":["T","X.Y"]}}`},
		{elements(0)[1], `{"type":"path","path":{"world":"W","realm":"Other","parts":["Theme"]}}`},
		{elements(1)[1], `{"type":"list","elements":[{"type":"path","path":{"world":"W","realm":"R","parts":["T","Y"]}},{"type":"path","path":{"world":"Library","realm":"One","parts":["Theme","Z"]}}]}`},
	} {
		if !reflect.DeepEqual(tc.got, decodeJSON(t, []byte(tc.want))) {
			t.Fatalf("got %#v, want %s", tc.got, tc.want)
		}
	}
	for i, realm := range []string{"One", "Two"} {
		call := elements(2)[i].(map[string]any)
		id := int(call["schema_id"].(float64))
		target := tables.Declarations[id-1]
		if _, hasPath := call["path"]; hasPath || tables.Statements[2].Elements[i].Path != nil || call["schema"] != "F" || target.World != "Library" || target.Realm != realm {
			t.Fatal(call, target)
		}
	}
}

func TestOperatorLabels(t *testing.T) {
	tables := parseTables(t, `[[T]]
    A =[F(B)]=> C
    X -> (A =[F]=> B -> C =[F(B)]=> D)`)
	edge := tables.Statements[0].Elements[2]
	ops := tables.Statements[1].Elements[1].Elements[0].Operators
	if edge.Type != "application" || len(ops) != 3 || ops[0].Label != "F" || ops[1].Label != nil || !reflect.DeepEqual(ops[2].Label, &edge) {
		t.Fatal(edge, ops)
	}
	data, err := json.Marshal(tables)
	if err != nil {
		t.Fatal(err)
	}
	rows := decodeJSON(t, data).(map[string]any)["statements"].([]any)
	label := rows[0].(map[string]any)["elements"].([]any)[2]
	term := rows[1].(map[string]any)["elements"].([]any)[1].(map[string]any)
	rel := term["elements"].([]any)[0].(map[string]any)
	want := []any{map[string]any{"kind": "==>", "label": "F"}, map[string]any{"kind": "->"}, map[string]any{"kind": "==>", "label": label}}
	if !reflect.DeepEqual(rel["operators"], want) {
		t.Fatalf("got %#v, want %#v", rel["operators"], want)
	}
}
