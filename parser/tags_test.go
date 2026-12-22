package mitema

import (
	"slices"
	"testing"
)

func TestSynonymItemAnnotations(t *testing.T) {
	f, err := Parse(`[[衣服]]
外套 = [
  #分類 ## 前置
  服装.マント, #西洋 ## 一つ目
  ケープ,
  服装.マント #別 ## 再掲
] #全体 ## 別名`)
	if err != nil {
		t.Fatal(err)
	}
	a := f.Spaces[0].Realms[0].Themes[0].Entries[0].SynonymAnnotations
	if len(a) != 3 || len(a[0]) != 2 || a[0][0].Position != (Position{3, 3}) ||
		len(a[1]) != 0 || len(a[2]) != 1 || a[2][0].Text != "再掲" {
		t.Fatalf("item annotations: %+v", a)
	}
	row := f.Tables().Statements[0]
	items := row.Elements[1].Elements
	if len(items) != 3 || !slices.Equal(items[0].Path, []string{"服装", "マント"}) ||
		!slices.Equal(items[0].Tags, []string{"分類", "西洋"}) ||
		!slices.Equal(items[0].Comment, []string{"前置", "一つ目"}) ||
		len(items[1].Tags)+len(items[1].Comment) != 0 ||
		!slices.Equal(items[2].Tags, []string{"別"}) || !slices.Equal(items[2].Comment, []string{"再掲"}) ||
		!slices.Equal(row.Tags, []string{"全体"}) || !slices.Equal(row.Comment, []string{"別名"}) {
		t.Fatalf("synonym row: %+v", row)
	}
}

func TestSynonymArgumentAnnotations(t *testing.T) {
	f, err := Parse(`[[衣服]]
define F(X = [マント #仮
]) {
}
F(外套 = [マント #実 ## 呼び出し
])`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Spaces[0].Realms[0].Themes[0].Entries
	if _, err := es[0].Bind(es[1].Left.Items[0].Atoms[0]); err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	formal := tables.Schemas[len(tables.Schemas)-1].Elements[0].Elements[1].Elements[0]
	actual := tables.Statements[0].Elements[0].Elements[1].Elements[0]
	if !slices.Equal(formal.Tags, []string{"仮"}) || !slices.Equal(actual.Tags, []string{"実"}) ||
		!slices.Equal(actual.Comment, []string{"呼び出し"}) {
		t.Fatalf("formal: %+v, actual: %+v", formal, actual)
	}
}

func TestPredicationTag(t *testing.T) {
	f, err := Parse("[[X]]\n鳥 := #翼 #分類\n鳥:=#翼?\n鳥 : 翼 #翼")
	if err != nil {
		t.Fatal(err)
	}
	es := f.Spaces[0].Realms[0].Themes[0].Entries
	for i, e := range es[:2] {
		item := e.Relation.Terms[1].Items[0]
		if !slices.Equal(item.Atoms[0].Name.Parts, []string{"#翼"}) || item.Uncertain != (i == 1) {
			t.Fatalf("tag term: %+v", item)
		}
	}
	if len(f.Annotations) != 2 || !slices.Equal(es[0].Annotations[0].Tags, []string{"分類"}) ||
		!slices.Equal(es[2].Annotations[0].Tags, []string{"翼"}) {
		t.Fatalf("annotations: %+v", f.Annotations)
	}
	for _, s := range []string{"鳥 := # 翼", "鳥 := ##翼", "鳥 : #翼"} {
		if _, err := Parse("[[X]]\n" + s); err == nil {
			t.Errorf("accepted missing right term: %s", s)
		}
	}
}

func TestAnnotationTags(t *testing.T) {
	src := "===\n\"\"\"\n#header\n\"\"\"\n[[X]]\n#航海\t#第三章 #航海 ## 文中は #第三章 を参照\nA -> [\nB, #項目 ## C#言語\nC\n] ## メモ\n説明 = \"#文字列\"\n#第三章を参照"
	f, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	e := f.Spaces[0].Realms[0].Themes[0].Entries[0]
	if len(f.Annotations) != 4 || len(e.Annotations) != 2 {
		t.Fatalf("unexpected annotations: %+v", f.Annotations)
	}
	n := e.Annotations[0]
	if n.Text != "文中は #第三章 を参照" || n.Position != (Position{6, 1}) || !slices.Equal(n.Tags, []string{"航海", "第三章", "航海"}) {
		t.Fatalf("leading annotation: %+v", n)
	}
	items := e.Relation.Terms[1].Items
	if len(items[0].Annotations) != 1 || !slices.Equal(items[0].Annotations[0].Tags, []string{"項目"}) || len(items[1].Annotations) != 0 {
		t.Fatalf("list item annotations: %+v", items)
	}
	if n := e.Annotations[1]; n.Text != "メモ" || len(n.Tags) != 0 {
		t.Fatalf("double hash: %+v", n)
	}
	if !slices.Equal(f.Annotations[3].Tags, []string{"第三章を参照"}) {
		t.Fatalf("unattached annotation: %+v", f.Annotations[3])
	}
}

func TestTagsAndComments(t *testing.T) {
	f, err := Parse(`[[北風と太陽]]
@id("12345")
北風 => 強制 #test ## マネしちゃだめ
define 贈与(贈る者, 受け取る者, 贈り物) {
  贈る者 -[贈る]-> 贈り物
} #test #贈与 ## #本文 ## そのまま
鳥 := #翼 #分類
光 <> 闇 ## #タグではない`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Spaces[0].Realms[0].Themes[0].Entries
	check := func(i int, text string, tags ...string) {
		t.Helper()
		notes := entries[i].Annotations
		if len(notes) != 1 || notes[0].Text != text || !slices.Equal(notes[0].Tags, tags) {
			t.Errorf("entry %d: %+v", i, notes)
		}
	}
	check(0, "マネしちゃだめ", "test")
	check(1, "#本文 ## そのまま", "test", "贈与")
	check(2, "", "分類")
	check(3, "#タグではない")
	for _, suffix := range []string{"#", "# 本文", "#test 本文", "#test#別", "#test #"} {
		if _, err := Parse("[[X]]\nA -> B " + suffix); err == nil {
			t.Errorf("accepted %q", suffix)
		}
	}
}
