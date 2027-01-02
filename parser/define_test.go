package mitema

import (
	"reflect"
	"slices"
	"testing"
)

func TestBindUnknownArgument(t *testing.T) {
	f, err := Parse(`[[交流]]
define 贈与(贈る者, 受け取る者, 贈り物)
    贈与(太郎, ??, リンゴ)
    贈与(太郎, 贈り物=リンゴ, 受け取る者=??)`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	for _, e := range es[1:] {
		bindings, err := es[0].Bind(e.Left.Items[0].Atoms[0])
		if err != nil {
			t.Fatal(err)
		}
		recipient := bindings["受け取る者"].Term
		if recipient == nil || recipient.List || len(recipient.Items) != 1 || !recipient.Items[0].Unknown ||
			bindings["贈る者"].Name != "太郎" || bindings["贈り物"].Name != "リンゴ" {
			t.Fatalf("unexpected bindings: %+v", bindings)
		}
	}
}

func TestDefineLike(t *testing.T) {
	f, err := Parse(`[[物語]]
[交流]
define 贈与(贈る者, 受け取る者, 贈り物) like a."b.c".d #model
    対象 = 贈り物
    贈与(太郎, 花子, 本)
define like(X) like 贈与 {
    対象 = X
}
    like(本)`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Sections[0].Entries
	path := []string{"a", "b.c", "d"}
	if len(entries) != 5 || !slices.Equal(entries[0].Like.Parts, path) ||
		len(entries[0].Annotations) != 1 || entries[1].ParameterRef != "" {
		t.Fatal("unexpected model path, annotation or parameter scope")
	}
	bindings, err := entries[0].Bind(entries[2].Left.Items[0].Atoms[0])
	if err != nil || bindings["贈り物"].Name != "本" {
		t.Fatalf("local signature: %v, %v", bindings, err)
	}
	if entries[3].Children[0].ParameterRef != "X" || entries[4].Kind != "application" {
		t.Fatal("like as a name or body scope lost")
	}
	tables, err := BuildTables(f)
	if err != nil {
		t.Fatal(err)
	}
	decls := tables.Declarations[len(tables.Declarations)-2:]
	counts := map[int]int{}
	for _, st := range tables.Statements {
		counts[st.OwnerID]++
	}
	if !matchesModel(decls[0].Like, "", "", []string{"a", "b.c"}, "d") || decls[0].Theme != "物語" || counts[decls[0].ID] != 0 ||
		!matchesModel(decls[1].Like, "", "", []string{"物語", "交流"}, "贈与") || counts[decls[1].ID] != 1 {
		t.Fatal(decls)
	}
}

func TestBodylessDeclarations(t *testing.T) {
	for _, tc := range []struct {
		suffix string
		path   []string
	}{
		{"", nil},
		{" like b::c.F", []string{"c", "F"}},
		{` like "a""b".c::"D  E"."F/G"`, []string{"D  E", "F/G"}},
		{" like c.F", []string{"c", "F"}},
		{" like a.b::c.贈与", []string{"c", "贈与"}},
		{" like a.b::c.交流", []string{"c", "交流"}},
		{" like a.b::c.交流.贈与", []string{"c", "交流", "贈与"}},
	} {
		t.Run(tc.suffix, func(t *testing.T) {
			f, err := Parse(`[[物語]]
define 贈与(贈る者, 受け取る者, 贈り物)` + tc.suffix + `
    #交流
    対象 = 贈り物
    贈与(太郎, 花子, 本)
define 終了()`)
			if err != nil {
				t.Fatal(err)
			}
			es := f.Worlds[0].Realms[0].Themes[0].Entries
			if len(es) != 4 || len(es[0].Children) != 0 || len(es[0].Annotations) != 1 || es[1].ParameterRef != "" || !slices.Equal(es[0].Like.Parts, tc.path) {
				t.Fatal(es)
			}
			b, err := es[0].Bind(es[2].Left.Items[0].Atoms[0])
			if err != nil || b["贈り物"].Name != "本" {
				t.Fatal(b, err)
			}
			tables := f.Tables()
			d := tables.Declarations[tables.Statements[1].SchemaID-1]
			if len(d.Elements) != 3 || (d.Like == nil) != (tc.suffix == "") || (d.Like != nil && !matchesModel(d.Like, es[0].Like.World, es[0].Like.Realm, tc.path[:len(tc.path)-1], tc.path[len(tc.path)-1])) {
				t.Fatal(d)
			}
			last := tables.Declarations[len(tables.Declarations)-1]
			if last.Name != "終了" || last.Elements == nil || len(last.Elements) != 0 {
				t.Fatal(last)
			}
		})
	}
}

func TestInvalidDefineLike(t *testing.T) {
	for _, suffix := range []string{
		"unexpected", "like", "like a.", "like a()", "like a,b", "like a {", "like a { ## comment\n}",
		"like b::c", "like a.b::c", `like b::"c.F"`, "like b::c {\n}",
	} {
		if _, err := Parse("[[T]]\ndefine F() " + suffix); err == nil {
			t.Errorf("accepted suffix %q", suffix)
		}
	}
}

func TestZeroArgumentDefine(t *testing.T) {
	f, err := Parse("[[X]]\ndefine 変化() {\n}\n    変化()\n    F(変化())\n    A=[変化()]=>A'=[変化]=>B\n    変化(A)")
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	decl := entries[0]
	call := entries[1].Left.Items[0].Atoms[0]
	nested := entries[2].Left.Items[0].Atoms[0].Arguments[0]
	if nested.Term == nil {
		t.Fatal("nested call lost its parentheses")
	}
	for _, a := range []Atom{call, nested.Term.Items[0].Atoms[0]} {
		bindings, err := decl.Bind(a)
		if err != nil || len(bindings) != 0 {
			t.Fatalf("zero-argument call: bindings=%v, err=%v", bindings, err)
		}
	}
	ops := entries[3].Relation.Operators
	if !reflect.DeepEqual(ops[0].Label, &Atom{Name: Name{Parts: []string{"変化"}}, Arguments: []Argument{}}) ||
		!isNameLabel(ops[1].Label, "変化") {
		t.Fatalf("call and name labels were not distinguished: %+v", ops)
	}
	if bindings, err := decl.Bind(*ops[0].Label); err != nil || len(bindings) != 0 {
		t.Fatalf("zero-argument label: bindings=%v, err=%v", bindings, err)
	}
	withArg := entries[4].Left.Items[0].Atoms[0]
	if len(withArg.Arguments) != 1 || withArg.Arguments[0].Name != "A" {
		t.Fatalf("unexpected arguments: %+v", withArg)
	}
	for _, a := range []Atom{withArg, {Name: call.Name}} {
		if _, err := decl.Bind(a); err == nil {
			t.Fatalf("unexpected match: %+v", a)
		}
	}
}

func TestTransformationLabelApplication(t *testing.T) {
	f, err := Parse(`[[洞窟の比喩]]
define 拘束解除(道具, 人物) {
    外すもの = 道具
    解放される人物 = 人物
}
    拘束された囚人 =[拘束解除([足の鎖, 首の鎖], 囚人)]=> 解放された囚人
define 解放の記録(X =[拘束解除([足の鎖, 首の鎖], 囚人)]=> Y) {
}
    解放の記録(拘束された囚人 =[拘束解除([足の鎖,首の鎖],囚人)]=> 解放された囚人)
    解放の記録(拘束された囚人 =[拘束解除([足の鎖,首の鎖],別人)]=> 解放された囚人)`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	relation := entries[1].Relation
	if len(relation.Terms) != 2 || len(relation.Operators) != 1 {
		t.Fatalf("expected a single transformation: %+v", relation)
	}
	op := relation.Operators[0]
	if op.Kind != "==>" || op.Label == nil || !slices.Equal(op.Label.Name.Parts, []string{"拘束解除"}) || len(op.Label.Arguments) != 2 {
		t.Fatalf("unexpected transformation label: %+v", op)
	}
	bindings, err := entries[0].Bind(*op.Label)
	if err != nil {
		t.Fatal(err)
	}
	tools := bindings[entries[0].Children[0].ParameterRef].Term
	person := bindings[entries[0].Children[1].ParameterRef].Name
	if tools == nil || !tools.List || len(tools.Items) != 2 || tools.Items[0].Atoms[0].Name.Parts[0] != "足の鎖" || tools.Items[1].Atoms[0].Name.Parts[0] != "首の鎖" || person != "囚人" {
		t.Fatalf("unexpected bindings: %+v", bindings)
	}
	if _, err := entries[2].Bind(entries[3].Left.Items[0].Atoms[0]); err != nil {
		t.Fatalf("matching label application rejected: %v", err)
	}
	if _, err := entries[2].Bind(entries[4].Left.Items[0].Atoms[0]); err == nil {
		t.Fatal("matched a different label argument")
	}
	for _, body := range []string{"A =[F(B,)]=> C", "A =[F(B]=> C", "A -[F(B)]-> C"} {
		if _, err := Parse("[[X]]\n    " + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestDefineNote(t *testing.T) {
	source := "[[物語]]\r\n[登場人物]\r\ndefine 入替(A, B) {\r\n  Aが抜けるメンバー\r\n  Bが加入メンバー\r\n}\r\n    入替([甲, 乙], 丙)"
	file, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Worlds[0].Realms) != 1 {
		t.Fatal("prose started a realm")
	}
	entries := file.Worlds[0].Realms[0].Themes[0].Sections[0].Entries
	if len(entries) != 2 || len(entries[0].Children) != 0 || len(entries[0].Annotations) != 0 {
		t.Fatal("unexpected define or section scope")
	}
	const wantNote = "Aが抜けるメンバー\nBが加入メンバー"
	if entries[0].Description != wantNote {
		t.Fatalf("unexpected definition: %q", entries[0].Description)
	}
	if _, err = entries[0].Bind(entries[1].Left.Items[0].Atoms[0]); err != nil {
		t.Fatal(err)
	}
	tables := file.Tables()
	if len(tables.Statements) != 1 {
		t.Fatalf("expected only the application, got %+v", tables.Statements)
	}
	call := tables.Statements[0]
	decl := tables.Declarations[call.SchemaID-1]
	if decl.Name != "入替" || decl.Note != wantNote || call.Note != "" {
		t.Fatalf("unexpected declaration or application note: %+v %+v", decl, call)
	}
	for _, body := range []string{"define F(A) {\n\"\"\"\n本文\n}", "define F(A) {\n===\n本文\n===\n}", "    A ~> B {\n    \"\"\"\n本文\n\"\"\"\n}"} {
		if _, err := Parse("[[X]]\n" + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestDefineMemberChange(t *testing.T) {
	f, err := Parse(`[[物語]]
define メンバーいれかえ(A, B) {
    抜けるメンバー = A
    加入メンバー = B
    注記 = [A]
    A ~> B {
    旧 ~> 新
 }
}
    序盤==>メンバー加入(B, C)==>中盤==>メンバーいれかえ([B, C], D)==>終盤
    注記 = A`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	decl := entries[0]
	chain := entries[1].Relation
	if len(chain.Terms) != 5 || len(chain.Operators) != 4 || len(decl.Children) != 4 {
		t.Fatal("lost chain or body entries")
	}
	call := chain.Terms[3].Items[0].Atoms[0]
	bindings, err := decl.Bind(call)
	if err != nil {
		t.Fatal(err)
	}
	leaving := bindings[decl.Children[0].ParameterRef].Term
	joining := bindings[decl.Children[1].ParameterRef]
	if leaving == nil || !leaving.List || len(leaving.Items) != 2 || leaving.Items[0].Atoms[0].Name.Parts[0] != "B" || leaving.Items[1].Atoms[0].Name.Parts[0] != "C" || joining.Name != "D" {
		t.Fatalf("unexpected bindings: %+v", bindings)
	}
	syn := decl.Children[2]
	if !reflect.DeepEqual(syn.SynonymPaths, []Name{{Parts: []string{"A"}}}) || syn.Description != "" || syn.ParameterRef != "" ||
		len(decl.Children[3].Children) != 1 || entries[2].Description != "A" || entries[2].ParameterRef != "" {
		t.Fatal("incorrect body scope")
	}
}

func TestBoundArgumentUncertainty(t *testing.T) {
	f, err := Parse(`[[T]]
define F(X, Y, U -> V)
    F(G()?, A?, G()? -> A?)
    F(?G(), ?A, ?G() -> ?A)
    F(A + B?, A?, A + B? -> A?)
    F(?(A -> B), ?A, ?(A -> B) -> ?A)`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	for i, want := range []Uncertainty{Uncertain, Prediction, Uncertain, Prediction} {
		call := es[i+1]
		b, err := es[0].Bind(call.Left.Items[0].Atoms[0])
		if err != nil || !reflect.DeepEqual(b["X"], b["U"]) || !reflect.DeepEqual(b["Y"], b["V"]) {
			t.Fatalf("line %d: direct and relation bindings differ: %+v, %v", call.Position.Line, b, err)
		}
		x, y := b["X"], b["Y"]
		if x.Term == nil || x.Uncertainty != NoUncertainty || x.Term.Items[0].Uncertainty != want ||
			y.Name != "A" || y.Term != nil || y.Uncertainty != want {
			t.Errorf("line %d: unexpected markers: %+v, %+v", call.Position.Line, x, y)
		}
	}
}

func TestQualifiedNameArguments(t *testing.T) {
	f, err := Parse(`[[T]]
define F(X, Y -> Z)
    F(R::T, R::T? -> B)`)
	if err != nil {
		t.Fatal(err)
	}
	es := f.Worlds[0].Realms[0].Themes[0].Entries
	b, err := es[0].Bind(es[1].Left.Items[0].Atoms[0])
	if err != nil {
		t.Fatal(err)
	}
	x, y := b["X"].Term, b["Y"].Term
	if x == nil || y == nil || x.Items[0].Uncertainty != NoUncertainty || y.Items[0].Uncertainty != Uncertain ||
		x.Items[0].Atoms[0].Name.Realm != "R" || y.Items[0].Atoms[0].Name.Realm != "R" {
		t.Fatalf("unexpected qualified arguments: %+v, %+v", x, y)
	}
}

func TestUncertaintyInFormalParameters(t *testing.T) {
	for _, param := range []string{"A?", "?A", "G()?", "?G()", "A + B?", "A? -> B"} {
		if _, err := Parse("[[T]]\ndefine F(" + param + ")"); err == nil {
			t.Errorf("accepted marked formal parameter %s", param)
		}
	}
}

func TestDefineArgumentPatterns(t *testing.T) {
	f, err := Parse(`[[X]]
[例]
@id(例)
define F(X => Y, Z = ["本文, )"], W) {
    X -> W
}
    F(国 => [船, 家], (注 = ["本文, )"]), 羅針盤)
    F(国 > 船, (注 = ["本文, )"]), 羅針盤)
    F(国 => 船, (注 = [別]), 羅針盤)
    F(国 => 船, 羅針盤)
    G(国 => 船, (注 = ["本文, )"]), 羅針盤)`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Sections[0].Entries
	d := entries[0]
	bindings, err := d.Bind(entries[1].Left.Items[0].Atoms[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Metadata) != 1 || len(bindings) != 4 || bindings["X"].Name != "国" || bindings["Y"].Term == nil || len(bindings["Y"].Term.Items) != 2 || bindings["Z"].Name != "注" || bindings["W"].Name != "羅針盤" {
		t.Fatalf("unexpected pattern bindings: %+v", bindings)
	}
	for _, entry := range entries[2:] {
		if _, err := d.Bind(entry.Left.Items[0].Atoms[0]); err == nil {
			t.Error("matched incompatible call")
		}
	}
}

func TestMixedChainPattern(t *testing.T) {
	f, err := Parse(`[[T]]
define F(X => Y > Z) {
}
    F(A => B > C)
    F(A => B -> C)`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	b, err := entries[0].Bind(entries[1].Left.Items[0].Atoms[0])
	if err != nil || b["X"].Name != "A" || b["Y"].Name != "B" || b["Z"].Name != "C" {
		t.Fatal(b, err)
	}
	if _, err := entries[0].Bind(entries[2].Left.Items[0].Atoms[0]); err == nil {
		t.Error("matched a different second operator")
	}
}

func TestInvalidDefine(t *testing.T) {
	for _, body := range []string{"define F(,) {\n}", "define F(A,A) {\n}", "define F(X => [Y]) {\n}", "define F(A) {\n    A -> B", "define F(A) {\ndefine G(B) {\n}\n}", "    F(A = text,B)", "    F(A => B > [C])", "    F([A,B],)"} {
		if _, err := Parse("[[X]]\n" + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func matchesModel(got *ModelReference, world, realm string, parts []string, name string) bool {
	return reflect.DeepEqual(got, &ModelReference{World: world, Realm: realm, Parts: parts, Name: name})
}
func modelName(ref *ModelReference) string {
	if ref == nil {
		return ""
	}
	return ref.Name
}
