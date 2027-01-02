package mitema

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestLineEndings(t *testing.T) {
	for _, s := range []string{"[[X]]\r\n    天秤\r->B", "[[X]]\n    A -> B\r", "===\n原文\r\n===\r", "[[X]]\n    A = \"a\rb\"", "[[X]]\n## 注\r釈"} {
		_, err := Parse(s)
		if err == nil || !strings.Contains(err.Error(), "単独の CR") {
			t.Errorf("Parse(%q): %v", s, err)
		}
	}
	if _, err := Parse("[[X]]\r\n    天秤\r->B"); err == nil || !strings.HasPrefix(err.Error(), "2:7:") {
		t.Errorf("unexpected CR position: %v", err)
	}
	for _, nl := range []string{"\n", "\r\n"} {
		src := strings.Join([]string{"===", "## 原文", "[[X]]", "    A = \"a", "b\"", "    A -> B ## 注"}, nl)
		f, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		d := f.Worlds[0].Realms[0]
		entries := d.Themes[0].Entries
		if commentText(t, d.Annotations[0]) != "原文" || entries[0].Description != "\"a"+nl+"b\"" || entries[1].Position.Line != 6 {
			t.Errorf("unexpected newline handling for %q", nl)
		}
	}
}

func TestRealmNames(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		src := strings.Join([]string{
			"=== The Social Construction of Reality", `## 説明`, "[[現実の社会的構成]]",
			"===\t第二部  #2  ", "[[社会]]", "    A=== B", "===  ", "=== 結論",
		}, nl)
		f, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		d := f.Worlds[0].Realms
		if len(d) != 4 || d[0].Name != "The Social Construction of Reality" ||
			commentText(t, d[0].Annotations[0]) != "説明" || d[0].Themes[0].Name != "現実の社会的構成" ||
			d[1].Name != "第二部  #2" || d[1].Themes[0].Entries[0].Description != "== B" ||
			d[2].Name != "" || d[3].Name != "結論" || len(f.Annotations) != 1 {
			t.Fatalf("unexpected named realms: %+v", d)
		}
	}
	for _, src := range []string{"===Name", "=== Name\nA -> B", "[[A]]\ndefine V(X) {\n=== Name\n}"} {
		if _, err := Parse(src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestRealmMarkers(t *testing.T) {
	f, err := Parse("===\n[[A]]\n[S]\n    A -> B\n===\n## ===\n## # 本文\n[[B]]\n    B -> C\n===\n##\n===")
	if err != nil {
		t.Fatal(err)
	}
	realms := f.Worlds[0].Realms
	if len(realms) != 4 || len(realms[0].Annotations) != 0 || annotationsOf(realms[1].Annotations).Note != "===\n# 本文" || len(realms[2].Annotations) != 1 || len(realms[3].Annotations) != 0 {
		t.Fatalf("unexpected realms: %+v", realms)
	}
	if len(realms[1].Themes) != 1 || realms[1].Themes[0].Name != "B" || len(realms[1].Themes[0].Entries) != 1 {
		t.Fatal("incorrect realm scope")
	}
	for _, src := range []string{"    ---\n[[X]]", "[[A]]\n===\n    B -> C", "===\n\"\"\"\n未完", "===\n    旧形式の説明\n===\n[[X]]"} {
		if _, err := Parse(src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestNoteOwnership(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		f, err := Parse(strings.Join([]string{
			"=== R", "## realm",
			"[[T]] ## first", "  ## second", "[S]", "## section", "##", "## last",
			"define F(A) {", "#tag", "  first", "", "  last",
			"    A -> B", "## child", "}",
		}, nl))
		if err != nil {
			t.Fatal(err)
		}
		r := f.Worlds[0].Realms[0]
		th := r.Themes[0]
		sec := th.Sections[0]
		d := sec.Entries[0]
		if th.Annotations[1].Position != (Position{4, 3}) {
			t.Fatal(th.Annotations)
		}
		for _, tc := range []struct {
			lines []Annotation
			want  string
		}{
			{r.Annotations, "realm"}, {th.Annotations, "first\nsecond"}, {sec.Annotations, "section\n\nlast"},
			{d.Annotations, ""}, {d.Children[0].Annotations, "child"},
		} {
			if got := annotationsOf(tc.lines).Note; got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		}
	}
}

func TestRejectLegacyDocComments(t *testing.T) {
	for _, source := range []string{
		"===\n\n" + `"""本文"""`,
		"[[X]]\n## 別の行\n" + `"""本文"""`,
		"[[X]]\n[S]\n    A -> B\n" + `"""本文"""`,
		"[[X]]\ndefine F(A) {\n" + `"""本文"""` + "\n}",
		"[[X]]\n    A ~> B {\n" + `"""本文"""` + "\n}",
	} {
		if _, err := Parse(source); err == nil {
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
	theme := f.Worlds[0].Realms[0].Themes[0]
	if theme.Name != "船 団" || theme.Entries[0].Relation.Terms[1].Items[0].Atoms[0].Name.Parts[0] != `当直の "船長" #1` ||
		theme.Entries[1].Relation.Terms[1].Items[0].Atoms[0].Name.Parts[0] != "A'" ||
		theme.Entries[2].Relation.Terms[1].Items[0].Atoms[0].Name.Parts[0] != `"影"` ||
		plainName(theme.Entries[3].Relation.Terms[0]) != `"影"` {
		t.Fatalf("unexpected names: %+v", theme)
	}
	for _, body := range []string{`船 : '船長'`, `船 = '説明'`, `船 : ""`, "船 : \"二\n行\""} {
		if _, err := Parse("[[X]]\n    " + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestUnknownItem(t *testing.T) {
	file, err := Parse("[[手紙]]\n    ?? -[差出人]-> [??, 太郎?, \"??\", ??] ## ??\n    説明 = ??")
	if err != nil {
		t.Fatal(err)
	}
	entries := file.Worlds[0].Realms[0].Themes[0].Entries
	r := entries[0].Relation
	items := r.Terms[1].Items
	if !r.Terms[0].Items[0].Unknown || len(items) != 4 || !items[0].Unknown || items[0].Uncertainty != NoUncertainty ||
		items[1].Unknown || items[1].Uncertainty != Uncertain || items[2].Unknown || items[2].Atoms[0].Name.Parts[0] != "??" ||
		!items[3].Unknown || entries[1].Description != "??" || commentText(t, entries[0].Annotations[0]) != "??" {
		t.Fatalf("unexpected unknown or uncertain term: %+v", entries)
	}
	for _, body := range []string{"A -> 太郎??", "A -> ???", "A -> ?? + B", "A -> B + ??", "先生(?? + A)", "define 先生(??)", "A -[??]-> B", "[??]"} {
		if _, err := Parse("[[X]]\n    " + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestAnnotationOwnership(t *testing.T) {
	body := "[[X]]\ndefine V(X) {\n  decl\n  more\n    A ~> B {\n## map\n@src(x) ## source\n    C ~> D\n## child\n}\n}\n    E -> [\nF, ## first\n## comma\n\n## detached\nG ## last\n] ## list\n## eof"
	f, err := Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	decl, list := entries[0], entries[1]
	mapping := decl.Children[0]
	items := list.Relation.Terms[1].Items
	check := func(notes []Annotation, want ...string) {
		t.Helper()
		if len(notes) != len(want) {
			t.Fatalf("annotations %v, want %v", notes, want)
		}
		for i, note := range notes {
			if got := commentText(t, note); got != want[i] {
				t.Errorf("annotation %q, want %q", got, want[i])
			}
		}
	}
	check(decl.Annotations)
	check(mapping.Children[0].Annotations, "child")
	check(mapping.Annotations, "map")
	check(mapping.Children[0].Metadata[0].Annotations, "source")
	check(list.Annotations, "list", "eof")
	check(items[0].Annotations, "first", "comma")
	check(items[1].Annotations, "last")
	check(f.Annotations, "map", "source", "child", "first", "comma", "detached", "last", "list", "eof")
}

func TestAmbiguousAnnotations(t *testing.T) {
	for _, block := range []string{"define F(X) {\n}", "    A ~> B {\n    C ~> D\n}", "    A ~> B {\n    C ~> D\n} --V"} {
		for _, suffix := range []string{" ## note", " #tag", "\n## note", "\n#tag"} {
			if _, err := Parse("[[T]]\n" + block + suffix); err == nil {
				t.Errorf("accepted %q", block+suffix)
			}
		}
	}
	for _, body := range []string{
		"    A -> [ ## open\nB]", "define V(X) { ## open\n}", "    A ~> B { ## open\n}",
		"    A -> [\n## before close\n]", "    A -> [\n## before first\nB]",
		"    A -> [B, ## item\n#late\nC]",
		"@src(x)\n\n    A -> B", "@src(x)\n## gap\n    A -> B", "@src(x)\n\ndefine V(X) {\n}",
	} {
		if _, err := Parse("[[X]]\n" + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestExample(t *testing.T) {
	f, err := Parse("===\n## 航海日誌\n[[船]]\n[乗組員]\n    船長 -> 船\n[航路]\n    港 -> 海")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Worlds[0].Realms) != 1 || len(f.Worlds[0].Realms[0].Annotations) == 0 || len(f.Worlds[0].Realms[0].Themes) != 1 || len(f.Worlds[0].Realms[0].Themes[0].Sections) != 2 {
		t.Fatalf("unexpected realm: %+v", f.Worlds[0].Realms)
	}
}

func isNameLabel(label *Atom, want string) bool {
	return reflect.DeepEqual(label, &Atom{Name: Name{Parts: []string{want}}})
}

func TestSyntax(t *testing.T) {
	source := "===\n## header # text\n[[航海]]\n@source(log)\n[乗組員]\ndefine 船医(A) {\n    A -[相談]-> B?\n}\n    航海 ~> 統治 {\n    船 ~> 国\n}\n    A ==> B x=[儀式]=> C\n    説明 = \"一行目\nC# と \"\"引用\"\"\" ## 注\n"
	f, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	s := f.Worlds[0].Realms[0].Themes[0].Sections[0]
	if len(s.Entries) != 4 || len(s.Entries[0].Children) != 1 || len(s.Entries[1].Children) != 1 {
		t.Fatalf("entries: %+v", s.Entries)
	}
	r := s.Entries[2].Relation
	if len(r.Operators) != 2 || r.Operators[0].Label != nil || r.Operators[1].Kind != "x==>" || !isNameLabel(r.Operators[1].Label, "儀式") {
		t.Fatalf("relation: %+v", r)
	}
	if s.Entries[3].Description != "\"一行目\nC# と \"\"引用\"\"\"" {
		t.Fatalf("description: %q", s.Entries[3].Description)
	}
}

func TestValuelessMetadata(t *testing.T) {
	f, err := Parse("[[典型例]]\n@prototype\n    鳥 :> スズメ\n@id(bird)\n@typical ## flag\n    Bird :> House sparrow ## example\n    鳥 > ハト")
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	first, second, third := entries[0], entries[1], entries[2]
	if first.Kind != "relation" || first.Relation.Operators[0].Kind != ":>" || len(first.Metadata) != 1 ||
		first.Metadata[0].Name != "prototype" || first.Metadata[0].Value != "" {
		t.Fatalf("unexpected prototype: %+v", first)
	}
	if len(second.Metadata) != 2 || second.Metadata[1].Name != "typical" || second.Metadata[1].Value != "" ||
		second.Metadata[0].Value != "bird" || commentText(t, second.Metadata[1].Annotations[0]) != "flag" ||
		commentText(t, second.Annotations[0]) != "example" || len(third.Metadata) != 0 {
		t.Fatalf("unexpected entries: %+v", entries)
	}
	for _, src := range []string{
		"スズメ", "@prototype\n    スズメ", "@id(bird)\n    スズメ", "@prototype",
		"@prototype\n\n    鳥 :> スズメ", "@prototype()\n    鳥 :> スズメ", "@ prototype\n    鳥 :> スズメ",
	} {
		if _, err := Parse("[[X]]\n    " + src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestRejectPipeOperator(t *testing.T) {
	for _, src := range []string{
		"A |> F()", "A|>F()|>G()", "A|B|>F()", "X -> [A,B] |> F(C)",
		"F(A |> G())", "A? |> F()", "X -> [A |> F(), B]",
	} {
		if _, err := Parse("[[X]]\n    " + src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
	if _, err := Parse("[[X]]\n    A|F(B)\n    A>B\n    G(F(A))\n    \"A|>B\" = A |> B"); err != nil {
		t.Fatal(err)
	}
}

func TestAntonymyAndCoHyponymy(t *testing.T) {
	source := "[[天候]]\n    凪|象徴(嵐)|濃霧\n    比較(\"A|B\" | 霧)\n    増加<>減少 <> 増加?"
	file, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	entries := file.Worlds[0].Realms[0].Themes[0].Entries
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
	if _, err := Parse("[[天候]]\n    凪 | | 嵐"); err == nil {
		t.Error("accepted consecutive co-hyponym operators")
	}
	antonyms := entries[2].Relation
	if antonyms == nil || len(antonyms.Operators) != 2 ||
		antonyms.Operators[0] != (Operator{Kind: "<>"}) ||
		antonyms.Operators[1] != (Operator{Kind: "<>"}) ||
		antonyms.Terms[2].Items[0].Uncertainty != Uncertain {
		t.Fatalf("unexpected antonym chain: %+v", antonyms)
	}
}

func TestAttributeAttachment(t *testing.T) {
	source := "[[X]]\n    木箱:=衝突形状(直方体)\n    木箱 := 剛体(質量1kg)\n    木箱:板\n    木箱=板で作った容器"
	file, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	entries := file.Worlds[0].Realms[0].Themes[0].Entries
	if len(entries) != 4 {
		t.Fatalf("unexpected entries: %+v", entries)
	}
	for i, name := range []string{"衝突形状", "剛体"} {
		relation := entries[i].Relation
		if relation == nil || len(relation.Operators) != 1 || relation.Operators[0].Kind != ":=" ||
			plainName(relation.Terms[0]) != "木箱" || relation.Terms[1].Items[0].Atoms[0].Name.Parts[0] != name {
			t.Fatalf("unexpected attribute relation: %+v", relation)
		}
	}
	if entries[2].Relation == nil || entries[2].Relation.Operators[0].Kind != ":" ||
		entries[3].Kind != "definition" || entries[3].Description != "板で作った容器" {
		t.Fatalf("unexpected composition or definition: %+v", entries[2:])
	}
}

func TestSynonymPath(t *testing.T) {
	for _, tc := range []struct {
		rhs   string
		parts []string
	}{
		{`[服装.マント]`, []string{"服装", "マント"}},
		{`["服装.マント"]`, []string{"服装.マント"}},
		{`[Outer wear . "A.B"."C#""D"] ## note`, []string{"Outer wear", "A.B", `C#"D`}},
		{`"服装"."マント"`, nil},
		{`服装.マント`, nil},
		{`"服装".マント`, nil},
		{`服装."マント"`, nil},
		{`"服装"."マント" のようなもの`, nil},
		{`"服装"."マント".別名`, nil},
	} {
		f, err := Parse("[[例]]\n    外套 = " + tc.rhs)
		if err != nil {
			t.Fatalf("%q: %v", tc.rhs, err)
		}
		e := f.Worlds[0].Realms[0].Themes[0].Entries[0]
		if tc.parts == nil {
			if len(e.SynonymPaths) != 0 || e.Description != tc.rhs {
				t.Errorf("%q: %+v", tc.rhs, e)
			}
		} else if !reflect.DeepEqual(e.SynonymPaths, []Name{{Parts: tc.parts}}) || e.Description != "" {
			t.Errorf("%q: %+v", tc.rhs, e)
		}
	}
	for _, rhs := range []string{"[]", "[A,]", "[A", "[A] text", "[A+B]", "[F()]", "[??]", "[A?]", "[*A*]", "[(A -> B)]", "[[A]]", `["服装".""]`, `["服装"."未完]`, "[\"a\nb\".\"c\"]"} {
		if _, err := Parse("[[例]]\n    外套 = " + rhs); err == nil {
			t.Errorf("accepted %s", rhs)
		}
	}
}

func TestSynonymPathBinding(t *testing.T) {
	f, err := Parse(`[[例]]
define F(X = [服装.マント, 上着]) {
}
    F((外套=["服装".マント, 上着]))
    F((外套 = ["服装.マント", 上着]))
    F((外套 = [服装.マント, 別名]))
    F((外套 = [上着, 服装.マント]))`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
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
		{`"A"."B#C" ## 注`, `"A"."B#C"`, false},
		{`""`, `""`, false},
		{"[マント] \t## 別名", "マント", true},
		{`"マント" のようなもの`, `"マント" のようなもの`, false},
		{`"マント"のようなもの ## 注`, `"マント"のようなもの`, false},
		{`"マント" または "ケープ"`, `"マント" または "ケープ"`, false},
		{`いわゆる "マント"`, `いわゆる "マント"`, false},
		{`"A#""B" の例 ## 注`, `"A#""B" の例`, false},
		{`["A#""B"] ## 注`, `A#"B`, true},
	} {
		f, err := Parse("[[衣服]]\n    外套 = " + tc.rhs)
		if err != nil {
			t.Fatalf("%q: %v", tc.rhs, err)
		}
		e := f.Worlds[0].Realms[0].Themes[0].Entries[0]
		if tc.synonym {
			if !reflect.DeepEqual(e.SynonymPaths, []Name{{Parts: []string{tc.text}}}) || e.Description != "" {
				t.Errorf("%q: %+v", tc.rhs, e)
			}
		} else if len(e.SynonymPaths) != 0 || e.Description != tc.text {
			t.Errorf("%q: %+v", tc.rhs, e)
		}
	}
	for _, s := range []string{`F((X = "名"))`, `X = "未完`, `F(X = "名" の例)`, `F(X = "")`} {
		if _, err := Parse("[[例]]\n    " + s); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}

func TestSynonymAndDescription(t *testing.T) {
	f, err := Parse("[[衣服]]\n    外套=[マント] ## 別名\n    外套 = マント\n    外套 = [ケープ]")
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	if len(es) != 3 || !reflect.DeepEqual(es[0].SynonymPaths, []Name{{Parts: []string{"マント"}}}) ||
		len(es[1].SynonymPaths) != 0 || es[1].Description != "マント" ||
		!reflect.DeepEqual(es[2].SynonymPaths, []Name{{Parts: []string{"ケープ"}}}) {
		t.Fatalf("definitions: %+v", es)
	}
}

func TestSynonymListAndTransformation(t *testing.T) {
	f, err := Parse(`[[例]]
    外套=[マント,
 北風と太陽.競争.外套, "服装.マント"] ## 別名
    氷=[融解]=>水
    氷=[]=>水
    F(氷=[融解]=>水, (外套=[マント]))
`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	paths := es[0].SynonymPaths
	if es[0].Description != "" || len(paths) != 3 || !slices.Equal(paths[0].Parts, []string{"マント"}) ||
		!slices.Equal(paths[1].Parts, []string{"北風と太陽", "競争", "外套"}) ||
		!slices.Equal(paths[2].Parts, []string{"服装.マント"}) || len(es[0].Annotations) != 1 {
		t.Fatalf("synonyms: %+v", es[0])
	}
	args := es[3].Left.Items[0].Atoms[0].Arguments
	if !isNameLabel(es[1].Relation.Operators[0].Label, "融解") || es[2].Relation.Operators[0] != (Operator{Kind: "==>"}) ||
		args[0].Relation == nil || args[1].Definition == nil {
		t.Fatal("unexpected transformation or synonym")
	}
	if got := args[1].Definition.SynonymPaths; !reflect.DeepEqual(got, []Name{{Parts: []string{"マント"}}}) {
		t.Fatalf("synonym argument: %+v", got)
	}
}

func TestNegativeArrows(t *testing.T) {
	for _, tc := range []struct{ src, left, kind string }{
		{"A x->B", "A", "x->"}, {"A\tx=> B", "A", "x=>"},
		{"A x--> B", "A", "x-->"}, {"A x==> B", "A", "x==>"},
		{"A x-[label]-> B", "A", "x-->"}, {"A x=[F()]=> B", "A", "x==>"},
		{"A x-[]-> B", "A", "x-->"}, {"A x=[]=> B", "A", "x==>"},
		{"x->y", "x", "->"}, {"x=>y", "x", "=>"}, {"box->container", "box", "->"}, {"A x -> B", "A x", "->"},
		{"A x==>B?", "A", "x==>"}, {"A not-> B", "A not", "->"}, {"A x~ B", "A x", "~"},
		{"A\nx=> B", "A", "x=>"}, {"A x\n-> B", "A x", "->"},
	} {
		f, err := Parse("[[T]]\n    " + tc.src)
		if err != nil {
			t.Fatalf("%q: %v", tc.src, err)
		}
		r := f.Worlds[0].Realms[0].Themes[0].Entries[0].Relation
		tables := f.Tables()
		if plainName(r.Terms[0]) != tc.left || r.Operators[0].Kind != tc.kind || tables.Declarations[tables.Statements[0].SchemaID-1].Name != tc.kind {
			t.Errorf("%q: %+v", tc.src, r)
		}
	}
	for _, src := range []string{"A x-[R]=> B", "A x=[R]-> B", "A x-[F()]-> B", "A x->"} {
		if _, err := Parse("[[T]]\n    " + src); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestUnknownNegationAndChain(t *testing.T) {
	f, err := Parse(`[[面会]]
    太郎 x-[会う]-> ??
    太郎 -[会う]-> ?? -[会う]-> 花子
    太郎 -[会う]-> ??
    ?? -[会う]-> 花子`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	if len(es) != 4 {
		t.Fatalf("got %d statements, want 4", len(es))
	}
	neg := es[0].Relation
	target := neg.Terms[1].Items[0]
	if neg.Operators[0].Kind != "x-->" || !target.Unknown || target.Uncertainty != NoUncertainty {
		t.Fatalf("negated meeting: %+v", neg)
	}
	chain := es[1].Relation
	if len(chain.Operators) != 2 || len(chain.Terms) != 3 ||
		plainName(chain.Terms[0]) != "太郎" || !chain.Terms[1].Items[0].Unknown || plainName(chain.Terms[2]) != "花子" {
		t.Fatalf("expected a shared unknown in one chain: %+v", chain)
	}
	first, second := es[2].Relation, es[3].Relation
	if len(first.Operators) != 1 || len(second.Operators) != 1 ||
		!first.Terms[1].Items[0].Unknown || !second.Terms[0].Items[0].Unknown {
		t.Fatalf("expected separate occurrences: %+v, %+v", first, second)
	}
}

func TestUncertainLeftTerms(t *testing.T) {
	f, err := Parse("[[X]]\n    A? -> B?\n    A -> B? -> C\n    [A?, F()?, C + D?, E.F?, *G*?, H] x-> I\n    F(A? -> B, C?)\n    (A? -> B)? -> C\n    A -> B ~> C? -> D")
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	both, chain := es[0].Relation.Terms, es[1].Relation.Terms
	if both[0].Items[0].Uncertainty != Uncertain || both[1].Items[0].Uncertainty != Uncertain ||
		chain[0].Items[0].Uncertainty != NoUncertainty || chain[1].Items[0].Uncertainty != Uncertain || chain[2].Items[0].Uncertainty != NoUncertainty {
		t.Fatal(both, chain)
	}
	for i, item := range es[2].Relation.Terms[0].Items {
		if (item.Uncertainty == Uncertain) != (i < 5) {
			t.Fatal(item)
		}
	}
	args := es[3].Left.Items[0].Atoms[0].Arguments
	relationTerm := es[4].Relation.Terms[0].Items[0]
	if args[0].Relation.Terms[0].Items[0].Uncertainty != Uncertain || args[1].Uncertainty != Uncertain ||
		relationTerm.Uncertainty != Uncertain || relationTerm.Atoms[0].RelationTerm.Terms[0].Items[0].Uncertainty != Uncertain ||
		es[5].RightRelation.Terms[0].Items[0].Uncertainty != Uncertain {
		t.Fatal(es)
	}
	for _, s := range []string{"A ? -> B", "A? + B -> C", "[A, B]? -> C", "?? ? -> B", "A? = B", "A?=[B]", "F()?", "F(A? = [B])", "F([A?])", "A? ~> B", "A ~> B?", "(A + B?) -> C"} {
		if _, err := Parse("[[X]]\n    " + s); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}

func TestUncertainValues(t *testing.T) {
	f, err := Parse(`[[例]]
    人物 := 所有者(鍵)?
    影 x-> [火 + 人形?, **時計 - 針**?, 壁]
    F(雨()?, 火 + 人形?, 所有者(鍵?))`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	call := es[0].Relation.Terms[1].Items[0]
	items := es[1].Relation.Terms[1].Items
	if call.Uncertainty != Uncertain || call.Atoms[0].Arguments[0].Uncertainty != NoUncertainty ||
		items[0].Uncertainty != Uncertain || len(items[0].Atoms) != 2 || items[1].Uncertainty != Uncertain ||
		!items[1].Atoms[1].Absent || items[2].Uncertainty != NoUncertainty {
		t.Fatalf("uncertain items: %+v %+v", call, items)
	}
	args := es[2].Left.Items[0].Atoms[0].Arguments
	if args[0].Uncertainty != NoUncertainty || args[0].Term.Items[0].Uncertainty != Uncertain || args[0].Term.Items[0].Atoms[0].Arguments == nil ||
		args[1].Uncertainty != NoUncertainty || args[1].Term.Items[0].Uncertainty != Uncertain || len(args[1].Term.Items[0].Atoms) != 2 ||
		args[2].Uncertainty != NoUncertainty || args[2].Term.Items[0].Atoms[0].Arguments[0].Uncertainty != Uncertain {
		t.Fatalf("arguments: %+v", args)
	}
	for _, s := range []string{"A -> B? + C", "A -> F() ?", "A -> [B, C]?", "A -> ?? ?", "A -> B + C ?"} {
		if _, err := Parse("[[例]]\n    " + s); err == nil {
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
    時計 x-> 針`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	atoms := entries[0].Relation.Terms[0].Items[0].Atoms
	if len(atoms) != 4 || atoms[0].Absent || atoms[1].Absent || !atoms[2].Absent || atoms[3].Absent ||
		atoms[1].Name.Parts[0] != "針" || atoms[2].Name.Parts[0] != "針" {
		t.Fatalf("unexpected signed combination: %+v", atoms)
	}
	group := entries[1].Relation.Terms[0].Items[0]
	if group.Emphasis != StronglyEmphasized || !group.Atoms[1].Absent || group.Atoms[2].Absent {
		t.Fatalf("unexpected emphasized combination: %+v", group)
	}
	part := entries[2].Relation.Terms[0].Items[0].Atoms[1]
	if !part.Absent || part.Emphasis != Emphasized || !isNameLabel(entries[2].Relation.Operators[0].Label, "描く") {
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
	if entries[5].Relation.Operators[0].Kind != "->" || entries[6].Relation.Operators[0].Kind != "x->" {
		t.Fatal("privation and relation negation must remain distinct")
	}
	for _, invalid := range []string{"-A -> B", "A -", "A - - B -> C", "A - ?? -> C", "?? - A -> C", "A -> B? - C"} {
		if _, err := Parse("[[X]]\n    " + invalid); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
}

func TestRelationOwnsFirstTerm(t *testing.T) {
	f, err := Parse(`[[T]]
    A -> B
    **A -> B**
    A -> B ~> C -> D
    X ~> Y {
    A ~> B
    A -> B ~> C -> D
}`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	pair := es[3].Children[0]
	if pair.Kind != "mapping" || plainName(pair.Left) != "A" || plainName(pair.Right) != "B" || pair.Relation != nil || pair.RightRelation != nil {
		t.Fatalf("unexpected term mapping: %+v", pair)
	}
	for _, e := range slices.Concat(es[:3], es[3].Children[1:]) {
		if !reflect.DeepEqual(e.Left, Term{}) || e.Relation == nil || plainName(e.Relation.Terms[0]) != "A" {
			t.Errorf("line %d: expected A only in Relation.Terms[0]: %+v", e.Position.Line, e)
		}
	}
}

func TestMappingDetailsRequireMapping(t *testing.T) {
	for _, detail := range []string{"C -> D", "C || D", "C = D", "F(C)"} {
		if _, err := Parse("[[X]]\nA ~> B {\n    " + detail + "\n}"); err == nil || !strings.Contains(err.Error(), "~>") {
			t.Errorf("expected ~> diagnostic for %q, got %v", detail, err)
		}
	}
	if _, err := Parse("[[X]]\nA ~> B {\n    C ~> D {\n    E ~> F\n    }\n}"); err == nil {
		t.Error("accepted a nested mapping block")
	}
}

func TestSimilarityAndMapping(t *testing.T) {
	f, err := Parse("[[X]]\n    父~息子~孫\n    A ~ [B, C?]\n    map~>地図\n    A~B~>C~D\n    \"A~B\" ~ \"C~>D\"")
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	chain := entries[0].Relation
	if len(chain.Operators) != 2 || chain.Operators[0].Kind != "~" || chain.Operators[1].Kind != "~" {
		t.Fatalf("unexpected similarity chain: %+v", chain)
	}
	list := entries[1].Relation
	if list.Operators[0].Kind != "~" || list.Terms[1].Items[1].Uncertainty != Uncertain {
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
	f, err = Parse("[[X]]\n    A -> B map C -> D")
	if err != nil {
		t.Fatal(err)
	}
	entry := f.Worlds[0].Realms[0].Themes[0].Entries[0]
	if entry.Kind != "relation" || plainName(entry.Relation.Terms[1]) != "B map C" {
		t.Fatalf("unexpected relation: %+v", entry)
	}
	for _, invalid := range []string{"A map B", "A ~ > B", "A ~> B ~> C", "A ~ B ~> C", "A ~ B ~> C ~ D {\n}"} {
		if _, err := Parse("[[X]]\n    " + invalid); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
}

func TestMixedEnumeration(t *testing.T) {
	for _, s := range []string{
		"A -> [B, C], D", "A -> *[B, C]*, D", "A -> [], D", "A -> [B], [C]",
		"A -> B, [C, D]", "A -> B, C, **[D, E]**",
		"X -> (A -> [B, C]\n, D)", "F((A -> *[B, C]*, D))",
		"A -> [B], C ~> X -> Y", "X -> Y ~> A -> [B], C",
		"define F(A) {\n    A : [B, C], D\n}",
		"A -> *[B, C]*, D || 説明", "説明 || A -> B, [C, D]",
	} {
		if _, err := Parse("[[T]]\n" + s); err == nil || !strings.Contains(err.Error(), "角括弧") {
			t.Errorf("%q: expected a mixed enumeration error, got %v", s, err)
		}
	}
}

func TestEnumerationSeparators(t *testing.T) {
	f, err := Parse(`[[T]]
A -> [B, C, D]
A -> B, C, D
[X, Y] -> B, C, D
F(A -> *[B, C]*, D)
A -> [*B*, *C*, D]
A -> *[B, C]* || "A -> [B, C], D"`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	if !reflect.DeepEqual(es[0].Relation, es[1].Relation) ||
		!reflect.DeepEqual(es[0].Relation.Terms[1], es[2].Relation.Terms[1]) {
		t.Fatal("shorthand changed the right-hand list")
	}
	args := es[3].Left.Items[0].Atoms[0].Arguments
	if len(args) != 2 || args[0].Relation == nil || args[1].Name != "D" {
		t.Fatal(args)
	}
	if rhs := args[0].Relation.Terms[1]; rhs.Emphasis != 1 || len(rhs.Items) != 2 {
		t.Fatal(rhs)
	}
	if rhs := es[4].Relation.Terms[1]; rhs.Emphasis != 0 || rhs.Items[0].Atoms[0].Emphasis != 1 ||
		rhs.Items[1].Atoms[0].Emphasis != 1 || rhs.Items[2].Atoms[0].Emphasis != 0 {
		t.Fatal(rhs)
	}
	if pair := es[5].Pair; pair[0].Relation == nil || pair[1].Text != "A -> [B, C], D" {
		t.Fatal(pair)
	}
}

func TestExemplification(t *testing.T) {
	file, err := Parse("[[X]]\n    素朴な説明 :> いとこが呼んだら駆けつけよという格言\n    衣服:>外套:>旅人の外套\n    衣服 :> [帽子, 靴?]")
	if err != nil {
		t.Fatal(err)
	}
	entries := file.Worlds[0].Realms[0].Themes[0].Entries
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
	if list.Operators[0].Kind != ":>" || list.Terms[1].Items[1].Uncertainty != Uncertain {
		t.Fatalf("unexpected example list: %+v", list)
	}
	for _, invalid := range []string{"衣服 : > 外套", "衣服 > 外套 :> 旅人の外套, 王の外套"} {
		if _, err := Parse("[[X]]\n    " + invalid); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
}

func TestInvalid(t *testing.T) {
	for _, s := range []string{"A -> B", "[[X]]\n    A(,)", "[[X]]\n    [F()]", "[[X]]\n    A -> [B] > C", "[[X]]\n    A = ''", "[[X]]\n    view X {\n    A -> B\n}", "[[X]]\n    A -> [B, [C]]", "[[X]]\n@x(y)"} {
		if _, err := Parse(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestReviewedGrammar(t *testing.T) {
	source := "[[X]]\n    view = text\n    [A]->B ##->\ndefine V(X) {\n    A ~> B {\n    C ~> D\n}\n    E -> [F\n, G]\n}\n    H -> I"
	file, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	entries := file.Worlds[0].Realms[0].Themes[0].Entries
	if len(entries) != 4 || entries[0].Left.Items[0].Atoms[0].Name.Parts[0] != "view" ||
		!entries[1].Relation.Terms[0].List || len(entries[1].Annotations) != 1 || commentText(t, entries[1].Annotations[0]) != "->" {
		t.Fatalf("unexpected theme entries: %+v", entries)
	}
	child := entries[2].Children
	if len(child) != 2 || child[0].Kind != "mapping" || len(child[0].Children) != 1 ||
		len(child[1].Relation.Terms[1].Items) != 2 {
		t.Fatalf("unexpected child entries: %+v", child)
	}
	for _, body := range []string{"A -> [B,\n]", "@ x(y)\nA -> B", "@x (y)\nA -> B",
		"A ~> B {\n    C ~> D?\n}", "A ~> B {\n    C ~> D, E\n}", "A-[x] ->B"} {
		if _, err := Parse("[[X]]\n    " + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}
