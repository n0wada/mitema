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
	Tags     []string // Tag names in source order, without their leading #.
	Text     string
	Position Position
}
type Metadata struct {
	Name, Value string
	Annotations []Annotation
}
type Name struct{ Parts []string }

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

// Argument keeps simple names in Name. For other shapes exactly one pointer is set.
type Argument struct {
	Emphasis   Emphasis
	Term       *Term
	Relation   *Relation
	Definition *ArgumentDefinition
	Name       string
	Uncertain  bool
}
type Atom struct {
	Nominal   *Relation // A parenthesized relation used as a term, without asserting it.
	Emphasis  Emphasis
	Absent    bool // Preceded by - in a combination.
	Name      Name
	Arguments []Argument // nil for a bare name, non-nil for a call (including F()).
}
type Item struct {
	Emphasis    Emphasis
	Unknown     bool // An occurrence of ??, with no name or implied identity.
	Atoms       []Atom
	Uncertain   bool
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
	Negated          bool
}
type Relation struct {
	Terms     []Term
	Operators []Operator
}

type ArgumentDefinition struct {
	Left         Term
	Description  string
	SynonymPath  Name
	SynonymPaths []Name
}

// DocComment documents a document, top level, section, or define.
// Text preserves the content between the delimiters.
type DocComment struct {
	Text        string
	Position    Position
	Annotations []Annotation
}

const documentMarker = "==="
const docDelimiter = `"""`

// Entry represents one source statement. A define has a Signature and its body in Children.
type Entry struct {
	DocComments   []DocComment
	Signature     *Atom
	ParameterRef  string
	Kind          string
	Metadata      []Metadata
	Annotations   []Annotation
	Left          Term
	Description   string
	Synonym       bool
	SynonymPath   Name // Set for a single synonym.
	SynonymPaths  []Name
	Relation      *Relation
	Right         Term
	RightRelation *Relation
	Children      []Entry
	Negated       bool
	Position      Position
}
type Section struct {
	DocComments []DocComment
	Path        Name
	Metadata    []Metadata
	Annotations []Annotation
	Entries     []Entry
}
type TopLevel struct {
	DocComments []DocComment
	Name        string
	Metadata    []Metadata
	Annotations []Annotation
	Entries     []Entry
	Sections    []Section
}
type Document struct {
	Title       string // Optional title on the === line.
	DocComments []DocComment
	Header      *string // Text of the first Doc comment, if present.
	Tops        []TopLevel
}

// File retains unattached comments as well as comments attached to syntax nodes.
type File struct {
	Documents   []Document
	Annotations []Annotation
}

type token struct {
	annotation Annotation // Set for comment tokens.
	text, kind string
	pos        Position
	end        int
}
type parser struct {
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

// raw includes the annotation's opening '#', which may also start its first tag.
func annotationTags(raw string) []string {
	var tags []string
	for _, word := range strings.FieldsFunc(raw, func(r rune) bool { return r == ' ' || r == '\t' }) {
		if len(word) > 1 && word[0] == '#' && word[1] != '#' {
			tags = append(tags, word[1:])
		}
	}
	return tags
}

const continuationMarker = '\\'

// Called at a marker outside quoted text and comments.
func (p *parser) continuation() (bool, error) {
	if p.off == 0 || p.src[p.off-1] != ' ' {
		return false, nil
	}
	rest := p.src[p.off+1:]
	n := 0
	switch {
	case strings.HasPrefix(rest, "\n"):
		n = 2
	case strings.HasPrefix(rest, "\r\n"):
		n = 3
	default:
		tail := strings.TrimLeft(rest, " \t")
		if tail != "" && !strings.ContainsRune("#\r\n", rune(tail[0])) {
			return false, nil
		}
		return false, fmt.Errorf("%d:%d: 行継続記号の直後に改行が必要です", p.line, p.col)
	}
	if p.off+n == len(p.src) {
		return false, fmt.Errorf("%d:%d: 行継続の次の行が必要です", p.line, p.col)
	}
	p.advance(n)
	for p.off < len(p.src) && (p.src[p.off] == ' ' || p.src[p.off] == '\t') {
		p.advance(1)
	}
	return true, nil
}

func (p *parser) skipSpace() error {
	for p.off < len(p.src) {
		switch p.src[p.off] {
		case ' ', '\t':
			p.advance(1)
		case continuationMarker:
			joined, err := p.continuation()
			if err != nil || !joined {
				return err
			}
		default:
			return nil
		}
	}
	return nil
}

func (p *parser) next() error {
	if err := p.skipSpace(); err != nil {
		return err
	}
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
		for p.off < len(p.src) && p.src[p.off] != '\n' && p.src[p.off] != '\r' {
			_, n := utf8.DecodeRuneInString(p.src[p.off:])
			p.advance(n)
		}
		v := p.src[start+1 : p.off]
		note := Annotation{Text: v, Position: pos, Tags: annotationTags(p.src[start:p.off])}
		p.comments = append(p.comments, note)
		p.tok = token{text: v, kind: "comment", annotation: note, pos: pos, end: p.off}
		return nil
	}
	if c == '\'' {
		return fmt.Errorf("%d:%d: 名前を囲むにはダブルクォートを使ってください", pos.Line, pos.Column)
	}
	// A marker must start the line after indentation. A===text is a definition.
	if strings.HasPrefix(p.src[start:], documentMarker) {
		lineStart := strings.LastIndexByte(p.src[:start], '\n') + 1
		line, _, _ := strings.Cut(p.src[start:], "\n")
		line = strings.TrimSuffix(line, "\r")
		rest := line[len(documentMarker):]
		if strings.Trim(p.src[lineStart:start], " \t") == "" &&
			(rest == "" || rest[0] == ' ' || rest[0] == '\t') {
			p.advance(len(line))
			p.tok = token{text: strings.Trim(rest, " \t"), kind: "document", pos: pos, end: p.off}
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
	for _, op := range []string{"~>", "[[", "]]", "??", "-->", "==>", "-[", "=[", "<>", "->", "=>", ":=", ":>"} {
		if strings.HasPrefix(p.src[start:], op) {
			p.advance(len(op))
			p.tok = token{text: op, kind: "symbol", pos: pos, end: p.off}
			return nil
		}
	}
	if strings.ContainsRune("[](){}.,+-?:=@\">|~", rune(c)) {
		p.advance(1)
		p.tok = token{text: string(c), kind: "symbol", pos: pos, end: p.off}
		return nil
	}
	for p.off < len(p.src) {
		r, n := utf8.DecodeRuneInString(p.src[p.off:])
		if r == ' ' || r == '\t' || r == '\r' || r == '\n' || strings.ContainsRune("*[](){}.,+?:=@\"#<>-|~", r) {
			break
		}
		p.advance(n)
	}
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
		// Leave "not" for the relation parser only when it introduces an operator.
		if p.tok.syntax() == "not" {
			look := *p
			if look.next() == nil && isOp(look.tok.syntax()) {
				break
			}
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
	var a Atom
	var e error
	if p.tok.syntax() == "(" {
		a.Nominal, e = p.nominal()
		return a, e
	}
	a.Name, e = p.path()
	if e != nil {
		return a, e
	}
	if p.tok.syntax() == "(" {
		if len(a.Name.Parts) != 1 {
			return a, p.errorf("適用名に階層は使えません")
		}
		a.Arguments, e = p.callArguments()
	}
	return a, e
}

func (p *parser) nominal() (*Relation, error) {
	if err := p.expect("("); err != nil {
		return nil, err
	}
	left, err := p.term(false)
	if err != nil {
		return nil, err
	}
	r, err := p.relation(left, true)
	if err != nil {
		return nil, err
	}
	return &r, p.expect(")")
}

func (p *parser) callArguments() ([]Argument, error) {
	args := []Argument{}
	if err := p.expect("("); err != nil {
		return nil, err
	}
	if p.tok.syntax() != ")" {
		for {
			arg, err := p.argument()
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
			if p.tok.syntax() != "," {
				break
			}
			if err = p.next(); err != nil {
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

func (p *parser) item(right bool) (Item, error) {
	i, e := p.component()
	if e != nil {
		return i, e
	}
	for p.tok.joinsComponents() {
		op := p.tok.text
		if i.Unknown || i.Emphasis != NoEmphasis {
			return i, p.errorf("%s の要素には名前・適用・名詞化した関係式が必要です", op)
		}
		if e = p.next(); e != nil {
			return i, e
		}
		part, err := p.component()
		if err != nil {
			return i, err
		}
		if len(part.Atoms) != 1 {
			return i, p.errorf("%s の要素には名前・適用・名詞化した関係式が必要です", op)
		}
		part.Atoms[0].Absent = op == "-"
		i.Atoms = append(i.Atoms, part.Atoms[0])
	}
	if p.tok.syntax() == "?" {
		if !p.adjacent() {
			return i, p.errorf("? は項の末尾に密着させてください")
		}
		if i.Unknown {
			return i, p.errorf("この項に ? は付けられません")
		}
		if !right {
			return i, p.errorf("左辺の項に ? は付けられません")
		}
		i.Uncertain = true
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

func (p *parser) term(right bool) (Term, error) {
	if !p.startsList() {
		i, err := p.item(right)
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
	if right && p.tok.kind == "comment" {
		return t, p.errorf("リストの開始行に注釈は書けません")
	}
	for {
		var pending []Annotation
		if right {
			pending, e = p.listGap()
			if e != nil {
				return t, e
			}
		}
		if p.tok.syntax() == "]" {
			if len(pending) > 0 {
				return t, p.errorf("閉じ括弧の直前に独立した注釈は書けません")
			}
			if len(t.Items) > 0 {
				return t, p.errorf("コンマの後に項が必要です")
			}
			e = p.next()
			return t, e
		}
		i, err := p.item(right)
		if err != nil {
			return t, err
		}
		i.Annotations = pending
		t.Items = append(t.Items, i)
		if right && p.tok.kind == "comment" {
			t.Items[len(t.Items)-1].Annotations = append(t.Items[len(t.Items)-1].Annotations, p.tok.annotation)
			if e = p.next(); e != nil {
				return t, e
			}
		}
		if right {
			notes, err := p.listGap()
			if err != nil {
				return t, err
			}
			if len(notes) > 0 {
				return t, p.errorf("独立した注釈の直下には項が必要です")
			}
		}
		if p.tok.syntax() == "," {
			if e = p.next(); e != nil {
				return t, e
			}
			if right && p.tok.kind == "comment" {
				t.Items[len(t.Items)-1].Annotations = append(t.Items[len(t.Items)-1].Annotations, p.tok.annotation)
				if e = p.next(); e != nil {
					return t, e
				}
			}
			if p.tok.syntax() == "]" {
				return t, p.errorf("コンマの後に項が必要です")
			}
			continue
		}
		if p.tok.syntax() != "]" {
			return t, p.errorf("リストの区切りが必要です")
		}
		e = p.next()
		return t, e
	}
}

// listGap consumes line breaks and returns comments directly above the next token.
// Comments separated by a blank line remain available in File.Annotations.
func (p *parser) listGap() ([]Annotation, error) {
	var notes []Annotation
	for p.tok.kind == "nl" {
		if err := p.next(); err != nil {
			return nil, err
		}
		switch p.tok.kind {
		case "nl":
			notes = nil
		case "comment":
			notes = append(notes, p.tok.annotation)
			if err := p.next(); err != nil {
				return nil, err
			}
		}
	}
	return notes, nil
}
func (p *parser) op() (Operator, bool, error) {
	var o Operator
	if p.tok.syntax() == "not" {
		o.Negated = true
		if e := p.next(); e != nil {
			return o, false, e
		}
	}
	switch p.tok.syntax() {
	case ">", ":>", "~", "<>", "|", "->", "=>", ":=", ":", "-->", "==>":
		o.Kind = p.tok.text
		return o, true, p.next()
	case "-[", "=[":
		start := p.tok.text
		o.Kind = "-->"
		end := "->"
		if start == "=[" {
			o.Kind = "==>"
			end = "=>"
		}
		if e := p.next(); e != nil {
			return o, false, e
		}
		if p.tok.syntax() != "]" {
			s, e := p.name()
			if e != nil {
				return o, false, e
			}
			o.Label = s
			if start == "=[" && p.tok.syntax() == "(" {
				args, e := p.callArguments()
				if e != nil {
					return o, false, e
				}
				o.LabelCall = true
				o.LabelApplication = &Atom{Name: Name{Parts: []string{s}}, Arguments: args}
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
	if o.Negated {
		return o, false, p.errorf("not の後に演算子が必要です")
	}
	return o, false, nil
}
func (p *parser) relation(left Term, commaList bool) (Relation, error) {
	r := Relation{Terms: []Term{left}}
	for {
		o, ok, e := p.op()
		if e != nil {
			return r, e
		}
		if !ok {
			break
		}
		if len(r.Operators) > 0 && (o.Kind != r.Operators[0].Kind || r.Terms[len(r.Terms)-1].List || len(r.Terms[len(r.Terms)-1].Items) != 1) {
			return r, p.errorf("異なる演算子や列挙を連鎖できません")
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
		return r, p.errorf("連鎖にリストは使えません")
	}
	if commaList && len(r.Operators) == 1 {
		for p.tok.syntax() == "," {
			if e := p.next(); e != nil {
				return r, e
			}
			i, e := p.item(true)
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
	if _, err := look.name(); err != nil {
		return true
	}
	return look.tok.syntax() != "(" && !(look.tok.syntax() == "]" && strings.HasPrefix(look.src[look.off:], "=>"))
}

// synonymList accepts the opening bracket either separately or as part of "=[".
func (p *parser) synonymList() ([]Name, error) {
	if p.tok.syntax() == "=" {
		if err := p.next(); err != nil {
			return nil, err
		}
		if p.tok.syntax() != "[" {
			return nil, p.errorf("同義語のリストが必要です")
		}
	}
	list, err := p.list(true)
	if err != nil {
		return nil, err
	}
	if len(list.Items) == 0 {
		return nil, p.errorf("同義語のリストを空にはできません")
	}
	paths := make([]Name, 0, len(list.Items))
	for _, item := range list.Items {
		if len(item.Atoms) != 1 || item.Uncertain || item.Atoms[0].Emphasis != NoEmphasis ||
			item.Atoms[0].Arguments != nil || item.Atoms[0].Nominal != nil {
			return nil, p.errorf("同義語には名前または階層名が必要です")
		}
		paths = append(paths, item.Atoms[0].Name)
	}
	return paths, nil
}

// Preserve the single-name fields for callers reading one synonym.
func singleSynonym(paths []Name) (string, Name) {
	if len(paths) != 1 {
		return "", Name{}
	}
	return strings.Join(paths[0].Parts, "."), paths[0]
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
	var b strings.Builder
	for p.off < len(p.src) && p.src[p.off] != '\n' && p.src[p.off] != '\r' && p.src[p.off] != '#' {
		if p.src[p.off] == continuationMarker {
			end := p.off
			joined, err := p.continuation()
			if err != nil {
				return "", err
			}
			if joined {
				b.WriteString(p.src[start:end])
				start = p.off
				continue
			}
		}
		_, n := utf8.DecodeRuneInString(p.src[p.off:])
		p.advance(n)
	}
	b.WriteString(p.src[start:p.off])
	s := strings.Trim(b.String(), " \t")
	if s == "" {
		return "", p.errorf("定義の右辺を空にはできません")
	}
	return s, p.next()
}
func (p *parser) entry() (Entry, error) {
	e := Entry{Position: p.tok.pos}
	var err error
	if p.tok.syntax() == "not" {
		e.Negated = true
		if err = p.next(); err != nil {
			return e, err
		}
	}
	e.Left, err = p.term(false)
	if err != nil {
		return e, err
	}
	if p.startsDefinition() {
		if e.Negated {
			return e, p.errorf("定義を否定できません")
		}
		e.Kind = "definition"
		if p.tok.syntax() == "=" {
			if err = p.skipSpace(); err != nil {
				return e, err
			}
		}
		if p.tok.syntax() == "=[" || strings.HasPrefix(p.src[p.off:], "[") {
			e.SynonymPaths, err = p.synonymList()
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
		if e.Negated {
			return e, p.errorf("対応文を否定できません")
		}
		e.Kind = "mapping"
		if err = p.next(); err != nil {
			return e, err
		}
		e.Right, err = p.term(false)
		return e, err
	}
	if p.tok.syntax() == "not" || isOp(p.tok.syntax()) {
		if e.Negated {
			return e, p.errorf("関係の否定は演算子の直前に置いてください")
		}
		var r Relation
		r, err = p.relation(e.Left, true)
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
			rr, err = p.relation(t, true)
			e.RightRelation = &rr
		}
		return e, err
	}
	if e.Left.List || len(e.Left.Items) != 1 || len(e.Left.Items[0].Atoms) != 1 || e.Left.Items[0].Atoms[0].Arguments == nil {
		return e, p.errorf("単独の適用文が必要です")
	}
	e.Kind = "application"
	return e, nil
}

// mapChild follows the narrower term -> term grammar inside a mapping.
func (p *parser) mapChild() (Entry, error) {
	entry := Entry{Kind: "relation", Position: p.tok.pos}
	left, err := p.term(false)
	if err != nil {
		return entry, err
	}
	if err = p.expect("->"); err != nil {
		return entry, err
	}
	right, err := p.term(false)
	if err != nil {
		return entry, err
	}
	entry.Left = left
	entry.Relation = &Relation{Terms: []Term{left, right}, Operators: []Operator{{Kind: "->"}}}
	return entry, nil
}
func isOp(s string) bool {
	switch s {
	case ">", ":>", "~", "<>", "|", "->", "=>", ":=", ":", "-->", "==>", "-[", "=[":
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
	f := &File{Documents: []Document{{}}}
	if e := p.nextStatement(); e != nil {
		return nil, e
	}
	var top *TopLevel
	var sec *Section
	var pending []Annotation
	var meta []Metadata
	var block, parentView *Entry
	var sawDocumentMarker bool
	for p.tok.kind != "eof" {
		if len(meta) > 0 && (p.tok.kind == "nl" || p.tok.kind == "comment") {
			return nil, p.errorf("メタデータの直後に対象が必要です")
		}
		if p.tok.kind == "nl" {
			pending = nil
			if e := p.nextStatement(); e != nil {
				return nil, e
			}
			continue
		}
		if p.tok.kind == "comment" {
			pending = append(pending, p.tok.annotation)
			if e := p.lineEnd(); e != nil {
				return nil, e
			}
			continue
		}
		if p.tok.kind == "document" {
			if block != nil || len(meta) > 0 {
				return nil, p.errorf("この位置に === は置けません")
			}
			if sawDocumentMarker || top != nil {
				f.Documents = append(f.Documents, Document{})
			}
			sawDocumentMarker = true
			doc := &f.Documents[len(f.Documents)-1]
			doc.Title = p.tok.text
			top, sec, pending = nil, nil, nil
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
			doc.DocComments = comments
			if len(comments) > 0 {
				doc.Header = &comments[0].Text
			}
			continue
		}
		if p.tok.kind == "doc_comment" {
			if block == nil || block.Kind != "define" || len(meta) > 0 {
				return nil, p.errorf("この位置に Doc コメントは置けません")
			}
			block.DocComments = append(block.DocComments, DocComment{Text: p.tok.text, Position: p.tok.pos, Annotations: pending})
			if e := p.nextStatement(); e != nil {
				return nil, e
			}
			pending = nil
			continue
		}
		if p.tok.syntax() == "@" {
			m, e := p.metadata()
			if e != nil {
				return nil, e
			}
			m.Annotations = pending
			pending = nil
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
			if block != nil {
				return nil, p.errorf("ブロック内でトップレベルを変更できません")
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
			d := &f.Documents[len(f.Documents)-1]
			d.Tops = append(d.Tops, TopLevel{Name: n, Metadata: meta, Annotations: pending})
			top = &d.Tops[len(d.Tops)-1]
			sec = nil
			meta = nil
			pending = nil
			if p.tok.kind == "comment" {
				top.Annotations = append(top.Annotations, p.tok.annotation)
			}
			if e = p.lineEnd(); e != nil {
				return nil, e
			}
			if top.DocComments, e = p.leadingDocComments(); e != nil {
				return nil, e
			}
			continue
		}
		if top == nil {
			return nil, p.errorf("本文には [[名前]] が必要です")
		}
		if p.tok.syntax() == "}" {
			if block == nil || len(meta) > 0 {
				return nil, p.errorf("対応するブロックがありません")
			}
			if len(pending) > 0 {
				return nil, p.errorf("閉じ括弧の直前に独立した注釈は書けません")
			}
			if e := p.next(); e != nil {
				return nil, e
			}
			if p.tok.kind == "comment" {
				block.Annotations = append(block.Annotations, p.tok.annotation)
			}
			if block.Kind == "define" {
				p.parameters = nil
			}
			block, parentView = parentView, nil
			if e := p.lineEnd(); e != nil {
				return nil, e
			}
			continue
		}
		// A section is a bracketed path on a line by itself; otherwise it is a list term.
		if p.tok.syntax() == "[" && block == nil {
			save := *p
			if e := p.next(); e != nil {
				return nil, e
			}
			path, e := p.path()
			if e == nil && p.tok.syntax() == "]" {
				e = p.next()
				if e == nil && (p.tok.kind == "nl" || p.tok.kind == "comment" || p.tok.kind == "eof") {
					top.Sections = append(top.Sections, Section{Path: path, Metadata: meta, Annotations: pending})
					sec = &top.Sections[len(top.Sections)-1]
					if p.tok.kind == "comment" {
						sec.Annotations = append(sec.Annotations, p.tok.annotation)
					}
					meta = nil
					pending = nil
					if e = p.lineEnd(); e != nil {
						return nil, e
					}
					if sec.DocComments, e = p.leadingDocComments(); e != nil {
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
		} else if p.defineStart() {
			if block != nil {
				return nil, p.errorf("define はトップレベルまたはセクションに書いてください")
			}
			entry, e = p.declaration()
			if e != nil {
				return nil, e
			}
		} else if p.tok.syntax() == "view" {
			if block != nil {
				return nil, p.errorf("ブロックの入れ子は使えません")
			}
			entry = Entry{Kind: "view", Position: p.tok.pos}
			if e = p.next(); e != nil {
				return nil, e
			}
			n, err := p.name()
			if err != nil {
				return nil, err
			}
			entry.Left = Term{Items: []Item{{Atoms: []Atom{{Name: Name{Parts: []string{n}}}}}}}
			if e = p.expect("{"); e != nil {
				return nil, e
			}
		} else {
			entry, e = p.entry()
			if e != nil {
				return nil, e
			}
		}
		entry.Metadata = meta
		entry.Annotations = pending
		meta = nil
		pending = nil
		opens := entry.Kind == "view" || entry.Kind == "define"
		if entry.Kind == "mapping" && p.tok.syntax() == "{" {
			if entry.RightRelation != nil {
				return nil, p.errorf("この対応にはブロックを置けません")
			}
			opens = true
			if e = p.next(); e != nil {
				return nil, e
			}
		}
		if p.tok.kind == "comment" {
			if opens {
				return nil, p.errorf("ブロックの開始行に注釈は書けません")
			}
			entry.Annotations = append(entry.Annotations, p.tok.annotation)
		}
		if block != nil {
			block.Children = append(block.Children, entry)
			if opens {
				parentView = block
				block = &block.Children[len(block.Children)-1]
			}
		} else if sec != nil {
			sec.Entries = append(sec.Entries, entry)
			if opens {
				block = &sec.Entries[len(sec.Entries)-1]
			}
		} else {
			top.Entries = append(top.Entries, entry)
			if opens {
				block = &top.Entries[len(top.Entries)-1]
			}
		}
		if e = p.lineEnd(); e != nil {
			return nil, e
		}
	}
	if block != nil {
		return nil, p.errorf("ブロックが閉じられていません")
	}
	if len(meta) > 0 {
		return nil, p.errorf("メタデータの対象がありません")
	}
	f.Annotations = p.comments
	return f, nil
}
