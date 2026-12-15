package mitema

import "fmt"

// Each binding extends the environment seen by subsequent statements.
// Earlier statements keep their original environment, including on rebinding.
type binding struct {
	name     string
	relation *Relation
	previous *binding
}

// LookupBinding returns the relation bound to name just before this statement,
// or nil if the name is unbound. The syntax tree retains the original names.
func (e *Entry) LookupBinding(name string) *Relation {
	for b := e.bindings; b != nil; b = b.previous {
		if b.name == name {
			return b.relation
		}
	}
	return nil
}

func (f *File) linkBindings() {
	type scope struct{ top, section, view string }
	env := make(map[scope]*binding)
	var visit func([]Entry, scope)
	visit = func(entries []Entry, s scope) {
		for i := range entries {
			e := &entries[i]
			e.bindings = env[s]
			switch e.Kind {
			case "binding":
				env[s] = &binding{plainName(e.Left), e.RightRelation, e.bindings}
			case "view":
				visit(e.Children, scope{s.top, s.section, plainName(e.Left)})
			case "define":
				// A declaration has its own local names.
				visit(e.Children, scope{})
				delete(env, scope{})
			case "mapping":
				visit(e.Children, s)
			}
		}
	}
	for _, d := range f.Documents {
		for _, t := range d.Tops {
			visit(t.Entries, scope{top: t.Name})
			for _, sec := range t.Sections {
				// Distinguish [a.b] from ["a.b"] even when headings reopen.
				visit(sec.Entries, scope{top: t.Name, section: fmt.Sprintf("%q", sec.Path.Parts)})
			}
		}
	}
}
