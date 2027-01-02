package mitema

import (
	"reflect"
	"slices"
	"testing"
)

func commentText(t *testing.T, a Annotation) string {
	t.Helper()
	if a.Text == nil {
		t.Fatalf("expected ## at %+v", a.Position)
	}
	return *a.Text
}

func TestMetadataEmptyStrings(t *testing.T) {
	f, err := Parse(`[[T]]
@important #tag
@review #tag ##
@source(book) #tag ## note
    A -> B`)
	if err != nil {
		t.Fatal(err)
	}
	meta := f.Tables().Statements[0].Metadata
	if len(meta) != 3 {
		t.Fatal(meta)
	}
	empty, note := "", "note"
	for i, want := range []struct {
		value string
		text  *string
	}{
		{"", nil},
		{"", &empty},
		{"book", &note},
	} {
		m := meta[i]
		if m.Value != want.value || len(m.Annotations) != 1 || !reflect.DeepEqual(m.Annotations[0].Text, want.text) {
			t.Fatalf("metadata %d: %+v", i, m)
		}
	}
}

func TestAnnotationCommentMarker(t *testing.T) {
	empty, last := "", "last"
	got := annotationsOf([]Annotation{
		{Tags: []string{"tag"}},
		{Text: &empty},
		{Text: &last},
	})
	if !slices.Equal(got.Tags, []string{"tag"}) || got.Note != "\nlast" {
		t.Fatal(got)
	}
}

func TestSynonymItemAnnotations(t *testing.T) {
	f, err := Parse(`[[衣服]]
    外套 = [
  服装.マント, #分類
  #西洋 ## 一つ目
  ## 補足
  ケープ,
  服装.マント #別 ## 再掲
] #全体 ## 別名`)
	if err != nil {
		t.Fatal(err)
	}
	a := f.Worlds[0].Realms[0].Themes[0].Entries[0].SynonymAnnotations
	if len(a) != 3 || len(a[0]) != 3 || a[0][1].Position != (Position{4, 3}) ||
		len(a[1]) != 0 || len(a[2]) != 1 || commentText(t, a[2][0]) != "再掲" {
		t.Fatalf("item annotations: %+v", a)
	}
	row := f.Tables().Statements[0]
	items := row.Elements[1].Elements
	if len(items) != 3 || !slices.Equal(items[0].Path.Parts, []string{"服装", "マント"}) ||
		!slices.Equal(items[0].Tags, []string{"分類", "西洋"}) ||
		items[0].Note != "一つ目\n補足" ||
		len(items[1].Tags)+len(items[1].Note) != 0 ||
		!slices.Equal(items[2].Tags, []string{"別"}) || items[2].Note != "再掲" ||
		!slices.Equal(row.Tags, []string{"全体"}) || row.Note != "別名" {
		t.Fatalf("synonym row: %+v", row)
	}
}

func TestSynonymArgumentAnnotations(t *testing.T) {
	f, err := Parse(`[[衣服]]
define F(X = [マント #仮
]) {
}
    F((外套 = [マント #実 ## 呼び出し
]))`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	if _, err := es[0].Bind(es[1].Left.Items[0].Atoms[0]); err != nil {
		t.Fatal(err)
	}
	tables := f.Tables()
	formal := tables.Declarations[len(tables.Declarations)-1].Elements[0].Elements[1].Elements[0]
	actual := tables.Statements[0].Elements[0].Elements[1].Elements[0]
	if !slices.Equal(formal.Tags, []string{"仮"}) || !slices.Equal(actual.Tags, []string{"実"}) ||
		actual.Note != "呼び出し" {
		t.Fatalf("formal: %+v, actual: %+v", formal, actual)
	}
}

func TestPredicationNamesAndTags(t *testing.T) {
	f, err := Parse(`[[X]]
    鳥 := 翼 #分類
    鳥:="#翼"?
    鳥 : 翼 #翼`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	for i, want := range []string{"翼", "#翼"} {
		item := es[i].Relation.Terms[1].Items[0]
		if !slices.Equal(item.Atoms[0].Name.Parts, []string{want}) || (item.Uncertainty == Uncertain) != (i == 1) {
			t.Fatalf("attribute: %+v", item)
		}
	}
	if len(f.Annotations) != 2 || !slices.Equal(es[0].Annotations[0].Tags, []string{"分類"}) ||
		!slices.Equal(es[2].Annotations[0].Tags, []string{"翼"}) {
		t.Fatalf("annotations: %+v", f.Annotations)
	}
	for _, s := range []string{"鳥 := #翼", "鳥:=#翼?", "鳥 := #翼 #分類", "鳥 :=\n #翼", "鳥 := # 翼", "鳥 := ##翼", "鳥 : #翼"} {
		if _, err := Parse("[[X]]\n    " + s); err == nil {
			t.Errorf("accepted missing right term: %s", s)
		}
	}
}

func TestAnnotationTags(t *testing.T) {
	src := "===\n## #header\n[[X]]\n    A -> [\nB, #項目 ## C#言語\nC\n]\n#航海\t#第三章 #航海 ## 文中は #第三章 を参照\n## メモ\n    説明 = \"#文字列\"\n\n#第三章を参照"
	f, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	e := f.Worlds[0].Realms[0].Themes[0].Entries[0]
	if len(f.Annotations) != 5 || len(e.Annotations) != 2 {
		t.Fatalf("unexpected annotations: %+v", f.Annotations)
	}
	n := e.Annotations[0]
	if commentText(t, n) != "文中は #第三章 を参照" || n.Position != (Position{8, 1}) || !slices.Equal(n.Tags, []string{"航海", "第三章", "航海"}) {
		t.Fatalf("trailing annotation: %+v", n)
	}
	items := e.Relation.Terms[1].Items
	if len(items[0].Annotations) != 1 || !slices.Equal(items[0].Annotations[0].Tags, []string{"項目"}) || len(items[1].Annotations) != 0 {
		t.Fatalf("list item annotations: %+v", items)
	}
	if n := e.Annotations[1]; commentText(t, n) != "メモ" || len(n.Tags) != 0 {
		t.Fatalf("double hash: %+v", n)
	}
	if !slices.Equal(f.Annotations[4].Tags, []string{"第三章を参照"}) {
		t.Fatalf("unattached annotation: %+v", f.Annotations[4])
	}
}

func TestTagsAndComments(t *testing.T) {
	f, err := Parse(`[[北風と太陽]]
@id("12345")
    北風 => 強制 #test ## マネしちゃだめ
define 贈与(贈る者, 受け取る者, 贈り物) {
  #test #贈与
    贈る者 -[贈る]-> 贈り物 ## #本文 ## そのまま
}
    鳥 := 翼 #分類
    光 <> 闇 ## #タグではない`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	check := func(i int, text *string, tags ...string) {
		t.Helper()
		notes := entries[i].Annotations
		if len(notes) != 1 || !reflect.DeepEqual(notes[0].Text, text) || !slices.Equal(notes[0].Tags, tags) {
			t.Errorf("entry %d: %+v", i, notes)
		}
	}
	first, last := "マネしちゃだめ", "#タグではない"
	check(0, &first, "test")
	check(1, nil, "test", "贈与")
	if got := commentText(t, entries[1].Children[0].Annotations[0]); got != "#本文 ## そのまま" {
		t.Fatal(got)
	}
	check(2, nil, "分類")
	check(3, &last)
	for _, suffix := range []string{"#", "# 本文", "#test 本文", "#test#別", "#test #"} {
		if _, err := Parse("[[X]]\n    A -> B " + suffix); err == nil {
			t.Errorf("accepted %q", suffix)
		}
	}
}

func TestTrailingAnnotations(t *testing.T) {
	f, err := Parse(`[[T]]
#theme
[S]
#section
## doc
@src(x)
    A -> B #one
    #two #one ##
## text
    ##
## last

#detached
    C -> [
 D,
 #item
 ## note
 E
 ## end
]
#list
## whole`)
	if err != nil {
		t.Fatal(err)
	}
	th := f.Worlds[0].Realms[0].Themes[0]
	sec := th.Sections[0]
	if th.Annotations[0].Tags[0] != "theme" || sec.Annotations[0].Tags[0] != "section" || len(sec.Annotations) != 2 {
		t.Fatal("heading annotations")
	}
	rows := f.Tables().Statements
	if !slices.Equal(rows[0].Tags, []string{"one", "two", "one"}) || rows[0].Note != "\ntext\n\nlast" || len(rows[0].Metadata) != 1 {
		t.Fatal(rows[0])
	}
	items := rows[1].Elements[1].Elements
	if !slices.Equal(rows[1].Tags, []string{"list"}) || rows[1].Note != "whole" || items[0].Tags[0] != "item" || items[0].Note != "note" || items[1].Note != "end" {
		t.Fatal(rows[1])
	}
	if len(f.Annotations) != 14 {
		t.Fatal(f.Annotations)
	}
}

func TestRejectTagAfterComment(t *testing.T) {
	for _, body := range []string{
		"    A -> B ## note\n#late", "    A -> B\n##\n#late",
		"    A -> B #tag ##\n#late", "[S] ## note\n#late",
		"    A = [B,\n## note\n#late\nC]", "    A -> [B ## note\n, #late\nC]",
		"    A ~> B {\n    C ~> D\n} ## note\n#late",
	} {
		if _, err := Parse("[[T]]\n" + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}
