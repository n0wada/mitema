package mitema

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

func plainName(t Term) string {
	if t.List || len(t.Items) != 1 || t.Items[0].Uncertainty != NoUncertainty || len(t.Items[0].Atoms) != 1 {
		return ""
	}
	a := t.Items[0].Atoms[0]
	if a.Arguments != nil || !a.Name.simple() {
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

// A direct '=' names a call argument. In a signature or an extra pair
// of parentheses it introduces a synonym pattern instead.
func (p *parser) argument(formal bool) (Argument, error) {
	if formal {
		return p.argumentValue(true)
	}
	look := *p
	key, err := look.name()
	if err != nil || look.skipBreaks() != nil || !look.keywordEquals() {
		return p.argumentValue(false)
	}
	*p = look
	if p.tok.syntax() == "=[" {
		p.tok.text = "["
	} else {
		if err := p.next(); err != nil {
			return Argument{}, err
		}
		if err := p.skipBreaks(); err != nil {
			return Argument{}, err
		}
	}
	a, err := p.argumentValue(false)
	a.Keyword = key
	return a, err
}

// A compact list assignment and a labelled transformation both start with "=[".
func (p parser) keywordEquals() bool {
	if p.tok.syntax() != "=[" {
		return p.tok.syntax() == "="
	}
	depth := 1
	for depth > 0 {
		if p.scan() != nil || p.tok.kind == "eof" {
			return true
		}
		switch p.tok.syntax() {
		case "[", "=[", "-[":
			depth++
		case "]":
			depth--
		}
	}
	return !strings.HasPrefix(p.src[p.off:], "=>")
}

func (p parser) wrappedDefinition() bool {
	if p.tok.syntax() != "(" {
		return false
	}
	depth := 1
	for depth > 0 {
		if p.scan() != nil || p.tok.kind == "eof" {
			return false
		}
		switch p.tok.syntax() {
		case "(":
			depth++
		case ")":
			depth--
		case "=", "=[":
			if depth == 1 {
				return p.startsDefinition()
			}
		}
	}
	return false
}

func (p *parser) argumentValue(pattern bool) (Argument, error) {
	if !pattern && p.wrappedDefinition() {
		if err := p.next(); err != nil {
			return Argument{}, err
		}
		if err := p.skipBreaks(); err != nil {
			return Argument{}, err
		}
		a, err := p.argumentValue(true)
		if err != nil {
			return Argument{}, err
		}
		if err = p.skipBreaks(); err != nil {
			return Argument{}, err
		}
		return a, p.expect(")")
	}
	left, err := p.term(false)
	if err != nil {
		return Argument{}, err
	}
	if p.tok.kind == "nl" {
		if err := p.skipBreaks(); err != nil {
			return Argument{}, err
		}
		if !p.startsDefinition() {
			return p.directArgument(left)
		}
	}
	if pattern && p.startsDefinition() {
		if left.hasUncertainItem() {
			return Argument{}, p.errorf("定義の左辺に ? は付けられません")
		}
		paths, annotations, err := p.synonymList()
		if err != nil {
			return Argument{}, err
		}
		desc, path := singleSynonym(paths)
		return Argument{Definition: &ArgumentDefinition{
			Left: left, Description: desc, SynonymPath: path,
			SynonymPaths: paths, SynonymAnnotations: annotations,
		}}, nil
	}
	if isOp(p.tok.syntax()) {
		r, err := p.relation(left, argumentRelation)
		return Argument{Relation: &r}, err
	}
	return p.directArgument(left)
}

func (p *parser) directArgument(left Term) (Argument, error) {
	if left.List && left.hasUncertainItem() {
		return Argument{}, p.errorf("直接の引数のリスト内に ? は付けられません")
	}
	if !left.List && left.Items[0].Uncertainty != NoUncertainty {
		if len(left.Items[0].Atoms) > 1 || left.Items[0].Atoms[0].Arguments != nil || len(left.Items[0].Atoms[0].Name.Parts) == 0 {
			return Argument{Term: &left, Uncertainty: left.Items[0].Uncertainty}, nil
		}
		atom := left.Items[0].Atoms[0]
		if !atom.Name.simple() {
			return Argument{}, p.errorf("引数の ? は名前に付けてください")
		}
		return Argument{Name: atom.Name.Parts[0], Uncertainty: left.Items[0].Uncertainty, Emphasis: atom.Emphasis}, nil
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
	sig, err := p.parseAtom(true)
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
		case arg.Uncertainty == NoUncertainty:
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
	if p.tok.syntax() == "like" {
		if err := p.next(); err != nil {
			return e, err
		}
		e.Like, err = p.path()
		if err != nil {
			return e, err
		}
		if e.Like.Realm != "" && len(e.Like.Parts) < 2 {
			return e, p.errorf("like の :: の後にはテーマ名とスキーマ名が必要です")
		}
	}
	if p.tok.syntax() == "{" {
		p.parameters = names
	}
	return e, nil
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
	for i, actual := range call.Arguments {
		formal := sig.Arguments[i]
		if actual.Keyword != "" {
			j := slices.IndexFunc(sig.Arguments, func(a Argument) bool { return a.Name == actual.Keyword })
			if j < 0 {
				return nil, fmt.Errorf("キーワード %q に対応する仮引数がありません", actual.Keyword)
			}
			if _, used := bindings[actual.Keyword]; used {
				return nil, fmt.Errorf("仮引数 %q が重複しています", actual.Keyword)
			}
			formal = sig.Arguments[j]
			actual.Keyword = ""
		}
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
			if d == nil || !slices.EqualFunc(d.SynonymPaths, formal.Definition.SynonymPaths, func(a, b Name) bool {
				return a.World == b.World && a.Realm == b.Realm && slices.Equal(a.Parts, b.Parts)
			}) {
				return nil, fmt.Errorf("第%d引数の定義が見出しと一致しません", i+1)
			}
			bindings[plainName(formal.Definition.Left)] = termArgument(d.Left)
		default:
			bindings[formal.Name] = actual
		}
	}
	return bindings, nil
}
