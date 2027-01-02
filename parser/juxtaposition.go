package mitema

import (
	"strings"
	"unicode/utf8"
)

// Cell retains the trimmed source alongside any parsed structure.
type Cell struct {
	Raw, Text   string
	Resource    string
	Relation    *Relation
	Definition  *Entry // A synonym list, description or parameter reference after =.
	Mapping     *Entry // A complete, blockless mapping of terms or relations.
	Application *Atom  // A standalone call, including its arguments and emphasis.
	Emphasis    Emphasis
}

// Negative offsets defer diagnostics until a statement boundary.
const (
	multiplePairSeparators = -1
	tagBeforePairSeparator = -2
)

// Inspect one physical line before ordinary tokenization. Leave the scope
// and trailing annotations for the same parser used by other statements.
func splitPair(src string) (string, int, bool) {
	line, _, _ := strings.Cut(src, "\n")
	line = strings.TrimSuffix(line, "\r")
	line = strings.TrimLeft(line, " \t")
	if !strings.Contains(line, "||") || strings.HasPrefix(line, "#") {
		return "", 0, false
	}
	if isNamespaceLine(line) {
		return "", 0, false
	}
	at := -1
	quoted := false
	leftTag := false
	for i := 0; i < len(line); i++ {
		if line[i] == '"' {
			quoted = !quoted
		}
		if quoted {
			continue
		}
		if line[i] == '#' {
			if at >= 0 || strings.HasPrefix(line[i:], "##") {
				return line[:i], at, at >= 0
			}
			leftTag = true
		}
		if startsScopeMarker(line, i) {
			return line[:i], at, at >= 0
		}
		if strings.HasPrefix(line[i:], "||") {
			if leftTag {
				return line, tagBeforePairSeparator, true
			}
			if at >= 0 {
				return line, multiplePairSeparators, true
			}
			at = i
		}
	}
	return line, at, at >= 0
}

func (p *parser) cell(start, end int) (Cell, error) {
	// Let the scanner consume leading spaces to preserve source columns.
	raw := strings.TrimRight(p.tok.text[start:end], " \t")
	text := strings.TrimLeft(raw, " \t")
	c := Cell{Raw: text, Text: text}
	col := p.tok.pos.Column + utf8.RuneCountInString(p.tok.text[:start])
	q := parser{src: raw, line: p.tok.pos.Line, col: col, opens: p.opens, parameters: p.parameters}
	if q.scan() != nil {
		return c, nil
	}
	if q.tok.kind == "quoted" && q.off == len(raw) {
		c.Text = q.tok.text
		return c, nil
	}
	// Keep define F(X) as text before entry can parse it as a call to "define F".
	if q.defineStart() {
		return c, nil
	}
	if q.tok.syntax() == "<" {
		look := q
		if a, err := look.resource(); err == nil && look.tok.kind == "eof" {
			c.Resource = a.Resource
			return c, nil
		}
	}
	e, err := q.entry()
	if _, mixed := err.(mixedEnumerationError); mixed {
		return c, err
	}
	if err == nil && q.tok.kind == "eof" {
		switch e.Kind {
		case "relation":
			c.Relation, c.Emphasis = e.Relation, e.Emphasis
		case "definition":
			c.Definition = &e
		case "mapping":
			c.Mapping = &e
		case "application":
			c.Application = &e.Left.Items[0].Atoms[0]
		}
	}
	return c, nil
}

func (p *parser) juxtaposition() (Entry, error) {
	line, i := p.tok.text, p.tok.pairSep
	e := Entry{Kind: "juxtaposition", Position: p.tok.pos}
	switch i {
	case tagBeforePairSeparator:
		return e, p.errorf("併記のタグは左セルに置けません。右セルの後か併記の直下に書いてください")
	case multiplePairSeparators:
		return e, p.errorf("併記の区切り || は一行に一つだけです")
	}
	left, err := p.cell(0, i)
	if err != nil {
		return e, err
	}
	right, err := p.cell(i+2, len(line))
	if err != nil {
		return e, err
	}
	if left.Raw == "" && right.Raw == "" {
		return e, p.errorf("併記には少なくとも片側に内容が必要です")
	}
	e.Pair = &[2]Cell{left, right}
	return e, p.next()
}
