package mitema

import (
	"slices"
	"strings"
	"testing"
)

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

func TestJuxtapositionMappings(t *testing.T) {
	f, err := Parse(`[[類推]]
水流 ~> 電流 || 対応の例 --授業 #物理 ## 補足
関係の比較 || A -> B? -> C ~> X -[導く]-> Y
"水流 ~> 電流" || <資料> ~> <図>`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	left, right := es[0].Pair[0], es[1].Pair[1]
	if left.Raw != "水流 ~> 電流" || left.Relation != nil || left.Mapping == nil ||
		left.Mapping.Kind != "mapping" || plainName(left.Mapping.Left) != "水流" || plainName(left.Mapping.Right) != "電流" {
		t.Fatal(left)
	}
	if right.Relation != nil || right.Mapping == nil || right.Mapping.Relation == nil || right.Mapping.RightRelation == nil ||
		len(right.Mapping.Relation.Operators) != 2 || !isNameLabel(right.Mapping.RightRelation.Operators[0].Label, "導く") {
		t.Fatal(right)
	}
	tables := f.Tables()
	rows := tables.Statements
	if len(rows) != len(es) || tables.Declarations[rows[0].SchemaID-1].Name != "||" ||
		rows[0].ScopeOfApplication != "授業" || !slices.Equal(rows[0].Tags, []string{"物理"}) || rows[0].Note != "補足" {
		t.Fatal(rows)
	}
	if m := rows[0].Elements[0]; m.Type != "mapping" || m.Schema != "~>" ||
		tables.Declarations[m.SchemaID-1].Name != "~>" || rows[0].Elements[1].Value != "対応の例" {
		t.Fatal(rows[0])
	}
	sides := rows[1].Elements[1].Elements
	if len(sides) != 2 || sides[0].Type != "relation" || sides[1].Type != "relation" ||
		sides[0].Elements[1].Uncertainty != Uncertain || sides[1].Operators[0].Label != "導く" {
		t.Fatal(sides)
	}
	if cells := rows[2].Elements; cells[0].Type != "text" || cells[0].Value != "水流 ~> 電流" ||
		cells[1].Type != "mapping" || cells[1].Elements[0].Type != "resource" {
		t.Fatal(cells)
	}
}

func TestJuxtapositionApplications(t *testing.T) {
	f, err := Parse(`[[贈り物]]
define 贈与(贈る者, 受取人)
define 贈与(贈る者, 品物)
贈与(太郎, 品物=本)
**贈与(太郎, 品物=本)** || 本を贈った。 --太郎 #記録 ## 補足
"贈与(太郎, 品物=本)" || 贈与(太郎, 受取人=花子)
F(X) || F(X) ~> G(Y)`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	cell := es[3].Pair[0]
	call := cell.Application
	if call == nil || cell.Raw != "**贈与(太郎, 品物=本)**" || call.Emphasis != 2 ||
		call.Name.Parts[0] != "贈与" || len(call.Arguments) != 2 || call.Arguments[1].Keyword != "品物" {
		t.Fatal(cell)
	}
	tables := f.Tables()
	rows := tables.Statements
	if len(rows) != 4 || tables.Declarations[rows[1].SchemaID-1].Name != "||" ||
		rows[1].Emphasis != 0 || rows[1].ScopeOfApplication != "太郎" ||
		!slices.Equal(rows[1].Tags, []string{"記録"}) || rows[1].Note != "補足" {
		t.Fatal(rows)
	}
	left, right := rows[1].Elements[0], rows[2].Elements[1]
	if left.Type != "application" || left.Schema != "贈与" || left.SchemaID != rows[0].SchemaID ||
		left.Emphasis != 2 || rows[1].Elements[1].Value != "本を贈った。" ||
		right.Type != "application" || right.SchemaID == left.SchemaID || right.Elements[1].Keyword != "受取人" {
		t.Fatal(left, right)
	}
	if text := rows[2].Elements[0]; text.Type != "text" || text.Value != "贈与(太郎, 品物=本)" {
		t.Fatal(text)
	}
	if cells := rows[3].Elements; cells[0].Type != "application" || cells[1].Type != "mapping" ||
		cells[0].SchemaID != cells[1].Elements[0].SchemaID {
		t.Fatal(cells)
	}
}

func TestJuxtapositionSchemaDeclarationsAreText(t *testing.T) {
	f, err := Parse(`[[贈り物]]
define 贈与(A, B, C) || define 贈与(A, B, C) like 交換
宣言の例 || define  終了() #例
define(X) || "define 贈与"(太郎, 花子, 本)`)
	if err != nil {
		t.Fatal(err)
	}
	rows := f.Tables().Statements
	if len(rows) != 3 {
		t.Fatal(rows)
	}
	for i, pair := range [][2]string{
		{"define 贈与(A, B, C)", "define 贈与(A, B, C) like 交換"},
		{"宣言の例", "define  終了()"},
	} {
		for j, want := range pair {
			if cell := rows[i].Elements[j]; cell.Type != "text" || cell.Value != want {
				t.Errorf("expected text %q, got %+v", want, cell)
			}
		}
	}
	if !slices.Equal(rows[1].Tags, []string{"例"}) {
		t.Fatal(rows[1])
	}
	for i, want := range []string{"define", "define 贈与"} {
		if cell := rows[2].Elements[i]; cell.Type != "application" || cell.Schema != want {
			t.Errorf("expected call to %q, got %+v", want, cell)
		}
	}
}

func TestJuxtapositionDefinitions(t *testing.T) {
	f, err := Parse(`[[衣装]]
外套 = [マント] || 別名 --物語 #衣装 ## 補足
"外套 = [マント]" || 外套=[服装.マント, "服装.マント"]
旅人=[着替え]=> 紳士 || 凡例 = A -> B`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	cell := es[0].Pair[0]
	d := cell.Definition
	if d == nil || d.Kind != "definition" || cell.Raw != "外套 = [マント]" || plainName(d.Left) != "外套" ||
		len(d.SynonymPaths) != 1 || !slices.Equal(d.SynonymPaths[0].Parts, []string{"マント"}) {
		t.Fatal(cell)
	}
	tables := f.Tables()
	rows := tables.Statements
	if len(rows) != 3 || tables.Declarations[rows[0].SchemaID-1].Name != "||" ||
		rows[0].ScopeOfApplication != "物語" || !slices.Equal(rows[0].Tags, []string{"衣装"}) || rows[0].Note != "補足" {
		t.Fatal(rows)
	}
	if text := rows[1].Elements[0]; text.Type != "text" || text.Value != "外套 = [マント]" {
		t.Fatal(text)
	}
	list := rows[1].Elements[1].Elements[1]
	if list.Type != "list" || len(list.Elements) != 2 || list.Elements[0].Type != "path" ||
		list.Elements[1].Type != "name" || list.Elements[1].Value != "服装.マント" {
		t.Fatal(list)
	}
	if cells := rows[2].Elements; cells[0].Type != "relation" || cells[1].Type != "definition" ||
		cells[1].Elements[1].Type != "text" || cells[1].Elements[1].Value != "A -> B" {
		t.Fatal(cells)
	}
}

func TestJuxtapositionTextFallback(t *testing.T) {
	for _, src := range []string{"A ~>", "A ~> B ~> C", "A ~> B {", "A -> B ~> C", "X =", "X = []", "X = [Y] の説明", "F(X", "F(X) の説明", "F(X) + Y"} {
		f, err := Parse("[[T]]\nA ~ B || " + src)
		if err != nil {
			t.Fatal(err)
		}
		cells := f.Tables().Statements[0].Elements
		if cells[0].Type != "relation" || cells[1].Type != "text" || cells[1].Value != src {
			t.Errorf("%q: %+v", src, cells)
		}
	}
}

func TestJuxtapositionInDefine(t *testing.T) {
	f, err := Parse(`open W.R as S
[[T]]
define F(X -> Y, Z = [alias], W) {
    X -> Y
    "左 || 右" || X -> S::G(Y, Z, W, alias) --lesson ## note
    X ~> S::G(Y, Z, W, alias) || 対応
    適用 || S::G(Y, Z, W, alias)
    X = [Y] || X = Y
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
	mapping := tables.Statements[2].Elements[0]
	if mapping.Type != "mapping" || mapping.Elements[0].Type != "parameter" ||
		mapping.Elements[1].SchemaID != call.SchemaID || mapping.Elements[1].Elements[0].Type != "parameter" {
		t.Fatal(mapping)
	}
	direct := tables.Statements[3].Elements[1]
	if direct.Type != "application" || direct.SchemaID != call.SchemaID ||
		direct.Elements[0].Type != "parameter" || direct.Elements[3].Type != "name" {
		t.Fatal(direct)
	}
	defs := tables.Statements[4].Elements
	if defs[0].Elements[0].Type != "parameter" || defs[0].Elements[1].Elements[0].Type != "name" ||
		defs[1].Elements[1].Type != "parameter" || defs[1].Elements[1].Value != "Y" {
		t.Fatal(defs)
	}
}

func TestJuxtapositionTags(t *testing.T) {
	f, err := Parse(`[[T]]
A || B #例1 #例2 ## 補足 || 本文
A || B -> C #例
A || B -> C --朝 #例
A || B -> C
#例
"A #例1" || "B #例2"
鳥 := "#翼" || 鳥 := 翼 #分類
A || <映像> #資料
A || #片側
A -> B #通常 ## || は注釈の一部`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	rows := f.Tables().Statements
	if len(rows) != 9 || es[0].Pair[1].Raw != "B" || rows[0].Elements[1].Value != "B" ||
		!slices.Equal(rows[0].Tags, []string{"例1", "例2"}) || rows[0].Note != "補足 || 本文" {
		t.Fatal(rows)
	}
	for i, scope := range []string{"", "朝", ""} {
		row := rows[i+1]
		if row.ScopeOfApplication != scope || !slices.Equal(row.Tags, []string{"例"}) ||
			row.Elements[1].Type != "relation" || len(row.Elements[1].Tags) != 0 {
			t.Fatal(row)
		}
	}
	if len(rows[4].Tags) != 0 || rows[4].Elements[0].Value != "A #例1" || rows[4].Elements[1].Value != "B #例2" ||
		rows[5].Elements[0].Type != "relation" || rows[5].Elements[1].Type != "relation" || !slices.Equal(rows[5].Tags, []string{"分類"}) ||
		rows[6].Elements[1].Type != "resource" || !slices.Equal(rows[6].Tags, []string{"資料"}) ||
		rows[7].Elements[1].Value != "" || !slices.Equal(rows[7].Tags, []string{"片側"}) ||
		es[8].Kind != "relation" || rows[8].Note != "|| は注釈の一部" {
		t.Fatal(rows[4:])
	}
}

func TestJuxtapositionEnumerationErrorPosition(t *testing.T) {
	_, err := Parse("[[T]]\r\n[例]\r\n    説明 ||   A -> [B, C], D")
	if err == nil || !strings.HasPrefix(err.Error(), "3:24:") {
		t.Fatalf("expected error at the comma after the list, got %v", err)
	}
	f, err := Parse("[[T]]\nA -> || 説明")
	if err != nil {
		t.Fatal(err)
	}
	if c := f.Worlds[0].Realms[0].Themes[0].Entries[0].Pair[0]; c.Relation != nil || c.Text != "A ->" {
		t.Fatal(c)
	}
}

func TestInvalidJuxtaposition(t *testing.T) {
	for _, line := range []string{
		" || ", "A || B || C", "A|||B", "A ->\nB || C", "A || B\n -> C",
		"例 || A -> B ~> C -> [D, E], F",
		"A #例 || B", "A #例1 || B #例2", "A -> B #例||C", "A || B #例 --朝", "A || B #", "|| #例",
	} {
		if _, err := Parse("[[T]]\n    " + line); err == nil {
			t.Errorf("accepted %q", line)
		}
	}
}
