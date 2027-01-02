// Package mitema parses Mitema definition files into a syntax tree.
package mitema

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Position identifies a location in the input (lines and columns start at one).
type Position struct{ Line, Column int }

// Paragraph is one two-space comment, with the indentation removed from each line.
type Paragraph struct {
	Position Position
	Text     string
}

type Annotation struct {
	Tags     []string // Tag names in source order, without their leading #.
	Text     *string  // nil without ##. A bare ## points to an empty string.
	Position Position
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
// Emphasis and Uncertainty apply only to Name. Terms retain their own markers.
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
	Kind  string
	Label *Atom // nil for no label. A non-nil Arguments slice identifies a call.
}
type Relation struct {
	Terms     []Term
	Operators []Operator
}

type ArgumentDefinition struct {
	Left               Term
	SynonymPaths       []Name         // Always nonempty for a definition argument.
	SynonymAnnotations [][]Annotation // Indexed by occurrence in SynonymPaths.
}

const worldMarker = "----"
const realmMarker = "==="
const scopeMarker = "--"

// Entry represents one source statement. A define stores its definition in Description
// and body expressions in Children.
type Entry struct {
	ScopeOfApplication string   // Name after --, empty when omitted.
	Pair               *[2]Cell // Left and right cells of a juxtaposition.
	Emphasis           Emphasis // Whole relation only. A standalone call keeps its emphasis on the atom.
	Signature          *Atom
	Like               Name // Model path for a define, empty when omitted.
	ParameterRef       string
	Kind               string
	Metadata           []Metadata
	Annotations        []Annotation
	Left               Term           // Definitions, standalone calls and term mappings. Relations use Relation.Terms[0].
	Description        string         // Description after = or comments directly inside define.
	SynonymPaths       []Name         // Nonempty only for a synonym definition.
	SynonymAnnotations [][]Annotation // Indexed by occurrence in SynonymPaths.
	Relation           *Relation
	Right              Term
	RightRelation      *Relation
	Children           []Entry
	Comments           []Paragraph // Inside a mapping block, separate from its details.
	Position           Position
}
type Section struct {
	Position    Position
	Path        Name
	Metadata    []Metadata
	Annotations []Annotation
	Comments    []Paragraph
	Entries     []Entry
}

// Theme holds one [[name]] heading and its contents.
type Theme struct {
	Position    Position
	Name        string
	Metadata    []Metadata
	Annotations []Annotation
	Comments    []Paragraph
	Entries     []Entry
	Sections    []Section
}

// Realm holds one occurrence of a realm, including an implicit unnamed realm.
type Realm struct {
	Opens       []Open
	Name        string // Empty for the unnamed realm.
	Annotations []Annotation
	Comments    []Paragraph
	Themes      []Theme
}

// World groups realms in source order, including the implicit unnamed realm.
type World struct {
	Name        string
	Annotations []Annotation
	Comments    []Paragraph
	Realms      []Realm
}

// File retains the source and all tags and ## annotations, including unattached ones.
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
	pairSep    int // Byte offset of || in a pair token, negative for invalid pairs.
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
			text = strings.TrimLeft(text, " \t")
			note.Text = &text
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
		if r == ' ' || r == '\t' || r == '\r' || r == '\n' || strings.ContainsRune("*[](){}.,/+?:=@\"#<>-|~", r) {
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
		return p.scan()
	}
	if !prev.canEndTerm() {
		return nil
	}
	look := *p
	if look.scanAfter(prev) != nil {
		return nil
	}
	t := look.tok
	if t.joinsComponents() || t.syntax() == "~>" || (isOp(t.syntax()) && !look.startsDefinition()) {
		// A row starting with || is not a continuation with the | operator.
		if _, _, pair := splitPair(p.src[p.off:]); !pair {
			*p = look
		}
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
	if c == '\r' { // Parse validates CRLF even in definition text.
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
		if strings.Trim(p.src[lineStart:start], " \t") == "" && isNamespaceLine(line) {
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
	for _, op := range []string{"~>", "[[", "]]", "??", "-->", scopeMarker, "==>", "-[", "=[", "<>", "->", "=>", "::", ":=", ":>"} {
		if strings.HasPrefix(p.src[start:], op) {
			p.advance(len(op))
			p.tok = token{text: op, kind: "symbol", pos: pos, end: p.off}
			return nil
		}
	}
	if strings.ContainsRune("[](){}.,/+-?:=@\"<>|~", rune(c)) {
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
	if p.tok.kind == "comment" && len(p.tok.annotation.Tags) > 0 {
		return "", p.errorf("タグは名前に使えません。# を含む名前はダブルクォートで囲んでください")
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
		err = p.listEnd(marker.text, right, len(t.Items))
	}
	return t, err
}

const singleItemOperatorError = "一項リストを左辺にする場合は、リストの末尾と同じ行に演算子を書いてください"

// A one-item left list cannot continue before its operator, even when
// the list ends with an emphasis marker. Breaks inside the list are fine.
func (p *parser) listEnd(mark string, right bool, size int) error {
	line := p.tok.pos.Line
	if err := p.expect(mark); err != nil {
		return err
	}
	if !right && size == 1 && p.tok.pos.Line != line {
		return p.errorf(singleItemOperatorError)
	}
	return nil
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
			return t, p.listEnd("]", right, len(t.Items))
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
	if prev := *notes; len(prev) > 0 && prev[len(prev)-1].Text != nil && len(n.Tags) > 0 {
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
	s := p.tok.syntax()
	if !isOp(s) {
		return Operator{}, false, nil
	}
	if strings.HasSuffix(s, "[") {
		var o Operator
		start, negative := strings.CutPrefix(s, "x")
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
			o.Label = &Atom{Name: n}
			if start == "=[" && p.tok.syntax() == "(" {
				o.Label.Arguments, e = p.callArguments(false)
				if e != nil {
					return o, false, e
				}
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
	return Operator{Kind: s}, true, p.next()
}

type relationContext int

const (
	statementRelation relationContext = iota
	argumentRelation
	parenthesizedRelation
)

// Mixed enumerations are errors even in juxtaposition cells, where other
// failed relation parses fall back to text.
type mixedEnumerationError struct{ pos Position }

func (e mixedEnumerationError) Error() string {
	return fmt.Sprintf("%d:%d: 同じ右辺で角括弧による列挙と省略記法は併用できません", e.pos.Line, e.pos.Column)
}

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
		if len(r.Operators) > 0 && r.Terms[len(r.Terms)-1].List {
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
		// Shorthand also sets List once its second item has been read.
		bracketed := r.Terms[1].List
		for {
			if context == parenthesizedRelation {
				if err := p.skipBreaks(); err != nil {
					return r, err
				}
			}
			if p.tok.syntax() != "," {
				break
			}
			comma := p.tok.pos
			if e := p.next(); e != nil {
				return r, e
			}
			if context == parenthesizedRelation {
				if err := p.skipBreaks(); err != nil {
					return r, err
				}
			}
			if bracketed || p.startsList() {
				return r, mixedEnumerationError{comma}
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
		// Keep '#' literal in each quoted component of a dotted description.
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

// Descriptions and juxtaposition cells bypass the lexer. Only a run of
// exactly two hyphens can introduce a scope of application. Keep --> and ---- intact.
func startsScopeMarker(src string, at int) bool {
	s := src[at:]
	return strings.HasPrefix(s, scopeMarker) && (at == 0 || src[at-1] != '-') &&
		!strings.HasPrefix(s, "---") && !strings.HasPrefix(s, "-->")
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
	for p.off < len(p.src) && p.src[p.off] != '\n' && p.src[p.off] != '\r' && p.src[p.off] != '#' && !startsScopeMarker(p.src, p.off) {
		_, n := utf8.DecodeRuneInString(p.src[p.off:])
		p.advance(n)
	}
	s := strings.Trim(p.src[start:p.off], " \t")
	if s == "" {
		return "", p.errorf("定義の右辺を空にはできません")
	}
	return s, p.scan()
}
func (p *parser) readScopeOfApplication(e *Entry) error {
	if e.Kind == "define" || p.tok.syntax() != scopeMarker {
		return nil
	}
	if err := p.next(); err != nil {
		return err
	}
	name, err := p.name()
	if err != nil {
		return err
	}
	e.ScopeOfApplication = name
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
			e := Entry{Position: marker.pos, Kind: "relation", Relation: &r, Emphasis: level}
			return e, p.expect(marker.text)
		}
	}

	e := Entry{Position: p.tok.pos}
	left, err := p.term(false)
	if err != nil {
		return e, err
	}
	definition := p.startsDefinition()
	relation := isOp(p.tok.syntax())
	if (definition || !relation) && left.hasUncertainItem() {
		return e, p.errorf("未確定の左辺には関係演算子が必要です")
	}
	if definition {
		e.Kind = "definition"
		e.Left = left
		if p.tok.syntax() == "=" {
			p.skipSpace()
		}
		if p.tok.syntax() == "=[" || strings.HasPrefix(p.src[p.off:], "[") {
			e.SynonymPaths, e.SynonymAnnotations, err = p.synonymList()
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
		e.Left = left
		if err = p.next(); err != nil {
			return e, err
		}
		e.Right, err = p.mappingTerm()
		return e, err
	}
	if relation {
		r, err := p.relation(left, statementRelation)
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
	if left.List || len(left.Items[0].Atoms) != 1 || left.Items[0].Atoms[0].Arguments == nil {
		return e, p.errorf("単独の適用文が必要です")
	}
	e.Kind = "application"
	e.Left = left
	return e, nil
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

// At a statement boundary only, exactly two ASCII spaces introduce a comment.
// Keep a slice of the source and leave the final newline for annotation handling.
func (p *parser) scanProse() bool {
	src := p.src[p.off:]
	end := p.off
	for {
		body, ok := strings.CutPrefix(src, "  ")
		if !ok || body == "" || strings.IndexByte(" \t\r\n#", body[0]) >= 0 {
			break
		}
		line, next, more := strings.Cut(body, "\n")
		line = strings.TrimSuffix(line, "\r")
		end = len(p.src) - len(body) + len(line)
		if !more {
			break
		}
		src = next
	}
	if end == p.off {
		return false
	}
	pos := Position{p.line, p.col + 2}
	raw := p.src[p.off+2 : end]
	p.advance(end - p.off)
	p.tok = token{kind: "prose", text: raw, pos: pos, end: end}
	return true
}

func isNamespaceLine(line string) bool {
	for _, marker := range []string{worldMarker, realmMarker} {
		if rest, ok := strings.CutPrefix(line, marker); ok && (rest == "" || rest[0] == ' ' || rest[0] == '\t') {
			return true
		}
	}
	return false
}

func (p *parser) nextStatement() error {
	if p.scanProse() {
		return nil
	}
	if raw, sep, ok := splitPair(p.src[p.off:]); ok {
		p.skipSpace()
		pos := Position{p.line, p.col}
		p.advance(len(raw))
		p.tok = token{kind: "pair", text: raw, pairSep: sep, pos: pos, end: p.off}
		return nil
	}
	return p.next()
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

// Read the inline annotation and consecutive annotation lines. A real blank
// line stays in the token stream and ends ownership, unlike an empty ##.
func (p *parser) annotatedEnd(notes *[]Annotation, tagsOnly bool) error {
	for {
		if p.tok.kind == "comment" {
			if tagsOnly && p.tok.annotation.Text != nil {
				return p.errorf("define 宣言に ## 注釈は付けられません。定義は本文に半角スペース2個下げて書いてください")
			}
			if err := p.attach(notes); err != nil {
				return err
			}
		}
		if err := p.lineEnd(); err != nil {
			return err
		}
		if p.tok.kind != "comment" {
			return nil
		}
	}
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
	var omitted, paragraphs []lineSpan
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
		if p.tok.kind == "prose" {
			if len(meta) > 0 {
				return nil, p.errorf("コメントにメタデータは付けられません")
			}
			text := strings.ReplaceAll(p.tok.text, "\r\n", "\n")
			para := Paragraph{Position: p.tok.pos, Text: strings.ReplaceAll(text, "\n  ", "\n")}
			switch {
			case block != nil && block.Kind == "define":
				if block.Description != "" {
					block.Description += "\n\n"
				}
				block.Description += para.Text
			case block != nil:
				block.Comments = append(block.Comments, para)
			case sec != nil:
				sec.Comments = append(sec.Comments, para)
			case theme != nil:
				theme.Comments = append(theme.Comments, para)
			case sawWorldMarker && !sawRealmMarker:
				world.Comments = append(world.Comments, para)
			default:
				realm.Comments = append(realm.Comments, para)
			}
			paragraphs = append(paragraphs, lineSpan{firstLine, p.line})
			if err := p.next(); err != nil {
				return nil, err
			}
			continue
		}
		if theme == nil && p.tok.kind != "world" && p.tok.kind != "realm" {
			if sawWorldMarker && !sawRealmMarker {
				return nil, p.errorf("ワールド直下にはコメント、注釈、レルム宣言のみ置けます")
			}
			if p.tok.syntax() != "open" && p.tok.syntax() != "[[" && p.tok.syntax() != "@" {
				return nil, p.errorf("レルム直下にはコメント、注釈、open 宣言、テーマ宣言のみ置けます")
			}
		}
		if p.tok.kind == "comment" {
			if e := p.lineEnd(); e != nil {
				return nil, e
			}
			continue
		}
		if theme == nil && p.tok.syntax() == "open" {
			if p.tok.pos.Column != 1 {
				return nil, p.errorf("open は行頭から書いてください")
			}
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
			if p.tok.pos.Column != 1 {
				return nil, p.errorf("ワールドとレルムは行頭から書いてください")
			}
			p.opens = nil
			if block != nil || len(meta) > 0 {
				return nil, p.errorf("この位置にワールドやレルムの宣言は置けません")
			}
			// An introductory comment belongs to the initial unnamed realm.
			usedRealm := sawRealmMarker || theme != nil || len(realm.Opens) > 0 || len(realm.Comments) > 0
			openingWorld := p.tok.kind == "world"
			if openingWorld {
				if sawWorldMarker || usedRealm {
					f.Worlds = append(f.Worlds, World{Realms: []Realm{{}}})
					world = &f.Worlds[len(f.Worlds)-1]
				}
				world.Name = p.tok.text
				realm = &world.Realms[0]
				sawWorldMarker, sawRealmMarker = true, false
			} else {
				if usedRealm {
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
			target := &realm.Annotations
			if openingWorld {
				target = &world.Annotations
			}
			if err := p.annotatedEnd(target, false); err != nil {
				return nil, err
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
			if p.tok.pos.Column != 1 {
				return nil, p.errorf("テーマは行頭から書いてください")
			}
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
			if e = p.annotatedEnd(&theme.Annotations, false); e != nil {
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
			if e := p.readScopeOfApplication(block); e != nil {
				return nil, e
			}
			if p.tok.kind == "comment" {
				return nil, p.errorf("ブロックの終了行に注釈は書けません")
			}
			if e := p.lineEnd(); e != nil {
				return nil, e
			}
			if p.tok.kind == "comment" {
				return nil, p.errorf("ブロックの直後に注釈は書けません")
			}
			if block.Kind == "define" {
				p.parameters = nil
			}
			block, parentDefine = parentDefine, nil
			continue
		}
		// Decide on the physical line, before next can join a following operator.
		if p.tok.syntax() == "[" && block == nil && p.tok.pos.Column == 1 {
			save := *p
			if e := p.next(); e != nil {
				return nil, e
			}
			path, e := p.dottedName()
			if e == nil && p.tok.syntax() == "]" {
				e = p.scan()
				if e == nil && (p.tok.kind == "nl" || p.tok.kind == "comment" || p.tok.kind == "eof") {
					theme.Sections = append(theme.Sections, Section{Position: save.tok.pos, Path: path, Metadata: meta})
					sec = &theme.Sections[len(theme.Sections)-1]
					meta = nil
					if e = p.annotatedEnd(&sec.Annotations, false); e != nil {
						return nil, e
					}
					if p.tok.pos.Line == sec.Position.Line+1 && (isOp(p.tok.syntax()) || p.tok.syntax() == "~>" || p.tok.syntax() == "=") {
						return nil, p.errorf(singleItemOperatorError)
					}
					continue
				}
			}
			*p = save
		}
		var entry Entry
		var e error
		if p.defineStart() {
			if p.tok.pos.Column != 1 {
				return nil, p.errorf("define は行頭から書いてください")
			}
			if block != nil {
				return nil, p.errorf("define はテーマまたはセクションに書いてください")
			}
			entry, e = p.declaration()
		} else if p.tok.kind == "pair" {
			entry, e = p.juxtaposition()
		} else {
			entry, e = p.entry()
		}
		if e != nil {
			return nil, e
		}
		inMapping := block != nil && block.Kind == "mapping"
		if inMapping && entry.Kind != "mapping" {
			return nil, fmt.Errorf("%d:%d: 対応の内訳は ~> で結んでください", entry.Position.Line, entry.Position.Column)
		}
		if e = p.readScopeOfApplication(&entry); e != nil {
			return nil, e
		}
		entry.Metadata = meta
		lastLine := p.tok.pos.Line
		meta = nil

		opens := (entry.Kind == "define" || entry.Kind == "mapping") && entry.ScopeOfApplication == "" && p.tok.syntax() == "{"
		if opens {
			if entry.Kind == "mapping" && (inMapping || entry.RightRelation != nil) {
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
		}
		if e = p.annotatedEnd(&entry.Annotations, entry.Kind == "define"); e != nil {
			return nil, e
		}
		if isDescription(entry) {
			key := descriptionKey{
				world: world.Name, realm: realm.Name, theme: theme.Name,
				term: termKey(entry.Left), scopeOfApplication: entry.ScopeOfApplication,
			}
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
		return Parse(withoutLines(src, omitted, paragraphs))
	}
	f.source = src
	return f, nil
}
