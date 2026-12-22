package mitema

import "strings"

// Tables is the section 9 projection of a parsed file. IDs are local to this projection.
type Tables struct {
	Schemas    []Schema
	Statements []Statement
}

type Notes struct {
	Tags    []string
	Comment []string
}
type Row struct {
	ID       int
	Metadata []Metadata
	Notes
	Position Position
}
type SchemaScope struct {
	Space, Realm, Theme string
	Section             *string // nil directly under a theme.
	Subsections         []string
}
type Schema struct {
	SchemaScope
	Kind      string // builtin, space, realm, theme, section or schema.
	FileIndex int    // One-based for schema rows, zero for shared rows.
	Row
	Elements             []Element // nil only for an undeclared schema.
	Name, Operator       string
	Like                 []string // Path components of the model schema, nil when absent.
	LikeSpace, LikeRealm string
	Doc                  []string
}
type Statement struct {
	SectionID int // Owning theme, section or declaration.
	SchemaID  int // Applied schema.
	Row
	Emphasis          Emphasis
	Elements          []Element
	Status            string
	ChainID, Sequence int // Both zero outside a chain.
	Negated           bool
	Children          []Statement
}
type Element struct {
	AppliedSchemaID      int
	LabelApplications    map[int]Element // Nested relation labels by operator index.
	Type, Value, Schema  string
	Path                 []string
	PathSpace, PathRealm string
	Elements             []Element
	Operators            []Operator // Original edge labels and negation in nested expressions.
	Emphasis             Emphasis
	Uncertain            bool
	Notes
}

func notesOf(a []Annotation) (n Notes) {
	for _, v := range a {
		n.Tags = append(n.Tags, v.Tags...)
		if v.Text != "" || len(v.Tags) == 0 {
			n.Comment = append(n.Comment, v.Text)
		}
	}
	return
}

var builtins = []struct{ op, name, roles, doc string }{
	{"=", "定義", "対象 説明", "同義関係または説明を表す。"},
	{":", "全体・部分", "全体 部分", "右辺が左辺の構成要素である。"},
	{">", "上位・下位", "上位語 下位語", "右辺は左辺の下位語である。"},
	{":>", "例示", "対象 具体例", "右辺を左辺の具体例として挙げる。"},
	{"<>", "反意", "対象1 対象2", "二つの項の意味が対立する。"},
	{"~", "類似", "対象1 対象2", "二つの項が似ている。"},
	{"~>", "対応", "対応元 対応先", "左辺を右辺に対応づける。"},
	{"|", "同等下位", "同等下位語群", "共通の上位語を明示せずに同等下位語を並べる。"},
	{"->", "意味連関", "連想元 連想先", "左辺から右辺を連想する。"},
	{"=>", "象徴", "象徴するもの 象徴されるもの", "左辺が右辺の概念を象徴する。"},
	{":=", "述定", "対象 属性", "対象に属性や機能を付与する。"},
	{"-->", "関係図の矢印", "始点 終点", "関係図で項どうしを結ぶ。ラベルは任意。"},
	{"==>", "変化", "変化前 変化後", "左辺が右辺に変化する。ラベルは任意。"},
	{"+", "組み合わせ", "対象 要素", "要素を加えて一つの項を作る。"},
	{"-", "欠如", "対象 要素", "指定した要素を欠いた項を作る。"},
}

func operatorName(op string) string {
	for _, b := range builtins {
		if b.op == op {
			return b.name
		}
	}
	return ""
}

type tableBuilder struct {
	owner, file int
	local       map[[2]string]int
	builtin     map[string]int
	Tables
	scope     SchemaScope
	id, chain int
	params    map[string]bool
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
		s := Schema{Kind: "builtin", Name: v.name, Operator: v.op, Doc: []string{v.doc}}
		s.ID = len(b.Schemas) + 1
		b.builtin[v.name] = s.ID
		for _, role := range strings.Fields(v.roles) {
			s.Elements = append(s.Elements, Element{Type: "parameter", Value: role})
		}
		b.Schemas = append(b.Schemas, s)
	}
	index := make(map[headingKey]int)
	type namespaceKey struct{ kind, space, realm string }
	namespaces := make(map[namespaceKey]int)
	addNamespace := func(kind, space, realm, name string, docs []DocComment) {
		key := namespaceKey{kind, space, realm}
		i, exists := namespaces[key]
		if !exists {
			i = len(b.Schemas)
			namespaces[key] = i
			b.Schemas = append(b.Schemas, Schema{
				Row: Row{ID: i + 1}, SchemaScope: SchemaScope{Space: space, Realm: realm},
				Kind: kind, Name: name, Elements: []Element{},
			})
		}
		for _, d := range docs {
			b.Schemas[i].Doc = append(b.Schemas[i].Doc, d.Text)
		}
	}
	owners := descriptionOwners(files)
	for fileIndex, f := range files {
		b.file = fileIndex + 1
		b.local = make(map[[2]string]int)
		// A space or realm can exist without any headings.
		for _, space := range f.Spaces {
			addNamespace("space", space.Name, "", space.Name, space.DocComments)
			for _, realm := range space.Realms {
				addNamespace("realm", space.Name, realm.Name, realm.Name, realm.DocComments)
			}
		}
		f.walkHeadings(func(h heading) error {
			b.scope = SchemaScope{Space: h.key.space, Realm: h.key.realm, Theme: h.key.theme, Subsections: []string{}}
			if len(h.path) > 0 {
				b.scope.Section = &h.path[0]
				b.scope.Subsections = h.path[1:]
			}
			i, exists := index[h.key]
			if !exists {
				i = len(b.Schemas)
				index[h.key] = i
				kind, name := "theme", h.key.theme
				if len(h.path) > 0 {
					kind, name = "section", h.path[len(h.path)-1]
				}
				b.Schemas = append(b.Schemas, Schema{SchemaScope: b.scope, Kind: kind, Name: name, Elements: []Element{}})
				b.Schemas[i].ID = i + 1
			}
			// Keep first appearance order even if a later heading carries the notes.
			if !exists || h.hasInfo() {
				row := &b.Schemas[i]
				row.Position = h.pos
				row.Metadata = h.meta
				row.Notes = notesOf(h.annotations)
				for _, d := range h.docs {
					row.Doc = append(row.Doc, d.Text)
				}
			}
			b.owner = i + 1
			for i := range h.entries {
				e := h.entries[i]
				if owners != nil && isDescription(e) && owners[h.descriptionKey(e)] != fileIndex {
					continue
				}
				b.emit(h.entries[i : i+1])
			}
			return nil
		})
	}
	return b.Tables
}

// A later declaration can fill this slot without changing existing references.
func (b *tableBuilder) schemaID(name string) int {
	if b.local == nil {
		return 0 // Structural keys for descriptions do not allocate schema IDs.
	}
	key := [2]string{b.scope.Space, name}
	if id := b.local[key]; id != 0 {
		return id
	}
	id := len(b.Schemas) + 1
	b.local[key] = id
	b.Schemas = append(b.Schemas, Schema{Row: Row{ID: id}, SchemaScope: SchemaScope{Space: b.scope.Space}, FileIndex: b.file, Kind: "schema", Name: name})
	return id
}

func (b *tableBuilder) name(n Name) Element {
	if !n.simple() {
		return Element{Type: "path", Path: n.Parts, PathSpace: n.Space, PathRealm: n.Realm}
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
	case a.Group != nil:
		e = b.item(*a.Group)
	case a.Nominal != nil:
		e = Element{Type: "nominalization", Elements: []Element{b.relation(a.Nominal)}}
	case a.Arguments != nil:
		e = Element{Type: "application", Schema: a.Name.Parts[0], AppliedSchemaID: b.schemaID(a.Name.Parts[0]), Path: a.Name.Parts, Elements: b.args(a.Arguments)}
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
				Type: "application", Schema: operatorName(op), AppliedSchemaID: b.builtin[operatorName(op)],
				Elements: []Element{e, b.atom(a)},
			}
		}
	}
	e.Uncertain = i.Uncertain
	if i.Emphasis != 0 {
		e.Emphasis = i.Emphasis
	}
	e.Notes = notesOf(i.Annotations)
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
	e := Element{Type: "relation", Operators: r.Operators, Schema: operatorName(r.Operators[0].Kind)}
	e.AppliedSchemaID = b.builtin[e.Schema]
	for i, op := range r.Operators {
		if op.LabelApplication != nil {
			if e.LabelApplications == nil {
				e.LabelApplications = make(map[int]Element)
			}
			e.LabelApplications[i] = b.atom(*op.LabelApplication)
		}
	}
	for _, t := range r.Terms {
		e.Elements = append(e.Elements, b.term(t))
	}
	return e
}
func synonyms(paths []Name, annotations [][]Annotation) Element {
	var literal tableBuilder
	e := Element{Type: "list"}
	for i, n := range paths {
		item := literal.name(n)
		if i < len(annotations) {
			item.Notes = notesOf(annotations[i])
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
				right = synonyms(d.SynonymPaths, d.SynonymAnnotations)
			}
			e = Element{Type: "definition", Schema: "定義", AppliedSchemaID: b.builtin["定義"], Elements: []Element{b.term(d.Left), right}}
		case a.Term != nil:
			e = b.term(*a.Term)
		default:
			e = b.name(Name{Parts: []string{a.Name}})
		}
		if a.Emphasis != 0 {
			e.Emphasis = a.Emphasis
		}
		e.Uncertain = e.Uncertain || a.Uncertain
		out = append(out, e)
	}
	return
}
func (b *tableBuilder) emit(es []Entry) {
	for _, e := range es {
		var row Row
		row.Metadata = e.Metadata
		row.Notes = notesOf(e.Annotations)
		row.Position = e.Position
		s := Statement{Row: row, Negated: e.Negated}
		switch e.Kind {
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
			decl := Schema{Row: row, SchemaScope: b.scope, Kind: "schema", FileIndex: b.file, Name: sig.Name.Parts[0], Like: e.Like.Parts}
			decl.LikeSpace, decl.LikeRealm = e.Like.Space, e.Like.Realm
			decl.ID = b.schemaID(decl.Name)
			if b.Schemas[decl.ID-1].Elements != nil {
				// Retain additional declarations without replacing the first body.
				decl.ID = len(b.Schemas) + 1
				b.Schemas = append(b.Schemas, Schema{})
			}
			decl.Elements = b.args(sig.Arguments)
			if decl.Elements == nil {
				decl.Elements = []Element{}
			}
			for _, d := range e.DocComments {
				decl.Doc = append(decl.Doc, d.Text)
			}
			b.Schemas[decl.ID-1] = decl
			parent := b.owner
			b.owner = decl.ID
			b.emit(e.Children)
			b.owner = parent
			b.params = nil
			continue
		case "application":
			call := b.atom(e.Left.Items[0].Atoms[0])
			s.SchemaID = call.AppliedSchemaID
			s.Emphasis = call.Emphasis
			s.Elements = call.Elements
			s.Status = status(s.Negated, false)
		case "definition":
			right := Element{Type: "text", Value: e.Description}
			if e.Synonym {
				right = synonyms(e.SynonymPaths, e.SynonymAnnotations)
			} else if e.ParameterRef != "" {
				right = Element{Type: "parameter", Value: e.ParameterRef}
			}
			s.SchemaID = b.builtin["定義"]
			s.Elements = []Element{b.term(e.Left), right}
		case "mapping":
			s.SchemaID = b.builtin["対応"]
			if e.RightRelation != nil {
				s.Elements = []Element{b.relation(e.Relation), b.relation(e.RightRelation)}
			} else {
				s.Elements = []Element{b.term(e.Left), b.term(e.Right)}
			}
			for _, c := range e.Children {
				child := Statement{SchemaID: b.builtin["対応"]}
				child.Position, child.Metadata, child.Notes = c.Position, c.Metadata, notesOf(c.Annotations)
				child.Elements = []Element{b.term(c.Relation.Terms[0]), b.term(c.Relation.Terms[1])}
				s.Children = append(s.Children, b.number(child))
			}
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
	s.SectionID = b.owner
	return s
}
func status(negated, uncertain bool) string {
	if uncertain {
		return "uncertain"
	}
	if negated {
		return "negated"
	}
	return "affirmed"
}
func grouped(r *Relation) bool {
	if len(r.Operators) < 2 {
		return false
	}
	for _, op := range r.Operators {
		if op.Kind != "|" || op.Negated {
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
		s.SchemaID, s.Status = b.builtin["同等下位"], "affirmed"
		for _, t := range r.Terms {
			s.Elements = append(s.Elements, b.term(t))
		}
		return []Statement{b.number(s)}
	}
	if len(r.Operators) > 1 {
		b.chain++
		s.ChainID = b.chain
	}
	for i, op := range r.Operators {
		if s.ChainID != 0 {
			s.Sequence = i + 1
		}
		s.SchemaID, s.Negated = b.builtin[operatorName(op.Kind)], op.Negated
		left, right := r.Terms[i], r.Terms[i+1]
		if len(left.Items) == 0 || len(right.Items) == 0 {
			continue
		}
		s.Emphasis = max(left.Emphasis, right.Emphasis)
		s.Status = status(op.Negated, left.hasUncertainItem() || right.hasUncertainItem())
		s.Elements = []Element{b.term(left), b.term(right)}
		if op.LabelApplication != nil {
			s.Elements = append(s.Elements, b.atom(*op.LabelApplication))
		} else if op.Label != "" {
			s.Elements = append(s.Elements, Element{Type: "name", Value: op.Label})
		}
		out = append(out, b.number(s))
	}
	return
}
