package mitema

import (
	"slices"
	"strings"
)

// Tables is the section 9 projection of a parsed file. IDs are local to this projection.
type Tables struct {
	Declarations []Declaration
	Statements   []Statement
}

type Annotations struct {
	Tags []string
	Note string
}
type Row struct {
	ID       int
	Metadata []Metadata
	Annotations
}

// TopLevel marks a hierarchy level that does not apply to a Declaration row.
const TopLevel = "__top_level__"

type DeclarationScope struct {
	World, Realm, Theme string
	Section             []string
}

// ScopeName encodes a literal name for comparisons with the world, realm and theme columns.
func ScopeName(name string) string {
	if strings.HasPrefix(name, TopLevel) {
		return TopLevel + name
	}
	return name
}

func rootScope() DeclarationScope {
	return DeclarationScope{World: TopLevel, Realm: TopLevel, Theme: TopLevel, Section: []string{}}
}

type Declaration struct {
	Opens []Open // References declared on this realm, in input order.
	DeclarationScope
	Kind string // builtin, world, realm, theme, section or schema.
	Row
	Elements []Element
	Name     string
	Like     *ModelReference
}
type Statement struct {
	View     string
	SchemaID int // Applied schema.
	OwnerID  int // Owning theme, section or declaration.
	Row
	Emphasis Emphasis
	Elements []Element
}

// Path is a qualified term reference. Parts preserves the component boundaries.
type Path struct {
	World string   `json:"world"`
	Realm string   `json:"realm"`
	Parts []string `json:"parts"`
}

// ElementOperator is an operator in a projected relation.
type ElementOperator struct {
	Kind  string
	Label any // nil, a string, or an application *Element.
}

type Element struct {
	Keyword             string `json:",omitempty"`
	StatementID         int    // Target row for type "statement".
	SchemaID            int
	Type, Value, Schema string
	Path                *Path
	Elements            []Element
	Operators           []ElementOperator
	Emphasis            Emphasis
	Uncertainty         Uncertainty
	Annotations
}

func annotationsOf(a []Annotation) (n Annotations) {
	var lines []string
	for _, v := range a {
		n.Tags = append(n.Tags, v.Tags...)
		if v.HasComment || v.Text != "" || len(v.Tags) == 0 {
			lines = append(lines, v.Text)
		}
	}
	n.Note = strings.Join(lines, "\n")
	return
}

var builtins = []struct{ op, roles, note string }{
	{"=", "対象 説明", "同義関係または説明を表す。"},
	{":", "全体 部分", "右辺が左辺の構成要素である。"},
	{">", "上位語 下位語", "右辺は左辺の下位語である。"},
	{":>", "対象 具体例", "右辺を左辺の具体例として挙げる。"},
	{"<>", "対象1 対象2", "二つの項の意味が対立する。"},
	{"~", "対象1 対象2", "二つの項が似ている。"},
	{"~>", "対応元 対応先 対応内訳", "左辺を右辺に対応づける。対応内訳は省略できる。"},
	{"|", "同等下位語群", "共通の上位語を明示せずに同等下位語を並べる。"},
	{"->", "連想元 連想先", "左辺から右辺を連想する。"},
	{"=>", "象徴するもの 象徴されるもの", "左辺が右辺の概念を象徴する。"},
	{":=", "対象 属性", "対象に属性や機能を付与する。"},
	{"-->", "始点 終点", "関係図で項どうしを結ぶ。ラベルは任意。"},
	{"==>", "変化前 変化後", "左辺が右辺に変化する。ラベルは任意。"},
	{"+", "対象 要素", "要素を加えて一つの項を作る。"},
	{"-", "対象 要素", "指定した要素を欠いた項を作る。"},
	{"Chain", "辺群", "連鎖を構成する関係文を左から順に参照する。"},
	{"x->", "連想元 連想先", "左辺から右辺を連想しない。"},
	{"x=>", "象徴するもの 象徴されるもの", "左辺は右辺の概念を象徴しない。"},
	{"x-->", "始点 終点", "項どうしの関係を否定する。ラベルは任意。"},
	{"x==>", "変化前 変化後", "左辺は右辺に変化しない。ラベルは任意。"},
	{"||", "左 右", "左右の内容を順に併記する。"},
	{"Text", "本文", "地の文の一段落を表す。"},
}

type tableBuilder struct {
	owner     int
	local     map[applicationKey]int
	decls     declarations
	namespace schemaKey
	builtin   map[string]int
	Tables
	scope  DeclarationScope
	id     int
	params map[string]bool
}

// Tables retains the syntax tree and its source order. Treat shared slices as read-only.
func (f *File) Tables() Tables {
	return projectTables(f)
}

// BuildTables validates and projects parsed files together, numbering rows once.
func BuildTables(files ...*File) (Tables, error) {
	if err := ValidateHeadings(files...); err != nil {
		return Tables{}, err
	}
	return projectTables(files...), nil
}

func projectTables(files ...*File) Tables {
	b := tableBuilder{builtin: make(map[string]int)}
	for _, v := range builtins {
		s := Declaration{DeclarationScope: rootScope(), Kind: "builtin", Name: v.op}
		s.Note = v.note
		s.ID = len(b.Declarations) + 1
		b.builtin[v.op] = s.ID
		for _, role := range strings.Fields(v.roles) {
			s.Elements = append(s.Elements, Element{Type: "parameter", Value: role})
		}
		b.Declarations = append(b.Declarations, s)
	}
	index := make(map[headingKey]int)
	type namespaceKey struct{ kind, world, realm string }
	namespaces := make(map[namespaceKey]int)
	addNamespace := func(kind, world, realm, name string, annotations []Annotation, opens []Open) {
		key := namespaceKey{kind, world, realm}
		i, exists := namespaces[key]
		if !exists {
			scope := rootScope()
			scope.World = ScopeName(world)
			if kind == "realm" {
				scope.Realm = ScopeName(realm)
			}
			i = len(b.Declarations)
			namespaces[key] = i
			b.Declarations = append(b.Declarations, Declaration{
				Row: Row{ID: i + 1}, DeclarationScope: scope,
				Kind: kind, Name: name, Elements: []Element{},
			})
		}
		b.Declarations[i].Opens = append(b.Declarations[i].Opens, opens...)
		row := &b.Declarations[i]
		a := annotationsOf(annotations)
		row.Tags = append(row.Tags, a.Tags...)
		if a.Note != "" {
			if row.Note != "" {
				row.Note += "\n\n"
			}
			row.Note += a.Note
		}
	}
	owners := descriptionOwners(files)
	decls := lastDeclarations(files)
	b.local = make(map[applicationKey]int)
	b.decls = decls
	for fileIndex, f := range files {
		// A world or realm can exist without any headings.
		for _, world := range f.Worlds {
			addNamespace("world", world.Name, "", world.Name, world.Annotations, nil)
			for _, realm := range world.Realms {
				addNamespace("realm", world.Name, realm.Name, realm.Name, realm.Annotations, realm.Opens)
			}
		}
		emitHeading := func(h heading) error {
			b.namespace = schemaKey{world: h.key.world, realm: h.key.realm}
			b.scope = rootScope()
			b.scope.World = ScopeName(h.key.world)
			b.scope.Realm = ScopeName(h.key.realm)
			b.scope.Theme = ScopeName(h.key.theme)
			if len(h.path) > 0 {
				b.scope.Section = h.path
			}
			i, exists := index[h.key]
			if !exists {
				i = len(b.Declarations)
				index[h.key] = i
				kind, name := "theme", h.key.theme
				if len(h.path) > 0 {
					kind, name = "section", h.path[len(h.path)-1]
				}
				b.Declarations = append(b.Declarations, Declaration{DeclarationScope: b.scope, Kind: kind, Name: name, Elements: []Element{}})
				b.Declarations[i].ID = i + 1
			}
			// Keep first appearance order even if a later heading carries the notes.
			if !exists || h.hasInfo() {
				row := &b.Declarations[i]
				row.Metadata = h.meta
				row.Annotations = annotationsOf(h.annotations)
			}
			b.owner = i + 1
			for i := range h.entries {
				if decls.superseded(h.key.world, h.key.realm, fileIndex, &h.entries[i]) {
					continue
				}
				e := h.entries[i]
				if owners != nil && isDescription(e) && owners[h.descriptionKey(e)] != fileIndex {
					continue
				}
				b.emit(h.entries[i : i+1])
			}
			return nil
		}
		// Namespace declarations are shared, but their paragraphs occur in
		// source order, interleaved with the contents of individual realms.
		for _, world := range f.Worlds {
			b.owner = namespaces[namespaceKey{"world", world.Name, ""}] + 1
			b.emit(world.Entries)
			for _, realm := range world.Realms {
				b.owner = namespaces[namespaceKey{"realm", world.Name, realm.Name}] + 1
				b.emit(realm.Entries)
				realm.walkHeadings(world.Name, emitHeading)
			}
		}
	}
	return b.Tables
}

// Calls and their selected declaration share an ID even for forward references.
type applicationKey struct {
	schemaKey
	signature *Atom // nil for unresolved calls of this name
}

func (b *tableBuilder) schemaID(a Atom, declaration *Atom) int {
	if b.local == nil {
		return 0 // Structural keys for descriptions do not allocate schema IDs.
	}
	name := a.Name.Parts[0]
	k := b.namespace.target(a.Name)
	if declaration == nil {
		if e, err := resolve(b.decls[k], a); err == nil {
			declaration = e.Signature
		}
	}
	key := applicationKey{k, declaration}
	if id := b.local[key]; id != 0 {
		return id
	}
	id := len(b.Declarations) + 1
	b.local[key] = id
	scope := rootScope()
	scope.World, scope.Realm = ScopeName(k.world), ScopeName(k.realm)
	b.Declarations = append(b.Declarations, Declaration{Row: Row{ID: id}, DeclarationScope: scope, Kind: "schema", Name: name, Elements: []Element{}})
	return id
}

// ModelReference records the prototype of a schema. Parts holds the theme and
// sections, or an empty slice when the location is unknown or ambiguous.
type ModelReference struct {
	World string   `json:"world"`
	Realm string   `json:"realm"`
	Parts []string `json:"parts"`
	Name  string   `json:"name"`
}

func (b *tableBuilder) modelReference(n Name) *ModelReference {
	if len(n.Parts) == 0 {
		return nil
	}
	last := len(n.Parts) - 1
	key := b.namespace.target(n)
	key.name = n.Parts[last]
	model := &ModelReference{World: key.world, Realm: key.realm, Parts: []string{}, Name: key.name}
	if last > 0 {
		model.Parts = n.Parts[:last:last]
		return model
	}
	// A bare model name carries no arguments to select an overload.
	refs := b.decls[key]
	if len(refs) == 0 {
		return model
	}
	first := refs[0]
	for _, ref := range refs[1:] {
		if ref.theme != first.theme || !slices.Equal(ref.section, first.section) {
			return model
		}
	}
	model.Parts = append([]string{first.theme}, first.section...)
	return model
}

func (b *tableBuilder) path(n Name) *Path {
	k := b.namespace.target(n)
	return &Path{World: k.world, Realm: k.realm, Parts: n.Parts}
}

func (b *tableBuilder) name(n Name) Element {
	if !n.simple() {
		return Element{Type: "path", Path: b.path(n)}
	}
	v := n.Parts[0]
	if b.params[v] {
		return Element{Type: "parameter", Value: v}
	}
	return Element{Type: "name", Value: v}
}
func (b *tableBuilder) atom(a Atom) Element {
	var e Element
	switch {
	case a.Resource != "":
		e = Element{Type: "resource", Value: a.Resource}
	case a.Group != nil:
		e = b.item(*a.Group)
	case a.RelationTerm != nil:
		e = Element{Type: "relation_term", Elements: []Element{b.relation(a.RelationTerm)}}
	case a.Arguments != nil:
		e = Element{Type: "application", Schema: a.Name.Parts[0], SchemaID: b.schemaID(a, nil), Elements: b.args(a.Arguments)}
		// Structural description keys have no schema IDs to distinguish namespaces.
		if b.local == nil && a.Name.Realm != "" {
			e.Path = b.path(a.Name)
		}
	default:
		e = b.name(a.Name)
	}
	if a.Emphasis != 0 {
		e.Emphasis = a.Emphasis
	}
	return e
}
func (b *tableBuilder) item(i Item) Element {
	var e Element
	switch {
	case i.Unknown:
		e.Type = "unknown"
	default:
		// Groups recurse through atom before the outer operation is applied.
		e = b.atom(i.Atoms[0])
		for _, a := range i.Atoms[1:] {
			op := "+"
			if a.Absent {
				op = "-"
			}
			e = Element{
				Type: "application", Schema: op, SchemaID: b.builtin[op],
				Elements: []Element{e, b.atom(a)},
			}
		}
	}
	e.Uncertainty = i.Uncertainty
	if i.Emphasis != 0 {
		e.Emphasis = i.Emphasis
	}
	e.Annotations = annotationsOf(i.Annotations)
	return e
}
func (b *tableBuilder) term(t Term) Element {
	if !t.List {
		return b.item(t.Items[0])
	}
	e := Element{Type: "list", Emphasis: t.Emphasis}
	for _, i := range t.Items {
		e.Elements = append(e.Elements, b.item(i))
	}
	return e
}
func (b *tableBuilder) relation(r *Relation) Element {
	e := Element{Type: "relation", Operators: make([]ElementOperator, len(r.Operators)), Schema: r.Operators[0].Kind}
	e.SchemaID = b.builtin[e.Schema]
	for i, op := range r.Operators {
		projected := &e.Operators[i]
		projected.Kind = op.Kind
		if op.LabelApplication != nil {
			call := b.atom(*op.LabelApplication)
			projected.Label = &call
		} else if op.Label != "" {
			projected.Label = op.Label
		}
	}
	for _, t := range r.Terms {
		e.Elements = append(e.Elements, b.term(t))
	}
	return e
}
func (b *tableBuilder) synonyms(paths []Name, annotations [][]Annotation) Element {
	literal := tableBuilder{namespace: b.namespace}
	e := Element{Type: "list"}
	for i, n := range paths {
		item := literal.name(n)
		if i < len(annotations) {
			item.Annotations = annotationsOf(annotations[i])
		}
		e.Elements = append(e.Elements, item)
	}
	return e
}
func (b *tableBuilder) args(args []Argument) (out []Element) {
	for _, a := range args {
		var e Element
		switch {
		case a.Relation != nil:
			e = b.relation(a.Relation)
		case a.Definition != nil:
			d := a.Definition
			right := Element{Type: "text", Value: d.Description}
			if len(d.SynonymPaths) > 0 {
				right = b.synonyms(d.SynonymPaths, d.SynonymAnnotations)
			}
			e = Element{Type: "definition", Schema: "=", SchemaID: b.builtin["="], Elements: []Element{b.term(d.Left), right}}
		case a.Term != nil:
			e = b.term(*a.Term)
		default:
			e = b.name(Name{Parts: []string{a.Name}})
		}
		if a.Emphasis != 0 {
			e.Emphasis = a.Emphasis
		}
		e.Keyword = a.Keyword
		if a.Uncertainty != NoUncertainty {
			e.Uncertainty = a.Uncertainty
		}
		out = append(out, e)
	}
	return
}
func (b *tableBuilder) setText(s *Statement, text string) {
	s.SchemaID = b.builtin["Text"]
	s.Elements = []Element{{Type: "text", Value: text}}
}

func (b *tableBuilder) emit(es []Entry) {
	for _, e := range es {
		var row Row
		row.Metadata = e.Metadata
		row.Annotations = annotationsOf(e.Annotations)
		s := Statement{View: e.View, Row: row, Emphasis: e.Emphasis}
		switch e.Kind {
		case "text":
			b.setText(&s, e.Text)
		case "juxtaposition":
			s.SchemaID = b.builtin["||"]
			for _, c := range e.Pair {
				el := Element{Type: "text", Value: c.Text}
				if c.Resource != "" {
					el = Element{Type: "resource", Value: c.Resource}
				} else if c.Relation != nil {
					el = b.relation(c.Relation)
					el.Emphasis = c.Emphasis
				}
				s.Elements = append(s.Elements, el)
			}
		case "define":
			sig := e.Signature
			b.params = map[string]bool{}
			for _, a := range sig.Arguments {
				switch {
				case a.Relation != nil:
					for _, t := range a.Relation.Terms {
						b.params[plainName(t)] = true
					}
				case a.Definition != nil:
					b.params[plainName(a.Definition.Left)] = true
				default:
					b.params[a.Name] = true
				}
			}
			decl := Declaration{Row: row, DeclarationScope: b.scope, Kind: "schema", Name: sig.Name.Parts[0], Like: b.modelReference(e.Like)}
			decl.ID = b.schemaID(*sig, sig)
			decl.Elements = b.args(sig.Arguments)
			if decl.Elements == nil {
				decl.Elements = []Element{}
			}
			b.Declarations[decl.ID-1] = decl
			parent := b.owner
			b.owner = decl.ID
			b.emit(e.Children)
			b.owner = parent
			b.params = nil
			continue
		case "application":
			call := b.atom(e.Left.Items[0].Atoms[0])
			s.SchemaID = call.SchemaID
			s.Elements = call.Elements
		case "definition":
			right := Element{Type: "text", Value: e.Description}
			if e.Synonym {
				right = b.synonyms(e.SynonymPaths, e.SynonymAnnotations)
			} else if e.ParameterRef != "" {
				right = Element{Type: "parameter", Value: e.ParameterRef}
			}
			s.SchemaID = b.builtin["="]
			s.Elements = []Element{b.term(e.Left), right}
		case "mapping":
			s.SchemaID = b.builtin["~>"]
			if e.RightRelation != nil {
				s.Elements = []Element{b.relation(e.Relation), b.relation(e.RightRelation)}
			} else {
				s.Elements = []Element{b.term(e.Left), b.term(e.Right)}
			}
			var refs []Element
			if e.Children != nil {
				refs = make([]Element, len(e.Children))
				s.Elements = append(s.Elements, Element{Type: "list", Elements: refs})
			}
			s = b.number(s)
			b.Statements = append(b.Statements, s)
			for i, c := range e.Children {
				child := Statement{View: c.View, SchemaID: s.SchemaID}
				child.Metadata, child.Annotations = c.Metadata, annotationsOf(c.Annotations)
				if c.Kind == "text" {
					b.setText(&child, c.Text)
				} else if c.RightRelation != nil {
					child.Elements = []Element{b.relation(c.Relation), b.relation(c.RightRelation)}
				} else {
					child.Elements = []Element{b.term(c.Relation.Terms[0]), b.term(c.Relation.Terms[1])}
				}
				child = b.number(child)
				refs[i] = Element{Type: "statement", StatementID: child.ID}
				b.Statements = append(b.Statements, child)
			}
			continue
		case "relation":
			b.Statements = append(b.Statements, b.expand(s, e.Relation)...)
			continue
		}
		b.Statements = append(b.Statements, b.number(s))
	}
}

func (b *tableBuilder) number(s Statement) Statement {
	b.id++
	s.ID = b.id
	s.OwnerID = b.owner
	return s
}
func grouped(r *Relation) bool {
	if len(r.Operators) < 2 {
		return false
	}
	for _, op := range r.Operators {
		if op.Kind != "|" {
			return false
		}
	}
	for _, t := range r.Terms {
		if t.hasUncertainItem() || t.List {
			return false
		}
	}
	return true
}
func (b *tableBuilder) expand(s Statement, r *Relation) (out []Statement) {
	if grouped(r) {
		s.SchemaID = b.builtin["|"]
		for _, t := range r.Terms {
			s.Elements = append(s.Elements, b.term(t))
		}
		return []Statement{b.number(s)}
	}
	var chain Statement
	if len(r.Operators) > 1 {
		chain = s
		chain.SchemaID = b.builtin["Chain"]
		// Statement-level annotations belong to the chain, not individual links.
		s.Row = Row{}
	}
	for i, op := range r.Operators {
		s.SchemaID = b.builtin[op.Kind]
		left, right := r.Terms[i], r.Terms[i+1]
		if len(left.Items) == 0 || len(right.Items) == 0 {
			continue
		}
		s.Elements = []Element{b.term(left), b.term(right)}
		if op.LabelApplication != nil {
			s.Elements = append(s.Elements, b.atom(*op.LabelApplication))
		} else if op.Label != "" {
			s.Elements = append(s.Elements, Element{Type: "name", Value: op.Label})
		}
		edge := b.number(s)
		out = append(out, edge)
		if chain.SchemaID != 0 {
			chain.Elements = append(chain.Elements, Element{Type: "statement", StatementID: edge.ID})
		}
	}
	if len(chain.Elements) > 0 {
		out = append(out, b.number(chain))
	}
	return
}
