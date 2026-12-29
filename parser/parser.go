// Package mitema parses Mitema definition files into a syntax tree.
package mitema

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Position identifies a location in the input (lines and columns start at one).
type Position struct{ Line, Column int }
type Annotation struct {
	Tags       []string // Tag names in source order, without their leading #.
	HasComment bool     // Includes an empty ## after tags.
	Text       string   // Text after ## without leading spaces or tabs. Empty if absent.
	Position   Position
}
type Metadata struct {
	Name        string
	Value       string // Empty when the metadata has no argument.
	Annotations []Annotation
}
type Name struct {
	World, Realm string   // Explicit qualifiers, with open aliases expanded.
	Parts        []string // Theme first for references, section components for headings.
}

func (n Name) simple() bool { return n.Realm == "" && len(n.Parts) == 1 }

func (n Name) callable() bool {
	return len(n.Parts) == 1 && (n.Realm == "" || n.World != "")
}

// Emphasis records the number of asterisks on each side of this occurrence.
type Emphasis uint8

const (
	NoEmphasis Emphasis = iota
	Emphasized
	StronglyEmphasized
	EmphasisLevel3
	EmphasisLevel4
	EmphasisLevel5
)

// Uncertainty records the marker on a whole item or argument.
type Uncertainty string

const (
	NoUncertainty Uncertainty = ""
	Uncertain     Uncertainty = "uncertain"  // A?
	Prediction    Uncertainty = "prediction" // ?A
)

// Argument keeps simple names in Name. For other shapes exactly one pointer is set.
type Argument struct {
	Keyword     string // Empty for positional arguments.
	Emphasis    Emphasis
	Term        *Term
	Relation    *Relation
	Definition  *ArgumentDefinition
	Name        string
	Uncertainty Uncertainty
}
type Atom struct {
	Resource     string    // Flat external key, distinct from Name.
	Group        *Item     // A parenthesized combination, preserving its own signs.
	RelationTerm *Relation // A parenthesized relation used as a term, without asserting it.
	Emphasis     Emphasis
	Absent       bool // Preceded by - in a combination.
	Name         Name
	Arguments    []Argument // nil for a bare name, non-nil for a call (including F()).
}
type Item struct {
	Emphasis    Emphasis
	Unknown     bool // An occurrence of ??, with no name or implied identity.
	Atoms       []Atom
	Uncertainty Uncertainty
	Annotations []Annotation
}
type Term struct {
	Emphasis Emphasis
	Items    []Item
	List     bool
}
type Operator struct {
	Kind, Label      string
	LabelCall        bool  // The transformation label is an application.
	LabelApplication *Atom // The application, including its arguments, when LabelCall is true.
}
type Relation struct {
	Terms     []Term
	Operators []Operator
}

type ArgumentDefinition struct {
	Left               Term
	Description        string
	SynonymPath        Name
	SynonymPaths       []Name
	SynonymAnnotations [][]Annotation // Indexed by occurrence in SynonymPaths.
}

// DocComment documents a world, realm, theme, section, or define.
// Text preserves the content between the delimiters.
type DocComment struct {
	Text        string
	Position    Position
	Annotations []Annotation
}

const worldMarker = "----"
const realmMarker = "==="
const docDelimiter = `"""`

// Entry represents one source statement. A define has a Signature and its body in Children.
type Entry struct {
	View               string   // Unscoped viewpoint, empty when omitted.
	Pair               *[2]Cell // Left and right cells of a juxtaposition.
	Emphasis           Emphasis // Explicit emphasis on the entire relation or standalone call.
	DocComments        []DocComment
	Signature          *Atom
	Like               Name // Model path for a define, empty when omitted.
	ParameterRef       string
	Kind               string
	Metadata           []Metadata
	Annotations        []Annotation
	Left               Term
	Description        string
	Synonym            bool
	SynonymPath        Name // Set for a single synonym.
	SynonymPaths       []Name
	SynonymAnnotations [][]Annotation // Indexed by occurrence in SynonymPaths.
	Relation           *Relation
	Right              Term
	RightRelation      *Relation
	Children           []Entry
	Position           Position
}
type Section struct {
	Position    Position
	DocComments []DocComment
	Path        Name
	Metadata    []Metadata
	Annotations []Annotation
	Entries     []Entry
}

// Theme holds one [[name]] heading and its contents.
type Theme struct {
	Position    Position
	DocComments []DocComment
	Name        string
	Metadata    []Metadata
	Annotations []Annotation
	Entries     []Entry
	Sections    []Section
}

// Realm holds one occurrence of a realm, including an implicit unnamed realm.
type Realm struct {
	Opens       []Open
	Name        string // Empty for the unnamed realm.
	DocComments []DocComment
	Header      *string // Text of the first Doc comment, if present.
	Themes      []Theme
}

// World groups realms in source order, including the implicit unnamed realm.
type World struct {
	Name        string
	DocComments []DocComment
	Realms      []Realm
}

// File retains unattached comments as well as comments attached to syntax nodes.
type File struct {
	source      string
	Worlds      []World
	Annotations []Annotation
}

type token struct {
	annotation Annotation // Set for comment tokens.
	text, kind string
	pos        Position
	end        int
}
type parser struct {
	opens          map[string]Open
	src            string
	off, line, col int
	tok            token
	comments       []Annotation
	parameters     map[string]bool
}

func (p *parser) errorf(format string, a ...any) error {
	return fmt.Errorf("%d:%d: %s", p.tok.pos.Line, p.tok.pos.Column, fmt.Sprintf(format, a...))
}
func (p *parser) advance(n int) {
	for _, r := range p.src[p.off : p.off+n] {
		if r == '\n' {
			p.line++
			p.col = 1
		} else {
			p.col++
		}
	}
	p.off += n
}

// Tags precede the optional ## comment. Its contents are always literal.
func parseAnnotation(raw string, pos Position) (Annotation, error) {
	note := Annotation{Position: pos}
	for raw != "" {
		if text, ok := strings.CutPrefix(raw, "##"); ok {
			note.HasComment = true
			note.Text = strings.TrimLeft(text, " \t")
			break
		}
		end := strings.IndexAny(raw, " \t")
		if end < 0 {
			end = len(raw)
		}
		if raw[0] != '#' || end == 1 || strings.Contains(raw[1:end], "#") {
			return Annotation{}, fmt.Errorf("%d:%d: タグは #名前、注釈は ## 本文 と書いてください", pos.Line, pos.Column)
		}
		note.Tags = append(note.Tags, raw[1:end])
		raw = strings.TrimLeft(raw[end:], " \t")
	}
	return note, nil
}

func (p *parser) skipSpace() {
	for p.off < len(p.src) && (p.src[p.off] == ' ' || p.src[p.off] == '\t') {
		p.advance(1)
	}
}

func (p *parser) scanWord() {
	for p.off < len(p.src) {
		r, n := utf8.DecodeRuneInString(p.src[p.off:])
		if r == ' ' || r == '\t' || r == '\r' || r == '\n' || strings.ContainsRune("*[](){}.,/+?:=@^\"#<>-|~", r) {
			break
		}
		p.advance(n)
	}
}

func (t token) canEndTerm() bool {
	op := t.syntax()
	return t.kind == "name" || t.kind == "quoted" || t.kind == "resource" || op == ")" || op == "]" || op == "?" || op == "??" || t.emphasis() != NoEmphasis
}

// A line break can separate an operator from either operand. Scan the
// next token before deciding, so world/realm markers and quoted names
// cannot be mistaken for operators. Never look past a blank line.
func (p *parser) next() error {
	prev := p.tok
	if err := p.scanAfter(prev); err != nil || p.tok.kind != "nl" {
		return err
	}
	op := prev.syntax()
	if prev.joinsComponents() || op == "~>" || (isOp(op) && !strings.HasSuffix(op, "[")) {
		// Preserve := as the preceding token for a #name operand.
		p.tok = prev
		return p.scan()
	}
	if !prev.canEndTerm() {
		return nil
	}
	// A row starting with || is not a continuation with the | operator.
	if _, _, ok := splitPair(p.src[p.off:]); ok {
		return nil
	}
	look := *p
	if look.scanAfter(prev) != nil {
		return nil
	}
	t := look.tok
	if t.joinsComponents() || t.syntax() == "~>" || (isOp(t.syntax()) && !look.startsDefinition()) {
		*p = look
	}
	return nil
}

// Consume whitespace inside a delimited expression. Right-hand lists
// use listGap instead so blank lines still delimit item annotations.
func (p *parser) skipBreaks() error {
	for p.tok.kind == "nl" {
		if err := p.scan(); err != nil {
			return err
		}
	}
	return nil
}

func (p *parser) scan() error {
	return p.scanAfter(token{})
}

// A negative arrow can only follow a left operand separated by whitespace.
// Keep x as a name in x->y, box->y and F( x->y).
func (p *parser) scanAfter(prev token) error {
	p.skipSpace()
	pos := Position{p.line, p.col}
	start := p.off
	if start == len(p.src) {
		p.tok = token{kind: "eof", pos: pos, end: start}
		return nil
	}
	c := p.src[start]
	if c == '\r' { // Parse validates CRLF even in raw Doc comments and definition text.
		p.advance(2)
		p.tok = token{text: "\n", kind: "nl", pos: pos, end: p.off}
		return nil
	}
	if c == '\n' {
		p.advance(1)
		p.tok = token{text: "\n", kind: "nl", pos: pos, end: p.off}
		return nil
	}
	if c == '#' {
		// At the start of a predication's right side, #word names the tag.
		p.advance(1)
		if p.tok.syntax() == ":=" {
			p.scanWord()
			if p.off > start+1 {
				p.tok = token{text: p.src[start:p.off], kind: "quoted", pos: pos, end: p.off}
				return nil
			}
		}
		for p.off < len(p.src) && p.src[p.off] != '\n' && p.src[p.off] != '\r' {
			_, n := utf8.DecodeRuneInString(p.src[p.off:])
			p.advance(n)
		}
		raw := p.src[start:p.off]
		note, err := parseAnnotation(raw, pos)
		if err != nil {
			return err
		}
		p.comments = append(p.comments, note)
		p.tok = token{text: raw, kind: "comment", annotation: note, pos: pos, end: p.off}
		return nil
	}
	if c == '\'' {
		return fmt.Errorf("%d:%d: 名前を囲むにはダブルクォートを使ってください", pos.Line, pos.Column)
	}
	// A marker must start the line after indentation. A===text is a definition.
	if strings.HasPrefix(p.src[start:], realmMarker) || strings.HasPrefix(p.src[start:], worldMarker) {
		lineStart := strings.LastIndexByte(p.src[:start], '\n') + 1
		line, _, _ := strings.Cut(p.src[start:], "\n")
		line = strings.TrimSuffix(line, "\r")
		marker, kind := realmMarker, "realm"
		if strings.HasPrefix(line, worldMarker) {
			marker, kind = worldMarker, "world"
		}
		rest := line[len(marker):]
		if strings.Trim(p.src[lineStart:start], " \t") == "" &&
			(rest == "" || rest[0] == ' ' || rest[0] == '\t') {
			p.advance(len(line))
			p.tok = token{text: strings.Trim(rest, " \t"), kind: kind, pos: pos, end: p.off}
			return nil
		}
	}
	if c == '"' {
		p.advance(1)
		var b strings.Builder
		for p.off < len(p.src) {
			if p.src[p.off] == '\n' || p.src[p.off] == '\r' {
				return fmt.Errorf("%d:%d: 改行を含む引用識別子", pos.Line, pos.Column)
			}
			if p.src[p.off] == '"' {
				p.advance(1)
				if p.off < len(p.src) && p.src[p.off] == '"' {
					b.WriteByte('"')
					p.advance(1)
					continue
				}
				if b.Len() == 0 {
					return fmt.Errorf("%d:%d: 空の識別子", pos.Line, pos.Column)
				}
				p.tok = token{text: b.String(), kind: "quoted", pos: pos, end: p.off}
				return nil
			}
			_, n := utf8.DecodeRuneInString(p.src[p.off:])
			b.WriteString(p.src[p.off : p.off+n])
			p.advance(n)
		}
		return fmt.Errorf("%d:%d: 引用識別子が閉じられていません", pos.Line, pos.Column)
	}
	if c == '*' {
		end := start + 1
		for end < len(p.src) && p.src[end] == '*' {
			end++
		}
		if end-start > int(EmphasisLevel5) {
			return fmt.Errorf("%d:%d: 強調の星印は5個までです", pos.Line, pos.Column)
		}
		p.advance(end - start)
		p.tok = token{text: p.src[start:end], kind: "symbol", pos: pos, end: end}
		return nil
	}
	if c == 'x' && start > prev.end && prev.canEndTerm() {
		for _, arrow := range []string{"x-->", "x==>", "x-[", "x=[", "x->", "x=>"} {
			if strings.HasPrefix(p.src[start:], arrow) {
				p.advance(len(arrow))
				p.tok = token{text: arrow, kind: "symbol", pos: pos, end: p.off}
				return nil
			}
		}
	}
	for _, op := range []string{"~>", "[[", "]]", "??", "-->", "==>", "-[", "=[", "<>", "->", "=>", "::", ":=", ":>"} {
		if strings.HasPrefix(p.src[start:], op) {
			p.advance(len(op))
			p.tok = token{text: op, kind: "symbol", pos: pos, end: p.off}
			return nil
		}
	}
	if strings.ContainsRune("[](){}.,/+-?:=@^\"<>|~", rune(c)) {
		p.advance(1)
		p.tok = token{text: string(c), kind: "symbol", pos: pos, end: p.off}
		return nil
	}
	p.scanWord()
	if p.off == start {
		return fmt.Errorf("%d:%d: 不正な文字 %q", pos.Line, pos.Column, c)
	}
	p.tok = token{text: p.src[start:p.off], kind: "name", pos: pos, end: p.off}
	return nil
}

// syntax returns the spelling only for tokens that can act as grammar markers.
func (t token) syntax() string {
	if t.kind == "symbol" || t.kind == "name" {
		return t.text
	}
	return ""
}
func (p *parser) adjacent() bool {
	i := p.tok.end - len(p.tok.text)
	return i > 0 && p.src[i-1] != ' ' && p.src[i-1] != '\t' && p.src[i-1] != '\n' && p.src[i-1] != '\r'
}
func (p *parser) expect(s string) error {
	if p.tok.syntax() != s {
		return p.errorf("%q が必要です", s)
	}
	return p.next()
}
func (p *parser) name() (string, error) {
	return p.readName(false)
}

func (p *parser) readName(stopAtAs bool) (string, error) {
	if p.tok.kind == "quoted" {
		s := p.tok.text
		return s, p.next()
	}
	if p.tok.kind != "name" {
		return "", p.errorf("名前が必要です")
	}
	s := p.tok.text
	if err := p.next(); err != nil {
		return "", err
	}
	if p.tok.kind != "name" {
		return s, nil
	}
	var b strings.Builder
	b.WriteString(s)
	for p.tok.kind == "name" {
		if stopAtAs && p.tok.syntax() == "as" {
			break
		}
		b.WriteByte(' ')
		b.WriteString(p.tok.text)
		if err := p.next(); err != nil {
			return "", err
		}
	}
	return b.String(), nil
}
func (p *parser) path() (Name, error) {
	prefix, err := p.dottedName()
	if err != nil || p.tok.syntax() != "::" {
		return prefix, err
	}
	if len(prefix.Parts) > 2 {
		return Name{}, p.errorf(":: の前にはレルム名またはワールド名.レルム名を指定してください")
	}
	if err := p.next(); err != nil {
		return Name{}, err
	}
	n, err := p.dottedName()
	n.Realm = prefix.Parts[len(prefix.Parts)-1]
	if len(prefix.Parts) == 2 {
		if p.tok.syntax() == "(" {
			return Name{}, p.errorf("外部スキーマの適用には open の別名を使ってください")
		}
		n.World = prefix.Parts[0]
	} else if o, ok := p.opens[n.Realm]; ok {
		n.World, n.Realm = o.World, o.Realm
	}
	return n, err
}

func (p *parser) dottedName() (Name, error) {
	var n Name
	s, e := p.name()
	if e != nil {
		return n, e
	}
	n.Parts = append(n.Parts, s)
	for p.tok.syntax() == "." {
		if e = p.next(); e != nil {
			return n, e
		}
		s, e = p.name()
		if e != nil {
			return n, e
		}
		n.Parts = append(n.Parts, s)
	}
	return n, nil
}
func (p *parser) atom() (Atom, error) {
	if p.tok.syntax() == "<" {
		return p.resource()
	}
	return p.parseAtom(false)
}

func (p *parser) resource() (Atom, error) {
	start := p.tok.pos
	if err := p.scan(); err != nil {
		return Atom{}, err
	}
	key, err := p.name()
	if err != nil {
		return Atom{}, err
	}
	if p.tok.syntax() != ">" || p.tok.pos.Line != start.Line {
		return Atom{}, p.errorf("外部データ参照は <名前> と書いてください")
	}
	// The closing > ends an operand, unlike the hyponymy operator.
	p.tok = token{kind: "resource", text: key, pos: start, end: p.off}
	return Atom{Resource: key}, p.next()
}

func (p *parser) parseAtom(formal bool) (Atom, error) {
	var a Atom
	var e error
	if p.tok.syntax() == "(" {
		return p.parenthesized()
	}
	a.Name, e = p.path()
	if e != nil {
		return a, e
	}
	if p.tok.syntax() == "(" {
		if !a.Name.callable() || (formal && !a.Name.simple()) {
			return a, p.errorf("適用名には単独の名前または別名::スキーマ名が必要です")
		}
		a.Arguments, e = p.callArguments(formal)
	}
	return a, e
}

func (p *parser) parenthesized() (Atom, error) {
	if err := p.expect("("); err != nil {
		return Atom{}, err
	}
	if err := p.skipBreaks(); err != nil {
		return Atom{}, err
	}
	left, err := p.term(false)
	if err != nil {
		return Atom{}, err
	}
	if !left.List && left.Items[0].Uncertainty == NoUncertainty && len(left.Items[0].Atoms) > 1 && (p.tok.kind == "nl" || p.tok.syntax() == ")") {
		if err := p.skipBreaks(); err != nil {
			return Atom{}, err
		}
		return Atom{Group: &left.Items[0]}, p.expect(")")
	}
	r, err := p.relation(left, parenthesizedRelation)
	if err != nil {
		return Atom{}, err
	}
	if err := p.skipBreaks(); err != nil {
		return Atom{}, err
	}
	return Atom{RelationTerm: &r}, p.expect(")")
}

func (p *parser) callArguments(formal bool) ([]Argument, error) {
	args := []Argument{}
	if err := p.expect("("); err != nil {
		return nil, err
	}
	if err := p.skipBreaks(); err != nil {
		return nil, err
	}
	if p.tok.syntax() != ")" {
		for {
			arg, err := p.argument(formal)
			if err != nil {
				return nil, err
			}
			if arg.Keyword == "" && len(args) > 0 && args[len(args)-1].Keyword != "" {
				return nil, p.errorf("キーワード引数の後に位置引数は書けません")
			}
			args = append(args, arg)
			if err = p.skipBreaks(); err != nil {
				return nil, err
			}
			if p.tok.syntax() != "," {
				break
			}
			if err = p.next(); err != nil {
				return nil, err
			}
			if err = p.skipBreaks(); err != nil {
				return nil, err
			}
		}
	}
	return args, p.expect(")")
}

func (t token) emphasis() Emphasis {
	if t.kind == "symbol" && strings.HasPrefix(t.text, "*") {
		return Emphasis(len(t.text))
	}
	return NoEmphasis
}

func (t token) joinsComponents() bool {
	return t.syntax() == "+" || t.syntax() == "-"
}

// component parses an unmarked atom, ??, or one complete emphasized item.
func (p *parser) component() (Item, error) {
	var i Item
	marker := p.tok
	level := marker.emphasis()
	if level != NoEmphasis {
		if err := p.next(); err != nil {
			return i, err
		}
	}
	if p.tok.syntax() == "??" {
		i.Unknown = true
		if err := p.next(); err != nil {
			return i, err
		}
	} else {
		absent := false
		for {
			a, err := p.atom()
			if err != nil {
				return i, err
			}
			a.Absent = absent
			i.Atoms = append(i.Atoms, a)
			if level == NoEmphasis || !p.tok.joinsComponents() {
				break
			}
			absent = p.tok.syntax() == "-"
			if err = p.next(); err != nil {
				return i, err
			}
		}
	}
	if level != NoEmphasis {
		if err := p.expect(marker.text); err != nil {
			return i, err
		}
		if len(i.Atoms) == 1 {
			i.Atoms[0].Emphasis = level
		} else {
			i.Emphasis = level
		}
	}
	return i, nil
}

func (p *parser) item() (Item, error) {
	prediction := p.tok.syntax() == "?"
	if prediction {
		pos := p.tok.pos
		if err := p.next(); err != nil {
			return Item{}, err
		}
		if p.tok.pos.Line != pos.Line || p.tok.pos.Column != pos.Column+1 {
			return Item{}, p.errorf("? は項の先頭に密着させてください")
		}
	}
	i, e := p.component()
	if e != nil {
		return i, e
	}
	for p.tok.joinsComponents() {
		op := p.tok.text
		if i.Unknown || i.Emphasis != NoEmphasis {
			return i, p.errorf("%s の要素には名前・適用・項化した関係式が必要です", op)
		}
		if e = p.next(); e != nil {
			return i, e
		}
		part, err := p.component()
		if err != nil {
			return i, err
		}
		if len(part.Atoms) != 1 {
			return i, p.errorf("%s の要素には名前・適用・項化した関係式が必要です", op)
		}
		part.Atoms[0].Absent = op == "-"
		i.Atoms = append(i.Atoms, part.Atoms[0])
	}
	if prediction {
		if i.Unknown || p.tok.syntax() == "?" {
			return i, p.errorf("予測に ?? や末尾の ? は使えません")
		}
		i.Uncertainty = Prediction
	} else if p.tok.syntax() == "?" {
		if !p.adjacent() {
			return i, p.errorf("? は項の末尾に密着させてください")
		}
		if i.Unknown {
			return i, p.errorf("この項に ? は付けられません")
		}
		i.Uncertainty = Uncertain
		e = p.next()
	}
	return i, e
}
func (p *parser) startsList() bool {
	if p.tok.syntax() == "[" {
		return true
	}
	if p.tok.emphasis() == NoEmphasis {
		return false
	}
	look := *p
	return look.next() == nil && look.tok.syntax() == "["
}

func (t Term) hasUncertainItem() bool {
	for _, i := range t.Items {
		if i.Uncertainty != NoUncertainty {
			return true
		}
	}
	return false
}

func (p *parser) mappingTerm() (Term, error) {
	t, err := p.term(false)
	if err == nil && t.hasUncertainItem() {
		err = p.errorf("対応の項に ? は付けられません")
	}
	return t, err
}

func (p *parser) term(right bool) (Term, error) {
	if !p.startsList() {
		i, err := p.item()
		return Term{Items: []Item{i}}, err
	}
	marker := p.tok
	if marker.emphasis() != NoEmphasis {
		if err := p.next(); err != nil {
			return Term{}, err
		}
	}
	t, err := p.list(right)
	if err == nil && marker.emphasis() != NoEmphasis {
		t.Emphasis = marker.emphasis()
		err = p.expect(marker.text)
	}
	return t, err
}
func (p *parser) list(right bool) (Term, error) {
	var t Term
	var e error
	t.List = true
	if e = p.next(); e != nil {
		return t, e
	}
	if e = p.itemGap(right, nil); e != nil {
		return t, e
	}
	if p.tok.syntax() == "]" {
		return t, p.next()
	}
	for {
		i, err := p.item()
		if err != nil {
			return t, err
		}
		if err = p.itemGap(right, &i.Annotations); err != nil {
			return t, err
		}
		comma := p.tok.syntax() == ","
		if comma {
			if err = p.next(); err != nil {
				return t, err
			}
			if err = p.itemGap(right, &i.Annotations); err != nil {
				return t, err
			}
		}
		t.Items = append(t.Items, i)
		if !comma {
			return t, p.expect("]")
		}
		if p.tok.syntax() == "]" {
			return t, p.errorf("コンマの後に項が必要です")
		}
	}
}

func (p *parser) itemGap(right bool, notes *[]Annotation) error {
	if right {
		return p.listGap(notes)
	}
	return p.skipBreaks()
}

func (p *parser) attach(notes *[]Annotation) error {
	n := p.tok.annotation
	if prev := *notes; len(prev) > 0 && prev[len(prev)-1].HasComment && len(n.Tags) > 0 {
		return p.errorf("タグは注釈の前に書いてください")
	}
	*notes = append(*notes, n)
	return nil
}

// Both sides of a separating comma belong to the preceding item.
func (p *parser) listGap(notes *[]Annotation) error {
	detached := false
	for p.tok.kind == "nl" || p.tok.kind == "comment" {
		if p.tok.kind == "comment" && !detached {
			if notes == nil {
				return p.errorf("注釈の前にリストの項目が必要です")
			}
			if err := p.attach(notes); err != nil {
				return err
			}
		}
		newline := p.tok.kind == "nl"
		if err := p.next(); err != nil {
			return err
		}
		if newline && p.tok.kind == "nl" {
			detached = true
		}
	}
	return nil
}

func (p *parser) op() (Operator, bool, error) {
	var o Operator
	switch p.tok.syntax() {
	case ">", ":>", "~", "<>", "|", "->", "=>", ":=", ":", "-->", "==>", "x->", "x=>", "x-->", "x==>":
		o.Kind = p.tok.text
		return o, true, p.next()
	case "-[", "=[", "x-[", "x=[":
		start, negative := strings.CutPrefix(p.tok.text, "x")
		o.Kind = "-->"
		end := "->"
		if start == "=[" {
			o.Kind = "==>"
			end = "=>"
		}
		if negative {
			o.Kind = "x" + o.Kind
		}
		if e := p.next(); e != nil {
			return o, false, e
		}
		if p.tok.syntax() != "]" {
			n, e := p.path()
			if e != nil {
				return o, false, e
			}
			if !n.simple() && (start != "=[" || p.tok.syntax() != "(" || !n.callable()) {
				return o, false, p.errorf("ラベルの階層指定にはスキーマの適用が必要です")
			}
			o.Label = n.Parts[0]
			if start == "=[" && p.tok.syntax() == "(" {
				args, e := p.callArguments(false)
				if e != nil {
					return o, false, e
				}
				o.LabelCall = true
				o.LabelApplication = &Atom{Name: n, Arguments: args}
			}
		}
		if e := p.expect("]"); e != nil {
			return o, false, e
		}
		if !p.adjacent() {
			return o, false, p.errorf("矢印の終端に空白は使えません")
		}
		if e := p.expect(end); e != nil {
			return o, false, e
		}
		return o, true, nil
	}
	return o, false, nil
}

type relationContext int

const (
	statementRelation relationContext = iota
	argumentRelation
	parenthesizedRelation
)

func (p *parser) relation(left Term, context relationContext) (Relation, error) {
	r := Relation{Terms: []Term{left}}
	for {
		o, ok, e := p.op()
		if e != nil {
			return r, e
		}
		if !ok {
			break
		}
		if len(r.Operators) > 0 && (r.Terms[len(r.Terms)-1].List || len(r.Terms[len(r.Terms)-1].Items) != 1) {
			return r, p.errorf("連鎖の中間項にリストは使えません")
		}
		t, e := p.term(true)
		if e != nil {
			return r, e
		}
		r.Operators = append(r.Operators, o)
		r.Terms = append(r.Terms, t)
	}
	if len(r.Operators) == 0 {
		return r, p.errorf("関係演算子が必要です")
	}
	if len(r.Operators) > 1 && r.Terms[len(r.Terms)-1].List {
		return r, p.errorf("連鎖の末尾にリストは使えません")
	}
	// In a call a comma starts another argument. Inside a parenthesized
	// relation it separates items, even when surrounded by line breaks.
	if context != argumentRelation && len(r.Operators) == 1 {
		for {
			if context == parenthesizedRelation {
				if err := p.skipBreaks(); err != nil {
					return r, err
				}
			}
			if p.tok.syntax() != "," {
				break
			}
			if e := p.next(); e != nil {
				return r, e
			}
			if context == parenthesizedRelation {
				if err := p.skipBreaks(); err != nil {
					return r, err
				}
			}
			i, e := p.item()
			if e != nil {
				return r, e
			}
			r.Terms[1].Items = append(r.Terms[1].Items, i)
			r.Terms[1].List = true
		}
	}
	return r, nil
}

// Skip initial quoted text without decoding it. The description retains
// its original spelling, including doubled quotes, line breaks and '#'.
func (p *parser) skipQuotedDescription() error {
	for {
		p.advance(1)
		for {
			if p.off == len(p.src) {
				return p.errorf("定義の引用符が閉じられていません")
			}
			if p.src[p.off] != '"' {
				_, n := utf8.DecodeRuneInString(p.src[p.off:])
				p.advance(n)
				continue
			}
			p.advance(1)
			if p.off == len(p.src) || p.src[p.off] != '"' {
				break
			}
			p.advance(1)
		}
		// Previously quoted paths are now descriptions, including any quoted '#'.
		rest := strings.TrimLeft(p.src[p.off:], " \t")
		if !strings.HasPrefix(rest, ".") {
			return nil
		}
		rest = strings.TrimLeft(rest[1:], " \t")
		if !strings.HasPrefix(rest, "\"") {
			return nil
		}
		p.advance(len(p.src) - len(rest) - p.off)
	}
}

// A compact definition (x=[y]) shares its prefix with a transformation
// (x=[y]=>z). Applications and empty labels cannot be synonyms.
func (p *parser) startsDefinition() bool {
	if p.tok.syntax() != "=[" {
		return p.tok.syntax() == "="
	}
	look := *p
	if look.next() != nil || look.tok.syntax() == "]" {
		return false
	}
	if _, err := look.path(); err != nil {
		return true
	}
	return look.tok.syntax() != "(" && !(look.tok.syntax() == "]" && strings.HasPrefix(look.src[look.off:], "=>"))
}

// synonymList accepts the opening bracket either separately or as part of "=[".
func (p *parser) synonymList() ([]Name, [][]Annotation, error) {
	if p.tok.syntax() == "=" {
		if err := p.next(); err != nil {
			return nil, nil, err
		}
		if err := p.skipBreaks(); err != nil {
			return nil, nil, err
		}
		if p.tok.syntax() != "[" {
			return nil, nil, p.errorf("同義語のリストが必要です")
		}
	}
	list, err := p.list(true)
	if err != nil {
		return nil, nil, err
	}
	if len(list.Items) == 0 {
		return nil, nil, p.errorf("同義語のリストを空にはできません")
	}
	paths := make([]Name, 0, len(list.Items))
	annotations := make([][]Annotation, 0, len(list.Items))
	for _, item := range list.Items {
		if len(item.Atoms) != 1 || item.Uncertainty != NoUncertainty || item.Atoms[0].Emphasis != NoEmphasis ||
			item.Atoms[0].Arguments != nil || len(item.Atoms[0].Name.Parts) == 0 {
			return nil, nil, p.errorf("同義語には名前または階層名が必要です")
		}
		paths = append(paths, item.Atoms[0].Name)
		annotations = append(annotations, item.Annotations)
	}
	return paths, annotations, nil
}

// Preserve the single-name fields for callers reading one synonym.
func singleSynonym(paths []Name) (string, Name) {
	if len(paths) != 1 {
		return "", Name{}
	}
	n := paths[0]
	text := strings.Join(n.Parts, ".")
	if n.Realm != "" {
		text = n.Realm + "::" + text
		if n.World != "" {
			text = n.World + "." + text
		}
	}
	return text, n
}

func (p *parser) definitionText() (string, error) {
	if p.off == len(p.src) {
		return "", p.errorf("説明が必要です")
	}
	start := p.off
	if p.src[start] == '\'' {
		return "", p.errorf("説明の先頭にシングルクォートは使えません")
	}
	if p.src[start] == '"' {
		if err := p.skipQuotedDescription(); err != nil {
			return "", err
		}
	}
	for p.off < len(p.src) && p.src[p.off] != '\n' && p.src[p.off] != '\r' && p.src[p.off] != '#' && p.src[p.off] != '^' {
		_, n := utf8.DecodeRuneInString(p.src[p.off:])
		p.advance(n)
	}
	s := strings.Trim(p.src[start:p.off], " \t")
	if s == "" {
		return "", p.errorf("定義の右辺を空にはできません")
	}
	return s, p.scan()
}
func (p *parser) view(e *Entry) error {
	if e.Kind == "define" || p.tok.syntax() != "^" {
		return nil
	}
	if err := p.next(); err != nil {
		return err
	}
	name, err := p.name()
	if err != nil {
		return err
	}
	e.View = name
	return nil
}

func (p *parser) entry() (Entry, error) {
	// A leading run can enclose the left term or the entire relation.
	// Only commit to the latter once we see an operator inside the run.
	marker := p.tok
	if level := marker.emphasis(); level != NoEmphasis {
		look := *p
		if err := look.next(); err != nil {
			return Entry{}, err
		}
		left, err := look.term(false)
		if err == nil && !look.startsDefinition() && isOp(look.tok.syntax()) {
			*p = look
			r, err := p.relation(left, statementRelation)
			if err != nil {
				return Entry{}, err
			}
			e := Entry{Position: marker.pos, Kind: "relation", Left: left, Relation: &r, Emphasis: level}
			return e, p.expect(marker.text)
		}
	}

	e := Entry{Position: p.tok.pos}
	var err error
	e.Left, err = p.term(false)
	if err != nil {
		return e, err
	}
	definition := p.startsDefinition()
	relation := isOp(p.tok.syntax())
	if (definition || !relation) && e.Left.hasUncertainItem() {
		return e, p.errorf("未確定の左辺には関係演算子が必要です")
	}
	if definition {
		e.Kind = "definition"
		if p.tok.syntax() == "=" {
			p.skipSpace()
		}
		if p.tok.syntax() == "=[" || strings.HasPrefix(p.src[p.off:], "[") {
			e.SynonymPaths, e.SynonymAnnotations, err = p.synonymList()
			e.Synonym = err == nil
			e.Description, e.SynonymPath = singleSynonym(e.SynonymPaths)
			return e, err
		}
		e.Description, err = p.definitionText()
		if err == nil && p.parameters[e.Description] {
			e.ParameterRef = e.Description
			e.Description = ""
		}
		return e, err
	}
	if p.tok.syntax() == "~>" {
		e.Kind = "mapping"
		if err = p.next(); err != nil {
			return e, err
		}
		e.Right, err = p.mappingTerm()
		return e, err
	}
	if relation {
		var r Relation
		r, err = p.relation(e.Left, statementRelation)
		if err != nil {
			return e, err
		}
		e.Kind = "relation"
		e.Relation = &r
		if p.tok.syntax() == "~>" {
			e.Kind = "mapping"
			if err = p.next(); err != nil {
				return e, err
			}
			var t Term
			t, err = p.term(false)
			if err != nil {
				return e, err
			}
			var rr Relation
			rr, err = p.relation(t, statementRelation)
			e.RightRelation = &rr
		}
		return e, err
	}
	if e.Left.List || len(e.Left.Items) != 1 || len(e.Left.Items[0].Atoms) != 1 || e.Left.Items[0].Atoms[0].Arguments == nil {
		return e, p.errorf("単独の適用文が必要です")
	}
	e.Kind = "application"
	e.Emphasis = e.Left.Items[0].Atoms[0].Emphasis
	return e, nil
}

// A mapping detail is either a plain term pair or a mapping of relations.
func (p *parser) mapChild() (Entry, error) {
	look := *p
	if entry, err := look.entry(); err == nil && entry.RightRelation != nil {
		*p = look
		return entry, nil
	}
	entry := Entry{Kind: "relation", Position: p.tok.pos}
	left, err := p.mappingTerm()
	if err != nil {
		return entry, err
	}
	if err = p.expect("->"); err != nil {
		return entry, err
	}
	right, err := p.mappingTerm()
	if err != nil {
		return entry, err
	}
	entry.Left = left
	entry.Relation = &Relation{Terms: []Term{left, right}, Operators: []Operator{{Kind: "->"}}}
	return entry, nil
}
func isOp(s string) bool {
	switch s {
	case ">", ":>", "~", "<>", "|", "->", "=>", ":=", ":", "-->", "==>", "x->", "x=>", "x-->", "x==>", "-[", "=[", "x-[", "x=[":
		return true
	}
	return false
}
func (p *parser) metadata() (Metadata, error) {
	var m Metadata
	var e error
	at := p.tok.pos
	if e = p.expect("@"); e != nil {
		return m, e
	}
	if p.tok.pos.Line != at.Line || p.tok.pos.Column != at.Column+1 {
		return m, p.errorf("@ の直後に名前が必要です")
	}
	m.Name, e = p.name()
	if e != nil {
		return m, e
	}
	if p.tok.kind == "nl" || p.tok.kind == "comment" || p.tok.kind == "eof" {
		return m, nil
	}
	if !p.adjacent() {
		return m, p.errorf("名前の直後に ( が必要です")
	}
	if e = p.expect("("); e != nil {
		return m, e
	}
	m.Value, e = p.name()
	if e != nil {
		return m, e
	}
	e = p.expect(")")
	return m, e
}

// nextStatement reads the first token of a line, where a Doc comment can start.
// Ordinary term lexing still handles quoted names inside expressions and lists.
func (p *parser) nextStatement() error {
	rest := p.src[p.off:]
	line := strings.TrimLeft(rest, " \t")
	if !strings.HasPrefix(line, docDelimiter) {
		if raw, _, ok := splitPair(line); ok {
			p.skipSpace()
			pos := Position{p.line, p.col}
			p.advance(len(raw))
			p.tok = token{kind: "pair", text: raw, pos: pos, end: p.off}
			return nil
		}
		return p.next()
	}
	indent := len(rest) - len(line)
	pos := Position{p.line, p.col + indent}
	line, _, _ = strings.Cut(line, "\n")
	end := p.off + indent + len(line)
	content := strings.TrimRight(line[len(docDelimiter):], " \t\r")
	var text string
	if content == "" {
		textStart := end + 1
		for close := textStart; ; close = end + 1 {
			if close >= len(p.src) {
				return fmt.Errorf("%d:%d: 閉じる %s が必要です", pos.Line, pos.Column, docDelimiter)
			}
			closingLine, _, _ := strings.Cut(p.src[close:], "\n")
			end = close + len(closingLine)
			if strings.Trim(closingLine, " \t\r") == docDelimiter {
				text = p.src[textStart:close]
				break
			}
		}
	} else {
		var trailing string
		var closed bool
		text, trailing, closed = strings.Cut(content, docDelimiter)
		if !closed || trailing != "" {
			return p.next()
		}
	}
	if end < len(p.src) {
		end++ // Consume the newline after the closing delimiter.
	}
	p.advance(end - p.off)
	p.tok = token{kind: "doc_comment", text: text, pos: pos, end: p.off}
	return nil
}

func (p *parser) lineEnd() error {
	if p.tok.kind == "comment" {
		if e := p.next(); e != nil {
			return e
		}
	}
	if p.tok.kind == "nl" {
		return p.nextStatement()
	}
	if p.tok.kind != "eof" {
		return p.errorf("行末が必要です")
	}
	return nil
}

func (p *parser) leadingDocComments() ([]DocComment, error) {
	var comments []DocComment
	for p.tok.kind == "doc_comment" {
		comments = append(comments, DocComment{Text: p.tok.text, Position: p.tok.pos})
		if err := p.nextStatement(); err != nil {
			return nil, err
		}
	}
	return comments, nil
}

// Read the inline annotation and consecutive annotation lines. A real blank
// line stays in the token stream and ends ownership, unlike an empty ##.
func (p *parser) annotatedEnd(notes *[]Annotation, docs *[]DocComment) error {
	if p.tok.kind == "comment" {
		if err := p.attach(notes); err != nil {
			return err
		}
	}
	if err := p.lineEnd(); err != nil {
		return err
	}
	if docs != nil {
		var err error
		*docs, err = p.leadingDocComments()
		if err != nil {
			return err
		}
	}
	for p.tok.kind == "comment" {
		if err := p.attach(notes); err != nil {
			return err
		}
		if err := p.lineEnd(); err != nil {
			return err
		}
	}
	return nil
}

// Parse parses UTF-8 Mitema source. Errors include a one-based source position.
func Parse(src string) (*File, error) {
	if !utf8.ValidString(src) {
		return nil, fmt.Errorf("入力が UTF-8 ではありません")
	}
	for offset := 0; offset < len(src); {
		i := strings.IndexByte(src[offset:], '\r')
		if i < 0 {
			break
		}
		i += offset
		if i+1 == len(src) || src[i+1] != '\n' {
			line := strings.Count(src[:i], "\n") + 1
			start := strings.LastIndexByte(src[:i], '\n') + 1
			return nil, fmt.Errorf("%d:%d: 単独の CR は使えません", line, utf8.RuneCountInString(src[start:i])+1)
		}
		offset = i + 2
	}
	p := &parser{src: src, line: 1, col: 1}
	f := &File{Worlds: []World{{Realms: []Realm{{}}}}}
	world := &f.Worlds[0]
	realm := &world.Realms[0]
	if e := p.nextStatement(); e != nil {
		return nil, e
	}
	var theme *Theme
	var sec *Section
	var meta []Metadata
	var block, parentDefine *Entry
	var sawWorldMarker, sawRealmMarker bool
	var firstLine int
	descriptions := make(map[descriptionKey]lineSpan)
	var omitted []lineSpan
	for p.tok.kind != "eof" {
		if len(meta) == 0 {
			firstLine = p.tok.pos.Line
		}
		if len(meta) > 0 && (p.tok.kind == "nl" || p.tok.kind == "comment") {
			return nil, p.errorf("メタデータの直後に対象が必要です")
		}
		if p.tok.kind == "nl" {
			if e := p.nextStatement(); e != nil {
				return nil, e
			}
			continue
		}
		if theme == nil && p.tok.kind != "world" && p.tok.kind != "realm" && p.tok.kind != "doc_comment" {
			// Declaration Doc comments are consumed with their header below.
			if sawWorldMarker && !sawRealmMarker {
				return nil, p.errorf("ワールド直下には Doc コメントとレルム宣言のみ置けます")
			}
			if p.tok.syntax() != "open" && p.tok.syntax() != "[[" && p.tok.syntax() != "@" {
				return nil, p.errorf("レルム直下には Doc コメント、open 宣言、テーマ宣言のみ置けます")
			}
		}
		if p.tok.kind == "comment" {
			if e := p.lineEnd(); e != nil {
				return nil, e
			}
			continue
		}
		if theme == nil && p.tok.syntax() == "open" {
			if len(meta) > 0 {
				return nil, p.errorf("open にメタデータは付けられません")
			}
			o, err := p.openRealm()
			if err != nil {
				return nil, err
			}
			realm.Opens = append(realm.Opens, o)
			continue
		}
		if p.tok.kind == "world" || p.tok.kind == "realm" {
			p.opens = nil
			if block != nil || len(meta) > 0 {
				return nil, p.errorf("この位置にワールドやレルムの宣言は置けません")
			}
			openingWorld := p.tok.kind == "world"
			if openingWorld {
				if sawWorldMarker || sawRealmMarker || theme != nil || len(realm.Opens) > 0 {
					f.Worlds = append(f.Worlds, World{Realms: []Realm{{}}})
					world = &f.Worlds[len(f.Worlds)-1]
				}
				world.Name = p.tok.text
				realm = &world.Realms[0]
				sawWorldMarker, sawRealmMarker = true, false
			} else {
				if sawRealmMarker || theme != nil || len(realm.Opens) > 0 {
					world.Realms = append(world.Realms, Realm{})
					realm = &world.Realms[len(world.Realms)-1]
				}
				realm.Name = p.tok.text
				sawRealmMarker = true
			}
			theme, sec = nil, nil
			if err := p.next(); err != nil {
				return nil, err
			}
			if err := p.lineEnd(); err != nil {
				return nil, err
			}
			comments, err := p.leadingDocComments()
			if err != nil {
				return nil, err
			}
			if openingWorld {
				world.DocComments = comments
				continue
			}
			realm.DocComments = comments
			if len(comments) > 0 {
				realm.Header = &comments[0].Text
			}
			continue
		}
		if p.tok.kind == "doc_comment" {
			if block == nil || block.Kind != "define" || len(meta) > 0 {
				return nil, p.errorf("この位置に Doc コメントは置けません")
			}
			block.DocComments = append(block.DocComments, DocComment{Text: p.tok.text, Position: p.tok.pos})
			if e := p.nextStatement(); e != nil {
				return nil, e
			}
			continue
		}
		if p.tok.syntax() == "@" {
			m, e := p.metadata()
			if e != nil {
				return nil, e
			}

			if p.tok.kind == "comment" {
				m.Annotations = append(m.Annotations, p.tok.annotation)
			}
			meta = append(meta, m)
			if e = p.lineEnd(); e != nil {
				return nil, e
			}
			continue
		}
		if p.tok.syntax() == "[[" {
			pos := p.tok.pos
			if block != nil {
				return nil, p.errorf("ブロック内でテーマを変更できません")
			}
			if e := p.next(); e != nil {
				return nil, e
			}
			n, e := p.name()
			if e != nil {
				return nil, e
			}
			if e = p.expect("]]"); e != nil {
				return nil, e
			}

			realm.Themes = append(realm.Themes, Theme{Position: pos, Name: n, Metadata: meta})
			theme = &realm.Themes[len(realm.Themes)-1]
			sec = nil
			meta = nil
			if e = p.annotatedEnd(&theme.Annotations, &theme.DocComments); e != nil {
				return nil, e
			}
			continue
		}
		if p.tok.syntax() == "}" {
			if block == nil || len(meta) > 0 {
				return nil, p.errorf("対応するブロックがありません")
			}
			if e := p.next(); e != nil {
				return nil, e
			}
			if e := p.view(block); e != nil {
				return nil, e
			}
			if e := p.annotatedEnd(&block.Annotations, nil); e != nil {
				return nil, e
			}
			if block.Kind == "define" {
				p.parameters = nil
			}
			block, parentDefine = parentDefine, nil
			continue
		}
		// A section is a bracketed path on a line by itself; otherwise it is a list term.
		if p.tok.syntax() == "[" && block == nil {
			save := *p
			if e := p.next(); e != nil {
				return nil, e
			}
			path, e := p.dottedName()
			if e == nil && p.tok.syntax() == "]" {
				e = p.next()
				if e == nil && (p.tok.kind == "nl" || p.tok.kind == "comment" || p.tok.kind == "eof") {
					theme.Sections = append(theme.Sections, Section{Position: save.tok.pos, Path: path, Metadata: meta})
					sec = &theme.Sections[len(theme.Sections)-1]
					meta = nil
					if e = p.annotatedEnd(&sec.Annotations, &sec.DocComments); e != nil {
						return nil, e
					}
					continue
				}
			}
			*p = save
		}
		var entry Entry
		var e error
		if block != nil && block.Kind == "mapping" {
			entry, e = p.mapChild()
			if e != nil {
				return nil, e
			}
		} else if p.tok.kind == "pair" {
			entry, e = p.juxtaposition()
			if e != nil {
				return nil, e
			}
		} else if p.defineStart() {
			if block != nil {
				return nil, p.errorf("define はテーマまたはセクションに書いてください")
			}
			entry, e = p.declaration()
			if e != nil {
				return nil, e
			}
		} else {
			entry, e = p.entry()
			if e != nil {
				return nil, e
			}
		}
		if e = p.view(&entry); e != nil {
			return nil, e
		}
		entry.Metadata = meta
		lastLine := p.tok.pos.Line
		meta = nil

		opens := (entry.Kind == "define" || entry.Kind == "mapping") && entry.View == "" && p.tok.syntax() == "{"
		if opens {
			if entry.Kind == "mapping" && entry.RightRelation != nil {
				return nil, p.errorf("この対応にはブロックを置けません")
			}
			if entry.Kind == "mapping" {
				entry.Children = []Entry{} // Distinguish an empty block from an omitted block.
			}
			if e = p.next(); e != nil {
				return nil, e
			}
			if p.tok.kind == "comment" {
				return nil, p.errorf("ブロックの開始行に注釈は書けません")
			}
			if e = p.lineEnd(); e != nil {
				return nil, e
			}
			if p.tok.kind == "comment" {
				return nil, p.errorf("注釈の前にブロック内の記述が必要です")
			}
		} else if e = p.annotatedEnd(&entry.Annotations, nil); e != nil {
			return nil, e
		}
		if isDescription(entry) {
			key := descriptionKey{world: world.Name, realm: realm.Name, theme: theme.Name, term: termKey(entry.Left), view: entry.View}
			if sec != nil {
				key.path = fmt.Sprintf("%q", sec.Path.Parts)
			}
			if block != nil {
				key.block = block.Position
			}
			if prev, ok := descriptions[key]; ok {
				omitted = append(omitted, prev)
			}
			if n := len(entry.Annotations); n > 0 {
				lastLine = entry.Annotations[n-1].Position.Line
			}
			descriptions[key] = lineSpan{firstLine, lastLine}
		}
		if block != nil {
			block.Children = append(block.Children, entry)
			if opens {
				parentDefine = block
				block = &block.Children[len(block.Children)-1]
			}
		} else if sec != nil {
			sec.Entries = append(sec.Entries, entry)
			if opens {
				block = &sec.Entries[len(sec.Entries)-1]
			}
		} else {
			theme.Entries = append(theme.Entries, entry)
			if opens {
				block = &theme.Entries[len(theme.Entries)-1]
			}
		}
	}
	if block != nil {
		return nil, p.errorf("ブロックが閉じられていません")
	}
	if len(meta) > 0 {
		return nil, p.errorf("メタデータの対象がありません")
	}
	f.Annotations = p.comments
	if err := ValidateHeadings(f); err != nil {
		return nil, err
	}
	if len(omitted) > 0 {
		// Reparse once so positions and detached annotations match the saved text.
		return Parse(withoutLines(src, omitted))
	}
	f.source = src
	return f, nil
}
