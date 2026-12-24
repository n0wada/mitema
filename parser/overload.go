package mitema

import (
	"fmt"
	"reflect"
	"slices"
)

// Formal names are part of the public signature. Ignore presentation
// details on parameters and synonym lists, just as Bind does.
func sameSignature(a, b *Atom) bool {
	return slices.EqualFunc(a.Arguments, b.Arguments, func(x, y Argument) bool {
		switch {
		case x.Relation != nil && y.Relation != nil:
			return reflect.DeepEqual(x.Relation.Operators, y.Relation.Operators) &&
				slices.EqualFunc(x.Relation.Terms, y.Relation.Terms, func(l, r Term) bool { return plainName(l) == plainName(r) })
		case x.Definition != nil && y.Definition != nil:
			return plainName(x.Definition.Left) == plainName(y.Definition.Left) &&
				reflect.DeepEqual(x.Definition.SynonymPaths, y.Definition.SynonymPaths)
		default:
			return x.Name != "" && x.Name == y.Name
		}
	})
}

// Both signatures match the same call. A strict superset of constrained
// positions wins. Patterns at unrelated positions are incomparable.
func moreSpecific(a, b *Atom) bool {
	strict := false
	for i, x := range a.Arguments {
		y := b.Arguments[i]
		if x.Name != "" && y.Name == "" {
			return false
		}
		if x.Name == "" && y.Name != "" {
			strict = true
		}
	}
	return strict
}

func resolve(refs []declarationRef, call Atom) (*Entry, error) {
	var best []*Entry
	for _, ref := range refs {
		e := ref.entry
		if _, err := e.Bind(call); err != nil {
			continue
		}
		if slices.ContainsFunc(best, func(old *Entry) bool { return moreSpecific(old.Signature, e.Signature) }) {
			continue
		}
		best = slices.DeleteFunc(best, func(old *Entry) bool { return moreSpecific(e.Signature, old.Signature) })
		best = append(best, e)
	}
	switch len(best) {
	case 0:
		return nil, fmt.Errorf("適用に一致する宣言がありません")
	case 1:
		return best[0], nil
	default:
		return nil, fmt.Errorf("適用先の宣言が一意に決まりません")
	}
}

// Resolve selects the unique most specific declaration in the opened realm
// or, for an unqualified call, this scope’s world and realm. Use Entry.Bind on the result to obtain the parameter values.
func (s Scope) Resolve(call Atom, files ...*File) (*Entry, error) {
	if !call.Name.callable() || call.Arguments == nil {
		return nil, fmt.Errorf("名前の適用が必要です")
	}
	return resolve(lastDeclarations(files)[schemaKey{world: s.World, realm: s.Realm}.target(call.Name)], call)
}
