package mitema

import (
	"slices"
	"strings"
	"testing"
)

func TestLineEndings(t *testing.T) {
	for _, s := range []string{"[[X]]\r\n天秤\r->B", "[[X]]\nA -> B\r", "===\n原文\r\n===\r", "[[X]]\nA = \"a\rb\"", "[[X]]\n# 注\r釈"} {
		_, err := Parse(s)
		if err == nil || !strings.Contains(err.Error(), "単独の CR") {
			t.Errorf("Parse(%q): %v", s, err)
		}
	}
	if _, err := Parse("[[X]]\r\n天秤\r->B"); err == nil || !strings.HasPrefix(err.Error(), "2:3:") {
		t.Errorf("unexpected CR position: %v", err)
	}
	for _, nl := range []string{"\n", "\r\n"} {
		src := strings.Join([]string{"===", docDelimiter, "原文", docDelimiter, "[[X]]", "A = \"a", "b\"", "A -> B # 注"}, nl)
		f, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		d := f.Documents[0]
		entries := d.Tops[0].Entries
		if *d.Header != "原文"+nl || entries[0].Description != "\"a"+nl+"b\"" || entries[1].Position.Line != 8 {
			t.Errorf("unexpected newline handling for %q", nl)
		}
	}
}

func TestDocumentTitles(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		src := strings.Join([]string{
			"=== The Social Construction of Reality", `"""説明"""`, "[[現実の社会的構成]]",
			"  ===\t第二部  #2  ", "[[社会]]", "A=== B", "===  ", "=== 結論",
		}, nl)
		f, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		d := f.Documents
		if len(d) != 4 || d[0].Title != "The Social Construction of Reality" ||
			d[0].Header == nil || *d[0].Header != "説明" || d[0].Tops[0].Name != "現実の社会的構成" ||
			d[1].Title != "第二部  #2" || d[1].Tops[0].Entries[0].Description != "== B" ||
			d[2].Title != "" || d[3].Title != "結論" || len(f.Annotations) != 0 {
			t.Fatalf("unexpected titled documents: %+v", d)
		}
	}
	for _, src := range []string{"===Title", "=== Title\nA -> B", "[[A]]\nview V {\n=== Title\n}"} {
		if _, err := Parse(src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestDocumentMarkers(t *testing.T) {
	f, err := Parse("===\n[[A]]\n[S]\nA -> B\n===\n\"\"\"\n===\n# 本文\n\"\"\"\n[[B]]\nB -> C\n===\n\"\"\"\n\"\"\"\n===")
	if err != nil {
		t.Fatal(err)
	}
	docs := f.Documents
	if len(docs) != 4 || docs[0].Header != nil || docs[1].Header == nil || *docs[1].Header != "===\n# 本文\n" || docs[2].Header == nil || *docs[2].Header != "" || docs[3].Header != nil {
		t.Fatalf("unexpected documents: %+v", docs)
	}
	if len(docs[1].Tops) != 1 || docs[1].Tops[0].Name != "B" || len(docs[1].Tops[0].Entries) != 1 {
		t.Fatal("incorrect document scope")
	}
	for _, src := range []string{"---\n[[X]]", "[[A]]\n===\nB -> C", "===\n\"\"\"\n未完", "===\n旧形式の説明\n===\n[[X]]"} {
		if _, err := Parse(src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestDocCommentOwnership(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		src := strings.Join([]string{
			"===", `"""文書の説明"""`, `  """ 追記 #原文 """`,
			"[[判定]] # 見出し", `"""トップレベルの説明"""`,
			"[Aセクション]", `"""Aセクションの説明"""`, "",
			"define B定義(C) {", docDelimiter, "  B定義の説明  ", "", docDelimiter,
			"C==>合格", `"""定義の追記"""`, "}",
			"[Dセクション]", `"""Dセクションの説明"""`,
		}, nl)
		f, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		doc := f.Documents[0]
		top := doc.Tops[0]
		first, second := top.Sections[0], top.Sections[1]
		decl := first.Entries[0]
		check := func(comments []DocComment, index int, want string, position Position) {
			t.Helper()
			if len(comments) <= index || comments[index].Text != want || comments[index].Position != position {
				t.Fatalf("comment %d: got %+v, want %q at %+v", index, comments, want, position)
			}
		}
		check(doc.DocComments, 0, "文書の説明", Position{2, 1})
		check(doc.DocComments, 1, " 追記 #原文 ", Position{3, 3})
		check(top.DocComments, 0, "トップレベルの説明", Position{5, 1})
		check(first.DocComments, 0, "Aセクションの説明", Position{7, 1})
		check(second.DocComments, 0, "Dセクションの説明", Position{18, 1})
		check(decl.DocComments, 0, "  B定義の説明  "+nl+nl, Position{10, 1})
		check(decl.DocComments, 1, "定義の追記", Position{15, 1})
		if len(doc.DocComments) != 2 || len(top.DocComments) != 1 || len(first.DocComments) != 1 ||
			len(second.DocComments) != 1 || len(decl.DocComments) != 2 ||
			doc.Header == nil || *doc.Header != "文書の説明" {
			t.Fatalf("unexpected Doc comment ownership: %+v", doc)
		}
		if len(f.Annotations) != 1 || len(top.Annotations) != 1 ||
			len(decl.Children) != 1 || decl.Children[0].Position != (Position{14, 1}) {
			t.Fatalf("unexpected annotation or relation: %+v, %+v", f.Annotations, decl.Children)
		}
	}
}

func TestInvalidDocCommentPlacement(t *testing.T) {
	for _, source := range []string{
		"===\n\n" + `"""本文"""`,
		"[[X]]\n# 別の行\n" + `"""本文"""`,
		"[[X]]\n[S]\nA -> B\n" + `"""本文"""`,
		"[[X]]\nview V {\n" + `"""本文"""` + "\n}",
		"[[X]]\nA ~> B {\n" + `"""本文"""` + "\n}",
	} {
		if _, err := Parse(source); err == nil || !strings.Contains(err.Error(), "この位置に Doc コメントは置けません") {
			t.Errorf("Parse(%q) = %v", source, err)
		}
	}
}

func TestDoubleQuotedNames(t *testing.T) {
	f, err := Parse(`[["船 団"]]
船長 : "当直の ""船長"" #1"
A ==> A'
人形 -> [
  """影"""
]
"""影""" -> 実物`)
	if err != nil {
		t.Fatal(err)
	}
	top := f.Documents[0].Tops[0]
	if top.Name != "船 団" || top.Entries[0].Relation.Terms[1].Items[0].Atoms[0].Name.Parts[0] != `当直の "船長" #1` ||
		top.Entries[1].Relation.Terms[1].Items[0].Atoms[0].Name.Parts[0] != "A'" ||
		top.Entries[2].Relation.Terms[1].Items[0].Atoms[0].Name.Parts[0] != `"影"` ||
		plainName(top.Entries[3].Left) != `"影"` {
		t.Fatalf("unexpected names: %+v", top)
	}
	for _, body := range []string{`船 : '船長'`, `船 = '説明'`, `船 : ""`, "船 : \"二\n行\""} {
		if _, err := Parse("[[X]]\n" + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestUnknownItem(t *testing.T) {
	file, err := Parse("[[手紙]]\n?? -[差出人]-> [??, 太郎?, \"??\", ??] # ??\n説明 = ??")
	if err != nil {
		t.Fatal(err)
	}
	entries := file.Documents[0].Tops[0].Entries
	r := entries[0].Relation
	items := r.Terms[1].Items
	if !r.Terms[0].Items[0].Unknown || len(items) != 4 || !items[0].Unknown || items[0].Uncertain ||
		items[1].Unknown || !items[1].Uncertain || items[2].Unknown || items[2].Atoms[0].Name.Parts[0] != "??" ||
		!items[3].Unknown || entries[1].Description != "??" || entries[0].Annotations[0].Text != " ??" {
		t.Fatalf("unexpected unknown or uncertain term: %+v", entries)
	}
	for _, body := range []string{"A -> 太郎??", "A -> ???", "A -> ?? + B", "A -> B + ??", "先生(??)", "A -[??]-> B", "[??]"} {
		if _, err := Parse("[[X]]\n" + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestAnnotationOwnership(t *testing.T) {
	body := "[[X]]\nview V {\nA ~> B {\n# source\n@src(x)\nC -> D\n} # map\n} # view\nE -> [\n# detached\n\n# first\nF, # comma\nG # last\n] # list\n# eof"
	f, err := Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Documents[0].Tops[0].Entries
	view, list := entries[0], entries[1]
	mapping := view.Children[0]
	items := list.Relation.Terms[1].Items
	check := func(notes []Annotation, want ...string) {
		t.Helper()
		if len(notes) != len(want) {
			t.Fatalf("annotations %v, want %v", notes, want)
		}
		for i, note := range notes {
			if note.Text != want[i] {
				t.Errorf("annotation %q, want %q", note.Text, want[i])
			}
		}
	}
	check(view.Annotations, " view")
	check(mapping.Annotations, " map")
	check(mapping.Children[0].Metadata[0].Annotations, " source")
	check(list.Annotations, " list")
	check(items[0].Annotations, " first", " comma")
	check(items[1].Annotations, " last")
	check(f.Annotations, " source", " map", " view", " detached", " first", " comma", " last", " list", " eof")
}

func TestAmbiguousAnnotations(t *testing.T) {
	for _, body := range []string{
		"A -> [ # open\nB]", "view V { # open\n}", "A ~> B { # open\n}",
		"A -> [\n# before close\n]", "A -> [B\n# before close\n]",
		"A -> [B\n# before comma\n, C]", "view V {\n# before close\n}", "A ~> B {\n# before close\n}",
		"@src(x)\n\nA -> B", "@src(x)\n# gap\nA -> B", "@src(x)\n\nview V {\n}",
	} {
		if _, err := Parse("[[X]]\n" + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestViewMetadata(t *testing.T) {
	for _, body := range []string{"", "A -> B\n"} {
		f, err := Parse("[[X]]\n@id(\"view_id\")\nview V {\n" + body + "}\nC -> D")
		if err != nil {
			t.Fatal(err)
		}
		entries := f.Documents[0].Tops[0].Entries
		view := entries[0]
		if view.Kind != "view" || len(view.Metadata) != 1 || view.Metadata[0].Name != "id" || view.Metadata[0].Value != "view_id" {
			t.Fatalf("unexpected view metadata: %+v", view.Metadata)
		}
		if len(entries[1].Metadata) != 0 || (body != "" && len(view.Children[0].Metadata) != 0) {
			t.Fatal("view metadata attached to another entry")
		}
	}
}

func TestExample(t *testing.T) {
	f, err := Parse("===\n\"\"\"\n航海日誌\n\"\"\"\n[[船]]\n[乗組員]\n船長 -> 船\n[航路]\n港 -> 海")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Documents) != 1 || f.Documents[0].Header == nil || len(f.Documents[0].Tops) != 1 || len(f.Documents[0].Tops[0].Sections) != 2 {
		t.Fatalf("unexpected document: %+v", f.Documents)
	}
}

func TestSyntax(t *testing.T) {
	source := "===\n\"\"\"\nheader # text\n\"\"\"\n[[航海]]\n@source(log)\n[乗組員]\nview 船医 {\n A -[相談]-> B?\n}\n航海 ~> 統治 {\n 船 -> 国\n}\nA ==> B not =[儀式]=> C\n説明 = \"一行目\nC# と \"\"引用\"\"\" # 注\n"
	f, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	s := f.Documents[0].Tops[0].Sections[0]
	if len(s.Entries) != 4 || len(s.Entries[0].Children) != 1 || len(s.Entries[1].Children) != 1 {
		t.Fatalf("entries: %+v", s.Entries)
	}
	r := s.Entries[2].Relation
	if len(r.Operators) != 2 || !r.Operators[1].Negated || r.Operators[1].Label != "儀式" {
		t.Fatalf("relation: %+v", r)
	}
	if s.Entries[3].Description != "\"一行目\nC# と \"\"引用\"\"\"" {
		t.Fatalf("description: %q", s.Entries[3].Description)
	}
}

func TestValuelessMetadata(t *testing.T) {
	f, err := Parse("[[典型例]]\n@prototype\n鳥 :> スズメ\n@id(bird)\n@typical # flag\nBird :> House sparrow # example\n鳥 > ハト")
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Documents[0].Tops[0].Entries
	first, second, third := entries[0], entries[1], entries[2]
	if first.Kind != "relation" || first.Relation.Operators[0].Kind != ":>" || len(first.Metadata) != 1 ||
		first.Metadata[0].Name != "prototype" || first.Metadata[0].Value != "" {
		t.Fatalf("unexpected prototype: %+v", first)
	}
	if len(second.Metadata) != 2 || second.Metadata[1].Name != "typical" || second.Metadata[1].Value != "" ||
		second.Metadata[0].Value != "bird" || second.Metadata[1].Annotations[0].Text != " flag" ||
		second.Annotations[0].Text != " example" || len(third.Metadata) != 0 {
		t.Fatalf("unexpected entries: %+v", entries)
	}
	for _, src := range []string{
		"スズメ", "@prototype\nスズメ", "@id(bird)\nスズメ", "@prototype",
		"@prototype\n\n鳥 :> スズメ", "@prototype()\n鳥 :> スズメ", "@ prototype\n鳥 :> スズメ",
	} {
		if _, err := Parse("[[X]]\n" + src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestRejectPipeOperator(t *testing.T) {
	for _, src := range []string{
		"A |> F()", "A|>F()|>G()", "A|B|>F()", "X -> [A,B] |> F(C)",
		"F(A |> G())", "A? |> F()", "A? -> B", "X -> [A |> F(), B]",
	} {
		if _, err := Parse("[[X]]\n" + src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
	if _, err := Parse("[[X]]\nA|F(B)\nA>B\nG(F(A))\n\"A|>B\" = A |> B"); err != nil {
		t.Fatal(err)
	}
}

func TestAntonymyAndCoHyponymy(t *testing.T) {
	source := "[[天候]]\n凪|象徴(嵐)|濃霧\n比較(\"A|B\" | 霧)\n増加<>減少 not <> 横ばい?"
	file, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	entries := file.Documents[0].Tops[0].Entries
	relation := entries[0].Relation
	if relation == nil || len(relation.Operators) != 2 ||
		relation.Operators[0] != (Operator{Kind: "|"}) ||
		relation.Operators[1] != (Operator{Kind: "|"}) {
		t.Fatalf("unexpected co-hyponym chain: %+v", relation)
	}
	call := relation.Terms[1].Items[0].Atoms[0]
	if call.Name.Parts[0] != "象徴" || len(call.Arguments) != 1 || call.Arguments[0].Name != "嵐" ||
		plainName(relation.Terms[2]) != "濃霧" {
		t.Fatalf("unexpected co-hyponym terms: %+v", relation.Terms)
	}
	argument := entries[1].Left.Items[0].Atoms[0].Arguments[0].Relation
	if argument == nil || argument.Operators[0].Kind != "|" || plainName(argument.Terms[0]) != "A|B" {
		t.Fatalf("unexpected relation argument: %+v", argument)
	}
	if _, err := Parse("[[天候]]\n凪 || 嵐"); err == nil {
		t.Error("accepted a doubled co-hyponym operator")
	}
	antonyms := entries[2].Relation
	if antonyms == nil || len(antonyms.Operators) != 2 ||
		antonyms.Operators[0] != (Operator{Kind: "<>"}) ||
		antonyms.Operators[1] != (Operator{Kind: "<>", Negated: true}) ||
		!antonyms.Terms[2].Items[0].Uncertain {
		t.Fatalf("unexpected antonym chain: %+v", antonyms)
	}
}

func TestAttributeAttachment(t *testing.T) {
	source := "[[X]]\nview 物理 {\n木箱:=衝突形状(直方体)\n木箱 := 剛体(質量1kg)\n}\n木箱:板\n木箱=板で作った容器"
	file, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	entries := file.Documents[0].Tops[0].Entries
	if len(entries) != 3 || entries[0].Kind != "view" || len(entries[0].Children) != 2 {
		t.Fatalf("unexpected entries: %+v", entries)
	}
	for i, name := range []string{"衝突形状", "剛体"} {
		relation := entries[0].Children[i].Relation
		if relation == nil || len(relation.Operators) != 1 || relation.Operators[0].Kind != ":=" ||
			plainName(relation.Terms[0]) != "木箱" || relation.Terms[1].Items[0].Atoms[0].Name.Parts[0] != name {
			t.Fatalf("unexpected attribute relation: %+v", relation)
		}
	}
	if entries[1].Relation == nil || entries[1].Relation.Operators[0].Kind != ":" ||
		entries[2].Kind != "definition" || entries[2].Description != "板で作った容器" {
		t.Fatalf("unexpected composition or definition: %+v", entries[1:])
	}
}

func TestSynonymPath(t *testing.T) {
	for _, tc := range []struct {
		rhs   string
		parts []string
	}{
		{`[服装.マント]`, []string{"服装", "マント"}},
		{`["服装.マント"]`, []string{"服装.マント"}},
		{`[Outer wear . "A.B"."C#""D"] # note`, []string{"Outer wear", "A.B", `C#"D`}},
		{`"服装"."マント"`, nil},
		{`服装.マント`, nil},
		{`"服装".マント`, nil},
		{`服装."マント"`, nil},
		{`"服装"."マント" のようなもの`, nil},
		{`"服装"."マント".別名`, nil},
	} {
		f, err := Parse("[[例]]\n外套 = " + tc.rhs)
		if err != nil {
			t.Fatalf("%q: %v", tc.rhs, err)
		}
		e := f.Documents[0].Tops[0].Entries[0]
		if e.Synonym != (tc.parts != nil) || !slices.Equal(e.SynonymPath.Parts, tc.parts) ||
			(!e.Synonym && e.Description != tc.rhs) {
			t.Errorf("%q: %+v", tc.rhs, e)
		}
	}
	for _, rhs := range []string{"[]", "[A,]", "[A", "[A] text", "[A+B]", "[F()]", "[??]", "[A?]", "[*A*]", "[(A -> B)]", "[[A]]", `["服装".""]`, `["服装"."未完]`, "[\"a\nb\".\"c\"]"} {
		if _, err := Parse("[[例]]\n外套 = " + rhs); err == nil {
			t.Errorf("accepted %s", rhs)
		}
	}
}

func TestSynonymPathBinding(t *testing.T) {
	f, err := Parse(`[[例]]
define F(X = [服装.マント, 上着]) {
}
F(外套=["服装".マント, 上着])
F(外套 = ["服装.マント", 上着])
F(外套 = [服装.マント, 別名])
F(外套 = [上着, 服装.マント])`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Documents[0].Tops[0].Entries
	if _, err := es[0].Bind(es[1].Left.Items[0].Atoms[0]); err != nil {
		t.Fatal(err)
	}
	for _, call := range es[2:] {
		if _, err := es[0].Bind(call.Left.Items[0].Atoms[0]); err == nil {
			t.Error("mismatched synonym list")
		}
	}
}

func TestWholeSynonym(t *testing.T) {
	for _, tc := range []struct {
		rhs, text string
		synonym   bool
	}{
		{`"マント"`, `"マント"`, false},
		{`"A"."B#C" # 注`, `"A"."B#C"`, false},
		{`""`, `""`, false},
		{"[マント] \t# 別名", "マント", true},
		{`"マント" のようなもの`, `"マント" のようなもの`, false},
		{`"マント"のようなもの # 注`, `"マント"のようなもの`, false},
		{`"マント" または "ケープ"`, `"マント" または "ケープ"`, false},
		{`いわゆる "マント"`, `いわゆる "マント"`, false},
		{`"A#""B" の例 # 注`, `"A#""B" の例`, false},
		{`["A#""B"] # 注`, `A#"B`, true},
		{"\"マント\" \\\n  のようなもの", `"マント" のようなもの`, false},
	} {
		f, err := Parse("[[衣服]]\n外套 = " + tc.rhs)
		if err != nil {
			t.Fatalf("%q: %v", tc.rhs, err)
		}
		e := f.Documents[0].Tops[0].Entries[0]
		if e.Synonym != tc.synonym || e.Description != tc.text {
			t.Errorf("%q: synonym=%v text=%q", tc.rhs, e.Synonym, e.Description)
		}
	}
	for _, s := range []string{`F(X = "名")`, `X = "未完`, `F(X = "名" の例)`, `F(X = "")`} {
		if _, err := Parse("[[例]]\n" + s); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}

func TestSynonymAndDescription(t *testing.T) {
	f, err := Parse("[[衣服]]\n外套=[マント] # 別名\n外套 = マント\n外套 = [ケープ]")
	if err != nil {
		t.Fatal(err)
	}
	es := f.Documents[0].Tops[0].Entries
	if !es[0].Synonym || es[1].Synonym || !es[2].Synonym ||
		es[0].Description != "マント" || es[1].Description != "マント" || es[2].Description != "ケープ" {
		t.Fatalf("definitions: %+v", es)
	}
}

func TestSynonymListAndTransformation(t *testing.T) {
	f, err := Parse(`[[例]]
外套=[マント,
 北風と太陽.競争.外套, "服装.マント"] # 別名
氷=[融解]=>水
氷=[]=>水
F(氷=[融解]=>水, 外套=[マント])
`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Documents[0].Tops[0].Entries
	paths := es[0].SynonymPaths
	if !es[0].Synonym || len(paths) != 3 || !slices.Equal(paths[0].Parts, []string{"マント"}) ||
		!slices.Equal(paths[1].Parts, []string{"北風と太陽", "競争", "外套"}) ||
		!slices.Equal(paths[2].Parts, []string{"服装.マント"}) || len(es[0].Annotations) != 1 {
		t.Fatalf("synonyms: %+v", es[0])
	}
	args := es[3].Left.Items[0].Atoms[0].Arguments
	if es[1].Relation.Operators[0].Label != "融解" || es[2].Relation.Operators[0].Kind != "==>" || args[0].Relation == nil || args[1].Definition == nil {
		t.Fatal("unexpected transformation or synonym")
	}
}

func TestUncertainValues(t *testing.T) {
	f, err := Parse(`[[例]]
人物 := 所有者(鍵)?
影 not -> [火 + 人形?, **時計 - 針**?, 壁]
F(雨()?, 火 + 人形?, 所有者(鍵?))`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Documents[0].Tops[0].Entries
	call := es[0].Relation.Terms[1].Items[0]
	items := es[1].Relation.Terms[1].Items
	if !call.Uncertain || call.Atoms[0].Arguments[0].Uncertain ||
		!items[0].Uncertain || len(items[0].Atoms) != 2 || !items[1].Uncertain ||
		!items[1].Atoms[1].Absent || items[2].Uncertain {
		t.Fatalf("uncertain items: %+v %+v", call, items)
	}
	args := es[2].Left.Items[0].Atoms[0].Arguments
	if !args[0].Uncertain || args[0].Term.Items[0].Atoms[0].Arguments == nil ||
		!args[1].Uncertain || len(args[1].Term.Items[0].Atoms) != 2 ||
		args[2].Uncertain || !args[2].Term.Items[0].Atoms[0].Arguments[0].Uncertain {
		t.Fatalf("arguments: %+v", args)
	}
	for _, s := range []string{"A -> B? + C", "A -> F() ?", "A -> [B, C]?", "A -> ?? ?", "F()? -> B", "A -> B + C ?"} {
		if _, err := Parse("[[例]]\n" + s); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}

func TestPrivation(t *testing.T) {
	f, err := Parse(`[[モチーフ]]
時計 + 針 - 針 + 砂 => 永遠
**鳥-翼+車輪**-->絵
時計-*針*-[描く]->文字盤
描画(時計-表示(時刻))
図 -> [時計-針, "A-B"]
時計-針->静止
時計 not -> 針`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Documents[0].Tops[0].Entries
	atoms := entries[0].Left.Items[0].Atoms
	if len(atoms) != 4 || atoms[0].Absent || atoms[1].Absent || !atoms[2].Absent || atoms[3].Absent ||
		atoms[1].Name.Parts[0] != "針" || atoms[2].Name.Parts[0] != "針" {
		t.Fatalf("unexpected signed combination: %+v", atoms)
	}
	group := entries[1].Left.Items[0]
	if group.Emphasis != StronglyEmphasized || !group.Atoms[1].Absent || group.Atoms[2].Absent {
		t.Fatalf("unexpected emphasized combination: %+v", group)
	}
	part := entries[2].Left.Items[0].Atoms[1]
	if !part.Absent || part.Emphasis != Emphasized || entries[2].Relation.Operators[0].Label != "描く" {
		t.Fatalf("unexpected emphasized component: %+v", part)
	}
	call := entries[3].Left.Items[0].Atoms[0].Arguments[0].Term.Items[0].Atoms[1]
	if !call.Absent || call.Arguments[0].Name != "時刻" {
		t.Fatalf("unexpected combination argument: %+v", call)
	}
	items := entries[4].Relation.Terms[1].Items
	if !items[0].Atoms[1].Absent || items[1].Atoms[0].Name.Parts[0] != "A-B" {
		t.Fatalf("unexpected list: %+v", items)
	}
	if entries[5].Relation.Operators[0].Negated || !entries[6].Relation.Operators[0].Negated {
		t.Fatal("privation and relation negation must remain distinct")
	}
	for _, invalid := range []string{"-A -> B", "A -", "A - - B -> C", "A - ?? -> C", "?? - A -> C", "A -> B? - C"} {
		if _, err := Parse("[[X]]\n" + invalid); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
}

func TestSimilarityAndMapping(t *testing.T) {
	f, err := Parse("[[X]]\n父~息子~孫\nA not ~ [B, C?]\nmap~>地図\nA~B~>C~D\n\"A~B\" ~ \"C~>D\"")
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Documents[0].Tops[0].Entries
	chain := entries[0].Relation
	if len(chain.Operators) != 2 || chain.Operators[0].Kind != "~" || chain.Operators[1].Kind != "~" {
		t.Fatalf("unexpected similarity chain: %+v", chain)
	}
	list := entries[1].Relation
	if !list.Operators[0].Negated || !list.Terms[1].Items[1].Uncertain {
		t.Fatalf("unexpected similarity list: %+v", list)
	}
	m := entries[2]
	if m.Kind != "mapping" || plainName(m.Left) != "map" || plainName(m.Right) != "地図" {
		t.Fatalf("unexpected term mapping: %+v", m)
	}
	m = entries[3]
	if m.Kind != "mapping" || m.Relation.Operators[0].Kind != "~" || m.RightRelation.Operators[0].Kind != "~" {
		t.Fatalf("unexpected relation mapping: %+v", m)
	}
	quoted := entries[4].Relation
	if plainName(quoted.Terms[0]) != "A~B" || plainName(quoted.Terms[1]) != "C~>D" {
		t.Fatalf("unexpected quoted terms: %+v", quoted)
	}
	// With multiword identifiers, "B map C" is one name, never a mapping.
	f, err = Parse("[[X]]\nA -> B map C -> D")
	if err != nil {
		t.Fatal(err)
	}
	entry := f.Documents[0].Tops[0].Entries[0]
	if entry.Kind != "relation" || plainName(entry.Relation.Terms[1]) != "B map C" {
		t.Fatalf("unexpected relation: %+v", entry)
	}
	for _, invalid := range []string{"A map B", "A ~ > B", "A ~> B ~> C", "A ~ B ~> C", "A ~ B ~> C ~ D {\n}"} {
		if _, err := Parse("[[X]]\n" + invalid); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
}

func TestExemplification(t *testing.T) {
	file, err := Parse("[[X]]\n素朴な説明 :> いとこが呼んだら駆けつけよという格言\n衣服:>外套:>旅人の外套\n衣服 not :> [帽子, 靴?]")
	if err != nil {
		t.Fatal(err)
	}
	entries := file.Documents[0].Tops[0].Entries
	r := entries[0].Relation
	if r.Operators[0].Kind != ":>" || plainName(r.Terms[0]) != "素朴な説明" ||
		plainName(r.Terms[1]) != "いとこが呼んだら駆けつけよという格言" {
		t.Fatalf("unexpected example: %+v", r)
	}
	chain := entries[1].Relation
	if chain.Operators[0].Kind != ":>" || chain.Operators[1].Kind != ":>" {
		t.Fatalf("unexpected chain: %+v", chain)
	}
	list := entries[2].Relation
	if !list.Operators[0].Negated || list.Operators[0].Kind != ":>" || !list.Terms[1].Items[1].Uncertain {
		t.Fatalf("unexpected example list: %+v", list)
	}
	for _, invalid := range []string{"衣服 : > 外套", "衣服 > 外套 :> 旅人の外套"} {
		if _, err := Parse("[[X]]\n" + invalid); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
}

func TestInvalid(t *testing.T) {
	for _, s := range []string{"A -> B", "[[X]]\nA(,)", "[[X]]\nA -> B > C", "[[X]]\nA = ''", "[[X]]\nview X {\nA -> B", "[[X]]\nA -> [B, [C]]", "[[X]]\n@x(y)"} {
		if _, err := Parse(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestReviewedGrammar(t *testing.T) {
	source := "[[X]]\n\"view\" = text\n[A]->B #->\nview V {\nA ~> B {\nC -> D\n}\nE -> [F\n, G]\n}\nH -> I"
	file, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	entries := file.Documents[0].Tops[0].Entries
	if len(entries) != 4 || entries[0].Left.Items[0].Atoms[0].Name.Parts[0] != "view" ||
		!entries[1].Left.List || len(entries[1].Annotations) != 1 || entries[1].Annotations[0].Text != "->" {
		t.Fatalf("unexpected top-level entries: %+v", entries)
	}
	view := entries[2].Children
	if len(view) != 2 || view[0].Kind != "mapping" || len(view[0].Children) != 1 ||
		len(view[1].Relation.Terms[1].Items) != 2 {
		t.Fatalf("unexpected view entries: %+v", view)
	}
	for _, body := range []string{"A -> [B,\n]", "not A ~> B", "@ x(y)\nA -> B", "@x (y)\nA -> B",
		"A ~> B {\nC -> D?\n}", "A ~> B {\nC -> D, E\n}", "A-[x] ->B"} {
		if _, err := Parse("[[X]]\n" + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}
