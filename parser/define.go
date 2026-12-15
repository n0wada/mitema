package mitema

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

func plainName(t Term) string {
	if t.List || len(t.Items) != 1 || t.Items[0].Uncertain || len(t.Items[0].Atoms) != 1 {
		return ""
	}
	a := t.Items[0].Atoms[0]
	if a.Arguments != nil || len(a.Name.Parts) != 1 {
		return ""
	}
	return a.Name.Parts[0]
}

func termArgument(t Term) Argument {
	if n := plainName(t); n != "" {
		return Argument{Name: n, Emphasis: t.Items[0].Atoms[0].Emphasis}
	}
	return Argument{Term: &t}
}

func (p *parser) argument() (Argument, error) {
	left, err := p.term(!p.startsList())
	if err != nil {
		return Argument{}, err
	}
	if !left.List && left.Items[0].Uncertain {
		return p.directArgument(left)
	}
	if isOp(p.tok.syntax()) || p.tok.syntax() == "not" {
		r, err := p.relation(left, false)
		return Argument{Relation: &r}, err
	}
	if p.tok.syntax() == "=" {
		if err := p.skipSpace(); err != nil {
			return Argument{}, err
		}
		if !strings.HasPrefix(p.src[p.off:], "\"") {
			return Argument{}, p.errorf("引数の定義式には引用した同義語が必要です")
		}
		path, err := p.quotedPath()
		if err != nil {
			return Argument{}, err
		}
		desc, err := p.synonymText(path)
		if err != nil {
			return Argument{}, err
		}
		return Argument{Definition: &ArgumentDefinition{Left: left, Description: desc, SynonymPath: path}}, p.next()
	}
	return p.directArgument(left)
}

func (p *parser) directArgument(left Term) (Argument, error) {
	if !left.List && left.Items[0].Uncertain {
		if len(left.Items[0].Atoms) > 1 || left.Items[0].Atoms[0].Arguments != nil || left.Items[0].Atoms[0].Nominal != nil {
			return Argument{Term: &left, Uncertain: true}, nil
		}
		atom := left.Items[0].Atoms[0]
		if len(atom.Name.Parts) != 1 {
			return Argument{}, p.errorf("引数の ? は名前に付けてください")
		}
		return Argument{Name: atom.Name.Parts[0], Uncertain: true, Emphasis: atom.Emphasis}, nil
	}
	if !left.List && left.Items[0].Unknown {
		return Argument{}, p.errorf("不明の定数を直接の引数にはできません")
	}
	return termArgument(left), nil
}

// Recognize a declaration without reserving the ordinary name in define(A).
func (p *parser) defineStart() bool {
	if p.tok.syntax() != "define" {
		return false
	}
	look := *p
	if look.next() != nil {
		return false
	}
	_, err := look.name()
	return err == nil && look.tok.syntax() == "("
}

func (p *parser) declaration() (Entry, error) {
	e := Entry{Kind: "define", Position: p.tok.pos}
	if err := p.next(); err != nil {
		return e, err
	}
	sig, err := p.atom()
	if err != nil {
		return e, err
	}
	names := make(map[string]bool)
	for _, arg := range sig.Arguments {
		var params []string
		switch {
		case arg.Relation != nil:
			for _, t := range arg.Relation.Terms {
				params = append(params, plainName(t))
			}
		case arg.Definition != nil:
			params = []string{plainName(arg.Definition.Left)}
		case !arg.Uncertain:
			params = []string{arg.Name}
		default:
			return e, p.errorf("仮引数に ? は付けられません")
		}
		for _, n := range params {
			if n == "" {
				return e, p.errorf("見出しの仮引数には名前が必要です")
			}
			if names[n] {
				return e, p.errorf("仮引数 %q が重複しています", n)
			}
			names[n] = true
		}
	}
	e.Signature = &sig
	p.parameters = names
	return e, p.expect("{")
}

// Bind matches a parsed application against this declaration. The returned
// bindings apply to every statement in Children for this invocation.
func (e Entry) Bind(call Atom) (map[string]Argument, error) {
	sig := e.Signature
	if e.Kind != "define" || sig == nil || !slices.Equal(sig.Name.Parts, call.Name.Parts) {
		return nil, fmt.Errorf("呼び出し名と定義名が一致しません")
	}
	if call.Arguments == nil {
		return nil, fmt.Errorf("呼び出しには丸括弧が必要です")
	}
	if len(sig.Arguments) != len(call.Arguments) {
		return nil, fmt.Errorf("引数の個数が一致しません")
	}
	bindings := make(map[string]Argument)
	for i, formal := range sig.Arguments {
		actual := call.Arguments[i]
		switch {
		case formal.Relation != nil:
			r := actual.Relation
			if r == nil || len(r.Terms) != len(formal.Relation.Terms) || !reflect.DeepEqual(r.Operators, formal.Relation.Operators) {
				return nil, fmt.Errorf("第%d引数の関係が見出しと一致しません", i+1)
			}
			for j, t := range formal.Relation.Terms {
				bindings[plainName(t)] = termArgument(r.Terms[j])
			}
		case formal.Definition != nil:
			d := actual.Definition
			if d == nil || !slices.Equal(d.SynonymPath.Parts, formal.Definition.SynonymPath.Parts) {
				return nil, fmt.Errorf("第%d引数の定義が見出しと一致しません", i+1)
			}
			bindings[plainName(formal.Definition.Left)] = termArgument(d.Left)
		default:
			bindings[formal.Name] = actual
		}
	}
	return bindings, nil
}
