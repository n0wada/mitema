package mitema

import (
	"slices"
	"strings"
)

// Tables is the section 9 projection of a parsed file. IDs are local to this projection.
type Tables struct {
	Declarations []Declaration
	Statements   []Statement
	Comments     []Comment // Interleaved with Statements in the JSON representation.
}

// Comment is a paragraph in the statement stream. Only statements consume IDs.
type Comment struct {
	OwnerID         int
	Depth           int // Number of mapping blocks between the owner and this comment.
	Text            string
	AfterStatements int // Number of preceding Statement rows, excluding other comments.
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
	ScopeOfApplication string // Name after --, empty when omitted.
	SchemaID           int    // Applied schema.
	OwnerID            int    // Owning theme, section or declaration.
	Depth              int    // Number of mapping blocks between the owner and this statement.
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
		if v.Text != nil {
			lines = append(lines, *v.Text)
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
	{"->", "連関元 連関先", "左辺から右辺への意味のつながりを表す。"},
	{"=>", "象徴するもの 象徴されるもの", "左辺のモチーフが右辺の概念を象徴する。"},
	{":=", "対象 属性", "対象に属性や機能を付与する。"},
	{"-->", "始点 終点", "関係図で項どうしを結ぶ。ラベルは任意。"},
	{"==>", "変化前 変化後", "左辺が右辺に変化する。ラベルは任意。"},
	{"+", "対象 要素", "要素を加えて一つの項を作る。"},
	{"-", "対象 要素", "指定した要素を欠いた項を作る。"},
	{"Chain", "辺群", "連鎖を構成する関係文を左から順に参照する。"},
	{"x->", "連関元 連関先", "左辺から右辺への意味のつながりを否定する。"},
	{"x=>", "象徴するもの 象徴されるもの", "左辺は右辺の概念を象徴しない。"},
	{"x-->", "始点 終点", "項どうしの関係を否定する。ラベルは任意。"},
	{"x==>", "変化前 変化後", "左辺は右辺に変化しない。ラベルは任意。"},
	{"||", "左 右", "左右の内容を順に併記する。"},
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
	superseded := supersededDescriptions(files)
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
			comments := h.comments
			for i := range h.entries {
				e := &h.entries[i]
				comments = b.emitComments(b.owner, 0, comments, e.Position.Line)
				if decls.superseded(h.key.world, h.key.realm, fileIndex, e) || superseded[descriptionRef{fileIndex, e}] {
					continue
				}
				b.emit(h.entries[i : i+1])
			}
			b.emitComments(b.owner, 0, comments, 0)
			return nil
		}
		// Namespace declarations are allocated first, but their comments must
		// be emitted alongside the headings in each occurrence.
		for _, world := range f.Worlds {
			b.emitComments(namespaces[namespaceKey{"world", world.Name, ""}]+1, 0, world.Comments, 0)
			for _, realm := range world.Realms {
				b.emitComments(namespaces[namespaceKey{"realm", world.Name, realm.Name}]+1, 0, realm.Comments, 0)
				realm.walkHeadings(world.Name, emitHeading)
			}
		}
	}
	return b.Tables
}

// Emit paragraphs preceding the next entry, or all remaining ones at the end
// of a scope (beforeLine == 0). One source entry may produce zero or many rows.
func (b *tableBuilder) emitComments(owner, depth int, comments []Paragraph, beforeLine int) []Paragraph {
	for len(comments) > 0 && (beforeLine == 0 || comments[0].Position.Line < beforeLine) {
		b.Comments = append(b.Comments, Comment{
			OwnerID: owner, Depth: depth, Text: comments[0].Text, AfterStatements: len(b.Statements),
		})
		comments = comments[1:]
	}
	return comments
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
	b.Declarations = append(b.Declarations, Declaration{Row: Row{ID: id}, DeclarationScope: scope, Kind: "schema", Name: k.name, Elements: []Element{}})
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
		if op.Label == nil {
			continue
		}
		if op.Label.Arguments == nil {
			projected.Label = op.Label.Name.Parts[0]
		} else {
			call := b.atom(*op.Label)
			projected.Label = &call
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
			// A definition in an argument always has a nonempty synonym list.
			right := b.synonyms(d.SynonymPaths, d.SynonymAnnotations)
			e = Element{Type: "definition", Schema: "=", SchemaID: b.builtin["="], Elements: []Element{b.term(d.Left), right}}
		case a.Term != nil:
			e = b.term(*a.Term)
		default:
			e = b.name(Name{Parts: []string{a.Name}})
			e.Emphasis = a.Emphasis
			e.Uncertainty = a.Uncertainty
		}
		e.Keyword = a.Keyword
		out = append(out, e)
	}
	return
}

func (b *tableBuilder) definitionElements(e Entry) []Element {
	var right Element
	switch {
	case len(e.SynonymPaths) > 0:
		right = b.synonyms(e.SynonymPaths, e.SynonymAnnotations)
	case e.ParameterRef != "":
		right = Element{Type: "parameter", Value: e.ParameterRef}
	default:
		right = Element{Type: "text", Value: e.Description}
	}
	return []Element{b.term(e.Left), right}
}

func (b *tableBuilder) mappingElements(e Entry) []Element {
	if e.RightRelation != nil {
		return []Element{b.relation(e.Relation), b.relation(e.RightRelation)}
	}
	return []Element{b.term(e.Left), b.term(e.Right)}
}

func (b *tableBuilder) emit(es []Entry) {
	for _, e := range es {
		var row Row
		row.Metadata = e.Metadata
		row.Annotations = annotationsOf(e.Annotations)
		s := Statement{ScopeOfApplication: e.ScopeOfApplication, Row: row}
		switch e.Kind {
		case "juxtaposition":
			s.SchemaID = b.builtin["||"]
			for _, c := range e.Pair {
				el := Element{Type: "text", Value: c.Text}
				if c.Resource != "" {
					el = Element{Type: "resource", Value: c.Resource}
				} else if c.Relation != nil {
					el = b.relation(c.Relation)
					el.Emphasis = c.Emphasis
				} else if c.Definition != nil {
					el = Element{Type: "definition", Schema: "=", SchemaID: b.builtin["="], Elements: b.definitionElements(*c.Definition)}
				} else if c.Mapping != nil {
					el = Element{Type: "mapping", Schema: "~>", SchemaID: b.builtin["~>"], Elements: b.mappingElements(*c.Mapping)}
				} else if c.Application != nil {
					el = b.atom(*c.Application)
				}
				s.Elements = append(s.Elements, el)
			}
		case "define":
			sig := e.Signature
			b.params = map[string]bool{}
			for _, a := range sig.Arguments {
				for _, name := range a.parameterNames() {
					b.params[name] = true
				}
			}
			decl := Declaration{Row: row, DeclarationScope: b.scope, Kind: "schema", Name: sig.Name.Parts[0], Like: b.modelReference(e.Like)}
			decl.Note = e.Description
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
			s.Emphasis = call.Emphasis
			s.SchemaID = call.SchemaID
			s.Elements = call.Elements
		case "definition":
			s.SchemaID = b.builtin["="]
			s.Elements = b.definitionElements(e)
		case "mapping":
			s.SchemaID = b.builtin["~>"]
			s.Elements = b.mappingElements(e)
			var refs []Element
			if e.Children != nil {
				refs = make([]Element, len(e.Children))
				s.Elements = append(s.Elements, Element{Type: "list", Elements: refs})
			}
			s = b.number(s)
			b.Statements = append(b.Statements, s)
			detailDepth := s.Depth + 1
			comments := e.Comments
			for i, c := range e.Children {
				comments = b.emitComments(s.OwnerID, detailDepth, comments, c.Position.Line)
				child := Statement{ScopeOfApplication: c.ScopeOfApplication, SchemaID: s.SchemaID, Depth: detailDepth}
				child.Metadata, child.Annotations = c.Metadata, annotationsOf(c.Annotations)
				child.Elements = b.mappingElements(c)
				child = b.number(child)
				refs[i] = Element{Type: "statement", StatementID: child.ID}
				b.Statements = append(b.Statements, child)
			}
			b.emitComments(s.OwnerID, detailDepth, comments, 0)
			continue
		case "relation":
			s.Emphasis = e.Emphasis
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
		if t.List {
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
		if label := op.Label; label != nil {
			if label.Arguments == nil {
				// A bare label stays literal even when it names a parameter.
				s.Elements = append(s.Elements, Element{Type: "name", Value: label.Name.Parts[0]})
			} else {
				s.Elements = append(s.Elements, b.atom(*label))
			}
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
