package mitema

import "testing"

func TestZeroArgumentDefine(t *testing.T) {
	f, err := Parse("[[X]]\ndefine 変化() {\n}\n変化()\nF(変化())\nA=[変化()]=>A'=[変化]=>B\nA |> 変化()")
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Documents[0].Tops[0].Entries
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
	if ops[0].Label != "変化" || !ops[0].LabelCall || ops[1].Label != "変化" || ops[1].LabelCall {
		t.Fatalf("unexpected labels: %+v", ops)
	}
	piped := entries[4].Left.Items[0].Atoms[0]
	if len(piped.Arguments) != 1 || piped.Arguments[0].Name != "A" {
		t.Fatalf("unexpected pipe arguments: %+v", piped)
	}
	for _, a := range []Atom{piped, {Name: call.Name}} {
		if _, err := decl.Bind(a); err == nil {
			t.Fatalf("unexpected match: %+v", a)
		}
	}
}

func TestDefineDocComment(t *testing.T) {
	raw := "  Aが抜けるメンバー\r\n  Bが加入メンバー\r\n===\r\n} # 本文\r\n"
	source := "[[物語]]\r\n[登場人物]\r\ndefine 入替(A, B) {\r\n  \"\"\"\r\n" + raw + "  \"\"\"\r\n}\r\n入替([甲, 乙], 丙)"
	file, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Documents) != 1 || file.Documents[0].Header != nil {
		t.Fatal("comment started a document")
	}
	entries := file.Documents[0].Tops[0].Sections[0].Entries
	if len(entries) != 2 || len(entries[0].Children) != 0 || len(entries[0].DocComments) != 1 {
		t.Fatal("unexpected define or section scope")
	}
	note := entries[0].DocComments[0]
	if note.Text != raw || note.Position.Line != 4 {
		t.Fatalf("unexpected comment: %+v", note)
	}
	if _, err = entries[0].Bind(entries[1].Left.Items[0].Atoms[0]); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"define F(A) {\n\"\"\"\n本文\n}", "define F(A) {\n===\n本文\n===\n}", "view V {\n\"\"\"\n本文\n\"\"\"\n}"} {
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
 注記 = "A"
 A map B {
  旧 -> 新
 }
}
序盤==>メンバー加入(B, C)==>中盤==>メンバーいれかえ([B, C], D)==>終盤
注記 = A`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Documents[0].Tops[0].Entries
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
	if decl.Children[2].Description != "A" || decl.Children[2].ParameterRef != "" || len(decl.Children[3].Children) != 1 || entries[2].Description != "A" || entries[2].ParameterRef != "" {
		t.Fatal("incorrect body scope")
	}
}

func TestDefineArgumentPatterns(t *testing.T) {
	f, err := Parse(`[[X]]
[例]
@id(例)
define F(X => Y, Z = "本文, )", W) {
 X -> W
}
F(国 => [船, 家], 注 = "本文, )", 羅針盤)
F(国 > 船, 注 = "本文, )", 羅針盤)
F(国 => 船, 注 = "別", 羅針盤)
F(国 => 船, 羅針盤)
G(国 => 船, 注 = "本文, )", 羅針盤)`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Documents[0].Tops[0].Sections[0].Entries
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

func TestInvalidDefine(t *testing.T) {
	for _, body := range []string{"define F(,) {\n}", "define F(A,A) {\n}", "define F(X => [Y]) {\n}", "define F(A) {\nA -> B", "define F(A) {\nview V {\n}\n}", "F(A = text,B)", "F(A => B > C)", "F([A,B],)"} {
		if _, err := Parse("[[X]]\n" + body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}
